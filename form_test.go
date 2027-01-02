package kit

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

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

// TestFieldDynamicDescription 验证说明响应更新，空说明不占位，错误仍优先显示。
func TestFieldDynamicDescription(t *testing.T) {
	for _, message := range []string{"", "Required."} {
		t.Run(fmt.Sprintf("error=%v", message != ""), func(t *testing.T) {
			description := ui.NewSignal("")
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(style.Gap(theme.Space(3))).Children(func() {
					Field(FieldOpt{Label: "Name", Description: "Static", DynamicDescription: description.Get, Error: message}, func() ui.Element {
						return TextInput(ui.NewSignal("")).Element
					})
					ui.Text("Next field")
				})
			}, 400, 200)
			defer tt.Close()
			for _, hint := range []string{"", "First hint", "Second hint", ""} {
				description.Set(hint)
				tt.Frame()
				a11y, ok := tt.AccessByRole(ui.RoleTextField, "Name")
				if !ok || (message == "" && a11y.Description != hint) || a11y.Invalid != (message != "") || tt.HasText("Static") {
					t.Fatalf("description %q: access = %+v, texts = %v", hint, a11y, tt.Texts())
				}
				control := a11y.Bounds
				bottom := control.Y + control.H
				shown := hint
				if message != "" {
					shown = message
					if hint != "" && tt.HasText(hint) {
						t.Fatalf("description shown with error: %v", tt.Texts())
					}
				}
				if shown != "" {
					bounds, found := tt.Find(shown)
					if !found || bounds.Y-bottom != theme.Space(1) {
						t.Fatalf("%q bounds %v, control %v", shown, bounds, control)
					}
					bottom = bounds.Y + bounds.H
				}
				next, _ := tt.Find("Next field")
				if next.Y-bottom != theme.Space(3) {
					t.Fatalf("next field gap = %v, want %v", next.Y-bottom, theme.Space(3))
				}
			}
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
		SettingPage(SettingPageOpt{Title: "Settings", Actions: func() { Button("Apply") }}, func() {
			for s := 0; s < 4; s++ {

				section := SettingSection(SettingSectionOpt{Title: fmt.Sprintf("Section %d", s)}, func() {
					for r := 0; r < 4; r++ {

						row := FormRow(FormRowOpt{Title: fmt.Sprintf("Row %d-%d", s, r), Action: func() {}})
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
			if title.X != 28 {
				t.Fatalf("section title x=%v want 16", title.X)
			}
			header, _ := tt.Find("Settings")
			if header.X != 16 {
				t.Fatalf("page title x=%v want 16", header.X)
			}
			if got := sectionBounds.X + sectionBounds.W; got > 736 {
				t.Fatalf("section right edge %v exceeds the 720 max width", got)
			}
			if sectionBounds.W < 600 {
				t.Fatalf("section width %v: content should fill up to the max width", sectionBounds.W)
			}
		}},
		{"row-height-at-least-36", func(t *testing.T) {
			if rowBounds.H < 40 {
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

// TestSettingCardLayout 检查两种输入宽度、共用左边线和卡片之间的留白。
func TestSettingCardLayout(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		touch                bool
		width, inset, height float32
		stacked              bool
	}{
		{"desktop narrow", false, 475, 12, 40, true}, {"desktop wide", false, 476, 12, 40, false},
		{"touch narrow", true, 475, 16, 44, true}, {"touch wide", true, 476, 16, 44, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var first, next, text, choice ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(style.Width(tc.width), style.Gap(theme.Space(6))).Children(func() {
					first = SettingSection(SettingSectionOpt{Title: "Basic", Footer: "Help"}, func() {
						text = FormRow(FormRowOpt{Title: "Address", Text: ui.NewSignal("server.test")})
						choice = FormRow(FormRowOpt{Title: "Shell", Select: ui.NewSignal("zsh")})
					})
					next = SettingSection(SettingSectionOpt{}, func() { FormRow(FormRowOpt{Title: "Delete", Action: func() {}}) })
				})
			}, tc.width, 320)
			defer tt.Close()
			tt.Frame()
			for _, label := range []string{"Basic", "Address", "Shell", "Help"} {
				r, ok := tt.Find(label)
				if !ok || r.X != tc.inset {
					t.Fatalf("%s at %v, want x=%v", label, r, tc.inset)
				}
			}
			label, _ := tt.Find("Address")
			a, ok := tt.AccessByRole(ui.RoleTextField, "Address")
			value := a.Bounds
			if !ok || (value.Y >= label.Y+label.H) != tc.stacked {
				t.Fatalf("input %v label %v stacked=%v", value, label, tc.stacked)
			}
			sh, _ := tt.Find("Shell")
			zsh, ok := tt.Find("zsh")
			if !ok || zsh.X <= sh.X || zsh.Y >= sh.Y+sh.H {
				t.Fatalf("select %v label %v", zsh, sh)
			}
			if choice.Bounds().H < tc.height || next.Bounds().Y-(first.Bounds().Y+first.Bounds().H) != 24 {
				t.Fatalf("choice / sections: %v %v %v", choice.Bounds(), first.Bounds(), next.Bounds())
			}
			b := choice.Bounds()
			x := b.W / 2
			if !pixelNear(tt, x, text.Bounds().Y+text.Bounds().H, theme.settingsLine, 1) && !pixelNear(tt, x, b.Y-1, theme.settingsLine, 1) {
				t.Fatalf("missing row divider: %v %v pixel %v want %v", text.Bounds(), b, tt.Image().RGBAAt(int(x), int(b.Y)-1), theme.settingsLine)
			}
			if !pixelNear(tt, x, b.Y+b.H-1, theme.settingsLine, 1) || !pixelNear(tt, x, b.Y+b.H-2, theme.settingsCard, 1) {
				t.Fatal("card bottom should have only its 1pt outline")
			}
		})
	}
}

func TestStepper(t *testing.T) {
	for _, tc := range []struct {
		name            string
		touch, options  bool
		width, hit, end float32
	}{
		{"desktop", false, false, 390, 24, 8},
		{"touch", true, false, 390, 44, 6},
		{"narrow touch", true, false, 180, 44, 6},
		{"narrow touch options", true, true, 180, 44, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(10)
			if tc.options {
				value.Set(0)
			}
			changes := 0
			var row ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				ui.Column().Style(style.Padding(16)).Children(func() {
					SettingSection(SettingSectionOpt{}, func() {
						row = FormRow(FormRowOpt{Title: "Narrow screen must give priority to this control", Trailing: func() {
							if tc.options {
								StepperOptions(value, []string{"Tight", "Standard"}).OnChange(func() { changes++ })
							} else {
								Stepper(value, 10, 11, "pt").OnChange(func() { changes++ })
							}
						}})
					})
				})
			}, tc.width, 160)
			defer tt.Close()
			left, leftOK := tt.Find("−")
			right, rightOK := tt.Find("+")
			bounds := row.Bounds()
			if !leftOK || !rightOK || left.W != tc.hit || left.H != tc.hit || right.W != tc.hit || right.H != tc.hit ||
				left.X < bounds.X+tc.end || bounds.X+bounds.W-right.X-right.W != tc.end || left.Center().Y != right.Center().Y {
				t.Errorf("stepper hit boxes: row=%v minus=%v plus=%v", bounds, left, right)
			}
			for _, step := range []struct {
				button      string
				want, calls int
			}{{"−", 0, 0}, {"+", 1, 1}, {"+", 1, 1}, {"−", 0, 2}} {
				tt.Click(step.button)
				want, label := step.want+10, fmt.Sprintf("%dpt", step.want+10)
				if tc.options {
					want, label = step.want, []string{"Tight", "Standard"}[step.want]
				}
				left, _ = tt.Find("−")
				right, _ = tt.Find("+")
				text, found := tt.Find(label)
				if !found || left.X < bounds.X+tc.end || bounds.X+bounds.W-right.X-right.W != tc.end || text.X < left.X+left.W || text.X+text.W > right.X {
					t.Errorf("value %q at %v: minus=%v plus=%v row=%v", label, text, left, right, bounds)
				}
				if value.Peek() != want || changes != step.calls || !tt.HasText(label) {
					t.Fatal(step, value.Peek(), changes, tt.Texts())
				}
			}
		})
	}
}

// TestSettingSegments 验证分段标题与普通设置行使用相同左线。
func TestInlineHintWrap(t *testing.T) {
	const short = "No results"
	const long = "The settings are not available because the selected server is disconnected. Reconnect to the server to load them again, or select another server in the workspace settings."
	for _, width := range []float32{320, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			var shortRow, longRow ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					shortRow = InlineHint(short, false)
					longRow = InlineHintWith(long, false, InlineHintOpt{Inset: 16})
				})
			}, width, 300)
			defer tt.Close()
			body, ok := tt.Find(long)
			if !ok || body.X != 16 || body.X+body.W > width-16 || body.H <= theme.Typography.CaptionLineHeight || shortRow.Bounds().H != theme.Metrics.ControlHeight || longRow.Bounds().H <= shortRow.Bounds().H {
				t.Fatalf("short=%v long=%v text=%v", shortRow.Bounds(), longRow.Bounds(), body)
			}
		})
	}
}

