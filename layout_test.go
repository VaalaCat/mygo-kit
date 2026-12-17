package kit

import (
	"fmt"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLayouts 验证模态焦点、虚拟列表和分页锚点。
func TestLayouts(t *testing.T) {
	// 1. 对话框使用原生焦点陷阱并响应 Escape。
	t.Run("dialog-focus", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())

			Button("Open").OnClick(func() {
				open.Set(true)
			})
			Dialog(open, "Confirm", func() { Button("Accept").AutoFocus(); Button("Cancel") })
		}, 600, 400)
		tt.Click("Open")
		if !tt.HasText("Accept") {
			t.Fatal("dialog missing")
		}
		tt.Key(0, ui.KeyEscape)
		if open.Peek() {
			t.Fatal("Escape did not close")
		}
	})
	// 2. 变高列表插入历史后保持可见项位置。
	t.Run("list-anchor", func(t *testing.T) {
		items := make([]int, 100)
		for i := range items {
			items[i] = i + 100
		}

		rows := ui.NewSignalFunc(items, nil)
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			List(rows, func(i int) int { return i }, func(i int, _ ui.ListRow) {

				ui.Textf("row-%d", i).Style(s.Height(float32(24 + i%3*8)))
			}).FollowEnd().Style(s.Width(s.Fill), s.Height(s.Fill))
		}, 400, 300)
		tt.Scroll(ui.Point{X: 100, Y: 100}, 0, -180)
		anchor := ""
		var before ui.Rect
		for _, label := range tt.Texts() {
			if r, ok := tt.Find(label); ok && r.Y >= 0 && r.Y+r.H < 300 {
				anchor, before = label, r
				break
			}
		}
		if anchor == "" {
			t.Fatal("anchor missing")
		}
		history := make([]int, 50)
		for i := range history {
			history[i] = i + 50
		}
		rows.Set(append(history, items...))
		tt.Frame()
		after, ok := tt.Find(anchor)
		if !ok || math.Abs(float64(after.Y-before.Y)) > .1 {
			t.Fatalf("anchor moved %v => %v", before, after)
		}
	})
}

// TestTooltipDelay 验证不同锚点均等待 600ms，不继承上一提示的热启动。
func TestTooltipDelay(t *testing.T) {
	// 1. 第一个提示等待完整延迟。
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		ui.Row().Style(s.Padding(40), s.Gap(8)).Children(func() {
			a := Button("First")
			Tooltip(a, "First hint")
			b := Button("Second")
			Tooltip(b, "Second hint")
		})
	}, 400, 200)
	tt.Key(0, ui.KeyTab)
	if tt.HasText("First hint") {
		t.Fatal("Tab showed a tooltip")
	}
	a, _ := tt.Find("First")
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	// MoveTo 和 Advance 分别提交一帧，合计推进 32ms。
	tt.Advance((599 - 32) * time.Millisecond)
	if tt.HasText("First hint") {
		t.Fatal("early first tooltip")
	}
	tt.Advance(2 * time.Millisecond)
	if !tt.HasText("First hint") {
		t.Fatal("first tooltip missing")
	}
	// 2. 第二个锚点独立计时。
	b, _ := tt.Find("Second")
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Second hint") {
		t.Fatal("warm tooltip shown early")
	}
	tt.Advance(401 * time.Millisecond)
	if !tt.HasText("Second hint") {
		t.Fatal("second tooltip missing")
	}
}

// TestTooltipWindowBounds 检查靠窗口边缘的提示仍然完整显示在窗口内。
func TestTooltipWindowBounds(t *testing.T) {
	const width, height = 220, 170
	const hint = "Full name of the truncated conversation"
	for _, tc := range []struct {
		name           string
		justify, align s.Alignment
	}{
		{"top left", s.Start, s.Start},
		{"bottom right", s.End, s.End},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(tc.justify), s.Align(tc.align)).Children(func() {
					Tooltip(Button("Row"), hint)
				})
			}, width, height)
			row, _ := tt.Find("Row")
			tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
			tt.Advance(700 * time.Millisecond)
			bounds, ok := tt.Find(hint)
			margin := theme.Space(1)
			if !ok || bounds.X < margin || bounds.Y < margin || bounds.X+bounds.W > width-margin || bounds.Y+bounds.H > height-margin {
				t.Fatalf("tooltip text outside window: %+v, found=%v", bounds, ok)
			}
		})
	}
}

