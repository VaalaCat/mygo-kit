package kit

import (
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/VaalaCat/mygo/ui"
)

func TestTrajectoryStepGeometry(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		width                  float32
		compact, tokens, touch bool
	}{{"619", 619, true, false, false}, {"620", 620, false, false, false}, {"759", 759, false, false, false}, {"760", 760, false, true, false}, {"touch", 390, true, false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			var request int
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				TrajectoryStep(func() float32 { return tc.width }, TrajectoryStepOpt{Kind: "User", Duration: func() string { return "2.8s" }, Text: func() string { return "Step content" }, Request: &TrajectoryRequestMark{Label: "Request 1", Select: func() { request++ }}, Tokens: func() [3]string { return [3]string{"123", "456", "789"} }})

			}, tc.width, 100)
			defer tt.Close()
			if tt.HasText("User") == tc.compact || tt.HasText("123") != tc.tokens {
				t.Fatal(tt.Texts())
			}
			mark, ok := tt.Find("Request 1")
			if !ok || mark.Center().X != 16 || mark.W != 24 {
				t.Fatalf("request mark should have a 24pt target centered at 16pt: %v", mark)
			}
			if err := tt.Click("Request 1"); err != nil || request != 1 {
				t.Fatal(request, err)
			}
		})
	}
	for _, tc := range []struct {
		name, counts, interrupted, failed string
		dark                              bool
	}{
		{"en-light", "Requests × 12   Reasoning × 13   Tool × 14", "Interrupted", "Failed × 11", false},
		{"en-dark", "Requests × 12   Reasoning × 13   Tool × 14", "Interrupted", "Failed × 11", true},
		{"zh-light", "请求 × 12   Reasoning × 13   Tool × 14", "已中断", "失败 × 11", false},
		{"zh-dark", "请求 × 12   Reasoning × 13   Tool × 14", "已中断", "失败 × 11", true},
	} {
		t.Run("fold/"+tc.name, func(t *testing.T) {
			if err := RegisterFonts(); err != nil {
				t.Fatal(err)
			}
			const width = 390
			status := tc.interrupted + "   " + tc.failed
			theme, _ := BuildTheme("workbench", "one", tc.dark, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				TrajectoryStep(func() float32 { return width }, TrajectoryStepOpt{FoldedText: func() (string, string, string) {
					return tc.counts, tc.interrupted, tc.failed
				}})
			}, width, 80)
			defer tt.Close()
			counts, countsOK := tt.Find(tc.counts)
			statuses, statusOK := tt.Find(status)
			if !countsOK || !statusOK || counts.Y != statuses.Y || counts.H != 18 || statuses.H != 18 || counts.X+counts.W > statuses.X || statuses.X+statuses.W > width-8 {
				t.Fatalf("counts and complete statuses must fit in one line: counts=%v statuses=%v; %v", counts, statuses, tt.Texts())
			}
		})
	}

}

// TestTrajectoryTurnLabelCorners 检查轮号贴住分隔线，底角仍为圆角。
func TestTrajectoryTurnLabelCorners(t *testing.T) {
	for _, tc := range []struct {
		name, label           string
		width                 float32
		touch, dark, selected bool
	}{
		{"phone/light", "#5", 390, true, false, false},
		{"phone/dark/selected", "#5", 390, true, true, true},
		{"desktop/light/selected", "Turn 5", 900, false, false, true},
		{"desktop/dark", "Turn 5", 900, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", tc.dark, ThemeOptions{Touch: tc.touch})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				TrajectoryStep(func() float32 { return tc.width }, TrajectoryStepOpt{
					Leading: func() string { return tc.label }, TurnStart: true,
					TurnSelected: func() bool { return tc.selected }, Text: func() string { return "Step content" },
				})
			}, tc.width, 40)
			defer tt.Close()
			tt.SetScale(2)
			img := tt.Image()
			fill := img.RGBAAt(4, 6)
			if fill == img.RGBAAt(100, 6) {
				t.Fatal("missing turn label background")
			}
			right := 5
			for right < 100 && img.RGBAAt(right, 6) == fill {
				right++
			}
			for _, x := range []int{4, right - 1} {
				for y := range 6 {
					if got := img.RGBAAt(x, y); got != fill {
						t.Fatalf("turn label has a gap at (%d,%d): %v, want %v", x, y, got, fill)
					}
				}
			}
			bottom := 0
			for y := 14; y < img.Bounds().Max.Y; y++ {
				for x := 5; x < right-1; x++ {
					if img.RGBAAt(x, y) == fill {
						bottom = y
						break
					}
				}
			}
			if bottom == 0 || img.RGBAAt(4, bottom) == fill || img.RGBAAt(right-1, bottom) == fill {
				t.Fatal("turn label lost its rounded lower corners", right, bottom)
			}
		})
	}
}

