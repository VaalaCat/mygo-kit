package kit

import (
	"fmt"
	"testing"
	"time"

	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestField 验证字段的标签、说明、错误和标签点击聚焦。
func TestField(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动公开组件。
	tests := []struct {
		name string
		opt  FieldOpt
		run  func(*testing.T, *ui.Tester, *ui.Signal[string])
	}{
		{"label-click-focuses-control", FieldOpt{Label: "Name"}, func(t *testing.T, tt *ui.Tester, value *ui.Signal[string]) {
			label, _ := tt.Find("Name")
			tt.ClickAt(ui.Point{X: label.X + 1, Y: label.Y + label.H/2})
			tt.Type("abc")
			if value.Peek() != "abc" {
				t.Fatalf("typed value %q: label click did not focus the control", value.Peek())
			}
		}},
		{"description-below-control", FieldOpt{Label: "Name", Description: "Shown in the sidebar."}, func(t *testing.T, tt *ui.Tester, _ *ui.Signal[string]) {
			input, _ := tt.Find("Name")
			description, ok := tt.Find("Shown in the sidebar.")
			if !ok {
				t.Fatal(tt.Texts())
			}
			if description.Y < input.Y+input.H {
				t.Fatalf("description %v not below control %v", description, input)
			}
		}},
		{"error-replaces-description", FieldOpt{Label: "Name", Description: "Shown in the sidebar.", Error: "Required."}, func(t *testing.T, tt *ui.Tester, _ *ui.Signal[string]) {
			if !tt.HasText("Required.") || tt.HasText("Shown in the sidebar.") {
				t.Fatal(tt.Texts())
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := ui.NewSignal("")
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Field(test.opt, func() ui.Element {

					return TextInput(value).Element
				})
			}, 400, 200)
			test.run(t, tt, value)
		})
	}
}

// TestFieldMessageAndInlineHint 验证提示文字的三种语义和加载提示的内置文案。
func TestFieldMessageAndInlineHint(t *testing.T) {
	// 1. 三种语义取不同文字颜色，加载提示在没有文字时用内置「加载中」。
	theme := OneLight()
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ui.Column().Children(func() {

			FieldMessage(MessageDescription, "plain")

			FieldMessage(MessageWarning, "careful")

			FieldMessage(MessageError, "broken")

			InlineHint("Nothing here", false)

			InlineHint("", true)
		})
	}, 300, 200)
	for _, want := range []string{"plain", "careful", "broken", "Nothing here", "Loading…"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("加载中…") {
		t.Fatal(tt.Texts())
	}
}

// TestInlineHintInset 验证提示的左对齐线：默认 12，InlineHintOpt 可改成 16。
func TestInlineHintInset(t *testing.T) {
	tests := []struct {
		name  string
		opt   InlineHintOpt
		wantX float32
	}{{"default-12", InlineHintOpt{}, 12}, {"conversation-16", InlineHintOpt{Inset: 16}, 16}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { InlineHintWith("Nothing here", false, test.opt) })
			}, 300, 100)
			tt.Frame()
			hint, ok := tt.Find("Nothing here")
			if !ok || hint.X != test.wantX {
				t.Fatalf("hint=%v ok=%v", hint, ok)
			}
		})
	}
}

