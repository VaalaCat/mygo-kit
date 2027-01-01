package kit

import (
	"fmt"
	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"testing"
	"time"
)

// TestBottomSheetEntrance checks the first layout and the slide that follows it.
func TestBottomSheetEntrance(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name    string
		reduced bool
	}{
		{"spring", false},
		{"reduced motion", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var c *ui.Context
			tt := ui.NewTester(func() {
				c = ui.Current()
				bottomSheetPanel(open, bottomSheetOpt{background: style.Palette.Background, detents: func() []float32 { return []float32{.5} }, label: "panel"}, func() {})
			}, 400, 800)
			defer tt.Close()
			tt.SetReduceMotion(tc.reduced)
			var first [3]float32
			for attempt := range 2 {
				// 1. Open on either side of the frame's timer dispatch.
				if attempt == 1 {
					c.After(16*time.Millisecond, func() { open.Set(true) })
				} else {
					open.Set(true)
				}
				var y [3]float32
				for frame := range 11 {
					tt.Frame()
					if frame%5 == 0 {
						panel, ok := tt.Find("panel")
						if !ok {
							t.Fatal("missing sheet")
						}
						y[frame/5] = panel.Y
					}
				}
				if tc.reduced {
					if y[1] != 400 || y[2] != 400 {
						t.Fatalf("reduced motion: %v", y)
					}
				} else if y[0] != 800 || y[1] >= y[0] || y[2] >= y[1] || y[2] <= 400 {
					t.Fatalf("expected a slide from below: %v", y)
				}
				if attempt == 0 {
					first = y
				} else if y != first {
					t.Fatalf("first %v, reopened %v", first, y)
				}
				// 2. Reopen in mid-dismissal, then close and let it leave the window.
				open.Set(false)
				tt.Advance(80 * time.Millisecond)
				open.Set(true)
				tt.Advance(time.Second)
				if panel, ok := tt.Find("panel"); !ok || panel.Y < 399 || panel.Y > 401 {
					t.Fatalf("reopened: %v", panel)
				}
				open.Set(false)
				tt.Advance(time.Second)
				if _, ok := tt.Find("panel"); ok {
					t.Fatal("still mounted")
				}
			}
		})
	}
}

// TestBottomSheetFitContent checks that one layout keeps the footer at the bottom
// as the content grows, shrinks, and exceeds the tallest detent.
func TestBottomSheetFitContent(t *testing.T) {
	height := ui.NewSignal[float32](100)
	tt := ui.NewTester(func() {
		bottomSheetPanel(ui.NewSignal(true), bottomSheetOpt{background: style.Palette.Background, fitContent: true, detents: func() []float32 { return []float32{.25, .75} }, label: "panel"}, func() {
			ui.ScrollView().Style(style.Shrink(1), style.MinHeight(0)).Children(func() {
				ui.Box().Style(style.Height(height), style.NoShrink(true))
			})
			ui.Box().Style(style.Height(40), style.NoShrink(true)).Label("footer")
		})
	}, 400, 800)
	defer tt.Close()
	tt.SetInsets(0, 0, 24, 0)
	tt.Advance(time.Second)
	for _, tc := range []struct{ body, panel float32 }{{100, 181}, {240, 321}, {700, 600}, {60, 141}} {
		height.Set(tc.body)
		tt.Frame()
		panel, hasPanel := tt.Find("panel")
		footer, hasFooter := tt.Find("footer")
		if !hasPanel || !hasFooter || bottomSheetTestAbs(panel.H-tc.panel) > 1 || bottomSheetTestAbs(panel.Y+panel.H-800) > 1 || bottomSheetTestAbs(footer.Y+footer.H-776) > 1 {
			t.Fatalf("height %v: panel %v (want height %v), footer %v (want bottom 776)", tc.body, panel, tc.panel, footer)
		}
	}
}

