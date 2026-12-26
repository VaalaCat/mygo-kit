package kit

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestTabs 验证页签的公开交互。
func TestTabs(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"tabs-keyboard", func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Tabs(selected, []string{"First", "Second"}) }, 400, 200)
			tt.Click("First")
			tt.Key(0, ui.KeyRight)
			if selected.Peek() != 1 {
				t.Fatal(selected.Peek())
			}
		}},
		{"tabs-focus-ring-stays-inside-focused-tab", func(t *testing.T) {
			theme := OneLight()
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Tabs(selected, []string{"First", "Second", "Third"})
			}, 400, 120)
			tt.Click("First")
			tt.Key(0, ui.KeyRight)
			bounds, ok := tt.Find("Second")
			if !ok || bounds.H != theme.Metrics.TabBarHeight {
				t.Fatalf("tab bounds=%v ok=%v", bounds, ok)
			}
			ring, image := color.RGBA{theme.Colors.BorderFocused.R, theme.Colors.BorderFocused.G, theme.Colors.BorderFocused.B, theme.Colors.BorderFocused.A}, tt.Image()
			left, top := int(math.Round(float64(bounds.X))), int(math.Round(float64(bounds.Y)))
			right, bottom := int(math.Round(float64(bounds.X+bounds.W)))-1, int(math.Round(float64(bounds.Y+bounds.H)))-1
			// 环的像素只出现在键盘聚焦的页签范围内，右缘一列没有被后画的下一个页签盖住。
			inside, outside := 0, 0
			for y := 0; y < image.Bounds().Dy(); y++ {
				for x := 0; x < image.Bounds().Dx(); x++ {
					if image.RGBAAt(x, y) != ring {
						continue
					}
					if x >= left && x <= right && y >= top && y <= bottom {
						inside++
					} else {
						outside++
					}
				}
			}
			if inside == 0 || outside != 0 {
				t.Fatalf("ring pixels inside=%d outside=%d", inside, outside)
			}
			if image.RGBAAt(right, int(bounds.Y+bounds.H/2)) != ring || image.RGBAAt(int(bounds.X+bounds.W/2), bottom) != ring {
				t.Fatal("ring is cut on the right or bottom edge")
			}
		}},
		{"tabs-focus-follows-external-selection", func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Tabs(selected, []string{"First", "Second", "Third"})
			}, 400, 120)
			tt.Click("First")
			tt.Key(0, ui.KeyRight)
			selected.Set(0)
			tt.Frame()
			// 选中项被外部改回第一项后，焦点跟到第一项：再按右键应选第二项，而不是第三项。
			tt.Key(0, ui.KeyRight)
			if selected.Peek() != 1 {
				t.Fatalf("selected=%d", selected.Peek())
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestTabsDisabled 验证已有焦点或展开状态的页签禁用后不再修改值。
func TestTabsDisabled(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 先建立交互状态，再用下一帧禁用，最后发送输入。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"tabs", func(t *testing.T) {
			selected := ui.NewSignal(0)
			disabled := ui.NewSignal(false)
			changes := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Tabs(selected, []string{"First", "Second"}).Disabled(disabled).OnChange(func() { changes++ })
			}, 400, 200)
			tt.Click("First")
			disabled.Set(true)
			tt.Frame()
			before := changes
			tt.Key(0, ui.KeyRight)
			tt.Click("Second")
			if selected.Peek() != 0 || changes != before {
				t.Fatalf("disabled change: value=%v changes=%d before=%d", selected.Peek(), changes, before)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestTab 验证标题、关闭和跨元素拖动是独立的操作。
func TestTab(t *testing.T) {
	ui.TakeTurn(t)
	const title, closeLabel, target = "Terminal", "Close tab", "Drop target"
	for _, tc := range []struct {
		name, closeLabel, action string
		wantClicked, wantClosed  int
		wantDrop                 string
	}{
		{"title click", closeLabel, "title", 1, 0, ""},
		{"close click", closeLabel, "close", 0, 1, ""},
		{"no close focus target", "", "keyboard", 0, 0, ""},
		{"drag title into another tab", closeLabel, "drag", 0, 0, title},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var clicks, closes int
			var dropped string
			tester := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Row().Children(func() {
					click := func() { clicks++ }
					closeTab := func() { closes++ }
					Tab(TabOpt{Title: title, Selected: true, CloseLabel: tc.closeLabel, OnClick: click, OnClose: closeTab}).Drag(title)
					Tab(TabOpt{Title: target, OnClick: click, OnClose: closeTab}).OnDrop(func(value string, _ ui.Point) { dropped = value })
				})
			}, 400, 120)
			switch tc.action {
			case "title":
				if err := tester.Click(title); err != nil {
					t.Fatal(err)
				}
			case "close":
				if err := tester.Click(tc.closeLabel); err != nil {
					t.Fatal(err)
				}
			case "keyboard":
				tester.Key(0, ui.KeyTab)
				if !tester.Focused(title) {
					t.Fatal("first Tab key did not focus the title")
				}
				tester.Key(0, ui.KeyTab)
				if !tester.Focused(target) {
					t.Fatal("keyboard focus stopped at a hidden close button")
				}
			case "drag":
				from, fromOK := tester.Find(title)
				to, toOK := tester.Find(target)
				if !fromOK || !toOK {
					t.Fatalf("tabs not found: %q", tester.Texts())
				}
				x, y := to.X+to.W/2, to.Y+to.H/2
				tester.Press(ui.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}, 0)
				tester.MoveTo(ui.Point{X: x, Y: y})
				tester.Release(ui.Point{X: x, Y: y})
			}
			if clicks != tc.wantClicked || closes != tc.wantClosed || dropped != tc.wantDrop {
				t.Fatalf("clicked %d, closed %d, dropped %q; want %d, %d, %q", clicks, closes, dropped, tc.wantClicked, tc.wantClosed, tc.wantDrop)
			}
		})
	}
}

