package kit

import (
	"fmt"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"image/color"
	"strings"
	"testing"
)

// TestInput 验证输入的公开交互。
func TestInput(t *testing.T) {
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"controlled-local-input", func(t *testing.T) {
			value := ""
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				local := ui.NewSignal(value)

				e := TextArea(local).Label("Message")

				e.OnChange(func() { value = local.Peek() })
			}, 400, 200)
			if err := tt.Click("Message"); err != nil {
				t.Fatal(err)
			}
			tt.Compose("中文", 2)
			if value != "" {
				t.Fatal(value)
			}
			tt.Type("中文 input")
			tt.Frame()
			if value != "中文 input" {
				t.Fatal(value)
			}
			tt.Command("selectAll")
			tt.Command("copy")
			if tt.Clipboard() != value {
				t.Fatal(tt.Clipboard())
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestInputVariants 验证输入框的高度、边线、只读和无边框变体。
func TestInputVariants(t *testing.T) {
	// 1. 每一行用一组选项渲染单行输入，再检查公开表现。
	theme := OneLight()
	rgba := func(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, c.A} }
	tests := []struct {
		name string
		opt  InputOpt
		run  func(t *testing.T, tt *ui.Tester, bounds ui.Rect, value *string)
	}{
		{"default-is-28-high-with-border", InputOpt{}, func(t *testing.T, tt *ui.Tester, b ui.Rect, _ *string) {
			if b.H != 28 {
				t.Fatalf("height=%v", b.H)
			}

			if got := tt.Image().RGBAAt(int(b.X), int(b.Y+b.H/2)); got != rgba(theme.Colors.Border.Over(theme.Colors.Input)) {
				t.Fatalf("border=%v", got)
			}
		}},
		{"invalid-uses-danger-border", InputOpt{Invalid: true}, func(t *testing.T, tt *ui.Tester, b ui.Rect, _ *string) {
			if got := tt.Image().RGBAAt(int(b.X), int(b.Y+b.H/2)); got != rgba(theme.Colors.Danger) {
				t.Fatalf("border=%v", got)
			}
		}},
		{"focused-uses-focus-border", InputOpt{}, func(t *testing.T, tt *ui.Tester, b ui.Rect, _ *string) {
			if err := tt.Click("Field"); err != nil {
				t.Fatal(err)
			}
			if got := tt.Image().RGBAAt(int(b.X), int(b.Y+b.H/2)); got != rgba(theme.Colors.BorderFocused) {
				t.Fatalf("border=%v", got)
			}
		}},
		{"read-only-ignores-typing", InputOpt{ReadOnly: true}, func(t *testing.T, tt *ui.Tester, _ ui.Rect, value *string) {
			if err := tt.Click("Field"); err != nil {
				t.Fatal(err)
			}
			tt.Type("more")
			tt.Frame()
			if *value != "fixed" {
				t.Fatalf("value=%q", *value)
			}
		}},
		{"read-only-has-no-border-or-fill", InputOpt{ReadOnly: true}, func(t *testing.T, tt *ui.Tester, b ui.Rect, _ *string) {
			outside := tt.Image().RGBAAt(int(b.X)-4, int(b.Y+b.H/2))
			if b.H != 28 {
				t.Fatalf("height=%v", b.H)
			}
			for _, p := range [][2]int{{int(b.X), int(b.Y + b.H/2)}, {int(b.X) + 3, int(b.Y) + 3}, {int(b.X+b.W) - 1, int(b.Y + b.H/2)}} {
				if got := tt.Image().RGBAAt(p[0], p[1]); got != outside {
					t.Fatalf("pixel %v=%v differs from surrounding %v", p, got, outside)
				}
			}
		}},
		{"borderless-draws-no-border", InputOpt{Borderless: true}, func(t *testing.T, tt *ui.Tester, b ui.Rect, _ *string) {
			inside := tt.Image().RGBAAt(int(b.X), int(b.Y+b.H/2))
			outside := tt.Image().RGBAAt(int(b.X)-4, int(b.Y+b.H/2))
			if inside != outside {
				t.Fatalf("inside=%v outside=%v", inside, outside)
			}
		}},
		{"leading-icon-is-drawn-in-left-padding", InputOpt{Leading: IconSearch}, func(t *testing.T, tt *ui.Tester, b ui.Rect, _ *string) {
			background := rgba(theme.Colors.Input)
			drawn := false
			for y := int(b.Y) + 7; y < int(b.Y+b.H)-7 && !drawn; y++ {
				for x := int(b.X) + 9; x < int(b.X)+23; x++ {
					drawn = drawn || tt.Image().RGBAAt(x, y) != background
				}
			}
			if !drawn {
				t.Fatal("icon missing")
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := "fixed"
			var boundsElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Padding(16)).Children(func() {
					local := ui.NewSignal(value)

					e := TextInputWith(local, test.opt).Label("Field")
					boundsElement = e

					e.OnChange(func() { value = local.Peek() })
				})
			}, 300, 120)
			tt.Frame()
			bounds := boundsElement.Bounds()
			test.run(t, tt, bounds, &value)
		})
	}
}

