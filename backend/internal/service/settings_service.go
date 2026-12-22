package service

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shenwei/inkstone/backend/internal/model"
	"gorm.io/gorm"
)

// Setting definitions: key -> description of accepted values.
const (
	SettingAllowRegistration = "allow_registration" // "true"/"false"
	SettingSiteName          = "site_name"          // string
	SettingSiteDescription   = "site_description"   // string
	SettingSiteLogo          = "site_logo"          // image URL, empty = default letter mark
	SettingSiteFavicon       = "site_favicon"       // image URL, empty = default
	SettingNavMenu           = "nav_menu"           // JSON array of menu items
	SettingSidebarWidgets    = "sidebar_widgets"    // JSON array of widgets
	SettingSidebarPosition   = "sidebar_position"   // "right" (default) | "left"
	// 导航栏下滑隐藏（仅前台生效；后台控制台需要常驻导航）。
	// 三个键配合：总开关 + 下滑多少像素后隐藏 + 上滑多少像素后显示。
	// 分成两个距离而不是一个，是为了避免「阈值附近抖动」：
	// 隐藏阈值小、显示阈值大，中间留出一段回差区间，轻微回滚不会让导航反复闪。
	SettingNavbarAutoHide    = "navbar_autohide"      // "true"/"false"，默认 false
	SettingNavbarHideAfterPx = "navbar_hide_after_px" // 向下滚动超过该像素后隐藏，默认 200
	SettingNavbarShowAfterPx = "navbar_show_after_px" // 向上滚动超过该像素后显示，默认 40
	// 站点默认配色主题：访客首次访问（本地没有自己的选择）时使用的色相。
	// 存的是色相角度数字，而非预设 id —— 这样后台可以直接给一个滑块，
	// 也便于日后调整预设而不用迁移历史数据。
	SettingAccentHue       = "accent_hue" // 0-360，默认 250（靛蓝）
	SettingICP             = "site_icp"   // string
	SettingSMTPHost        = "smtp_host"
	SettingSMTPPort        = "smtp_port" // string digits
	SettingSMTPUser        = "smtp_user"
	SettingSMTPPass        = "smtp_pass"
	SettingSMTPFrom        = "smtp_from"         // From header, e.g. "Blog <no-reply@x.com>"
	SettingUploadMaxMB     = "upload_max_mb"     // 文件管理：最大上传大小（MB）
	SettingUploadSpeedKB   = "upload_speed_kb"   // 文件管理：上传限速（KB/s，0=不限）
	SettingDownloadSpeedKB = "download_speed_kb" // 文件管理：下载限速（KB/s，0=不限）

	// 安全防护
	SettingSecurityEnabled      = "security_enabled"       // 主开关
	SettingSecurityLoginMax     = "security_login_max"     // 登录失败次数上限/15 分钟
	SettingSecurityRegisterMax  = "security_register_max"  // 注册次数上限/小时
	SettingSecurityCommentMax   = "security_comment_max"   // 评论次数上限/10 分钟
	SettingSecurityAPIMax       = "security_api_max"       // 单 IP API 请求上限/分钟
	SettingSecurityBlockMinutes = "security_block_minutes" // 触发后封禁时长（分钟）

	// IP 访问记录与自动封禁（后台「IP 管理」页）
	//
	// 这一组与上面的「限流」是两套机制，别混淆：
	//   限流（security_*）是**请求级**拦截：超预算的请求当场 429，不落记录；
	//   IP 封禁（ip_guard_*）是**来源级**拦截：先把访问写进明细表、
	//   按窗口统计，超过阈值就把整个 IP 拉黑，此后连静态资源都进不来。
	// 前者防瞬时刷接口，后者防持续的扫描 / CC。
	SettingIPGuardEnabled   = "ip_guard_enabled"   // 总开关（默认 true：只记录，不自动封）
	SettingIPGuardAutoBan   = "ip_guard_auto_ban"  // 是否启用自动封禁（默认 false：先观察再开）
	SettingIPGuardWindow    = "ip_guard_window"    // 统计窗口（分钟，默认 5）
	SettingIPGuardMax       = "ip_guard_max"       // 窗口内允许的请求数上限（默认 600）
	SettingIPGuardBanMin    = "ip_guard_ban_min"   // 自动封禁时长（分钟，默认 60；0 = 永久）
	SettingIPGuardDays      = "ip_guard_days"      // 访问明细保留天数（默认 7）
	SettingIPGuardWhitelist = "ip_guard_whitelist" // 白名单 IP/CIDR，逗号或换行分隔，永不封禁

	// 邮箱验证码
	SettingEmailCodeOnRegister = "email_code_on_register" // 注册需邮箱验证码
	SettingEmailCodeOnLogin    = "email_code_on_login"    // 登录需邮箱验证码
	SettingEmailCodeTTLMinutes = "email_code_ttl_minutes" // 验证码有效期（分钟）

	// 人机验证（极验第四代行为验证）
	SettingGeetestEnabled    = "geetest_enabled"     // 总开关
	SettingGeetestCaptchaID  = "geetest_captcha_id"  // 极验验证 ID（前台初始化用，非敏感）
	SettingGeetestCaptchaKey = "geetest_captcha_key" // 极验密钥（仅服务端二次验证用，敏感字段）
	SettingGeetestOnLogin    = "geetest_on_login"    // 登录需人机验证
	SettingGeetestOnRegister = "geetest_on_register" // 注册需人机验证
	SettingGeetestOnComment  = "geetest_on_comment"  // 评论/发表需人机验证

	// 人机验证 provider：决定前台加载哪套验证组件、后端走哪条校验链路。
	// 默认 lap：内置默认实例（lap_defaults.go）开箱即用，无需后台配置密钥；
	// 老部署在后台可随时切回 geetest。
	SettingCaptchaProvider = "captcha_provider" // "lap"（默认）| "geetest"

	// 人机验证（Lap —— Cap 的 Cloudflare Workers 分支，工作量证明验证码）
	SettingLapEnabled     = "lap_enabled"      // 总开关
	SettingLapAPIEndpoint = "lap_api_endpoint" // Lap 实例地址（含 siteKey，形如 https://xxx.workers.dev/SITEKEY/）
	SettingLapSiteKey     = "lap_site_key"     // Lap site key（前台 widget 初始化用，非敏感）
	SettingLapSecretKey   = "lap_secret_key"   // Lap secret（仅服务端 siteverify 二次验证用，敏感字段）
	SettingLapResolveIP   = "lap_resolve_ip"   // DNS 覆盖：访问 Lap 实例时拨号固定 IP（本机 DNS 被污染时填真实 IP）
	SettingLapHTTPProxy   = "lap_http_proxy"   // HTTP 代理：服务器无法直连 Lap 实例时经代理访问（形如 http://127.0.0.1:7897，生产留空）
	SettingLapOnLogin     = "lap_on_login"     // 登录需人机验证
	SettingLapOnRegister  = "lap_on_register"  // 注册需人机验证
	SettingLapOnComment   = "lap_on_comment"   // 评论/发表需人机验证

	// 人机验证（POW —— 自研工作量证明，零外部依赖，服务器/本机通用）
	SettingPowEnabled    = "pow_enabled"     // 总开关（默认 false，后台按需开启）
	SettingPowDifficulty = "pow_difficulty"  // 难度：答案哈希前导零个数（十六进制位，1-6，越大越难；默认 4）
	SettingPowTTLMinutes = "pow_ttl_minutes" // 挑战有效期（分钟，1-60；默认 10）
	SettingPowOnLogin    = "pow_on_login"    // 登录需人机验证
	SettingPowOnRegister = "pow_on_register" // 注册需人机验证
	SettingPowOnComment  = "pow_on_comment"  // 评论/发表需人机验证
	// POW v2：本地资源参数（签发时快照进挑战，服务端只校验一次）
	//
	// 这两个参数的取舍由实测标定决定（见 pow_calibrate_test.go）：
	// 建表是「每挑战一次」的开销，而服务端每次校验都要重建一遍表；
	// 轮数则乘在每一个候选 nonce 上，客户端要付 16^difficulty 次、服务端只付 1 次。
	// 也就是说 memoryMB 的成本几乎全压在服务端，却几乎不增加攻击者的搜索成本。
	//
	// 实测（difficulty=4，每次 40 个挑战取均值）：
	//   8MB / 4 轮：服务端 2.09 ms，客户端 ~60 ms
	//   1MB / 12 轮：服务端 0.22 ms（快 9.7 倍），客户端 ~60 ms，且攻击者每个
	//                候选的成本从 5 次 SHA-256 提高到 13 次（贵 2.6 倍）
	// 因此默认值取「小表 + 多轮」：服务端更便宜、攻击者更贵。
	SettingPowMemoryMB  = "pow_memory_mb"  // 内存表大小 MB（1-32，默认 1）：建表开销几乎全落在服务端，不宜调大
	SettingPowRounds    = "pow_rounds"     // 表查找-混合轮数（1-16，默认 12）：每轮一次随机查表 + 一次 SHA-256，是攻击者每次尝试的真实成本
	SettingPowMinEvents = "pow_min_events" // 需采集的本地交互事件数（0-10，默认 3；0=关闭 signal 校验）。注意：signal 只是 UX 门槛，不构成对机器人的防护

	// 站点外观
	SettingSiteWallpaper    = "site_wallpaper"    // 全站壁纸图片地址
	SettingWallpaperOpacity = "wallpaper_opacity" // 壁纸不透明度（0-100）
	SettingWallpaperBlur    = "wallpaper_blur"    // 壁纸模糊（px）
	// 壁纸遮罩强度（0-100）：壁纸之上再铺一层「暗化/亮化」纯色，
	// 使文字与半透明卡片在图上也保持可读。0 = 不加遮罩。
	SettingWallpaperOverlay = "wallpaper_overlay"
	// 壁纸饱和度（0-200，默认 100）：低于 100 去色显灰调，高于 100 更浓艳；
	// 0 相当于纯灰度，适合花花绿绿的壁纸压住干扰。
	SettingWallpaperSaturate = "wallpaper_saturate"
	SettingArticleSidebar    = "article_sidebar" // 文章页是否显示侧边栏："true"/"false"

	// 站点状态
	SettingMaintenanceMode = "maintenance_mode" // "true"/"false" 全站维护（关闭）模式

	// 友链自助申请（默认开放，后台审核）
	SettingFriendApplyEnabled = "friend_apply_enabled" // "true"/"false" 前台开放友链自助申请

	// 友情链接页面显示内容（后台 → 安全防护旁边的友链管理页编辑，/site-config 下发）
	SettingFriendLinksTitle = "friend_links_title" // 页面标题（默认「友情链接」）
	SettingFriendLinksIntro = "friend_links_intro" // 页面介绍文案（空 = 不显示介绍段）

	// 评论治理
	SettingCommentAudit    = "comment_audit"     // "true"/"false" 开启后评论需管理员审核才公开（默认 false）
	SettingCommentWords    = "comment_words"     // 敏感词表，换行或逗号分隔；命中则转人工审核而非直接拒绝
	SettingCommentNotify   = "comment_notify"    // "true"/"false" 有新评论时邮件通知文章作者
	SettingCommentMaxDepth = "comment_max_depth" // 嵌套回复最大层级（默认 3，前端按此渲染缩进）
	// 游客（未登录访客）评论，默认全部关闭。
	// guest_comment 与 comment_audit 的区别：后者管"要不要先审"，
	// 这个管"允不允许发"。
	SettingGuestComment      = "guest_comment"       // "true"/"false" 是否允许未登录访客发表评论（默认 false）
	SettingGuestCommentFree  = "guest_comment_free"  // "true"/"false" 游客评论是否免于先审后发（默认 false）
	SettingGuestCommentEmail = "guest_comment_email" // "true"/"false" 游客评论是否必填邮箱（默认 false）

	// 元旦进入特效：元旦期间访客进入站点时播放的节日特效。
	// enabled 控制总开关（默认开启）；mode=auto 仅在元旦窗口（12/31-1/1，北京时间）
	// 自动展示，mode=always 则任意时间进入都展示（方便自测或长期渲染节日氛围）。
	SettingNewYearEffectEnabled = "new_year_effect_enabled" // "true"/"false"，默认 true
	SettingNewYearEffectMode    = "new_year_effect_mode"    // "auto"（默认）| "always"
)