// TestPhysicalDividerPixels 验证不同缩放下共享分隔线连续、整像素且没有双线。
func TestPhysicalDividerPixels(t *testing.T) {
	// 1. 使用高对比试验色隔离线条，正文区域无额外边框。
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			theme := OneLight()
			theme.Colors.Panel = s.RGB(255, 255, 255)
			theme.Colors.Canvas = s.RGB(255, 255, 255)
			theme.Colors.Border = s.RGB(0, 0, 0)
			theme.Colors.BorderVariant = theme.Colors.Border
			width := float32(80)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0)).Children(func() {
					Header("", nil)
					Divider(DividerHorizontal)
					Split(ui.NewSignal(width), func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) }, func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) }).Style(s.Grow(1))
				})
			}, 240, 180)
			tt.SetScale(scale)
			img := tt.Image()
			black := color.RGBA{0, 0, 0, 255}
			white := color.RGBA{255, 255, 255, 255}
			want := int(math.Round(float64(scale)))
			// 2. 水平和垂直截面只有一段实色边线，无透明或灰色过渡像素。
			for _, axis := range []string{"horizontal", "vertical"} {
				count := 0
				segments := 0
				inside := false
				limit := img.Bounds().Dx()
				if axis == "horizontal" {
					limit = int(60 * scale)
				}
				for i := 0; i < limit; i++ {
					var pixel color.RGBA
					if axis == "horizontal" {

						pixel = img.RGBAAt(int(180*scale), i)
					} else {
						pixel = img.RGBAAt(i, int(100*scale))
					}
					if pixel == black {
						count++
						if !inside {
							segments++
						}
						inside = true
					} else {
						inside = false
						if pixel != white {
							t.Fatalf("%s scale %v blurred pixel %v at %d", axis, scale, pixel, i)
						}
					}
				}
				if count != want || segments != 1 {
					t.Fatalf("%s scale=%v pixels=%d segments=%d want pixels=%d", axis, scale, count, segments, want)
				}
			}
			if dir := os.Getenv("KIT_CAPTURE_DIR"); dir != "" {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				file, err := os.Create(filepath.Join(dir, fmt.Sprintf("dividers-%g.png", scale)))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(file, img); err != nil {
					t.Fatal(err)
				}
				file.Close()
			}
		})
	}
}

// TestHeader 验证标题栏的高度和左内边距，对话区可用 16 对齐消息列。
func TestHeader(t *testing.T) {
	// 1. 默认 12，HeaderOpt 可改成 16；高度始终是标题栏档 36。
	tests := []struct {
		name  string
		opt   *HeaderOpt
		wantX float32
	}{
		{"default-inset-12", nil, 12},
		{"sidebar-inset-12", &HeaderOpt{Inset: 12}, 12},
		{"conversation-inset-16", &HeaderOpt{Inset: 16}, 16},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var boundsElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				if test.opt == nil {
					boundsElement = Header("Title", nil)
					return
				}
				boundsElement = HeaderWith("Title", *test.opt, nil)
			}, 300, 100)
			tt.Frame()
			bounds := boundsElement.Bounds()
			title, ok := tt.Find("Title")
			if !ok || title.X != test.wantX || bounds.H != 36 {
				t.Fatalf("title=%v ok=%v header=%v", title, ok, bounds)
			}
		})
	}
}

// TestHeaderLeading 验证自定义左侧内容：替换标题文字，仍从 Inset 起、36 高、右侧操作保留。
func TestHeaderLeading(t *testing.T) {
	// 1. 有 Leading 时标题文字不显示；没有时显示标题。
	tests := []struct {
		name      string
		leading   func()
		wantTitle bool
		wantX     float32
		wantText  string
	}{
		{"title-when-no-leading", nil, true, 16, "Title"},
		{"leading-replaces-title", func() { ui.Text("Leading") }, false, 16, "Leading"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var boundsElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				opt := HeaderOpt{Inset: 16}
				if test.leading != nil {
					opt.Leading = func() { test.leading() }
				}
				boundsElement = HeaderWith("Title", opt, func() { ui.Text("Action") })
			}, 300, 100)
			tt.Frame()
			bounds := boundsElement.Bounds()
			text, ok := tt.Find(test.wantText)
			if !ok || text.X != test.wantX || bounds.H != 36 || tt.HasText("Title") != test.wantTitle || !tt.HasText("Action") {
				t.Fatalf("text=%v ok=%v header=%v texts=%v", text, ok, bounds, tt.Texts())
			}
		})
	}
}

