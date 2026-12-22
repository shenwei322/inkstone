# 前端架构详解

Next.js（App Router）+ React 19 + TypeScript + Tailwind CSS v4 + React Query + GSAP + TipTap。

## 目录结构

```
frontend/app/                   # 访客站路由（App Router；含站内后台 app/admin/，15 个一级页面 + 4 个子路由）
├── layout.tsx                # 根布局：Providers + Navbar + 壁纸 + Footer + SiteHead
├── page.tsx                  # 首页（文章列表 + 侧栏小工具）
├── login/page.tsx            # 登录
├── register/page.tsx         # 注册
├── me/page.tsx               # 用户中心（账户/我的文章/我的评论）
├── links/page.tsx            # 友情链接页
├── posts/[slug]/page.tsx     # 文章详情（正文 + 目录 + 分享 + 回顶）
├── p/[slug]/page.tsx         # 独立页面（3 种模板）
├── search/page.tsx           # 搜索页（?q=，独立 URL 便于 SEO）
├── archive/page.tsx          # 归档页（按年/月折叠）
├── categories/page.tsx       # 分类汇总
├── category/[slug]/page.tsx  # 分类详情
├── tags/page.tsx             # 标签云
├── tag/[slug]/page.tsx       # 标签详情
├── privacy/page.tsx          # 隐私政策
├── terms/page.tsx            # 用户协议
├── me/articles/new/page.tsx  # 普通用户投稿入口
├── me/articles/edit/[id]/    # 普通用户编辑入口
├── me/drafts/[id]/           # 草稿预览
├── not-found.tsx             # 404（同时覆盖全应用未匹配 URL）
├── error.tsx                 # 错误边界（恢复回调 prop 是 retry）
└── admin/                    # 站内管理后台（15 个一级页面 + 4 个子路由）
    ├── layout.tsx            # 四组可折叠分组导航（fixed 贴视口最左、w-52 全高、顶部避开导航栏 4rem）+ 权限守卫 + 深浅模式；内容区 max-w-5xl，文章新建/编辑路由（/admin/articles/new|edit）放宽 max-w-7xl
    ├── page.tsx              # 概览（统计卡 + 资源监控 + 趋势图 + 关于本系统）
    ├── users/                # 用户管理
    ├── articles/             # 文章管理（含回收站标签页）+ 编辑器
    ├── taxonomy/             # 分类与标签（含分类层级管理）
    ├── pages/                # 页面管理
    ├── comments/             # 评论管理（含审核）
    ├── files/                # 文件管理
    ├── system/               # 系统维护（版本与更新 / 数据备份）
    ├── sitemap/              # 站点地图（URL 列表 + 统计 + robots 预览）
    ├── links/                # 友情链接
    ├── appearance/           # 外观（菜单/小工具/侧栏位置）
    ├── security/             # 安全防护（验证码/限流/邮箱验证/IP 封禁阈值）
    ├── ip-access/            # IP 管理（访问明细/高频排行/封禁与解封）
    ├── settings/             # 站点设置（站点信息/壁纸/SMTP）
    └── logs/                 # 网站日志（统计卡片/多维筛选/详情展开/CSV 导出）
    # 旧路由保留为跳转页：trash/、tags/、about/ 已删除；backups/、system-update/ 仅剩重定向

frontend/components/          # 组件（页面组件单份存放于此）
frontend/lib/                 # 工具与状态（api.ts / types.ts / auth-context / ui.ts / seo.ts）
```

**新增共用组件**：`components/pagination.tsx`（后台列表分页，`onChange` 同时回传
page 与 pageSize，调用方不必自己推导「改每页条数要不要回第 1 页」）、
`components/term-article-list.tsx`（分类/标签详情共用）、`lib/seo.ts`
（`SITE_URL` / `resolveSlug` / `plainText` / `jsonLdString`）。

**摘要只用后端的 `excerpt`，前端不再剥正文**：
保存文章时后端就生成好并落库（`service.resolveExcerpt`），列表页每篇都要摘要，
现场剥标签等于把同样的字符串处理重复 N 遍。前端只保留
`fallbackExcerpt` 兜底极旧存量数据，且**按字符截断**——
`slice()` 按 UTF-16 码元，`'😀'.slice(0,1)` 会劈出半个代理对变乱码。

**`excerpt` 与 SEO 描述同源**：`posts/[slug]/page.tsx` 的 meta description 与
`post-detail.tsx` 的 JSON-LD description 都优先取 `article.excerpt`。
两处各算一套会让搜索引擎与社交卡片拿到不同描述。

**前台分页用「加载更多」而非 `useInfiniteQuery`**：`useQueries` 按页声明式查询 +
`loadedPages` state，第 1 页的 queryKey 与 SSR prefetch 完全一致，首屏仍命中服务端缓存；
翻页只是事件回调里的 setState，规避 `react-hooks/set-state-in-effect`。

**派生状态不用 effect 同步**（`app/search/page.tsx` 的做法）：把本地 state 记成
`{q: string, value: string}`，渲染时比对 `draft.q === q ? draft.value : q`——
URL 变了而输入框还停在旧词时，直接回用新 q。比 `useEffect(() => setDraft(q), [q])`
正确，否则触发 ESLint `set-state-in-effect` 报错。

**`article-editor.tsx` 的 `redirectBase` prop**：默认 `/admin`。普通用户从
`/me/articles/new` 发布成功后会被 `router.replace` 到该前缀下的编辑页。
不给这个 prop，普通用户发布完正好撞上 `admin/layout.tsx` 的整页拦截。

---

## 全局状态（Context）

### 1. SiteConfigProvider（`components/site-config-context.tsx`）
站点配置全局上下文，**应用启动时拉取一次 `/site-config`**。

```tsx
const site = useSiteConfig()
// site.siteName, site.siteLogo, site.navMenu, site.widgets
// site.sidebarPosition, site.wallpaper, site.captcha, site.emailCode
```

**⚠️ 新增 site-config 字段必须在这里手动解构**：
```tsx
captcha: {
  provider: (cfg.captcha?.provider ?? 'none') as CaptchaConfig['provider'],
  site_key: cfg.captcha?.site_key ?? '',
  geetest_captcha_id: cfg.captcha?.geetest_captcha_id ?? '',  // ← 曾漏过导致极验失效
  ...
}
```

**布尔开关用严格判等，不要用 `!== false`**：`allowRegistration` 的
`cfg.allow_registration !== false` 是"缺省即允许"的语义；而游客评论三个开关
（`guestComment` / `guestCommentFree` / `guestCommentEmail`）用的是
`=== true`——**缺省必须是"不允许"**，与后端默认关闭保持一致。
`settings_service.Public()` 已把这三项转成布尔值下发（不是字符串 `"false"`，
那在 JS 里是真值）。

> 浏览器标签页图标（favicon）由 `components/site-head.tsx` 以 React 19 metadata hoist 渲染 `<link rel="icon">`（必须在 `SiteConfigProvider` 内层，且已删除 `app/icon.svg`/`app/favicon.ico` file convention）；站点 title 由根 `layout.tsx` 的 `generateMetadata` 从后端配置生成。原来在 context 里运行时改 DOM link / `document.title` 的方式在 React 19 下会被覆盖，导致后台改了前台不生效。

### 2. AuthProvider（`lib/auth-context.tsx`）
```tsx
const { user, loading, login, register, logout } = useAuth()
// login/register 返回 Promise<User>，可用于判断角色跳转
```

### 3. NotifyProvider（`components/toast.tsx`）
```tsx
const notify = useNotify()
notify.success('操作成功')
notify.error('失败了')
const ok = await notify.confirm({ title: '确定删除？', danger: true })
```
**禁止使用 `alert` / `confirm` / `window.prompt`**，全部走 `useNotify`。

---

## 数据获取（React Query）

```tsx
const { data, isLoading } = useQuery({
  queryKey: ['articles', 'published', page, category, tag, q],  // 依赖项都要进 key
  queryFn: () => fetchArticles({ page, page_size: 10, category, tag, q }),
})

const mutation = useMutation({
  mutationFn: (id: number) => deleteArticle(id),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['articles'] })  // 失效缓存触发重取
    notify.success('已删除')
  },
  onError: (e) => notify.error(e instanceof ApiError ? e.message : '操作失败'),
})
```

**queryKey 约定**（保持前缀一致便于批量失效）：
| 前缀 | 数据 |
|---|---|
| `['articles', ...]` | 文章列表 |
| `['article', id]` / `['article', 'slug', slug]` | 文章详情 |
| `['admin', ...]` | 所有管理端数据 |
| `['site-config']` | 站点配置 |
| `['categories']` / `['tags']` | 分类与标签 |
| `['reactions', id]` / `['comments', id]` | 互动数据 |
| `['me', ...]` | 用户中心数据 |

---

## API 客户端（`lib/api.ts`）

**所有 HTTP 请求必须经过这里**，不要直接 `fetch`（除了文件上传用 XHR 带进度）。

```ts
// 通用请求封装，自动处理 token、401 刷新、错误抛出
api<T>(path, { method, body, auth, optionalAuth })
```

**关键机制**：
- `auth: true` 时自动带 `Authorization` 头
- 收到 401 会**自动尝试 refresh token**，成功后重放请求
- 失败抛出 `ApiError(status, message)`，message 是后端中文错误
- `optionalAuth: true` = **可选登录**：有令牌就带上，没有也照常发请求；
  401 时不刷新也不清空登录态（这条接口本来就允许匿名，401 只表示"这次没登录"）。
  用于登录用户与游客共用的接口（目前是发表评论）。**别用 `auth: true` 代替**——
  它会在未登录时把请求拦在客户端，游客根本没机会提交

**新增 API 的标准写法**：
```ts
export function fetchFoo(params: { page?: number } = {}) {
  const search = new URLSearchParams()
  if (params.page) search.set('page', String(params.page))
  const qs = search.toString()
  return api<{ foos: Foo[] }>(`/foos${qs ? `?${qs}` : ''}`, { auth: true })
}
```

**文件上传**（需要进度时用 XHR）：
```ts
export function uploadFile(file: File, onProgress?: (p: number) => void)
export function uploadImage(file: File): Promise<string>  // 返回 url
export function downloadFile(id: number, filename: string)  // 鉴权下载
```

**系统更新**（Beta1.29 起只提示、不执行，见「系统维护页 / 版本与更新」）：
```ts
fetchUpdateStatus()                    // GET  /admin/system/update        只读本地状态
checkSystemUpdate()                    // POST /admin/system/update/check  联网比对上游版本（页面唯一会调的写操作）
// 下面两个接口保留，但默认 UPDATE_MANUAL_ONLY=true 时直接返回 403（前端已不再调用）
applySystemUpdate(target)              // POST /admin/system/update/apply
rollbackSystemUpdate(backupId)         // POST /admin/system/update/rollback
```

