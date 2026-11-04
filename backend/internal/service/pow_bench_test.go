package service

import (
	"os"
	"testing"
)

// requirePowBench 控制 POW 标定/诊断类用例是否运行。
//
// 这些用例是**测量工具**而非回归断言：它们打印成本表格、统计命中率，
// 单条耗时 1~90 秒（TestPowRecommendedConfig 要真算 5 组参数 × 数十次）。
// 让它们跟着每次 `go test ./...` 跑，会把整个包的验证时间从十几秒拖到
// 四分钟，却几乎不提供「改坏了没有」的信号——真正的回归断言在
// pow_intercept_test.go / pow_store_mem_test.go 里，那些默认照常执行。
//
// 与 INKSTONE_TEST_DSN 门控集成测试是同一套约定：需要时显式开启。
//
//	INKSTONE_POW_BENCH=1 go test ./internal/service -run TestPow -v
func requirePowBench(t *testing.T) {
	t.Helper()
	if os.Getenv("INKSTONE_POW_BENCH") != "1" {
		t.Skip("POW 标定/测量用例：设置 INKSTONE_POW_BENCH=1 运行")
	}
}
