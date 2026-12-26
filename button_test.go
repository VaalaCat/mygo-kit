package kit

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestButton 验证按钮的公开交互。
func TestButton(t *testing.T) {
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"button-keyboard-disabled", func(t *testing.T) {
			count := 0
			disabled := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())

				Button("Run").Disabled(disabled).OnClick(func() {
					count++
				})
			}, 300, 120)
			if err := tt.Click("Run"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			if count != 2 {
				t.Fatal(count)
			}
			disabled.Set(true)
			tt.Frame()
			tt.Click("Run")
			tt.Key(0, ui.KeyEnter)
			if count != 2 {
				t.Fatal(count)
			}
		}},
		{"icon-button-size-and-click", func(t *testing.T) {
			count := 0
			var sizeElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				b := IconButton(IconCopy, "Copy")
				sizeElement = b
				b.OnClick(func() {
					count++
				})
			}, 200, 80)
			tt.Frame()
			size := sizeElement.Bounds()
			if size.W != 28 || size.H != 28 {
				t.Fatalf("size=%v", size)
			}
			if err := tt.Click("Copy"); err != nil || count != 1 {
				t.Fatalf("count=%d err=%v", count, err)
			}
		}},
		{"flush-button-aligns-text-and-hover-changes-only-text", func(t *testing.T) {
			var flushElement, normalElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Padding(0, 16), s.Align(s.Start)).Children(func() {
					flushElement = FlushButton("Refresh")
					normalElement = Button("Refresh")
				})
			}, 300, 120)
			tt.Frame()
			flush, normal := flushElement.Bounds(), normalElement.Bounds()
			if flush.X != 16 || flush.H != 28 || normal.W-flush.W != 16 {
				t.Fatalf("flush=%v normal=%v", flush, normal)
			}

			idle := tt.Image()
			before := idle.RGBAAt(int(flush.X), int(flush.Y)+2)
			tt.MoveTo(ui.Point{X: flush.X + flush.W/2, Y: flush.Y + flush.H/2})
			if after := tt.Image().RGBAAt(int(flush.X), int(flush.Y)+2); after != before || imageDiff(idle, tt.Image()) == 0 {
				t.Fatalf("unexpected flush feedback: %v -> %v", before, after)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestSurfaceButtonFeedback 检查有底色的容器上悬停和按下可辨，键盘也能看到焦点。
func TestSurfaceButtonFeedback(t *testing.T) {
	for _, theme := range []Theme{OneLight(), OneDark()} {
		for _, surface := range []s.Color{theme.Colors.Inset, theme.Colors.Raised} {
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Row().Style(s.Background(surface), s.Padding(8)).Children(func() { SurfaceButton("Quote").Style(s.Width(64)) })
			}, 128, 64)
			check := func(want s.Color) {
				t.Helper()
				if !pixelNear(tt, 24, 20, want, 1) {

					t.Fatalf("button on %v: got %v, want %v", surface, tt.Image().RGBAAt(24, 20), want)
				}
			}
			check(surface)
			tt.Key(0, ui.KeyTab)
			r, _ := tt.Find("Quote")
			if !pixelNear(tt, r.X, r.Y+r.H/2, theme.Colors.BorderFocused, 1) {
				t.Fatal("missing keyboard focus ring")
			}
			tt.MoveTo(ui.Point{X: 24, Y: 20})
			check(theme.Colors.HoverOverlay.Over(surface))
			tt.Press(ui.Point{X: 24, Y: 20}, 0)
			check(theme.Colors.ActiveOverlay.Over(surface))
		}
	}
}