// TestFrameHeaderCopy 验证内容框的复制按钮：复制按钮是 18 见方的纯图标按钮，复制后 2 秒内显示「已复制」，随后恢复，语言跟随窗口；禁用时不复制。
func TestFrameHeaderCopy(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动共用内容框的标题行。
	tests := []struct {
		name string
		run  func(*testing.T, *ui.Tester)
	}{
		{"copy-button-is-icon-only-18-square", func(t *testing.T, tt *ui.Tester) {
			button, ok := tt.Find("Copy JSON")
			if !ok || button.W != 18 || button.H != 18 {
				t.Fatalf("button %v ok=%v texts=%v", button, ok, tt.Texts())
			}
			// 悬停停留后提示出现，文字就是复制标签；按钮本身不再显示文字。
			tt.MoveTo(ui.Point{X: button.X + button.W/2, Y: button.Y + button.H/2})
			tt.Advance(700 * time.Millisecond)
			shown := 0
			for _, text := range tt.Texts() {
				if text == "Copy JSON" {
					shown++
				}
			}
			if shown != 2 {
				t.Fatalf("want accessible label plus tooltip, texts=%v", tt.Texts())
			}
		}},
		{"copied-feedback-lasts-two-seconds", func(t *testing.T, tt *ui.Tester) {
			tt.Click("Copy JSON")
			if tt.Clipboard() != "null" || !tt.HasText("Copied") || tt.HasText("Copy JSON") {
				t.Fatalf("after click: clipboard=%q texts=%v", tt.Clipboard(), tt.Texts())
			}
			// 指针一直停在按钮上，悬停提示的帧不能吞掉到期唤醒。
			tt.Advance(1900 * time.Millisecond)
			if !tt.HasText("Copied") {
				t.Fatal("feedback ended before 2 seconds")
			}
			tt.Advance(200 * time.Millisecond)
			if tt.HasText("Copied") || !tt.HasText("Copy JSON") {
				t.Fatalf("feedback did not end: %v", tt.Texts())
			}
		}},
		{"copied-follows-locale", func(t *testing.T, tt *ui.Tester) {
			tt.SetLocale("zh-Hans")
			tt.Click("Copy JSON")
			if !tt.HasText("已复制") {
				t.Fatal(tt.Texts())
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ANSIOutput("null", ANSIOutputOpt{CopyLabel: "Copy JSON"}).Style(s.Width(s.Fill), s.Height(s.Fill))
			}, 400, 240)
			test.run(t, tt)
		})
	}
}

// TestEmptyState 检查空状态在区域中央：标题和说明水平居中，带主操作时按钮也居中在文字下方，点击触发 OnAction。
func TestEmptyState(t *testing.T) {
	// 1. 无操作、有操作两种用例，区域宽 400。
	tests := []struct {
		name   string
		action bool
	}{
		{"text-only", false},
		{"with-action", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clicked := false
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					opt := EmptyStateOpt{}
					if test.action {
						opt = EmptyStateOpt{ActionLabel: "Add provider", OnAction: func() { clicked = true }}
					}
					EmptyStateWith("Nothing here", "Detail", opt)
				})
			}, 400, 300)
			tt.Frame()
			title, ok := tt.Find("Nothing here")
			detail, okDetail := tt.Find("Detail")
			if !ok || !okDetail {
				t.Fatalf("title=%v detail=%v", title, detail)
			}
			centered := func(r ui.Rect) bool { return abs(int(r.X+r.W/2-200)) <= 1 }
			if !centered(title) || !centered(detail) || detail.Y < title.Y+title.H || title.Y < 60 {
				t.Fatalf("not centered: title=%v detail=%v", title, detail)
			}
			if !test.action {
				return
			}
			button, ok := tt.Find("Add provider")
			if !ok || button.Y < detail.Y+detail.H || !centered(button) {
				t.Fatalf("action misplaced: %v detail=%v", button, detail)
			}
			tt.ClickAt(ui.Point{X: button.X + button.W/2, Y: button.Y + button.H/2})
			if !clicked {
				t.Fatal("OnAction was not called")
			}
		})
	}
}