func TestTrajectoryTimelineScroll(t *testing.T) {
	for _, tc := range []struct {
		name              string
		events            []ui.ScrollEvent
		pan, zoom, anchor float64
	}{
		{"vertical", []ui.ScrollEvent{{DX: 1, DY: 24, Precise: true}}, 24, 1, 0},
		{"horizontal", []ui.ScrollEvent{{DX: -24, DY: 1, Precise: true}}, -24, 1, 0},
		{"vertical direction lock", []ui.ScrollEvent{{Phase: ui.ScrollBegan, Precise: true}, {DX: 1, DY: -24, Precise: true, Phase: ui.ScrollMoved}, {DX: 30, DY: 4, Precise: true, Phase: ui.ScrollMoved}, {Phase: ui.ScrollEnded, Precise: true}, {DX: 12, DY: -10, Precise: true, Momentum: true}}, -30, 1, 0},
		{"horizontal direction lock", []ui.ScrollEvent{{DX: -24, DY: 1, Precise: true, Phase: ui.ScrollBegan}, {DX: 4, DY: -30, Precise: true, Phase: ui.ScrollMoved}, {Phase: ui.ScrollEnded, Precise: true}, {DX: 12, DY: 15, Precise: true, Momentum: true}}, -8, 1, 0},
		{"Ctrl release is sticky until next gesture", []ui.ScrollEvent{{DX: 40, DY: -24, Precise: true, Mods: ui.Ctrl, Phase: ui.ScrollBegan}, {DX: 12, DY: -6, Precise: true, Phase: ui.ScrollMoved}, {DY: -15, Precise: true, Mods: ui.Ctrl, Phase: ui.ScrollMoved}, {Phase: ui.ScrollEnded, Precise: true}, {DX: 20, DY: -6, Precise: true, Momentum: true}, {DY: 12, Precise: true, Phase: ui.ScrollBegan}}, 12, math.Exp(.12), 0},
		{"Ctrl still held during inertia", []ui.ScrollEvent{{DX: 40, DY: -24, Precise: true, Mods: ui.Ctrl, Phase: ui.ScrollBegan}, {Phase: ui.ScrollEnded, Precise: true, Mods: ui.Ctrl}, {DX: 20, DY: -6, Precise: true, Momentum: true, Mods: ui.Ctrl}}, 0, math.Exp(.15), 0},
		{"Ctrl horizontal", []ui.ScrollEvent{{DX: 24, Precise: true, Mods: ui.Ctrl}}, 0, 1, 0},
		{"phase-less handoff after idle", []ui.ScrollEvent{{DX: 1, DY: -10, Precise: true}, {DX: 20, DY: 1, Precise: true}, {}, {DX: 30, DY: 1, Precise: true}}, 21, 1, 0},
		{"Shift wheel DX and DY", []ui.ScrollEvent{{DX: -40, Mods: ui.Shift}, {DY: 50, Mods: ui.Shift}}, 10, 1, 0},
		{"wheel each notch", []ui.ScrollEvent{{DY: -40}, {DX: 50}, {DY: 120}}, 130, 1, 0},
		{"Ctrl wheel up", []ui.ScrollEvent{{DY: -40, Mods: ui.Ctrl}}, 0, 1.12, 0},
		{"Command wheel down", []ui.ScrollEvent{{DY: 120, Mods: ui.Super}}, 0, 1 / 1.12, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pan, zoom, anchor := 0., 1., 0.
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				TrajectoryTimeline(TrajectoryTimelineOpt{Resize: func(float64) {}, Pan: func(dx float64) { pan += dx }, Zoom: func(x, f float64) { anchor = x; zoom *= f }, Read: func(func(TrajectoryAxisBlock), func(TrajectoryAxisMark)) (float64, float64, bool) { return 0, 0, false }})
			}, 390, 100)
			defer tt.Close()
			for _, e := range tc.events {
				if e == (ui.ScrollEvent{}) {
					tt.Advance(160 * time.Millisecond)
					continue
				}
				tt.SendScroll(ui.Point{X: 35, Y: 25}, e)
			}
			if pan != tc.pan || math.Abs(zoom-tc.zoom) > 1e-9 || anchor != tc.anchor {
				t.Fatalf("pan=%g zoom=%g anchor=%g; want %g %g %g", pan, zoom, anchor, tc.pan, tc.zoom, tc.anchor)
			}
		})
	}
}

