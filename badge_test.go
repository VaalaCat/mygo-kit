package kit

import (
	"testing"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestStatusDot 验证状态圆点是 8 见方的圆，用调用方给出的颜色。
func TestStatusDot(t *testing.T) {
	// 1. 量尺寸，圆心取色，包围盒角上是背景（圆角）。
	theme := OneLight()
	var element ui.Element
	tt := ui.NewTester(func() {
		ApplyTheme(theme)

		ui.Row().Style(s.Padding(theme.Space(4))).Children(func() { element = StatusDot(theme.Colors.Success).Label("Connected") })
	}, 100, 60)
	tt.Frame()
	bounds := element.Bounds()
	if bounds.W != 8 || bounds.H != 8 {
		t.Fatalf("dot %v", bounds)
	}
	if !pixelNear(tt, bounds.X+4, bounds.Y+4, theme.Colors.Success, 2) {

		t.Fatalf("center %v", tt.Image().RGBAAt(int(bounds.X+4), int(bounds.Y+4)))
	}
	if pixelNear(tt, bounds.X, bounds.Y, theme.Colors.Success, 20) {
		t.Fatal("corner is filled: dot is not round")
	}
}