// TestSettingConcentricInsets 核对输入和标签贴近卡角时的留白。
func TestSettingConcentricInsets(t *testing.T) {
	for _, tc := range []struct {
		name, preset        string
		touch               bool
		outer, inner, inset float32
	}{
		{"workbench", "workbench", false, 8, 4, 4},
		{"floating", "floating", false, 12, 8, 4},
		{"sharp", "sharp", false, 0, 0, 4},
		{"touch", "workbench", true, 20, 12, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme(tc.preset, "one", false, ThemeOptions{Touch: tc.touch})
			if theme.Metrics.RadiusLarge != tc.outer || theme.Metrics.Radius != tc.inner || tc.outer > 0 && theme.ConcentricRadius(tc.inner, tc.inset) != tc.outer {
				t.Fatalf("incorrect radii: %v", theme.Metrics)
			}
			var wide, tags ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Children(func() {
					wide = SettingSection(SettingSectionOpt{}, func() { FormRow(FormRowOpt{Title: "Wide", Text: ui.NewSignal("one")}) })
					tags = SettingSection(SettingSectionOpt{}, func() {
						FormRow(FormRowOpt{Body: func() { SettingTags([]string{"Files", "Commands"}, func(int) bool { return true }, func(int) {}, true) }})
					})
				})
			}, 560, 280)
			defer tt.Close()
			tt.Frame()
			for _, tc2 := range []struct {
				role                     ui.AccessRole
				label                    string
				card                     ui.Element
				top, left, bottom, right bool
			}{
				{ui.RoleTextField, "Wide", wide, true, false, true, true},
				{ui.RoleButton, "Files", tags, true, true, true, false},
			} {
				item, ok := tt.AccessByRole(tc2.role, tc2.label)
				if !ok {
					t.Fatalf("missing %s", tc2.label)
				}
				card, box := tc2.card.Bounds(), item.Bounds
				want := float32(32)
				if tc.touch {
					want = 36
				}
				if box.H != want {
					t.Errorf("%s control height=%v, want %v", tc2.label, box.H, want)
				}
				for _, edge := range []struct {
					check bool
					gap   float32
				}{
					{tc2.top, box.Y - card.Y}, {tc2.left, box.X - card.X}, {tc2.bottom, card.Y + card.H - box.Y - box.H}, {tc2.right, card.X + card.W - box.X - box.W},
				} {
					if edge.check && edge.gap != tc.inset {
						t.Errorf("%s: inset=%v want=%v; card=%v control=%v", tc2.label, edge.gap, tc.inset, card, box)
					}
				}
			}
		})
	}
}