func TestTrajectoryTimelineRasterPan(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			var offset float64
			var axis ui.Element
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				axis = TrajectoryTimeline(TrajectoryTimelineOpt{Resize: func(float64) {}, Offset: func() float64 { return offset }, Read: func(block func(TrajectoryAxisBlock), mark func(TrajectoryAxisMark)) (float64, float64, bool) {
					for _, x := range []float64{91.35, 97.1, 111.65} {
						w := 3.2
						if x > 110 {
							w = .21
						}
						block(TrajectoryAxisBlock{X: x, Right: x + w, Split: x, Kind: "User"})
					}
					mark(TrajectoryAxisMark{X: 145.45, Right: 265, Label: "#42", Turn: true})
					mark(TrajectoryAxisMark{X: 195.73, Right: 265, Label: "1:25"})
					return 0, 0, false
				}})
			}, 330, 100)
			defer tt.Close()
			tt.SetScale(scale)
			collect := func() ([]int, int) {
				img := tt.Image()
				widths := []int{}
				start, last := -1, -1
				for x := int(120 * scale); x < int(215*scale); x++ {
					c := img.RGBAAt(x, int(15*scale))
					blue := int(c.B)-int(c.R) > 100
					if blue && start < 0 {
						start = x
					}
					if !blue && start >= 0 {
						if last >= 0 {
							widths = append(widths, start-last)
						}
						widths = append(widths, x-start)
						last, start = x, -1
					}
				}
				linePixels := 0
				for x := int(180 * scale); x < int(220*scale); x++ {
					if img.RGBAAt(x, int(8*scale)) != img.RGBAAt(int(223*scale), int(8*scale)) {
						linePixels++
					}
				}
				return widths, linePixels
			}
			markInk := func() []color.RGBA {
				img := tt.Image()
				shift := int(math.Round(offset * float64(scale)))
				pixels := make([]color.RGBA, 0)
				for y := int(5 * scale); y < int(77*scale); y++ {
					for x := int(190 * scale); x < int(308*scale); x++ {
						pixels = append(pixels, img.RGBAAt(x-shift, y))
					}
				}
				return pixels
			}
			marks := markInk()
			want, line := collect()
			var changed int
			for i := 1; i <= 32; i++ {
				offset = .37 * float64(i)
				axis.Repaint()
				tt.Frame()
				got, v := collect()
				if !slices.Equal(got, want) || v != line || !slices.Equal(markInk(), marks) {
					changed++
				}
			}
			if len(want) != 5 || changed != 0 {
				t.Fatalf("want three visible blocks; base=%v, divider=%d, changed on %d/32 frames", want, line, changed)
			}
		})
	}
}