**系统信息**：`fetchSystemInfo()` 的返回新增 `commit` / `commit_at` / `commit_source`（运行中提交与来源）。

---

## 核心组件

### 富文本编辑器（`components/rich-editor.tsx`）
基于 TipTap 的 **Gutenberg 风格区块编辑器**。

功能：
- 工具栏：正文/H2/H3、加粗、斜体、链接、列表、引用
- `/` 斜杠命令插入区块（SlashCommandExtension）
- 空行左侧 `+` 按钮插块
- 浮动区块工具栏（跟随当前块）
- 内置弹窗（链接/图片 URL 输入，替代 `window.prompt`）

```tsx
<RichEditor content={html} onChange={setHtml} variant="plain" />
```
> `content` 和存储的都是 **HTML**（不是 Markdown）。`variant="plain"` 用于无边框的写作区。

### Markdown 编辑器（`components/markdown-editor.tsx`）
文章正文编辑器（textarea 自研方案，保存时转 HTML）。

```tsx
<MarkdownEditor value={markdown} onChange={setMarkdown} onSaveRequest={() => saveDraft.mutate()} />
```

功能清单：
- **工具栏**：加粗/斜体/删除线、H1-H3、有序/无序/任务列表、表格（3x3 模板）、引用、行内代码/代码块、链接、图片、分割线
- **快捷键**：`Ctrl/Cmd+B/I/K/U`、`Ctrl+Shift+X` 删除线、`Ctrl+F` 查找替换、`Ctrl+S` 保存（回调 `onSaveRequest`，阻止浏览器保存网页）
- **智能输入**：回车自动续写列表/任务列表（空项时结束列表）、`Tab`/`Shift+Tab` 缩进（多行整体）、行首 `#`/`>`/`-`/`1.` 按空格自动补全
- **图片**：工具栏上传、`Ctrl+V` 粘贴、拖入文件（`.md` 文件拖入插入文本内容）
- **预览增强**（DOM 后处理，仅影响显示，不入库）：
  - highlight.js 语法高亮（`highlight.js/lib/common` 按需语言；主题 CSS 在 `globals.css`，跟随系统深色）
  - 代码块 header：语言标签 + 一键复制按钮（`.md-codeblock`）
  - 任务列表复选框**可点击**，点击后反向改写 Markdown 源码（` [ ]` ↔ `[x]`）
- **目录大纲 TOC**：`extractToc()`（`lib/markdown.ts`）提取标题，侧栏可点击跳转，随编辑区滚动高亮当前标题
- **全屏专注模式**：`fixed inset-0`，`Esc` 退出，锁定 body 滚动
- **滚动同步**：编辑区 ↔ 预览区按滚动比例双向同步（工具栏开关）
- **查找替换**：面板支持区分大小写/正则、上一个/下一个、替换当前、全部替换
- **状态栏**：`Ln/Col`、选中字数、总行数、总字符数、标题数

> 预览后处理放在 `useEffect` 里直接操作 DOM（hljs 高亮、checkbox 增强），
> 因此保存与后端存储的 HTML 保持纯净（仍由后端 bluemonday 消毒）。

### 文章编辑器（`components/article-editor.tsx`）
完整写作页（标题 + 分类 + 标签 + 封面 + 正文 + 状态）。

- **自动保存**：草稿模式停手 2 秒自动保存（开关可记忆）
- **标签选择器**：点选已有标签 or 手输新建
- **封面设置**：上传/URL，留空自动取正文首图
- **保存草稿**（Beta1.15 改语义）：`saveDraft` mutation（status: draft）；
  - 工具条「存草稿」按钮 + `Ctrl+S`（编辑器保存按钮）均触发它，**不再直接发布**（旧行为会把草稿直接发布，易惊吓）
  - new 模式：先落库为 draft，`router.replace` 跳转编辑页，之后由自动保存接管
- **本地草稿**（new 模式）：标题/正文等变更防抖 800ms 写入 `localStorage.blog_article_new_draft`；
  刷新/误关后进入新建页自动恢复并显示提示条（可一键丢弃）；成功创建/发布/删除草稿时清除
- **离开保护**：表单与「上次保存快照」（baseline state）比对，dirty 时刷新/关窗前弹浏览器确认；
  点「文章列表」返回时用 `notify.confirm` 拦截 Next 客户端路由
- 内部用 Markdown 状态，保存/自动保存时经 `markdownToHtml()` 转 HTML

> baseline 快照含 `{t, c, g, s, v}`（title/content/category/tags/cover），
> 任何保存动作（自动保存/存草稿/发布）成功后刷新，避免误报 dirty。

### 人机验证（`components/captcha.tsx` 门面 + 三个 provider hook）

页面统一调用门面 hook，由后台 `captcha_provider` 设置自动选用 provider：

```tsx
import { useCaptcha } from '@/components/captcha'
const captcha = useCaptcha('login') // 'login' | 'register' | 'comment'
// ...
{captcha.dialog}  // 常驻 DOM 的验证弹窗（portal 到 body，display 切换显隐）
```

- `useGeetestCaptcha`（`geetest-captcha.tsx`）：极验 GT4，动态加载 gt4.js，
  `getValidate()` 拿 `{lot_number, captcha_output, pass_token, gen_time}`。
  **enabled 条件排除 lap/pow 两个 provider**（`captchaProvider !== 'lap' && !== 'pow'`）
- `useLapCaptcha`（`lap-captcha.tsx`）：Lap 工作量证明，按 `lap.api_endpoint`
  推导并加载同实例 `widget.js`，挂载 `lap-widget` 自定义元素，监听其
  `solve`（detail.token）/ `error`（detail.message）事件拿 `lap_token`。
  每次打开弹窗都重建 widget 元素（PoW 完成后实例无法原地复位）。
  开启时即预加载脚本（与极验同策略）
- **Lap widget 的两段式流程（Cap 设计，勿改）**：
  1. **speculative 静默预跑**：挂载后由 `mousemove` / `touchstart` / `keydown`
     触发（Cap 的真人检测，listener 在 connectedCallback 绑定，触发一次后自解绑，
     之后 2.5s 发起 challenge）→ PoW → redeem 全部**静默**完成，widget 置为
     done（不派发任何事件，label 仍停在 initial 按钮态）
  2. **用户点击才 solve**：`solve()` 命中 done 快路径后派发 `solve` 事件
     （detail.token），一点即过。所以弹窗文案是「点击下方按钮即可通过」而非
     「自动继续」——speculative 只是让点击变成零延迟
  - **e2e 自动化**：必须 ① 显式移动/派发鼠标事件触发 speculative ② 等 redeem
    200 后**真实点击 widget 中心**（`page.mouse.click`；合成 `.click()` 无效，
    widget 监听 mousedown）才会派发 solve。漏任一步都永远等不到令牌
- **全链路走后端代理（2026-10 修复 DNS 污染事故）**：`lap-captcha.tsx` 不直连
  Lap 实例——widget.js / `LAP_CUSTOM_WASM_URL` / `data-lap-api-endpoint` 全部
  指向本站 `/api/v1/lap/*`（见 backend.md 的 LapProxyHandler 白名单）。
  访客浏览器与 workers.dev 零接触
- **PoW 预热（2026-10 提速）**：`useLapCaptcha(scene, { prewarm })`，门面
  `useCaptcha` 对 login/register 开启、comment 关闭（文章页访客量大不浪费
  配额）。预热把 widget 挂到**屏幕外但渲染可见**的容器
  （`fixed left-[-9999px] opacity-100`——`checkVisibility` 对非 `display:none`
  + opacity:1 返回 true，视口外无妨），用户填表单时 speculative 已静默完成；
  提交时弹窗直接**移动**该实例（DOM appendChild 保状态，不重建）→ 一点即过。
  成功后 `solvedRef` 标记销毁实例并重建预热（token 已消费防重放）；
  未消费的实例关闭时移回屏幕外保留 done。弹窗文案随 `progress` 事件显示
  「正在本地计算工作量证明… n%」，成功后展示 600ms 即关闭
- 三个 hook **provider 互斥**：未选中的 enabled=false，不加载任何外部脚本、
  不发任何请求（POW 连 challenge 都不领）

- `usePowCaptcha`（`pow-captcha.tsx`）：**自研 POW v2，零外部依赖**（2026-10 为解决
  「服务器不能用代理、workers.dev 不可达」新增）。提交流：`run()` 开弹窗 →
  `fetchPowChallenge()` → **两阶段消耗本地资源** → resolve `{pow_challenge, pow_nonce,
  pow_signal}` 后业务请求照常提交。无预热、无 widget、无外部脚本
  - **阶段一·交互信号**：监听 pointermove/keydown/touchstart（passive），取前
    `min_events` 个事件（`m/k/t:unix_ms:x:y`，坐标 clamp ±32767）拼成 signal；
    弹窗文案「请晃动鼠标或触摸屏幕（还需 N 次）」，30 秒未采集够报错。
    真人设备独有——纯 curl/requests 脚本必须额外复刻整套构造逻辑
  - **阶段二·本地计算**：`solvePow()` 构建 `memory_mb` 内存表（Uint32Array，
    xorshift128 填充）并多轮「查表-混合」迭代，找出前导零答案
  - **`lib/pow.ts` 求解器**：优先 `crypto.subtle` 批量并发 digest（https/localhost，
    快数十倍），回退 `lib/sha256.ts` 纯 JS 实现（**http 部署也可用**——crypto.subtle
    只在安全上下文可用，这是写纯 JS 版的原因）。`digestNative` 的缓冲区**每次调用
    新建**（并发共享会互相覆盖）。算法口径与后端 `powDigest` 严格一致；**TS 的 `^`
    会把无符号转 int32，取 idx 必须 `>>> 0`**（否则两端不一致、登录 400）
  - **`lib/sha256.ts`**：`sha256Hex` / `sha256Bytes` / `sha256Raw`（POW 表混合必须
    字节级入口，不能走 TextDecoder 中转——会丢不可打印字节）/ `bytesToHex` /
    `leadingZerosOK`；已过 NIST 标准向量验证
  - 进度条 `origin-left` + `scaleX`（不用 width 动画，避免每帧 layout 重排）；
    计算分批 `setTimeout(0)` yield 保 UI 响应；取消经 `cancelledRef` 通知求解器停止
  - 弹窗动画复用 lap 同款 CSS keyframes（`captcha-closing-overlay` /
    `captcha-check-pop` / `animate-scale-in`），**不用 GSAP opacity**（rAF 节流坑）