// TestBottomSheetFitContentDismiss drags a short sheet by distances that would not
// reach the dismiss threshold of its maximum height.
func TestBottomSheetFitContentDismiss(t *testing.T) {
	for _, tc := range []struct {
		name      string
		drag      float32
		stillOpen bool
	}{
		{"short drag returns to rest", 39, true},
		{"long drag dismisses", 95, false},
		{"outside tap dismisses", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				bottomSheetPanel(open, bottomSheetOpt{background: style.Palette.Background, fitContent: true, detents: func() []float32 { return []float32{.75} }, label: "panel"}, func() {
					ui.Box().Style(style.Height(120))
				})
			}, 400, 800)
			defer tt.Close()
			tt.Advance(time.Second)
			panel, ok := tt.Find("panel")
			if !ok || bottomSheetTestAbs(panel.H-137) > 1 {
				t.Fatalf("short panel height: %v", panel)
			}
			if tc.drag > 0 {
				from := ui.Point{X: 200, Y: panel.Y + 10}
				swipeBottomSheetTest(tt, from, ui.Point{X: from.X, Y: from.Y + tc.drag})
			} else {
				outside := ui.Point{X: 200, Y: 100}
				tt.FingerDown(outside)
				tt.FingerUp(outside)
				tt.Advance(time.Second)
			}
			at, mounted := tt.Find("panel")
			if open.Peek() != tc.stillOpen || mounted != tc.stillOpen || mounted && bottomSheetTestAbs(at.Y-panel.Y) > 1 {
				t.Fatalf("open=%v panel=%v, originally %v", open.Peek(), at, panel)
			}
		})
	}
}

// TestBottomSheetScrollViewport checks that each detent lets a reader reach the end.
func TestBottomSheetScrollViewport(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name    string
		detents []float32
		grows   bool
	}{
		{"two detents", []float32{.5, .9}, true},
		{"one detent", []float32{.5}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var scroll ui.Element
			tt := ui.NewTester(func() {
				bottomSheetPanel(ui.NewSignal(true), bottomSheetOpt{background: style.Palette.Background, detents: func() []float32 { return tc.detents }, label: "sheet"}, func() {
					scroll = ui.ScrollView().Label("viewport").Style(style.Grow(1), style.MinHeight(0))
					scroll.Children(func() {
						ui.Box().Style(style.Height(1500), style.NoShrink(true))
						ui.Box().Style(style.Height(36), style.NoShrink(true)).Label("last line")
					})
				})
			}, 400, 800)
			defer tt.Close()
			tt.SetInsets(0, 0, 24, 0)
			tt.Advance(time.Second)
			assertLastLine := func() ui.Rect {
				t.Helper()
				scroll.ScrollTo(0, 2000)
				tt.Frame()
				viewport, _ := tt.Find("viewport")
				line, _ := tt.Find("last line")
				if bottomSheetTestAbs(viewport.Y+viewport.H-776) > 1 || bottomSheetTestAbs(line.Y+line.H-776) > 1 {
					t.Fatalf("last line %v is not at the bottom of viewport %v", line, viewport)
				}
				return viewport
			}
			before := assertLastLine()
			panel, _ := tt.Find("sheet")
			swipeBottomSheetTest(tt, ui.Point{X: 200, Y: panel.Y + 9}, ui.Point{X: 200, Y: panel.Y - 191})
			after := assertLastLine()
			if tc.grows && after.H < before.H+200 || !tc.grows && bottomSheetTestAbs(before.H-after.H) > 1 {
				t.Fatalf("viewport height %v → %v", before.H, after.H)
			}
		})
	}
}

