package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv       string
	Port         string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	JWTSecret    string
	AccessTTL    time.Duration
	RefreshTTL   time.Duration
	RememberTTL  time.Duration
	FrontendURL  string
	AdminURL     string
	PublicAPIURL string
	UploadDir    string
	FilesDir     string

	// SessionCookieName 后端读取会话 Cookie 时使用的名字。
	//
	// 前缀必须是 __Host-：该前缀由浏览器强制校验（Secure + Path=/ + 无
	// Domain 属性），反代/子域无法用 Set-Cookie 覆盖本 Cookie，
	// 等于免费拿到一层 Cookie 投毒/Session fixation 防护。
	// http 开发环境浏览器会静默丢弃带该前缀的 Cookie，故 SessionCookieInsecure
	// 为 true 时自动降级为不带前缀的名字。
	SessionCookieName string
	// SessionCookieInsecure 表示本次运行允许 __Host- 前缀降级（本地 http 开发用）。
	// 生产（APP_ENV=production）必须为 false，否则前缀保护失效。
	SessionCookieInsecure bool

	// ImageMaxEdge 原图最大边长（像素），0 或负数表示不压缩原图，默认 2560。
	// 上传图片任一边超过该值时等比压缩到该值以内再落盘。
	ImageMaxEdge int
	// ImageThumbEdge 缩略图最大边长（像素），默认 320。
	// 上传图片时同步生成 _thumb 后缀的缩略图；设为 0 表示关闭缩略图生成。
	ImageThumbEdge int

	// TrustedProxies 是允许其转发头（X-Forwarded-For / X-Real-IP）被采信的
	// 代理网段（CIDR）。只有直连对端落在这些网段内，转发头才会被用来判定
	// 访客 IP——否则一律用 TCP 对端地址。默认覆盖本机与 RFC1918 私网，即
	// 「同机 / 同容器网络的 Nginx 反代」这一标准部署；公网直连部署时伪造的
	// XFF 不会被采信。可用 TRUSTED_PROXIES 覆盖（逗号分隔 CIDR）。
	TrustedProxies []string

	// 在线更新系统（后台「系统更新」页）
	UpdateEnabled bool // 总开关（UPDATE_ENABLED）
	// UpdateManualOnly 关闭后台的一键更新与回滚，页面只提示「有新版本」
	// （UPDATE_MANUAL_ONLY，默认 true）。开启时 apply / rollback 接口直接
	// 返回 403，更新由运维在服务器上手动执行；检查更新（check）不受影响，
	// 否则连「有没有新版本」都无从提示。
	// 只有显式设置 UPDATE_MANUAL_ONLY=false 才会恢复一键更新能力。
	UpdateManualOnly bool

	UpdateRepoURL     string // 上游仓库（UPDATE_REPO_URL）
	UpdateBranch      string // 跟踪分支（UPDATE_BRANCH）
	UpdateSource      string // 更新源类型：commits（默认：提交+源码包）/ releases（GitHub Releases+镜像包）
	UpdateReleasesAPI string // Releases 最新版本接口模板（默认 {UPDATE_GITHUB_API}/repos/{owner}/{name}/releases/latest）
	UpdateImageAsset  string // 镜像包资产名匹配（正则；默认 inkstone-images-.*\.tar$）
	UpdateImageMaxMB  int64  // 镜像包大小上限（MB，默认 2048）
	UpdateChecksum    string // 期望的下载内容 SHA-256（十六进制，可空）。非空则强制校验，不一致直接拒绝安装
	UpdateVersionFile string // 部署版本记录文件（默认自动探测 data/deployed-version.json）
	UpdateComposeFile string // 镜像更新使用的 compose 文件（默认自动探测）
	UpdateMirror      string // 源码包镜像地址模板，支持 {repo} {owner} {name} {ref} {commit} {short} 占位
	// UpdateImageMirror 是**镜像包**的加速前缀（UPDATE_IMAGE_MIRROR）。
	//
	// 与 UpdateMirror 的区别：那个是完整模板、只用于源码包（含
	// archive/{commit}.tar.gz 路径），这个是纯前缀，套在 Release 资产
	// 的完整地址前面（如 https://gh-proxy.com/https://github.com/...）。
	// 留空表示直连 GitHub。
	UpdateImageMirror  string
	UpdateGitHubAPI    string // GitHub API 基址，内网镜像可指向自建代理
	UpdateCommitsAPI   string // 提交列表 JSON 接口模板（自建更新服务器）
	UpdateLatestAPI    string // 「仅返回最新 commit」的接口模板（自建更新服务器）
	UpdateCompareAPI   string // 提交对比 JSON 接口模板（自建更新服务器）
	UpdateToken        string // 私有仓库 / 提额用的 token
	UpdateSourceDir    string // 待替换的源码目录（默认自动探测仓库根）
	UpdateDir          string // 更新工作目录（源码包、备份、状态文件）
	UpdateDeployedFile string // 部署记录文件路径（默认自动探测 data/deployed-commit.json）
	UpdateRemote       string // git remote 名：写入待更新清单，供宿主代理脚本使用
	UpdateWaitingAgent bool   // true=替换源码后等待宿主代理重建；false=本机直接重建
	// AllowPrivateHosts 放开对更新/镜像地址的内网访问限制。
	//
	// 默认 false：下载链路会校验实际拨号地址，拒绝回环/私网/链路本地
	// （含云元数据 169.254.169.254）等。理由是下载地址可能来自上游 API
	// 响应（Release 资产的 browser_download_url）或第三方镜像，一旦上游被
	// 污染/中间人，就能借更新通道让后端请求内网服务。
	//
	// 只在「更新源就是内网自建服务器」时置为 true，并清楚这会关掉上述防护。
	AllowPrivateHosts bool

	// DisableCaptcha 是应急总开关（INKSTONE_DISABLE_CAPTCHA）。
	//
	// 存在的理由：人机验证依赖外部服务（lap 的 CF Workers 实例 / 极验），
	// 这些服务故障时全站无人能登录，而管理员自己也可能登不进后台去关设置
	// ——死锁。这个环境变量是逃生舱：绕过 cfg 与后台设置，直接让所有验证
	// 通过。与后台的 captcha_provider 设置是两层，互不影响。
	//
	// 安全代价明确（会关掉全部人机验证），所以：
	//   - 只在启动日志里醒目告警，不静默；
	//   - 仅在「外部验证服务不可用」时短暂使用，恢复后立即取消。
	DisableCaptcha bool
}

