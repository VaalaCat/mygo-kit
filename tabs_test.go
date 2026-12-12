package kit

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestTabs 验证页签的公开交互。
func TestTabs(t *testing.T) {
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"tabs-keyboard", func(t *testing.T) {
			selected := 0
			tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, OneLight()); Tabs(c, &selected, []string{"First", "Second"}) }, 400, 200)
			tt.Click("First")
			tt.Key(0, ui.KeyRight)
			if selected != 1 {
				t.Fatal(selected)
			}
		}},
		{"tabs-focus-ring-stays-inside-focused-tab", func(t *testing.T) {
			theme := OneLight()
			selected := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				Tabs(c, &selected, []string{"First", "Second", "Third"})
			}, 400, 120)
			tt.Click("First")
			tt.Key(0, ui.KeyRight)
			bounds, ok := tt.Find("Second")
			if !ok || bounds.H != theme.Metrics.TabBarHeight {
				t.Fatalf("tab bounds=%v ok=%v", bounds, ok)
			}
			ring, image := color.RGBA{theme.Colors.BorderFocused.R, theme.Colors.BorderFocused.G, theme.Colors.BorderFocused.B, theme.Colors.BorderFocused.A}, tt.Image()
			// 环的像素只出现在键盘聚焦的页签范围内，右缘一列没有被后画的下一个页签盖住。
			inside, outside := 0, 0
			for y := 0; y < image.Bounds().Dy(); y++ {
				for x := 0; x < image.Bounds().Dx(); x++ {
					if image.RGBAAt(x, y) != ring {
						continue
					}
					if float32(x) >= bounds.X && float32(x) < bounds.X+bounds.W && float32(y) >= bounds.Y && float32(y) < bounds.Y+bounds.H {
						inside++
					} else {
						outside++
					}
				}
			}
			if inside == 0 || outside != 0 {
				t.Fatalf("ring pixels inside=%d outside=%d", inside, outside)
			}
			right, bottom := int(bounds.X+bounds.W)-1, int(bounds.Y+bounds.H)-1
			if image.RGBAAt(right, int(bounds.Y+bounds.H/2)) != ring || image.RGBAAt(int(bounds.X+bounds.W/2), bottom) != ring {
				t.Fatal("ring is cut on the right or bottom edge")
			}
		}},
		{"tabs-focus-follows-external-selection", func(t *testing.T) {
			selected := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				Tabs(c, &selected, []string{"First", "Second", "Third"})
			}, 400, 120)
			tt.Click("First")
			tt.Key(0, ui.KeyRight)
			selected = 0
			tt.Frame()
			// 选中项被外部改回第一项后，焦点跟到第一项：再按右键应选第二项，而不是第三项。
			tt.Key(0, ui.KeyRight)
			if selected != 1 {
				t.Fatalf("selected=%d", selected)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestTabsDisabled 验证已有焦点或展开状态的页签禁用后不再修改值。
func TestTabsDisabled(t *testing.T) {
	// 1. 先建立交互状态，再用下一帧禁用，最后发送输入。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"tabs", func(t *testing.T) {
			selected := 0
			disabled := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				if Tabs(c, &selected, []string{"First", "Second"}).Disabled(disabled).Changed() {
					changes++
				}
			}, 400, 200)
			tt.Click("First")
			disabled = true
			tt.Frame()
			before := changes
			tt.Key(0, ui.KeyRight)
			tt.Click("Second")
			if selected != 0 || changes != before {
				t.Fatalf("disabled change: value=%v changes=%d before=%d", selected, changes, before)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestTab 验证标题、关闭和跨元素拖动是独立的操作。
func TestTab(t *testing.T) {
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
			tester := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				ui.Row(c).Children(func() {
					source, clicked, closed := Tab(c.Key("source"), TabOpt{Title: title, Selected: true, CloseLabel: tc.closeLabel})
					source.Drag(title)
					if clicked {
						clicks++
					}
					if closed {
						closes++
					}
					destination, clicked, closed := Tab(c.Key("destination"), TabOpt{Title: target})
					if clicked {
						clicks++
					}
					if closed {
						closes++
					}
					if value, ok := ui.Drop[string](destination); ok {
						dropped = value
					}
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
				tester.Press(from.X+from.W/2, from.Y+from.H/2)
				tester.Move(x, y)
				tester.Release(x, y)
			}
			if clicks != tc.wantClicked || closes != tc.wantClosed || dropped != tc.wantDrop {
				t.Fatalf("clicked %d, closed %d, dropped %q; want %d, %d, %q", clicks, closes, dropped, tc.wantClicked, tc.wantClosed, tc.wantDrop)
			}
		})
	}
}

