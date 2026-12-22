'use client'

import { useEffect, useRef, useState } from 'react'
import { usePathname } from 'next/navigation'
import { createPortal } from 'react-dom'
import { Sparkles } from 'lucide-react'
import { useSiteConfig } from '@/components/site-config-context'
import { prefersReducedMotion } from '@/components/motion'
import { useIsMounted } from '@/lib/use-mounted'

/** 每次会话只播一次：刷新或站内跳转不再重复打扰（sessionStorage 在隐私模式下可能抛错，统一 try 包裹） */
const SESSION_KEY = 'inkstone_new_year_seen_v1'

/**
 * 是否处于元旦窗口（北京时间 12/31 与 1/1 整整两天）。
 * 跨年零点前后都能看到，不会只闪一瞬；用固定的 UTC+8 偏移计算，
 * 不依赖访客本机时区，避免海外用户看不到或错天。
 */
function inNewYearWindow(now: number): boolean {
  const bj = new Date(now + 8 * 3600 * 1000)
  const month = bj.getUTCMonth()
  const date = bj.getUTCDate()
  // 12/31（month=11）或 1/1（month=0）—— 两条都要判，跨年时月分会从 11 变 0
  return (month === 11 && date === 31) || (month === 0 && date === 1)
}

/** 后台、登录/注册与维护页不播放特效：避免遮挡管理操作或刚登录时的验证交互 */
function isBlockedPath(pathname: string): boolean {
  return (
    pathname === '/admin' ||
    pathname.startsWith('/admin/') ||
    pathname === '/login' ||
    pathname === '/register'
  )
}

type EffectKind = 'idle' | 'full' | 'reduced' | 'hidden'

interface Spark {
  x: number
  y: number
  vx: number
  vy: number
  life: number
  maxLife: number
  hue: number
  size: number
}

interface Particle {
  x: number
  y: number
  vx: number
  vy: number
  size: number
  hue: number
  /** 1 = 底部上飘的金粉，2 = 顶部飘落的雪花 */
  kind: 1 | 2
}

/** 生成一簇烟花爆点（径向随机速度 + 重力，后续逐帧衰减） */
function burst(cx: number, cy: number, count: number, hueRange: [number, number]): Spark[] {
  const sparks: Spark[] = []
  for (let i = 0; i < count; i++) {
    const angle = Math.random() * Math.PI * 2
    const speed = 1.6 + Math.random() * 4.6
    const hue = hueRange[0] + Math.random() * (hueRange[1] - hueRange[0])
    sparks.push({
      x: cx,
      y: cy,
      vx: Math.cos(angle) * speed,
      vy: Math.sin(angle) * speed,
      life: 0,
      maxLife: 48 + Math.random() * 36,
      hue,
      size: 1.1 + Math.random() * 1.9,
    })
  }
  return sparks
}

const GOLD_HUES: [number, number] = [36, 52]
const PARTY_HUES: [number, number] = [340, 50]

/**
 * 元旦进入特效：全屏烟花 canvas + 居中「元旦快乐」欢迎层。
 *
 * 约束：
 * - 默认 auto 模式只在 12/31–1/1（北京时间）出现；后台可切 always 方便预览或常驻；
 * - 每次会话只播一次（sessionStorage），站内路由跳转不重复；
 * - 尊重 prefers-reduced-motion：不跑粒子动画，只给一个静态欢迎层；
 * - 全屏层 pointer-events-none，绝不拦截导航/文章点击；仅跳过按钮可点；
 * - 标签页隐藏时暂停 rAF，卸载时清理监听与定时器；
 * - 移动端/窄屏自动减量（粒子数、爆点频率），避免低端设备掉帧。
 */