// TestBottomSheetBodyDrag checks which vertical swipes move a detent or scroll its content.
func TestBottomSheetBodyDrag(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		list, full, hold                 bool
		offset, delta, wantY, wantOffset float32
	}{
		{"scroll view opens from body", false, false, false, 0, -200, 80, 0},
		{"list opens from body", true, false, false, 0, -200, 80, 0},
		{"scroll view at full scrolls instead of dropping", false, true, false, 300, 120, 80, 188},
		{"list at full scrolls instead of dropping", true, true, false, 300, 120, 80, 188},
		{"scroll view at top drops", false, true, false, 0, 200, 400, 0},
		{"list at top drops", true, true, false, 0, 200, 400, 0},
		{"scroll view after hold opens from body", false, false, true, 0, -200, 80, 0},
		{"list after hold opens from body", true, false, true, 0, -200, 80, 0},
		{"scroll view after hold scrolls at full", false, true, true, 300, 120, 80, 188},
		{"list after hold scrolls at full", true, true, true, 300, 120, 80, 188},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var viewport ui.Element
			var list *ui.ListElement[int, int]
			var offset *ui.ScrollState
			clicks := 0
			tapTarget := func() {
				ui.Box().Style(style.Width(120), style.Height(40), style.AlignSelf(style.Start)).OnClick(func() { clicks++ })
			}
			tt := ui.NewTester(func() {
				bottomSheetPanel(ui.NewSignal(true), bottomSheetOpt{background: style.Palette.Background, detents: func() []float32 { return []float32{.5, .9} }, label: "panel"}, func() {
					offset = ui.NewScrollState()
					if tc.list {
						rows := make([]int, 40)
						for i := range rows {
							rows[i] = i
						}
						list = ui.List(rows, func(i int) int { return i }, func(int, ui.ListRow) {
							tapTarget()
						}).Style(style.Grow(1), style.MinHeight(0), style.Gap(0), style.Padding(0)).RowHeight(40).RowStyle(style.Of(style.Gap(0), style.Padding(0)))
						viewport = list.Element
					} else {
						viewport = ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
							ui.Column().Style(style.Height(1600), style.NoShrink(true), style.Width(style.Fill), style.Gap(0)).Children(func() {
								for range 40 {
									tapTarget()
								}
							})
						})
					}
					viewport.Label("body").TrackScroll(offset)
				})
			}, 400, 800)
			defer tt.Close()
			advanceBottomSheetTest(tt, time.Second)
			if tc.full {
				swipeBottomSheetTest(tt, ui.Point{X: 200, Y: 409}, ui.Point{X: 200, Y: 209})
			}
			if list != nil {
				list.ScrollBy(tc.offset)
			} else {
				viewport.ScrollTo(0, tc.offset)
			}
			tt.Frame()
			body, _ := tt.Find("body")
			at := ui.Point{X: 200, Y: body.Y + 125}
			tap := ui.Point{X: 60, Y: at.Y}
			tt.FingerDown(tap)
			tt.FingerUp(tap)
			end := ui.Point{X: at.X, Y: at.Y + tc.delta}
			if tc.hold {
				tt.FingerDown(at)
				tt.Advance(140 * time.Millisecond)
				tt.FingerMove(end)
				tt.Advance(200 * time.Millisecond)
				tt.FingerUp(end)
				tt.Advance(time.Second)
			} else {
				swipeBottomSheetTest(tt, at, end)
			}
			panel, ok := tt.Find("panel")
			t.Logf("finger %g: sheet Y %g, body offset %g, taps %d", tc.delta, panel.Y, offset.Y(), clicks)
			if !ok || bottomSheetTestAbs(panel.Y-tc.wantY) > 1 || bottomSheetTestAbs(offset.Y()-tc.wantOffset) > 1 || clicks != 1 {
				t.Fatalf("want sheet Y %g, body offset %g and one tap", tc.wantY, tc.wantOffset)
			}
		})
	}
}