// 元旦进入特效的展示时机取值。
const (
	NewYearEffectModeAuto   = "auto"
	NewYearEffectModeAlways = "always"
)

var settingDefaults = map[string]string{
	SettingAllowRegistration: "true",
	SettingSiteName:          "InkStone",
	SettingSiteDescription:   "InkStone — 现代化多用户博客系统",
	SettingSiteLogo:          "",
	SettingSiteFavicon:       "",
	SettingNavMenu:           "[]",
	SettingSidebarWidgets:    "[]",
	SettingSidebarPosition:   "right",
	SettingNavbarAutoHide:    "false",
	SettingNavbarHideAfterPx: "200",
	SettingNavbarShowAfterPx: "40",
	SettingAccentHue:         "250",
	SettingICP:               "",
	SettingSMTPHost:          "",
	SettingSMTPPort:          "465",
	SettingSMTPUser:          "",
	SettingSMTPPass:          "",
	SettingSMTPFrom:          "",
	SettingUploadMaxMB:       "50",
	SettingUploadSpeedKB:     "0",
	SettingDownloadSpeedKB:   "0",

	SettingSecurityEnabled:      "true",
	SettingSecurityLoginMax:     "30",
	SettingSecurityRegisterMax:  "20",
	SettingSecurityCommentMax:   "30",
	SettingSecurityAPIMax:       "600",
	SettingSecurityBlockMinutes: "15",

	// IP 访问记录：默认开启记录、默认**关闭**自动封禁。
	// 默认不封是有意的——谁都不希望升级完第二天发现搜索引擎爬虫
	// 或自家 RSS 阅读器被自己站点封了。运维先在列表里看清楚常态流量，
	// 再打开自动封禁并把阈值调到常态之上。
	SettingIPGuardEnabled:   "true",
	SettingIPGuardAutoBan:   "false",
	SettingIPGuardWindow:    "5",
	SettingIPGuardMax:       "600",
	SettingIPGuardBanMin:    "60",
	SettingIPGuardDays:      "7",
	SettingIPGuardWhitelist: "",

	// 评论治理默认值：默认不审核（个人博客敞开发言更自然），敏感词为空，
	// 通知关闭（避免 SMTP 未配置时尝试发信刷错误日志）。
	SettingCommentAudit:    "false",
	SettingCommentWords:    "",
	SettingCommentNotify:   "false",
	SettingCommentMaxDepth: "3",

	// 游客评论默认全关：默认状态与升级前完全一致（未登录只能看不能发），
	// 部署方升级后不会因为"多了一个功能"而突然收到垃圾评论。
	SettingGuestComment:      "false",
	SettingGuestCommentFree:  "false",
	SettingGuestCommentEmail: "false",

	// 元旦进入特效：默认开启，但 auto 模式只在元旦窗口内展示，平时对访客零打扰。
	SettingNewYearEffectEnabled: "true",
	SettingNewYearEffectMode:    NewYearEffectModeAuto,

	SettingEmailCodeOnRegister: "false",
	SettingEmailCodeOnLogin:    "false",
	SettingEmailCodeTTLMinutes: "10",

	SettingGeetestEnabled:    "false",
	SettingGeetestCaptchaID:  "",
	SettingGeetestCaptchaKey: "",
	SettingGeetestOnLogin:    "false",
	SettingGeetestOnRegister: "false",
	SettingGeetestOnComment:  "false",

	SettingCaptchaProvider: "lap",
	// Lap 零配置开箱即用：内置默认实例 + 登录场景默认开启人机验证
	SettingLapEnabled:     "true",
	SettingLapAPIEndpoint: "",
	SettingLapSiteKey:     "",
	SettingLapSecretKey:   "",
	SettingLapResolveIP:   "",
	SettingLapHTTPProxy:   "",
	SettingLapOnLogin:     "true",
	SettingLapOnRegister:  "false",
	SettingLapOnComment:   "false",

	// POW 默认关闭（零外部依赖，但需要后台显式开启；场景默认与 lap 对称）
	SettingPowEnabled:    "false",
	SettingPowDifficulty: "4",
	SettingPowTTLMinutes: "10",
	SettingPowOnLogin:    "true",
	SettingPowOnRegister: "false",
	SettingPowOnComment:  "false",
	// POW v2 本地资源参数：默认 1MB 表 + 12 轮查找 + 3 个交互事件。
	// 「小表 + 多轮」的依据见上面的标定注释与 pow_calibrate_test.go：
	// 表大小几乎只增加服务端成本，轮数才真正抬高攻击者的每次尝试成本。
	SettingPowMemoryMB:  "1",
	SettingPowRounds:    "12",
	SettingPowMinEvents: "3",

	SettingSiteWallpaper:    "",
	SettingWallpaperOpacity: "100",
	SettingWallpaperBlur:    "0",
	// 默认不加遮罩、不做去色：保持与升级前完全一致的观感，
	// 由部署方按自己的壁纸明暗在后台调。
	SettingWallpaperOverlay:   "0",
	SettingWallpaperSaturate:  "100",
	SettingArticleSidebar:     "true",
	SettingMaintenanceMode:    "false",
	SettingFriendApplyEnabled: "true",
	SettingFriendLinksTitle:   "友情链接",
	SettingFriendLinksIntro:   "",
}

