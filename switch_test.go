package kit

import (
	"testing"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestSwitch 验证开关的点击、键盘、禁用、尺寸和底色。
func TestSwitch(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"click-track-and-label-toggle", func(t *testing.T) {
			on := ui.NewSignal(false)
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Switch(on, "Notify") }, 300, 80)
			tt.Click("Notify")
			if !on.Peek() {
				t.Fatal("label click did not turn on")
			}
			tt.Click("Notify")
			if on.Peek() {
				t.Fatal("second click did not turn off")
			}
		}},
		{"space-toggles-focused", func(t *testing.T) {
			on := ui.NewSignal(false)
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Switch(on, "").Label("Auto-save") }, 300, 80)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Auto-save") {
				t.Fatal("switch did not take the focus")
			}
			tt.Key(0, ui.KeySpace)
			if !on.Peek() {
				t.Fatal("Space did not turn on")
			}
			tt.Key(0, ui.KeySpace)
			if on.Peek() {
				t.Fatal("Space did not turn off")
			}
		}},
		{"keyboard-focus-outlines-only-the-track", func(t *testing.T) {
			theme := OneLight()
			on := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Row().Style(s.Padding(theme.Space(4))).Children(func() { Switch(on, "Notify") })
			}, 240, 80)
			tt.Key(0, ui.KeyTab)
			row, _ := tt.Find("Notify")
			top := row.Y + (row.H-theme.Metrics.CompactHeight)/2
			if !tt.Focused("Notify") || !pixelNear(tt, row.X+switchTrackWidth/2, top, theme.Colors.BorderFocused, 2) {
				t.Fatal("switch did not draw the keyboard focus on the track")
			}
			if pixelNear(tt, row.X+row.W/2, row.Y-2, theme.Colors.BorderFocused, 2) {
				t.Fatal("switch focus spilled outside the row")
			}
		}},
		{"disabled-ignores-input", func(t *testing.T) {
			on := ui.NewSignal(false)
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Switch(on, "Locked").Disabled(true) }, 300, 80)
			tt.Click("Locked")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			if on.Peek() {
				t.Fatal("disabled switch toggled")
			}
		}},
		{"track-size-and-accent-when-on", func(t *testing.T) {
			theme := OneLight()
			for _, on := range []bool{true, false} {
				var boundsElement ui.Element
				value := ui.NewSignal(on)
				tt := ui.NewTester(func() {
					ApplyTheme(theme)

					ui.Row().Style(s.Padding(theme.Space(4))).Children(func() { boundsElement = Switch(value, "").Label("Track") })
				}, 200, 80)
				tt.Frame()
				bounds := boundsElement.Bounds()
				if bounds.W != 36 || bounds.H != 20 {
					t.Fatalf("track %vx%v", bounds.W, bounds.H)
				}
				// 开时滑块在右侧、左侧露出强调色；关时滑块在左侧、右侧露出边线色混入文字色。
				x, y := bounds.X+bounds.W-6, bounds.Y+bounds.H/2
				want := theme.Colors.Border.Mix(theme.Colors.Text, .15).Over(theme.Colors.Canvas)
				if on {
					x, want = bounds.X+6, theme.Colors.Accent
				}
				if !pixelNear(tt, x, y, want, 4) {

					t.Fatalf("on=%v track color %v want %v", on, tt.Image().RGBAAt(int(x), int(y)), want)
				}
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}