// TestBottomSheetCatch 验证按下暂停、从当前可见位置接管。
func TestBottomSheetCatch(t *testing.T) {
	for _, opening := range []bool{true, false} {
		for _, at := range []float32{.2, .5, .8} {
			for _, dy := range []float32{-16, 16} {
				name := "open"
				if !opening {
					name = "close"
				}
				t.Run(fmt.Sprintf("%s/%.1f/%+.0f", name, at, dy), func(t *testing.T) {
					open := ui.NewSignal(!opening)
					tt := ui.NewTester(func() {
						bottomSheetPanel(open, bottomSheetOpt{background: style.Palette.Background, detents: func() []float32 { return []float32{.6, .9} }, label: "sheet"}, func() {
							ui.ScrollView().Style(style.Grow(1)).Children(func() { ui.Box().Style(style.Height(1400)).Label("content") })
						})
					}, 390, 800)
					defer tt.Close()
					const medium float32 = 320
					edge := func() float32 {
						if r, ok := tt.Find("sheet"); ok {
							return r.Y
						}
						return 800
					}
					tt.Advance(time.Second)
					open.Set(opening)
					for i := 0; i < 50; i++ {
						tt.Frame()
						f := (800 - edge()) / (800 - medium)
						if !opening {
							f = 1 - f
						}
						if f >= at {
							break
						}
					}
					initial := edge()
					if initial <= medium || initial >= 800 {
						t.Fatalf("missing moving sheet: %g", initial)
					}
					p := ui.Point{X: 195, Y: min(793, initial+6)}
					tt.Touch(1, ui.TouchBegan, p)
					tt.FingerDown(p)
					tt.Advance(48 * time.Millisecond)
					before := edge()
					if bottomSheetTestAbs(before-initial) > .1 {
						t.Fatalf("press jumped %.2f → %.2f", initial, before)
					}
					dest := ui.Point{X: p.X, Y: p.Y + dy}
					tt.FingerMove(dest)
					after := edge()
					if bottomSheetTestAbs(after-before-dy) > .1 {
						t.Fatalf("drag jumped %.2f → %.2f, finger %g", before, after, dy)
					}
					tt.Touch(1, ui.TouchEnded, dest)
					tt.FingerUp(dest)
					tt.Advance(time.Second)
					t.Logf("press %.2f → %.2f; caught %.2f → %.2fpt", initial, before, before, after)
				})
			}
		}
	}
}

// TestBottomSheetHoldAndRecover 验证按住不丢正文，退场不重复操作。
func TestBottomSheetHoldAndRecover(t *testing.T) {
	for _, gesture := range []string{"hold opening", "hold closing", "pull back closing", "unmount while closing"} {
		t.Run(gesture, func(t *testing.T) {
			open, mounted := ui.NewSignal(gesture != "hold opening"), ui.NewSignal(true)
			builds, actions, background := 0, 0, 0
			tt := ui.NewTester(func() {
				ui.Button("Background").OnClick(func() { background++ })
				ui.Show(mounted.Get, func() {
					bottomSheetPanel(open, bottomSheetOpt{background: style.Palette.Background, detents: func() []float32 { return []float32{.6} }, label: "sheet"}, func() {
						builds++
						action := func() { actions++; open.Set(false) }
						ui.Button("Action").OnClick(action)
						ui.Shortcut(0, ui.KeyEnter, action)
					})
				})
			}, 390, 800)
			defer tt.Close()
			tt.Advance(time.Second)
			if gesture == "hold opening" {
				open.Set(true)
			} else if err := tt.Click("Action"); err != nil {
				t.Fatal(err)
			}
			if gesture != "hold opening" {
				tt.Key(0, ui.KeyEnter)
				if actions != 1 {
					t.Fatalf("退场期间重复执行了操作：%d", actions)
				}
			}
			tt.Advance(95 * time.Millisecond)
			r, ok := tt.Find("sheet")
			if !ok || r.Y <= 320 || r.Y >= 800 {
				t.Fatalf("sheet isn't moving: %v", r)
			}
			const finger = 1
			p := ui.Point{X: 150, Y: r.Y + 8}
			tt.Touch(finger, ui.TouchBegan, p)
			tt.FingerDown(p)
			tt.Advance(350 * time.Millisecond)
			if hold, ok := tt.Find("sheet"); !ok || bottomSheetTestAbs(hold.Y-r.Y) > .1 {
				t.Fatalf("hold moved sheet: %.2f → %.2f", r.Y, hold.Y)
			}
			if gesture == "unmount while closing" {
				mounted.Set(false)
			}
			if gesture == "pull back closing" {
				p.Y -= 140
				tt.FingerMove(p)
			}
			tt.Touch(finger, ui.TouchEnded, p)
			tt.FingerUp(p)
			tt.Advance(400 * time.Millisecond)
			wantOpen := gesture == "hold opening" || gesture == "pull back closing"
			if tt.HasText("Action") != wantOpen || builds != 1 || actions != map[bool]int{true: 0, false: 1}[gesture == "hold opening"] {
				t.Fatal(tt.Texts(), builds, actions)
			}
			if wantOpen {
				tt.ClickAt(ui.Point{X: 350, Y: 100})
				tt.Advance(350 * time.Millisecond)
			}
			if err := tt.Click("Background"); err != nil || background != 1 {
				t.Fatalf("scrim swallowed background: %v (clicks=%d)", err, background)
			}
		})
	}
}