// TestIconButtonStates 对比明暗主题下按钮各状态的实际绘制。
func TestIconButtonStates(t *testing.T) {
	for _, palette := range []struct {
		name  string
		theme Theme
	}{{"light", OneLight()}, {"dark", OneDark()}} {
		t.Run(palette.name, func(t *testing.T) {
			colors := palette.theme.Colors
			rgba := func(ink s.Color) color.RGBA { return color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A} }
			hover := colors.Hover
			selectedHover := colors.Hover
			active := colors.Active
			for _, state := range []struct {
				name                               string
				active, disabled                   bool
				input                              func(*ui.Tester)
				surface, background, outline, icon s.Color
			}{
				{"default", false, false, nil, colors.Canvas, colors.Canvas, colors.Canvas, colors.TextSecondary},
				{"hover", false, false, func(tt *ui.Tester) { tt.MoveTo(ui.Point{X: 30, Y: 30}) }, colors.Canvas, hover, hover, colors.TextSecondary},
				{"pressed", false, false, func(tt *ui.Tester) { tt.Press(ui.Point{X: 30, Y: 30}, 0) }, colors.Canvas, active, active, colors.TextSecondary},
				{"active", true, false, nil, colors.Canvas, active, active, colors.TextSecondary},
				{"active hovered", true, false, func(tt *ui.Tester) { tt.MoveTo(ui.Point{X: 30, Y: 30}) }, colors.Canvas, active, active, colors.TextSecondary},
				{"selected surface hovered", false, false, func(tt *ui.Tester) { tt.MoveTo(ui.Point{X: 30, Y: 30}) }, colors.Selected, selectedHover, selectedHover, colors.TextSecondary},
				{"disabled hovered", true, true, func(tt *ui.Tester) { tt.MoveTo(ui.Point{X: 30, Y: 30}) }, colors.Canvas, colors.Canvas, colors.Canvas, colors.TextSecondary.Alpha(.5).Over(colors.Canvas)},
				{"keyboard focus", false, false, func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) }, colors.Canvas, hover, hover, colors.TextSecondary},
				{"active keyboard focus", true, false, func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) }, colors.Canvas, hover, hover, colors.TextSecondary},
			} {
				t.Run(state.name, func(t *testing.T) {
					// 1. 生成实际控件并施加指针或键盘输入。
					icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0h16v16H0z"/></svg>`))
					tt := ui.NewTester(func() {
						ApplyTheme(palette.theme)

						ui.Row().Style(s.Padding(16), s.Background(state.surface)).Children(func() {
							IconButtonWith(icon, "Action", IconButtonOpt{Active: state.active}).Disabled(state.disabled)
						})
					}, 100, 80)
					if state.input != nil {
						state.input(tt)
					}
					button, _ := tt.Find("Action")
					if button != (ui.Rect{X: 16, Y: 16, W: 28, H: 28}) {
						t.Fatalf("button=%+v", button)
					}
					// 2. 对比 16 宽图标两侧、背景、1pt 描边和圆角外的像素。
					img := tt.Image()
					for _, sample := range []struct {
						x, y int
						want s.Color
					}{{18, 30, state.background}, {16, 30, state.outline}, {22, 30, state.icon}, {21, 30, state.background}, {37, 30, state.icon}, {38, 30, state.background}, {16, 16, state.surface}} {

						got, want := img.RGBAAt(sample.x, sample.y), rgba(sample.want)
						if abs(int(got.R)-int(want.R))+abs(int(got.G)-int(want.G))+abs(int(got.B)-int(want.B)) > 4 {
							t.Errorf("pixel (%d,%d) = %v, want %v", sample.x, sample.y, got, want)
						}
					}
				})
			}
		})
	}
}

// TestCirclePrimaryIconButton 验证圆形按钮的颜色、键盘焦点和激活。
func TestCirclePrimaryIconButton(t *testing.T) {
	for _, palette := range []struct {
		name  string
		theme Theme
	}{{"light", OneLight()}, {"dark", OneDark()}} {
		t.Run(palette.name, func(t *testing.T) {
			colors := palette.theme.Colors
			for _, state := range []struct {
				name       string
				input      func(*ui.Tester)
				background s.Color
				focused    bool
			}{
				{"normal", nil, colors.Accent, false},
				{"hovered", func(tt *ui.Tester) { tt.MoveTo(ui.Point{X: 30, Y: 30}) }, colors.Accent.Mix(colors.AccentText, .10), false},
				{"pressed", func(tt *ui.Tester) { tt.Press(ui.Point{X: 30, Y: 30}, 0) }, colors.Accent.Mix(colors.AccentText, .20), false},
				{"keyboard focus", func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) }, colors.Accent.Mix(colors.AccentText, .10), true},
			} {
				t.Run(state.name, func(t *testing.T) {
					// 1. 通过指针或 Tab 驱动真实按钮，读取离屏像素和布局。
					clicks := 0
					tt := ui.NewTester(func() {
						ApplyTheme(palette.theme)

						ui.Row().Style(s.Padding(16), s.Background(colors.Canvas)).Children(func() {

							CirclePrimaryIconButton(IconPlus, "Send").OnClick(func() {
								clicks++
							})
						})
					}, 100, 80)
					if state.input != nil {
						state.input(tt)
					}
					if bounds, ok := tt.Find("Send"); !ok || bounds != (ui.Rect{X: 16, Y: 16, W: 28, H: 28}) {
						t.Fatalf("button bounds = %+v, found = %v", bounds, ok)
					}
					checkPixel := func(x, y float32, want s.Color, tolerance int) {
						t.Helper()
						if !pixelNear(tt, x, y, want, tolerance) {

							t.Errorf("pixel (%v, %v) = %v, want %v", x, y, tt.Image().RGBAAt(int(x), int(y)), want)
						}
					}
					checkPixel(20, 30, state.background, 1)
					checkPixel(16, 16, colors.Canvas, 1)
					checkPixel(30, 13, colors.Canvas, 1)
					if tt.Focused("Send") != state.focused && state.name != "pressed" {
						t.Fatal("unexpected focus")
					}

					// 2. 在圆环的四条轴线上各检查 2pt，在四条对角线上检查圆弧。
					ring := colors.Canvas
					if state.focused {
						ring = colors.BorderFocused
					}
					for _, point := range [][2]float32{{14, 30}, {15, 30}, {44, 30}, {45, 30}, {30, 14}, {30, 15}, {30, 44}, {30, 45}} {
						checkPixel(point[0], point[1], ring, 1)
					}
					if state.focused {
						for _, point := range [][2]float32{{19, 19}, {40, 19}, {19, 40}, {40, 40}} {
							checkPixel(point[0], point[1], ring, 12)
						}
					}

					// 3. 释放指针或按 Enter，各触发一次按钮。
					switch state.name {
					case "pressed":
						tt.Release(ui.Point{X: 30, Y: 30})
					case "keyboard focus":
						tt.Key(0, ui.KeyEnter)
					default:
						return
					}
					if clicks != 1 {
						t.Fatalf("clicks = %d, want 1", clicks)
					}
				})
			}
		})
	}
}

