# 设置系统（站点配置）

所有站点级配置存在 `settings` 表（键值对），带 **30 秒内存缓存**。

定义在 `internal/service/settings_service.go`。

---

## 全部设置项

### 站点信息
| Key | 默认值 | 说明 |
|---|---|---|
| `site_name` | `InkStone` | 站点名称（导航栏/页脚/浏览器标题） |
| `site_description` | `InkStone — 现代化多用户博客系统` | 站点描述 |
| `site_logo` | `""` | Logo 图片 URL（空则显示首字母） |
| `site_favicon` | `""` | 浏览器图标 URL |
| `site_icp` | `""` | ICP 备案号（页脚显示） |

### 注册与外观
| Key | 默认值 | 说明 |
|---|---|---|
| `allow_registration` | `true` | 是否开放注册 |
| `site_wallpaper` | `""` | 全站壁纸 URL |
| `wallpaper_opacity` | `100` | 壁纸不透明度（5-100） |
| `wallpaper_blur` | `0` | 壁纸模糊 px（0-20） |
| `wallpaper_overlay` | `0` | 壁纸遮罩强度（0-100）。壁纸之上再铺一层纯色，色调随主题：浅色主题用白（`--wallpaper-tone: #fff`）、深色主题用黑，用于压住过亮/过花的壁纸，保证文字可读 |
| `wallpaper_saturate` | `100` | 壁纸饱和度（0-200）。100 为原图，低于 100 去色，0 为灰度 |
| `article_sidebar` | `true` | 文章页是否显示侧边栏 |
| `sidebar_position` | `right` | 侧边栏位置 `right` / `left` |

### 导航与侧边栏（JSON）
| Key | 默认值 | 结构 |
|---|---|---|
| `nav_menu` | `[]` | `[{label, url, icon?}]` |
| `sidebar_widgets` | `[]` | `[{type, title, content?, limit?, city?, avatar?, date?, eventName?, subtitle?, socials?: [{icon,url,label?}]}]` |

> ⚠️ `sidebar_widgets` 中 `type: "html"` 的 `content` 会被前台 `dangerouslySetInnerHTML`
> 注入到**每个访客页面**。`SettingsService.Update` 会调用 `sanitizeSidebarWidgets`
> → `SanitizeWidgetHTML`（bluemonday，白名单：基础排版 + a/img，不放行 class/id/iframe/script）。
> **新增任何写入该字段的路径都必须走同一消毒**，否则即为存储型 XSS。

### SMTP 邮件
| Key | 默认值 | 敏感 |
|---|---|---|
| `smtp_host` | `""` | |
| `smtp_port` | `465` | |
| `smtp_user` | `""` | |
| `smtp_pass` | `""` | ✅ 脱敏 |
| `smtp_from` | `""` | 发件人显示名 |