// jsonSettingKeys hold JSON arrays; they are decoded before leaving the API.
var jsonSettingKeys = map[string]bool{
	SettingNavMenu:        true,
	SettingSidebarWidgets: true,
}

func decodeJSONSetting(value string) any {
	if value == "" {
		return []any{}
	}
	var out any
	if err := json.Unmarshal([]byte(value), &out); err != nil {
		return []any{}
	}
	return out
}

// maskKeys are never exposed through the public API.
var maskKeys = map[string]bool{
	SettingSMTPPass:          true,
	SettingGeetestCaptchaKey: true,
	SettingLapSecretKey:      true,
}

// publicHiddenPrefixes 是一整组都不下发给访客的设置前缀。
//
// 为什么不逐个列 key：IP 封禁这一组的成员还会增加（阈值、窗口、保留期…），
// 每加一个都要记得回来改白名单，漏一次就是把防护参数永久暴露给匿名访客。
// 按前缀过滤，新增成员自动继承「不公开」。
//
// 与 maskKeys 的区别：maskKeys 是「密钥」，后台也只给 _set 布尔值；
// 这里的值后台必须能看到并编辑。而访客站一个都用不上——
// 尤其 ip_guard_whitelist：把内网网段与运维固定出口 IP 暴露出去，
// 等于免费告诉对方「从哪些地址打过来不会被封」。
var publicHiddenPrefixes = []string{"ip_guard_"}