// TestSettingFooterLayout 动态说明隐藏时不得占用额外的组间距。
func TestSettingFooterLayout(t *testing.T) {
	for _, touch := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		shown := ui.NewSignal(false)
		var row, next ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(style.Gap(theme.Space(6))).Children(func() {
				SettingSection(SettingSectionOpt{LiveFooter: func() string {
					if shown.Get() {
						return "Connected"
					}
					return ""
				}}, func() { row = FormRow(FormRowOpt{Title: "Test connection", Action: func() {}}) })
				next = SettingSection(SettingSectionOpt{}, func() { FormRow(FormRowOpt{Title: "Save"}) })
			})
		}, 480, 220)
		tt.Frame()
		if gap := next.Bounds().Y - row.Bounds().Y - row.Bounds().H; gap != 24 {
			t.Errorf("touch=%v: hidden footer leaves %v", touch, gap)
		}
		shown.Set(true)
		tt.Frame()
		footer, ok := tt.Find("Connected")
		if !ok || footer.Y != row.Bounds().Y+row.Bounds().H+8 || next.Bounds().Y-footer.Y-footer.H != 24 {
			t.Errorf("touch=%v: misplaced footer %v, row %v, next %v", touch, footer, row.Bounds(), next.Bounds())
		}
		tt.Close()
	}
}

