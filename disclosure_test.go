package kit

import (
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestDisclosure 验证折叠标题的公开交互。
func TestDisclosure(t *testing.T) {
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"disclosure", func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme := OneDark()
				theme.Motion.Reduced = true
				ApplyTheme(theme)
				Disclosure("Details", open, func() { ui.Text("Visible detail") })
			}, 400, 200)
			tt.Click("Details")
			if !open.Peek() || !tt.HasText("Visible detail") {
				t.Fatal("not expanded")
			}
			tt.Key(0, ui.KeyEnter)
			if open.Peek() || tt.HasText("Visible detail") {
				t.Fatal("not collapsed")
			}
		}},
		{"disabled-has-no-hover-background", func(t *testing.T) {
			// 同一个悬停位置：可用的标题画悬停底色，禁用的不画。
			theme := OneLight()
			for _, disabled := range []bool{false, true} {
				open := ui.NewSignal(false)
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					Disclosure("Details", open, func() {}).Style(s.Width(300)).Disabled(disabled)
				}, 400, 200)
				tt.Frame()
				title, _ := tt.Find("Details")
				tt.MoveTo(ui.Point{X: title.X + title.W - 8, Y: title.Y + title.H/2})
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
			open, clicks := ui.NewSignal(false), 0
			gap := theme.Space(3)
			const contentHeight = 80
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Gap(0)).Children(func() {
					Button("Custom summary")
					DisclosureBody(open, func() {
						ui.Column().Style(s.Padding(gap, 0, 0), s.Gap(theme.Space(2)), s.Background(theme.Colors.Accent)).Children(func() {
							Button("Body button").OnClick(func() { clicks++ })
							ui.Box().Style(s.Height(contentHeight))
						})
					})
					ui.Row().Style(s.Height(20)).Label("After body")
				})
			}, 360, 280)
			defer tt.Close()
			tt.SetPreferences(ui.Preferences{ReduceMotion: tc.systemReduced})
			closed, _ := tt.Find("After body")
			fullHeight := gap + theme.Metrics.ControlHeight + theme.Space(2) + contentHeight
			animated := !tc.themeReduced && !tc.systemReduced

			// 1. 检查开头几个画面的高度以及完整展开后的留白。
			open.Set(true)
			tt.Frame()
			if animated {
				var previous float32
				for frame := 1; frame <= 4; frame++ {
					tt.Frame()
					part, _ := tt.Find("After body")
					height := part.Y - closed.Y
					if height <= previous || height >= fullHeight {
						t.Fatalf("opening frame %d: height=%v after %v, full=%v", frame, height, previous, fullHeight)
					}
					if frame == 2 || frame == 4 {
						elapsed := time.Duration(frame+1) * 16 * time.Millisecond
						slowStart := fullHeight * ui.EaseInOut(float32(elapsed)/float32(theme.Motion.DisclosureOpen))
						if height <= slowStart+gap {
							t.Errorf("opening after %v: height=%v, EaseInOut=%v", elapsed, height, slowStart)
						}
					}
					previous = height
				}
				tt.Advance(theme.Motion.DisclosureOpen)
			}
			full, _ := tt.Find("After body")
			if full.Y-closed.Y != fullHeight {
				t.Fatalf("expanded height=%v want %v", full.Y-closed.Y, fullHeight)
			}
			bodyButton, _ := tt.Find("Body button")
			if bodyButton.Y-closed.Y != gap {
				t.Fatalf("top gap=%v want %v", bodyButton.Y-closed.Y, gap)
			}
			tt.ClickAt(bodyButton.Center())
			if clicks != 1 {
				t.Fatalf("open body clicks=%v want 1", clicks)
			}

			// 2. 收起途中颜色不变，仍在裁切范围内的按钮不接收点击。
			open.Set(false)
			tt.Frame()
			if animated {
				tt.Frame()
				part, _ := tt.Find("After body")
				if part.Y <= bodyButton.Y+bodyButton.H || part.Y >= full.Y {
					t.Fatalf("unexpected collapse: closed=%v part=%v full=%v", closed, part, full)
				}
				if !pixelNear(tt, 4, closed.Y+gap/2, theme.Colors.Accent, 1) {
					t.Error("closing body is dimmed")
				}
				tt.ClickAt(bodyButton.Center())
				if clicks != 1 {
					t.Fatalf("closing body responded to click: clicks=%v", clicks)
				}
				tt.Advance(theme.Motion.DisclosureClose)
			}
			after, _ := tt.Find("After body")
			if after != closed || tt.HasText("Body button") {
				t.Fatalf("closed body occupies layout: before=%v after=%v", closed, after)
			}
		})
	}
}