func TestTrajectoryRequestCenter(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 2, 3} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				for i := range 3 {
					opt := TrajectoryStepOpt{Text: func() string { return "Step" }, TurnStart: i == 2}
					if i > 0 {
						opt.Request = &TrajectoryRequestMark{Label: fmt.Sprint(i), Failed: true, Select: func() {}}
					}
					TrajectoryStep(func() float32 { return 390 }, opt)
				}
			}, 390, 110)
			defer tt.Close()
			tt.SetScale(scale)
			img := tt.Image()
			for i := 1; i <= 2; i++ {
				px := int(16 * scale)
				y := int(float32(i*36) * scale)
				dx := int(8 * scale)
				lineMin, lineMax, dotMin, dotMax := -1, -1, -1, -1
				for yy := y - dx; yy <= y+dx; yy++ {
					if img.RGBAAt(int(55*scale), yy) != img.RGBAAt(int(55*scale), y-dx) {
						if lineMin < 0 {
							lineMin = yy
						}
						lineMax = yy
					}
					c := img.RGBAAt(px, yy)
					if int(c.R)-int(c.G) > 100 {
						if dotMin < 0 {
							dotMin = yy
						}
						dotMax = yy
					}
				}
				if lineMin < 0 || dotMin < 0 || math.Abs(float64(lineMin+lineMax-dotMin-dotMax)) > 1 {
					t.Errorf("row %d: divider [%d,%d], center of dot [%d,%d]", i, lineMin, lineMax, dotMin, dotMax)
				}
			}
		})
	}
}

func TestTrajectoryRangeClose(t *testing.T) {
	for _, tc := range []struct {
		name        string
		left, right float64
		center      float32
		touch       bool
	}{
		{"narrow", 100, 107, 179, false}, {"normal", 100, 160, 232, false}, {"left", 0, 7, 79, false}, {"right", 246, 259, 286, false}, {"touch", 100, 107, 189, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			var axis ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				axis = TrajectoryTimeline(TrajectoryTimelineOpt{Resize: func(float64) {}, Read: func(func(TrajectoryAxisBlock), func(TrajectoryAxisMark)) (float64, float64, bool) {
					return tc.left, tc.right, open
				}, Pick: func(float64, int, string) bool { return false }, ClearRange: func() bool { open = false; axis.Repaint(); return true }, Tip: func(float64, int, string) string { return "" }})
			}, 320, 100)
			defer tt.Close()
			tt.SetScale(2)
			tt.Frame()
			img := tt.Image()
			x := int(tc.center * 2)
			// × must change ink in the center of the colored face.
			if img.RGBAAt(x, 28) == img.RGBAAt(x-15, 28) {
				t.Fatal("missing close glyph", tc.name)
			}
			if folder := os.Getenv("OV_NATIVE_TRAJ_SHOTS"); folder != "" {
				f, err := os.Create(folder + "/range-close-" + tc.name + ".png")
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, img); err != nil {
					t.Fatal(err)
				}
				f.Close()
			}
			edge := float32(11)
			if tc.touch {
				edge = 21
			}
			if !tc.touch {
				point := ui.Point{X: tc.center, Y: 14}
				tt.MoveTo(point)
				hover := tt.Image().RGBAAt(x-14, 28)
				tt.Press(point, 0)
				pressed := tt.Image().RGBAAt(x-14, 28)
				tt.Release(ui.Point{X: tc.center, Y: 72})
				if hover == img.RGBAAt(x-14, 28) || pressed == hover || !open {
					t.Fatal("close face must respond to hover and press without clearing on release outside")
				}
			}
			point := ui.Point{X: tc.center + edge, Y: 14}
			if tc.touch {
				tt.FingerDown(point)
				tt.FingerUp(point)
			} else {
				tt.ClickAt(point)
			}
			if open {
				t.Fatal("visible close button did not clear the range")
			}
		})
	}
}