弹窗**必须 `createPortal` 到 `document.body`**：调用方页面（如友链申请表单）外层常是
带动画（GSAP `transform`）的容器 div，内联渲染 `fixed inset-0` 会被 transform 包含块困住，
遮罩只覆盖表单卡片区域 → 「只有提交窗口模糊」。portal 用 `useSyncExternalStore`
感知挂载（SSR 首帧 false，hydration 后 true），避免 hydration mismatch 与
`react-hooks/set-state-in-effect` 规则

### 文章代码高亮与代码块增强（`components/code-highlight.ts`）

共享实现 `enhanceCodeBlocks(root, opts?)`：给容器内每个 `pre > code[class=language-x]`
包 wrapper + 头部（**语言标签 + 复制按钮**，`.md-codeblock` 系列样式见 globals.css，
已含 `.prose` 适配）并按 `language-*` 跑 hljs。另导出 `useCodeHighlight(ref, html)`
hook 包装给 React 正文容器用：

```tsx
const contentRef = useRef<HTMLDivElement>(null)
useCodeHighlight(contentRef, articleHtml) // ref 挂到 dangerouslySetInnerHTML 容器上
```

- **编辑器预览**（`markdown-editor.tsx`）与**文章正文**共用同一函数。复制交互：
  按钮内「复制 → 已复制」1.5s 回翻 + **成功 toast**（`onCopySuccess`，各处接
  `notify.success('代码已复制')`）；失败时编辑器接 `onCopyError` toast，
  文章页留空则按钮内显示「失败」
- 已接入：文章详情页、自定义页面三模板（hook 调用**必须在 early return 之前**）、
  后台实时预览（`article-preview.tsx`）。**新增长 HTML 正文容器处都要接**
- 行为约定（浏览器实测）：
  - 语言集 `highlight.js/lib/common`（含 go/ts/js/json/python/bash/yaml 等约 40 种）
  - `language-text`/`plaintext` 走 plaintext 高亮（零 token 无色，良性）
  - 真未知语言（`language-zzzunknown`）或无 `language-*` class → **原样不动**，不误判着色
  - 幂等：`.md-codeblock` 祖先检测 + `dataset.mdHighlighted`；React 重建 DOM 后自动重跑
  - 后端 `sanitize.go` 已全局放行 `class` 属性（`language-*` / `hljs-*` 不过滤）

### 侧边栏小工具（`components/sidebar-widgets.tsx`）
11 种小工具，通过 `type` 分发：

| type | 说明 | 配置项 |
|---|---|---|
| `about` | 关于本站 | content |
| `hot` | 热门文章（按浏览量） | limit |
| `tags` | 标签云 | limit |
| `search` | 搜索框 | — |
| `html` | 自定义 HTML | content |
| `profile` | 站长信息 | 头像（avatar）/ 名字（subtitle，留空回退 title）/ 简介（content）/ 社交图标（socials: {icon,url,label?}[]，icon 用 MenuIcon 图标名）+ 文章统计。居中布局：头像→名字→简介→社交图标行→统计；后台外观页 profile 编辑器含名字输入 + 社交图标增删（`SocialsEditor`，IconPicker 选图标 + URL + 名称），site-config-context 解构 subtitle/socials 白名单需同步维护 |
| `weather` | 天气（Open-Meteo，无需 Key） | city |
| `countdown` | 节日倒计时 | date, eventName |
| `clock` | 实时时钟 | — |
| `stats` | 站点统计 | — |
| `hitokoto` | 一言 | — |

```tsx
<WidgetRenderer widget={w} />
```

**样式约定**：所有小工具统一 `rounded-xl border border-border bg-card p-5`（白底卡片）。

### 通知与确认（`components/toast.tsx`）
- Toast 堆叠在**右下角**（`bottom-10 right-6`），4 秒自动消失
- 确认弹窗支持 `danger` 红样式，Enter 确认 / Esc 取消

### 敏感输入（`components/secret-input.tsx`）
```tsx
<SecretInput value={pass} onChange={setPass} isSet={form.smtp_pass_set} />
```
- 右侧小眼睛切换明文/密文
- 已保存且未输入新值时显示 `••••••••••••`

### 动画工具（`components/motion.tsx`，GSAP 封装）
全站动画统一走 GSAP（`gsap` 3.15）；**framer-motion 已彻底移除**，禁止再引入。

```tsx
<PageTransition>...</PageTransition>              // 页面淡入
<Reveal y={16} delay={0.1}>卡片</Reveal>           // 通用入场（opacity + y/x/scale/delay/duration）
<StaggerList className="grid gap-4">
  <StaggerItem>卡片</StaggerItem>                   // 交错入场（StaggerItem 现为纯透传 div）
</StaggerList>
<HoverLift>悬浮上浮</HoverLift>                    // 悬停 y:-4 上浮
<InView>滚入视口淡入一次</InView>                   // 替代 whileInView + viewport once
<Presence show={open} y={8} scale={0.96}>弹层</Presence>  // 替代 AnimatePresence：退场播完自动卸载
<button {...hoverTapScale}>按钮</button>           // 替代 whileHover/whileTap：悬停放大、按压缩放
<div {...hoverLift}>悬浮元素</div>                  // 替代 whileHover={{y:-4}}
<CountUp value={1234} />                           // 数字滚动
```
语义标签（header/aside/article/span/p…）不要换标签，用 hook 挂动画：
```tsx
const ref = useRef<HTMLElement>(null)
useReveal(ref, { y: 16, duration: 0.4 })   // 挂载时 gsap.from
```
命令式场景（响应式 rotate/x、宽度进度条、路由 key 重挂的 tab 滑块）直接在
useEffect/事件回调里 `gsap.to/fromTo`，用 `prefersReducedMotion()` 守卫。

**⚠️ 入场动画铁律（务必遵守）**：
- **只允许从可见到动的动画**：入场一律用 `Reveal / InView / useReveal / StaggerList`（自带完成清理 `clearProps` + 超时看门狗）；
  **禁止**手搓 `gsap.from(el, { opacity: 0 })`——GSAP 是 rAF 逐帧 tween，远程桌面/窗口遮挡时 rAF 被
  浏览器节流会永久停在透明态，表现为「内容被白色遮挡」（framer 时代走 WAAPI 无此问题）。
  `motion.tsx` 已全局 patch `gsap.from/fromTo` 兜底，但新代码仍应按本铁律走封装组件
- **逐行/逐项列表**（表格 tr、管理列表项）：抽行子组件 + `useReveal(rowRef, { delay: i * 0.05 })`；
  不要把动画写进 ref 回调（每次父组件重渲染都会重播动画，反复闪烁）
- 悬停/按压缩放、进度条宽度、tab 滑块 scaleX 等**非可见性动画**可自由用 `gsap.to`，卡住无感
- **进度条一律 `scaleX` 不用 `width`**：`width` 动画每帧触发 layout 重排，长页面/远程桌面（CPU 合成）下是明显卡顿源；bar 容器 `w-full`/`overflow-hidden`，bar 加 `origin-left`，动画 `gsap.fromTo(bar,{scaleX:0},{scaleX:pct/100})`（route-loader / admin/page / admin/files 均已按此实现）。同理输入框 focus 展宽（navbar 搜索框）也别 `transition-all`+`focus:w-XX`，用 `transition-[border-color,box-shadow]` 只过渡颜色、宽度瞬时变化
- **循环动画必须走 `createLoop`**（`motion.tsx`）：`repeat:-1` 的 tween 纳入全局登记，`visibilitychange` 时页面隐藏自动 `pause()`、恢复 `resume()`——标签页切后台/最小化时不再空转烧 CPU；组件卸载 `kill + releaseLoop`。已接入：`page-loader.tsx`（PageLoading/RowLoading/Spinner）、`sidebar-widgets` 的 `LoopAnim`、`maintenance-gate` 的齿轮旋转、`links` 页 hero 图标浮动
- **blur(filter) 元素禁止做 transform 动画**：装饰光斑（`blur-xl` 等）scale/y/rotate 时每帧重绘整片模糊区域，远程桌面 CPU 合成下极重；一律改用 `opacity` 呼吸（`LoopAnim kind="opacity"`，走合成层）。侧栏 CountdownWidget 光斑已按此实现
- **滚动 handler 里禁止逐帧查 DOM**：rAF 回调中逐项 `getElementById` + `getBoundingClientRect` 会反复强制同步 layout（长文章滚动明显卡顿）；headings 等在 effect 内一次性缓存数组，回调里只读缓存（article-toc 已按此实现）
- **`RowLoading` 只渲染一个旋转环**：早期每行一个环，8 行同时跑 8 个 transform 动画在软渲染环境下明显卡顿；现在首行单环 + 后续行静态文字
- **长列表 stagger 封顶**：`StaggerList` 自动把 stagger 压到「总时长 ≤ duration+0.5s」（20+ 项时逐项 0.06 会拖 1.2s+，体感像卡住）；列表行动画 delay 同样手动 cap（如 users 页 `Math.min(index*0.04, 0.3)`）

**⚠️ 性能与规则**：
- 长列表逐项入场用 `StaggerList` 一次 timeline，**不要**给每个元素自建组件
- `Presence` 内部用「渲染期同步挂载 + GSAP onComplete 延迟卸载」规避 effect 内同步 setState
- React Compiler 规则（`preserve-manual-memoization`）：**组件体内不要写 `useCallback`**，会被 eslint 报 error；把函数提到模块级或放进 effect 内

### 加载动画与路由切换（`components/route-loader.tsx` + `components/page-loader.tsx`）
- **`RouteLoader`**（挂在根 layout `body` 顶部）：GSAP 顶部进度条。
  拦截站内 `<a>` 点击（capture）+ patch `history.pushState`（覆盖 `router.push`）+ `popstate`；
  `pathname` 变化即收尾；6s 兜底自动收起
- **`PageLoading`**：区块/页面级加载动画（GSAP 双环旋转 + 墨点呼吸），`minHeight` 保持版面高度
- **`RowLoading rows={n}`**：行列表加载态（GSAP 驱动旋转环，替代旧的多行骨架）
- **`Spinner`**：inline 小号旋转环（GSAP）
- **全站不再使用 `.skeleton` 骨架图**（class 与 `@keyframes shimmer` 已从 globals.css 删除）：
  页面 `isLoading` 分支一律换成上述三个组件；路由切换期间只显示 RouteLoader 进度条，
  不会闪骨架

### 壁纸（`components/site-wallpaper.tsx`）
从 `site.wallpaper` 读取，作为 `fixed inset-0 -z-10 pointer-events-none` 的固定背景层。

容器内自下而上分四层，缺一层都会出观感问题：
1. **底色层** `bg-background`：图片解码完成前先顶上，避免首屏闪白；
2. **图片层**：`object-cover` 铺满，应用 `opacity` / `blur` / `saturate`；
   模糊会把图边往内收出透明边，故 `scale = 1 + blur/40` 略微放大盖住；