// TestIconButtonTip 验证带提示的图标按钮：点击、可访问名称和悬停 600ms 后的提示。
func TestIconButtonTip(t *testing.T) {
	// 1. 一个调用同时给出按钮、名称和提示。
	count := 0
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		ui.Row().Style(s.Padding(40)).Children(func() {

			IconButtonTip(IconCopy, "Copy").OnClick(func() {
				count++
			})
		})
	}, 300, 160)
	button, ok := tt.Find("Copy")
	if !ok || button.W != 28 || button.H != 28 {
		t.Fatalf("button %v ok=%v", button, ok)
	}
	// 2. 提示在悬停满 600ms 后出现，点击仍触发按钮。
	tt.MoveTo(ui.Point{X: button.X + button.W/2, Y: button.Y + button.H/2})
	tt.Advance(500 * time.Millisecond)
	before := len(tt.Texts())
	tt.Advance(200 * time.Millisecond)
	if after := len(tt.Texts()); after != before+1 {
		t.Fatalf("tooltip did not appear after 700ms: %v", tt.Texts())
	}
	tt.Click("Copy")
	if count != 1 {
		t.Fatalf("count=%d", count)
	}
}

// firstInkX 返回控件内第一个与背景不同的像素 x（背景取控件上沿内侧的像素）；找不到返回负数。
// 按钮的文字节点和按钮同名，Find 只能拿到整个按钮，所以靠像素量文字起点。
func firstInkX(tt *ui.Tester, control ui.Rect, from, to float32) float32 {

	bg := tt.Image().RGBAAt(int(from)+1, int(control.Y)+3)
	for x := int(from); x < int(to); x++ {
		for y := int(control.Y) + 6; y < int(control.Y+control.H)-6; y++ {
			got := tt.Image().RGBAAt(x, y)
			if abs(int(got.R)-int(bg.R))+abs(int(got.G)-int(bg.G))+abs(int(got.B)-int(bg.B)) > 60 {
				return float32(x)
			}
		}
	}
	return -1
}

// TestStretchedControlsKeepTextAtStart 验证被拉宽的按钮、工具按钮、下拉触发器和链接文字不居中：
// 在 480 宽的纵向容器里（控件拉到 448 宽），文字起点紧跟控件左缘加它自己的左内边距，而不是在控件中央。
func TestStretchedControlsKeepTextAtStart(t *testing.T) {
	// 1. 每个用例画一个被拉宽的控件，padding 是控件的左内边距加边线。
	theme := OneLight()
	space := theme.Space(2)
	selected := ui.NewSignal("a")
	options := []SelectOption{{Value: "a", Label: "Alpha"}}
	tests := []struct {
		name    string
		padding float32
		build   func() ui.Element
	}{
		{"button", space, func() ui.Element { return Button("Plain") }},
		{"primary-button", space, func() ui.Element { return PrimaryButton("Primary") }},
		{"danger-button", space, func() ui.Element { return DangerButton("Danger") }},
		{"flush-button", 0, func() ui.Element { return FlushButton("Flush") }},
		{"tool-button", space, func() ui.Element { return ToolButton(nil, "Tool", false) }},
		{"tool-button-chevron", space, func() ui.Element { return ToolButton(nil, "Menu", true) }},
		{"select-toolbar", space, func() ui.Element { return Select(selected, SelectOpt{Options: options}) }},
		{"select-bordered", space + 1, func() ui.Element {
			return Select(selected, SelectOpt{Options: options, Bordered: true})
		}},
		{"link", 0, func() ui.Element { return Link("Docs") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var controlElement ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)

				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.Space(4))).Children(func() { controlElement = test.build() })
			}, 480, 200)
			tt.Frame()
			control := controlElement.Bounds()
			// 2. 文字笔画起点在左内边距之后几像素内（字形有左侧间距）。
			start := control.X + test.padding
			ink := firstInkX(tt, control, control.X+1+test.padding-1, control.X+control.W/2)
			if control.W < 400 || ink < start || ink > start+4 {
				t.Fatalf("control=%v first ink x=%v, want within [%v, %v]", control, ink, start, start+4)
			}
		})
	}
}

// TestStretchedToolButtonChevronAtEnd 验证被拉宽的带箭头工具按钮：下拉箭头贴右缘内边距，行中部没有内容。
func TestStretchedToolButtonChevronAtEnd(t *testing.T) {
	theme := OneLight()
	var controlElement ui.Element
	tt := ui.NewTester(func() {
		ApplyTheme(theme)

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.Space(4))).Children(func() { controlElement = ToolButton(IconFolder, "Menu", true) })
	}, 480, 200)
	tt.Frame()
	control := controlElement.Bounds()
	// 1. 右侧内边距之内的 12 宽区域有箭头笔画，控件右半部其余位置是空的。
	right := control.X + control.W - theme.Space(2)
	if ink := firstInkX(tt, control, right-IconSizeSmall-1, right+1); ink < 0 {
		t.Fatalf("no chevron at the right edge of %v", control)
	}
	if ink := firstInkX(tt, control, control.X+control.W/2, right-IconSizeSmall-1); ink >= 0 {
		t.Fatalf("content in the middle of the stretched button at x=%v", ink)
	}
}

