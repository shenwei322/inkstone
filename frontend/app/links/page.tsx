'use client'

import { useRef, useState, useSyncExternalStore } from 'react'
import { useQuery, useMutation } from '@tanstack/react-query'
import { AlertTriangle, ChevronDown, Copy, ExternalLink, Info, Link2, Loader2, Send, ShieldOff, Shuffle } from 'lucide-react'
import { fetchFriendLinks, submitLinkApplication, ApiError, type PublicFriendLink } from '@/lib/api'
import { useNotify } from '@/components/toast'
import { RowLoading } from '@/components/page-loader'
import { PageTransition, StaggerList, StaggerItem, HoverLift, InView, Reveal, hoverTapScale, useReveal } from '@/components/motion'
import { useSiteConfig } from '@/components/site-config-context'
import { useCaptcha } from '@/components/captcha'
import { inputClass } from '@/lib/ui'


/**
 * 本站友链信息：交换友链要求申请者先在自己站点挂上本站链接，
 * 所以把需要照抄的几项直接列出来并支持一键复制，省去对方去猜/去翻页脚。
 */
// 站点 origin 只在客户端成立：用 useSyncExternalStore 读取而不是
// effect 里 setState（后者会触发级联渲染，也是本项目统一规避的写法）。
// origin 在页面生命周期内不变，getSnapshot 每次返回同一个字符串即可。
const originSubscribe = () => () => {}
const originServerSnapshot = () => ''

function SiteLinkInfo() {
  const site = useSiteConfig()
  const notify = useNotify()
  const origin = useSyncExternalStore(
    originSubscribe,
    () => window.location.origin,
    originServerSnapshot,
  )

  const rows = [
    { label: '站点名称', value: site.siteName },
    { label: '站点地址', value: origin },
    { label: '站点图标', value: site.siteLogo || site.siteFavicon },
    { label: '站点简介', value: site.siteDescription },
  ].filter((r) => r.value)

  // 一段可以直接粘进对方友链区的 HTML。属性里的引号必须转义，
  // 否则站点名含引号时会拼出非法标签。
  const escapeAttr = (v: string) =>
    v.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const snippet = origin
    ? `<a href="${escapeAttr(origin)}" target="_blank" title="${escapeAttr(site.siteName)}">${
        escapeAttr(site.siteName)
      }${site.siteDescription ? ` - ${escapeAttr(site.siteDescription)}` : ''}</a>`
    : ''

  const copy = async (label: string, value: string) => {
    try {
      await navigator.clipboard.writeText(value)
      notify.success(`${label}已复制`)
    } catch {
      notify.error('复制失败，请手动选中复制')
    }
  }

  return (
    <div className="mt-4 rounded-xl border border-dashed border-border bg-muted/40 p-4">
      <p className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        <Info className="h-3.5 w-3.5 shrink-0" />
        申请前请先在贵站添加本站友链，以下信息可点击复制
      </p>
      <dl className="mt-2 grid gap-1 sm:grid-cols-2">
        {rows.map((r) => (
          <button
            key={r.label}
            type="button"
            onClick={() => copy(r.label, r.value)}
            title={`复制：${r.value}`}
            className="group flex items-center gap-2 rounded-lg border border-transparent px-2 py-1.5 text-left transition-colors hover:border-border hover:bg-card"
          >
            <dt className="w-14 shrink-0 text-[11px] text-muted-foreground">{r.label}</dt>
            <dd className="min-w-0 flex-1 truncate text-xs font-medium">{r.value}</dd>
            <Copy className="h-3 w-3 shrink-0 text-muted-foreground/30 transition-colors group-hover:text-accent" />
          </button>
        ))}
      </dl>

      {snippet && (
        <div className="mt-3 border-t border-border/60 pt-3">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[11px] font-medium text-muted-foreground">
              或者直接复制这段代码，粘到贵站的友链区域
            </p>
            <button
              type="button"
              onClick={() => copy('友链代码', snippet)}
              className="inline-flex shrink-0 items-center gap-1 rounded-md border border-border px-2 py-1 text-[11px] font-medium transition-colors hover:border-accent/50 hover:text-accent"
            >
              <Copy className="h-3 w-3" />
              复制
            </button>
          </div>
          <pre className="mt-1.5 overflow-x-auto rounded-lg border border-border bg-background/60 p-2.5 text-[11px] leading-relaxed text-muted-foreground">
            <code className="select-all">{snippet}</code>
          </pre>
        </div>
      )}
    </div>
  )
}

