package kit

import (
	"testing"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestListRowLiveText 验证标题和元信息原位更新，行继续响应已经开始的点击。
func TestListRowLiveText(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct{ name, description, suffix string }{
		{"single line", "", ""},
		{"two lines with suffix", "model", " (external)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 挂载列表行和响应式文字。
			title, meta := ui.NewSignal("Worker"), ui.NewSignal("↑5 ↓2")
			clicked := false
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				PanelListRow(ListRowOpt{LiveTitle: title.Get, TitleSuffix: tc.suffix, Description: tc.description, LiveMeta: meta.Get}).OnClick(func() { clicked = true })
			}, 390, 100)
			defer tt.Close()
			row, ok := tt.AccessNamed("Worker" + tc.suffix)
			if !ok || !tt.HasText("↑5 ↓2") {
				t.Fatalf("未显示初始标题或元信息：%q", tt.Texts())
			}
			// 2. 按住时刷新标题和元信息，再释放。
			point := row.Bounds.Center()
			tt.PressButton(point, 0, 1)
			title.Set("Reviewer")
			meta.Set("↑18 ↓4")
			tt.Frame()
			tt.ReleaseButton(point, 0)
			updated, ok := tt.AccessNamed("Reviewer" + tc.suffix)
			if !clicked || !ok || updated.Bounds != row.Bounds || !tt.HasText("↑18 ↓4") || tt.HasText("↑5 ↓2") {
				t.Fatalf("行位置、点击或文字未保留：%v → %v，clicked=%v，%q", row.Bounds, updated.Bounds, clicked, tt.Texts())
			}
		})
	}
}