// TestInputLeadingClipsText 验证带前缀图标的输入框里，滚动的长文字不会画到图标和图标右侧的间距下面。
func TestInputLeadingClipsText(t *testing.T) {
	theme := OneLight()
	tests := []struct {
		name string
		opt  InputOpt
	}{
		{"bordered", InputOpt{Leading: IconFolder}},
		{"invalid", InputOpt{Leading: IconFolder, Invalid: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := "/a/very/long/path/that/does/not/fit/inside/the/small/input/box/at/all/so/it/scrolls"
			var boundsElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Padding(16)).Children(func() {
					local := ui.NewSignal(value)

					e := TextInputWith(local, test.opt).Label("Field").Style(s.Width(160))
					boundsElement = e
				})
			}, 300, 120)
			tt.Click("Field")
			tt.Key(0, ui.KeyEnd)
			tt.MoveTo(ui.Point{})
			tt.Frame()
			bounds := boundsElement.Bounds()
			// 图标占 [9, 23)，其后 8 是间距，文字区从 31 开始：间距内不能有任何笔画。
			background := color.RGBA{theme.Colors.Input.R, theme.Colors.Input.G, theme.Colors.Input.B, theme.Colors.Input.A}
			for y := int(bounds.Y) + 4; y < int(bounds.Y+bounds.H)-4; y++ {
				for x := int(bounds.X) + 24; x < int(bounds.X)+31; x++ {

					if got := tt.Image().RGBAAt(x, y); got != background {
						t.Fatalf("text drawn beside the icon at (%d,%d): %v", x, y, got)
					}
				}
			}
		})
	}
}

// TestSearchField 验证桌面搜索框高度、初始焦点和清除反馈。
func TestSearchField(t *testing.T) {
	for _, id := range []string{"workbench", "floating"} {
		theme, _ := BuildTheme(id, "one", false)
		query := ui.NewSignal("")
		changes := 0
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			SearchField(query, SearchFieldOpt{Placeholder: "Filter", FocusOnOpen: true}).OnChange(func() { changes++ })
		}, 390, 120)
		defer tt.Close()
		r, ok := tt.Find("Filter")
		if !ok || r.H != theme.Metrics.ControlHeight || !tt.Focused("Filter") || tt.HasText("Clear search") {
			t.Fatal(id, r)
		}
		tt.Type("abc")
		before := changes
		if err := tt.Click("Clear search"); err != nil || query.Peek() != "" || changes != before+1 || !tt.Focused("Filter") || tt.HasText("Clear search") {
			t.Fatal(id, err, query.Peek(), changes, tt.Texts())
		}
	}
}

