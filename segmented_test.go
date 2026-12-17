package kit

import (
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestSegmented 验证分段控件的点击、方向键、禁用、高度、选中段浅底、段间留白和键盘焦点底色。
func TestSegmented(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动公开组件。
	labels := []string{"System", "Light", "Dark"}
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"click-chooses-segment", func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Segmented(selected, labels) }, 300, 80)
			tt.Click("Dark")
			if selected.Peek() != 2 {
				t.Fatalf("selected=%d", selected.Peek())
			}
		}},
		{"arrow-keys-move-choice", func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Segmented(selected, labels).Label("Appearance") }, 300, 80)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyRight)
			if selected.Peek() != 2 {
				t.Fatalf("after Right Right selected=%d", selected.Peek())
			}
			tt.Key(0, ui.KeyLeft)
			if selected.Peek() != 1 {
				t.Fatalf("after Left selected=%d", selected.Peek())
			}
		}},
		{"disabled-ignores-click", func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Segmented(selected, labels).Disabled(true) }, 300, 80)
			tt.Click("Light")
			if selected.Peek() != 0 {
				t.Fatalf("disabled segmented chose %d", selected.Peek())
			}
		}},
		{"height-and-selected-tint", func(t *testing.T) {
			theme := OneLight()
			selected := ui.NewSignal(1)
			var boundsElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Row().Style(s.Padding(theme.Space(4))).Children(func() { boundsElement = Segmented(selected, labels) })
			}, 300, 80)
			tt.Frame()
			bounds := boundsElement.Bounds()
			if bounds.H != 28 {
				t.Fatalf("height %v", bounds.H)
			}
			// Find 返回按标签命名的段本身；段左内边距 8，边缘内 4 处只有段底色：选中段是强调色浅底，其余是透明（露出窗口底色）。
			tint := theme.Colors.AccentSubtle.Over(theme.Colors.Canvas)
			for i, want := range []s.Color{theme.Colors.Canvas, tint, theme.Colors.Canvas} {
				segment, _ := tt.Find(labels[i])
				if !pixelNear(tt, segment.X+4, segment.Y+segment.H/2, want, 2) {

					t.Fatalf("segment %d background %v want %v", i, tt.Image().RGBAAt(int(segment.X+4), int(segment.Y+segment.H/2)), want)
				}
			}
		}},
		{"rounded-buttons-without-a-track", func(t *testing.T) {
			theme := OneLight()
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Row().Style(s.Padding(theme.Space(4))).Children(func() { Segmented(selected, labels) })
			}, 300, 80)
			first, _ := tt.Find("System")
			second, _ := tt.Find("Light")
			if gap := second.X - first.X - first.W; gap != theme.Space(1) {
				t.Fatalf("segment gap = %v", gap)
			}
			midY := first.Y + first.H/2
			if !pixelNear(tt, first.X, first.Y, theme.Colors.Canvas, 2) ||
				!pixelNear(tt, first.X+first.W+2, midY, theme.Colors.Canvas, 2) ||
				!pixelNear(tt, first.X+first.W/2, first.Y, theme.Colors.AccentSubtle.Over(theme.Colors.Canvas), 2) {
				t.Fatal("selected segment should have rounded corners with no track border or dividers")
			}
		}},
		{"keyboard-focus-uses-tinted-hover-fill", func(t *testing.T) {
			theme := OneLight()
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Row().Style(s.Padding(theme.Space(4))).Children(func() { Segmented(selected, labels).Label("Appearance") })
			}, 300, 80)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyRight)
			bounds, _ := tt.Find("Light")
			wanted := theme.Colors.AccentSubtle.Over(theme.Colors.Hover)
			if !tt.Focused("Light") || !pixelNear(tt, bounds.X+4, bounds.Y+bounds.H/2, wanted, 2) || countColor(tt.Image(), theme.Colors.BorderFocused) != 0 {
				t.Fatal("focused segment did not use the tinted hover fill")
			}
		}},
		{"tooltip-shows-after-hover", func(t *testing.T) {
			selected := ui.NewSignal(0)
			items := []SegmentedItem{{Label: "One", Tooltip: "First section"}, {Label: "Two"}}
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); SegmentedWith(selected, items, SegmentedOpt{}) }, 300, 120)
			bounds, _ := tt.Find("One")
			tt.MoveTo(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
			tt.Advance(700 * time.Millisecond)
			if !tt.HasText("First section") {
				t.Fatalf("tooltip missing: %v", tt.Texts())
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestSegmentedWidth 验证分段控件的宽度：默认各段贴合自己的内容、靠左；FullWidth 占满容器、各段等宽；图标让段变宽。
func TestSegmentedWidth(t *testing.T) {
	// 1. 同一组文字长度不同的段，放进纵向容器，按选项和图标分别测量轨道与各段。
	theme := OneLight()
	labels := []string{"local", "sandbox-long"}
	tests := []struct {
		name  string
		opt   SegmentedOpt
		icon  bool
		check func(t *testing.T, track, first, second ui.Rect)
	}{
		{"auto-width-hugs-each-label", SegmentedOpt{}, false, func(t *testing.T, track, first, second ui.Rect) {
			if track.W > 300 || first.W >= second.W {
				t.Fatalf("track=%v first=%v second=%v: not hugging content", track, first, second)
			}
			if track.X != 16 {
				t.Fatalf("track %v not on the left content line", track)
			}
		}},
		{"full-width-fills-container-with-equal-segments", SegmentedOpt{FullWidth: true}, false, func(t *testing.T, track, first, second ui.Rect) {
			if track.W < 440 || abs(int(first.W-second.W)) > 1 {
				t.Fatalf("track=%v first=%v second=%v: not full width with equal segments", track, first, second)
			}
			// 文字居中在各自的一半里。
			inner := track.W - 2
			if abs(int(first.X+first.W/2-(track.X+1+inner/4))) > 1 || abs(int(second.X+second.W/2-(track.X+1+inner*3/4))) > 1 {
				t.Fatalf("track=%v first=%v second=%v: segments are not centered", track, first, second)
			}
		}},
		{"icon-widens-segment", SegmentedOpt{}, true, func(t *testing.T, track, first, second ui.Rect) {
			// 图标 12 加图标与文字的间隙 4；这里只比较第一段，它比不带图标时多出 16。
			plain := hugWidth(theme, labels[0], false)
			if got := first.W - plain; got != IconSizeSmall+theme.Space(1) {
				t.Fatalf("icon segment is %v wide, plain %v", first.W, plain)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			var trackElement ui.Element
			items := []SegmentedItem{{Label: labels[0]}, {Label: labels[1]}}
			if test.icon {
				items[0].Icon = IconFolder
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.Space(4))).Children(func() {
					trackElement = SegmentedWith(selected, items, test.opt).Style(s.AlignSelf(s.Start))
				})
			}, 480, 200)
			tt.Frame()
			track := trackElement.Bounds()
			first, _ := tt.Find(labels[0])
			second, _ := tt.Find(labels[1])
			test.check(t, track, first, second)
		})
	}
}