/** 友链自助申请表单（审核通过后自动加入列表） */
function ApplyForm() {
  const notify = useNotify()
  const captcha = useCaptcha('comment')
  const [form, setForm] = useState({
    site_name: '',
    url: '',
    description: '',
    icon_url: '',
    email: '',
  })

  const submit = useMutation({
    mutationFn: async () => {
      // 开启评论级人机验证时先过验证（与评论同场景，一次配置两处生效）
      const credential = captcha.enabled ? await captcha.run() : undefined
      return submitLinkApplication(form, credential)
    },
    onSuccess: () => {
      notify.success('申请已提交，站长审核通过后将展示')
      setForm({ site_name: '', url: '', description: '', icon_url: '', email: '' })
    },
    onError: (e) => notify.error(e instanceof ApiError ? e.message : '提交失败，请稍后再试'),
  })

  return (
    <InView
      y={16}
      duration={0.4}
      className="mt-8 rounded-2xl border border-border bg-card p-6"
    >
      <h2 className="flex items-center gap-2 text-sm font-semibold">
        <Link2 className="h-4 w-4 text-accent" />
        申请加入友链
      </h2>
      <ul className="mt-1.5 space-y-1 text-xs leading-relaxed text-muted-foreground">
        <li>· 填写站点信息提交申请，站长审核通过后自动展示</li>
        <li>· 请先在贵站添加本站友链，下方信息可一键复制</li>
        <li>· 每日自动检测，链接失效将暂停跳转</li>
      </ul>
      <SiteLinkInfo />
      <form
        className="mt-4 grid gap-4 sm:grid-cols-2"
        onSubmit={(e) => {
          e.preventDefault()
          submit.mutate()
        }}
      >
        <label className="block">
          <span className="text-sm font-medium">站点名称 *</span>
          <input
            value={form.site_name}
            onChange={(e) => setForm((f) => ({ ...f, site_name: e.target.value }))}
            maxLength={50}
            placeholder="你的站点名称"
            className={`${inputClass} mt-1`}
          />
        </label>
        <label className="block">
          <span className="text-sm font-medium">站点地址 *</span>
          <input
            value={form.url}
            onChange={(e) => setForm((f) => ({ ...f, url: e.target.value }))}
            placeholder="https://example.com"
            className={`${inputClass} mt-1`}
          />
        </label>
        <label className="block sm:col-span-2">
          <span className="text-sm font-medium">简介（可选，120 字内）</span>
          <input
            value={form.description}
            onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
            maxLength={120}
            placeholder="一句话介绍你的站点"
            className={`${inputClass} mt-1`}
          />
        </label>
        <label className="block">
          <span className="text-sm font-medium">图标地址（可选）</span>
          <input
            value={form.icon_url}
            onChange={(e) => setForm((f) => ({ ...f, icon_url: e.target.value }))}
            placeholder="https://example.com/icon.png"
            className={`${inputClass} mt-1`}
          />
        </label>
        <label className="block">
          <span className="text-sm font-medium">联系邮箱（可选）</span>
          <input
            value={form.email}
            onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
            placeholder="审核结果通知邮箱"
            className={`${inputClass} mt-1`}
          />
        </label>
        <div className="sm:col-span-2 flex items-center gap-3">
          <button
            type="submit"
            {...hoverTapScale}
            disabled={submit.isPending || !form.site_name.trim() || !form.url.trim()}
            className="inline-flex items-center gap-1.5 rounded-lg bg-accent px-5 py-2 text-sm font-medium text-white shadow-md shadow-accent/25 transition-opacity hover:opacity-95 disabled:opacity-50"
          >
            {submit.isPending ? <Loader2 className="h-4 w-4 animate-spin" /> : <Send className="h-4 w-4" />}
            提交申请
          </button>
          {captcha.enabled && (
            <span className="text-xs text-muted-foreground">提交时需要完成人机验证</span>
          )}
        </div>
      </form>
      {captcha.dialog}
          {captcha.prewarmNode}
    </InView>
  )
}

// 随机挑一个元素。放在模块级而不是组件体里：Math.random 属于不纯调用，
// 写在组件函数体内会被 react-hooks/purity 判定为「渲染期间可能执行」。
function pickRandom<T>(items: T[]): T | undefined {
  if (items.length === 0) return undefined
  return items[Math.floor(Math.random() * items.length)]
}