// TestSettingPage 验证设置页的边距、最大宽度、行高和页头在滚动时保持可见。
func TestSettingPage(t *testing.T) {
	// 1. 内容足够多以便滚动，页头右侧有一个操作按钮。
	theme := OneLight()
	var rowBoundsElement ui.Element
	var sectionElement ui.Element
	view := func() {
		ApplyTheme(theme)
		SettingPage("Settings", func() { Button("Apply") }, func() {
			for s := 0; s < 4; s++ {

				section := SettingSection(fmt.Sprintf("Section %d", s), func() {
					for r := 0; r < 4; r++ {

						row := FormRow(FormRowOpt{Title: fmt.Sprintf("Row %d-%d", s, r), Description: "", Kind: FormKindValue, Control: func() { Button("Edit").Label(fmt.Sprintf("Edit %d-%d", s, r)) }})
						if s == 0 && r == 0 {
							rowBoundsElement = row
						}
					}
				})
				if s == 0 {
					sectionElement = section
				}
			}
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}
	tt := ui.NewTester(view, 1200, 400)
	tt.Frame()
	rowBounds := rowBoundsElement.Bounds()
	sectionBounds := sectionElement.Bounds()
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"left-padding-and-max-width", func(t *testing.T) {
			title, _ := tt.Find("Section 0")
			if title.X != 16 {
				t.Fatalf("section title x=%v want 16", title.X)
			}
			header, _ := tt.Find("Settings")
			if header.X != 16 {
				t.Fatalf("page title x=%v want 16", header.X)
			}
			if got := sectionBounds.X + sectionBounds.W; got > 720 {
				t.Fatalf("section right edge %v exceeds the 720 max width", got)
			}
			if sectionBounds.W < 600 {
				t.Fatalf("section width %v: content should fill up to the max width", sectionBounds.W)
			}
		}},
		{"row-height-at-least-36", func(t *testing.T) {
			if rowBounds.H < 36 {
				t.Fatalf("row height %v", rowBounds.H)
			}
		}},
		{"header-stays-while-scrolling", func(t *testing.T) {
			before, _ := tt.Find("Apply")
			last, _ := tt.Find("Section 3")
			tt.Scroll(ui.Point{X: 300, Y: 200}, 0, 400)
			after, ok := tt.Find("Apply")
			if !ok || after != before {
				t.Fatalf("actions moved %v => %v", before, after)
			}
			if scrolled, _ := tt.Find("Section 3"); scrolled.Y >= last.Y {
				t.Fatalf("content did not scroll: Section 3 %v => %v", last, scrolled)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestSettingSectionHover 验证设置分组里的按钮高亮贴边，静态设置行保持底色。
func TestSettingSectionHover(t *testing.T) {
	for _, theme := range []Theme{OneLight(), OneDark()} {
		tt := ui.NewTester(func() {
			ApplyTheme(theme)

			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Colors.Canvas)).Children(func() {
				SettingSection("group", func() {
					ListRow(ListRowOpt{Setting: true, Title: "provider"})
					FormRow(FormRowOpt{Title: "model", Description: "", Kind: FormKindValue, Control: func() { Button("choose") }})
				})
			})
		}, 320, 180)
		tt.Frame()
		for _, tc := range []struct {
			name  string
			hover bool
		}{{"provider", true}, {"model", false}} {
			r, _ := tt.Find(tc.name)
			tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
			b, _ := tt.Find("provider")
			want := theme.Colors.Canvas
			if tc.hover {
				want = theme.Colors.HoverOverlay.Over(want)
			}
			for _, x := range []float32{b.X + b.W/2, b.X + b.W - 2} {
				if !pixelNear(tt, x, r.Y+r.H/2, want, 1) {
					t.Fatalf("%s at %.0f: expected %v", tc.name, x, want)
				}
			}
		}
	}
}

// TestTouchSettings 验证内缩卡片、行间分隔线以及滚动到底后的系统安全区。
func TestTouchSettings(t *testing.T) {
	for _, tc := range []struct {
		name  string
		dark  bool
		width float32
	}{{"phone", false, 390}, {"tablet", true, 1194}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", tc.dark, ThemeOptions{Touch: true})
			var first, last ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				SettingPage("", nil, func() {
					SettingSection("Settings", func() {
						for i := 0; i < 16; i++ {
							row := FormRow(FormRowOpt{Title: fmt.Sprint(i), Description: "", Kind: FormKindValue, Control: func() {}})
							if i == 0 {
								first = row
							}
							last = row
						}
					})
				})
			}, tc.width, 500)
			defer tt.Close()
			tt.SetInsets(0, 0, 34, 0)
			r := first.Bounds()
			title, shown := tt.Find("Settings")
			if !shown || title.X != r.X || title.Y != 18 || title.H != 18 || title.Y+title.H+8 != r.Y {
				t.Fatalf("heading=%v first=%v", title, r)
			}
			if r.H < 48 || r.X != (tc.width-min(tc.width, 640))/2+32 || r.Y != 44 {
				t.Fatalf("first row=%v", r)
			}
			if !pixelNear(tt, r.X-16, r.Y, theme.Colors.Grouped, 1) || !pixelNear(tt, r.X-8, r.Y+r.H/2, theme.Colors.Panel, 1) {
				t.Fatal("missing rounded card")
			}
			if !pixelNear(tt, r.X-8, r.Y+r.H, theme.Colors.Panel, 1) || pixelNear(tt, r.X+80, r.Y+r.H, theme.Colors.Panel, 1) && pixelNear(tt, r.X+80, r.Y+r.H-1, theme.Colors.Panel, 1) {
				t.Fatal("missing inset divider")
			}
			// 滚动内容可以经过手势区，最后一行仍能滚到安全区以上。
			tt.Scroll(ui.Point{X: tc.width / 2, Y: 250}, 0, 80)
			if !pixelNear(tt, r.X+80, 499, theme.Colors.Panel, 1) {
				t.Error("settings clipped above gesture area")
			}
			tt.Scroll(ui.Point{X: tc.width / 2, Y: 250}, 0, 2000)
			end := last.Bounds()
			if end.Y+end.H > 500-34-24 || !pixelNear(tt, end.X+80, end.Y+end.H-1, theme.Colors.Panel, 1) {
				t.Fatalf("last row=%v", end)
			}
		})
	}
}