3. **遮罩层**：`wallpaper_overlay > 0` 时叠加 `color-mix(in srgb, var(--wallpaper-tone) N%, transparent)`，
   色调变量在 `globals.css` 的 `:root`（白）/ `.dark`（黑）里切换；
4. **上下渐隐**：顶部与底部各 40 高度的 `from-background/80` 渐变，避免滚动时生硬切边。

用 `new Image()` 预解码后再淡入：state 存的是**已就绪的 URL**而非布尔量，
地址一变 `loaded = loadedUrl === site.wallpaper` 自然为 false，避免在 effect 里同步 setState
（会触发 `react-hooks/set-state-in-effect` 报错）。

有壁纸时 `site-config-context.tsx` 给 `body` 挂 `has-wallpaper` 类，
`globals.css` 中该类的规则把各类「表面」统一为半透明 + `backdrop-filter`：
卡片、导航、页脚、输入框、下拉菜单、代码块、引用块都覆盖，
参数集中在 `--surface-alpha`（78%）与 `--surface-blur`（12px）两个自定义属性里。
菜单/对话框这类浮层用更高不透明度（92%）避免与背后内容打架。
另有两段无障碍降级：`prefers-reduced-transparency` 退回实心，`prefers-reduced-motion` 关掉模糊。

### 元旦进入特效（`components/new-year-effect.tsx`）
挂在根布局 `app/layout.tsx` 的 `<Providers>` 内、`<MaintenanceGate>` 内（必须能读到 `useSiteConfig()` 的 `newYearEffectEnabled` / `newYearEffectMode`；维护页激活时自动不挂载）。

- **触发条件**：`site.loaded && newYearEffectEnabled` 且（`newYearEffectMode === 'always'` 或当前时间处于北京时间 12/31–1/1 窗口）；排除 `/admin`、`/admin/*`、`/login`、`/register` 与维护模式（已播放期间跳入这些页面立即收起）。窗口用固定 UTC+8 偏移计算，不依赖访客本机时区。
- **每会话一次**：`sessionStorage` 键 `inkstone_new_year_seen_v1`（`try/catch` 兼容隐私模式），首次展示后写入；刷新或站内路由跳转不再重复。
- **视觉**：`createPortal` 到 `document.body` 的 `fixed inset-0 z-[119] pointer-events-none` 层（低于 Toast 120 / 弹窗 200+ / 路由进度条 140，不遮挡任何交互）；canvas 绘制烟花爆点（径向扩散 + 重力 + 二次方透明衰减）、底部上飘金粉与顶部飘落雪花；居中欢迎层含「新年伊始 · 万事胜意」徽章、「元旦快乐」标题、副标题与「跳过祝福，进入站点」按钮（仅该按钮 `pointer-events-auto`）。
- **退出**：欢迎层 6.2s 后自动加 `.newyear-leave` 触发 CSS 退场动画再卸载；点跳过立即退场。入场/退场/文字浮现全走 `globals.css` 的 `newyear-*` keyframes，仅金色光晕用 `opacity` 呼吸（`blur` 元素不做 transform）。
- **无障碍与性能**：`prefers-reduced-motion` 时只渲染静态欢迎层（3.6s 后收起，退场仅淡出不做缩放），不启 canvas/rAF；`document.hidden` 时经 `visibilitychange` 真正停止 rAF、恢复可见后继续；卸载时 `cancelAnimationFrame` 并移除 `resize` / `visibilitychange` 监听；窄屏（<640px）减少粒子上限与爆点频率。
- **后台配置**：「站点设置 → 节日特效」Section 提供总开关与展示时机选择（`auto` 仅元旦期间 / `always` 始终展示）。

### 菜单图标（`components/menu-icon.tsx`）
36 个 lucide 图标的注册表 + `IconPicker` 选择器。`MenuIcon({name})` 按名字渲染。
> **注意**：`Github` 等品牌图标已被新版 lucide 移除，用 `GitBranch` 替代。

---

## 页面说明

### 首页（`app/page.tsx`）
- 顶部 `max-w-7xl`，有侧边栏小工具时两栏布局
- 文章卡片：左封面（176×112）+ 右内容
- 搜索框在导航栏右侧（不在首页）
- 支持 `?category=`、`?tag=`、`?q=` 筛选

### 文章详情（`app/posts/[slug]/page.tsx`）
三层卡片结构：
1. **标题卡（`header`）**：分类徽章 + `w-1.5` accent 竖线标题（`text-balance`）+ 元信息栏；右上角 `bg-accent/5 blur-3xl` 装饰光斑
   （**只做 opacity，不做 transform**——blur 元素每帧 transform 重绘模糊区，CPU 合成下极重）
2. **正文卡**：封面（`figure` 占满卡宽 `aspect-video`）+ 正文（`proseBody`）+ 底部标签行
3. **互动卡**：点赞 / 收藏 / 分享（`ArticleShare`）/ 返回
4. **评论卡**：输入框 + 评论列表

**游客评论表单**（`post-detail.tsx`，未登录且 `site.guestComment` 为真时渲染）：
登录用户与游客共用同一个提交入口 `postComment()`，差别只在提交时是否附带
`guest_name` / `guest_email` / `guest_url`。

- **三个输入框只在未登录时出现**（昵称必填 / 邮箱选填不公开 / 网站选填）。
  邮箱占位文案随 `site.guestCommentEmail` 在"必填/选填"间切换，`canGuestSubmit`
  也据此联动，与后端 `normalizeIdentity` 的规则保持一致。
- **游客身份记忆**：提交成功后写 `localStorage`（键 `inkstone.guestIdentity`），
  下次访问自动预填。读取用 **`useSyncExternalStore`**（`readGuestIdentity` +
  空 subscribe），不用 `useEffect` + setState —— 后者会触发
  `react-hooks/set-state-in-effect`。**`getSnapshot` 必须返回引用稳定的值**：
  按原始字符串缓存对象，否则每次新建对象会让 React 认为快照一直在变而无限重渲染。
  用 `guestDirty` 标记区分"用户改过输入框"与"还没动过"，改过之后不再被记忆值覆盖
  （否则用户清空昵称会被旧值顶回来）。
- **审核提示**：`guestCommentPending`（= `!site.guestCommentFree`）为真时，
  输入框下方与提交成功提示都会说明"等待管理员审核后公开"。**不要统一提示
  "已发布"**——游客刷新页面找不到自己的评论，会以为发丢了。
- **回复框**：`CommentBubble` 收 `guestNeedsName`，昵称未填时提示
  "请先在上方评论框填写昵称"，而不是让提交必然失败。
- **删除入口**：`canDelete` 必须排除 `author.is_guest`。游客 `author.id` 是 0，
  与任何真实用户 id 都不等，但显式排除可防止将来改用别的判据时误开删除入口。
- **游客昵称外链**：填了网站时昵称渲染成 `<a rel="nofollow ugc noopener noreferrer">`
  （`nofollow ugc` 防垃圾外链传权重，`noopener` 防目标页操作本页），
  并在名字后加一个「访客」小标记。

后台「评论管理」页（`app/admin/comments/page.tsx`）展示「访客」标记、待审核/已驳回
徽章、游客邮箱与 IP，并对待审评论显示通过/驳回按钮（`setCommentStatus`）。

元信息栏：作者首字母圆形头像 + 用户名 + `·` 分隔 + 日期 + 阅读量；分隔点在窄屏 `hidden`
（`flex-wrap` 折行后不留孤立圆点），`aria-hidden` 不给屏幕阅读器念。

评论列表项：`group` + `hover:border-accent/25`，删除按钮 `opacity-0` → `group-hover:opacity-100`
（`focus-visible:opacity-100` 保证键盘可达）——平时不干扰阅读，悬停才出现。

宽度：`max-w-4xl`（无侧栏）/ `max-w-7xl`（有侧栏，两列）

**文章目录（`components/article-toc.tsx`）**：`parseToc()` 在 `useMemo` 里对正文 HTML 做 DOMParser 提取 h1-h3
（`useIsMounted` gate：SSR 无 document 返回空，hydration 后出现），ArticleToc 组件负责补锚点 id + 滚动高亮 +
点击跳转。滚动高亮的 headings DOM 在 effect 内缓存一次（rAF 回调只读缓存，不逐帧 `getElementById`）。
布局联动：**目录贴「没有侧边栏的一侧」**——无侧栏→右侧（`max-w-5xl` 两列）、侧栏在右→目录在左、
侧栏在左→目录在右（`max-w-7xl` 三列）；正文无标题则整列隐藏退回两列/单列。

**分享（`components/article-share.tsx`）**：移动端优先 `navigator.share` 原生面板，桌面端下拉菜单
（复制链接/微博/Twitter/邮件）；`useIsMounted` 不需要——`navigator.share` 运行时判定即可。

**回顶（`components/back-to-top.tsx`）**：滚动超过 480px 显示 `fixed bottom-[calc(1.5rem+env(safe-area-inset-bottom))] right-6`
悬浮按钮（safe-area 防 iOS 手势条遮挡），点击平滑回顶。目前挂在文章页（组件通用，可按需全局挂载）。
**三个要点**：①**滞回阈值**（480 显示 / 320 隐藏）——单阈值在临界点来回滚动会反复挂载重播动画，图标闪烁；
②**入场用纯 CSS `.animate-scale-in` 不用 Presence**——GSAP opacity tween 在远程桌面 rAF 节流时停透明态，
表现为「滚动后图标半天不显示」；CSS keyframes 走合成器线程无此问题（`prefers-reduced-motion` 由 CSS 自动处理）；
③scroll 监听 rAF 节流 + 函数式 setState。hover 反馈：button 用 `hoverTapScale`，箭头图标另用
`group-hover:-translate-y-0.5` 微上移（两个元素互不冲突）。