// TestSettingTrailingInk 检查行尾箭头和操作图标的中心，以及勾选框和开关的右缘。
func TestSettingTrailingInk(t *testing.T) {
	for _, touch := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		var rows []ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			SettingSection(SettingSectionOpt{}, func() {
				rows = append(rows, FormRow(FormRowOpt{Title: "Open", Open: func() {}}))
				rows = append(rows, FormRow(FormRowOpt{Title: "New", Menu: []MenuItem{{Title: "New item"}}}))
				rows = append(rows, FormRow(FormRowOpt{Title: "Shell", Select: ui.NewSignal("zsh")}))
				rows = append(rows, FormRow(FormRowOpt{Title: "Startup", Check: ui.NewSignal(false)}))
				rows = append(rows, FormRow(FormRowOpt{Title: "Enabled", Switch: ui.NewSignal(false)}))
				rows = append(rows, FormRow(FormRowOpt{Title: "Endpoint", Trailing: func() { SettingIconButton(IconCopy, "Copy").OnClick(func() {}) }}))
				rows = append(rows, FormRow(FormRowOpt{Title: "Header", Description: "Two lines", Trailing: func() { SettingIconButton(IconX, "Remove").OnClick(func() {}) }}))
				rows = append(rows, FormRow(FormRowOpt{Title: "Password", Text: ui.NewSignal("secret"), RevealPassword: true}))
			})
		}, 550, 500)
		tt.Frame()
		im := tt.Image()
		bg := theme.settingsCard
		for i, row := range rows[:5] {
			b := row.Bounds()
			if b.W == 0 {
				continue
			}
			right := int(b.X + b.W - theme.Metrics.settingsRowInset)
			first, last := right+20, right-20
			for y := int(b.Center().Y) - 8; y < int(b.Center().Y)+8; y++ {
				for x := right - 10; x <= right+8; x++ {
					px := im.RGBAAt(x, y)
					if abs(int(bg.R)-int(px.R)) > 7 && px.R < bg.R {
						first, last = min(first, x), max(last, x)
					}
				}
			}
			if abs(last-right) > 1 {
				t.Errorf("touch=%v row=%d: ink [%d,%d] does not align at %d", touch, i, first, last, right)
			}
		}
		faceSize, inset := float32(20), float32(10)
		if touch {
			faceSize, inset = 32, 12
		}
		for i, label := range []string{"Copy", "Remove", "Show password"} {
			r := rows[5+i].Bounds()
			hit, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			tt.MoveTo(hit.Center())
			tt.Frame()
			x, y := hit.Center().X, hit.Center().Y
			right := r.X + r.W - inset
			if x+faceSize/2 != right || y != r.Center().Y || (i != 1 && (y-faceSize/2-r.Y != inset || r.Y+r.H-y-faceSize/2 != inset)) ||
				!pixelNear(tt, right-1, y, theme.Colors.Hover, 1) || pixelNear(tt, right, y, theme.Colors.Hover, 1) {
				t.Errorf("touch=%v %s: row=%v hit=%v face=%v inset=%v", touch, label, r, hit, faceSize, inset)
			}
		}

		tt.Close()
	}
}

// TestSettingSurfaceContrast 采样设置页的底色、卡面、细边、分隔线和输入底色。
func TestSettingSurfaceContrast(t *testing.T) {
	for _, palette := range PalettePresets() {
		for _, mode := range []struct {
			name        string
			touch, dark bool
		}{{"desktop-light", false, false}, {"desktop-dark", false, true}, {"touch-light", true, false}, {"touch-dark", true, true}} {
			t.Run(palette.ID+"/"+mode.name, func(t *testing.T) {
				theme, _ := BuildTheme("workbench", palette.ID, mode.dark, ThemeOptions{Touch: mode.touch})
				var first, second, tags ui.Element
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					SettingPage(SettingPageOpt{Title: "Settings"}, func() {
						SettingSection(SettingSectionOpt{}, func() {
							first = FormRow(FormRowOpt{Title: "Address", Text: ui.NewSignal("")})
							second = FormRow(FormRowOpt{Title: "Port"})
						})
						tags = SettingSection(SettingSectionOpt{}, func() {
							FormRow(FormRowOpt{Body: func() { SettingTags([]string{"Files"}, func(int) bool { return false }, func(int) {}, false) }})
						})
					})
				}, 560, 360)
				defer tt.Close()
				tt.Frame()
				im := tt.Image()
				sample := func(x, y float32) style.Color {
					p := im.RGBAAt(int(x), int(y))
					return style.RGB(p.R, p.G, p.B)
				}
				row := second.Bounds()
				field, ok := tt.AccessByRole(ui.RoleTextField, "Address")
				if !ok {
					t.Fatal("missing Address")
				}
				page := sample(row.X-2, row.Center().Y)
				card := sample(row.Center().X, row.Center().Y)
				edge := sample(row.X, row.Center().Y)
				divider := sample(row.Center().X, first.Bounds().Y+first.Bounds().H)
				input := sample(field.Bounds.Center().X, field.Bounds.Center().Y)
				tag, ok := tt.AccessByRole(ui.RoleButton, "Files")
				if !ok || tag.Bounds.W == 0 || tags.Bounds().W == 0 {
					t.Fatal("missing Files")
				}
				tagFill := sample(tag.Bounds.X+tag.Bounds.W/2, tag.Bounds.Y+3)
				header := sample(row.X-2, theme.SettingsHeaderHeight()/2)
				if header != page {
					t.Errorf("page header and page differ: %v vs %v", header, page)
				}
				minSurface := 1.08
				if mode.dark {
					minSurface = 1.35
				}
				if themeContrast(card, page) < minSurface || themeContrast(card, style.Hex("#000000")) <= themeContrast(page, style.Hex("#000000")) {
					t.Errorf("card/page %.3f (want ≥ %.2f, card brighter)", themeContrast(card, page), minSurface)
				}
				if edge != divider || themeContrast(edge, card) < 1.25 {
					t.Errorf("card edge/divider %v %v, edge/card %.3f (want ≥ 1.25)", edge, divider, themeContrast(edge, card))
				}
				if input != page || tagFill != page {
					t.Errorf("input and tag should use the page color: %v %v vs %v", input, tagFill, page)
				}
				for _, pair := range [][2]style.Color{{theme.Colors.TextSecondary, page}, {theme.Colors.TextSecondary, card}} {
					if got := themeContrast(pair[0], pair[1]); got < 4.5 {
						t.Errorf("secondary ink contrast %.3f (want ≥ 4.5)", got)
					}
				}
				t.Logf("page/input=%02x%02x%02x card=%02x%02x%02x edge/divider=%02x%02x%02x card/page=%.3f edge/card=%.3f", page.R, page.G, page.B, card.R, card.G, card.B, edge.R, edge.G, edge.B, themeContrast(card, page), themeContrast(edge, card))
			})
		}
	}
}