// TestTabSurfaces 验证明暗主题下选中标签两侧有线、底部接正文，未选标签只保留底线。
func TestTabSurfaces(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name                string
		theme               Theme
		bar, editor, border s.Color
	}{
		{"light", OneLight(), s.Hex("#f9f9f9"), s.Hex("#ffffff"), s.Hex("#e5e5e5")},
		{"dark", OneDark(), s.Hex("#171717"), s.Hex("#171717"), s.Hex("#292929")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tester := ui.NewTester(func() {
				ApplyTheme(tc.theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tc.theme.Colors.Canvas)).Children(func() {
					TabStrip(func() ([]ui.Element, int) {
						var tabs []ui.Element
						for i, title := range []string{"Before", "Selected", "After"} {
							tab := Tab(TabOpt{Title: title, Selected: i == 1})
							tab.Style(s.Width(90))
							tabs = append(tabs, tab)
						}
						return tabs, 1
					}, TabStripOpt{})
				})
			}, 300, 100)
			image := tester.Image()
			for _, point := range []struct {
				x, y int
				want s.Color
			}{
				{2, 2, tc.bar}, {89, 2, tc.bar}, {2, 31, tc.border},
				{90, 2, tc.border}, {92, 2, tc.editor}, {179, 2, tc.border}, {92, 31, tc.editor}, {92, 32, tc.editor},
				{179, 31, tc.border}, {182, 2, tc.bar}, {182, 31, tc.border},
			} {
				want := color.RGBA{point.want.R, point.want.G, point.want.B, point.want.A}
				if point.want == tc.border && point.x >= 90 && point.x < 180 {
					edge := tc.theme.Colors.Border.Over(tc.editor)
					want = color.RGBA{edge.R, edge.G, edge.B, 255}
				}
				if got := image.RGBAAt(point.x, point.y); got != want {
					t.Errorf("pixel %d,%d = %v, want %v", point.x, point.y, got, want)
				}
			}
		})
	}
}

// TestTabPadding 检查省略关闭按钮后标题仍保留两侧留白。
func TestTabPadding(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		close string
		right float32
	}{{"", 23}, {"Close tab", 3}} {
		var element ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			TabStrip(func() ([]ui.Element, int) {
				tab := Tab(TabOpt{Title: "Main Agent", Selected: true, CloseLabel: tc.close})
				element = tab
				return []ui.Element{tab}, 0
			}, TabStripOpt{})
		}, 400, 100)
		last := "Main Agent"
		if tc.close != "" {
			last = tc.close
		}
		tt.Frame()
		rect := element.Bounds()
		bounds, ok := tt.Find(last)
		if inset := rect.X + rect.W - bounds.X - bounds.W; !ok || inset != tc.right {
			t.Errorf("末尾控件 %q 留白 %v，预期 %v", last, inset, tc.right)
		}
	}
}