// TestIconButtonTiers 检查容器尺寸、单按钮覆盖和离开紧凑容器后的默认高度。
func TestIconButtonTiers(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Row().Style(s.Height(28), s.Align(s.Center)).Children(func() {
				IconButtonWith(IconPlus, "compact", IconButtonOpt{Size: IconButtonRow})
				IconButtonWith(IconPlus, "override", IconButtonOpt{Size: IconButtonNav})
			})
			ui.Row().Style(s.Height(36), s.Align(s.Center)).Children(func() { IconButton(IconPlus, "regular") })
		})
	}, 200, 100)
	for _, tc := range []struct {
		label   string
		side, y float32
	}{{"compact", 20, 4}, {"override", 28, 0}, {"regular", 28, 32}} {
		r, ok := tt.Find(tc.label)
		if !ok || r.W != tc.side || r.H != tc.side || r.Y != tc.y {
			t.Errorf("%s = %+v", tc.label, r)
		}
	}
}

// TestButtonChromeAndFocus 比较两种常态外观，并检查外焦点不改变任一控件的边界。
func TestButtonChromeAndFocus(t *testing.T) {
	for _, tc := range []struct {
		name          string
		build         func() ui.Element
		surfaceButton bool
	}{
		{"Button", func() ui.Element { return Button("Control").Style(s.Width(88)) }, true},
		{"Primary", func() ui.Element { return PrimaryButton("Control").Style(s.Width(88)) }, false},
		{"Icon", func() ui.Element { return IconButton(IconCopy, "Control") }, false},
		{"Input", func() ui.Element {
			return TextInputWith(ui.NewSignal(""), InputOpt{Leading: IconCopy}).Label("Control").Style(s.Width(88))
		}, false},
		{"Select", func() ui.Element {
			return Select(ui.NewSignal(""), SelectOpt{Label: "Control", Bordered: true}).Style(s.Width(88))
		}, false},
		{"Surface content", func() ui.Element { return SurfaceButton("Control").Style(s.Width(88)) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			theme.Style = Style{FocusOutside: true}
			theme.Colors.Raised = s.Hex("#ceeeff")
			disabled := ui.NewSignal(false)
			mode := ui.NewSignal(theme)
			tt := ui.NewTester(func() {
				Themed(mode.Get, func() {

					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Background(theme.Colors.Canvas)).Children(func() { tc.build().Disabled(disabled) })
				})
			}, 160, 64)
			bounds, found := tt.Find("Control")
			if !found {
				t.Fatal("missing control")
			}
			x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
			if tc.surfaceButton {
				if !pixelNear(tt, x, bounds.Y+3, theme.Colors.Canvas, 0) {
					t.Fatal("zero ButtonChrome is not ghost")
				}
				theme.Style.ButtonChrome = ButtonChromeSurface
				mode.Set(theme)
				tt.Frame()
				if !pixelNear(tt, x, bounds.Y+3, theme.Colors.Raised, 0) || !pixelNear(tt, x, bounds.Y, theme.Colors.Border.Over(theme.Colors.Raised), 1) {
					t.Fatal("surface button background or rim missing")
				}
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Control") {
				t.Fatal("control did not receive keyboard focus")
			}
			if after, _ := tt.Find("Control"); after != bounds {
				t.Fatalf("focus changed bounds: %v to %v", bounds, after)
			}
			outside := [][2]float32{{bounds.X - 2, y}, {bounds.X - 1, y}, {bounds.X + bounds.W, y}, {bounds.X + bounds.W + 1, y}, {x, bounds.Y - 2}, {x, bounds.Y - 1}, {x, bounds.Y + bounds.H}, {x, bounds.Y + bounds.H + 1}}
			for _, pt := range outside {
				if !pixelNear(tt, pt[0], pt[1], theme.Colors.BorderFocused, 0) {

					t.Errorf("missing ring at %v, control bounds %v, got %v", pt, bounds, tt.Image().RGBAAt(int(pt[0]), int(pt[1])))
				}
			}
			disabled.Set(true)
			tt.Frame()
			for _, pt := range outside {
				if !pixelNear(tt, pt[0], pt[1], theme.Colors.Canvas, 0) {
					t.Errorf("disabled control painted outside at %v", pt)
				}
			}
		})
	}
}