// TestListRow 验证列表行的高度、缩进、选中底色、点击和操作按钮的显示时机。
func TestListRow(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动公开组件。
	theme := OneLight()
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"height-28-and-44-with-description", func(t *testing.T) {
			var singleElement, doubleElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(300), s.Gap(0)).Children(func() {

					singleElement = ListRow(ListRowOpt{Icon: IconBot, Title: "One"})

					doubleElement = ListRow(ListRowOpt{Icon: IconBot, Title: "Two", Description: "second line"})
				})
			}, 400, 200)
			tt.Frame()
			single, double := singleElement.Bounds(), doubleElement.Bounds()
			if single.H != 28 || double.H != 44 {
				t.Fatalf("heights %v %v", single.H, double.H)
			}
		}},
		{"two-line-text-keeps-4-padding-top-and-bottom", func(t *testing.T) {
			var rowElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(300), s.Gap(0)).Children(func() {
					rowElement = ListRow(ListRowOpt{Title: "Two", Description: "second line"})
				})
			}, 400, 200)
			tt.Frame()
			row := rowElement.Bounds()
			description, ok := tt.Find("second line")
			if !ok || description.Y+description.H != row.Y+row.H-4 {
				t.Fatalf("description %v row %v ok=%v", description, row, ok)
			}
		}},
		{"depth-indents-16-per-level", func(t *testing.T) {
			// 行按钮的 Label 改成别的名字，Find 才会返回标题文字本身的位置。
			names := []string{"zero", "one", "two"}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(300), s.Gap(0)).Children(func() {
					for depth, name := range names {

						ListRow(ListRowOpt{Icon: IconFolder, Title: name, Depth: depth}).Label("row " + name)
					}
				})
			}, 400, 200)
			tt.Frame()
			base, _ := tt.Find("zero")
			for depth, name := range names[1:] {
				title, ok := tt.Find(name)
				if want := float32(depth+1) * 16; !ok || title.X-base.X != want {
					t.Fatalf("%s indent %v want %v (ok=%v)", name, title.X-base.X, want, ok)
				}
			}
		}},
		{"disabled-row-has-no-hover-background", func(t *testing.T) {
			// 同一个悬停位置：可用的行画悬停底色，禁用的行不画。
			for _, disabled := range []bool{false, true} {
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Column().Style(s.Width(300), s.Gap(0)).Children(func() {

						ListRow(ListRowOpt{Title: "row"}).Disabled(disabled)
					})
				}, 400, 200)
				tt.Frame()
				row, _ := tt.Find("row")
				tt.MoveTo(ui.Point{X: row.X + row.W - 8, Y: row.Y + row.H/2})
				if got := pixelNear(tt, row.X+row.W-8, row.Y+row.H/2, theme.Colors.HoverOverlay.Over(theme.Colors.Canvas), 1); got == disabled {
					t.Fatalf("disabled=%v hover background drawn=%v", disabled, got)
				}
			}
		}},
		{"selected-background-and-click", func(t *testing.T) {
			selected, clicked := "b", ""
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(300), s.Gap(0)).Children(func() {
					for _, name := range []string{"a", "b"} {

						ListRow(ListRowOpt{Title: name, Selected: name == selected}).OnClick(func() {
							clicked = name
						})
					}
				})
			}, 400, 200)
			a, _ := tt.Find("a")
			b, _ := tt.Find("b")
			if !pixelNear(tt, b.X+b.W-8, b.Y+b.H/2, theme.Colors.Selected, 1) || pixelNear(tt, a.X+a.W-8, a.Y+a.H/2, theme.Colors.Selected, 1) {
				t.Fatal("selected row background")
			}
			tt.Click("a")
			if clicked != "a" {
				t.Fatalf("clicked %q", clicked)
			}
		}},
		{"actions-show-on-hover-selected-and-focus", func(t *testing.T) {
			selected, actions := ui.NewSignal(false), 0
			var rowElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(300), s.Gap(0)).Children(func() {

					ListRow(ListRowOpt{Title: "other"})

					ui.DynamicOn(selected.Get, func(chosen bool) {
						rowElement = ListRow(ListRowOpt{Title: "row", Selected: chosen, Buttons: []IconAction{{Icon: IconEllipsis, Label: "More", OnClick: func() { actions++ }}}})
					})
				})
			}, 400, 200)
			tt.Frame()
			row := rowElement.Bounds()
			// 按钮可见时图标笔画让按钮范围内出现与角落底色不同的像素；不可见时整个范围都是行底色，与主题色和图标形状无关。
			visible := func() bool {
				button, _ := tt.Find("More")
				img := tt.Image()

				bg := img.RGBAAt(int(button.X)+1, int(button.Y)+1)
				for y := int(button.Y); y < int(button.Y+button.H); y++ {
					for x := int(button.X); x < int(button.X+button.W); x++ {
						if img.RGBAAt(x, y) != bg {
							return true
						}
					}
				}
				return false
			}
			if visible() {
				t.Fatal("actions visible with no hover, selection or focus")
			}
			tt.MoveTo(ui.Point{X: row.X + 20, Y: row.Y + row.H/2})
			if !visible() {
				t.Fatal("actions hidden while hovering")
			}
			tt.MoveTo(ui.Point{X: row.X + row.W + 100, Y: row.Y + row.H/2})
			if visible() {
				t.Fatal("actions still visible after the pointer left")
			}
			selected.Set(true)
			tt.Frame()
			if !visible() {
				t.Fatal("actions hidden while selected")
			}
			selected.Set(false)
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("row") || !visible() {
				t.Fatal("actions hidden while the row has the focus")
			}
			if err := tt.Click("More"); err != nil || actions != 1 {
				t.Fatalf("action click err=%v actions=%d", err, actions)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestProjectTreeRows 选中与悬停填满整行，行高不随深度变化。
func TestProjectTreeRows(t *testing.T) {
	for _, theme := range []Theme{OneLight(), OneDark()} {
		focused := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ApplyTheme(theme)

			ui.Column().Style(s.Width(300), s.Gap(0), s.Background(theme.Colors.Panel)).Children(func() {

				ProjectTreeRow(ProjectTreeRowOpt{Title: "source", Depth: 2, Icon: IconFileText, Selected: true, PanelFocusWithin: focused.Get})

				ProjectTreeRow(ProjectTreeRowOpt{Title: "change", Status: "M", Icon: IconBranch})
			})
		}, 300, 100)
		a, _ := tt.Find("source")
		b, _ := tt.Find("change")
		if a.H != 24 || b.Y != a.Y+24 || b.W != 300 {
			t.Fatalf("tree %v change %v", a, b)
		}
		tt.MoveTo(ui.Point{X: 260, Y: 36})
		for _, x := range []float32{2, 298} {
			if !pixelNear(tt, x, 12, theme.Colors.Selected, 1) || !pixelNear(tt, x, 36, theme.Colors.Hover, 1) {
				t.Fatalf("missing full-width selection/hover at %v", x)
			}
		}
		focused.Set(false)
		tt.Frame()
		if pixelNear(tt, 2, 12, theme.Colors.Selected, 1) {
			t.Fatal("inactive selection still has panel focus")
		}
	}
}