// TestTabStyleTrack 检查两套标签组件共用三种选中标记和轨道。
func TestTabStyleTrack(t *testing.T) {
	ui.TakeTurn(t)
	for _, style := range []TabStyle{"", TabStyleFlush, TabStyleUnderline, TabStylePill} {
		for _, workbench := range []bool{false, true} {
			name := string(style)
			if name == "" {
				name = "default"
			}
			if workbench {
				name += "/workbench"
			} else {
				name += "/simple"
			}
			t.Run(name, func(t *testing.T) {
				theme := OneLight()
				theme.Style = Style{TabStyle: style, FocusOutside: style == TabStyleUnderline}
				theme.Colors.TabActive = s.Hex("#a1e7c7")
				selected := ui.NewSignal(0)
				var firstTab ui.Element
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					if !workbench {
						Tabs(selected, []string{"First long tab", "Second tab"})
						return
					}
					TabStrip(func() ([]ui.Element, int) {
						a := Tab(TabOpt{Title: "First long tab", Selected: true})
						b := Tab(TabOpt{Title: "Second tab"})
						a.Style(s.Width(100))
						b.Style(s.Width(100))
						firstTab = a
						return []ui.Element{a, b}, selected.Get()
					}, TabStripOpt{})
				}, 260, 100)
				tt.Frame()
				first := firstTab.Bounds()
				if !workbench {
					first, _ = tt.Find("First long tab")
				}
				x, end := first.X+first.W/2, first.Y+first.H-1
				check := func(px, py float32, want s.Color) {
					t.Helper()
					if !pixelNear(tt, px, py, want.Over(theme.Colors.TabBar), 1) {
						t.Errorf("pixel (%v,%v)=%v, want %v", px, py, tt.Image().RGBAAt(int(px), int(py)), want)
					}
				}
				check(first.X+first.W+4, end, theme.Colors.Border)
				switch style {
				case TabStyleUnderline:
					check(x, end, theme.Colors.Border)
					check(x, end-3, theme.Colors.Accent)
					check(x, first.Y+4, theme.Colors.TabBar)
					tt.Key(0, ui.KeyTab)
					check(x, end, theme.Colors.Border)
					check(x, end-1, theme.Colors.BorderFocused)
					check(x, end-2, theme.Colors.BorderFocused)
					check(x, end-3, theme.Colors.Accent)
				case TabStylePill:
					check(x, end, theme.Colors.Border)
					check(x, end-1, theme.Colors.TabBar)
					check(x, end-5, theme.Colors.TabActive)
					check(first.X+4, end-4, theme.Colors.TabBar)
				default:
					check(x, end, theme.Colors.TabActive)
					check(x, first.Y+4, theme.Colors.TabActive)
				}
			})
		}
	}
}

// TestFloatingTabStrip 检查选中标签与正文接合，以及滚动后新增按钮的位置。
func TestFloatingTabStrip(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name            string
		selected, width int
		dark            bool
	}{{"first", 0, 460, false}, {"middle", 1, 460, true}, {"last", 2, 460, false}, {"overflow", 2, 220, true}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 画出三枚标签和紧随其后的新增按钮。
			theme, _ := BuildTheme("floating", "neutral", tc.dark)
			theme.Colors.BorderVariant.A = 255
			var tabElement, addElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				pane := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0))
				pane.Children(func() {
					TabStrip(func() ([]ui.Element, int) {
						var tabs []ui.Element
						for i, title := range []string{"One", "Two", "Three"} {
							tab := Tab(TabOpt{Title: title, Selected: i == tc.selected})
							tab.Style(s.Width(96))
							tabs = append(tabs, tab)
						}
						tabElement = tabs[tc.selected]
						return tabs, tc.selected
					}, TabStripOpt{Pane: pane, Surface: theme.Colors.Canvas, NewTab: func() { addElement = ui.Box().Style(s.Width(24), s.Height(24)) }})
					ui.Box().Style(s.Grow(1), s.Background(theme.Colors.Canvas), s.Radius(theme.Metrics.RadiusLarge))
				})
			}, float32(tc.width), 128)
			tt.Frame()
			tt.Frame()
			tt.Frame()
			// 2. 内侧没有底线，反弧连接外沿；滚动到末项时操作区仍在视口内。
			tabBounds, addBounds := tabElement.Bounds(), addElement.Bounds()
			if tabBounds.Y != 4 || tabBounds.H != 32 || addBounds.X+addBounds.W > float32(tc.width) || addBounds.X-(tabBounds.X+tabBounds.W) != float32((2-tc.selected)*100+8) {
				t.Fatalf("选中标签 %v，新增按钮 %v", tabBounds, addBounds)
			}
			for _, point := range []struct {
				x, y float32
				want s.Color
			}{{tabBounds.X + 48, 35, theme.Colors.Canvas}, {tabBounds.X + 48, 36, theme.Colors.Canvas}, {tabBounds.X + tabBounds.W + 1, 35, theme.Colors.Canvas}, {addBounds.X + 4, 36, theme.Colors.BorderVariant}} {
				if !pixelNear(tt, point.x, point.y, point.want, 2) {
					t.Errorf("(%v,%v)=%v want %v", point.x, point.y, tt.Image().RGBAAt(int(point.x), int(point.y)), point.want)
				}
			}
		})
	}
}

