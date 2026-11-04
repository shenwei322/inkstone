package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"testing"

	"github.com/shenwei/inkstone/backend/internal/model"
)

// fakeTimeoutErr 是一个「非 DNS 的超时错误」，用来区分通用超时与解析失败。
type fakeTimeoutErr struct{}

func (fakeTimeoutErr) Error() string   { return "i/o timeout" }
func (fakeTimeoutErr) Timeout() bool   { return true }
func (fakeTimeoutErr) Temporary() bool { return true }

// TestClassifyProbeError 锁定失效原因的归类规则。
//
// 这些分支直接决定前台/后台给管理员看的那一句话：分类错了，运维就会
// 按错误的方向排查（把 DNS 故障当成对方关站，或反过来）。
func TestClassifyProbeError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"nil 错误", nil, ""},
		{"SSRF 拦截", fmt.Errorf("%w（evil.example.com）", errBlockedHost), "站点解析到内网或保留地址，已阻止探测"},
		{
			// http.Client 总会把拨号错误包进 *url.Error，必须剥壳后仍能识别
			"被 url.Error 包裹的 SSRF 拦截",
			&url.Error{Op: "Get", URL: "https://evil.example.com/x", Err: fmt.Errorf("%w", errBlockedHost)},
			"站点解析到内网或保留地址，已阻止探测",
		},
		{"域名不存在", &net.DNSError{Err: "no such host", Name: "nope.example", IsNotFound: true}, "域名解析失败"},
		{
			// DNSError 自身实现了 Timeout()：若把通用超时判断排在前面，
			// 解析超时会被误报成「连接超时」。
			"DNS 解析超时仍归为解析失败",
			&net.DNSError{Err: "i/o timeout", Name: "slow.example", IsTimeout: true},
			"域名解析失败",
		},
		{"上下文超时", context.DeadlineExceeded, "连接超时"},
		{"通用网络超时", fakeTimeoutErr{}, "连接超时"},
		{"连接被拒绝", errors.New("dial tcp 1.2.3.4:443: connect: connection refused"), "连接被拒绝"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := classifyProbeError(c.err); got != c.want {
				t.Errorf("classifyProbeError(%v) = %q，期望 %q", c.err, got, c.want)
			}
		})
	}
}

// TestClassifyProbeErrorTruncates 防止长错误撑爆 size:200 的列。
func TestClassifyProbeErrorTruncates(t *testing.T) {
	long := strings.Repeat("很长的错误信息", 40) // 280 字符
	got := classifyProbeError(errors.New(long))
	if n := len([]rune(got)); n > 81 {
		t.Errorf("截断后仍是 %d 个字符，应不超过 81（80 + 省略号）", n)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("超长错误应以省略号结尾，实际为 %q", got)
	}
}

// TestProbeURLEmptyTarget 空地址视为可达：友链允许只填 URL 不填检测页，
// 上层 linkTarget 已经做过兜底，这里再守一道，避免空串被当成失效。
func TestProbeURLEmptyTarget(t *testing.T) {
	if res := probeURL(""); !res.Available || res.Reason != "" {
		t.Errorf("空目标应视为可达且无原因，得到 %+v", res)
	}
}

// TestLinkTargetPrefersCheckURL 锁定「有检测页就测检测页」的优先级。
func TestLinkTargetPrefersCheckURL(t *testing.T) {
	link := &model.FriendLink{URL: "https://site.example", CheckURL: "https://site.example/links"}
	if got := linkTarget(link); got != "https://site.example/links" {
		t.Errorf("应优先使用 CheckURL，得到 %q", got)
	}
	link.CheckURL = ""
	if got := linkTarget(link); got != "https://site.example" {
		t.Errorf("CheckURL 为空时应回落到 URL，得到 %q", got)
	}
}