// TestSettingsRowTextHeight 检查正文在单行和双行中的实际最小高度及居中。
func TestSettingsRowTextHeight(t *testing.T) {
	for _, mode := range []struct {
		name                    string
		touch                   bool
		single, double, centers float32
	}{{"desktop", false, 40, 60, 22}, {"touch", true, 56, 72, 23}} {
		t.Run(mode.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: mode.touch})
			var single ui.Element
			rows := make(map[string]ui.Element)
			tester := ui.NewTester(func() {
				ApplyTheme(theme)
				SettingSection(SettingSectionOpt{}, func() {
					single = FormRow(FormRowOpt{Title: "Single"})
					rows["Choice"] = FormRow(FormRowOpt{Title: "Choice", Description: "Choice note", Select: ui.NewSignal("foo")})
					rows["Switch"] = FormRow(FormRowOpt{Title: "Switch", Description: "Switch note", Switch: ui.NewSignal(true)})
					rows["Check"] = FormRow(FormRowOpt{Title: "Check", Description: "Check note", Check: ui.NewSignal(true)})
					rows["Input"] = FormRow(FormRowOpt{Title: "Input", Text: ui.NewSignal("text")})
				})
			}, 390, 450)
			defer tester.Close()
			if single.Bounds().H != mode.single {
				t.Fatalf("single row = %v", single.Bounds())
			}
			for _, name := range []string{"Choice", "Switch", "Check", "Input"} {
				first, ok := tester.Find(name)
				last, found := tester.Find(name + " note")
				if name == "Input" {
					input, field := tester.AccessByRole(ui.RoleTextField, name)
					last, found = input.Bounds, field
				}
				row := rows[name].Bounds()
				if !ok || !found || row.H != mode.double || last.Center().Y-first.Center().Y != mode.centers || first.Y-row.Y != row.Y+row.H-last.Y-last.H {
					t.Errorf("%s: row=%v first=%v last=%v", name, row, first, last)
				}
			}
		})
	}
}

