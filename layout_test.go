package kit

import (
	"fmt"
	"github.com/egoist/mygo/ui"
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
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			ApplyTheme(c, OneLight())
			if Button(c, "Open").Clicked() {
				open = true
			}
			Dialog(c, &open, "Confirm", func() { Button(c, "Accept").AutoFocus(); Button(c, "Cancel") })
		}, 600, 400)
		tt.Click("Open")
		if !tt.HasText("Accept") {
			t.Fatal("dialog missing")
		}
		tt.Key(0, ui.KeyEscape)
		if open {
			t.Fatal("Escape did not close")
		}
	})
	// 2. 变高列表插入历史后保持可见项位置。
	t.Run("list-anchor", func(t *testing.T) {
		items := make([]int, 100)
		for i := range items {
			items[i] = i + 100
		}
		state := ui.ListState{FollowEnd: true}
		state.Key = func(i int) any { return items[i] }
		tt := ui.NewTester(func(c *ui.Context) {
			ApplyTheme(c, OneLight())
			List(c, &state, len(items), func(i int) { ui.Text(c, fmt.Sprintf("row-%d", items[i])).Height(float32(24 + items[i]%3*8)) }).Fill()
		}, 400, 300)
		tt.Scroll(100, 100, 0, -180)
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
		items = append(history, items...)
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
	tt := ui.NewTester(func(c *ui.Context) {
		ApplyTheme(c, OneLight())
		ui.Row(c).Padding(40).Gap(8).Children(func() {
			a := Button(c, "First")
			Tooltip(c, a, "First hint")
			b := Button(c, "Second")
			Tooltip(c, b, "Second hint")
		})
	}, 400, 200)
	tt.Key(0, ui.KeyTab)
	if tt.HasText("First hint") {
		t.Fatal("Tab showed a tooltip")
	}
	a, _ := tt.Find("First")
	tt.Move(a.X+a.W/2, a.Y+a.H/2)
	tt.Advance(599 * time.Millisecond)
	if tt.HasText("First hint") {
		t.Fatal("early first tooltip")
	}
	tt.Advance(2 * time.Millisecond)
	if !tt.HasText("First hint") {
		t.Fatal("first tooltip missing")
	}
	// 2. 第二个锚点独立计时。
	b, _ := tt.Find("Second")
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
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
		justify, align ui.Align
	}{
		{"top left", ui.Start, ui.Start},
		{"bottom right", ui.End, ui.End},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				ui.Column(c).Fill().Justify(tc.justify).AlignItems(tc.align).Children(func() {
					Tooltip(c, Button(c, "Row"), hint)
				})
			}, width, height)
			row, _ := tt.Find("Row")
			tt.Move(row.X+row.W/2, row.Y+row.H/2)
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
			theme.Colors.Panel = ui.RGB(255, 255, 255)
			theme.Colors.Editor = ui.RGB(255, 255, 255)
			theme.Colors.Border = ui.RGB(0, 0, 0)
			theme.Colors.BorderVariant = theme.Colors.Border
			width := float32(80)
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				ui.Column(c).Fill().Gap(0).Children(func() {
					Header(c, "", nil)
					Divider(c, DividerHorizontal)
					Split(c, &width, func() { ui.Box(c).Fill() }, func() { ui.Box(c).Fill() }).Grow(1)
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
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				if test.opt == nil {
					bounds = Header(c, "Title", nil).Bounds()
					return
				}
				bounds = HeaderWith(c, "Title", *test.opt, nil).Bounds()
			}, 300, 100)
			tt.Frame()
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
		leading   func(c *ui.Context)
		wantTitle bool
		wantX     float32
		wantText  string
	}{
		{"title-when-no-leading", nil, true, 16, "Title"},
		{"leading-replaces-title", func(c *ui.Context) { ui.Text(c, "Leading") }, false, 16, "Leading"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				opt := HeaderOpt{Inset: 16}
				if test.leading != nil {
					opt.Leading = func() { test.leading(c) }
				}
				bounds = HeaderWith(c, "Title", opt, func() { ui.Text(c, "Action") }).Bounds()
			}, 300, 100)
			tt.Frame()
			text, ok := tt.Find(test.wantText)
			if !ok || text.X != test.wantX || bounds.H != 36 || tt.HasText("Title") != test.wantTitle || !tt.HasText("Action") {
				t.Fatalf("text=%v ok=%v header=%v texts=%v", text, ok, bounds, tt.Texts())
			}
		})
	}
}