### 站点 head（`components/site-head.tsx`）+ 站点 title（`app/layout.tsx` 的 `generateMetadata`）
- **favicon**：`site-head.tsx` 只渲染一个 `<link rel="icon">`（React 19 metadata hoist 到 head），`site_favicon` 有值用自定义图标、为空回退 `/icon.svg`（`public/icon.svg`）。两点硬约束：①**必须渲染在 `SiteConfigProvider` 内层**（`app/layout.tsx` 的 `<Providers>` 内、`<MaintenanceGate>` 前），在 Provider 外 `useSiteConfig()` 只拿到 `DEFAULT_CONFIG`→永远回退默认图标；②**`app/icon.svg`、`app/favicon.ico` 必须保持删除**（Next file convention 会额外注入静态 icon link，与动态 link 并存互相抢占，实测 head 出现 3 个 rel=icon）。**2026-11 复现过**：文档当时已写「已删除」，但这两个文件实际仍在 git 跟踪中（`git ls-files frontend/app/icon.svg frontend/app/favicon.ico` 有输出），上传 favicon 后 head 里 3 个 rel=icon 并存 → 自定义图标被静态图标抢占。删除后重新 build，head 收敛为 1 个 `<link rel="icon" href="/icon.svg">`。**改动后必须用构建产物自查**：`[regex]::Matches((Get-Content .next/server/app/admin/settings.html -Raw), '<link rel="icon"[^>]*>')` 应恰好命中 1 个（`_global-error.html` 为 0 属正常，错误页不挂业务组件树）。
- **站点 title/description**：`app/layout.tsx` 用 `export async function generateMetadata()` fetch `${NEXT_PUBLIC_API_URL}/site-config` 取 `site_name`/`site_description`，`next: { revalidate: 30 }`（与后端 settings 30s 缓存对齐）+ try/catch 兜底。**不要**在 SiteHead 里渲染 `<title>`（React 19 hoist title 不复用 Next 注入的节点→多个 title 而 Chrome 只读第一个），**也不要**在 context 里 `document.title =`（会被 Next metadata 管理覆盖，实测 navbar 已显示新名而 title 不变）。副作用：全站变为 **ISR 30s**。
- **不要再在 site-config-context 里用 querySelector/appendChild 改 favicon**——运行时 DOM 操作会被 React 19 metadata 管理覆盖/清理，后台改了前台不生效（踩过）。

### RSS 订阅（后端 `/feed.xml` + 前端三处入口）

订阅源本身由后端提供（见 `backend.md` / `api.md`：gin 根路由 `/feed.xml`，
RSS 2.0 + `content:encoded` 全文，加密文章只给标题链接）。前端负责三件事：

1. **自动发现标签**（`site-head.tsx`）：
   ```tsx
   <link rel="alternate" type="application/rss+xml" title={`${site.siteName} · RSS`} href="/feed.xml" />
   ```
   这是 RSS 能否被用起来的关键。Reeder / Inoreader / FreshRSS 与浏览器扩展
   都靠它识别订阅源 —— 读者只输入域名就能订阅。缺了它，访客必须手动把
   `/feed.xml` 拼到域名后，等于把门槛抬到「得先知道 RSS 是什么」。

2. **`/feed.xml` 的可达性**（`next.config.ts` 的 `rewrites`）：
   ```ts
   { source: "/feed.xml", destination: `${backendOrigin}/feed.xml` }
   ```
   `backendOrigin` 从 `NEXT_PUBLIC_API_URL` 去掉末尾 `/api/v1` 推出。
   生产环境请求**到不了这条 rewrite** —— Nginx 的 `location = /feed.xml`
   （精确匹配，优先级高于 `location /`）直接转发给后端。这条 rewrite 只服务
   「没有 Nginx」的场景：本地 dev、直跑 `next start`、二次部署。
   **缺了它这些环境里页脚订阅链接会 404**（实测 dev 下就是 404）。

3. **三处订阅入口**：
   - 页脚：图标按钮 + 导航菜单项（`site-footer.tsx`，原有）
   - 首页列表底部：翻到末尾的读者正是想持续跟进的人，给一处不打断阅读的
     文字入口（`home-client.tsx` 的 `ArticleListSection`）
   - 文章页分享菜单末尾：用 `<a href="/feed.xml">` 而非 `window.open`，
     让装了 RSS 扩展的浏览器直接接管（`components/article-share.tsx`）

后台「站点地图」页另有一张 `feed.xml` 卡片（地址由 `sitemap.frontend_url`
拼出，`/feed.xml` 不在 `/api/v1` 下所以不能从 API 基址推），提供打开与复制。

### 友情链接页（`app/links/page.tsx`）

前台 `/links` 做三件事：展示已通过审核的友链、说明失效原因、接收自助申请。

**页面结构**（对齐 Butterfly `flink` / FixIt 等主流主题的友链页）：

1. 顶部一行概览：「这里住着 N 位朋友 · 另有 K 个站点暂时失联」+「随便逛逛」随机跳转按钮（从可达站点里随机开一个）。**不要**做成带边框的统计卡片——那会让页面像管理后台
2. **按分组展示**：每组渲染 `分组名 + 数量` 标题再排卡片。分组名来自后端 `group_name`，空串是「默认分组」；只有存在多个分组时才给默认分组补一个「其他」标题，否则单个平铺列表上方挂个「其他」纯属噪音
3. **卡片**：圆形头像（`rounded-full`，主流友链卡片都是圆形）+ 名称 + 简介，整卡外链，hover 抬升
4. **失效站点折叠区**：`<details>` 收起，标题带数量，展开后是灰度卡片
5. **申请区**（`ApplyForm`）

**没有视觉 hero 区**：页面顶部原先有「图标 + 大标题 + xx 的朋友们 · 共 N 个站点」的渐变卡片，已按要求移除。标题改用 `<h1 className="sr-only">` 保留，供搜索引擎与屏幕阅读器取用——删掉整块 hero 时不要把 `h1` 一起删光，页面会失去主标题语义。相应地 `friend_links_intro` 目前**没有前台展示位置**。

- **卡片列表**：可达站点正常外链跳转；不可达的降级为非链接卡片——图标灰度、地址只给 `masked_url`（`MaskURL` 脱敏），并显示后端返回的 `last_error`（「连接超时」「域名解析失败」「HTTP 503」…）。只显示「已失效」的话访客只能猜测，写明原因才知道是对方关站还是临时抽风
- **本站友链信息（`SiteLinkInfo`）**：交换友链要求对方向本页挂链接，所以把站名/地址/图标/简介列出来，点击即复制，省去对方翻页脚去猜。地址取自 `window.location.origin`，用 `useSyncExternalStore` 读取（`getServerSnapshot` 返回空串以保证 SSR/CSR 一致），**不能**用 `useEffect + setState`——后者触发级联渲染，且被 `react-hooks/set-state-in-effect` 规则直接拦下。信息下方还给出**可直接粘贴的 `<a>` 友链代码**（含复制按钮），拼接时属性值必须转义 `&"<>`，否则站点名带引号会拼出非法标签
- **申请表单**：站点名/地址必填，简介 120 字、图标可选；人机验证复用 `useCaptcha('comment')`（与评论同场景，一次配置两处生效）；重复提交由后端按规范化 URL 去重（审核中 / 已是友链都会拒绝）

**别加的东西**：搜索框、排序下拉、统计卡片。友链页通常只有几十条，这些控件让页面显得像后台列表页，反而稀释了「朋友们」的氛围。随机跳转 + 分组已经足够。

### 管理后台（博客站 `/admin` 全功能）

`frontend/app/admin/`（15 个一级页面 + 4 个 new/edit 子路由，共 19 个 `page.tsx`）：站内 `layout.tsx` 做**权限守卫**（未登录跳 `/login`，非管理员显示「需要管理员权限」）+ 分组导航；navbar「后台管理」按钮、登录分流（admin 角色跳 `/admin`）、首页空态「写文章」都指向这里。

#### 导航结构（Beta1.29 重排：18 项平铺 → 15 项四组）

| 分组 | 条目 |
|---|---|
| （无标题） | 概览 |
| 内容 | 文章管理 / 页面管理 / 分类与标签 / 评论管理 / 文件管理 |
| 站点 | 友情链接 / 外观管理 / 站点地图 |
| 安全 | 安全防护 / IP 管理 |
| 系统 | 用户管理 / 站点设置 / 系统维护 / 网站日志 |

为什么这么分：

- **平铺 18 项的痛点**：一屏放不下，滚到底才看得到「网站日志」；而且「回收站」与「关于系统」视觉同级，实际使用频率差两个数量级。
- **分组标题是折叠按钮**：默认全展开（约 312px，720p 也放得下），点标题可收起不常用的组。折叠状态存 `localStorage['admin_nav_collapsed']`，**用 `useSyncExternalStore` 订阅**而不是「effect 里 setState」——项目开了 `react-hooks/set-state-in-effect`，同步 setState 直接报 error（见下方「折叠状态的实现约束」）。
- **当前所在分组强制展开**：`group.key !== activeGroupKey` 才允许折叠。否则用户收起过某组、又通过链接进到该组内的页面时会「进了页面却找不到自己在哪」。
- **`isActive` 支持 `prefix: false`**：概览是 `/admin` 且必须精确匹配，否则所有后台路由都会把它点亮（`pathname.startsWith('/admin')` 恒为 true）。其余条目按 `item.href` 或 `item.href + '/'` 前缀匹配。

#### 三组已合并的同源功能

| 合并前 | 合并后 | 理由 |
|---|---|---|
| 文章管理 + 回收站 | `articles` 页的「全部 / 已发布 / 草稿 / 回收站」筛选标签页 | 同一张表、同一套删除/还原语义。删完文章下一步必然是去回收站确认，来回跳页只是多两次导航 |
| 标签管理 | `taxonomy` 页（分类 / 标签两个标签页） | **分类的增删改接口一直存在，前端此前没有任何入口**（只能在写文章下拉框里选已有分类，建不了也改不了名）。顺带补齐这个缺口 |
| 系统更新 + 备份恢复 | `system` 页（版本与更新 / 数据备份） | 运维看到「有新版本」后第一步就是备份，两页本就该相邻，此前分居侧栏两处 |
| 关于系统 | 概览页底部的「关于本系统」区 | 全是静态介绍与版本信息，访问频率接近零，却占侧栏最后一行 |

**旧路由保留为跳转页**：`backups/page.tsx` 与 `system-update/page.tsx` 只剩 `router.replace('/admin/system')`（用 `replace` 不留历史中间页）。`trash/`、`tags/`、`about/` 已直接删除。

#### 折叠状态的实现约束（别改回 useState + useEffect）

```ts
// ✅ 现在：外部系统订阅
const collapsed = useSyncExternalStore(subscribeCollapsed, getCollapsedSnapshot, () => EMPTY_COLLAPSED)

// ❌ 会报 react-hooks/set-state-in-effect
useEffect(() => { setCollapsed(readCollapsed()) }, [])
```

`getSnapshot` 必须返回**稳定引用**，否则 React 判定为无限更新并抛错。所以模块级缓存了 `collapsedSnapshot` + `collapsedRaw` 两个变量：只有 `localStorage` 里的字符串变了才换新对象；写入时同步更新缓存并通知监听器。

#### 后台顶部导航与前台化差异

`components/navbar.tsx` 在 `/admin` 下（`isAdminRoute`）：

- **品牌区不再是 `<Link>`**：改为纯标识（同级渲染 `<span>`），后面接 `/ 管理控制台` 面包屑。点品牌回首页会让正在写文章的人误触离开。
- **主导航整体不渲染**：那些入口与左侧栏功能重复，点进去会离开工作台。
- **搜索框不渲染**：搜的是前台文章，后台维护时用不上，留着只挤占顶栏并诱导误触。