// TestBottomSheetSettleVelocity 测量两个方向共用的收尾曲线。
func TestBottomSheetSettleVelocity(t *testing.T) {
	const span float32 = 360
	for _, fraction := range []float32{.10, .34, .60, .90} {
		for _, v := range []float32{0, -800, 800, -3000, 3000} {
			t.Run(fmt.Sprintf("%.2f/%+.0f", fraction, v), func(t *testing.T) {
				from, to := fraction*span, span
				if v < 0 || v == 0 && fraction < 1.0/3 {
					to = 0
				}
				var pos *ui.Animated
				var started time.Time
				tt := ui.NewTester(func() {
					c := ui.Current()
					pos = ui.NewAnimated(from, ui.Animation{})
					ui.Button("Release").OnClick(func() { started = c.Now(); settleSheet(pos, to, v) })
				}, 390, 800)
				defer tt.Close()
				if err := tt.Click("Release"); err != nil {
					t.Fatal(err)
				}
				distance := bottomSheetTestAbs(to - from)
				var at95, stopped time.Duration
				first := pos.Peek()
				var steps []float32
				for frame := 0; frame < 40; frame++ {
					elapsed := tt.Now().Sub(started)
					value := pos.Peek()
					steps = append(steps, value)
					if at95 == 0 && bottomSheetTestAbs(to-value) <= .05*distance {
						at95 = elapsed
					}
					if value < min(from, to)-.01 || value > max(from, to)+.01 {
						t.Fatalf("went beyond %.1f → %.1f: %.1f", from, to, value)
					}
					if value == to {
						stopped = elapsed
						break
					}
					tt.Frame()
				}
				if at95 == 0 || at95 > 220*time.Millisecond || stopped == 0 || stopped > 300*time.Millisecond {
					t.Fatalf("95%%=%s stop=%s", at95, stopped)
				}
				if v != 0 && bottomSheetTestAbs(first-from) > .001 && (first-from)*v <= 0 {
					t.Fatalf("first frame did not carry velocity: %.2f → %.2f, v=%g", from, first, v)
				}
				t.Logf("%.2f → %.2fpt: 95%% %s, stopped %s, first three points %v", from, to, at95, stopped, steps[:min(3, len(steps))])
			})
		}
	}
}

func bottomSheetTestAbs(v float32) float32 { return max(v, -v) }

func advanceBottomSheetTest(tt *ui.Tester, d time.Duration) {
	for range int(d / (16 * time.Millisecond)) {
		tt.Advance(16 * time.Millisecond)
	}
}

func swipeBottomSheetTest(tt *ui.Tester, from, to ui.Point) {
	tt.FingerDown(from)
	const n = 8
	for i := 1; i <= n; i++ {
		f := float32(i) / n
		tt.FingerMove(ui.Point{X: from.X + (to.X-from.X)*f, Y: from.Y + (to.Y-from.Y)*f})
		tt.Advance(16 * time.Millisecond)
	}
	advanceBottomSheetTest(tt, 200*time.Millisecond)
	tt.FingerUp(to)
	advanceBottomSheetTest(tt, 2*time.Second)
}