// TestTabSurfaces 验证明暗主题下选中标签两侧有线、底部接正文，未选标签只保留底线。
func TestTabSurfaces(t *testing.T) {
	for _, tc := range []struct {
		name                string
		theme               Theme
		bar, editor, border ui.Color
	}{
		{"light", OneLight(), ui.Hex("#ebebec"), ui.Hex("#fafafa"), ui.Hex("#c9c9ca")},
		{"dark", OneDark(), ui.Hex("#2f343e"), ui.Hex("#282c33"), ui.Hex("#464b57")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tester := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, tc.theme)
				ui.Column(c).Fill().Background(tc.theme.Colors.Editor).Children(func() {
					TabStrip(c, func() ([]ui.Element, int) {
						var tabs []ui.Element
						for i, title := range []string{"Before", "Selected", "After"} {
							tab, _, _ := Tab(c.Key(title), TabOpt{Title: title, Selected: i == 1})
							tab.Width(90)
							tabs = append(tabs, tab)
						}
						return tabs, 1
					}, nil)
				})
			}, 300, 100)
			image := tester.Image()
			for _, point := range []struct {
				x, y int
				want ui.Color
			}{
				{2, 2, tc.bar}, {89, 2, tc.bar}, {2, 31, tc.border},
				{90, 2, tc.border}, {92, 2, tc.editor}, {179, 2, tc.border}, {92, 31, tc.editor}, {92, 32, tc.editor},
				{179, 31, tc.border}, {182, 2, tc.bar}, {182, 31, tc.border},
			} {
				want := color.RGBA{point.want.R, point.want.G, point.want.B, point.want.A}
				if got := image.RGBAAt(point.x, point.y); got != want {
					t.Errorf("pixel %d,%d = %v, want %v", point.x, point.y, got, want)
				}
			}
		})
	}
}

// TestTabPadding 检查省略关闭按钮后标题仍保留两侧留白。
func TestTabPadding(t *testing.T) {
	for _, tc := range []struct {
		close string
		right float32
	}{{"", 23}, {"Close tab", 3}} {
		var rect ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			ApplyTheme(c, OneLight())
			TabStrip(c, func() ([]ui.Element, int) {
				tab, _, _ := Tab(c, TabOpt{Title: "Main Agent", Selected: true, CloseLabel: tc.close})
				rect = tab.Bounds()
				return []ui.Element{tab}, 0
			}, nil)
		}, 400, 100)
		last := "Main Agent"
		if tc.close != "" {
			last = tc.close
		}
		tt.Frame()
		bounds, ok := tt.Find(last)
		if inset := rect.X + rect.W - bounds.X - bounds.W; !ok || inset != tc.right {
			t.Errorf("末尾控件 %q 留白 %v，预期 %v", last, inset, tc.right)
		}
	}
}

// TestTabStyleTrack 检查两套标签组件共用三种选中标记和轨道。
func TestTabStyleTrack(t *testing.T) {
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
				theme.Colors.TabActive = ui.Hex("#a1e7c7")
				selected := 0
				var first ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					ApplyTheme(c, theme)
					if !workbench {
						Tabs(c, &selected, []string{"First long tab", "Second tab"})
						return
					}
					TabStrip(c, func() ([]ui.Element, int) {
						a, _, _ := Tab(c.Key("a"), TabOpt{Title: "First long tab", Selected: true})
						b, _, _ := Tab(c.Key("b"), TabOpt{Title: "Second tab"})
						a.Width(100)
						b.Width(100)
						first = a.Bounds()
						return []ui.Element{a, b}, selected
					}, nil)
				}, 260, 100)
				tt.Frame()
				if !workbench {
					first, _ = tt.Find("First long tab")
				}
				x, end := first.X+first.W/2, first.Y+first.H-1
				check := func(px, py float32, want ui.Color) {
					t.Helper()
					if !pixelNear(tt, px, py, want, 0) {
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