// TestReadingSurfaces 检查标题和正文共用独立底色、交界处不画线。
func TestReadingSurfaces(t *testing.T) {
	for _, theme := range []Theme{OneLight(), OneDark()} {
		for _, tc := range []struct {
			name   string
			draw   func() ui.Element
			header float32
		}{
			{"json", func() ui.Element { return JSONView(`{"result":true}`, JSONOpt{Title: "Result"}) }, theme.Metrics.ControlHeight},
			{"ansi", func() ui.Element {

				return ANSIOutput("done", ANSIOutputOpt{})
			}, theme.Metrics.HeaderHeight},
			{"patch", func() ui.Element {
				return PatchLines([]PatchLine{{Kind: PatchContext, Text: "keep"}}, PatchOpt{})
			}, theme.Metrics.HeaderHeight},
		} {
			t.Run(fmt.Sprintf("%s/dark=%t", tc.name, theme.Dark), func(t *testing.T) {
				// 1. 在正文页面中放置实际的阅读组件。
				tt := ui.NewTester(func() {
					ApplyTheme(theme)

					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Background(theme.Colors.Panel)).Children(func() { tc.draw().Style(s.Height(100)) })
				}, 360, 150)
				img := tt.Image()

				page, header := img.RGBAAt(0, 50), img.RGBAAt(180, 18)
				border := img.RGBAAt(180, 12)
				lighter := func(r, g, b uint8, than color.RGBA) bool { return r > than.R && g > than.G && b > than.B }
				structure := theme.Colors.Border
				ordered := lighter(page.R, page.G, page.B, border) && lighter(header.R, header.G, header.B, border) && lighter(border.R, border.G, border.B, color.RGBA{R: structure.R, G: structure.G, B: structure.B})
				if theme.Dark {
					ordered = lighter(border.R, border.G, border.B, page) && lighter(border.R, border.G, border.B, header) && lighter(structure.R, structure.G, structure.B, border)
				}
				if page == header || !ordered {
					t.Fatalf("%s: page=%v, body=%v, border=%v", tc.name, page, header, border)
				}
				// 2. 在无文字的列上检查工具栏接缝和正文的底色。
				for y := 12 + int(tc.header) - 1; y <= 12+int(tc.header)+8; y++ {
					if got := img.RGBAAt(180, y); got != header {
						t.Fatalf("y=%d: %v != %v", y, got, header)
					}
				}
			})
		}
	}
}