// TestTouchSettingRowLayout 验证手机上标题与选择器同排，说明独占整行。
func TestTouchSettingRowLayout(t *testing.T) {
	const title = "Appearance style"
	const description = "Follow the system, or always use light or dark"
	value := ui.NewSignal("System")
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		SettingPage("", nil, func() {
			SettingSection("Display", func() {
				FormRow(FormRowOpt{Title: title, Description: description, Kind: FormKindValue, Control: func() { Select(value, SelectOpt{Label: "Appearance", Bordered: true}) }})
			})
		})
	}, 390, 844)
	defer tt.Close()
	for _, choice := range []string{"System", "A very long option that cannot fit in the available space"} {
		value.Set(choice)
		tt.Frame()
		heading, _ := tt.Find(title)
		trigger, _ := tt.Find("Appearance")
		detail, _ := tt.Find(description)
		if heading.H != 20 || heading.W < 120 || heading.X+heading.W > trigger.X || trigger.X+trigger.W != 358 || detail.X != 32 || detail.W != 326 || detail.Y < trigger.Y+trigger.H || detail.H > 32 {
			t.Fatalf("%s: title=%v trigger=%v description=%v", choice, heading, trigger, detail)
		}
		if choice == "System" && trigger.W >= 100 {
			t.Fatalf("short option occupies %v", trigger)
		}
	}
}

// TestFormInputRow 验证真实输入框占满手机设置卡片内宽。
func TestFormInputRow(t *testing.T) {
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		SettingPage("", nil, func() {
			SettingSection("Provider", func() {
				FormRow(FormRowOpt{Title: "Base URL", Description: "Endpoint", Kind: FormKindText, Control: func() { TextInput(ui.NewSignal("https://api.example.com")).Label("Address") }})
			})
		})
	}, 390, 844)
	defer tt.Close()
	title, _ := tt.Find("Base URL")
	input, ok := tt.Find("Address")
	hint, _ := tt.Find("Endpoint")
	if !ok || input.W < 280 || input.X != 32 || input.X+input.W != 358 || input.H != 36 || input.Y-title.Y-title.H != 6 || hint.Y-input.Y-input.H != 6 {
		t.Fatalf("title=%v input=%v hint=%v", title, input, hint)
	}
}

// TestFormTextWidth 验证文字控件不按单个字母收缩。
func TestFormTextWidth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
		width float32
	}{{"desktop", false, 660}, {"phone", true, 390}} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				SettingSection("Provider", func() {
					FormRow(FormRowOpt{Kind: FormKindText, Title: "服务地址", Control: func() { TextInput(ui.NewSignal("https://api.example.com")).Label("URL") }})
				})
			}, tc.width, 240)
			defer tt.Close()
			r, ok := tt.Find("URL")
			if !ok || r.W < 240 || r.X+r.W > tc.width {
				t.Fatalf("URL=%v", r)
			}
			t.Log(r)
		})
	}
}

