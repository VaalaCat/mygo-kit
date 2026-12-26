package kit

import (
	"image"
	"math"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestFloatingComposer 从按钮展开、跟随键盘，最后落入新卡或取消恢复。
func TestFloatingComposer(t *testing.T) {
	for _, tc := range []string{"confirm", "cancel", "interrupt", "missing", "reduced", "no-origin", "unmounted"} {
		t.Run(tc, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			open, added, concealed := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
			origin := ui.Rect{X: 40, Y: 120, W: 75, H: 44}
			if tc == "no-origin" {
				origin = ui.Rect{}
			}
			var chip, card ui.Element
			var dismissals, presses int
			comment := ui.NewSignal("")
			confirmed := false
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40), s.Background(theme.Colors.TextSecondary)).OnClick(func() { presses++ }).Children(func() {
					ui.Show(added, func() {
						chip = ComposerChip(ComposerChipOpt{Label: "Quote", Concealed: concealed.Get})
					})
				})
				FloatingComposer(open, FloatingComposerOpt{
					Origin:  func() ui.Rect { return origin },
					Target:  func() (ui.Element, bool) { return chip, confirmed },
					Preview: func() string { return "Selected text" },
					Content: func(c, content ui.Element) *ui.TextAreaElement {
						card = c
						input := TextAreaWith(comment, InputOpt{Borderless: true})
						input.Label("Comment")
						ComposerToolbar(func() { IconButton(IconX, "Cancel").OnClick(func() { open.Set(false) }) }, func() {}, func() {
							SendButton(IconCheck, "Confirm", "", IconButtonPrimary).OnClick(func() { confirmed = true; open.Set(false) })
						})
						return input
					},
					OnCancel: func() { open.Set(false) }, OnDismiss: func() { dismissals++; concealed.Set(false) },
				})
			}, 390, 844)
			defer tt.Close()
			// 1. 深色背景上量出实际画出的浅色卡片，包括没有正文的动画外壳。
			surface := func() image.Rectangle {
				img := tt.Image()
				var bounds image.Rectangle
				for y := 0; y < min(270, img.Bounds().Dy()); y++ {
					for x := 24; x < img.Bounds().Dx()-24; x++ {
						if img.RGBAAt(x, y).R > 160 {
							bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				return bounds
			}
			background := func() uint8 { return tt.Image().RGBAAt(30, 20).R }
			normal := background()
			tt.SetReduceMotion(tc == "reduced")
			open.Set(true)
			tt.Frame()
			if tc == "confirm" {
				if start := surface(); start != image.Rect(40, 120, 115, 164) {
					t.Fatal("起点不是触发按钮", start)
				}
			}
			if tc == "interrupt" {
				tt.Advance(72 * time.Millisecond)
				if _, ok := tt.AccessNamed("Confirm"); !ok {
					t.Fatal("确认按钮未进入无障碍树")
				}
				tt.Key(0, ui.KeyEscape)
				if _, ok := tt.AccessNamed("Confirm"); ok {
					t.Fatal("取消后无障碍仍可确认")
				}
				button, ok := tt.Find("Confirm")
				if !ok || dismissals != 0 {
					t.Fatal("取消未保留离场中间帧")
				}
				tt.ClickAt(button.Center())
				tt.Frame()
				mid := card.Bounds().Center()
				brightness := tt.Image().RGBAAt(int(mid.X), int(mid.Y)).R
				if brightness <= normal || brightness >= 245 {
					t.Fatal("中断时飞行外壳未淡出", brightness, normal, mid)
				}
				if confirmed || presses != 0 {
					t.Fatal("取消后仍能确认或穿透背板")
				}
			} else {
				tt.Frame()
				entering := background()
				tt.Advance(64 * time.Millisecond)
				if tc == "confirm" {
					if entering >= normal || entering <= background() {
						t.Fatal("遮罩未渐入", normal, entering, background())
					}
					mid := card.Bounds()
					if mid.Y <= origin.Y || mid.Y >= 740 || mid.W <= origin.W || mid.W >= 358 || tt.Focused("Comment") {
						t.Fatalf("进场 %v, focus=%v", mid, tt.Focused("Comment"))
					}
				}
				tt.Advance(time.Second)
				if !tt.Focused("Comment") {
					t.Fatal("未聚焦", tt.Texts(), card.Bounds())
				}
				tt.Type("review")
				for _, bottom := range []float32{80, 200, 310} {
					tt.SetInsets(36, 0, bottom, 0)
					tt.Frame()
					b := card.Bounds()
					if b.Y+b.H != 844-bottom-theme.Metrics.ComposerFoot || !tt.Focused("Comment") {
						t.Fatal("避让", bottom, b)
					}
				}
				tt.Resize(844, 390)
				tt.SetInsets(0, 24, 120, 24)
				tt.Advance(time.Second)
				if r := card.Bounds(); r.X < 24 || r.Y+r.H > 270 {
					t.Fatal("横屏", r)
				}
				if tc == "cancel" {
					tt.SetInsets(0, 24, 270, 24)
					tt.Type("\n2\n3\n4\n5\n6")
					tt.Advance(time.Second)
					button, ok := tt.Find("Confirm")
					if b := card.Bounds(); b.Y < 0 || b.Y+b.H > 120 || !ok || button.Y+button.H > 120 || tt.HasText("Selected text") || !tt.Focused("Comment") {
						t.Fatal("横屏键盘遮挡", b, button, tt.Texts())
					}
					tt.SetInsets(0, 24, 120, 24)
					tt.Advance(time.Second)
					if !tt.HasText("Selected text") || comment.Peek() != "review\n2\n3\n4\n5\n6" {
						t.Fatal("恢复预览时丢失评论", tt.Texts())
					}
				}
				before := comment.Peek()
				p := ui.Point{X: 100, Y: 40}
				tt.FingerDown(p)
				tt.FingerUp(p)
				if !open.Peek() || presses != 0 || comment.Peek() != before || tt.Focused("Comment") {
					t.Fatal("点外", open.Peek(), presses, comment.Peek(), tt.Focused("Comment"))
				}
				if tc == "cancel" {
					tt.Key(0, ui.KeyBack)
				} else {
					dimmed := background()
					if err := tt.Click("Confirm"); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					if tc == "confirm" && (background() <= dimmed || background() >= normal) {
						t.Fatal("确认时遮罩未同步渐退", dimmed, background(), normal)
					}
					tt.Frame()
					if tc != "missing" {
						added.Set(true)
					}
					tt.Advance(80 * time.Millisecond)
					if tc == "unmounted" {
						added.Set(false)
					}
					if tc == "confirm" {
						tt.Advance(70 * time.Millisecond)
						mid := surface()
						if chip.Bounds().Empty() || dismissals != 0 || float32(mid.Dx()) <= chip.Bounds().W || mid.Dx() >= 680 || mid.Min.Y <= 40 {
							t.Fatal("离场位置错误", mid, chip.Bounds(), dismissals)
						}
					}
				}
			}
			tt.Advance(time.Second)
			if tc == "confirm" {
				r, end := chip.Bounds(), surface()
				snap := func(x float32) int { return int(math.Round(float64(x))) }
				if want := image.Rect(snap(r.X), snap(r.Y), snap(r.X+r.W), snap(r.Y+r.H)); end != want {
					t.Fatal("落点未显现", r, end)
				}
			}
			if open.Peek() || dismissals != 1 || tt.HasText("Comment") || tt.Animating() {
				t.Fatal(open.Peek(), dismissals, tt.Texts(), tt.Animating())
			}
		})
	}
}