// TestProjectTreeFocusAtViewportEdge 检查视口首行的焦点轮廓和底色不被裁切或遮盖。
func TestProjectTreeFocusAtViewportEdge(t *testing.T) {
	for _, tc := range []struct {
		style, palette           string
		radius, inset, ringWidth int
	}{{"workbench", "one", 0, 0, 1}, {"floating", "neutral", 8, 2, 2}, {"floating", "crimson", 8, 2, 2}} {
		t.Run(tc.palette, func(t *testing.T) {
			theme, _ := BuildTheme(tc.style, tc.palette, false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ProjectTreeList(func() {
					for i, title := range []string{"First", "Second", "Third"} {

						ProjectTreeRow(ProjectTreeRowOpt{Title: title, Selected: i < 2, PanelFocused: true})
					}
				}).Style(s.Background(theme.Colors.Panel), s.Width(s.Fill), s.Height(s.Fill))
			}, 200, 58)
			tt.Frame()
			bounds, ok := tt.Find("First")
			if !ok {
				t.Fatal("missing first row")
			}
			tt.Key(0, ui.KeyTab)
			if after, _ := tt.Find("First"); after != bounds || !tt.Focused("First") {
				t.Fatalf("focus or bounds changed: %v -> %v", bounds, after)
			}
			x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
			for i := range tc.ringWidth {
				step := float32(i)
				for _, pt := range [][2]float32{{x, bounds.Y + step}, {x, bounds.Y + bounds.H - 1 - step}, {bounds.X + step, y}, {bounds.X + bounds.W - 1 - step, y}} {
					if !pixelNear(tt, pt[0], pt[1], theme.Colors.BorderFocused, 0) {

						t.Errorf("focus hidden at %v: %v", pt, tt.Image().RGBAAt(int(pt[0]), int(pt[1])))
					}
				}
			}
			if !pixelNear(tt, x, bounds.Y+float32(tc.ringWidth), theme.Colors.Selected, 0) {
				t.Error("focus ring overlaps selection fill")
			}
			if square := pixelNear(tt, bounds.X, bounds.Y, theme.Colors.BorderFocused, 0); square != (tc.radius == 0) {
				t.Errorf("focus corner square=%v at radius %dpt", square, tc.radius)
			}
			if theme.Metrics.PanelListRadius != float32(tc.radius) {
				t.Errorf("PanelListRadius=%v, want %v", theme.Metrics.PanelListRadius, tc.radius)
			}
			if tc.inset > 0 && pixelNear(tt, bounds.X+float32(tc.inset), bounds.Y+float32(tc.inset), theme.Colors.Selected, 0) {
				t.Error("selection fill has a square corner")
			}
			t.Logf("radius %dpt; %dpt focus ring; outside inset %dpt", tc.radius, tc.ringWidth, tc.inset)
		})
	}
}

// TestProjectTreeColumns 验证根目录和改动行的文字起点一致，子目录按层级缩进。
func TestProjectTreeColumns(t *testing.T) {
	for _, tc := range []struct {
		style                string
		inset, indent, start float32
	}{{"workbench", 6, 20, 30}, {"floating", 12, 16, 36}} {
		t.Run(tc.style, func(t *testing.T) {
			// 1. 在同一列依次绘制文件、子项和改动。
			theme, _ := BuildTheme(tc.style, "one", false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ProjectTreeList(func() {
					for i, opt := range []ProjectTreeRowOpt{{Title: "root", Icon: IconFileText}, {Title: "nested", Icon: IconFileText, Depth: 1}, {Title: "modified", Status: "M"}} {

						ProjectTreeRow(opt).Key(i).Label("row-" + opt.Title)
					}
				})
			}, 360, 140)
			tt.Frame()
			// 2. 标题与状态位使用同一套位置，命中区覆盖整行。
			for _, name := range []string{"root", "nested", "modified"} {
				if row, ok := tt.Find("row-" + name); !ok || row.H != 24 || row.W != 360-2*theme.PanelListInset() {
					t.Errorf("%s 行尺寸 %v", name, row)
				}
			}
			for _, item := range []struct {
				label string
				x     float32
			}{{"root", tc.start}, {"nested", tc.start + tc.indent}, {"M", tc.inset}, {"modified", tc.start}} {
				r, ok := tt.Find(item.label)
				if !ok || r.X != item.x {
					t.Errorf("%s: %v want x=%v", item.label, r, item.x)
				}
			}
		})
	}
}