// TestFormValueWidth 验证桌面选择器固定宽度，独立按钮保持固有宽度。
func TestFormValueWidth(t *testing.T) {
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		FormRow(FormRowOpt{Title: "Option", Control: func() {
			Select(ui.NewSignal("one"), SelectOpt{Label: "Choice", Options: []SelectOption{{Value: "one", Label: "One"}}})
		}})
		FormRow(FormRowOpt{Title: "Action", Control: func() { Button("Add") }})
	}, 640, 300)
	defer tt.Close()
	a, _ := tt.Find("Choice")
	b, _ := tt.Find("Add")
	if a.W != 200 || b.W >= 200 || a.X+a.W != b.X+b.W {
		t.Fatalf("choice=%v add=%v", a, b)
	}
}

// TestGroupedHighlightCorners 验证分组高亮由父卡裁剪，只有四个外角变圆。
func TestGroupedHighlightCorners(t *testing.T) {
	for _, id := range []string{"workbench", "floating"} {
		theme, _ := BuildTheme(id, "one", false, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			SettingSection("Group", func() {
				for _, name := range []string{"First", "Middle", "Last"} {
					ListRow(ListRowOpt{Title: name, Setting: true, Selected: true})
				}
			})
		}, 390, 400)
		first, _ := tt.Find("First")
		mid, _ := tt.Find("Middle")
		last, _ := tt.Find("Last")
		img := tt.Image()
		x := int(first.X-theme.Metrics.GroupHighlightOutset) + 1
		ref := img.RGBAAt(x, int(mid.Center().Y))
		if ref.R == theme.Colors.Panel.R || img.RGBAAt(x, int(first.Y)+1) == ref || img.RGBAAt(x, int(last.Y+last.H)-2) == ref || img.RGBAAt(x, int(mid.Y)+2) != ref || img.RGBAAt(x, int(mid.Y+mid.H)-3) != ref {
			t.Errorf("%s bounds=%v %v %v ref=%v", id, first, mid, last, ref)
		}
		tt.Close()
	}
}

// TestFormChoice 验证整行选择、分段选择和超过五项时的子面板。
func TestFormChoice(t *testing.T) {
	for _, tc := range []struct {
		kind   FormKind
		n      int
		inline bool
	}{{FormKindValue, 2, false}, {FormKindSegmented, 4, true}, {FormKindSegmented, 5, true}, {FormKindSegmented, 6, false}} {
		value := ui.NewSignal("0")
		changes := 0
		var row ui.Element
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			items := make([]SelectOption, tc.n)
			for i := range items {
				items[i] = SelectOption{Value: fmt.Sprint(i), Label: fmt.Sprintf("Option%d", i)}
			}
			row = FormRow(FormRowOpt{Title: "Choice", Kind: tc.kind, Value: value, Select: SelectOpt{Options: items}}).OnChange(func() { changes++ })
		}, 390, 844)
		tt.Frame()
		if tt.HasText("Option1") != tc.inline || row.Bounds().W != 390 {
			t.Fatalf("%v %v %v", tc, row.Bounds(), tt.Texts())
		}
		if !tc.inline {
			tt.ClickAt(ui.Point{X: 28, Y: 22})
			tt.Advance(time.Second)
			tt.Frame()
		}
		if err := tt.Click("Option1"); err != nil || value.Peek() != "1" || changes != 1 {
			t.Errorf("%+v value=%s changes=%d err=%v", tc, value.Peek(), changes, err)
		}
		tt.Close()
	}
}

// TestStepper 验证步进边界、触控热区和变更次数。
func TestStepper(t *testing.T) {
	for _, touch := range []bool{true, false} {
		value := ui.NewSignal(10)
		changes := 0
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
			ApplyTheme(theme)
			FormRow(FormRowOpt{Title: "Size", Control: func() { Stepper(value, 10, 11, "pt").OnChange(func() { changes++ }) }})
		}, 390, 160)
		defer tt.Close()
		for _, step := range []struct {
			button      string
			want, calls int
		}{{"−", 10, 0}, {"+", 11, 1}, {"+", 11, 1}, {"−", 10, 2}} {
			r, ok := tt.Find(step.button)
			if !ok || touch && (r.W != 44 || r.H != 44) {
				t.Fatal(step, r)
			}
			tt.Click(step.button)
			if value.Peek() != step.want || changes != step.calls || !tt.HasText(fmt.Sprintf("%dpt", step.want)) {
				t.Fatal(step, value.Peek(), changes, tt.Texts())
			}
		}
	}
}

