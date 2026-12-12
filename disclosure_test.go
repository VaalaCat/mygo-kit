package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestDisclosure 验证折叠标题的公开交互。
func TestDisclosure(t *testing.T) {
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"disclosure", func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme := OneDark()
				theme.Motion.Reduced = true
				ApplyTheme(c, theme)
				Disclosure(c, "Details", &open, func() { ui.Text(c, "Visible detail") })
			}, 400, 200)
			tt.Click("Details")
			if !open || !tt.HasText("Visible detail") {
				t.Fatal("not expanded")
			}
			tt.Key(0, ui.KeyEnter)
			if open || tt.HasText("Visible detail") {
				t.Fatal("not collapsed")
			}
		}},
		{"disabled-has-no-hover-background", func(t *testing.T) {
			// 同一个悬停位置：可用的标题画悬停底色，禁用的不画。
			theme := OneLight()
			for _, disabled := range []bool{false, true} {
				open := false
				tt := ui.NewTester(func(c *ui.Context) {
					ApplyTheme(c, theme)
					Disclosure(c, "Details", &open, func() {}).Width(300).Disabled(disabled)
				}, 400, 200)
				tt.Frame()
				title, _ := tt.Find("Details")
				tt.Move(title.X+title.W-8, title.Y+title.H/2)
				if got := pixelNear(tt, title.X+title.W-8, title.Y+title.H/2, theme.Colors.Hover, 1); got == disabled {
					t.Fatalf("disabled=%v hover background drawn=%v", disabled, got)
				}
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestDisclosureBodyMotion 验证自定义标题下正文的高度过渡和收起中的交互状态。
func TestDisclosureBodyMotion(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		themeReduced, systemReduced bool
	}{
		{name: "animated"},
		{name: "theme-reduced", themeReduced: true},
		{name: "system-reduced", systemReduced: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			theme.Motion.Reduced = tc.themeReduced
			open, clicks := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				ui.Column(c).Gap(0).Children(func() {
					Button(c, "Custom summary")
					DisclosureBody(c, open, func() {
						if Button(c, "Body button").Clicked() {
							clicks++
						}
						ui.Box(c).Height(80)
					})
					ui.Row(c).Height(20).Label("After body")
				})
			}, 360, 280)
			tt.SetPreferences(ui.Preferences{ReduceMotion: tc.systemReduced})
			closed, _ := tt.Find("After body")
			open = true
			tt.Frame()
			animated := !tc.themeReduced && !tc.systemReduced
			if animated {
				tt.Advance(50 * time.Millisecond)
			}
			part, _ := tt.Find("After body")
			if animated {
				tt.Advance(time.Second)
			}
			full, _ := tt.Find("After body")
			if full.Y-closed.Y != 116 || animated && (part.Y <= closed.Y || part.Y >= full.Y) || !animated && part != full {
				t.Fatalf("unexpected expansion: closed=%v part=%v full=%v", closed, part, full)
			}
			bodyButton, _ := tt.Find("Body button")
			tt.ClickAt(bodyButton.X+bodyButton.W/2, bodyButton.Y+bodyButton.H/2)
			if clicks != 1 {
				t.Fatalf("open body clicks=%v want 1", clicks)
			}
			open = false
			tt.Frame()
			if animated {
				tt.Advance(35 * time.Millisecond)
			}
			part, _ = tt.Find("After body")
			if animated && (part.Y <= bodyButton.Y+bodyButton.H || part.Y >= full.Y) || !animated && part != closed {
				t.Fatalf("unexpected collapse: closed=%v part=%v full=%v", closed, part, full)
			}
			tt.ClickAt(bodyButton.X+bodyButton.W/2, bodyButton.Y+bodyButton.H/2)
			if clicks != 1 {
				t.Fatalf("closing body responded to click: clicks=%v", clicks)
			}
			tt.Advance(time.Second)
			after, _ := tt.Find("After body")
			if after != closed || tt.HasText("Body button") {
				t.Fatalf("closed body occupies layout: before=%v after=%v", closed, after)
			}
		})
	}
}