// defaultUpdateMirror 是默认源码包镜像：gh-proxy 的格式是「代理前缀 + 完整 GitHub 地址」，
// 不能写成 /{owner}/{name}/archive/...（实测 404，会导致每次都退到 codeload，
// 而 codeload 在国内通常不可达）。
const defaultUpdateMirror = "https://gh-proxy.com/https://github.com/{owner}/{name}/archive/{commit}.tar.gz"

// defaultImageMirror 是默认镜像包加速前缀，格式与 defaultUpdateMirror 一致。
//
// 为什么镜像包需要单独的开关：它的下载地址来自 Release API 的
// browser_download_url，不经过 UPDATE_MIRROR（那是源码包的模板），
// 因此国内服务器上 releases 模式一直是在直连 GitHub 拉 265 MB 的包。
//
// 前缀可以留空（UPDATE_IMAGE_MIRROR= 或 none）表示直连，此时若下载失败，
// 会退到直连地址重试。
const defaultImageMirror = "https://gh-proxy.com"

// UpdateSource 类型：commits 是历史行为（对比提交 + 下载源码包替换源码）；
// releases 走 GitHub Releases（版本号 + 发布说明 + 镜像包资产）。
const (
	UpdateSourceCommits  = "commits"
	UpdateSourceReleases = "releases"
)

// defaultImageAssetPattern 匹配发布资产里的镜像包文件名。
// 约定：inkstone-images-<tag>.tar（如 inkstone-images-v1.28.0.tar）。
const defaultImageAssetPattern = `inkstone-images-.*\.tar$`