// TestProjectTreePanelFocus 验证跨面板切换焦点时选中行变色且每次点击都到达原行。
func TestProjectTreePanelFocus(t *testing.T) {
	theme := OneLight()
	clicks := 0
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ui.Column().Style(s.Width(300), s.Gap(0), s.Background(theme.Colors.Panel)).Children(func() {
			panel := ui.Column()
			panel.Children(func() {
				ProjectTreeRow(ProjectTreeRowOpt{Title: "source", Selected: true, PanelFocusWithin: panel.FocusWithin}).OnClick(func() { clicks++ })
				ProjectTreeRow(ProjectTreeRowOpt{Title: "other"})
			})
			Button("Outside")
		})
	}, 300, 120)
	defer tt.Close()
	for _, step := range []struct {
		target  string
		focused bool
		clicks  int
	}{{"Outside", false, 0}, {"source", true, 1}, {"other", true, 1}, {"Outside", false, 1}, {"source", true, 2}} {
		if err := tt.Click(step.target); err != nil {
			t.Fatal(err)
		}
		if clicks != step.clicks {
			t.Fatalf("after %s: clicks=%d want %d", step.target, clicks, step.clicks)
		}
		if got := pixelNear(tt, 260, 12, theme.Colors.Selected, 1); got != step.focused {
			t.Fatalf("after %s: focused selection=%v want %v", step.target, got, step.focused)
		}
	}
}

// TestRowSlots 验证同一列的组头和会话行操作保持相同档位和中心线。
func TestRowSlots(t *testing.T) {
	for _, touch := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(s.Gap(0)).Children(func() {
				ListRow(ListRowOpt{Group: true, Title: "Project", Buttons: []IconAction{{Icon: IconPlus, Label: "Add"}, {Icon: IconEllipsis, Label: "Group menu"}}})
				ListRow(ListRowOpt{Title: "Chat", Leading: func() { StatusDot(theme.Colors.Accent) }, Buttons: []IconAction{{Icon: IconEllipsis, Label: "Chat menu"}}})
			})
		}, 390, 180)
		defer tt.Close()
		add, _ := tt.Find("Add")
		a, _ := tt.Find("Group menu")
		b, _ := tt.Find("Chat menu")
		spec := theme.IconButtonStyle(IconButtonRow)
		if add.H != spec.Target || a.W != spec.Target || a.X != b.X || a.H != b.H || a.Center().Y != add.Center().Y || b.Y-a.Y != theme.Metrics.RowHeight {
			t.Fatalf("touch=%v: %v %v %v", touch, add, a, b)
		}
	}
}

// TestListRowActionGap 验证桌面操作保留四点间距，触控热区连续排列。
func TestListRowActionGap(t *testing.T) {
	for _, tc := range []struct {
		touch bool
		gap   float32
	}{{false, 4}, {true, 0}} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			ApplyTheme(theme)
			ListRow(ListRowOpt{Title: "Project", Selected: true, Buttons: []IconAction{{Icon: IconPlus, Label: "Add"}, {Icon: IconEllipsis, Label: "More"}}})
		}, 320, 100)
		a, ok := tt.Find("Add")
		b, found := tt.Find("More")
		if !ok || !found || b.X-a.X-a.W != tc.gap {
			t.Errorf("touch=%v add=%v more=%v want gap=%v", tc.touch, a, b, tc.gap)
		}
		tt.Close()
	}
}

// TestTouchPopupHighlight 验证自动聚焦和手指点选都不留下悬停底色。
func TestTouchPopupHighlight(t *testing.T) {
	for _, tap := range []bool{false, true} {
		highlight := ui.NewSignal(ui.Element{})
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			ui.Column().Children(func() {
				ListRow(ListRowOpt{Title: "First", PopoverHighlight: highlight}).AutoFocus()
				ListRow(ListRowOpt{Title: "Second", PopoverHighlight: highlight})
			})
		}, 320, 140)
		if tap {
			r, _ := tt.Find("Second")
			tt.FingerDown(r.Center())
			tt.FingerUp(r.Center())
		}
		if highlight.Peek().Valid() {
			t.Fatal("non-keyboard highlight")
		}
		tt.Close()
	}
}