// lapHiddenKeys 是后台不再展示的 Lap 技术配置（自托管场景仍可通过 DB /
// 环境变量覆盖）。Update 对它们做「空值保持原值」保护：任何渠道（含后台
// 误操作/API 直调）提交空串都不会把已配置的自托管值清空——配置丢失时
// 系统回退 lap_defaults.go 的内置默认实例，不会把人机验证打挂。
var lapHiddenKeys = map[string]bool{
	SettingLapAPIEndpoint: true,
	SettingLapSiteKey:     true,
	SettingLapResolveIP:   true,
	SettingLapHTTPProxy:   true,
}

type SettingsService struct {
	db *gorm.DB

	mu        sync.RWMutex
	cache     map[string]string
	cacheTime time.Time

	// onUpdate 是「设置保存后」的旁路通知，用于让别的服务的本地缓存
	// 立刻失效。IPGuardService 自己缓存了阈值（每请求都要用，不能每次都
	// 反序列化整张设置表），如果不通知，运维改完阈值要等最多 10 秒才生效，
	// 调阈值时这个延迟会让人以为「设置没保存」。
	onUpdateMu sync.RWMutex
	onUpdate   []func()
}

func NewSettingsService(db *gorm.DB) *SettingsService {
	return &SettingsService{db: db}
}

