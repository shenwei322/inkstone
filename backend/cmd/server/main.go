package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shenwei/inkstone/backend/internal/handler"
	"github.com/shenwei/inkstone/backend/internal/middleware"
	"github.com/shenwei/inkstone/backend/internal/model"
	"github.com/shenwei/inkstone/backend/internal/repository"
	"github.com/shenwei/inkstone/backend/internal/service"
	"github.com/shenwei/inkstone/backend/pkg/config"
	"github.com/shenwei/inkstone/backend/pkg/mailer"
)

func main() {
	cfg := config.Load()

	// JWT 密钥强度：生产环境用占位值或短密钥时**拒绝启动**，而不是只打 warning。
	//
	// 原因：默认值与 .env.example 里的占位串都公开在仓库中，任何读过源码的人
	// 都能用它签发任意用户（含 admin）的令牌；只打日志会让这种部署「看起来
	// 一切正常」地裸奔。开发环境不校验，本地起服务不受影响。
	//
	// 放在连库之前：配置错误比「连不上数据库」更根本，先报它免得排查方向跑偏。
	if reason := cfg.InsecureSecretReason(); reason != "" {
		log.Fatalf("[fatal] 拒绝启动：%s。请执行 `openssl rand -hex 32` 生成新密钥，"+
			"写入 .env 的 JWT_SECRET 后重启（更换密钥会使所有已签发令牌失效，用户需重新登录）。", reason)
	}
	if len(cfg.JWTSecret) < 32 {
		log.Printf("[warn] JWT_SECRET 长度 %d < 32，生产环境请使用更长的随机密钥（openssl rand -hex 32）", len(cfg.JWTSecret))
	}

	db := repository.NewDB()

	// tokenManager 的 refresh 上限取自配置的 RememberTTL：让「记住我」的
	// 服务端硬上限只有一个定义处，客户端传再长的 TTL 也会被截到这里。
	tokens := service.NewTokenManagerWithMax(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL, cfg.RememberTTL)

	// 会话 Cookie 配置：HttpOnly refresh Cookie，用于「每次访问免登录」。
	// 生产带 __Host- 前缀（浏览器强制 Secure + Path=/ + 无 Domain），
	// 本地 http 开发自动降级，否则浏览器会静默丢弃整枚 Cookie。
	sessionCookie := service.SessionCookieConfig{
		Name:     cfg.SessionCookieName,
		Insecure: cfg.SessionCookieInsecure,
		TTL:      cfg.RefreshTTL,
	}
	log.Printf("[auth] 会话 Cookie：name=%s insecure=%v refresh_ttl=%s remember_ttl=%s",
		sessionCookie.Name, sessionCookie.Insecure, cfg.RefreshTTL, cfg.RememberTTL)

	userRepo := repository.NewUserRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	taxonomyRepo := repository.NewTaxonomyRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	reactionRepo := repository.NewReactionRepository(db)

	settingsSvc := service.NewSettingsService(db)
	// mailer 变量名与 mailer 包同名：Go 允许（包名只在无局部变量遮蔽处可见），
	// 但遮蔽后就无法再用 mailer.Xxx 调包级函数。因此评论通知器在这里直接构造，
	// 而 CommentNotifier 自身放在 mailer 包内实现。
	mailerSvc := mailer.New(settingsSvc)

	// EmailCodeService 必须先于 AuthService 创建：忘记密码/重置密码链路
	// 由 AuthService 直接调用它发信与校验，构造函数需要这个引用。
	//
	// 验证码落库（email_codes）：用户要去邮箱收信再回来填，这段时间足够
	// 让下一个请求落到另一个实例上。内存 map 在多副本下会让用户看到
	// 「验证码已过期」——明明刚收到的码。
	emailCodeRepo := repository.NewEmailCodeRepository(db)
	emailCodeSvc := service.NewEmailCodeService(settingsSvc, mailerSvc, emailCodeRepo)

	authSvc := service.NewAuthService(userRepo, tokens, settingsSvc, emailCodeSvc)
	articleSvc := service.NewArticleService(articleRepo, taxonomyRepo)
	adminSvc := service.NewAdminService(userRepo, articleRepo)
	// 评论通知走独立实现，让 CommentService 不依赖 mailer 包。
	commentNotifier := mailer.NewCommentNotifier(mailerSvc, cfg.FrontendURL)
	commentSvc := service.NewCommentService(commentRepo, articleRepo, settingsSvc, commentNotifier)
	reactionSvc := service.NewReactionService(reactionRepo, articleRepo)

	pageRepo := repository.NewPageRepository(db)
	pageSvc := service.NewPageService(pageRepo)

	linkRepo := repository.NewLinkRepository(db)
	linkSvc := service.NewLinkService(linkRepo, cfg.FrontendURL)
	linkSvc.StartAutoCheck()

	linkAppRepo := repository.NewLinkApplicationRepository(db)
	linkAppSvc := service.NewLinkApplicationService(linkAppRepo, linkRepo, settingsSvc)

	fileRepo := repository.NewFileRepository(db)
	fileSvc := service.NewFileService(fileRepo, settingsSvc, cfg.FilesDir)

	statRepo := repository.NewStatRepository(db)
	statSvc := service.NewStatService(statRepo, settingsSvc)
	logRepo := repository.NewOperationLogRepository(db)
	logSvc := service.NewLogService(logRepo)

	// IP 访问记录 + 封禁。与 statSvc 各管一摊：
	//   statSvc 只留 IP 哈希做 UV 去重（隐私优先）；
	//   ipGuardSvc 存明文 IP + 路径，供后台排查与封禁。
	ipRepo := repository.NewIPRepository(db)
	ipGuardSvc := service.NewIPGuardService(ipRepo, settingsSvc)

	// 数据备份：快照落在 <UPLOAD_DIR>/../backups，与数据卷同处一个目录，
	// 容器重建后仍保留在生产编排的绑定挂载里。
	backupSvc := service.NewBackupService(db, filepath.Join(filepath.Dir(filepath.Clean(cfg.UploadDir)), "backups"))

	geetestSvc := service.NewGeetestService(settingsSvc)
	lapSvc := service.NewLapService(settingsSvc)
	// POW 挑战落库（pow_challenges）：跨请求存活，多副本部署下
	// 任意实例都要能消费别的实例签发的挑战。
	powChallengeRepo := repository.NewPowChallengeRepository(db)
	powSvc := service.NewPowService(settingsSvc, powChallengeRepo)
	captchaSvc := service.NewCaptchaService(settingsSvc, geetestSvc, lapSvc, powSvc)
	apiLimiter := middleware.NewSlidingLimiter()

	taxonomySvc := service.NewTaxonomyService(taxonomyRepo)
	// 内容导入导出（区别于上面的 backupSvc 全站快照）
	exportSvc := service.NewExportImportService(articleRepo, taxonomyRepo)
	// 文章历史版本。Snapshotter 注入 ArticleService，让所有走 Update
	// 的路径自动留版（不必每个调用方记得调）。
	revisionRepo := repository.NewRevisionRepository(db)
	revisionSvc := service.NewRevisionService(revisionRepo, articleRepo)
	articleSvc.SetRevisions(revisionSvc)
	revisionHandler := handler.NewRevisionHandler(revisionSvc, articleSvc)
	authHandler := handler.NewAuthHandler(authSvc, emailCodeSvc, captchaSvc, apiLimiter, logSvc)
	authHandler.SetSessionCookieConfig(sessionCookie)
	articleHandler := handler.NewArticleHandler(articleSvc, logSvc)
	// 定时发布扫描器：每分钟把到点的 scheduled 文章改成 published。
	// 在 goroutine 里跑，进程退出时由 defer 里 Stop() 收尾。
	scheduledPublisher := service.NewScheduledPublisher(articleRepo)
	adminHandler := handler.NewAdminHandler(adminSvc, userRepo, articleSvc, articleRepo, commentSvc, logSvc)
	taxonomyHandler := handler.NewTaxonomyHandler(taxonomyRepo)
	// 内容导入导出：与 BackupService（全站快照）是两套东西，见
	// service.ExportImportService 顶部的说明。
	exportHandler := handler.NewExportHandler(exportSvc, logSvc)
	// 分类层级（树形增删改）。与标签共用 TaxonomyService / LogService。
	categoryHandler := handler.NewAdminCategoryHandler(taxonomySvc, logSvc)
	commentHandler := handler.NewCommentHandler(commentSvc, tokens, captchaSvc, apiLimiter, logSvc)
	reactionHandler := handler.NewReactionHandler(reactionSvc)
	rssHandler := handler.NewRSSHandler(articleSvc, cfg.FrontendURL, settingsSvc)
	sitemapHandler := handler.NewSitemapHandler(articleSvc, pageSvc, taxonomyRepo, cfg.FrontendURL)
	settingsHandler := handler.NewSettingsHandler(settingsSvc, mailerSvc, emailCodeSvc, captchaSvc, logSvc)
	lapProxyHandler := handler.NewLapProxyHandler(settingsSvc)
	powHandler := handler.NewPowHandler(powSvc)
	pageHandler := handler.NewPageHandler(pageSvc, logSvc)
	systemHandler := handler.NewSystemHandler(settingsSvc, cfg.UpdateSourceDir)
	linkHandler := handler.NewLinkHandler(linkSvc, logSvc)
	linkAppHandler := handler.NewLinkApplicationHandler(linkAppSvc, captchaSvc, logSvc)
	fileHandler := handler.NewFileHandler(fileSvc, cfg.PublicAPIURL, logSvc)
	statHandler := handler.NewStatHandler(statSvc)
	logHandler := handler.NewLogHandler(logSvc)
	ipHandler := handler.NewIPHandler(ipGuardSvc, logSvc)
	backupHandler := handler.NewBackupHandler(backupSvc, logSvc)
	emailCodeHandler := handler.NewEmailCodeHandler(emailCodeSvc)
	adminTagHandler := handler.NewAdminTagHandler(taxonomySvc, logSvc)

	// 应急放行人机验证（INKSTONE_DISABLE_CAPTCHA）。默认关闭；显式开启时
	// 必须在启动日志里说清楚，否则运维会以为防护还在。
	if cfg.DisableCaptcha {
		captchaSvc.SetDisabled(true)
		log.Printf("[warn] INKSTONE_DISABLE_CAPTCHA 已生效：全部人机验证被绕过，请仅在外部验证服务故障时短暂使用")
	} else {
		captchaSvc.SetDisabled(false)
	}

	// 在线更新：检查上游提交、下载镜像包、替换源码、触发重建
	updateSvc := service.NewUpdateService(cfg, logSvc)
	updateHandler := handler.NewUpdateHandler(updateSvc, logSvc, cfg.UpdateManualOnly)
	// 手动更新模式要显式告警：否则运维在后台找不到「立即更新」按钮会以为功能坏了
	if cfg.UpdateManualOnly {
		log.Printf("[update] 手动更新模式：后台只提示新版本，apply/rollback 接口已停用（UPDATE_MANUAL_ONLY=false 可恢复一键更新）")
	}
	updateSource := "commits（提交 + 源码包）"
	if cfg.UpdateSource == config.UpdateSourceReleases {
		updateSource = "releases（GitHub Releases + 镜像包）"
	}
	if commit, _, _ := service.ResolveRunningCommit(cfg.UpdateSourceDir); commit != "" {
		log.Printf("[update] 当前运行版本 %s（源码目录 %s，更新源 %s，模式 %s）",
			service.ShortCommit(commit), cfg.UpdateSourceDir, updateSource, updateSvc.Mode())
	} else {
		log.Printf("[update] 未取得运行版本记录（源码目录 %s，更新源 %s，模式 %s）",
			cfg.UpdateSourceDir, updateSource, updateSvc.Mode())
	}

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	// 可信代理网段：决定 X-Forwarded-For 是否被采信。
	//
	// 不配置时 gin 默认信任「所有」代理，任何客户端都能靠伪造 XFF 绕过全部
	// IP 限流（实测逐请求换 XFF 可 200/200 全放行）。这里显式收窄到配置的
	// 网段，默认只含本机与私网，覆盖同机/同容器网络的 Nginx 反代。
	middleware.SetTrustedProxies(cfg.TrustedProxies)
	if err := router.SetTrustedProxies(middleware.TrustedProxies()); err != nil {
		log.Printf("[warn] 设置可信代理失败（回退为不信任任何代理）: %v", err)
	}
	{
		proxies := middleware.TrustedProxies()
		if len(proxies) == 0 {
			// 不信任任何代理：一律按 TCP 对端判定访客 IP。
			// 直连部署下这是最安全的配置；若前面确实有反代，限流会把所有
			// 访客算成同一个人，此时应通过 TRUSTED_PROXIES 指定反代网段。
			log.Printf("[security] 未配置可信代理，访客 IP 一律取 TCP 对端地址。" +
				"若部署在反向代理之后，请设置 TRUSTED_PROXIES=<反代 CIDR>，否则 IP 限流会误伤全部访客")
		} else {
			log.Printf("[security] 可信代理网段: %s（仅这些来源的 X-Forwarded-For 会被采信）",
				strings.Join(proxies, ", "))
		}
	}
	router.Use(gin.Logger(), gin.Recovery())
	// CachePolicy 放在 SecurityHeaders 之后：它在 c.Next() 之后才写头，
	// 注册顺序不影响生效，但放在中间件链尾部便于以后插入
	// 只影响 Cache-Control 的中间件（如 ETag 生成）。
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CachePolicy())
	// IP 封禁拦截放在流量统计之前：被封的 IP 的请求不该再累加进 PV/带宽，
	// 否则攻击流量会把后台的流量曲线撑出一个虚假的尖峰。
	// 也必须早于 CSRF / CORS 与全部业务中间件 —— 被封的请求连校验都不该走到。
	router.Use(middleware.IPBanGuard(ipGuardSvc))
	router.Use(middleware.TrafficStats(statSvc))
	// 访问记录在 c.Next() 之后执行，注册位置只影响「包住哪些中间件」，
	// 不影响记录时点。放在这里与统计并列，能覆盖到后面全部子路由（含 404）。
	router.Use(middleware.IPAccessRecorder(ipGuardSvc))
	// 允许的源：访客站 + 独立管理后台（后台跨源部署时携带 Authorization 请求）
	allowedOrigins := []string{cfg.FrontendURL}
	if cfg.AdminURL != "" && !strings.EqualFold(cfg.AdminURL, cfg.FrontendURL) {
		allowedOrigins = append(allowedOrigins, cfg.AdminURL)
	}
	// dev 便利：本机 127.0.0.1 与 localhost 等价。用户换 IP 写法访问（127.0.0.1:3001）
	// 时 Origin 不在白名单，浏览器 CORS 会拦截登录/带鉴权请求（表现为前端「登录失败」兜底）。
	// 仅对默认 localhost 源追加变体，生产域名不受影响。
	for _, u := range []string{cfg.FrontendURL, cfg.AdminURL} {
		v := strings.Replace(u, "localhost", "127.0.0.1", 1)
		if v == "" || v == u {
			continue
		}
		dup := false
		for _, o := range allowedOrigins {
			if strings.EqualFold(o, v) {
				dup = true
				break
			}
		}
		if !dup {
			allowedOrigins = append(allowedOrigins, v)
		}
	}
	router.Use(middleware.CORS(allowedOrigins))
	// CSRF：会话凭据进 Cookie 之后，「浏览器自动携带凭据」既是免登录的
	// 来源也是跨站代发的入口。此中间件只拦「确实带了会话 Cookie 的写请求」，
	// 且判据是浏览器写入、页面脚本无法伪造的 Origin / Sec-Fetch-Site，
	// 不能用 UA 或自定义头（那两者都能伪造）。
	router.Use(middleware.CSRFGuard(allowedOrigins))
	router.MaxMultipartMemory = 12 << 20

	securityEnabled := func() bool {
		return settingsSvc.BoolValue(service.SettingSecurityEnabled, true)
	}
	rateLimitMiddle := middleware.IPRateLimit(middleware.RateLimitConfig{
		Limiter: apiLimiter,
		LimitFn: func() int {
			if !securityEnabled() {
				return 0
			}
			return settingsSvc.IntValue(service.SettingSecurityAPIMax, 300)
		},
		Window:  time.Minute,
		Message: "api",
	})
	loginLimit := middleware.IPRateLimit(middleware.RateLimitConfig{
		Limiter: apiLimiter,
		LimitFn: func() int {
			if !securityEnabled() {
				return 0
			}
			return settingsSvc.IntValue(service.SettingSecurityLoginMax, 10)
		},
		Window:  15 * time.Minute,
		Message: "login",
	})
	registerLimit := middleware.IPRateLimit(middleware.RateLimitConfig{
		Limiter: apiLimiter,
		LimitFn: func() int {
			if !securityEnabled() {
				return 0
			}
			return settingsSvc.IntValue(service.SettingSecurityRegisterMax, 5)
		},
		Window:  time.Hour,
		Message: "register",
	})
	// POW 挑战签发限流：防刷 challenge 池（正常登录一次只领 1 个）
	powChallengeLimit := middleware.IPRateLimit(middleware.RateLimitConfig{
		Limiter: apiLimiter,
		LimitFn: func() int {
			if !securityEnabled() {
				return 0
			}
			return 30
		},
		Window:  time.Minute,
		Message: "pow-challenge",
	})
	articleLimit := middleware.IPRateLimit(middleware.RateLimitConfig{
		Limiter: apiLimiter,
		LimitFn: func() int {
			if !securityEnabled() {
				return 0
			}
			return settingsSvc.IntValue(service.SettingSecurityCommentMax, 10)
		},
		Window:  10 * time.Minute,
		Message: "article",
	})
	commentLimit := middleware.IPRateLimit(middleware.RateLimitConfig{
		Limiter: apiLimiter,
		LimitFn: func() int {
			if !securityEnabled() {
				return 0
			}
			return settingsSvc.IntValue(service.SettingSecurityCommentMax, 10)
		},
		Window:  10 * time.Minute,
		Message: "comment",
	})

	// 加密文章密码尝试限流：只对携带密码的请求计数，正常阅读不受影响。
	// 全局限流 300 次/分钟对「4~6 位数字」的短密码太宽松，这里单独收紧。
	articlePasswordLimit := middleware.ArticlePasswordLimit(
		apiLimiter,
		func() int {
			if !securityEnabled() {
				return 0
			}
			return 20
		},
		time.Minute,
	)

	// 每次带鉴权请求都回查数据库：封禁/删除的账号立即失效，且**角色以库为准**。
	// 若角色沿用 JWT 里的旧 claim，管理员被降级后在 refresh TTL 内仍持有
	// admin 权限（RequireRole 比对的正是该 claim）。
	userStatusOK := func(id uint) (middleware.UserStatus, bool) {
		u, err := userRepo.FindByID(id)
		if err != nil || u.IsBanned() {
			return middleware.UserStatus{}, false
		}
		return middleware.UserStatus{Username: u.Username, Role: u.Role}, true
	}

	// 鉴权中间件的统一装配点：全部走 *WithSession 版本，使请求在
	// 「access 令牌过期但会话 Cookie 仍有效」时依然被识别为已登录。
	// 这一点直接决定用户会不会在令牌过期的瞬间被踢出登录页。
	requireAuth := func() gin.HandlerFunc {
		return middleware.AuthWithSession(tokens, userStatusOK, sessionCookie)
	}
	optionalAuth := func() gin.HandlerFunc {
		return middleware.OptionalAuthWithSession(tokens, userStatusOK, sessionCookie)
	}

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.GET("/feed.xml", rssHandler.Feed)
	router.GET("/sitemap.xml", sitemapHandler.Sitemap)
	router.GET("/robots.txt", sitemapHandler.Robots)
	router.Static("/uploads", cfg.UploadDir)
	router.Static("/files", cfg.FilesDir)

	uploadsHandler := handler.NewUploadsHandler(cfg)

	api := router.Group("/api/v1", rateLimitMiddle)
	{
		uploads := api.Group("/uploads", requireAuth())
		{
			uploads.POST("", uploadsHandler.Create)
		}

		auth := api.Group("/auth")
		{
			auth.POST("/register", registerLimit, authHandler.Register)
			auth.POST("/email-code", registerLimit, emailCodeHandler.Send)
			auth.POST("/login", loginLimit, authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			// 登出刻意挂在**无鉴权**组：会话 Cookie 可能已经失效
			// （令牌被撤销/过期），但用户仍然需要一个能确定清掉 Cookie 的
			// 端点。挂在 requireAuth 后面会变成「令牌坏了就登不出去」。
			// 它本身只清 Cookie 与记日志，不读取任何受保护数据。
			auth.POST("/logout", authHandler.Logout)
			// 忘记密码：走注册同级限流（默认 20/小时），防邮件轰炸。
			// 邮箱不存在时也返回成功提示，因此限流是这里唯一的批量探测防线。
			auth.POST("/password/forgot", registerLimit, authHandler.ForgotPassword)
			auth.POST("/password/reset", registerLimit, authHandler.ResetPassword)
			auth.GET("/me", requireAuth(), authHandler.Me)
			authAuthed := api.Group("/auth", requireAuth())
			{
				authAuthed.PUT("/password", authHandler.ChangePassword)
				authAuthed.PUT("/profile", authHandler.UpdateProfile)
				authAuthed.GET("/my-comments", commentHandler.MyComments)
				authAuthed.GET("/my-favorites", reactionHandler.MyFavorites)
				// 两步验证：setup/confirm 不限流（已登录 + 一次性），
				// disable 需校验当前密码，爆破空间由密码本身把守。
				authAuthed.POST("/2fa/setup", authHandler.BeginTOTPSetup)
				authAuthed.POST("/2fa/confirm", authHandler.ConfirmTOTPSetup)
				authAuthed.DELETE("/2fa", authHandler.DisableTOTP)
			}
		}

		api.GET("/system/info", systemHandler.Info)

		api.GET("/categories", taxonomyHandler.ListCategories)
		// 分类树（带层级与每类文章数）。与 /categories 的扁平列表分开：
		// 后者服务后台管理，这个服务前台导航。
		api.GET("/categories/tree", categoryHandler.ListTree)
		api.GET("/tags", taxonomyHandler.ListTags)
		api.GET("/site-config", settingsHandler.SiteConfig)
		// Lap（工作量证明验证码）同源代理：访客浏览器不直连 workers.dev，
		// 规避 DNS 污染 / 超时（白名单：widget.js、wasm、challenge、redeem）
		api.Any("/lap/*path", lapProxyHandler.Proxy)
		// POW（自研工作量证明）挑战签发：零外部依赖，服务器/本机通用。
		// 挑战一次性消费，签发走 IP 限流防刷池。
		api.POST("/pow/challenge", powChallengeLimit, powHandler.Challenge)
		api.GET("/pages", pageHandler.ListPublic)
		api.GET("/pages/:slug", pageHandler.GetBySlug)
		api.GET("/links", linkHandler.ListPublic)

		// 友链自助申请（公开，验证码场景=comment，独立 IP 限流 5 次/小时）
		friendApplyLimit := middleware.IPRateLimit(middleware.RateLimitConfig{
			Limiter: apiLimiter,
			LimitFn: func() int {
				if !securityEnabled() {
					return 0
				}
				return 5
			},
			Window:  time.Hour,
			Message: "friend-apply",
		})
		api.POST("/link-applications", friendApplyLimit, linkAppHandler.Submit)

		articles := api.Group("/articles", optionalAuth())
		{
			articles.GET("", articleHandler.List)
			articles.GET("/:id", articlePasswordLimit, articleHandler.Get)
			articles.GET("/slug/:slug", articlePasswordLimit, articleHandler.GetBySlug)
			// 相关文章推荐与上一篇/下一篇。
			//
			// 必须挂在 /slug/:slug 前缀下，不能写成 /articles/:slug/related：
			// 同级已有 articles.GET("/:id")，gin 不允许同层出现两个不同名的
			// 通配段，注册时会直接 panic。
			articles.GET("/slug/:slug/related", articleHandler.RelatedBySlug)
			articles.GET("/slug/:slug/neighbors", articleHandler.NeighborsBySlug)
			// 加密文章的解锁校验。与 GetBySlug 的 ?password= 等价，
			// 单独端点让前端能区分「密码错了」与「文章取不到」。
			articles.GET("/slug/:slug/unlock", articlePasswordLimit, articleHandler.UnlockArticle)
			articles.GET("/:id/comments", commentHandler.List)
			articles.GET("/:id/reactions", reactionHandler.Stats)
			// 发表评论：登录用户与游客共用。挂 OptionalAuth 组而非 authed 组
			// ——未登录请求要能进来，由 handler 依 guest_comment 开关决定
			// 放行（游客）还是返回 401（未开启游客评论）。限流与验证码照旧，
			// 游客没有账号可封，这两道是唯一的提交前防线。
			articles.POST("/:id/comments", commentLimit, commentHandler.Create)

			authed := articles.Group("", requireAuth())
			{
				authed.POST("", articleLimit, articleHandler.Create)
				// 更新同样受限流约束：否则可以「建草稿 → 反复更新为已发布」
				// 绕过 Create 的限流（此前 Update 既无限流也无验证码）。
				authed.PUT("/:id", articleLimit, articleHandler.Update)
				authed.DELETE("/:id", articleHandler.Delete)
				// 历史版本挂在 authed 组内：历史含草稿时期的正文，
				// 公开访问等于绕过"这篇文章还没发"这个前提。
				// 与 /:id/comments 同层不同静态段，gin 匹配不冲突。
				authed.GET("/:id/revisions", revisionHandler.List)
				authed.GET("/:id/revisions/:version", revisionHandler.Get)
				authed.POST("/:id/revisions/restore", revisionHandler.Restore)
				authed.POST("/:id/reactions", reactionHandler.Toggle)
			}
		}

		comments := api.Group("/comments", requireAuth())
		{
			comments.DELETE("/:id", commentHandler.Delete)
		}

		admin := api.Group("/admin", requireAuth(), middleware.RequireRole(model.RoleAdmin))
		{
			admin.GET("/stats", adminHandler.Stats)
			admin.GET("/stats/traffic", statHandler.Traffic)
			admin.GET("/stats/resources", statHandler.Resources)
			admin.GET("/logs", logHandler.List)
			admin.GET("/logs/overview", logHandler.Overview)
			admin.GET("/logs/stats", logHandler.Stats)
			admin.GET("/logs/export", logHandler.Export)

			// IP 管理：访问明细、排行、单 IP 路径分布、封禁增删查
			admin.GET("/ip/access", ipHandler.ListAccess)
			admin.GET("/ip/overview", ipHandler.Overview)
			admin.GET("/ip/top", ipHandler.Top)
			admin.GET("/ip/bans", ipHandler.ListBans)
			admin.POST("/ip/bans", ipHandler.CreateBan)
			// 用 detail/:ip 而不是 /ip/:ip：后者会和同级的静态段
			// （/ip/access、/ip/top、/ip/bans…）争用同一个 radix 节点，
			// 一旦路由表构建顺序变化就会 panic。多一层静态前缀最稳。
			// 封禁的唯一键就是 IP，所以直接按 IP 操作，解封时不必先查 ID。
			admin.GET("/ip/detail/:ip", ipHandler.Detail)
			admin.DELETE("/ip/bans/:ip", ipHandler.DeleteBan)
			// 备份与恢复：下载的是 gzip JSON 快照；恢复流程见 BackupHandler 注释。
			admin.GET("/system/backups", backupHandler.List)
			admin.POST("/system/backups", backupHandler.Create)
			admin.GET("/system/backups/:name/download", backupHandler.Download)
			admin.DELETE("/system/backups/:name", backupHandler.Delete)
			// 内容导入导出：与上面的全站快照是两回事
			// （见 service.ExportImportService 的说明），不共用路径。
			admin.GET("/system/export", exportHandler.Export)
			admin.POST("/system/import", exportHandler.Import)
			// 路由清单：从 gin 的路由树实时导出，不可能与实现脱节。
			admin.GET("/system/routes", handler.ListRoutes(router))
			admin.GET("/users", adminHandler.ListUsers)
			admin.POST("/users", adminHandler.CreateUser)
			admin.PUT("/users/:id/role", adminHandler.UpdateUserRole)
			admin.PUT("/users/:id", adminHandler.UpdateUser)
			admin.PUT("/users/:id/status", adminHandler.UpdateUserStatus)
			admin.POST("/users/:id/unlock", adminHandler.UnlockUser)
			admin.DELETE("/users/:id", adminHandler.DeleteUser)
			admin.GET("/articles", adminHandler.ListArticles)
			admin.GET("/articles/trash", adminHandler.ListTrashArticles)
			// 批量操作必须注册在 /articles/:id 之前：gin 匹配到
			// /articles/bulk-delete 时会先命中 :id，把它当字符串 id
			// 解析失败返回 400，永远走不到真正的 handler。
			admin.POST("/articles/bulk-delete", adminHandler.BulkDeleteArticles)
			admin.POST("/articles/bulk-status", adminHandler.BulkSetArticleStatus)
			admin.POST("/articles/:id/restore", adminHandler.RestoreArticle)
			admin.DELETE("/articles/:id/purge", adminHandler.PurgeArticle)
			admin.PUT("/articles/:id/status", adminHandler.SetArticleStatus)
			admin.DELETE("/articles/:id", adminHandler.DeleteArticle)
			admin.POST("/tags", adminTagHandler.Create)
			admin.PUT("/tags/:id", adminTagHandler.Update)
			// 合并必须注册在 /tags/:id 之前，理由同文章的 bulk-delete：
			// gin 会先命中 :id，把 "merge" 当数字解析失败直接返回 400。
			admin.POST("/tags/merge", adminTagHandler.Merge)
			admin.DELETE("/tags/:id", adminTagHandler.Delete)
			// 分类层级：create/update 支持 parent_id，delete 会校验
			// 「有子分类/有文章」两种情况并返回可读错误
			admin.POST("/categories", categoryHandler.Create)
			admin.PUT("/categories/:id", categoryHandler.Update)
			admin.DELETE("/categories/:id", categoryHandler.Delete)
			admin.GET("/comments", adminHandler.ListComments)
			admin.DELETE("/comments/:id", adminHandler.DeleteComment)
			// 评论审核：通过 / 驳回。敏感词命中或开启先审后发时，
			// 新评论处于 pending 状态，只有这里能放它公开。
			admin.PUT("/comments/:id/status", adminHandler.SetCommentStatus)
			admin.GET("/comments/pending-count", adminHandler.PendingCommentCount)
			admin.GET("/settings", settingsHandler.Get)
			admin.PUT("/settings", settingsHandler.Update)
			admin.POST("/settings/test-mail", settingsHandler.TestMail)
			admin.GET("/links", linkHandler.ListAdmin)
			admin.POST("/links", linkHandler.Create)
			admin.PUT("/links/:id", linkHandler.Update)
			admin.DELETE("/links/:id", linkHandler.Delete)
			admin.POST("/links/check", linkHandler.CheckAll)
			admin.POST("/links/validate", linkHandler.Validate)
			admin.POST("/links/:id/check", linkHandler.CheckOne)
			admin.GET("/link-applications", linkAppHandler.ListAdmin)
			admin.POST("/link-applications/:id/approve", linkAppHandler.Approve)
			admin.POST("/link-applications/:id/reject", linkAppHandler.Reject)
			admin.DELETE("/link-applications/:id", linkAppHandler.Delete)
			admin.GET("/files", fileHandler.List)
			admin.POST("/files", fileHandler.Upload)
			admin.GET("/files/:id/download", fileHandler.Download)
			admin.DELETE("/files/:id", fileHandler.Delete)
			admin.GET("/sitemap", sitemapHandler.SiteMapData)
			admin.GET("/pages", pageHandler.ListAll)
			admin.POST("/pages", pageHandler.Create)
			admin.GET("/pages/:id", pageHandler.Get)
			admin.PUT("/pages/:id", pageHandler.Update)
			admin.DELETE("/pages/:id", pageHandler.Delete)

			// 系统更新（高危：替换源码 + 重建重启，全程记入系统类操作日志）
			admin.GET("/system/update", updateHandler.Status)
			admin.POST("/system/update/check", updateHandler.Check)
			admin.POST("/system/update/apply", updateHandler.Apply)
			admin.POST("/system/update/rollback", updateHandler.Rollback)
		}
	}

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router}

	// 定时发布必须在起服务之前 Start：否则启动瞬间堆积的到期文章
	// 要等下一个 tick（最多 1 分钟）才发布，而那批文章的发布时间已经过了。
	scheduledPublisher.Start()
	defer scheduledPublisher.Stop()

	go func() {
		log.Printf("server listening on :%s (env=%s)", cfg.Port, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// 优雅停机：容器重启（SIGTERM）时先停止接收新请求并等待在途请求完成。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}