// TestSettingTextRowWidth 检查 475/476pt 的输入画法和窄行留白的点击。
func TestSettingTextRowWidth(t *testing.T) {
	for _, tc := range []struct {
		touch         bool
		width, height int
	}{{false, 475, 60}, {false, 476, 40}, {true, 475, 72}, {true, 476, 52}} {
		t.Run(fmt.Sprintf("touch=%v/%d", tc.touch, tc.width), func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var row ui.Element
			value := ui.NewSignal("")
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				SettingSection(SettingSectionOpt{}, func() { row = FormRow(FormRowOpt{Title: "Server", Text: value}) })
			}, float32(tc.width), 150)
			defer tt.Close()
			tt.Frame()
			bounds := row.Bounds()
			field, ok := tt.AccessByRole(ui.RoleTextField, "Server")
			if !ok || bounds.H != float32(tc.height) || bounds.W != float32(tc.width) {
				t.Fatalf("row=%v field=%v", bounds, field.Bounds)
			}
			title, _ := tt.Find("Server")
			ink := tt.Image().RGBAAt(int(field.Bounds.Center().X), int(field.Bounds.Center().Y))
			want := theme.settingsPage
			if tc.width == 475 {
				want = theme.settingsCard
				if field.Bounds.X != bounds.X+theme.Metrics.settingsRowInset || title.Center().Y >= field.Bounds.Center().Y {
					t.Fatalf("title=%v field=%v", title, field.Bounds)
				}
				tt.ClickAt(ui.Point{X: bounds.X + 2, Y: bounds.Center().Y})
				tt.Type("address")
				if value.Peek() != "address" {
					t.Fatalf("click in row padding did not focus input: %q", value.Peek())
				}
			} else if title.Center().Y != field.Bounds.Center().Y {
				t.Fatalf("title=%v field=%v", title, field.Bounds)
			}
			if ink.R != want.R || ink.G != want.G || ink.B != want.B {
				t.Fatalf("input surface=%v, want %v", ink, want)
			}
		})
	}
}

// TestSettingTextRowCaret 验证窄设置卡片里，首尾光标都和字段中间的光标一样完整。
func TestSettingTextRowCaret(t *testing.T) {
	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"mobile-light", false},
		{"mobile-dark", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", tc.dark, ThemeOptions{Touch: true})
			value := ui.NewSignal("test")
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				SettingSection(SettingSectionOpt{}, func() { FormRow(FormRowOpt{Title: "Description", Text: value}) })
			}, 390, 150)
			defer tt.Close()
			const scale = 2
			tt.SetScale(scale)
			field, ok := tt.AccessByRole(ui.RoleTextField, "Description")
			if !ok {
				t.Fatal("missing description input")
			}
			tt.ClickAt(field.Bounds.Center())
			accent := theme.Colors.Accent
			ink := color.RGBA{R: accent.R, G: accent.G, B: accent.B, A: accent.A}
			caretInk := func(key ui.Key) image.Rectangle {
				t.Helper()
				tt.Key(0, key)
				img := tt.Image()
				var bounds image.Rectangle
				for y := int(field.Bounds.Y * scale); y < int((field.Bounds.Y+field.Bounds.H)*scale); y++ {
					for x := int(field.Bounds.X * scale); x < int((field.Bounds.X+field.Bounds.W)*scale); x++ {
						if img.RGBAAt(x, y) == ink {
							bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				if bounds.Empty() {
					t.Fatal("no caret pixels")
				}
				for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
					for x := bounds.Min.X; x < bounds.Max.X; x++ {
						if img.RGBAAt(x, y) != ink {
							t.Fatalf("caret pixel (%d,%d) clipped in %v", x, y, bounds)
						}
					}
				}
				return bounds
			}
			want := caretInk(ui.KeyEnd)
			check := func(key ui.Key, left bool) {
				t.Helper()
				got := caretInk(key)
				if got.Min.Y != want.Min.Y || got.Max.Y != want.Max.Y || got.Dx() != want.Dx() {
					t.Errorf("caret %v clipped: full caret at end of short text is %v", got, want)
				}
				if left && got.Min.X != int(field.Bounds.X*scale) {
					t.Errorf("start caret %v no longer aligns at x=%v", got, field.Bounds.X*scale)
				}
			}
			check(ui.KeyHome, true)
			value.Set(strings.Repeat("test ", 40) + "end")
			check(ui.KeyEnd, false)
			check(ui.KeyHome, true)
		})
	}
}

// TestSettingSearchClearGeometry 检查宽设置卡的搜索框边线不被悬停底色盖住。
func TestSettingSearchClearGeometry(t *testing.T) {
	for _, touch := range []bool{false, true} {
		t.Run(fmt.Sprintf("touch=%v", touch), func(t *testing.T) {
			theme, _ := BuildTheme("floating", "one", false, ThemeOptions{Touch: touch})
			theme.Colors.Hover = style.Hex("#00914a")
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
					SettingSection(SettingSectionOpt{}, func() {
						FormRow(FormRowOpt{Text: ui.NewSignal("model"), Search: true, InputLabel: "Filter"})
					}).Label("Card")
				})
			}, 640, 150)
			defer tt.Close()
			card, _ := tt.Find("Card")
			if err := tt.Focus("Filter"); err != nil {
				t.Fatal(err)
			}
			hit, _ := tt.Find("Clear search")
			tt.MoveTo(hit.Center())
			spec := theme.IconButtonStyle(IconButtonRow)
			d := (theme.Metrics.settingsInsetHeight - spec.Surface) / 2
			edge := card.X + card.W - theme.Metrics.cardControlInset
			if hit.W != spec.Target || hit.H != theme.Metrics.settingsInsetHeight || !tt.Focused("Filter") ||
				!pixelNear(tt, edge-d-1, hit.Center().Y, theme.Colors.Hover, 5) || pixelNear(tt, edge-d, hit.Center().Y, theme.Colors.Hover, 5) {
				t.Fatal("清除底色没有在右边框内等距留白", card, hit, d)
			}
		})
	}
}