// OnUpdate 注册设置变更回调（在 Update 成功、缓存清空之后同步调用）。
func (s *SettingsService) OnUpdate(fn func()) {
	if s == nil || fn == nil {
		return
	}
	s.onUpdateMu.Lock()
	s.onUpdate = append(s.onUpdate, fn)
	s.onUpdateMu.Unlock()
}

func (s *SettingsService) notifyUpdate() {
	s.onUpdateMu.RLock()
	fns := make([]func(), len(s.onUpdate))
	copy(fns, s.onUpdate)
	s.onUpdateMu.RUnlock()
	for _, fn := range fns {
		fn()
	}
}

// All returns every known setting, applying defaults for unset keys.
func (s *SettingsService) All() (map[string]string, error) {
	if s == nil || s.db == nil {
		// 未装配数据库（单测/极端启动顺序）：返回内置默认，绝不 panic
		return copyMap(settingDefaults), nil
	}
	s.mu.RLock()
	fresh := time.Since(s.cacheTime) < 30*time.Second
	cache := s.cache
	s.mu.RUnlock()

	if fresh && cache != nil {
		return copyMap(cache), nil
	}

	rows := []model.Setting{}
	if err := s.db.Find(&rows).Error; err != nil {
		return nil, err
	}
	values := make(map[string]string, len(settingDefaults))
	for k, v := range settingDefaults {
		values[k] = v
	}
	for _, row := range rows {
		values[row.Key] = row.Value
	}

	s.mu.Lock()
	s.cache = values
	s.cacheTime = time.Now()
	s.mu.Unlock()

	return copyMap(values), nil
}