export function NewYearEffect() {
  const site = useSiteConfig()
  const pathname = usePathname()
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const welcomeRef = useRef<HTMLDivElement>(null)
  const dismissTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const [kind, setKind] = useState<EffectKind>('idle')
  const [visible, setVisible] = useState(false)
  const mounted = useIsMounted()

  // 卸载时清理跳过按钮的兜底定时器
  useEffect(
    () => () => {
      if (dismissTimerRef.current) clearTimeout(dismissTimerRef.current)
    },
    [],
  )

  // 一次性决策：后台开关 / 展示时机 / 路径 / 本会话是否已播 / 减少动效偏好。
  // 全部放到 setTimeout 异步回调里执行，避开 effect 内同步 setState（set-state-in-effect）。
  // 已播放（full/reduced）后不再重播；hidden 状态允许在路径/配置变化后重新判定
  // （例如访客先打开 /admin，随后回前台首页时仍应看到一次）。
  useEffect(() => {
    if (!site.loaded) return
    const timer = setTimeout(() => {
      const blockedPath = site.maintenanceMode || isBlockedPath(pathname)
      // 已播放期间跳进后台/登录/维护页：立即收起，避免在后台界面残留遮挡
      if (kind === 'full' || kind === 'reduced') {
        if (blockedPath) setVisible(false)
        return
      }
      const now = Date.now()
      const withinWindow = site.newYearEffectMode === 'always' || inNewYearWindow(now)
      let next: EffectKind = 'hidden'
      if (site.newYearEffectEnabled && !blockedPath && withinWindow) {
        let seen = false
        try {
          seen = sessionStorage.getItem(SESSION_KEY) !== null
        } catch {
          // 隐私模式禁用存储：视为未播过，退化为每次刷新都播
        }
        if (!seen) {
          next = prefersReducedMotion() ? 'reduced' : 'full'
          try {
            sessionStorage.setItem(SESSION_KEY, '1')
          } catch {
            // 同上
          }
        }
      }
      setKind(next)
      if (next === 'full' || next === 'reduced') setVisible(true)
    }, 0)
    return () => clearTimeout(timer)
  }, [kind, site.loaded, site.newYearEffectEnabled, site.newYearEffectMode, site.maintenanceMode, pathname])

  // 欢迎层自动淡出：先加退场类名，等 CSS 退场动画播完再卸载
  useEffect(() => {
    if (!visible) return
    const el = welcomeRef.current
    const ttl = kind === 'reduced' ? 3600 : 6200
    const exitMs = kind === 'reduced' ? 220 : 380
    const startExit = setTimeout(() => {
      el?.classList.add('newyear-leave')
    }, ttl)
    const done = setTimeout(() => setVisible(false), ttl + exitMs)
    return () => {
      clearTimeout(startExit)
      clearTimeout(done)
    }
  }, [visible, kind])

  // 烟花画布：仅在 full 模式且可见时运行 rAF（reduced 模式没有 canvas）
  useEffect(() => {
    if (kind !== 'full' || !visible) return
    const canvas = canvasRef.current
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    const narrow = window.innerWidth < 640
    const maxParticles = narrow ? 260 : 520
    const launchEvery = narrow ? 720 : 420
    const particles: Particle[] = []
    let sparks: Spark[] = []
    let raf = 0
    let last = 0
    let running = false
    let launchAcc = 0
    let snowAcc = 0
    let floatAcc = 0

    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2)
      const w = window.innerWidth
      const h = window.innerHeight
      canvas.width = Math.floor(w * dpr)
      canvas.height = Math.floor(h * dpr)
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    }
    resize()

    const launch = () => {
      const w = window.innerWidth
      const h = window.innerHeight
      const cx = w * (0.16 + Math.random() * 0.68)
      const cy = h * (0.1 + Math.random() * 0.42)
      const party = Math.random() < 0.35
      sparks = sparks.concat(burst(cx, cy, narrow ? 24 : 38, party ? PARTY_HUES : GOLD_HUES))
    }

    // 首帧先炸两簇，让进入瞬间就有节日感
    launch()
    launch()

    const frame = (ts: number) => {
      if (!running) return
      raf = requestAnimationFrame(frame)
      if (!last) last = ts
      const dt = Math.min(48, ts - last)
      last = ts
      const step = dt / 16.67

      launchAcc += dt
      if (launchAcc >= launchEvery) {
        launchAcc = 0
        launch()
      }
      snowAcc += dt
      if (snowAcc >= 240 && particles.length < maxParticles) {
        snowAcc = 0
        particles.push({
          x: Math.random() * window.innerWidth,
          y: -8,
          vx: (Math.random() - 0.5) * 0.6,
          vy: 0.6 + Math.random() * 1.3,
          size: 1 + Math.random() * 1.7,
          hue: 45,
          kind: 2,
        })
      }
      floatAcc += dt
      if (floatAcc >= 320 && particles.length < maxParticles) {
        floatAcc = 0
        particles.push({
          x: Math.random() * window.innerWidth,
          y: window.innerHeight + 6,
          vx: (Math.random() - 0.5) * 0.35,
          vy: -(0.35 + Math.random() * 0.5),
          size: 0.9 + Math.random() * 1.2,
          hue: 42,
          kind: 1,
        })
      }

      ctx.clearRect(0, 0, window.innerWidth, window.innerHeight)

      // 火花：径向扩散 + 重力下坠 + 二次方透明衰减
      for (let i = sparks.length - 1; i >= 0; i--) {
        const s = sparks[i]
        s.life += step
        s.x += s.vx * step
        s.y += s.vy * step
        s.vy += 0.045 * step
        s.vx *= 0.992
        s.vy *= 0.992
        const t = s.life / s.maxLife
        if (t >= 1) {
          sparks.splice(i, 1)
          continue
        }
        ctx.globalAlpha = (1 - t) * (1 - t)
        ctx.fillStyle = `hsl(${s.hue} 95% 68%)`
        ctx.beginPath()
        ctx.arc(s.x, s.y, s.size * (1 - t * 0.45), 0, Math.PI * 2)
        ctx.fill()
      }

      // 雪花与金粉：轻微横向摆动 + 边缘淡出
      for (let i = particles.length - 1; i >= 0; i--) {
        const p = particles[i]
        p.x += (p.vx + Math.sin((ts + i * 97) / 900) * 0.22) * step
        p.y += p.vy * step
        if (p.y < -12 || p.y > window.innerHeight + 12) {
          particles.splice(i, 1)
          continue
        }
        const edge = Math.min(1, p.kind === 2 ? p.y / 80 : (window.innerHeight - p.y) / 80)
        ctx.globalAlpha = 0.32 * edge
        ctx.fillStyle = p.kind === 2 ? '#fff7d6' : `hsl(${p.hue} 90% 70%)`
        ctx.beginPath()
        ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2)
        ctx.fill()
      }
      ctx.globalAlpha = 1
    }

    // 标签页隐藏时真正停掉 rAF（后台空转只会耗电），恢复可见再继续
    const start = () => {
      if (running) return
      running = true
      last = 0
      raf = requestAnimationFrame(frame)
    }
    const stop = () => {
      if (!running) return
      running = false
      cancelAnimationFrame(raf)
    }
    const onVisibility = () => {
      if (document.hidden) stop()
      else start()
    }
    if (!document.hidden) start()
    window.addEventListener('resize', resize)
    document.addEventListener('visibilitychange', onVisibility)

    return () => {
      stop()
      window.removeEventListener('resize', resize)
      document.removeEventListener('visibilitychange', onVisibility)
    }
  }, [kind, visible])

  const dismiss = () => {
    const el = welcomeRef.current
    if (el) el.classList.add('newyear-leave')
    // 与 globals.css 退场动画时长对齐并留 20ms 余量：full 0.36s / reduced 0.2s
    const exitMs = kind === 'reduced' ? 220 : 380
    if (dismissTimerRef.current) clearTimeout(dismissTimerRef.current)
    dismissTimerRef.current = setTimeout(() => {
      dismissTimerRef.current = null
      setVisible(false)
    }, exitMs)
  }

  if (!mounted || !visible) return null

  return createPortal(
    <div
      role="status"
      aria-live="polite"
      aria-label="元旦快乐，愿新的一年所念皆如愿，所行皆坦途"
      className="pointer-events-none fixed inset-0 z-[119] overflow-hidden"
    >
      {kind === 'full' && (
        <canvas ref={canvasRef} aria-hidden="true" className="absolute inset-0 h-full w-full" />
      )}

      {/* 欢迎层：居中卡片 + 金色光晕；仅跳过按钮可点，不挡正文交互 */}
      <div
        ref={welcomeRef}
        className={`newyear-welcome absolute inset-0 flex items-center justify-center p-6 ${
          kind === 'reduced' ? 'newyear-welcome-static' : ''
        }`}
      >
        <div className="relative max-w-md text-center">
          {kind === 'full' && (
            <div
              aria-hidden="true"
              className="newyear-glow pointer-events-none absolute left-1/2 top-1/2 -z-10 h-64 w-64 -translate-x-1/2 -translate-y-1/2 rounded-full bg-amber-300/20 blur-3xl"
            />
          )}
          <div className="newyear-stamp mx-auto mb-4 inline-flex items-center gap-1.5 rounded-full border border-amber-400/40 bg-amber-400/10 px-3 py-1 text-xs font-medium text-amber-700 backdrop-blur-sm dark:text-amber-200">
            <Sparkles className="h-3.5 w-3.5" />
            新年伊始 · 万事胜意
          </div>
          <h2 className="newyear-title text-5xl font-bold tracking-[0.08em] text-amber-600 drop-shadow-[0_2px_18px_rgba(245,158,11,0.35)] sm:text-6xl dark:text-amber-300">
            元旦快乐
          </h2>
          <p className="newyear-sub mt-4 text-sm leading-relaxed text-foreground/75 sm:text-base">
            愿新的一年，所念皆如愿，所行皆坦途。
          </p>
          <button
            type="button"
            onClick={dismiss}
            className="pointer-events-auto mt-7 inline-flex items-center gap-1.5 rounded-full border border-border/70 bg-card/80 px-4 py-1.5 text-xs font-medium text-muted-foreground shadow-sm backdrop-blur transition-colors hover:border-amber-400/50 hover:text-amber-600 dark:hover:text-amber-300"
          >
            跳过祝福，进入站点
          </button>
        </div>
      </div>
    </div>,
    document.body,
  )
}