// TestSettingPairAndPassword 检查键值输入区和密钥可见性的实际交互。
func TestSettingPairAndPassword(t *testing.T) {
	for _, tc := range []struct {
		width   float32
		stacked bool
	}{{475, true}, {476, false}} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			name, value, secret := ui.NewSignal("Name"), ui.NewSignal("Value"), ui.NewSignal("test-only")
			var pair ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				SettingSection(SettingSectionOpt{}, func() {
					pair = FormRow(FormRowOpt{Text: name, InputLabel: "Header name", SecondText: value, SecondInputLabel: "Header value", Trailing: func() { SettingIconButton(IconX, "Remove") }})
					FormRow(FormRowOpt{Title: "API key", Text: secret, RevealPassword: true})
				})
			}, tc.width, 240)
			defer tt.Close()
			tt.Frame()
			a, _ := tt.AccessByRole(ui.RoleTextField, "Header name")
			b, _ := tt.AccessByRole(ui.RoleTextField, "Header value")
			del, _ := tt.AccessByRole(ui.RoleButton, "Remove")
			if tc.stacked {
				if a.Bounds.X != b.Bounds.X || a.Bounds.H != 36 || b.Bounds.H != 36 || a.Bounds.Y+a.Bounds.H != b.Bounds.Y || pair.Bounds().H != 72 {
					t.Fatalf("name %v value %v row %v", a.Bounds, b.Bounds, pair.Bounds())
				}
			} else if a.Bounds.Y != b.Bounds.Y || a.Bounds.X >= b.Bounds.X || pair.Bounds().H != 60 {
				t.Fatalf("name %v value %v row %v", a.Bounds, b.Bounds, pair.Bounds())
			}
			if del.Bounds.Center().Y != pair.Bounds().Center().Y {
				t.Fatalf("remove not centered: %v in %v", del.Bounds, pair.Bounds())
			}
			tt.ClickAt(b.Bounds.Center())
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("updated")
			if name.Peek() != "Name" || value.Peek() != "updated" {
				t.Fatalf("wrong input edited: %q %q", name.Peek(), value.Peek())
			}
			if input, ok := tt.AccessByRole(ui.RoleTextField, "API key"); !ok || input.Value == "test-only" {
				t.Fatal("API key exposed before reveal")
			}
			if err := tt.Click("Show password"); err != nil {
				t.Fatal(err)
			}
			if input, ok := tt.AccessByRole(ui.RoleTextField, "API key"); !ok || input.Value != "test-only" {
				t.Fatalf("API key not revealed: %+v", input)
			}
			if err := tt.Click("Hide password"); err != nil {
				t.Fatal(err)
			}
			if input, ok := tt.AccessByRole(ui.RoleTextField, "API key"); !ok || input.Value == "test-only" {
				t.Fatal("API key not masked again")
			}
		})
	}
}

func TestSettingCustomFooterLayout(t *testing.T) {
	for _, tc := range []struct {
		name   string
		footer string
	}{{"absent", ""}, {"shown", "Connection error"}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{})
			var row, next ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(style.Gap(theme.Space(6))).Children(func() {
					SettingSection(SettingSectionOpt{FooterVisible: func() bool { return tc.footer != "" }, FooterContent: func() { FieldMessage(MessageDescription, tc.footer) }}, func() { row = FormRow(FormRowOpt{Title: "Connection"}) })
					next = SettingSection(SettingSectionOpt{}, func() { FormRow(FormRowOpt{Title: "Desktop"}) })
				})
			}, 480, 240)
			defer tt.Close()
			end := row.Bounds().Y + row.Bounds().H
			if tc.footer != "" {
				footer, ok := tt.Find(tc.footer)
				if !ok {
					t.Fatal(tt.Texts())
				}
				end = footer.Y + footer.H
			}
			if gap := next.Bounds().Y - end; gap != 24 {
				t.Fatalf("group gap = %v, want 24", gap)
			}
		})
	}
}