// Get returns one setting value (with default fallback).
func (s *SettingsService) Get(key string) (string, error) {
	all, err := s.All()
	if err != nil {
		return "", err
	}
	return all[key], nil
}

// IntValue reads a numeric setting, falling back to fallback on parse errors.
func (s *SettingsService) IntValue(key string, fallback int) int {
	v, err := s.Get(key)
	if err != nil || v == "" {
		return fallback
	}
	n := 0
	neg := false
	// 超长数字串直接视为配置异常：int 溢出会回绕成负数或乱值，
	// 虽然上层对 POW/限流参数都有 clamp 兜底，但在这里挡掉更干净。
	const maxDigits = 18
	for i, ch := range v {
		if i == 0 && ch == '-' {
			neg = true
			continue
		}
		if ch < '0' || ch > '9' {
			return fallback
		}
		digitCount := i
		if neg {
			digitCount = i - 1
		}
		if digitCount >= maxDigits {
			return fallback
		}
		n = n*10 + int(ch-'0')
	}
	if neg {
		n = -n
	}
	return n
}

// BoolValue reads a boolean setting ("true"/"false").
func (s *SettingsService) BoolValue(key string, fallback bool) bool {
	v, err := s.Get(key)
	if err != nil || v == "" {
		return fallback
	}
	return v == "true"
}