// TestCountIconButton 验证数量图标与同级按钮的热区、光学框、描边和前景色。
func TestCountIconButton(t *testing.T) {
	// 1. 用同一视框的独立 SVG 对照外框，同时检查数字变化后的绘制。
	reference := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65"><rect x="3" y="3" width="18" height="18" rx="5"/></svg>`))
	for _, tc := range []struct {
		name            string
		opt             IconButtonOpt
		disabled, hover bool
	}{{"regular", IconButtonOpt{}, false, false}, {"compact", IconButtonOpt{Size: IconButtonRow}, false, false}, {"hover", IconButtonOpt{}, false, true}, {"active", IconButtonOpt{Active: true}, false, false}, {"primary", IconButtonOpt{Tone: IconButtonPrimary}, false, false}, {"disabled", IconButtonOpt{Tone: IconButtonPrimary}, true, false}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "one", false, ThemeOptions{Touch: true})
			count := ui.NewSignal(1)
			render := func(number bool) *ui.Tester {
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Row().Style(s.Background(theme.Colors.Canvas), s.Padding(8)).Children(func() {
						if number {
							CountIconButton(count.Get, "Tabs", tc.opt).Disabled(tc.disabled)
						} else {
							IconButtonWith(reference, "Tabs", tc.opt).Disabled(tc.disabled)
						}
					})
				}, 64, 64)
				tt.SetScale(4)
				if tc.hover {
					tt.Hover("Tabs")
				}
				return tt
			}
			tt, ref := render(true), render(false)
			defer tt.Close()
			defer ref.Close()
			r, _ := tt.Find("Tabs")
			other, _ := ref.Find("Tabs")
			if r != other || r.W != 44 {
				t.Fatalf("hit area %v vs %v", r, other)
			}
			got, want := tt.Image(), ref.Image()
			cx, cy := int(r.Center().X*4), int(r.Center().Y*4)
			if tc.name == "regular" {
				pixel := got.RGBAAt(cx-24, cy)
				if pixel != (color.RGBA{R: 93, G: 93, B: 93, A: 255}) {
					t.Fatalf("optical frame at 6pt: %v", pixel)
				}
			}
			ink := 0
			for y := cy - 48; y < cy+48; y++ {
				for x := cx - 48; x < cx+48; x++ {
					if got.RGBAAt(x, y) == want.RGBAAt(x, y) {
						continue
					}
					if abs(x-cx) > 20 || abs(y-cy) > 24 {
						t.Fatalf("frame differs at %d,%d", x, y)
					}
					ink++
				}
			}
			if ink == 0 {
				t.Fatal("missing digit")
			}
			count.Set(12)
			tt.Frame()
			if info, ok := tt.AccessNamed("Tabs"); !ok || info.Value != "9+" || imageDiff(got, tt.Image()) == 0 {
				t.Fatalf("count not updated: %+v", info)
			}
		})
	}
}

// TestCountIconButtonInkCenter 验证桌面数字的墨迹中心与外框中心相差不超过 1 点。
func TestCountIconButtonInkCenter(t *testing.T) {
	theme := OneLight()
	count := ui.NewSignal(0)
	const width, height = 64, 64
	render := func(frameOnly bool, scale float32) *ui.Tester {
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Row().Style(s.Padding(8), s.Background(theme.Colors.Canvas)).Children(func() {
				if frameOnly {
					IconButton(theme.countFrame, "Tabs")
				} else {
					CountIconButton(count.Get, "Tabs")
				}
			})
		}, width, height)
		tt.SetScale(scale)
		return tt
	}
	for _, scale := range []float32{1, 2} {
		tt, reference := render(false, scale), render(true, scale)
		blank := reference.Image()
		bounds, _ := tt.Find("Tabs")
		for _, n := range []int{0, 1, 8, 10} {
			t.Run(fmt.Sprintf("count=%d/scale=%g", n, scale), func(t *testing.T) {
				count.Set(n)
				tt.Frame()
				pixels := tt.Image()
				var ink image.Rectangle
				for y := 0; y < pixels.Bounds().Dy(); y++ {
					for x := 0; x < pixels.Bounds().Dx(); x++ {
						if pixels.RGBAAt(x, y) != blank.RGBAAt(x, y) {
							ink = ink.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				x := float32(ink.Min.X+ink.Max.X) / (2 * scale)
				y := float32(ink.Min.Y+ink.Max.Y) / (2 * scale)
				center := bounds.Center()
				if ink.Empty() || math.Abs(float64(x-center.X)) > 1 || math.Abs(float64(y-center.Y)) > 1 {
					t.Fatalf("ink center = (%g,%g), frame center = %v", x, y, center)
				}
			})
		}
		tt.Close()
		reference.Close()
	}
}

// TestIconBadgeInkCenter 验证角标数字与红色底框中心相差不超过 1 点。
func TestIconBadgeInkCenter(t *testing.T) {
	for _, count := range []int{1, 8, 12} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			theme := OneLight()
			render := func(drawNumber bool) *ui.Tester {
				tt := ui.NewTester(func() {
					colors := theme
					if !drawNumber {
						colors.Colors.Panel = colors.Colors.Danger
					}
					ApplyTheme(colors)
					ui.Row().Style(s.Padding(8), s.Background(theme.Colors.Canvas)).Children(func() {
						IconButtonWith(nil, "Badge", IconButtonOpt{BadgeCount: func() int { return count }})
					})
				}, 64, 64)
				tt.SetScale(2)
				return tt
			}
			plain, shown := render(false), render(true)
			defer plain.Close()
			defer shown.Close()
			background, pixels := plain.Image(), shown.Image()
			var badge, ink image.Rectangle
			for y := range pixels.Bounds().Dy() {
				for x := range pixels.Bounds().Dx() {
					pixel := background.RGBAAt(x, y)
					if pixel.R != theme.Colors.Danger.R || pixel.G != theme.Colors.Danger.G || pixel.B != theme.Colors.Danger.B {
						continue
					}
					r := image.Rect(x, y, x+1, y+1)
					badge = badge.Union(r)
					if pixels.RGBAAt(x, y) != pixel {
						ink = ink.Union(r)
					}
				}
			}
			delta := ink.Min.Add(ink.Max).Sub(badge.Min.Add(badge.Max))
			if badge.Empty() || ink.Empty() || abs(delta.X) > 4 || abs(delta.Y) > 4 {
				t.Fatalf("ink pixels %v not centered in badge pixels %v at 2×", ink, badge)
			}
		})
	}
}