// TestSettingSelectInsets 验证短、长选项的灰底留白和行尾箭头对齐。
func TestSettingSelectInsets(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		touch       bool
	}{
		{"desktop/short", "Native", false},
		{"desktop/long", strings.Repeat("Long model name ", 12), false},
		{"touch/short", "Native", true},
		{"touch/long", strings.Repeat("Long model name ", 12), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 在单行卡片实际绘制悬停底框。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var row ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				SettingSection(SettingSectionOpt{}, func() {
					row = FormRow(FormRowOpt{Title: "Mode", Select: ui.NewSignal(tc.label)})
				})
			}, 260, 150)
			defer tt.Close()
			choice, ok := tt.AccessByRole(ui.RolePopUpButton, "Mode")
			if !ok {
				t.Fatal("找不到选择按钮")
			}
			b, r := choice.Bounds, row.Bounds()
			tt.MoveTo(b.Center())
			im := tt.Image()
			// 2. 检查上下及右侧外距，并读取文字和箭头的墨迹范围。
			inset := int(theme.Metrics.cardControlInset)
			x, y := int(b.X+b.W)-int(theme.Metrics.Radius)-2, int(b.Center().Y)
			fill := im.RGBAAt(x, int(r.Y)+inset)
			if b.X+b.W != r.X+r.W-float32(inset) || im.RGBAAt(x, int(r.Y)+inset) != fill || im.RGBAAt(x, int(r.Y+r.H)-inset-1) != fill || im.RGBAAt(x, int(r.Y)+inset-1) == fill || im.RGBAAt(x, int(r.Y+r.H)-inset) == fill {
				t.Fatalf("卡片 %v、按钮 %v，灰底应内缩 %dpt", r, b, inset)
			}
			l, end := int(b.X+b.W), int(b.X)-1
			for yy := y - 9; yy <= y+9; yy++ {
				for xx := int(b.X); xx < int(b.X+b.W); xx++ {
					if im.RGBAAt(xx, yy).R < fill.R-35 {
						l, end = min(l, xx), max(end, xx)
					}
				}
			}
			pad := int(theme.Metrics.settingsRowInset) - inset
			if left, right := l-int(b.X), int(b.X+b.W)-1-end; abs(left-pad) > 2 || abs(right-pad) > 2 {
				t.Fatalf("按钮墨迹左右留白 %d/%dpt，主题留白 %dpt", left, right, pad)
			}
		})
	}
}

// TestFormRowSubtitleAndDescription 检查普通设置行和独立开关行的文字行数和留白。
func TestFormRowSubtitleAndDescription(t *testing.T) {
	ui.TakeTurn(t)
	const title = "Skill"
	subtitle := "~/" + strings.Repeat("long-path/", 20)
	description := strings.Repeat("Read and review changes in this workspace. ", 10)
	for _, test := range []struct {
		name     string
		open     func()
		maxLines int
	}{
		{name: "uncapped", maxLines: 0},
		{name: "single line", maxLines: 1},
		{name: "two lines", maxLines: 2},
		{name: "split two lines", open: func() {}, maxLines: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				SettingSection(SettingSectionOpt{}, func() {
					FormRow(FormRowOpt{Title: title, Subtitle: subtitle, Description: description, DescriptionMaxLines: test.maxLines, Open: test.open, Switch: ui.NewSignal(true), SwitchLabel: "Enable Skill"})
				})
			}, 300, 320)
			defer tt.Close()
			titleBox, _ := tt.Find(title)
			path, _ := tt.Find(subtitle)
			desc, _ := tt.Find(description)
			switchBox, _ := tt.Find("Enable Skill")
			line := theme.Typography.CaptionLineHeight
			if path.H != line || path.Y < titleBox.Y+theme.Typography.UILineHeight || path.X < theme.Metrics.settingsRowInset || path.X+path.W >= switchBox.X || desc.Y < path.Y+path.H {
				t.Fatalf("subtitle not one line beneath title, clear of switch: title=%+v path=%+v desc=%+v switch=%+v", titleBox, path, desc, switchBox)
			}
			if test.maxLines == 0 && desc.H <= 2*line || test.maxLines > 0 && desc.H != float32(test.maxLines)*line {
				t.Fatalf("description height %g, one line %g, limit %d", desc.H, line, test.maxLines)
			}
			if test.open != nil && desc.Y+desc.H >= titleBox.Y+titleBox.H {
				t.Fatalf("description %v does not fit in click target %v", desc, titleBox)
			}
		})
	}
}