### 人机验证
| Key | 默认值 | 说明 |
|---|---|---|
| `captcha_provider` | `lap` | `lap`（Lap 工作量证明，**默认，内置实例开箱即用**）/ `pow`（自研工作量证明，零外部依赖）/ `geetest`（极验第四代） |
| `lap_enabled` | `false` | Lap 总开关（零配置可用；后台一键开启） |
| `lap_api_endpoint` | `""` | 留空 = 内置默认实例（lap-serverless.2465813064.workers.dev）；含 siteKey 且以 / 结尾，自托管时填自己的。**后台不展示**（DB/env 覆盖） |
| `lap_site_key` | `""` | 留空 = 内置默认实例的 site key。**后台不展示** |
| `lap_secret_key` | `""` | 留空 = 内置默认实例的 secret（✅ 脱敏）；也可用环境变量 `INKSTONE_LAP_SECRET` 覆盖。**后台不展示** |
| `lap_resolve_ip` | `""` | DNS 覆盖：后端访问 Lap 实例时拨号固定 IP（DNS 被污染填真实 IP，可 DoH/`doh.pub` 查询）。**后台不展示** |
| `lap_http_proxy` | `""` | HTTP 代理：本机整段被阻断（TUN 黑洞 CF 段）时后端经代理访问（形如 `http://127.0.0.1:7897`，生产留空）。**后台不展示** |
| `lap_on_login` | `false` | 登录需人机验证 |
| `lap_on_register` | `false` | 注册需人机验证 |
| `lap_on_comment` | `false` | 评论/发表/友链申请需人机验证 |
| `geetest_enabled` | `false` | 极验总开关（provider=geetest 时生效） |
| `geetest_captcha_id` | `""` | 极验验证 ID（前台初始化用，非敏感） |
| `geetest_captcha_key` | `""` | 极验密钥（✅ 脱敏，仅服务端二次验证用） |
| `geetest_on_login` | `false` | 登录需人机验证 |
| `geetest_on_register` | `false` | 注册需人机验证 |
| `geetest_on_comment` | `false` | 评论/发表/友链申请需人机验证 |
| `pow_enabled` | `false` | POW 总开关（provider=pow 时生效；零外部依赖、无任何密钥） |
| `pow_on_login` | `false` | 登录需人机验证 |
| `pow_on_register` | `false` | 注册需人机验证 |
| `pow_on_comment` | `false` | 评论/发表/友链申请需人机验证 |
| `pow_difficulty` | `4` | 难度：答案哈希前导零个数（1-6；4 ≈ 1-3 秒（v2 默认参数下），6 需数十秒） |
| `pow_ttl_minutes` | `10` | 挑战有效期（分钟，1-60；过期未提交需重新领取） |
| `pow_memory_mb` | `8` | 本地内存表大小 MB（1-32）：每次验证在访客浏览器构建并随机访问，越大越拖慢算力集群并行 |
| `pow_rounds` | `4` | 表查找-混合轮数（1-16）：每轮一次随机查表 + 一次 SHA-256，线性拉高单次成本 |
| `pow_min_events` | `3` | 需采集的本地交互事件数（鼠标/触摸/按键，0-10；0=关闭该检查退化为纯算法） |
| `lap_enabled` | `false` | Lap 总开关（provider=lap 时生效） |
| `lap_api_endpoint` | `""` | Lap 实例地址（**含 siteKey 且以 / 结尾**，形如 `https://xxx.workers.dev/SITEKEY/`） |
| `lap_site_key` | `""` | Lap site key（前台 widget 初始化用，非敏感） |
| `lap_secret_key` | `""` | Lap secret（✅ 脱敏，仅服务端 siteverify 二次验证用） |
| `lap_resolve_ip` | `""` | DNS 覆盖：后端访问 Lap 实例时拨号固定 IP（DNS 被污染填真实 IP，可 DoH/`doh.pub` 查询） |
| `lap_http_proxy` | `""` | HTTP 代理：本机整段被阻断（TUN 黑洞 CF 段）时后端经代理访问（形如 `http://127.0.0.1:7897`，生产留空） |
| `lap_on_login` | `false` | 登录需人机验证 |
| `lap_on_register` | `false` | 注册需人机验证 |
| `lap_on_comment` | `false` | 评论/发表/友链申请需人机验证 |

### 邮箱验证码
| Key | 默认值 | 说明 |
|---|---|---|
| `email_code_on_register` | `false` | 注册需邮箱验证码 |
| `email_code_on_login` | `false` | 登录需邮箱验证码 |
| `email_code_ttl_minutes` | `10` | 验证码有效期（分钟） |

### 安全防护
| Key | 默认值 | 说明 |
|---|---|---|
| `security_enabled` | `true` | 限流总开关 |
| `security_login_max` | `30` | 登录上限（次/15 分钟/IP） |
| `security_register_max` | `20` | 注册上限（次/小时/IP） |
| `security_comment_max` | `30` | 评论/发文上限（次/10 分钟/IP） |
| `security_api_max` | `600` | API 上限（次/分钟/IP） |
| `security_block_minutes` | `15` | 封禁时长（保留参数） |

### IP 访问记录与封禁（Beta1.29）
| Key | 默认值 | 说明 |
|---|---|---|
| `ip_guard_enabled` | `true` | 是否记录访问明细（关掉后仍在拦截已封禁 IP） |
| `ip_guard_auto_ban` | `false` | 是否启用自动封禁（**默认关**，先观察常态流量） |
| `ip_guard_window` | `5` | 统计窗口（分钟，1–1440） |
| `ip_guard_max` | `600` | 窗口内允许的请求数上限 |
| `ip_guard_ban_min` | `60` | 自动封禁时长（分钟，**0 = 永久**） |
| `ip_guard_days` | `7` | 访问明细保留天数（1–365） |
| `ip_guard_whitelist` | `""` | 白名单 IP / CIDR，逗号或换行分隔，**永不封禁** |

这一组与上面的 `security_*` 是**两套机制**，别混：

