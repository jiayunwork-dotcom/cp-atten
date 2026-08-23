package line

import "fmt"

// fmtErrorUnknownBoundary 构造未知边界错误文案。
func fmtErrorUnknownBoundary(s string) error {
	return fmt.Errorf("line: 未知边界 %q，支持 insulated 与 infinite", s)
}