// TestFrameHeaderCopy 验证内容框的复制按钮：复制按钮是 28 见方的纯图标按钮，复制后 2 秒内显示「已复制」，随后恢复，语言跟随窗口；禁用时不复制。
func TestFrameHeaderCopy(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动共用内容框的标题行。
	tests := []struct {
		name string
		run  func(*testing.T, *ui.Tester)
	}{
		{"copy-button-is-icon-only-28-square", func(t *testing.T, tt *ui.Tester) {
			button, ok := tt.Find("Copy JSON")
			if !ok || button.W != 28 || button.H != 28 {
				t.Fatalf("button %v ok=%v texts=%v", button, ok, tt.Texts())
			}
			// 悬停停留后提示出现，文字就是复制标签；按钮本身不再显示文字。
			tt.Move(button.X+button.W/2, button.Y+button.H/2)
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
			var copyScroll ui.ListState
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				ANSIOutput(c, "null", &copyScroll, ANSIOutputOpt{CopyLabel: "Copy JSON"}).Fill()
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
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				ui.Column(c).Fill().Children(func() {
					opt := EmptyStateOpt{}
					if test.action {
						opt = EmptyStateOpt{ActionLabel: "Add provider", OnAction: func() { clicked = true }}
					}
					EmptyStateWith(c, "Nothing here", "Detail", opt)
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
			tt.ClickAt(button.X+button.W/2, button.Y+button.H/2)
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
			draw   func(*ui.Context) ui.Element
			header float32
		}{
			{"json", func(c *ui.Context) ui.Element { return JSONView(c, `{"result":true}`, JSONOpt{Title: "Result"}) }, theme.Metrics.ControlHeight},
			{"ansi", func(c *ui.Context) ui.Element { return ANSIOutput(c, "done", &ui.ListState{}, ANSIOutputOpt{}) }, theme.Metrics.HeaderHeight},
			{"patch", func(c *ui.Context) ui.Element {
				return PatchLines(c, &ui.ListState{}, []PatchLine{{Kind: PatchContext, Text: "keep"}}, PatchOpt{})
			}, theme.Metrics.HeaderHeight},
		} {
			t.Run(fmt.Sprintf("%s/dark=%t", tc.name, theme.Dark), func(t *testing.T) {
				// 1. 在正文页面中放置实际的阅读组件。
				tt := ui.NewTester(func(c *ui.Context) {
					ApplyTheme(c, theme)
					ui.Column(c).Fill().Padding(12).Background(theme.Colors.Panel).Children(func() { tc.draw(c).Height(100) })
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
					percent := float32(50)
					var r, b, end, button ui.Rect
					var selected ui.Element
					index := map[string]int{"first": 0, "middle": 1, "last": 3, "clipped": 0}[which]
					count := 4
					if which == "clipped" {
						count = 12
					}
					// 1. 第二块真实布局一条标签栏，使用固定宽的页签和操作按钮。
					tt := ui.NewTester(func(c *ui.Context) {
						ApplyTheme(c, theme)
						SplitPercent(c, dir, &percent, func() { ui.Box(c).Fill().Background(theme.Colors.Editor) }, func() {
							bar := ui.Column(c).Fill().Gap(0).Background(theme.Colors.Editor).Children(func() {
								tail := TabStrip(c, func() ([]ui.Element, int) {
									var elements []ui.Element
									for i := range count {
										tab, _, _ := Tab(c.Key(i), TabOpt{Title: fmt.Sprint(i), Selected: i == index})
										tab.Width(64)
										elements = append(elements, tab)
										if i == index {
											selected = tab
										}
									}
									return elements, index
								}, func() { button = ui.Box(c).Size(24, 24).Bounds() })
								end = tail.Bounds()
								b = selected.Bounds()
							})
							r = bar.Bounds()
						}).Fill()
					}, 640, 320)
					tt.SetScale(scale)
					tt.Frame()
					tt.Frame()
					if which == "clipped" {

						tt.Wheel(r.X+20, r.Y+10, 0, 24)
						tt.Advance(time.Second)
					}
					tt.Frame()
					img := tt.Image()
					px := func(v float32) int { return int(math.Round(float64(v * scale))) }

					actionX := px(button.X - theme.Metrics.TabActionInset)
					x0, x1 := px(r.X), px(r.X+r.W)
					y0, y1 := px(r.Y), px(r.Y+theme.Metrics.TabBarHeight)
					left, right := px(b.X), px(b.X+b.W)
					// 2. 底线只在可见选中项下断开；栏内每根竖线恰占 1pt，裁剪处不补线。
					border := color.RGBA{theme.Colors.Border.R, theme.Colors.Border.G, theme.Colors.Border.B, 255}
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
							if got := img.RGBAAt(x, row.y) == border; got != row.want {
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
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				ui.Column(c).Fill().Background(ui.Hex("#ffffff")).Padding(48).AlignItems(ui.Start).Children(func() {
					if tc.popup {
						anchor := Button(c, "Anchor")
						Popover(c, anchor, &open, func() { ui.Box(c).Size(120, 32) }).Label("Panel")
					} else {
						StyleMenuPanel(c, ui.Column(c)).Label("Panel").Children(func() { ui.Box(c).Size(120, 32) })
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