interface LinkGroup {
  /** 分组名，空串表示默认分组（不显示分组标题） */
  name: string
  links: PublicFriendLink[]
}

// 按 group_name 聚合。后端已按 (group_name, sort_order, id) 排好序，
// 这里只需顺序归并，不再重排 —— Map 保证插入顺序即首次出现的顺序。
function groupLinks(links: PublicFriendLink[]): LinkGroup[] {
  const buckets = new Map<string, PublicFriendLink[]>()
  for (const link of links) {
    const key = (link.group_name ?? '').trim()
    const bucket = buckets.get(key)
    if (bucket) bucket.push(link)
    else buckets.set(key, [link])
  }
  return [...buckets.entries()].map(([name, items]) => ({ name, links: items }))
}

export default function LinksPage() {
  const site = useSiteConfig()
  const { data, isLoading } = useQuery({
    queryKey: ['friend-links'],
    queryFn: fetchFriendLinks,
  })

  const links = data?.links ?? []

  // 失效项单独收进折叠区，主区只留有跳转价值的站点
  const available = links.filter(
    (l): l is typeof l & { url: string } => Boolean(l.available && l.url),
  )
  const broken = links.filter((l) => !l.available || !l.url)
  const groups = groupLinks(available)
  // 失联站点默认收起：偶尔才有人想看「谁掉线了」
  const [showBroken, setShowBroken] = useState(false)

  // 「随便逛逛」：从可访问站点里随机开一个，友链页的经典玩法
  const randomVisit = () => {
    const pick = pickRandom(available)
    if (pick) window.open(pick.url, '_blank', 'noreferrer')
  }

  // 页脚说明文字入场（原 motion.p，仅透明度）
  const noteRef = useRef<HTMLParagraphElement>(null)
  useReveal(noteRef, { y: 0, delay: 0.4 })

  return (
    <PageTransition>
      <div className="mx-auto max-w-4xl px-4 py-12">
        {/* 页面主标题只留给搜索引擎与屏幕阅读器，视觉上不再占位 */}
        <h1 className="sr-only">{site.friendLinksTitle}</h1>

        {isLoading ? (
          <RowLoading rows={4} />
        ) : links.length === 0 ? (
          <Reveal y={12} className="rounded-xl border border-dashed p-16 text-center">
            <Link2 className="mx-auto h-10 w-10 text-muted-foreground/50" />
            <p className="mt-4 text-muted-foreground">还没有添加友情链接</p>
            <p className="mt-1.5 text-xs text-muted-foreground/70">往下滑可以提交友链申请</p>
          </Reveal>
        ) : (
          <>
            {/* 一句话概览 + 随机逛逛 */}
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border/60 pb-4">
              <p className="text-sm text-muted-foreground">
                这里住着 <span className="font-semibold text-foreground">{available.length}</span> 位朋友
                {broken.length > 0 && (
                  <span className="ml-1 text-xs text-muted-foreground/70">
                    · 另有 {broken.length} 个站点暂时失联
                  </span>
                )}
              </p>
              {available.length > 0 && (
                <button
                  type="button"
                  onClick={randomVisit}
                  title="随机打开一个友链站点"
                  className="inline-flex items-center gap-1.5 rounded-full border border-border px-3 py-1.5 text-xs font-medium transition-all hover:-translate-y-0.5 hover:border-accent/50 hover:text-accent"
                >
                  <Shuffle className="h-3.5 w-3.5" />
                  随便逛逛
                </button>
              )}
            </div>

            {/* 按分组展示 */}
            {groups.map((group, gi) => {
              // 空分组名是「默认分组」：只有存在多个分组时才给它一个标题，
              // 否则单个平铺列表上方挂个「其他」纯属噪音。
              const title = group.name || (groups.length > 1 ? '其他' : '')
              return (
                <section key={group.name || `__default-${gi}`} className="mt-8">
                  {title && (
                    <div className="mb-3 flex items-baseline gap-2">
                      <h2 className="text-base font-semibold tracking-tight">{title}</h2>
                      <span className="text-xs text-muted-foreground">{group.links.length}</span>
                    </div>
                  )}
                  <StaggerList className="grid gap-3 sm:grid-cols-2">
                    {group.links.map((link) => (
                      <StaggerItem key={link.id}>
                        <HoverLift>
                          <a
                            href={link.url}
                            target="_blank"
                            rel="noreferrer"
                            className="card-base group flex items-center gap-3.5 border border-border p-4 transition-all hover:border-accent/40 hover:shadow-lg hover:shadow-accent/5"
                          >
                            <LinkAvatar icon={link.icon_url} name={link.name} dim={false} />
                            <div className="min-w-0 flex-1">
                              <p className="flex items-center gap-1.5 truncate font-medium transition-colors group-hover:text-accent">
                                {link.name}
                                <ExternalLink className="h-3.5 w-3.5 opacity-0 transition-opacity group-hover:opacity-60" />
                              </p>
                              <p className="mt-0.5 truncate text-xs text-muted-foreground">
                                {link.description || link.masked_url}
                              </p>
                            </div>
                          </a>
                        </HoverLift>
                      </StaggerItem>
                    ))}
                  </StaggerList>
                </section>
              )
            })}

            {/* 失效站点：折叠到下方，避免污染主列表。
                用受控折叠而不是原生 <details>：项目里可折叠区域的交互
                （箭头旋转 + aria-expanded + 内容淡入）统一由状态驱动，
                原生 details 的 marker 与展开动画在跨浏览器下不一致。 */}
            {broken.length > 0 && (
              <div className="mt-6 overflow-hidden rounded-xl border border-dashed border-border">
                <button
                  type="button"
                  onClick={() => setShowBroken((v) => !v)}
                  aria-expanded={showBroken}
                  className="flex w-full items-center gap-2 px-4 py-3 text-sm text-muted-foreground transition-colors hover:text-foreground"
                >
                  <ChevronDown
                    className={`h-4 w-4 shrink-0 transition-transform duration-200 ${
                      showBroken ? '' : '-rotate-90'
                    }`}
                  />
                  已暂停跳转（{broken.length}）
                  <span className="ml-auto hidden text-xs sm:inline">
                    站点暂时无法访问，已禁止跳转
                  </span>
                </button>
                {showBroken && (
                  <div className="grid animate-fade-in gap-3 border-t border-border p-4 sm:grid-cols-2">
                    {broken.map((link) => (
                      <div
                        key={link.id}
                        className="flex cursor-not-allowed items-center gap-4 rounded-lg border border-dashed border-border bg-muted/40 p-3 opacity-70"
                        title="该站点暂时无法访问，已暂停跳转"
                      >
                        <LinkAvatar icon={link.icon_url} name={link.name} dim />
                        <div className="min-w-0 flex-1">
                          <p className="flex items-center gap-1.5 truncate font-medium text-muted-foreground">
                            {link.name}
                            <span className="inline-flex shrink-0 items-center gap-1 rounded-full bg-amber-500/10 px-2 py-0.5 text-[10px] font-medium text-amber-600 dark:text-amber-400">
                              <AlertTriangle className="h-2.5 w-2.5" />
                              链接失效
                            </span>
                          </p>
                          <p
                            className="mt-0.5 flex items-center gap-1 truncate text-xs text-muted-foreground/70"
                            title={`已脱敏地址：${link.masked_url}`}
                          >
                            <ShieldOff className="h-3 w-3 shrink-0" />
                            {link.last_error ? `已暂停跳转：${link.last_error}` : `已脱敏：${link.masked_url}`}
                          </p>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}
          </>
        )}

        <p
          ref={noteRef}
          className="mt-10 text-center text-xs text-muted-foreground"
        >
          友情链接每日自动检测，失效站点将暂停跳转以保护访问安全
        </p>

        {/* 自助申请 */}
        <ApplyForm />
      </div>
    </PageTransition>
  )
}

function LinkAvatar({
  icon,
  name,
  dim,
}: {
  icon?: string
  name: string
  dim: boolean
}) {
  return (
    <span
      className={`flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-full border border-border bg-background text-sm font-bold ${
        dim ? 'grayscale' : ''
      }`}
    >
      {icon ? (
        /* eslint-disable-next-line @next/next/no-img-element */
        <img
          src={icon}
          alt={name}
          className="h-full w-full object-cover"
          onError={(e) => {
            ;(e.currentTarget as HTMLImageElement).style.display = 'none'
          }}
        />
      ) : (
        <span className="text-accent">{name.charAt(0).toUpperCase()}</span>
      )}
    </span>
  )
}
