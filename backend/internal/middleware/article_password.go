package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ArticlePasswordHeader 是加密文章访问密码的请求头。
//
// 为什么不用 ?password=：URL 会进入 Nginx access log、浏览器历史、
// 以及站外链接的 Referer 头。文章密码往往是作者随手设的短串，泄露到任何
// 一处都等于明文公开。请求头不落日志、不进 Referer，也不参与缓存键。
//
// query 参数仍保留兼容（旧客户端、已分享的链接），但新前端一律走请求头。
const ArticlePasswordHeader = "X-Article-Password"

// ArticlePasswordFromRequest 取出本次请求携带的文章密码。
//
// 头部优先：同时带了两者时以头部为准，便于前端逐步迁移。
func ArticlePasswordFromRequest(c *gin.Context) string {
	if v := strings.TrimSpace(c.GetHeader(ArticlePasswordHeader)); v != "" {
		return v
	}
	return c.Query("password")
}

// ArticlePasswordLimit 限制「带密码访问加密文章」的尝试频率。
//
// 为什么单独一层：文章访问密码用 bcrypt 比对，但密码通常由作者随手设置
// （4~6 位数字很常见），全局限流 300 次/分钟对爆破来说过于宽松。
//
// 只对携带密码的请求计数：不带密码的正常阅读完全不受影响。校验成功后
// 立即清零——后端刻意不记住「已解锁」状态（见 articlePasswordOK 注释），
// 加密文章每次拉详情都要带密码，不重置的话正常读者刷新几次就会被锁死。
func ArticlePasswordLimit(limiter *SlidingLimiter, limitFn func() int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil || ArticlePasswordFromRequest(c) == "" {
			c.Next()
			return
		}
		limit := limitFn()
		if limit <= 0 {
			c.Next()
			return
		}
		key := "article-password:" + ClientIP(c)
		if !limiter.Allow(key, limit, window) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "密码尝试过于频繁，请稍后再试",
			})
			return
		}
		c.Next()
		// 2xx/3xx 视为校验通过：成功一次就把失败计数清掉。
		if c.Writer.Status() < http.StatusBadRequest {
			limiter.Reset(key)
		}
	}
}
