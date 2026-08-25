package line

import "fmt"

func fmtErrorUnknownBoundary(s string) error {
	return fmt.Errorf("line: 未知边界 %q，支持 insulated 与 infinite", s)
}