// TestFloatingTabOverflow 检查拥挤标签条的选中轮廓、收窄跟随和手动滚动渐隐。
func TestFloatingTabOverflow(t *testing.T) {
	ui.TakeTurn(t)
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			// 1. 四个定宽标签，用与轨道反差明显的表面区分渐隐和卡片。
			theme, _ := BuildTheme("floating", "neutral", mode == "dark")
			selected, width := ui.NewSignal(2), ui.NewSignal(float32(100))
			var tabElement, plusElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				pane := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0))
				pane.Children(func() {
					TabStrip(func() ([]ui.Element, int) {
						var tabs []ui.Element
						for i, title := range []string{"one", "two", "three", "four"} {
							row := Tab(TabOpt{Title: title, Selected: i == selected.Get()})
							row.Style(s.Width(100))
							if i == selected.Get() {
								row.Style(s.Width(func() s.Length { return s.Px(width.Get()) }))
								tabElement = row
							}
							tabs = append(tabs, row)
						}
						return tabs, selected.Get()
					}, TabStripOpt{Pane: pane, Surface: theme.Colors.Canvas, NewTab: func() { plusElement = ui.Box().Style(s.Width(24), s.Height(24)) }})
					ui.Box().Style(s.Grow(1), s.Background(theme.Colors.Canvas))
				})
			}, 420, 100)
			check := func() {
				t.Helper()
				tt.Frame()
				tt.Frame()
				bounds, plus := tabElement.Bounds(), plusElement.Bounds()
				if bounds.X < 0 || bounds.X+bounds.W > plus.X-8 || !pixelNear(tt, bounds.X+bounds.W-10, 35, theme.Colors.Canvas, 1) {
					t.Fatalf("选中项未完整显示：%v + %v", bounds, plus)
				}
			}
			check()
			tt.Resize(254, 100)
			check()
			width.Set(140)
			check()
			selected.Set(3)
			check()
			// 2. 手动把最后一个标签滚出视口，只剩 14 点，渐隐底色应与轨道一致。
			tt.Wheel(ui.Point{X: 100, Y: 16}, 0, -126, false, 0)
			tt.Frame()
			tt.Frame()
			bounds, plus := tabElement.Bounds(), plusElement.Bounds()
			edge := plus.X - 8
			if bounds.X+bounds.W <= edge {
				t.Fatalf("手动滚动被重置：%v", bounds)
			}
			for _, y := range []float32{10, 20, 29} {
				if !pixelNear(tt, edge-1, y, theme.Colors.Window, 2) {
					t.Errorf("渐隐边缘 y=%v 不是轨道底色：%v", y, tt.Image().RGBAAt(int(edge-1), int(y)))
				}
			}
		})
	}
}

// TestFloatingTabStableWidth 验证窄视口下单项不振荡，手动滚出后的等宽改名重新显示选中标签。
func TestFloatingTabStableWidth(t *testing.T) {
	ui.TakeTurn(t)
	for _, scenario := range []string{"single", "rename"} {
		t.Run(scenario, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "neutral", false)
			title := ui.NewSignal("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
			var tabElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				pane := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0))
				pane.Children(func() {
					TabStrip(func() ([]ui.Element, int) {
						var tabs []ui.Element
						if scenario == "rename" {
							other := Tab(TabOpt{Title: "other"})
							tabs = append(tabs, other.Style(s.Width(140)))
						}
						row := Tab(TabOpt{Title: title.Get(), Icon: IconBot, Selected: true, CloseLabel: "Close"})
						tabElement = row
						return append(tabs, row), len(tabs)
					}, TabStripOpt{Pane: pane, Surface: theme.Colors.Canvas, NewTab: func() { ui.Box().Style(s.Width(24), s.Height(24)) }})
				})
			}, 180, 100)
			for range 3 {
				tt.Frame()
			}
			if scenario == "rename" {
				tt.Wheel(ui.Point{X: 80, Y: 20}, 0, -100, false, 0)
				tt.Frame()
				if tabElement.Bounds().X <= 0 {
					t.Fatal("手动滚动未生效")
				}
				title.Set("1234567890ABCDEFGHIJKLMNOPQRSTUVWXYZ")
				tt.Frame()
				tt.Frame()
			}
			for i := range 8 {
				tt.Frame()
				close, ok := tt.Find("Close")
				bounds := tabElement.Bounds()
				if bounds.W != 148 || bounds.X != 0 || !ok || close.W != 20 || close.X+close.W > 148 {
					t.Fatalf("第 %d 帧标签 %v，关闭按钮 %v", i, bounds, close)
				}
			}
			if scenario == "single" {
				tt.Resize(400, 100)
				for range 4 {
					tt.Frame()
				}
				if bounds := tabElement.Bounds(); bounds.W <= 148 {
					t.Fatalf("视口变宽后标签仍被限制：%v", bounds)
				}
			}
		})
	}
}