// TestTouchPrimaryButtonRadius 验证触控主按钮按实际高度绘制胶囊，桌面仍使用主题圆角。
func TestTouchPrimaryButtonRadius(t *testing.T) {
	for _, tc := range []struct {
		name   string
		touch  bool
		height float32
	}{{"desktop", false, 44}, {"touch", true, 44}, {"compact", true, 36}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "one", false, ThemeOptions{Touch: tc.touch})
			tt := ui.NewTester(func() { ApplyTheme(theme); PrimaryButton("Add").Style(s.Width(180), s.Height(tc.height)) }, 200, 72)
			defer tt.Close()
			r, _ := tt.Find("Add")
			if r.H != tc.height || pixelNear(tt, r.X+4, r.Y+4, theme.Colors.Accent, 1) == tc.touch || !pixelNear(tt, r.X+1, r.Y+r.H/2, theme.Colors.Accent, 1) {
				t.Fatalf("unexpected button shape: %v", r)
			}
		})
	}
}

// TestTouchButtonTargets 验证图标和胶囊外侧的透明区域同样可以响应轻触。
func TestTouchButtonTargets(t *testing.T) {
	theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
	clicks := 0
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ui.Row().Style(s.Background(theme.Colors.Panel)).Children(func() {
			for _, disabled := range []bool{false, true} {
				name := "Send"
				if disabled {
					name = "Disabled"
				}
				IconButtonWith(IconPlus, name, IconButtonOpt{Tone: IconButtonSolid}).Disabled(disabled).OnClick(func() { clicks++ })
			}
			StylePillButton(ToolButton(IconFolder, "Pill", true)).OnClick(func() { clicks++ })
		})
	}, 390, 100)
	defer tt.Close()
	for _, name := range []string{"Send", "Disabled", "Pill"} {
		r, ok := tt.Find(name)
		if !ok || r.H != 44 || r.W < 44 || !pixelNear(tt, r.Center().X, r.Y+2, theme.Colors.Panel, 1) || pixelNear(tt, r.Center().X, r.Y+10, theme.Colors.Panel, 1) {
			t.Fatalf("%s: %v", name, r)
		}
		pt := ui.Point{X: r.Center().X, Y: r.Y + 2}
		tt.FingerDown(pt)
		tt.FingerUp(pt)
	}
	if clicks != 2 {
		t.Fatalf("taps=%d", clicks)
	}
}

// TestIconToolbarGeometry 验证同栏图标热区、动态状态、角标与主图标位置。
func TestIconToolbarGeometry(t *testing.T) {
	for _, tc := range []struct {
		name        string
		touch, dark bool
	}{{"desktop", false, false}, {"desktop-dark", false, true}, {"touch", true, false}, {"touch-dark", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", tc.dark, ThemeOptions{Touch: tc.touch})
			spec := theme.IconButtonStyle(IconButtonToolbar)
			count := ui.NewSignal(0)
			active := ui.NewSignal(false)
			icon := ui.NewSignal(IconTerminal)
			// 1. 在同一行挂载所有按钮，不额外指定宽、高或图标颜色。
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Row().Style(s.Background(theme.Colors.Canvas), s.Gap(0), s.Padding(8)).Children(func() {
					opt := IconButtonOpt{Size: IconButtonToolbar}
					IconButtonWith(IconCrosshair, "Pick", opt)
					IconButtonWith(IconEllipsis, "Menu", IconButtonOpt{Size: IconButtonToolbar, Active: true})
					IconButtonWith(IconTerminal, "Disabled", opt).Disabled(true)
					IconButtonWith(IconTerminal, "Console", IconButtonOpt{Size: IconButtonToolbar, BadgeCount: count.Get})
					CountIconButton(func() int { return 1 }, "Tabs", opt)
					IconButtonWith(nil, "Dynamic", IconButtonOpt{Size: IconButtonToolbar, IconFunc: icon.Get, ActiveFunc: active.Get})
				})
			}, 390, 80)
			defer tt.Close()
			tt.SetScale(4)
			for i, label := range []string{"Pick", "Menu", "Disabled", "Console", "Tabs", "Dynamic"} {
				r, ok := tt.Find(label)
				if !ok || r.W != spec.Target || r.H != spec.Target || r.Center().X != 8+(float32(i)+.5)*spec.Target || r.Center().Y != 8+spec.Target/2 {
					t.Fatalf("%s %v", label, r)
				}
			}
			console, _ := tt.Find("Console")
			other, _ := tt.Find("Dynamic")
			img := tt.Image()
			x, y := int(console.X*4), int(console.Y*4)
			size := int(spec.Target * 4)
			// 2. 角标显示、变宽和消失时，主图标下半区像素与旁边的无角标版本一致。
			for _, n := range []int{0, 1, 99, 0} {
				count.Set(n)
				tt.Frame()
				current := tt.Image()
				changes, ink := 0, 0
				for dy := 0; dy < size; dy++ {
					for dx := 0; dx < size; dx++ {
						got := current.RGBAAt(x+dx, y+dy)
						ref := img.RGBAAt(int(other.X*4)+dx, y+dy)
						if got != ref {
							if dy >= size/2 {
								t.Fatalf("count %d moved icon", n)
							}
							changes++
						}
						fg := spec.Foreground
						if got == (color.RGBA{R: fg.R, G: fg.G, B: fg.B, A: fg.A}) {
							ink++
						}
					}
				}
				if (changes > 0) != (n > 0) || ink == 0 {
					t.Fatalf("badge=%d changed=%d ink=%d", n, changes, ink)
				}
			}
			icon.Set(IconEllipsis)
			active.Set(true)
			tt.Frame()
			selected, _ := tt.Find("Menu")
			after := tt.Image()
			for dy := 0; dy < size; dy++ {
				for dx := 0; dx < size; dx++ {
					if after.RGBAAt(int(other.X*4)+dx, y+dy) != after.RGBAAt(int(selected.X*4)+dx, y+dy) {
						t.Fatal("dynamic state differs from static selection")
					}
				}
			}
		})
	}
}