// AllowRegistration reports whether open registration is enabled.
func (s *SettingsService) AllowRegistration() bool {
	v, err := s.Get(SettingAllowRegistration)
	if err != nil {
		return true
	}
	return v == "true"
}

// Update persists a partial settings object (JSON body) and invalidates cache.
// Empty smtp_pass means "keep the stored password".
func (s *SettingsService) Update(payload map[string]any) error {
	for key, raw := range payload {
		if _, known := settingDefaults[key]; !known {
			continue
		}
		value, err := marshalValue(raw)
		if err != nil {
			return NewValidationError("设置项 " + key + " 值无效")
		}
		// 敏感字段（SMTP 密码 / 各类密钥）的空白值表示「保持原值不变」，
		// 避免用户在后台清空输入框时误删已保存的密钥。
		if maskKeys[key] && strings.TrimSpace(value) == "" {
			continue
		}
		// Lap 隐藏技术配置同样做空值保护：后台已不展示这些字段，任何
		// 空串提交都视为「无变更」，绝不清空已配置的自托管值。
		if lapHiddenKeys[key] && strings.TrimSpace(value) == "" {
			continue
		}
		// 节日特效展示时机只接受两个已知取值，非法值回退 auto，避免写入
		// 前端无法识别的模式导致开关语义漂移。
		if key == SettingNewYearEffectMode && value != NewYearEffectModeAuto && value != NewYearEffectModeAlways {
			value = NewYearEffectModeAuto
		}
		// 侧边栏「自定义 HTML」小工具会被前台直接 innerHTML 注入到每个访客
		// 页面，必须在写入前消毒（这是设置项里唯一的 HTML 通道）。
		if key == SettingSidebarWidgets {
			sanitized, err := sanitizeSidebarWidgets(value)
			if err != nil {
				return NewValidationError("侧边栏小工具配置格式无效")
			}
			value = sanitized
		}
		setting := model.Setting{Key: key, Value: value, UpdatedAt: time.Now()}
		if err := s.db.Save(&setting).Error; err != nil {
			return err
		}
	}
	s.mu.Lock()
	s.cacheTime = time.Time{}
	s.mu.Unlock()
	// 通知订阅者（IPGuardService 的阈值快照、白名单等）立即重读
	s.notifyUpdate()
	return nil
}

// sanitizeSidebarWidgets 净化侧边栏小工具 JSON 里的 HTML 内容。
//
// 只处理 type=="html" 的条目（其余类型是纯文本/URL 字段，不走 innerHTML）；
// 非数组或非法 JSON 时返回错误，避免把坏数据写进设置表。
func sanitizeSidebarWidgets(value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return value, nil
	}
	var widgets []map[string]any
	if err := json.Unmarshal([]byte(value), &widgets); err != nil {
		return "", err
	}
	changed := false
	for _, w := range widgets {
		typ, _ := w["type"].(string)
		if typ != "html" {
			continue
		}
		content, ok := w["content"].(string)
		if !ok || content == "" {
			continue
		}
		if sanitized := SanitizeWidgetHTML(content); sanitized != content {
			w["content"] = sanitized
			changed = true
		}
	}
	if !changed {
		// 内容没变时原样返回，保持存储格式稳定
		return value, nil
	}
	raw, err := json.Marshal(widgets)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// Public returns non-sensitive settings for the frontend.