// defaultImageMaxMB 镜像包大小上限：镜像包含前后端两个镜像，2G 足够且防呆。
const defaultImageMaxMB int64 = 2048

// normalizeUpdateSource 归一化更新源配置：空值按默认 commits，未知值也回落，
// 避免拼写错误把整套更新系统静默变成另一套语义。
func normalizeUpdateSource(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case UpdateSourceReleases:
		return UpdateSourceReleases
	default:
		return UpdateSourceCommits
	}
}

// normalizeImageMirror 归一化镜像包加速前缀。
//
// 允许用 none/off/direct/0 显式关闭加速退回直连——国内加速服务本身也会挂，
// 那时运维需要一个不改代码就能切回直连的开关。去掉结尾斜杠，避免拼出
// 「https://x.com//https://github.com/...」这种双斜杠地址。
func normalizeImageMirror(raw string) string {
	v := strings.TrimSpace(raw)
	switch strings.ToLower(v) {
	case "none", "off", "direct", "0", "false":
		return ""
	}
	return strings.TrimRight(v, "/")
}

func getEnvInt(key string, fallback int64) int64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

// getEnvIntAllowZero 解析「0 是合法语义」的非负整数环境变量。
//
// 与 getEnvInt 的差别只在 0：显式写 0 表示「关闭该功能」（如
// INKSTONE_IMAGE_THUMB_EDGE=0 关闭缩略图生成），必须与「未配置」区分开。
// 负值、非数字一律回落默认值，避免拼写错误把功能静默关掉。
func getEnvIntAllowZero(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

// 会话 Cookie 的两个候选名字。
//
// 生产用带 __Host- 前缀的名字：浏览器只接受 Secure + Path=/ 且不带 Domain
// 的此类 Cookie，于是「用子域或其他路径覆盖会话」这条攻击路径被浏览器
// 自己封死。开发环境走 http://localhost，带前缀的 Cookie 会被浏览器直接
// 丢弃（表现为「登录成功但刷新即掉线」），因此必须降级成普通名字。
const (
	SessionCookieNameSecure   = "__Host-inkstone_session"
	SessionCookieNameInsecure = "inkstone_session"
)

// SessionCookieName 按运行环境返回应使用的会话 Cookie 名。
func SessionCookieName(insecure bool) string {
	if insecure {
		return SessionCookieNameInsecure
	}
	return SessionCookieNameSecure
}

// defaultTrustedProxies 是未显式配置 TRUSTED_PROXIES 时采信的代理网段。
//
// 只包含本机与私网：标准部署是同一台机器（或同一个 compose 网络）里的
// Nginx 反代，直连对端必然落在这些网段内。反向的取舍是——公网直连部署时
// 对端是公网地址，不在名单里，于是客户端自带的 X-Forwarded-For 被忽略，
// 限流无法被伪造头绕过。这正是我们要的默认行为。
var defaultTrustedProxies = []string{
	"127.0.0.0/8",    // IPv4 本机
	"::1/128",        // IPv6 本机
	"10.0.0.0/8",     // RFC1918
	"172.16.0.0/12",  // RFC1918（含 Docker 默认网段 172.17/16）
	"192.168.0.0/16", // RFC1918
	"fc00::/7",       // IPv6 ULA
}

// parseTrustedProxies 解析 TRUSTED_PROXIES（逗号分隔 CIDR）。空串用默认值；
// 显式写成 "none" 表示「不信任任何代理」，一律按 TCP 对端判定。
func parseTrustedProxies(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return append([]string(nil), defaultTrustedProxies...)
	}
	if strings.EqualFold(raw, "none") {
		return nil
	}
	out := make([]string, 0, 4)
	for _, part := range strings.Split(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return append([]string(nil), defaultTrustedProxies...)
	}
	return out
}

// insecureJWTSecrets 是仓库里出现过的占位密钥。它们公开在源码与文档里，
// 任何读过仓库的人都能拿它们签发任意用户（含 admin）的令牌。
var insecureJWTSecrets = map[string]bool{
	"dev-only-secret-change-in-production": true,
	"change_me_64_char_random_string":      true,
}