#### 后台不渲染页脚
`components/site-footer.tsx` 在 `/admin` 及其子路由返回 `null`（判定 `isAdminRoute` 与 `navbar.tsx` 同款）：后台是全屏工作台，页脚品牌区与「导航」列（含自定义菜单、隐私政策、用户协议）在这里既重复又会把管理员带回前台。早返回必须放在 `useSiteConfig()` / `usePathname()` 之后，避免后台/前台两条渲染路径 hook 数量不一致。前台各页仍正常显示页脚。

#### 壁纸不进后台内容区（`.admin-surface`）
壁纸是访客站的展示元素，`body.has-wallpaper` 却挂在 `<body>` 上，于是后台卡片跟着变成 `--surface-alpha: 78%` 半透明：深色壁纸会直接从表格、表单、导航标题背后透上来（实拍过「分类与标签」页，空态文案几乎读不出来）。

后台容器加 `admin-surface` 类（`app/admin/layout.tsx` 根 div），在 `globals.css` 里把这个变量抬到 `100%`——**不改 `--surface-alpha` 的全局值**，只覆盖后台作用域；所有已收口的规则（卡片/输入框/下拉/代码块）会一起变实心，不必逐个覆盖。另加 `.admin-surface::before` 一层 `position: fixed` 的实底，否则内容区之间的空隙仍会露出壁纸。同域内 `backdrop-filter` 一并关掉（表面已实心，模糊只是白耗 GPU）。

#### 新增接口：分类管理
`lib/api.ts` 新增 `fetchCategoryTree` / `createCategory` / `updateCategory` / `deleteCategory`，类型 `CategoryNode`（`lib/types.ts`，含 `parent_id` / `depth` / `article_count` / `children`）。

⚠️ **后端 `depth` 从 1 起算**（顶级分类 = 1，见 `service/taxonomy_service.go` 的 `categoryDepth`）。前端缩进必须用 `Math.max(0, node.depth - 1)`，直接把 `depth` 当级数会让顶级分类也缩进一格，看起来凭空多一层父级。

#### 共用分段标签页组件
`components/admin-tabs.tsx` 导出 `AdminTabs` / `AdminTabPanel`。**只用于「同一实体/同一件事」的不同视角**（文章/回收站、更新/备份、分类/标签）——不同领域的功能（如安全防护里的验证码与 IP 封禁）不要塞进 tab，那会让侧栏点进来的人一脸茫然地数标签页。

`AdminTabPanel` 用 `key={value}` 强制重挂：内容区常带自己的 `useReveal` 入场动画，不重挂的话第二次切回来动画不再播，视觉上像卡住了。

#### 后台页头与空态（`components/admin-page.tsx`）
16 个功能页此前各写一份 `<h1> + <p>` 与虚线空态，图标尺寸/着色、`items-center` 与 `items-start`、操作区 `gap-2` 与 `gap-3`、空态 `p-16` 与 `py-16` 全是各写各的。现统一为两个共享组件：

```tsx
<AdminPageHeader
  title="标签管理"
  description={<>共 {tags.length} 个标签</>}   // 允许 ReactNode：可塞徽章、用量
  icon={TagIcon}                               // 可选，统一 24px + text-accent
  actions={<button …>保存</button>}            // 可选，窄屏自动换行到标题下方
/>

<AdminEmpty icon={TagIcon} title="还没有标签" hint="可选第二行" action={<可选按钮/>} />
```

硬约束：
- 后台页头**一律**走 `AdminPageHeader`，不要再手写 `<h1 className="text-2xl font-bold tracking-tight">`。唯一例外是概览页末尾「关于本系统」区的 logo + 站名 + 版本徽章 Hero 横排（原独立「关于系统」页，现在是 `AboutSection` 而非页面级标题）。
- 页面级 **不要再用 `PageTransition`**：`admin/layout.tsx` 的 `<Reveal duration={0.45}>` 已统一负责后台入场，页面内再包一层会二次淡入。9 个页面原有的 `PageTransition` 已全部改回普通 `<div>`。
- 列表页空态一律 `AdminEmpty`（自带 `card-flat` + 虚线边框 + `mt-6`）。**卡片内部**的小空提示（`rounded-lg border-dashed p-6`，如版本与更新页的发布说明为空）保留原样，不要硬套 `AdminEmpty`——它是页面级组件，塞进卡片会撑高并多出一层阴影。
- 后台卡片圆角统一 `rounded-xl`；`rounded-2xl` 只留给浮层、弹窗、头像/图标容器，以及背景不是 `bg-card` 的提示块（amber 告警、accent 待生效块）。
- 主按钮统一 `shadow-md shadow-accent/25`（旧代码里 `shadow-lg shadow-accent/25` 已收敛）。
- 编辑页（`/admin/pages/new|edit`）的宽度与内边距由 `components/page-admin.tsx` 的 `mx-auto max-w-4xl` 提供，**不要再叠 `px-4 py-10`**：`admin/layout.tsx` 已有 `px-4 py-6 sm:px-6 sm:py-8`，叠加会让标题离导航远一截。文章编辑页（`article-editor.tsx` 的 `px-4 py-8`）是跨场景共享组件（`/me/articles/*` 也在用，前台没有内层 padding），**不要动**。

#### 站点地图页（`frontend/app/admin/sitemap/page.tsx`）
- 数据：`useQuery(['admin','sitemap'], fetchSitemapData)`（GET `/admin/sitemap`）
- 统计卡：URL 总数 + 分组计数徽章；sitemap.xml 入口卡（打开/复制地址）；robots.txt 预览卡（复制内容）；
  feed.xml 卡片（RSS 订阅源地址，由 `sitemap.frontend_url` 拼出 + 打开/复制）
- 分组列表：基础页面/文章/独立页/分类/标签（后端 `collectEntries()` 分组顺序），条目表格（名称/地址/频率/权重/最后更新）
- 顶部搜索框按名称或地址前端过滤（服务端数据一次性拿全）

#### 网站日志页（`frontend/app/admin/logs/page.tsx`）
- 列表样式：表格行（表头 + `divide-y` 分隔行），桌面端 `md:grid-cols-[18px_minmax(0,1fr)_150px_110px_130px]`（状态/操作+详情/时间/用户/IP），
  移动端 flex-wrap 两行堆叠；点击行展开完整详情（`whitespace-pre-wrap`）与 UA，未展开时详情 `truncate` + `title` 全文
- 统计卡片：日志总数 / 今日新增 / 失败操作 / 当前筛选数（数据来自 `GET /admin/logs/overview`）
- 筛选：分类 tab（带分类计数）+ 关键词搜索（操作/详情/IP，回车触发）+ 结果下拉（全部/仅成功/仅失败）+ 时间范围下拉（全部/今天/近 7 天/近 30 天 → `from=YYYY-MM-DD`）
- 列表：成功/失败图标、分类徽章、操作、详情（超 48 字折叠 + 「展开/收起」）、用户名#ID、IP、时间、UA（截断 + title 全文）
- 导出 CSV：`downloadLogs()` 用 `fetch + Bearer` 直接取 blob（**不能走 `api()` JSON 客户端**），401 时 `tryRefresh()` 刷新重试；通过 `a[download]` + `URL.createObjectURL` 触发浏览器下载
- 分页：每页 30 条

#### IP 管理页（`frontend/app/admin/ip-access/page.tsx`，Beta1.29 新增）
三段信息按「先看全局 → 再看是谁 → 最后动手」排列：

1. **概览卡片**：窗口请求数（含 IP 数）/ 最忙的 IP / 生效封禁 / 丢弃记录
2. **高频 IP 表**：按请求量排序，点击行展开该 IP 的路径分布（带状态码着色，
   4xx 橙、5xx 红），行内直接封禁/解封
3. **封禁记录 + 访问明细**：前者用于管理（含已过期，标「自动/手动」），后者用于取证

时段用 `WINDOW_OPTIONS`（近 5 分钟 / 1 小时 / 24 小时 / 7 天）表达而非日期选择器：
排查 CC 时关心的永远是「最近 5 分钟」，让运维手填日期反而更慢。
明细的 `from` 由所选窗口换算成 ISO 字符串，与上方排行保持同一口径。

**易踩的坑**：

- 展开行用 `<Fragment key={row.ip}>` 而非 `<>…</>`——简写不能挂 key，循环里会触发
  React 的 missing key 警告，且展开状态会错位；
- `bans` 用 `useMemo(() => bansQuery.data?.bans ?? [], [bansQuery.data])` 包一层：
  `?? []` 每次渲染都新建数组，直接当下方 `useMemo` 的依赖等于白做；
- 封禁表的「剩余」列与「解封」按钮必须 `whitespace-nowrap`，
  否则窄列会把「1 小时 59 分钟」和两个字挤成竖排。

`createIPBan` 的 `minutes` 三态（不传 = 默认时长 / 0 = 永久 / >0 = 指定分钟）
在页面里由空输入框 → `undefined`、`"0"` → `0` 完成映射。

#### 安全防护页的 IP 封禁配置块（`frontend/app/admin/security/page.tsx`）
在上述日志页同级的「安全防护」页里，`限流阈值` 之后新增 `IP 访问封禁` 一个 Section：
两个 Toggle（记录开关、自动封禁开关）+ 四个数字输入（窗口/上限/封禁时长/保留天数）
+ 一个白名单 textarea。

「记录开关」与「自动封禁开关」分开是刻意的：默认只记录、不自动封。
谁都不希望升级完第二天发现搜索引擎爬虫被自己站点封了——
先让运维在「IP 管理」页看清楚常态流量，再把阈值调到常态之上并打开自动封禁。

### 用户中心（`app/me/page.tsx`）
所有登录用户可用：账户安全（改用户名/密码）、我的文章、我的评论。

#### 系统维护页（`frontend/app/admin/system/page.tsx`，Beta1.29 合并）
原「系统更新」与「备份恢复」两页的合并体，内含两个标签页：**版本与更新** / **数据备份**。正文分别在 `components/system-update-panel.tsx` 与 `components/backup-panel.tsx`。

**为什么抽成组件**：操作按钮（刷新状态 / 检查更新 / 立即备份）留在**面板内部**而不是页头 `actions`。页头 actions 是整页共用的，接到 tab 上就得把 mutation 提升到父组件，换来的是「切到备份 tab 后，页头还挂着检查更新按钮」这种错位。

**该页刻意不读 `searchParams`**：那会让整页依赖 `useSearchParams`，在 App Router 下退化成 CSR bailout，必须再包一层 `Suspense` 才能静态化。旧路由 `/admin/backups` 只是跳到本页，多一次点击远比这层复杂度划算。