- `security_*` 是**请求级**限流：超预算的请求当场返回 429，IP 不落黑名单；
- `ip_guard_*` 是**来源级**封禁：先把访问写进明细表，按窗口统计，
  超过阈值就把整个 IP 拉黑，此后连静态资源都返回 403。

两个关键设计点：

1. **`ip_guard_whitelist` 是逃生通道**。`Banned()` 在判定时会先查白名单，
   命中就直接放行——即使库里有该 IP 的封禁行。这样运维把自己误封之后，
   只要把自己的 IP 写进白名单就能立刻恢复（被封的人进不了后台）。
   同时 `Ban()` 拒绝封禁白名单内的地址，避免「刚加白又被封」的死循环。
2. **`ip_guard_whitelist` 与整组 `ip_guard_*` 都不下发访客**。
   `publicHiddenPrefixes` 里按前缀过滤，新增成员自动继承「不公开」。
   把内网网段和运维固定出口 IP 暴露给匿名访客，等于免费告诉对方
   「从哪些地址打过来不会被封」。

`SettingsService.OnUpdate` 是这一组参数的配套机制：`IPGuardService` 自己缓存了
阈值快照（每个请求都要判定，不能每次都反序列化整张设置表），
保存设置后由回调立即失效——否则改完阈值要等最多 10 秒才生效，
调参时会以为「设置没保存」。

### 文件管理
| Key | 默认值 | 说明 |
|---|---|---|
| `upload_max_mb` | `50` | 最大上传大小（MB） |
| `upload_speed_kb` | `0` | 上传限速 KB/s（0=不限） |
| `download_speed_kb` | `0` | 下载限速 KB/s（0=不限） |

### 评论治理
| Key | 默认值 | 说明 |
|---|---|---|
| `comment_audit` | `false` | 开启后所有新评论先审后发（`status=pending`） |
| `comment_words` | `""` | 敏感词表，换行/逗号/分号/竖线分隔。命中则转人工审核（**不直接拒绝**） |
| `comment_notify` | `false` | 有新评论时邮件通知文章作者（作者自评不发） |
| `comment_max_depth` | `3` | 嵌套回复最大层级，前端据此渲染缩进（⚠️ 仅前端使用，后端未校验） |

### 游客评论
| Key | 默认值 | 说明 |
|---|---|---|
| `guest_comment` | `false` | 是否允许未登录访客发表评论。**与 `comment_audit` 的区别**：后者管"要不要先审"，这个管"允不允许发" |
| `guest_comment_free` | `false` | 游客评论是否免于先审后发。关闭（默认）时游客评论进待审队列，需在「评论管理」页放行 |
| `guest_comment_email` | `false` | 游客评论是否必填邮箱。邮箱不公开展示，仅后台审核视图可见 |

三个开关默认全关——**升级后行为与升级前完全一致**（未登录只能看不能发），
部署方不会因为多了个功能而突然收到垃圾评论。

审核方向必须选"更严格"那一侧：`CommentService.guestCommentFree()` 在
`settings` 为 nil 时返回 `false`（要审核），因为游客没有账号可封、没有历史
可追溯。而 `guestEmailRequired()` 在同样情况下返回 `false`（不要求）——
它是体验类开关，读不到配置不该把一条原本能发的评论卡住。
**权限类开关失败必须拒绝，体验类开关失败应放行。**

三个开关都会下发到 `/site-config` 与 `/admin/settings`，且**转成布尔值**：
字符串 `"false"` 在 JS 里是真值，前端写成 `if (cfg.guest_comment)` 会永远成立。

**敏感词为什么不直接拒绝**：拒绝会向刷评者暴露"这个词被拦了"，换写法即可绕过。
转人工审核同样挡得住内容，且不留拦截信号。

**通知是旁路功能**：`mailer.CommentNotifier` 发送失败只 `log.Printf`，
绝不让评论本身发表失败。SMTP 未配置时静默跳过。

### 元旦进入特效
| Key | 默认值 | 说明 |
|---|---|---|
| `new_year_effect_enabled` | `true` | 元旦进入特效总开关。开启后访客进入站点时播放全屏烟花/金粉/飘雪 + 「元旦快乐」欢迎层（`components/new-year-effect.tsx`），每次会话只播一次 |
| `new_year_effect_mode` | `auto` | 展示时机：`auto` 仅北京时间 12/31–1/1 自动展示（平时对访客零打扰）；`always` 任意时间始终展示（便于提前预览或长期保留氛围）。`Update()` 对非法取值回退 `auto` |