// TestSettingSegments 验证分段标题与普通设置行使用相同左线。
func TestSettingSegments(t *testing.T) {
	for _, dark := range []bool{true, false} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			SettingPage("", nil, func() {
				SettingSection("Size", func() {
					FormRow(FormRowOpt{Title: "Preset", Kind: FormKindSegmented, Value: ui.NewSignal("a"), Select: SelectOpt{Options: []SelectOption{{Value: "a", Label: "Small"}, {Value: "b", Label: "Large"}}}})
					FormRow(FormRowOpt{Title: "Body", Control: func() { Stepper(ui.NewSignal(12), 10, 24) }})
				})
			})
		}, 390, 600)
		defer tt.Close()
		p, _ := tt.Find("Preset")
		b, _ := tt.Find("Body")
		if p.X != b.X || p.W == 0 {
			t.Fatal(p, b)
		}
	}
}

// TestFiveSegmentFit 验证五档短标签能平铺，宽度不足回退整行选择。
func TestFiveSegmentFit(t *testing.T) {
	for _, w := range []float32{180, 390} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			items := []SelectOption{}
			for _, v := range []string{"极小", "小", "标准", "大", "特大"} {
				items = append(items, SelectOption{Value: v, Label: v})
			}
			FormRow(FormRowOpt{Title: "Preset", Kind: FormKindSegmented, Value: ui.NewSignal("标准"), Select: SelectOpt{Options: items}})
		}, w, 200)
		tt.Frame()
		if tt.HasText("特大") != (w == 390) {
			t.Errorf("%g %v", w, tt.Texts())
		}
		tt.Close()
	}
}

// TestSettingSegmentSurfaces 验证浮卡分组内的三档和五档分段与普通行共用正文左线。
func TestSettingSegmentSurfaces(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, count := range []int{3, 5} {
			theme, _ := BuildTheme("floating", "one", dark, ThemeOptions{Touch: true})
			labels := []string{"极小", "小", "标准", "大", "特大"}[:count]
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(style.Padding(0, 8), style.Height(style.Fill)).Children(func() {
					SettingPage("", nil, func() {
						SettingSection("Display", func() {
							options := make([]SelectOption, count)
							for i, v := range labels {
								options[i] = SelectOption{Value: v, Label: v}
							}
							FormRow(FormRowOpt{Title: "Preset", Kind: FormKindSegmented, Value: ui.NewSignal(labels[0]), Select: SelectOpt{Options: options}})
							FormRow(FormRowOpt{Title: "Body", Control: func() { Stepper(ui.NewSignal(15), 10, 24) }})
						})
					})
				})
			}, 390, 500)
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			title, _ := tt.Find("Preset")
			body, _ := tt.Find("Body")
			if title.X != 40 || title.X != body.X || title.H != theme.Typography.UILineHeight {
				t.Fatal(title, body)
			}
			for i, label := range labels {
				r, ok := tt.Find(label)
				if !ok || r.H != 44 || abs(int(r.W*float32(count)-310)) > count || i == 0 && r.X != 40 || i == count-1 && r.X+r.W != 350 {
					t.Fatal(count, r)
				}
				if i != 0 {
					continue
				}
				im := tt.Image()
				x, y := int(r.X), int(r.Y)
				card := im.RGBAAt(x-5, y+22)
				track := im.RGBAAt(x+2, y+22)
				slider := im.RGBAAt(x+14, y+8)
				if card == track || track == slider || card == slider {
					t.Fatal(card, track, slider)
				}
				for dy := 0; dy < 44; dy++ {
					if (im.RGBAAt(x+14, y+dy) == track) != (dy < 4 || dy >= 40) {
						t.Fatal(dy, r)
					}
				}
				if im.RGBAAt(x+3, y+22) != track || im.RGBAAt(x+4, y+22) != slider {
					t.Fatal("horizontal inset", r)
				}
			}
		}
	}
}