##### 版本与更新（原 `/admin/system-update`）
后台**不执行更新**：面板只负责告诉你有新版本，更新动作由运维在服务器上手动完成。
- 数据：`useQuery(['admin','system','update'], fetchUpdateStatus)`（GET `/admin/system/update`，**后端不联网**）；
  已去掉 `refetchInterval`——没有后台任务可等，只在进入页面与点「刷新状态」时读一次
- 进入页面自动检查一次：本地 `version.last_checked` 为空或超过 10 分钟才触发 `checkSystemUpdate()`（`autoChecked` ref 保证只触发一次，避免循环）
- 检查更新：`checkSystemUpdate()` → 把返回的 `update` 直接 `setQueryData` 写回缓存（不额外请求）
- 有新版本时显示醒目提示卡（`version.update_available`）：commits 模式写「上游有 N 个提交」，releases 模式写「发现新版本 vX」
- 「手动更新步骤」卡：两段命令（源码/二进制 与 Docker Compose），路径统一用 `/path/to/inkstone` 占位，装更新前提醒备份数据库与 `data/`
- **已移除、不要加回来的 UI**：`SyncButton`（立即更新）、`StagePanel`（进度条）、「回滚」面板、`pending` 卡里的操作入口。
  版本对比、更新日志/发布说明、更新历史仍是只读信息，保留
- 后端契约：`UpdateOverview.manual_only` 为 true（默认）时 apply/rollback 返回 **403**；前端不调用这两个接口，
  `lib/api.ts` 里保留函数并注明已停用（避免其它调用点编译失败）
- 想恢复一键更新：运维显式设 `UPDATE_MANUAL_ONLY=false` 并重启后端，同时需把被删的入口补回来（属于功能回退，不是配置开关）

##### 数据备份（原 `/admin/backups`）
- 汇总卡：备份份数 / 总占用 / 单份体积（单份用 `total_size / total` 现算）
- 列表：文件名（`font-mono`）、大小、创建时间、来源徽章（`manual` 手动备份 / `update` 更新前自动）
- **刻意不提供一键还原**：导出的是 JSON 内容快照，不是 `pg_restore` 能直接消费的转储文件；直接灌回生产库会绕开系统的入库校验与消毒逻辑。页面底部「如何恢复备份」把这条写清楚，并指向 `deploy/backup.sh` 的 `pg_dump` 方案
- 下载走 `downloadBackup()`（内部 `fetch + Bearer` 取 blob），**不能改成普通 `api()` 调用**——`api()` 只 `res.json()`

#### 概览页的「关于本系统」（原 `/admin/about`）
`app/admin/page.tsx` 末尾的 `AboutSection`，内容与原独立页一致（Hero + 版本提交 + 系统介绍 + 技术栈 + 功能特性 + 项目主页），数据来自 `fetchSystemInfo()`。

保留原页的一个关键修复：技术栈卡片的入场动画必须用 `gsap.fromTo` 并**显式写出终态** `opacity: 1, x: 0`。用 `from` 只声明起点、终点依赖 GSAP 记住的当前值，而父级 section 的 `useReveal` 在同一批里也写 `transform/opacity`，两边抢同名属性时会有一方被覆盖——实测结果是动画被打断在 `opacity≈0.1` 的半透明态，卡片文字几乎看不见。

`fetchSystemInfo` 失败时页面显示一条明确的错误条（`infoQuery.isError`），不能让页面看起来「一切正常但全是占位符」。

#### 分类与标签页（`frontend/app/admin/taxonomy/page.tsx`，Beta1.29 新增）
原「标签管理」页扩写，两个标签页：

- **分类**：新建（名称 + 父级下拉，父级选项把树拍平并按层级用全角空格缩进）+ 树形列表（按 `depth` 缩进、`ChevronRight` 标记子级、显示各分类直接文章数）+ 行内重命名/删除。删除确认会说明「有 N 篇文章会变成未分类」而不是连文章一起删
- **标签**：原标签页逻辑原样搬入（新建 / 重命名 / 删除，网格布局）

⚠️ 后端 `depth` 从 1 起算，缩进用 `Math.max(0, node.depth - 1)`；`depth <= 1` 判为顶级（accent 着色）。

两个 mutation 的 `invalidate` 同时失效 `['categories']` 与 `['tags']`：分类改动会影响树、编辑器下拉（走扁平 `/categories`）与前台导航。

#### 文章管理页的回收站标签页
`app/admin/articles/page.tsx` 的四个筛选：全部 / 已发布 / 草稿 / 回收站。前三个走 `fetchAdminArticles`，回收站走独立端点 `fetchArticleTrash`。

关键实现：两个 `useQuery` 各自带 `enabled`，**互不请求**（`enabled: !isTrash` / `enabled: isTrash`）。`total` 也要跟着切——否则回收站 tab 会显示文章总数，翻页器直接错乱。

---

## 样式规范

### 动画与感知性能
- **路由切换不显示骨架**：导航期间由 `RouteLoader` 顶部 GSAP 进度条提示；页面数据加载态统一
  `PageLoading` / `RowLoading` / `Spinner`（GSAP 动画）。`.skeleton` 与 `@keyframes shimmer` 已删除，
  **禁止新增骨架图**；首屏页头/按钮常驻、仅数据区显示加载动画，避免整块跳变
- **进度条动画用 `gsap.to(width)`**，`SPA` 内由 effect 按数据驱动；tab 滑块用路由/状态 `key` 重挂 + `scaleX` 入场
- **纯 CSS keyframes 保留**：列表逐项淡入（`.list-stagger > li`）、tab 切换淡入（`.tab-enter`）、
  极验成功对勾（`@keyframes captcha-check-pop`）等为轻量装饰；组件级交互动画一律 GSAP
- **`prefers-reduced-motion: reduce` 全局降级**：`.animate-fade-*`/`.list-stagger`/`.tab-enter` 由 CSS 关闭；
  GSAP 侧由 `prefersReducedMotion()` 统一守卫（motion.tsx / page-loader.tsx 内已处理）

### 视觉层次约定
- **入场时机**：Section 用 `<InView>`（长页面进入视口才播）、悬停微浮用 `{...hoverLift}`；
  tab/导航高亮滑块用 `key` 重挂 + `gsap.fromTo(scaleX)`（单元素，非列表）
- **层次靠阴影而非加粗边框**：卡片一律带 `.card-flat`（或 `.card-hover` / `.card-raised`），
  不要用更深的 `border` 颜色来制造层次——深浅主题下同一 `border` 值的对比度差异很大。
  详见下方「卡片阴影」与「菜单项的圆角与阴影」两节

### 统一的设计令牌（`app/globals.css`）
```css
--background, --foreground, --muted, --muted-foreground,
--border, --card, --accent
```
Tailwind 中直接用 `bg-card`、`text-muted-foreground`、`border-border`、`text-accent` 等。

除颜色外还有三组「效果令牌」，都在 `:root` / `.dark` 里成对定义（浅色与深色取不同强度，
深色背景吸光，阴影必须加重才可见）：

```css
--wallpaper-tone      /* 壁纸遮罩色调：浅色 #fff / 深色 #000，见「壁纸」节 */
--menu-shadow-hover / --menu-shadow-active / --menu-glow-active   /* 菜单项阴影 */
--card-shadow-flat / --card-shadow-hover / --card-shadow-raised    /* 卡片阴影 */
```

### 常用样式组合
```
卡片：    card-flat rounded-xl border border-border bg-card p-5
可点击卡片：card-hover rounded-xl border border-border bg-card p-5（悬停时抬升 2px + 加深阴影）
浮层卡片：card-raised rounded-2xl border border-border bg-card（下拉菜单等，另有 shadow-2xl 的除外）
按钮(主)：rounded-lg bg-accent px-5 py-2 text-sm font-medium text-white shadow-md shadow-accent/25
按钮(次)：rounded-lg border border-border px-4 py-2 text-sm hover:border-accent/40 hover:text-accent
输入框：  lib/ui.ts 的 inputClass
勾选框：  见下方「自定义勾选框」
加载态：  PageLoading / RowLoading / Spinner（components/page-loader.tsx，GSAP；skeleton 已移除）
```

### 卡片阴影（`.card-flat` / `.card-hover` / `.card-raised`）

项目里的卡片统一是「`rounded-xl border border-border bg-card`」这一套。
此前只有首页/搜索/分类等列表卡带 `shadow-sm`，后台分区卡片**完全没有阴影**，
页面整体偏平、层次全靠边框硬撑。现在收口为三个类，全站 57 处卡片共用：

| 类 | 用途 | 静息 → 悬停 |
|---|---|---|
| `.card-flat` | 静息卡片（绝大多数） | 一层轻阴影 → 不变 |
| `.card-hover` | 可点击卡片（列表项） | 轻阴影 → 加深 + `translateY(-2px)` |
| `.card-raised` | 需强调的浮层卡片 | 明显抬升阴影 → 不变 |

三条硬约束：

1. **不要直接给 `.bg-card` 加阴影**。`.bg-card` 被导航按钮、下拉项等小元素大量复用，
   统一加阴影会让这些本不该有阴影的元素一起变脏。必须用显式类。
2. **同一元素不要同时挂 `card-flat` 与 `shadow-sm` / `hover:shadow-lg`**。
   两套阴影会叠加成脏影。已把旧代码里的 `shadow-sm ... hover:shadow-lg hover:shadow-accent/5`
   全部归并到 `card-flat` / `card-hover`。
3. **壁纸模式下阴影自动降一档**。`body.has-wallpaper` 下卡片本身已是半透明 + `backdrop-filter`，
   再叠重阴影会显脏，故统一压到最轻一层（`.card-flat`/`.card-hover`/`.card-raised` 都受影响）。
   注意这条只作用于**类**，用内联 `shadow-[var(--card-shadow-flat)]` 的首页文章卡片不受影响——
   它外层已有 `HoverLift` 的 GSAP 位移，若再加 `.card-hover` 的 transform 会两套位移打架。

### 菜单项的圆角与阴影（`.menu-item` / `.menu-item-active`）

后台侧边栏、前台用户下拉、前台移动端抽屉三处菜单共用同一套观感：

```tsx
// 普通项
className="menu-item flex items-center gap-2.5 px-3 py-2 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
// 激活项（当前所在页）
className="menu-item menu-item-active flex items-center gap-2.5 px-3 py-2 text-sm bg-accent text-white"
```

- **圆角 0.75rem**（原为 `rounded-lg` 的 0.5rem）。菜单项高度约 36-40px，
  0.75rem 接近半高的一半，是「柔感但保留矩形轮廓」的取舍：比 0.5rem 饱满，
  又不像 `rounded-full` 那样在长标签上失衡。
- **阴影三档**：静息无阴影（不干扰阅读）→ 悬停 `translateY(-1px)` + 轻阴影
  → 激活态两段中性阴影 + **accent 着色光晕** + 1px 内描边（`outline`），三重强调叠加，
  避免只靠背景色在深浅主题下对比度不一。