func (s *SettingsService) Public() (map[string]any, error) {
	all, err := s.All()
	if err != nil {
		return nil, err
	}
	out := make(map[string]any, len(all))
	for k, v := range all {
		if maskKeys[k] {
			continue
		}
		// IP 封禁这组参数与白名单不下发给访客（见 publicHiddenPrefixes）
		if hasPublicHiddenPrefix(k) {
			continue
		}
		if jsonSettingKeys[k] {
			out[k] = decodeJSONSetting(v)
			continue
		}
		if k == SettingAllowRegistration {
			out[k] = v == "true"
			continue
		}
		// 前台要据这些开关直接决定渲染（是否显示游客表单、是否提示"待审核"），
		// 下发布尔值而不是字符串 "false" —— 字符串在 JS 里是真值，
		// 前端若写成 if (cfg.guest_comment) 会永远为真。
		if k == SettingGuestComment || k == SettingGuestCommentFree || k == SettingGuestCommentEmail {
			out[k] = v == "true"
			continue
		}
		// 元旦进入特效开关必须是布尔值：前端用 checked={enabled} / if (enabled) 判断，
		// 字符串 "false" 在 JS 里是真值，会把关闭误判成开启。
		if k == SettingNewYearEffectEnabled {
			out[k] = v == "true"
			continue
		}
		// 导航自动隐藏：开关下发布尔值、两个距离下发数字，
		// 理由同上 —— 前端要直接拿来做比较与阈值判断，
		// 字符串 "200" > 150 会得到 true（字符串比较），数值才不会出错。
		if k == SettingNavbarAutoHide {
			out[k] = v == "true"
			continue
		}
		if k == SettingNavbarHideAfterPx || k == SettingNavbarShowAfterPx || k == SettingAccentHue {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				out[k] = n
			} else {
				out[k] = settingDefaults[k]
			}
			continue
		}
		out[k] = v
	}
	return out, nil
}

// AdminView returns settings for the admin console. The SMTP password is
// never returned; callers rely on smtp_pass_set to know if one is stored.
func (s *SettingsService) AdminView() (map[string]any, error) {
	all, err := s.All()
	if err != nil {
		return nil, err
	}
	out := make(map[string]any, len(all))
	for k, v := range all {
		// 敏感字段（SMTP 密码 / 各类密钥）不下发原值，只告知是否已设置
		if maskKeys[k] {
			out[k+"_set"] = v != ""
			continue
		}
		if jsonSettingKeys[k] {
			out[k] = decodeJSONSetting(v)
			continue
		}
		if k == SettingAllowRegistration {
			out[k] = v == "true"
			continue
		}
		// 与 Public() 保持一致：后台也拿到布尔值，设置页才能用受控开关
		// （字符串 "false" 在 JS 里为真，复选框会显示成勾选状态）。
		if k == SettingGuestComment || k == SettingGuestCommentFree || k == SettingGuestCommentEmail {
			out[k] = v == "true"
			continue
		}
		// 元旦进入特效开关：与 Public() 一致，后台设置页拿到布尔值才能绑定受控开关。
		if k == SettingNewYearEffectEnabled {
			out[k] = v == "true"
			continue
		}
		// 导航自动隐藏同样要做类型转换：设置页用受控 checkbox + number input，
		// 拿到字符串会让 checked / value 绑定的类型不一致。
		if k == SettingNavbarAutoHide {
			out[k] = v == "true"
			continue
		}
		if k == SettingNavbarHideAfterPx || k == SettingNavbarShowAfterPx || k == SettingAccentHue {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				out[k] = n
			} else {
				out[k] = settingDefaults[k]
			}
			continue
		}
		out[k] = v
	}
	return out, nil
}

func copyMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// hasPublicHiddenPrefix 报告该 key 是否属于「不对外公开」的运维参数组。
func hasPublicHiddenPrefix(key string) bool {
	for _, p := range publicHiddenPrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

func marshalValue(raw any) (string, error) {
	switch v := raw.(type) {
	case string:
		return v, nil
	case bool:
		if v {
			return "true", nil
		}
		return "false", nil
	case []any, map[string]any:
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(b), nil
	default:
		b, err := json.Marshal(raw)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
}