// TestInlineIconTargets 验证桌面缩略图内联操作与触控操作使用各自的热区。
func TestInlineIconTargets(t *testing.T) {
	for _, tc := range []struct {
		style                  string
		touch                  bool
		glyph, surface, target float32
	}{{"workbench", false, 14, 18, 18}, {"floating", false, 14, 18, 18}, {"sharp", false, 14, 18, 18}, {"floating", true, 14, 30, 44}} {
		theme, _ := BuildTheme(tc.style, "one", false, ThemeOptions{Touch: tc.touch})
		spec := theme.IconButtonStyle(IconButtonInline)
		tt := ui.NewTester(func() { ApplyTheme(theme); IconButtonWith(IconX, "Remove", IconButtonOpt{Size: IconButtonInline}) }, 100, 100)
		r, _ := tt.Find("Remove")
		tt.Close()
		if spec.Glyph != tc.glyph || spec.Surface != tc.surface || r.W != tc.target || r.H != tc.target {
			t.Fatalf("%+v: %v %+v", tc, r, spec)
		}
	}
}

// TestRowIconAndDisabledPrimary 验证列表按钮的布局和触控禁用主按钮的实色背景。
func TestRowIconAndDisabledPrimary(t *testing.T) {
	for _, touch := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: touch})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Row().Children(func() {
					IconButtonWith(IconEllipsis, "More", IconButtonOpt{Size: IconButtonRow})
					PrimaryButton("Apply").Disabled(true)
				})
			}, 390, 100)
			defer tt.Close()
			r, _ := tt.Find("More")
			spec := theme.IconButtonStyle(IconButtonRow)
			if !touch {
				if r.W != 20 || spec.Glyph != 16 {
					t.Fatal(spec)
				}
				continue
			}
			if r.W != 44 || r.H != 44 || spec.Glyph != 16 || spec.Surface != 32 {
				t.Fatal(spec)
			}
			b, _ := tt.Find("Apply")
			if !pixelNear(tt, b.Center().X, b.Y+4, theme.Colors.Inset, 1) {
				t.Fatalf("disabled background %v", tt.Image().RGBAAt(int(b.Center().X), int(b.Y+4)))
			}
		}
	}
}

// TestPillAvailableWidth 验证胶囊按可用空间收缩，不限制长模型名称的自然宽度。
func TestPillAvailableWidth(t *testing.T) {
	for _, w := range []float32{240, 112} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			ui.Row().Style(s.Width(w)).Children(func() { StylePillButton(Select(ui.NewSignal("Long Model Name 1234567890"), SelectOpt{Label: "Model"})) })
		}, 320, 100)
		r, ok := tt.Find("Model")
		if !ok || r.W > w || w > 138 && r.W <= 138 || r.H != 44 {
			t.Errorf("width=%g pill=%v", w, r)
		}
		tt.Close()
	}
}

// TestIconButtonDisableOnPress 验证按下时禁用优先于激活和按压底色。
func TestIconButtonDisableOnPress(t *testing.T) {
	for _, active := range []bool{true, false} {
		disabled := ui.NewSignal(false)
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Row().Style(s.Background(theme.Colors.Canvas)).Children(func() { IconButtonWith(IconListEnd, "Queue", IconButtonOpt{Active: active}).Disabled(disabled) })
		}, 300, 100)
		defer tt.Close()
		r, _ := tt.Find("Queue")
		tt.FingerDown(r.Center())
		disabled.Set(true)
		tt.Frame()
		if !pixelNear(tt, r.X+8, r.Center().Y, theme.Colors.Canvas, 1) {
			t.Error("pressed background remains")
		}
		tt.FingerUp(r.Center())
		if !pixelNear(tt, r.X+8, r.Center().Y, theme.Colors.Canvas, 1) {
			t.Error("active background remains")
		}
	}
}

// TestComposerPillWidths 验证短模型与工作目录只占用各自的自然宽度。
func TestComposerPillWidths(t *testing.T) {
	for _, w := range []float32{390, 460} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			Composer(ComposerOpt{Content: func(card, body ui.Element) {
				ComposerToolbar(func() { IconButton(IconPlus, "Add") }, func() {
					ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
						StylePillButton(ToolButton(nil, "自动", true).Label("Model"))
						StylePillButton(ToolButton(IconFolder, "openvaala-oss", true).Label("Folder"))
					})
				}, func() { SendButton(IconArrowUp, "Send", "", IconButtonPrimary) })
			}})
		}, w, 240)
		defer tt.Close()
		model, _ := tt.Find("Model")
		folder, _ := tt.Find("Folder")
		name, _ := tt.Find("自动")
		path, _ := tt.Find("openvaala-oss")
		if model.W-name.W > 2*theme.Metrics.PillInset+theme.RowIcons().Chevron+5 || path.W < 90 || folder.X < model.X+model.W {
			t.Errorf("width=%g model=%v text=%v folder=%v path=%v", w, model, name, folder, path)
		}
	}
}