// hugWidth 返回只有一段的分段控件里这一段贴合内容的宽度。
func hugWidth(theme Theme, label string, icon bool) float32 {
	item := SegmentedItem{Label: label}
	if icon {
		item.Icon = IconFolder
	}
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ApplyTheme(theme)

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.Space(4))).Children(func() {
			SegmentedWith(selected, []SegmentedItem{item}, SegmentedOpt{}).Style(s.AlignSelf(s.Start))
		})
	}, 480, 200)
	tt.Frame()
	bounds, _ := tt.Find(label)
	return bounds.W
}

// TestTouchSegmentTrack 验证分段底槽贯穿整行，滑块位于槽内。
func TestTouchSegmentTrack(t *testing.T) {
	for _, dark := range []bool{true, false} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			SegmentedWith(ui.NewSignal(0), []SegmentedItem{{Label: "Left"}, {Label: "Right"}}, SegmentedOpt{FullWidth: true}).Label("Group")
		}, 320, 100)
		g, _ := tt.Find("Group")
		l, _ := tt.Find("Left")
		if g.W != 320 || g.H != 44 || l.X != g.X || l.H != 44 || !pixelNear(tt, 300, g.Center().Y, theme.Colors.Inset, 1) || pixelNear(tt, 30, g.Center().Y, theme.Colors.Inset, 1) {
			t.Errorf("dark=%v group=%v left=%v", dark, g, l)
		}
		for y := 0; y < 44; y++ {
			if pixelNear(tt, 30, g.Y+float32(y), theme.Colors.Inset, 1) != (y < 4 || y >= 40) {
				t.Fatalf("dark=%v slider at y=%d", dark, y)
			}
		}
		tt.Close()
	}
}