// TestSplitTabBarJunctions 检查分屏线、标签底线和操作区竖线在设备像素上的交点。
func TestSplitTabBarJunctions(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 2} {
		for _, dir := range []SplitDirection{SplitRow, SplitColumn} {
			for _, which := range []string{"first", "middle", "last", "clipped"} {
				t.Run(fmt.Sprintf("%g/%s/%s", scale, dir, which), func(t *testing.T) {
					theme := OneLight()
					// 用不透明测试色单独检测连接处的线宽，避免底色差异影响判定。
					theme.Colors.Border = theme.Colors.Border.Over(theme.Colors.Canvas)
					percent := float32(50)
					var barElement, tailElement, actionElement ui.Element
					var selected ui.Element
					index := map[string]int{"first": 0, "middle": 1, "last": 3, "clipped": 0}[which]
					count := 4
					if which == "clipped" {
						count = 12
					}
					// 1. 第二块真实布局一条标签栏，使用固定宽的页签和操作按钮。
					tt := ui.NewTester(func() {
						ApplyTheme(theme)
						SplitPercent(dir, ui.NewSignal(percent), func() {

							ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Colors.Canvas))
						}, func() {

							bar := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0), s.Background(theme.Colors.Canvas)).Children(func() {
								tail := TabStrip(func() ([]ui.Element, int) {
									var elements []ui.Element
									for i := range count {

										tab := Tab(TabOpt{Title: fmt.Sprint(i), Selected: i == index})
										tab.Style(s.Width(64))
										elements = append(elements, tab)
										if i == index {
											selected = tab
										}
									}
									return elements, index
								}, TabStripOpt{Actions: func() { actionElement = ui.Box().Style(s.Width(24), s.Height(24)) }})
								tailElement = tail

							})
							barElement = bar
						}).Style(s.Width(s.Fill), s.Height(s.Fill))
					}, 640, 320)
					tt.SetScale(scale)
					tt.Frame()
					tt.Frame()
					r := barElement.Bounds()
					if which == "clipped" {
						tt.Wheel(ui.Point{X: r.X + 20, Y: r.Y + 10}, 0, 24, false, 0)
						tt.Advance(time.Second)
					}
					tt.Frame()
					img := tt.Image()
					px := func(v float32) int { return int(math.Round(float64(v * scale))) }

					b, end, button := selected.Bounds(), tailElement.Bounds(), actionElement.Bounds()
					actionX := px(button.X - theme.Metrics.TabActionInset)
					x0, x1 := px(r.X), px(r.X+r.W)
					y0, y1 := px(r.Y), px(r.Y+theme.Metrics.TabBarHeight)
					left, right := px(b.X), px(b.X+b.W)
					// 2. 底线只在可见选中项下断开；栏内每根竖线恰占 1pt，裁剪处不补线。
					edgeColor := theme.Colors.Border.Over(theme.Colors.Canvas)
					border := color.RGBA{edgeColor.R, edgeColor.G, edgeColor.B, 255}
					if which == "clipped" && !(left < x0 && right > x0) {
						t.Fatalf("未滚到半截标签：%v %v", r, b)
					}
					for x := x0; x < x1; x++ {
						seam := dir == SplitRow && x < px(r.X+1)
						line := seam || (x >= actionX && x < px(button.X-theme.Metrics.TabActionInset+1))
						for i := 1; i <= count; i++ {
							edge := left + (i-index)*px(64)
							col := edge
							if i > index {
								col -= px(1)
							}
							if edge > x0 && edge <= px(end.X) && col >= x0 && col < px(end.X) && x >= col && x < col+px(1) {
								line = true
							}
						}
						for _, row := range []struct {
							y    int
							want bool
						}{{y0 + 3, line}, {y1 - 1, line || x < left || x >= min(right, px(end.X))}, {y1, line && seam}} {

							pixel := img.RGBAAt(x, row.y)
							if got := pixel == border; got != row.want {
								t.Fatalf("%d,%d border=%v want=%v pane=%v tab=%v tail=%v", x, row.y, got, row.want, r, b, end)
							}
						}
					}
					if dir == SplitColumn {
						for x := x0; x < x1; x++ {
							if img.RGBAAt(x, y0) != border || img.RGBAAt(x, y0-1) == border {
								t.Fatalf("上下分割线错误：%d,%d", x, y0)
							}
						}
					}
				})
			}
		}
	}
}

// TestMenuPanelShadow 比较同一面板样式在静态布局与浮层中的实际阴影。
func TestMenuPanelShadow(t *testing.T) {
	for _, tc := range []struct {
		style, palette    string
		popup, wantShadow bool
	}{
		{"workbench", "one", true, false},
		{"sharp", "stone", true, false},
		{"floating", "crimson", true, true},
		{"floating", "crimson", false, false},
	} {
		t.Run(fmt.Sprintf("%s/popup=%v", tc.palette, tc.popup), func(t *testing.T) {
			theme, _ := BuildTheme(tc.style, tc.palette, false)
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")), s.Padding(48), s.Align(s.Start)).Children(func() {
					if tc.popup {
						anchor := Button("Anchor")
						Popover(anchor, open, func(panel ui.Element, _ *ui.Signal[ui.Element]) {
							panel.Label("Panel")
							ui.Box().Style(s.Width(120), s.Height(32))
						})
					} else {
						StyleMenuPanel(ui.Column()).Label("Panel").Children(func() { ui.Box().Style(s.Width(120), s.Height(32)) })
					}
				})
			}, 360, 240)
			panel, shown := tt.Find("Panel")
			if !shown || panel.H <= 32 {
				t.Fatalf("missing panel: %v", panel)
			}
			pixels := tt.Image()
			x, y := int(panel.X+panel.W/2), int(panel.Y+panel.H)+2

			if shaded := pixels.RGBAAt(x, y) != pixels.RGBAAt(10, y); shaded != tc.wantShadow {
				t.Fatalf("shadow=%v want %v; sample=%v background=%v", shaded, tc.wantShadow, pixels.RGBAAt(x, y), pixels.RGBAAt(10, y))
			}
		})
	}
}