// TestComposerControlSurface 验证明暗主题的胶囊和引用芯片不与输入卡融为一体。
func TestComposerControlSurface(t *testing.T) {
	for _, dark := range []bool{true, false} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Row().Style(s.Background(theme.Colors.Composer), s.Gap(8)).Children(func() {
				StylePillButton(ToolButton(nil, "Auto", true))
				ComposerChip(ComposerChipOpt{Label: "Reference"})
			})
		}, 390, 100)
		defer tt.Close()
		want := s.Hex("#f4f4f4")
		if dark {
			want = s.Hex("#2f2f2f")
		}
		for _, label := range []string{"Auto", "Reference"} {
			r, _ := tt.Find(label)
			if !pixelNear(tt, r.X+6, r.Center().Y, want, 1) || pixelNear(tt, r.X+6, r.Center().Y, theme.Colors.Composer, 1) {
				t.Errorf("dark=%v %s %v", dark, label, r)
			}
		}
	}
}

// TestIconButtonRoleGeometry 验证导航与工具栏在真实渲染中使用不同图形尺寸，触控热区仍为 44。
func TestIconButtonRoleGeometry(t *testing.T) {
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M0 0H24V24H0Z"/></svg>`))
	for _, tc := range []struct {
		name        string
		touch       bool
		size        IconButtonSize
		ink, target int
	}{
		{"desktop nav", false, IconButtonNav, 20, 28}, {"desktop toolbar", false, IconButtonToolbar, 16, 22},
		{"touch nav", true, IconButtonNav, 20, 44}, {"touch toolbar", true, IconButtonToolbar, 16, 44},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Row().Style(s.Background(theme.Colors.Canvas)).Children(func() { IconButtonWith(glyph, "Action", IconButtonOpt{Size: tc.size}) })
			}, 80, 80)
			defer tt.Close()
			r, _ := tt.Find("Action")
			mid := r.Center()
			img := tt.Image()
			ink := 0
			for x := 0; x < int(r.W); x++ {
				if img.RGBAAt(x, int(mid.Y)) != img.RGBAAt(79, int(mid.Y)) {
					ink++
				}
			}
			if ink != tc.ink || r.W != float32(tc.target) || r.H != float32(tc.target) {
				t.Fatalf("ink=%d, target=%v", ink, r)
			}
		})
	}
}

func TestIconButtonActiveLabel(t *testing.T) {
	for _, touch := range []bool{false, true} {
		name := "desktop"
		if touch {
			name = "touch"
		}
		t.Run(name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
			active := ui.NewSignal(false)
			test := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Row().Style(s.Background(theme.Colors.Canvas)).Children(func() {
					IconButtonWith(IconEye, "Mode", IconButtonOpt{Size: IconButtonToolbar, ActiveLabel: "Read-only", ActiveFunc: active.Get}).OnClick(func() { active.Set(!active.Peek()) })
					IconButtonWith(IconEye, "Plain", IconButtonOpt{Size: IconButtonToolbar})
				})
			}, 240, 80)
			defer test.Close()
			off, _ := test.Find("Mode")
			plain, _ := test.Find("Plain")
			if off.W != plain.W || off.H != plain.H || test.HasExactText("Read-only") {
				t.Fatalf("inactive=%v, plain=%v", off, plain)
			}
			if err := test.Click("Mode"); err != nil {
				t.Fatal(err)
			}
			test.MoveTo(ui.Point{X: 200, Y: 60})
			on, _ := test.Find("Mode")
			text, found := test.Find("Read-only")
			inset := theme.Space(2)
			leading := inset + theme.IconButtonStyle(IconButtonToolbar).Glyph + theme.Space(2)
			if !found || on.H != off.H || text.X-on.X != leading || on.X+on.W-text.X-text.W != inset {
				t.Fatalf("on=%v, text=%v, off=%v", on, text, off)
			}
			if test.Image().RGBAAt(int(on.X+inset/2), int(on.Center().Y)) == test.Image().RGBAAt(239, int(on.Center().Y)) {
				t.Fatal("missing selected background")
			}
		})
	}
}

// TestChoiceTags 检查标签的换行和点击行为。
func TestChoiceTags(t *testing.T) {
	for _, width := range []float32{140, 500} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var selected int
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ChoiceTags([]string{"Alpha item", "Beta item", "Gamma item"}, func(i int) bool { return i == selected }, func(i int) { selected = i }, true)
			}, width, 220)
			defer tt.Close()
			if err := tt.Click("Gamma item"); err != nil || selected != 2 {
				t.Fatalf("selected = %d: %v", selected, err)
			}
			a, aOK := tt.Find("Alpha item")
			b, bOK := tt.Find("Gamma item")
			if !aOK || !bOK || (b.Y > a.Y) != (width == 140) {
				t.Fatalf("bounds = %v, %v", a, b)
			}
		})
	}
}