两个设置均下发到 `/site-config` 与 `/admin/settings`；`new_year_effect_enabled` 在 `Public()` 与 `AdminView()` 中**转成布尔值**（避免字符串 `"false"` 被 JS 当真值），前端在「站点设置 → 节日特效」Section 提供开关与模式选择。特效排除 `/admin`、`/admin/*`、`/login`、`/register` 与维护模式；`prefers-reduced-motion` 时降级为静态欢迎层。

### 图片处理（上传时自动生成）
由**环境变量**控制（不是后台设置，避免每次上传都查库）：
| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `INKSTONE_IMAGE_MAX_EDGE` | `2560` | 原图最大边长（像素）。任一边超过就等比压缩。0/负值 = 不压缩 |
| `INKSTONE_IMAGE_THUMB_EDGE` | `320` | 缩略图最大边长。0 = 关闭缩略图生成 |

缩略图命名为 `<原文件名>_thumb.<ext>`，与原图同目录；删除文件时按同样规则拼路径清理。
输入不是图片、WebP、或体积/尺寸超限时**保留原图、只记日志**——处理失败不能让上传失败。

### 友链自助申请（Beta1.19）
| Key | 默认值 | 说明 |
|---|---|---|
| `friend_apply_enabled` | `true` | 前台「友情链接」页开放自助申请表单（关闭后仅后台手动添加） |
| `friend_links_title` | `友情链接` | 页面标题，由 `/site-config` 下发。页头渐变卡片移除后，只用于 `<h1 className="sr-only">`（无视觉呈现） |
| `friend_links_intro` | `""` | **当前没有展示位置**：原先渲染在页头卡片内，该卡片已移除。设置仍可读写，只有把页头加回来才会重新生效 |

> `friend_links_title` / `friend_links_intro` 目前在**后台没有编辑入口**——前端只在 `site-config-context.tsx` 里消费，`app/admin/**` 中没有任何表单项。要改只能走设置接口。新增可视化编辑入口时记得同步本节。

### 人机验证默认开启说明
`lap_enabled` 与 `lap_on_login` 默认值均为 `true`：新部署零配置开箱即用（内置默认 Lap 实例），**管理员登录后台即带人机验证**。想关闭：后台「安全防护」页取消勾选，不要改代码默认值。

**POW（自研）默认 `pow_enabled=false`**： Lap 依赖 workers.dev（服务器不通外网/不能用代理时不可达），POW 零外部依赖但需要显式开启。服务器网络受限时推荐 `captcha_provider=pow` + `pow_enabled=true`（后台「安全防护」页三选一卡片 + 场景开关 + 难度/TTL）。

---

## 三个关键机制

### 1. 敏感字段脱敏（`maskKeys`）

```go
var maskKeys = map[string]bool{
    SettingSMTPPass:          true,
    SettingGeetestCaptchaKey: true,
    SettingLapSecretKey:      true,
}
```

**效果**：
- `AdminView()` 返回 `xxx_set: bool`（是否已配置），**不下发明文**
- `Public()`（`/site-config`）**完全排除**这些字段
- 前端用 `<SecretInput isSet={form.xxx_set}>` 展示

### 2. 空值保护（重要）

`Update()` 对 `maskKeys` 字段做特殊处理：

```go
if maskKeys[key] && strings.TrimSpace(value) == "" {
    continue  // 空值 = 保持原值，不覆盖
}
```

**目的**：用户在后台清空密钥输入框点保存时，不会误删已配置的密钥。

### 2b. 只对访客隐藏（`publicHiddenPrefixes`）

`maskKeys` 是「密钥」，后台也只给 `_set` 布尔值。但有些字段后台**必须能看到并编辑**，
访客却一个都用不上——例如 `ip_guard_whitelist`（内网网段、运维固定出口 IP）
和整组 `ip_guard_*` 阈值：

```go
var publicHiddenPrefixes = []string{"ip_guard_"}

// Public() 里：
if hasPublicHiddenPrefix(k) { continue }
// AdminView() 不受影响
```

按**前缀**过滤而不是逐个列 key：这一组的成员还会增加，
每加一个都要记得回来改名单，漏一次就是把防护参数永久暴露给匿名访客。

### 3. JSON 字段自动编解码（`jsonSettingKeys`）

```go
var jsonSettingKeys = map[string]bool{
    SettingNavMenu:        true,
    SettingSidebarWidgets: true,
}
```

存储时序列化为字符串，`Public()`/`AdminView()` 时自动 `json.Unmarshal` 为数组。

---

## Service API