- **只过渡 `background-color / color / box-shadow / transform`**，不动 layout 属性，避免悬停时文字抖动。
- **`prefers-reduced-motion` 下移除位移**，只保留颜色与阴影变化；
  壁纸模式下悬停阴影减淡一档，避免与背景模糊叠加显脏。

### 自定义勾选框（`app/login/page.tsx` 的「记住我」）
原生 `<input type="checkbox">` 各平台渲染差异大（Windows 偏方、macOS 偏圆），且 `accent-color`
只能改填充色、改不了尺寸圆角与选中动效，因此表单里的勾选框统一走「原生控件降级 + 自绘视觉」：

```tsx
<label className="group flex cursor-pointer items-start gap-2.5 text-sm">
  {/* sr-only 只保留语义、键盘焦点与 checked 状态 */}
  <input type="checkbox" checked={...} onChange={...} className="peer sr-only" />
  {/* 视觉方框：18×18、圆角 5px；选中填 accent + 白勾 + 柔和投影 */}
  <span aria-hidden="true"
    className={`mt-px flex h-[18px] w-[18px] shrink-0 items-center justify-center rounded-[5px]
      border transition-all duration-200 ease-out
      peer-focus-visible:ring-2 peer-focus-visible:ring-accent/40
      peer-focus-visible:ring-offset-2 peer-focus-visible:ring-offset-card
      ${checked ? 'border-accent bg-accent shadow-[0_2px_8px_-2px_var(--accent)]'
                : 'border-border bg-background group-hover:border-accent/60 group-hover:bg-muted/50'}`}>
    <svg viewBox="0 0 12 12" fill="none" aria-hidden="true"
      className={`h-3 w-3 text-white transition-all duration-200 ease-out
        ${checked ? 'scale-100 opacity-100' : 'scale-50 opacity-0'}`}>
      <path d="M2.6 6.2 4.9 8.5 9.4 3.9" stroke="currentColor" strokeWidth="1.7"
        strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  </span>
  <span className="font-medium transition-colors group-hover:text-accent">记住我</span>
</label>
```

约定与理由：
- **输入用 `peer sr-only`，方框是它的兄弟节点**：`peer-focus-visible:ring-*` 靠 `~` 兄弟选择器生效，
  键盘 Tab 聚焦时方框出现光环；鼠标点击不触发 `:focus-visible`，不会有多余光环
- **选中外观用受控 state 的条件类名，不用 `peer-checked:`**：对勾 `<svg>` 在方框 `<span>` 内部，
  不是 input 的兄弟，`peer-checked:` 选不中它（要写 `peer-checked:[&>svg]:` 之类任意变体才行，
  可读性差且依赖 Tailwind 变体解析）。受控组件下 state 与视觉本来同源，直接条件类名更直白。
  副作用：SSR 直出 `checked` 对应的样式，与客户端首帧一致，无 hydration mismatch
- **动画只走 CSS `transition`**（缩放 + 淡入 + 底色/描边），不用 GSAP——避免 rAF 被节流后
  卡在中间态（见 `SKILL.md` 里「GSAP 入场动画被 rAF 节流卡透明」一坑）
- 文案里的「30 天」不要改成含糊的「记住我」：用户需要知道这个勾选把登录态延长多久

### 正文排版（`lib/ui.ts` 的 `proseBody`）
文章正文（`app/posts/[slug]`、独立页 `app/p/[slug]`）统一用 `proseBody` 常量，**不要再手写 prose 类串**。约定：
- `prose-lg` + `prose-p:leading-[1.8]` + `text-pretty`：中文长文阅读舒适区
- 段间距用 **em**（`prose-p:my-[1.1em]`）而非固定 rem：标题/字号缩放时段落节奏同步缩放
- `prose-headings:scroll-mt-24`：目录锚点跳转不被 sticky 导航遮挡
- h1/h2/h3/h4 层递字号 + `prose-h2:border-b` 分隔线、引用浅底色圆角、图片边框阴影、代码块描边：结构层次
- `.prose table` 的框线/表头底色/斑马纹在 `globals.css` 单独定制；`::selection` 用 accent 底色

**`.prose-reading` 标记类**（`proseBody` 里紧跟在 `prose` 后）：`proseBody` 目前只被文章详情与独立页引用，
但**全站还有三处裸 `prose` 容器**（`markdown-editor.tsx` / `rich-editor.tsx` / `article-preview.tsx` 的编辑器预览），
它们共用 `@tailwindcss/typography` 的 `.prose` 基础样式。因此**只想作用于文章正文的增强样式一律挂 `.prose-reading`**，
直接写 `.prose xxx` 会连后台编辑区一起改：
- `max-width: 84ch` + `margin-inline: auto`：比 typography 默认 65ch 宽不少，减少宽卡片里的孤行、让宽列真正被用上
- `h2`/`h3` 左侧 accent 竖线（`::before` 绘制，h3 更细更淡）：与文章头部视觉语言一致，且不占布局、不影响目录锚点 id
- 首段 `> p:first-of-type` 轻微放大 + 提亮：形成「导语」观感
- 外链 `a[href^="http"]::after` 加 `↗` 箭头提示会跳站外

> 注意：`.prose-reading` 与 `max-w-none` 同为单类选择器（specificity 相同），
> 靠**源码顺序**决定胜负——`globals.css` 里 `@import "tailwindcss"` 在最前，故这些规则写在文件后段即生效。

### 文章列表卡片（`app/home-client.tsx` 的 `ArticleCard`）
- **分页容器宽度**：有侧栏 `max-w-[88rem]`（1408px，减 280px 侧栏 + 32px gap 后文章列约 1096px）、
  无侧栏 `max-w-6xl`（1152px）。`Suspense` 兜底宽度对齐 **88rem**——加载态渲染时还不知道有没有小工具，
  取宽的一档才不会出现「先窄后宽」的跳动
- 卡片用 `flex-col`（窄屏）/ `sm:flex-row`（宽屏，左封面 240×144 = `sm:w-60 sm:h-36`）；
  封面 `object-cover` 悬停 `scale-110`。`sizes` 必须同步改成 `(max-width: 640px) 100vw, 240px`，
  否则 Next/Image 会按旧的 176px 取图，宽屏下糊掉
- 顶部 accent→purple 渐变细条：`origin-left scale-x-0` → `group-hover:scale-x-100`
  （**只做 transform 不做 width 动画**，避免每帧 layout 重排）
- 右侧内容区 `flex flex-col`，元信息行 `sm:mt-auto sm:pt-4`：宽屏时元信息贴卡片底部，多张卡片高度对齐
- **摘要 `line-clamp-3` 而不是 2 行**：后端摘要上限 `defaultExcerptRunes = 120` 字（见
  `backend/internal/service/excerpt.go`），**121 字含省略号**，两行放不下。放宽到 3 行后，
  窄屏能多读到约三分之一的内容；桌面宽列下 120 字常一行就够，clamp 不会截断
- 元信息：作者头像（首字母圆形）+ 用户名 · 日期 + 阅读量；标签贴右（`ml-auto`，最多 3 个）。
  标签**不限 `sm` 以上**：移动端元信息行本就是 `flex-wrap`，标签会自然换行，隐藏反而丢掉信息

### 文章目录（`components/article-toc.tsx`）外观
目录卡片：`rounded-xl border border-border bg-card/60 p-3` 半透明卡 + `sticky top-24`；
条目 `truncate` + `title` 全文（长标题不撑破侧栏），高亮项 `border-accent text-accent`，悬停补 `border-border`。

### 文章详情页（`app/posts/[slug]/post-detail.tsx`）
- **布局宽度**（`layoutClass`，按「有无侧栏 × 有无目录」四象限切换）：有侧栏一律 `max-w-[88rem]`，
  目录列 `220px` → `240px`；无侧栏有目录 `max-w-5xl`、两者皆无 `max-w-4xl` → `max-w-5xl`。
  **改这里的栅格列宽必须同步改 `lg:grid-cols-[...]` 与渲染顺序**（先渲染的 DOM 落第一列，
  注释已标注），否则目录与侧栏会跑到错误一侧
- **正文宽度真正的开关是 `.prose-reading` 的 `max-width`**（`globals.css`，`74ch` → **`84ch`**）。
  只改详情页外层 `max-w-*` 是**没用的**：正文被 `ch` 单位锁死，看起来永远「卡片宽、文字窄」。
  84ch 在 prose-lg 下约合 42 汉字/行，仍在中文舒适区内
- **封面**：`aspect-video w-full` + `object-cover`，`sizes` 必须与列宽一致
  （`768px` → `1024px`），否则宽屏下 Next/Image 取小图发虚。无封面时整块不渲染（不留占位）
- 加载态/错误态用 `max-w-3xl` 居中窄容器：它们不显示正文，不需要跟着变宽

### 深色模式
全部用 `dark:` 前缀，不需要额外配置（跟随系统）。

---

## 常见修改场景

### 新增一个页面
1. `app/新路径/page.tsx`
2. `'use client'`（需要交互时）
3. 用 `<PageTransition>` 包裹，数据 loading 分支用 `<PageLoading>` / `<RowLoading>`（**不要骨架图**）
4. 数据用 `useQuery` + `lib/api.ts` 的函数
5. 路由切换进度条由根 layout 的 `RouteLoader` 自动接管，新页面无需额外配置

### 新增一个管理页
1. 页面组件放 `frontend/components/`（需要跨页复用时）；页面文件 `frontend/app/admin/新路径/page.tsx` 写 `export { default } from '@/components/...'` reexport 或直接实现
2. 在 `frontend/app/admin/layout.tsx` 的 `navItems` 数组加菜单项（含 lucide 图标）
3. 页内用 `useNotify()` 做反馈、`notify.confirm()` 做删除确认（Promise 风格：`const ok = await notify.confirm({title, message, confirmText, danger})`）
4. API 函数加 `frontend/lib/api.ts`

### 修改站点配置字段
1. 后端 `settings_service.go` 加常量
2. `frontend/app/admin/settings/page.tsx` 的 **payload 白名单**手动加字段（关键！）
3. `site-config-context.tsx` 手动解构成字段
4. 使用处 `useSiteConfig()` 取值
5. 若该字段要被 admin 后台表单编辑，同步加进 `frontend/lib/types.ts` 的 `SiteSettings`（TS 报错的常见点）
6. 布尔开关在 `settings_service.Public()` / `AdminView()` 里转成布尔值下发（字符串 `"false"` 在 JS 里是真值）；需要校验取值范围的字段在 `Update()` 里做回退（参考 `new_year_effect_mode`）

### 调试站点配置
```ts
// 浏览器控制台
fetch('/api/v1/site-config').then(r => r.json()).then(console.log)
```