func TestTrajectoryToolbarSearchFit(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []struct{ language, back, search string }{{"en", "Back to conversation", "Search steps"}, {"zh", "返回对话", "搜索步骤"}} {
		for _, width := range []float32{240, 480, 560, 650, 760, 1000} {
			t.Run(fmt.Sprintf("%s/%.0f", locale.language, width), func(t *testing.T) {
				tt := ui.NewTester(func() {
					ApplyTheme(OneLight())
					TrajectoryToolbar(TrajectoryToolbarOpt{
						Back: locale.back, Search: locale.search, SearchQuery: ui.NewSignal(""), SearchCount: func() string { return "" },
						Toggles: [3]string{"Turn", "Reasoning", "Tool"}, MeasureLabel: "Block length", Measure: func() string { return "Duration" }, SetMeasure: func(string) {}, Checked: func(i int) bool { return false }, OnToggle: func(int) {}, OnBack: func() {},
					})
				}, width, 32)
				defer tt.Close()
				tt.SetScale(2)
				tt.Frame()
				field := func() ui.Rect {
					for _, node := range tt.AccessAll() {
						if node.Role == ui.RoleTextField && node.Placeholder == locale.search {
							return node.Bounds
						}
					}
					return ui.Rect{}
				}
				box := field()
				if width == 240 {
					if box.W != 0 {
						t.Fatalf("narrow toolbar showed a clipped field: %v", box)
					}
					if err := tt.Click(locale.search); err != nil {
						t.Fatal(err)
					}
					if box = field(); box.W < 140 {
						t.Fatalf("search did not open on a dedicated row: %v", box)
					}
					return
				}
				if folder := os.Getenv("OV_NATIVE_TRAJ_SEARCH_SHOTS"); folder != "" {
					f, err := os.Create(fmt.Sprintf("%s/search-%s-%.0f.png", folder, locale.language, width))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, tt.Image())
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
				if box.W < 145 || box.W > 260 || box.X+box.W != width-4 {
					t.Fatalf("%.0fpt toolbar search must fit the placeholder and align to the right: %v", width, box)
				}
			})
		}
	}
}

func TestTrajectoryTimelineHighlight(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			theme := OneLight()
			for _, selected := range []bool{false, true} {
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					TrajectoryTimeline(TrajectoryTimelineOpt{Resize: func(float64) {}, Read: func(draw func(TrajectoryAxisBlock), _ func(TrajectoryAxisMark)) (float64, float64, bool) {
						draw(TrajectoryAxisBlock{X: 8, Right: 11, Lane: 1, Kind: "Assistant", Selected: selected, Hovered: !selected, Dimmed: selected})
						draw(TrajectoryAxisBlock{X: 11, Right: 34, Lane: 1, Kind: "Tool", Hovered: selected})
						return 0, 0, false
					}})
				}, 120, 80)
				tt.SetScale(scale)
				img := tt.Image()
				tt.Close()
				px := func(v float32) int { return int(math.Round(float64(v * scale))) }
				left, top := px(64), px(28)
				w, h := px(3), px(10)
				gap, ring := px(1), px(1)
				if selected {
					ring = px(2)
				}
				bg := img.RGBAAt(2, top)
				for _, side := range [][4]int{{left, top + h/2, -1, 0}, {left + w - 1, top + h/2, 1, 0}, {left + w/2, top, 0, -1}, {left + w/2, top + h - 1, 0, 1}} {
					for i := 1; i <= gap+ring; i++ {
						c := img.RGBAAt(side[0]+i*side[2], side[1]+i*side[3])
						if (i <= gap) != (c == bg) {
							t.Fatalf("selected=%v side=%v at %d: pixel %v, canvas %v", selected, side, i, c, bg)
						}
					}
				}
				if selected {
					accent := img.RGBAAt(left+w/2, top-gap-1)
					if got := img.RGBAAt(left+w+gap, top+h/2); got != accent {
						t.Fatalf("neighbor covered selected ring: %v != %v", got, accent)
					}
				}
			}
		})
	}
}