// TestRowActionsTouch 验证无悬停时触屏操作可直接点击，桌面悬停后才响应。
func TestRowActionsTouch(t *testing.T) {
	for _, touch := range []bool{false, true} {
		calls := 0
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
			ApplyTheme(theme)
			row := ui.Row()
			row.Children(func() {
				ui.Text("Pending")
				RevealListRowActions(row, IconButton(IconX, "Remove").OnClick(func() { calls++ }))
			})
		}, 320, 100)
		defer tt.Close()
		r, _ := tt.Find("Remove")
		tt.FingerDown(r.Center())
		tt.FingerUp(r.Center())
		if (calls == 1) != touch {
			t.Errorf("touch=%v calls=%d", touch, calls)
		}
		if !touch {
			tt.Hover("Remove")
			tt.Click("Remove")
			if calls != 1 {
				t.Fatal(calls)
			}
		}
	}
}

// TestListRowActionSpacing 测量实际悬停底色之间的间距。
func TestListRowActionSpacing(t *testing.T) {
	for _, id := range []string{"workbench", "floating", "sharp"} {
		for _, tc := range []struct {
			name         string
			panel, touch bool
		}{
			{"list", false, false}, {"panel", true, false}, {"touch list", false, true}, {"touch panel", true, true},
		} {
			t.Run(id+"/"+tc.name, func(t *testing.T) {
				theme := actionSpacingTheme(id, tc.touch)
				var row ui.Element
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Column().Style(s.Padding(16), s.Background(theme.Colors.Canvas)).Children(func() {
						build := ListRow
						if tc.panel {
							build = PanelListRow
						}
						row = build(ListRowOpt{Title: "Title", Buttons: []IconAction{{Icon: IconEllipsis, Label: "Actions"}}}).Style(s.Width(s.Fill))
					})
				}, 360, 100)
				defer tt.Close()
				d, x := 4, 4
				if tc.touch {
					d, x = 6, 18
				}
				checkRowActionSpacing(t, tt, theme, row, d, x, tc.touch)
			})
		}
	}
}

func actionSpacingTheme(id string, touch bool) Theme {
	theme, _ := BuildTheme(id, "one", false, ThemeOptions{Touch: touch})
	theme.Colors.Canvas = s.Hex("#e6e6e6")
	theme.Colors.HoverOverlay = s.Hex("#957044")
	theme.Colors.Hover = s.Hex("#25476b")
	return theme
}

func checkRowActionSpacing(t *testing.T, tt *ui.Tester, theme Theme, row ui.Element, vertical, end int, nested bool) {
	t.Helper()
	r := row.Bounds()
	tt.MoveTo(r.Center())
	button, ok := tt.Find("Actions")
	if !ok {
		t.Fatal("no button")
	}
	tt.MoveTo(button.Center())
	tt.Frame()
	im := tt.Image()
	ink := func(want s.Color) (left, top, right, bottom int) {
		left, top = int(r.X+r.W), int(r.Y+r.H)
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := im.RGBAAt(x, y)
				if c.R == want.R && c.G == want.G && c.B == want.B {
					left = min(left, x)
					right = max(right, x+1)
					top = min(top, y)
					bottom = max(bottom, y+1)
				}
			}
		}
		return
	}
	_, rt, rr, rb := ink(theme.Colors.HoverOverlay)
	bl, bt, br, bb := ink(theme.Colors.Hover)
	wantSize := 20
	if theme.Touch {
		wantSize = 30 // 圆形的抗锯齿首行不含纯色。
		if button.W != 44 || button.H != 44 {
			t.Errorf("changed touch target %v", button)
		}
	}
	if nested {
		// 列表操作的正方形底框仍为 32pt，只调整内圆角。
		wantSize = int(theme.IconButtonStyle(IconButtonRow).Surface)
		radius := int(theme.NestedRadius(theme.Metrics.Radius, float32(vertical)))
		cut := br - 1
		for ; cut >= bl; cut-- {
			c := im.RGBAAt(cut, bt)
			if c.R == theme.Colors.Hover.R && c.G == theme.Colors.Hover.G && c.B == theme.Colors.Hover.B {
				break
			}
		}
		if gap := br - 1 - cut; abs(gap-radius) > 1 {
			t.Errorf("切线缩进 %d，预期圆角 %d", gap, radius)
		}
	}
	if br-bl != wantSize || bb-bt != wantSize || bt-rt != vertical || rb-bb != vertical || rr-br != end {
		t.Fatalf("row=%v target=%v face=%dx%d gaps=(%d,%d,%d), want (%d,%d,%d)", r, button, br-bl, bb-bt, bt-rt, rb-bb, rr-br, vertical, vertical, end)
	}
}