// TestMenuCornerCenters 验证下拉面板的实际边距与内外圆角差一致。
func TestMenuCornerCenters(t *testing.T) {
	for _, tc := range []struct {
		style string
		touch bool
	}{{"workbench", false}, {"floating", false}, {"workbench", true}} {
		theme, _ := BuildTheme(tc.style, "one", false, ThemeOptions{Touch: tc.touch})
		var panel, row ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			panel = StyleMenuPanel(ui.Column()).Children(func() { row = ui.Box().Style(s.Height(40)) })
		}, 320, 140)
		a, b := panel.Bounds(), row.Bounds()
		d := b.X - a.X
		m := theme.Metrics
		if d != b.Y-a.Y || d+m.Radius != m.RadiusLarge || m.Radius < m.RadiusMin {
			t.Errorf("%+v panel=%v row=%v", tc, a, b)
		}
		tt.Close()
	}
}

// TestPopoverMotion 验证普通弹层出现时缩放、离场时保留淡出快照。
func TestPopoverMotion(t *testing.T) {
	for _, id := range []string{"workbench", "floating"} {
		theme, _ := BuildTheme(id, "one", false)
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			a := Button("anchor")
			Popover(a, open, func(panel ui.Element, _ *ui.Signal[ui.Element]) {
				panel.Label("popup").Style(s.Width(160), s.Height(80), s.Background(s.Hex("#111111")))
			})
		}, 420, 300)
		open.Set(true)
		tt.Frame()
		first, _ := tt.Find("popup")
		tt.Advance(time.Second)
		full, _ := tt.Find("popup")
		open.Set(false)
		tt.Frame()
		x, y := int(full.Center().X), int(full.Center().Y)
		exit := tt.Image().RGBAAt(x, y).R
		tt.Advance(time.Second)
		end := tt.Image().RGBAAt(x, y).R
		tt.Close()
		if first.W >= full.W || exit >= end {
			t.Errorf("%s first=%v full=%v exit=%d end=%d", id, first, full, exit, end)
		}
	}
}

// TestCopyButtonFeedback 验证公开复制按钮的禁用态和反馈复位时间。
func TestCopyButtonFeedback(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		calls := 0
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			frame := ui.Column()
			frame.Children(func() { CopyButton(frame, "Copy line", disabled, func() { calls++ }) })
		}, 320, 200)
		tt.Click("Copy line")
		if (calls == 1) == disabled || tt.HasText("Copied") == disabled {
			t.Errorf("disabled=%v calls=%d text=%v", disabled, calls, tt.Texts())
		}
		tt.Advance(CopiedFeedbackDuration)
		if !tt.HasText("Copy line") {
			t.Fatal(tt.Texts())
		}
		tt.Close()
	}
}

// TestPopoverWith 验证浮层跟随调用方指定的方向和对齐。
func TestPopoverWith(t *testing.T) {
	for _, side := range []ui.Side{ui.SideTop, ui.SideBottom} {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			ui.Column().Style(s.Padding(120, 100)).Children(func() {
				anchor := Button("Anchor")
				PopoverWith(anchor, open, ui.Placement{Side: side, Align: s.End}, func(panel ui.Element, _ *ui.Signal[ui.Element]) {
					panel.Label("Popup").Style(s.Width(90), s.Height(48))
				})
			})
		}, 400, 320)
		open.Set(true)
		tt.Advance(time.Second)
		tt.Frame()
		a, _ := tt.Find("Anchor")
		p, ok := tt.Find("Popup")
		if !ok || p.X+p.W != a.X+a.W || (p.Y < a.Y) != (side == ui.SideTop) {
			t.Errorf("side=%v anchor=%v panel=%v", side, a, p)
		}
		tt.Close()
	}
}

// TestTouchTooltip 验证触控主题点击或鼠标停留均不出现悬停提示。
func TestTouchTooltip(t *testing.T) {
	for _, finger := range []bool{true, false} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			Tooltip(IconButton(IconPlus, "Add"), "Add file")
		}, 320, 200)
		r, _ := tt.Find("Add")
		if finger {
			tt.FingerDown(r.Center())
			tt.FingerUp(r.Center())
		} else {
			tt.Hover("Add")
		}
		tt.Advance(time.Second)
		if tt.HasText("Add file") {
			t.Error("unexpected tooltip")
		}
		tt.Close()
	}
}