// InsecureSecretReason 报告生产环境下 JWT 密钥不安全的理由；密钥可用时返回空串。
//
// 两类值出现在生产环境都等于「登录体系形同虚设」：
//   - 占位密钥：仓库里公开的字符串，任何人都能伪造管理员令牌；
//   - 短密钥（< 32 字节）：可被离线爆破，同样能伪造。
//
// 开发环境不校验：本地起服务不该被密钥长度挡住。生产环境由 main 直接拒绝启动
// ——这里刻意不做成「只打 warning」，因为 warning 会被淹没在启动日志里，
// 而站点看起来一切正常。
func (c *Config) InsecureSecretReason() string {
	if !strings.EqualFold(c.AppEnv, "production") {
		return ""
	}
	secret := strings.TrimSpace(c.JWTSecret)
	if secret == "" || insecureJWTSecrets[secret] {
		return "JWT_SECRET 仍是仓库内置的占位值，任何人都能用它伪造管理员登录令牌"
	}
	if len(secret) < 32 {
		return fmt.Sprintf("JWT_SECRET 只有 %d 个字符，短密钥容易被离线爆破", len(secret))
	}
	return ""
}

func Load() *Config {
	filesDir := getEnv("FILES_DIR", "./data/files")
	uploadDir := getEnv("UPLOAD_DIR", "./data/uploads")
	explicitSource := strings.TrimSpace(os.Getenv("UPDATE_SOURCE_DIR"))
	sourceDir := explicitSource
	if sourceDir == "" {
		sourceDir = DetectRepoRoot()
	}
	updateDir := strings.TrimSpace(os.Getenv("UPDATE_DIR"))
	if updateDir == "" {
		if explicitSource != "" {
			// 显式指定了源码目录时，更新目录跟着它走：否则相对路径会把镜像包、
			// 备份与待更新清单写到「进程工作目录」下，与宿主代理查找的位置对不上。
			updateDir = filepath.Join(explicitSource, "data", "update")
		} else {
			// 与上传目录同处一个数据卷：容器内是 /app/data/update；
			// 生产编排再把它绑定到宿主 ./data/update，宿主更新代理才读得到待更新清单。
			updateDir = filepath.Join(filepath.Dir(filepath.Clean(uploadDir)), "update")
		}
	}
	appEnv := getEnv("APP_ENV", "development")
	// Cookie 前缀是否可降级：只有非生产环境才允许。
	// 生产必须用 __Host- 前缀（浏览器强制 Secure + Path=/ + 无 Domain），
	// 否则同域下任意子站点都能覆盖我们的会话 Cookie。
	cookieInsecure := !strings.EqualFold(appEnv, "production")

	return &Config{
		AppEnv:     appEnv,
		Port:       getEnv("PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "blog"),
		DBPassword: getEnv("DB_PASSWORD", "blog_dev_password"),
		DBName:     getEnv("DB_NAME", "blog_platform"),
		JWTSecret:  getEnv("JWT_SECRET", "dev-only-secret-change-in-production"),
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
		// 「记住我」的服务端硬上限：即便客户端要求更长的会话，也封顶 90 天。
		// 用独立常量而不是复用 RefreshTTL，是为了让「7 天 token 有效期」与
		// 「30 天免登录」两个语义解耦——改一个不会悄悄改掉另一个。
		RememberTTL:  90 * 24 * time.Hour,
		FrontendURL:  getEnv("FRONTEND_URL", "http://localhost:3000"),
		AdminURL:     getEnv("ADMIN_URL", "http://localhost:3001"),
		PublicAPIURL: getEnv("PUBLIC_API_URL", ""),
		UploadDir:    uploadDir,
		FilesDir:     filesDir,

		SessionCookieName:     SessionCookieName(cookieInsecure),
		SessionCookieInsecure: cookieInsecure,

		// 上传图片的自动处理：原图压缩 + 缩略图（见 imageutil 包）。
		ImageMaxEdge:   getEnvIntAllowZero("INKSTONE_IMAGE_MAX_EDGE", 2560),
		ImageThumbEdge: getEnvIntAllowZero("INKSTONE_IMAGE_THUMB_EDGE", 320),

		TrustedProxies: parseTrustedProxies(os.Getenv("TRUSTED_PROXIES")),

		UpdateEnabled:      getEnv("UPDATE_ENABLED", "true") == "true",
		UpdateManualOnly:   getEnv("UPDATE_MANUAL_ONLY", "true") != "false",
		UpdateRepoURL:      getEnv("UPDATE_REPO_URL", "https://github.com/shenwei234/inkstone"),
		UpdateBranch:       getEnv("UPDATE_BRANCH", "main"),
		UpdateSource:       normalizeUpdateSource(getEnv("UPDATE_SOURCE", "")),
		UpdateReleasesAPI:  getEnv("UPDATE_RELEASES_API", ""),
		UpdateImageAsset:   getEnv("UPDATE_IMAGE_ASSET", defaultImageAssetPattern),
		UpdateImageMaxMB:   getEnvInt("UPDATE_IMAGE_MAX_MB", defaultImageMaxMB),
		UpdateChecksum:     strings.ToLower(strings.TrimSpace(strings.ReplaceAll(getEnv("UPDATE_CHECKSUM", ""), "sha256:", ""))),
		UpdateVersionFile:  getEnv("UPDATE_VERSION_FILE", ""),
		UpdateComposeFile:  getEnv("UPDATE_COMPOSE_FILE", ""),
		UpdateMirror:       getEnv("UPDATE_MIRROR", defaultUpdateMirror),
		UpdateImageMirror:  normalizeImageMirror(getEnv("UPDATE_IMAGE_MIRROR", defaultImageMirror)),
		UpdateGitHubAPI:    strings.TrimRight(getEnv("UPDATE_GITHUB_API", "https://api.github.com"), "/"),
		UpdateCommitsAPI:   getEnv("UPDATE_COMMITS_API", ""),
		UpdateLatestAPI:    getEnv("UPDATE_LATEST_API", ""),
		UpdateCompareAPI:   getEnv("UPDATE_COMPARE_API", ""),
		UpdateToken:        getEnv("UPDATE_TOKEN", ""),
		UpdateSourceDir:    sourceDir,
		UpdateDir:          updateDir,
		UpdateDeployedFile: getEnv("UPDATE_DEPLOYED_FILE", ""),
		UpdateRemote:       getEnv("UPDATE_REMOTE", "origin"),
		UpdateWaitingAgent: getEnv("UPDATE_WAITING_AGENT", "true") == "true",
		// 默认 false：下载链路校验实际拨号地址，拒绝内网/回环/元数据地址。
		// 仅当更新源本身就是内网自建服务器时才显式置 true。
		AllowPrivateHosts: getEnv("UPDATE_ALLOW_PRIVATE_HOSTS", "false") == "true",

		DisableCaptcha: getEnv("INKSTONE_DISABLE_CAPTCHA", "") == "1" ||
			strings.EqualFold(strings.TrimSpace(getEnv("INKSTONE_DISABLE_CAPTCHA", "")), "true"),
	}
}

// DetectRepoRoot 从当前工作目录向上探测仓库根：
// 同时存在 backend/cmd/server/main.go 与 frontend/package.json 的目录才算命中。
// 找不到时返回空串——调用方据此判定「源码目录未知」，更新页会给出提示而不是猜路径。
func DetectRepoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for i := 0; i < 8; i++ {
		if looksLikeRepoRoot(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func looksLikeRepoRoot(dir string) bool {
	if dir == "" {
		return false
	}
	if !isFile(filepath.Join(dir, "backend", "cmd", "server", "main.go")) {
		return false
	}
	return isFile(filepath.Join(dir, "frontend", "package.json"))
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// AbsoluteUploadBase returns the public base URL for serving uploaded files.
// Empty PublicAPIURL means the API is served same-origin (reverse proxy), so
// relative URLs are returned.
func (c *Config) AbsoluteUploadBase() string {
	if c.PublicAPIURL != "" {
		return c.PublicAPIURL
	}
	if c.IsProduction() {
		return ""
	}
	return "http://localhost:" + c.Port
}

func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