// TestSearchFieldClearGeometry 检查清除按钮的可见底色、边线和未缩小的热区。
func TestSearchFieldClearGeometry(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{{"desktop", false}, {"touch", true}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "one", false, ThemeOptions{Touch: tc.touch})
			theme.Colors.Hover, theme.Colors.Active, theme.Colors.BorderFocused = s.Hex("#00914a"), s.Hex("#ae4000"), s.Hex("#244bff")
			var field *ui.TextInputElement
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Padding(12)).Children(func() {
					field = SearchField(ui.NewSignal("workspace"), SearchFieldOpt{Placeholder: "Filter", FocusOnOpen: true})
				})
			}, 320, 80)
			defer tt.Close()
			outer := field.LayoutBounds()
			hit, ok := tt.Find("Clear search")
			spec := theme.IconButtonStyle(IconButtonRow)
			if !ok || hit.W != spec.Target || hit.H != spec.Target || !tt.Focused("Filter") {
				t.Fatal("未保留清除按钮热区或输入焦点", hit, spec)
			}
			tt.MoveTo(hit.Center())
			for _, color := range []s.Color{theme.Colors.Hover, theme.Colors.Active} {
				img := tt.Image()
				startX, startY, endX, endY := img.Bounds().Max.X, img.Bounds().Max.Y, 0, 0
				for y := int(outer.Y); y < int(outer.Y+outer.H); y++ {
					for x := int(outer.X); x < int(outer.X+outer.W); x++ {
						c := img.RGBAAt(x, y)
						if c.R == color.R && c.G == color.G && c.B == color.B {
							startX, startY, endX, endY = min(startX, x), min(startY, y), max(endX, x+1), max(endY, y+1)
						}
					}
				}
				top, end, bottom := float32(startY)-outer.Y, outer.X+outer.W-float32(endX), outer.Y+outer.H-float32(endY)
				if top <= 1 || top != end || top != bottom || endX-startX != endY-startY {
					t.Fatalf("清除底色间距：上/右/下 = %g/%g/%g", top, end, bottom)
				}
				radius := theme.NestedRadius(theme.Metrics.Radius, top)
				if radius+top != theme.Metrics.Radius {
					t.Fatalf("内圆角 %g 与外圆角 %g 不同心", radius, theme.Metrics.Radius)
				}
				// 从最上边一行的纯色切线核对实际绘制的圆角；允许一个抗锯齿像素。
				cut := endX - 1
				for cut >= startX {
					c := img.RGBAAt(cut, startY)
					if c.R == color.R && c.G == color.G && c.B == color.B {
						break
					}
					cut--
				}
				if gap := endX - 1 - cut; abs(gap-int(radius)) > 1 {
					t.Fatalf("圆角切线缩进 = %d，预期圆角 = %g", gap, radius)
				}
				if !pixelNear(tt, outer.X+outer.W-1, hit.Center().Y, theme.Colors.BorderFocused, 5) {
					t.Fatal("右侧聚焦边线被覆盖")
				}
				tt.Press(hit.Center(), 0)
			}
		})
	}
}

// TestToolbarInput 验证地址栏高度及无描边底色。
func TestToolbarInput(t *testing.T) {
	for _, touch := range []bool{true, false} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Row().Children(func() { ToolbarInput(ui.NewSignal(""), InputOpt{Placeholder: "URL"}).Label("URL") })
		}, 390, 100)
		defer tt.Close()
		r, _ := tt.Find("URL")
		h := theme.Metrics.ControlHeight
		if touch {
			h = 44
		}
		if r.H != h || !pixelNear(tt, r.Center().X, r.Y, theme.Colors.Inset, 1) {
			t.Fatal(r)
		}
	}
}

// TestBorderlessComment 验证评论框聚焦前后都露出容器底色，没有额外描边。
func TestBorderlessComment(t *testing.T) {
	for _, touch := range []bool{false, true} {
		theme, _ := BuildTheme("floating", "one", false, ThemeOptions{Touch: touch})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(s.Padding(12), s.Background(theme.Colors.Accent)).Children(func() { TextAreaWith(ui.NewSignal(""), InputOpt{Borderless: true}).Label("Comment") })
		}, 350, 180)
		defer tt.Close()
		r, _ := tt.Find("Comment")
		for range 2 {
			if r.X != 12 || !pixelNear(tt, r.Center().X, r.Y, theme.Colors.Accent, 1) || !pixelNear(tt, r.Center().X, r.Center().Y, theme.Colors.Accent, 1) {
				t.Fatal(touch, r)
			}
			tt.Click("Comment")
		}
	}
}

// testInputThemes 覆盖三个主题的明暗与设备密度。
func testInputThemes(t *testing.T, test func(*testing.T, Theme)) {
	t.Helper()
	for _, id := range []string{"workbench", "floating", "sharp"} {
		for _, dark := range []bool{false, true} {
			for _, touch := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/dark=%t/touch=%t", id, dark, touch), func(t *testing.T) {
					theme, _ := BuildTheme(id, "one", dark, ThemeOptions{Touch: touch})
					test(t, theme)
				})
			}
		}
	}
}