```go
All()                          // map[string]string，含默认值
Get(key) (string, error)
IntValue(key, fallback) int    // 数字读取
BoolValue(key, fallback) bool  // 布尔读取（"true"/"false"）
AllowRegistration() bool
Update(map[string]any) error   // 更新 + 失效缓存 + 通知 OnUpdate 订阅者
OnUpdate(fn func())            // 注册「设置已保存」回调
Public() (map[string]any, error)     // 前端配置（排除 maskKeys 与 publicHiddenPrefixes）
AdminView() (map[string]any, error)  // 管理视图（maskKeys → xxx_set）
```

**缓存**：`All()` 结果缓存 30 秒；`Update()` 立即失效缓存（`cacheTime = time.Time{}`）
并同步调用所有 `OnUpdate` 回调。

**`OnUpdate` 解决什么问题**：`IPGuardService` 把阈值、窗口、白名单缓存在自己的
快照里（每个请求都要判定，不能每次都反序列化整张设置表），
`NewIPGuardService` 里用 `settings.OnUpdate(s.InvalidateConfig)` 订阅。
没有这个回调的话，运维改完阈值要等 10 秒才生效，调参时会以为保存失败。

---

## 新增设置项的完整流程

**1. 后端定义**（`settings_service.go`）
```go
// ① 加常量
const SettingFooBar = "foo_bar"

// ② 加默认值
var settingDefaults = map[string]string{
    SettingFooBar: "default-value",
}

// ③ 敏感字段加进 maskKeys（可选）
// ④ JSON 字段加进 jsonSettingKeys（可选）
```

**2. 公开下发**（`Public()`）
- 非 maskKeys 字段**自动**包含，无需改动
- 如需特殊处理（如布尔转换），在循环里加 `if k == SettingFooBar { ... }`

**3. 前端解构**（`site-config-context.tsx`）**必须手动加**
```tsx
interface RawSiteConfig {
    foo_bar?: string  // 加字段
}
// payload 构造里：
fooBar: cfg.foo_bar ?? 'default-value',
```

**4. 管理页保存**（`admin/settings/page.tsx`）**必须手动加进 payload 白名单**
```tsx
const payload: Record<string, unknown> = {
    // ...
    foo_bar: extra.foo_bar ?? 'default-value',  // 不加这行保存无效！
}
```

**5.（可选）安全防护页**
如果属于安全类设置，加到 `app/admin/security/page.tsx` 的 `SecurityForm` 接口和保存逻辑。

---

## 常见调试

```bash
# 查看当前设置
docker exec blog-postgres psql -U blog -d blog_platform -t -c \
  "SELECT key, LEFT(value, 40) FROM settings ORDER BY key;"

# 手动改设置（立即生效，需等缓存 30 秒或重启）
docker exec blog-postgres psql -U blog -d blog_platform -c \
  "UPDATE settings SET value='false' WHERE key='allow_registration';"

# 通过 API 查看（公开配置）
curl http://localhost:8080/api/v1/site-config

# 通过 API 查看（管理视图，需 token）
curl -H "Authorization: Bearer <token>" http://localhost:8080/api/v1/admin/settings
```

## 环境变量应急开关

| 变量 | 作用 |
|---|---|
| `INKSTONE_DISABLE_CAPTCHA=1` | 全局停用所有验证码（应急，防锁死） |
| `INKSTONE_IMAGE_MAX_EDGE` | 原图压缩边长，见「图片处理」节 |
| `INKSTONE_IMAGE_THUMB_EDGE` | 缩略图边长，见「图片处理」节；设 0 关闭 |
| `INKSTONE_PUBLIC_API_URL` | 打包镜像时注入前端 `NEXT_PUBLIC_API_URL`（构建期） |
| `INKSTONE_PUBLIC_SITE_URL` | 打包镜像时注入前端 `NEXT_PUBLIC_SITE_URL`（构建期） |

**`INKSTONE_PUBLIC_SITE_URL` 为什么重要**：canonical 链接、OG、JSON-LD 都从
`NEXT_PUBLIC_SITE_URL` 取。它是**构建期注入**，未配置时兜底 `http://localhost:3000`，
生产环境的 canonical 会指向 localhost —— 搜索引擎视作重复内容而拒绝收录，比没有 canonical 更糟。
`deploy/package-images.{sh,ps1}` 与 `frontend/Dockerfile` 都已声明这个 `ARG`
（Dockerfile 里漏声明的话，`--build-arg` 会被静默忽略）。
