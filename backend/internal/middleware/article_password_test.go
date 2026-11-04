package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// newTestLimiter 构造一个不启动后台清理协程的限流器。
//
// 不能直接用 NewSlidingLimiter：它的 cleanupLoop 用 time.Tick 起一个永不
// 退出的协程，测试里反复创建会泄漏。测试只需要 Allow/Reset 的计数语义。
func newTestLimiter() *SlidingLimiter {
	return &SlidingLimiter{entries: make(map[string]*windowEntry)}
}

func passwordRequest(target string) *http.Request {
	return httptest.NewRequest(http.MethodGet, target, nil)
}

// TestArticlePasswordFromRequestPrefersHeader 锁定「头部优先、query 兜底」。
//
// 头部是新前端的唯一传法；query 只为旧链接与旧客户端保留。两者同时出现时
// 必须取头部，否则迁移期会出现「前端已改、后端仍读 URL」的错位。
func TestArticlePasswordFromRequestPrefersHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = passwordRequest("/api/v1/articles/slug/x?password=from-query")
	c.Request.Header.Set(ArticlePasswordHeader, "from-header")

	if got := ArticlePasswordFromRequest(c); got != "from-header" {
		t.Fatalf("应优先读取请求头，得到 %q", got)
	}
}

func TestArticlePasswordFromRequestQueryFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = passwordRequest("/api/v1/articles/slug/x?password=from-query")

	if got := ArticlePasswordFromRequest(c); got != "from-query" {
		t.Fatalf("头部缺失时应回退 query，得到 %q", got)
	}
}

func TestArticlePasswordFromRequestEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = passwordRequest("/api/v1/articles/slug/x")

	if got := ArticlePasswordFromRequest(c); got != "" {
		t.Fatalf("未携带密码时应返回空串，得到 %q", got)
	}
}

// TestArticlePasswordLimitOnlyCountsPasswordRequests 锁定「正常阅读不受影响」。
//
// 加密文章在解锁后每次拉详情都要带密码（后端不记住解锁状态），若把不带
// 密码的普通阅读也算进配额，会把没有加密文章的站点也一起限流。
func TestArticlePasswordLimitOnlyCountsPasswordRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newTestLimiter()

	router := gin.New()
	router.Use(ArticlePasswordLimit(limiter, func() int { return 2 }, time.Minute))
	router.GET("/plain", func(c *gin.Context) { c.Status(http.StatusOK) })

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, passwordRequest("/plain"))
		if w.Code != http.StatusOK {
			t.Fatalf("不带密码的请求不应被限流（第 %d 次得到 %d）", i+1, w.Code)
		}
	}
}

// TestArticlePasswordLimitBlocksRepeatedFailures 锁定爆破防护本身：
// 连续错误密码在配额用尽后返回 429。
func TestArticlePasswordLimitBlocksRepeatedFailures(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newTestLimiter()

	router := gin.New()
	router.Use(ArticlePasswordLimit(limiter, func() int { return 2 }, time.Minute))
	router.GET("/locked", func(c *gin.Context) {
		if ArticlePasswordFromRequest(c) == "right" {
			c.Status(http.StatusOK)
			return
		}
		c.Status(http.StatusUnauthorized)
	})

	send := func(pw string) int {
		w := httptest.NewRecorder()
		req := passwordRequest("/locked")
		req.Header.Set(ArticlePasswordHeader, pw)
		router.ServeHTTP(w, req)
		return w.Code
	}

	if got := send("wrong"); got != http.StatusUnauthorized {
		t.Fatalf("第 1 次错误密码应返回 401，得到 %d", got)
	}
	if got := send("wrong"); got != http.StatusUnauthorized {
		t.Fatalf("第 2 次错误密码应返回 401，得到 %d", got)
	}
	if got := send("wrong"); got != http.StatusTooManyRequests {
		t.Fatalf("配额用尽后应返回 429，得到 %d", got)
	}
}

// TestArticlePasswordLimitResetsOnSuccess 锁定「成功即清零」。
//
// 加密文章每次详情请求都要带密码，不清零的话正常读者刷新几次就会被锁死。
func TestArticlePasswordLimitResetsOnSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newTestLimiter()

	router := gin.New()
	router.Use(ArticlePasswordLimit(limiter, func() int { return 2 }, time.Minute))
	router.GET("/locked", func(c *gin.Context) {
		if ArticlePasswordFromRequest(c) == "right" {
			c.Status(http.StatusOK)
			return
		}
		c.Status(http.StatusUnauthorized)
	})

	send := func(pw string) int {
		w := httptest.NewRecorder()
		req := passwordRequest("/locked")
		req.Header.Set(ArticlePasswordHeader, pw)
		router.ServeHTTP(w, req)
		return w.Code
	}

	if got := send("wrong"); got != http.StatusUnauthorized {
		t.Fatalf("错误密码应 401，得到 %d", got)
	}
	if got := send("right"); got != http.StatusOK {
		t.Fatalf("正确密码应 200，得到 %d", got)
	}
	// 成功后配额已清零：即便再错两次也还是 401，而不是立刻 429。
	if got := send("wrong"); got != http.StatusUnauthorized {
		t.Fatalf("成功清零后错误密码应重新计数（401），得到 %d", got)
	}
	if got := send("wrong"); got != http.StatusUnauthorized {
		t.Fatalf("清零后的第 2 次错误仍应是 401，得到 %d", got)
	}
	if got := send("wrong"); got != http.StatusTooManyRequests {
		t.Fatalf("清零后第 3 次错误才应 429，得到 %d", got)
	}
}

// TestArticlePasswordLimitDisabled 锁定后台关闭安全防护后的行为：
// limitFn 返回 0 表示不限流，验证码/密码尝试不应被误锁。
func TestArticlePasswordLimitDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newTestLimiter()

	router := gin.New()
	router.Use(ArticlePasswordLimit(limiter, func() int { return 0 }, time.Minute))
	router.GET("/locked", func(c *gin.Context) { c.Status(http.StatusUnauthorized) })

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		req := passwordRequest("/locked")
		req.Header.Set(ArticlePasswordHeader, "wrong")
		router.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("关闭限流后不应出现 429（第 %d 次得到 %d）", i+1, w.Code)
		}
	}
}