// TestInputTouchChrome 验证长文的渐隐不影响边框，聚焦有独立描边。
func TestInputTouchChrome(t *testing.T) {
	testInputThemes(t, func(t *testing.T, theme Theme) {
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(s.Padding(16), s.Background(theme.Colors.Panel)).Children(func() {
				TextInput(ui.NewSignal(strings.Repeat("M", 70))).Label("Field").Style(s.Width(161))
			})
		}, 280, 120)
		defer tt.Close()
		tt.Frame() // 宽度发布后，渐隐已绘制。
		r, _ := tt.Find("Field")
		y := r.Center().Y
		x := r.X + r.W - 1
		if !pixelNear(tt, x, y, theme.Colors.Border.Over(theme.Colors.Input), 1) {
			t.Fatal("long text erased the right border", r)
		}
		if theme.Touch {
			tt.FingerDown(r.Center())
			tt.FingerUp(r.Center())
		} else {
			tt.Click("Field")
			tt.MoveTo(ui.Point{})
		}
		if !tt.Focused("Field") || !pixelNear(tt, x, y, theme.Colors.BorderFocused, 1) {
			t.Fatal("focus border is missing", r)
		}
	})
}

// TestTextAreaLineBounds 验证单行初值、多行增长及最大行数。
func TestTextAreaLineBounds(t *testing.T) {
	testInputThemes(t, func(t *testing.T, theme Theme) {
		message := ui.NewSignal("First line")
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			TextAreaWith(message, InputOpt{}).Lines(1, 4).Label("Message").Style(s.Width(200))
		}, 260, 180)
		defer tt.Close()
		for _, lines := range []int{1, 2, 4, 5, 1} {
			message.Set(strings.TrimSpace(strings.Repeat("First line\n", lines)))
			tt.Frame()
			r, ok := tt.Find("Message")
			want := float32(min(lines, 4))*theme.Typography.UILineHeight + 2*(theme.Space(1)+1)
			if !ok || r.H != want {
				t.Fatalf("%d lines: height %g, want %g", lines, r.H, want)
			}
		}
	})
}

// TestInputRoles 验证工具型与字段型的高度、底色及动态错误状态的优先级。
func TestInputRoles(t *testing.T) {
	testInputThemes(t, func(t *testing.T, theme Theme) {
		for _, tc := range []struct {
			role       InputRole
			fill, idle s.Color
		}{
			{InputRoleField, theme.Colors.Input, theme.Colors.Border},
			{InputRoleUtility, theme.Colors.Inset, s.Transparent},
		} {
			t.Run(string(tc.role), func(t *testing.T) {
				invalid := ui.NewSignal(false)
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Column().Style(s.Padding(16), s.Background(theme.Colors.Panel)).Children(func() {
						TextInputWith(ui.NewSignal(""), InputOpt{Role: tc.role, DynamicInvalid: invalid.Get}).Label("Input").Style(s.Width(180))
					})
				}, 240, 120)
				defer tt.Close()
				r, ok := tt.Find("Input")
				height := theme.Metrics.ControlHeight
				if theme.Touch {
					height = 44
				}
				if !ok || r.H != height || !pixelNear(tt, r.Center().X, r.Center().Y, tc.fill, 1) || !pixelNear(tt, r.Center().X, r.Y, tc.idle.Over(tc.fill), 1) {
					t.Fatalf("input bounds or chrome: %v", r)
				}
				tt.Key(0, ui.KeyTab)
				outside := !theme.Touch && theme.Style.FocusOutside
				focusBorder := theme.Colors.BorderFocused
				if outside {
					focusBorder = tc.idle.Over(tc.fill)
				}
				for _, state := range []struct {
					bad    bool
					border s.Color
				}{{false, focusBorder}, {true, theme.Colors.Danger}, {false, focusBorder}} {
					invalid.Set(state.bad)
					tt.Frame()
					access, ok := tt.AccessByRole(ui.RoleTextField, "Input")
					if !ok || access.Invalid != state.bad || !tt.Focused("Input") || !pixelNear(tt, r.Center().X, r.Y, state.border, 1) {
						t.Fatalf("invalid=%v: wrong inner border at %v", state.bad, r)
					}
					if outside {
						outer := theme.Colors.BorderFocused
						if state.bad {
							outer = theme.Colors.Panel
						}
						for _, dy := range []float32{1, 2} {
							if !pixelNear(tt, r.Center().X, r.Y-dy, outer, 1) {
								t.Fatalf("invalid=%v: wrong outer ring pixel %g points from %v", state.bad, dy, r)
							}
						}
					}
				}
			})
		}
	})
}