// TestIslandTabTooltip 验证浮卡整标签可以触发截断提示，未保存说明仍可读。
func TestIslandTabTooltip(t *testing.T) {
	for _, tc := range []struct {
		name, title         string
		keyboard, truncated bool
	}{
		{"icon hover", "A conversation title long enough to be truncated in the floating tab", false, true},
		{"tab focus", "A conversation title long enough to be truncated in the floating tab", true, true},
		{"short title", "Short title", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const dirty = "Unsaved changes"
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("floating", "neutral", false)
				ApplyTheme(theme)
				ui.Row().Style(s.Padding(20)).Children(func() {
					Tab(TabOpt{Icon: IconBot, Title: tc.title, DirtyLabel: dirty, OnClick: func() {}})
				})
			}, 460, 180)
			defer tt.Close()
			label, ok := tt.AccessByRole(ui.RoleButton, tc.title)
			if !ok {
				t.Fatal("tab missing")
			}
			if tc.keyboard {
				tt.Key(0, ui.KeyTab)
			} else {
				tt.MoveTo(ui.Point{X: label.Bounds.X + 16, Y: label.Bounds.Center().Y})
			}
			tt.Advance(time.Second)
			_, tip := tt.AccessByRole(ui.RoleTooltip, "")
			label, _ = tt.AccessByRole(ui.RoleButton, tc.title)
			if tip != tc.truncated || !strings.Contains(label.Description, dirty) {
				t.Fatalf("tooltip=%v want %v; description=%q", tip, tc.truncated, label.Description)
			}
		})
	}
}

// TestTabTitleEditorWidth 验证进入重命名时编辑框占用原标题空间，新增按钮不移动。
func TestTabTitleEditorWidth(t *testing.T) {
	for _, title := range []string{"Review desktop layout", "Conversation title", "A very long conversation title that will be truncated"} {
		t.Run(title, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "neutral", false)
			editing := ui.NewSignal(false)
			draft := ui.NewSignal(title)
			var tab ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				pane := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
				pane.Children(func() {
					ui.DynamicOn(editing.Get, func(edit bool) {
						TabStrip(func() ([]ui.Element, int) {
							opt := TabOpt{Title: title, Icon: IconBot, Selected: true}
							if edit {
								opt.TitleEditor = func() {
									TextInputWith(draft, InputOpt{Borderless: true}).Label("Rename").Style(s.Grow(1), s.MinWidth(0), s.Height(24))
								}
							}
							tab = Tab(opt)
							return []ui.Element{tab}, 0
						}, TabStripOpt{Pane: pane, Surface: theme.Colors.Canvas, Actions: func() { IconButtonWith(IconPlus, "Split", IconButtonOpt{Size: IconButtonToolbar}) }, NewTab: func() { IconButtonWith(IconPlus, "Add", IconButtonOpt{Size: IconButtonToolbar}) }})
					})
				})
			}, 600, 200)
			defer tt.Close()
			before := tab.Bounds()
			add, _ := tt.Find("Add")
			editing.Set(true)
			tt.Frame()
			tt.Frame()
			editor, ok := tt.Find("Rename")
			after, _ := tt.Find("Add")
			if !ok || editor.W <= 0 || tab.Bounds().W != before.W || after != add {
				t.Fatalf("before=%v after=%v editor=%v add=%v -> %v", before, tab.Bounds(), editor, add, after)
			}
		})
	}
}