func TestTrajectoryTimelineLongTip(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, summary string
		dark          bool
	}{
		{"english-light", strings.Repeat("An answer describing a detailed trajectory. ", 6), false},
		{"chinese-dark", strings.Repeat("这是一个很长的步骤摘要，包含很多需要省略的轨迹内容。", 5), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", tc.dark)
			summary := "Short summary"
			if tc.dark {
				summary = "步骤摘要"
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				TrajectoryTimeline(TrajectoryTimelineOpt{Resize: func(float64) {}, Read: func(draw func(TrajectoryAxisBlock), _ func(TrajectoryAxisMark)) (float64, float64, bool) {
					draw(TrajectoryAxisBlock{X: 40, Right: 80, Lane: 1, Kind: "Assistant"})
					return 0, 0, false
				}, Tip: func(float64, int, string) string { return summary + "\n12:30:20  800ms\nAdded tokens: 1,234" }})
			}, 620, 100)
			defer tt.Close()
			tt.SetScale(2)
			hover := func() { tt.MoveTo(ui.Point{X: 104, Y: 32}); tt.Advance(600 * time.Millisecond) }
			hover()
			short := tt.Image()
			tt.MoveTo(ui.Point{X: 1, Y: 92})
			summary = tc.summary
			hover()
			long := tt.Image()
			if dir := os.Getenv("OV_NATIVE_TRAJ_D6_SHOTS"); dir != "" {
				f, err := os.Create(dir + "/trajectory-long-tip-" + tc.name + ".png")
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if err := png.Encode(f, long); err != nil {
					t.Fatal(err)
				}
			}
			for y := 122; y < 160; y++ {
				for x := 228; x < 478; x++ {
					if short.RGBAAt(x, y) != long.RGBAAt(x, y) {
						t.Fatalf("long tooltip changed the last line or bottom edge at (%d,%d)", x, y)
					}
				}
			}
		})
	}
}

func TestTrajectoryParallelTracks(t *testing.T) {
	for _, scale := range []float64{1, 1.5, 2} {
		for _, tracks := range []int{2, 3} {
			var last, lowest, tallest float64
			lowest = 1e6
			for i := range tracks {
				y, h := trajectoryTrackBounds(i, tracks, scale)
				if i > 0 && y-last != math.Round(scale) {
					t.Fatal("track gap", scale, tracks, y, last)
				}
				last, lowest, tallest = y+h, min(lowest, h), max(tallest, h)
			}
			if last != math.Round(10*scale) || tallest-lowest > 1 {
				t.Fatal("track height", scale, tracks, last, lowest, tallest)
			}
		}
	}
	blocks := []TrajectoryAxisBlock{
		{Key: "long", X: 10, Right: 70, Duration: 5000, Tracks: 3},
		{Key: "short", X: 10, Right: 35, Duration: 2000, Tracks: 3},
		{Key: "second", X: 10, Right: 70, Duration: 5000, Track: 1, Tracks: 3},
		{Key: "third", X: 10, Right: 70, Duration: 5000, Track: 2, Tracks: 3},
	}
	for _, tc := range []struct {
		x, y float64
		want string
	}{{11, -1, "short"}, {36, 1, "long"}, {11, 4, "second"}, {11, 11, "third"}, {8, 0, ""}} {
		if got := trajectoryToolAt(blocks, tc.x, tc.y, 1); got != tc.want {
			t.Fatalf("hit %g,%g = %s want %s", tc.x, tc.y, got, tc.want)
		}
	}
	blocks[0].Selected = true
	if got := trajectoryToolAt(blocks, 11, 1, 1); got != "long" {
		t.Fatal("selected long block did not come to front", got)
	}
	for _, tc := range []struct {
		name        string
		dark, touch bool
		width       float32
	}{{"desktop-light", false, false, 480}, {"desktop-dark", true, false, 480}, {"phone-light", false, true, 390}, {"phone-dark", true, true, 390}} {
		t.Run(tc.name, func(t *testing.T) {
			th, _ := BuildTheme("workbench", "one", tc.dark, ThemeOptions{Touch: tc.touch})
			var clicked string
			tt := ui.NewTester(func() {
				ApplyTheme(th)
				for i, n := range []int{2, 3, 5, 5} {
					TrajectoryTimeline(TrajectoryTimelineOpt{Labels: [3]string{"Input", "Model", "Tool"}, Resize: func(float64) {}, Pick: func(_ float64, _ int, key string) bool { clicked = key; return key != "" }, Read: func(draw func(TrajectoryAxisBlock), _ func(TrajectoryAxisMark)) (float64, float64, bool) {
						draw(TrajectoryAxisBlock{X: 0, Right: 28, Lane: 1, Kind: "Assistant"})
						for a := range n {
							draw(TrajectoryAxisBlock{Key: fmt.Sprint(a), Kind: "Tool", Lane: 2, X: 30 + float64(a*4), Right: 155 - float64(a*22), Track: a % 3, Tracks: min(n, 3), Duration: int64(5000 - a*1000), Selected: i == 3 && a == 0})
						}
						return 0, 0, false
					}})
				}
			}, tc.width, 320)
			defer tt.Close()
			tt.SetScale(2)
			if folder := os.Getenv("OV_NATIVE_TRAJ_D6_SHOTS"); folder != "" {
				f, err := os.Create(folder + "/d6-parallel-" + tc.name + ".png")
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if err := png.Encode(f, tt.Image()); err != nil {
					t.Fatal(err)
				}
			}
			p := ui.Point{X: 125, Y: 80*2 + 45}
			if tc.touch {
				tt.FingerDown(p)
				tt.FingerUp(p)
			} else {
				tt.ClickAt(p)
			}
			if clicked != "3" {
				t.Fatalf("top layer got %q", clicked)
			}
		})
	}
}

