import type { Metadata } from "next";
import Script from "next/script";
import "./globals.css";
import { Providers } from "@/components/providers";
import { MaintenanceGate } from "@/components/maintenance-gate";
import { Navbar } from "@/components/navbar";
import { SiteFooter } from "@/components/site-footer";
import { SiteWallpaper } from "@/components/site-wallpaper";
import { SiteHead } from "@/components/site-head";
import { NewYearEffect } from "@/components/new-year-effect";
import { RouteLoader } from "@/components/route-loader";
import { THEME_STORAGE_KEY } from "@/lib/theme";
import { buildAccentInitScript } from "@/lib/accent";

const DEFAULT_META = {
  siteName: 'InkStone',
  siteDescription: 'InkStone — 现代化多用户博客系统',
}

/**
 * 从后端读取站点配置生成 <title>/<meta description>。
 *
 * 为什么不用静态 export const metadata：
 * 后台可改站点名称，静态值写死「InkStone」后前台标签栏永远不更新。
 * 客户端用 document.title 赋值也不行——会被 Next 的 metadata 管理覆盖
 * （head 里的 <title> 由 Next 注入，赋值后又被重置）。
 * revalidate 与后端 settings 的 30s 缓存对齐；后端不可达时回退默认值，
 * 保证页面不会因为站点配置接口故障而 500。
 */
/** 站点 <title>/<meta description>：从后端配置生成，后台改动刷新页面后生效 */
export async function generateMetadata(): Promise<Metadata> {
  const base = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080/api/v1'
  let siteName = DEFAULT_META.siteName
  let siteDescription = DEFAULT_META.siteDescription
  try {
    const res = await fetch(`${base}/site-config`, { next: { revalidate: 30 } })
    if (res.ok) {
      const cfg = (await res.json()) as { site_name?: string; site_description?: string }
      siteName = cfg.site_name?.trim() || siteName
      siteDescription = cfg.site_description?.trim() || siteDescription
    }
  } catch {
    // 后端不可达：用默认值
  }
  return {
    title: { default: siteName, template: '%s | InkStone' },
    description: siteDescription,
  }
}

/**
 * 首屏防闪烁：在任何渲染之前同步决定主题并给 <html> 挂 dark class。
 * 放在 body 最前面同步执行，浏览器绘制第一帧前 class 已就位，
 * 暗色用户刷新时不会先闪一下白屏（否则要等 React 挂载后的 effect 才切）。
 */
const THEME_INIT_SCRIPT = `(function(){try{var k=${JSON.stringify(THEME_STORAGE_KEY)};var v=localStorage.getItem(k);var d=v?v==='dark':window.matchMedia('(prefers-color-scheme: dark)').matches;var r=document.documentElement;r.style.colorScheme=d?'dark':'light';if(d)r.classList.add('dark');}catch(e){}})();`

/**
 * 配色主题首屏防闪烁：与上面的亮暗脚本同为「绘制第一帧前必须执行」。
 * 少了它，已保存青绿/玫红的用户每次刷新都会先闪一帧默认靛蓝。
 * 生成逻辑与预设表在 lib/accent.ts，保证与客户端读写的是同一份数据。
 */
const ACCENT_INIT_SCRIPT = buildAccentInitScript()

/**
 * 判断当前站点是否真的需要极验 gt4.js。
 *
 * gt4.js 用 beforeInteractive 加载，会在 hydration 前阻塞页面；而默认的验证码
 * provider 是 lap，pow 用户更是完全不碰极验。对所有站点无条件加载等于让大多数
 * 部署白等一个第三方脚本（还要预热两个极验域名）。
 *
 * 与 generateMetadata 用同一 URL + 同一 revalidate，Next 的数据缓存会去重，
 * 不会真的多打一次接口。
 *
 * 注意 geetest_enabled 在 Public() 里未做布尔转换，是字符串 "true"/"false"，
 * 必须与 'true' 比对——写成 if (cfg.geetest_enabled) 会永远为真。
 */
async function needsGeetestScript(): Promise<boolean> {
  const base = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080/api/v1'
  try {
    const res = await fetch(`${base}/site-config`, { next: { revalidate: 30 } })
    if (!res.ok) return false
    const cfg = (await res.json()) as {
      captcha_provider?: string
      geetest_enabled?: string
    }
    return cfg.captcha_provider === 'geetest' && cfg.geetest_enabled === 'true'
  } catch {
    // 后端不可达：不加载第三方脚本，站点本身此时也不可用
    return false
  }
}

export default async function RootLayout({ children }: LayoutProps<"/">) {
  const withGeetest = await needsGeetestScript()
  return (
    <html lang="zh-CN" className="h-full antialiased" suppressHydrationWarning>
      <body className="min-h-full flex flex-col">
        {/* 亮暗 + 配色首屏脚本合并成一个 <script>：
            React 19 对「同一父级下的多个内联 script」会警告
            "Encountered a script tag while rendering React component"，
            并可能不执行其中之一。合成一段既避开该告警，也少一次解析。 */}
        <script
          dangerouslySetInnerHTML={{ __html: `${THEME_INIT_SCRIPT}${ACCENT_INIT_SCRIPT}` }}
        />
        {/* 路由切换加载动画：GSAP 进度条，替代骨架图闪烁 */}
        <RouteLoader />
        {withGeetest && (
          <>
            {/* 极验域名预热：提前完成 DNS/TLS 握手，缩短 gt4.js 与验证接口的建连等待 */}
            <link rel="preconnect" href="https://static.geetest.com" />
            <link rel="preconnect" href="https://gcaptcha4.geetest.com" crossOrigin="anonymous" />
            <link rel="dns-prefetch" href="https://static.geetest.com" />
            {/* 极验第四代行为验证：要求与业务页面同步初始化，用 beforeInteractive 加载。
                仅在 provider=geetest 且总开关打开时渲染（见 needsGeetestScript）。 */}
            <Script
              src="https://static.geetest.com/v4/gt4.js"
              strategy="beforeInteractive"
            />
          </>
        )}
        <Providers>
          {/* 站点标题与 favicon：必须置于 SiteConfigProvider 内层（Providers 内），
              否则 useSiteConfig() 拿到的是 DEFAULT_CONFIG，后台改了 favicon 前台不生效。
              React 19 metadata hoist 到 head，配置变化即时同步 */}
          <SiteHead />
          <MaintenanceGate>
            <SiteWallpaper />
            <Navbar />
            <main className="flex-1">{children}</main>
            <SiteFooter />
            {/* 元旦进入特效：挂在 Providers 内层才能读到 site-config；放在 MaintenanceGate 内，维护页激活时自动不挂载 */}
            <NewYearEffect />
          </MaintenanceGate>
        </Providers>
      </body>
    </html>
  );
}