// TestTrajectoryLabelCenter 量大写字母像素与整个道的中线。
func TestTrajectoryLabelCenter(t *testing.T) {
	for _, touch := range []bool{false, true} {
		for _, scale := range []float32{1, 2} {
			t.Run(fmt.Sprintf("touch=%v/scale=%g", touch, scale), func(t *testing.T) {
				th, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
				tt := ui.NewTester(func() {
					ApplyTheme(th)
					TrajectoryTimeline(TrajectoryTimelineOpt{Labels: [3]string{"Input", "Model", "Tool"}, Resize: func(float64) {}, Read: func(draw func(TrajectoryAxisBlock), _ func(TrajectoryAxisMark)) (float64, float64, bool) {
						for lane, kind := range []TrajectoryKind{"User", "Assistant", "Tool"} {
							draw(TrajectoryAxisBlock{X: 2, Right: 12, Lane: lane, Kind: kind})
						}
						return 0, 0, false
					}})
				}, 190, 90)
				defer tt.Close()
				tt.SetScale(scale)
				img := tt.Image()
				for lane, tail := range []string{"nput", "odel", "ool"} {
					f := ui.Font{Family: th.Typography.Font, Size: th.Typography.CaptionSize}
					var w float32
					for _, g := range ui.Shape(tail, f) {
						w += g.Advance
					}
					right := int((trajectoryAxisLabelWidth - th.Space(2) - w) * scale)
					top := int((th.Space(3) + float32(lane)*th.Space(4)) * scale)
					lo, hi := -1, -1
					for y := top - int(3*scale); y < top+int(13*scale); y++ {
						for x := right - int(6*scale); x < right; x++ {
							pix := img.RGBAAt(x, y)
							if pix.R < 215 && pix.G < 215 && pix.B < 215 {
								if lo < 0 {
									lo = y
								}
								hi = y
								break
							}
						}
					}
					delta := (float64(lo+hi+1)/2 - float64(top) - 5*float64(scale)) / float64(scale)
					t.Logf("lane %d: capital pixel center offset %.2fpt", lane, delta)
					if lo < 0 || math.Abs(delta) > 0.5 {
						t.Errorf("lane %d offset %.2fpt", lane, delta)
					}
				}
			})
		}
	}
}
