package kit

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// TestTheme 验证窗口隔离、主题切换与直角控件的实际像素。
func TestTheme(t *testing.T) {
	// 1. 两个窗口的主题互不覆盖。
	for _, dark := range []bool{false, true} {
		t.Run(map[bool]string{false: "light", true: "dark"}[dark], func(t *testing.T) {
			theme := OneLight()
			if dark {
				theme = OneDark()
			}
			theme.Metrics.Radius = 0
			tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, theme); PrimaryButton(c, "Primary").Width(100) }, 240, 100)
			r, ok := tt.Find("Primary")
			if !ok {
				t.Fatal("missing")
			}
			got := tt.Image().RGBAAt(int(r.X)+1, int(r.Y)+1)
			want := theme.Colors.Accent
			if got != (color.RGBA{want.R, want.G, want.B, want.A}) {
				t.Fatalf("corner=%v want=%v", got, want)
			}
		})
	}
	// 2. 切换主题不依赖全局可变单例。
	theme := OneLight()
	var shown Theme
	tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, theme); shown = GetTheme(c); ui.Text(c, "Theme") }, 200, 100)
	ui.NewTester(func(c *ui.Context) { ApplyTheme(c, OneDark()); ui.Text(c, "Other") }, 200, 100)
	tt.Frame()
	if shown.Dark {
		t.Fatal("theme leaked")
	}
	theme = OneDark()
	tt.Frame()
	if !shown.Dark {
		t.Fatal("theme did not update")
	}
}

// TestRadiusAndPrimaryStates 验证显式圆角和 primary 的悬停对比。
func TestRadiusAndPrimaryStates(t *testing.T) {
	// 1. 半径零与非零都作用于实际绘制。
	for _, radius := range []float32{0, 8} {
		theme := OneLight()
		theme.Metrics.Radius = radius
		tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, theme); PrimaryButton(c, "Primary").Width(120) }, 200, 100)
		r, _ := tt.Find("Primary")
		corner := tt.Image().RGBAAt(int(r.X), int(r.Y))
		accent := theme.Colors.Accent
		if radius == 0 && corner.R != accent.R {
			t.Fatal("zero radius ignored")
		}
		if radius > 0 && corner.R == accent.R && corner.G == accent.G {
			t.Fatal("radius token ignored")
		}
	}
	// 2. 悬停仍是强调色而不是低对比灰底。
	theme := OneLight()
	tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, theme); PrimaryButton(c, "Primary").Width(120) }, 200, 100)
	r, _ := tt.Find("Primary")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	got := tt.Image().RGBAAt(int(r.X)+10, int(r.Y)+2)
	want := theme.Colors.Accent.Mix(theme.Colors.Text, .12)
	if got != (color.RGBA{want.R, want.G, want.B, want.A}) {
		t.Fatalf("hover=%v want=%v", got, want)
	}
}

// TestScrollbarTheme 验证滚动条细且颜色来自主题次要色。
func TestScrollbarTheme(t *testing.T) {
	// 1. 明暗主题都把滚动条宽度和颜色交给框架主题。
	for _, dark := range []bool{false, true} {
		theme := OneLight()
		if dark {
			theme = OneDark()
		}
		var got ui.Theme
		tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, theme); got = *c.Theme(); ui.Text(c, "x") }, 100, 60)
		tt.Frame()
		if got.ScrollbarWidth != 4 || got.Scrollbar != theme.Colors.Muted.Alpha(scrollbarAlpha) {
			t.Fatalf("dark=%v width=%v color=%v", dark, got.ScrollbarWidth, got.Scrollbar)
		}
	}
}

// literalSpacingMethods 是接收尺寸和间距的元素方法，守卫测试检查它们的参数。
var literalSpacingMethods = map[string]bool{
	"Padding": true, "PaddingStart": true, "PaddingEnd": true, "Margin": true, "Gap": true,
	"Height": true, "Width": true, "MinHeight": true, "MinWidth": true, "MaxHeight": true, "MaxWidth": true, "Size": true,
}

// literalSpacingAllowed 列出允许保留数字字面量的位置，键是「文件:方法:字面量」，值是原因。
// 目前组件文件里没有需要保留的字面量：一次性的宽高都写成了具名常量。
var literalSpacingAllowed = map[string]string{}

// TestKitLiteralSpacing 验证 kit 的组件文件没有写死的间距和尺寸数字。
func TestKitLiteralSpacing(t *testing.T) {
	// 1. 逐个解析非测试源文件，收集间距和尺寸方法里的数字字面量。
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			// 2. 任何位置的 Space(n) 档位只能取 spaceStepsAllowed，大尺寸写成具名常量。
			if ok && selector.Sel.Name == "Space" && len(call.Args) == 1 {
				if literal, isLiteral := call.Args[0].(*ast.BasicLit); isLiteral && !spaceStepsAllowed[literal.Value] {
					t.Errorf("%s: Space(%s) 不在网格档位内，改用具名常量", file, literal.Value)
				}
				return true
			}
			if !ok || !literalSpacingMethods[selector.Sel.Name] {
				return true
			}
			for _, arg := range call.Args {
				for _, literal := range numericLiterals(arg) {
					// 3. 0 和 1 是无间距和一像素线，其余必须来自 Space、Metrics 或具名常量。
					if literal == "0" || literal == "1" {
						continue
					}
					key := file + ":" + selector.Sel.Name + ":" + literal
					if _, ok := literalSpacingAllowed[key]; ok {
						used[key] = true
						continue
					}
					t.Errorf("%s: %s(%s) 写死了数字，改用 Space(n)、Metrics 或具名常量", file, selector.Sel.Name, literal)
				}
			}
			return true
		})
	}
	// 4. 白名单里不再出现的条目说明已经没有用处，直接删除。
	for key := range literalSpacingAllowed {
		if !used[key] {
			t.Errorf("白名单条目 %s 已无对应字面量", key)
		}
	}
}

// numericLiterals 返回表达式里的数字字面量；Space(n) 的参数由 spaceStepsAllowed 另行校验，不算在内。
func numericLiterals(e ast.Expr) []string {
	var literals []string
	ast.Inspect(e, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.IndexExpr:
			// 下标不是尺寸。
			return false
		case *ast.CallExpr:
			if selector, ok := v.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "Space" {
				return false
			}
		case *ast.BasicLit:
			if v.Kind == token.INT || v.Kind == token.FLOAT {
				literals = append(literals, v.Value)
			}
		}
		return true
	})
	return literals
}

// spaceStepsAllowed 是 Space(n) 允许的网格档位：1、2、3、4、6、8 即 4 到 32；5 只表示 20 的行高。
var spaceStepsAllowed = map[string]bool{"1": true, "2": true, "3": true, "4": true, "5": true, "6": true, "8": true}

// TestControlBackground 验证控件底色的状态优先级：禁用 > 按下 > 选中 > 悬停。
func TestControlBackground(t *testing.T) {
	// 1. 每一行给出一个状态组合和预期的底色来源。
	theme := OneLight()
	c := theme.Colors
	tests := []struct {
		name  string
		state controlState
		want  ui.Color
	}{
		{"idle", controlState{}, ui.Transparent},
		{"hovered", controlState{Hovered: true}, c.Hover},
		{"selected-over-hovered", controlState{Selected: true, Hovered: true}, c.Selected},
		{"pressed-over-selected", controlState{Pressed: true, Selected: true, Hovered: true}, c.Active},
		{"disabled-over-all", controlState{Disabled: true, Pressed: true, Selected: true, Hovered: true}, ui.Transparent},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := controlBackground(&theme, test.state); got != test.want {
				t.Fatalf("got %v want %v", got, test.want)
			}
		})
	}
}

// pixelNear 判断离屏截图在 (x, y) 处的颜色与 want 每个通道相差是否不超过 tolerance。
func pixelNear(tt *ui.Tester, x, y float32, want ui.Color, tolerance int) bool {
	got := tt.Image().RGBAAt(int(x), int(y))
	near := func(a, b uint8) bool { return abs(int(a)-int(b)) <= tolerance }
	return near(got.R, want.R) && near(got.G, want.G) && near(got.B, want.B)
}

// abs 返回整数的绝对值。
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestOneThemeBaseline 对照改动前的完整明暗主题值。
func TestOneThemeBaseline(t *testing.T) {
	// 1. 逐项对照独立记录的颜色、字体、尺寸与动效。
	for _, dark := range []bool{false, true} {
		got := OneLight()
		if dark {
			got = OneDark()
		}
		want := oneThemeBaseline(dark)
		preset, found := BuildTheme("workbench", "one", dark)
		if !found || preset != got {
			t.Fatalf("dark=%v: One constructor and directory differ", dark)
		}
		if got.Style != (Style{
			WorkspaceStyle: WorkspaceStyleFlush, ChromeStyle: ChromeStyleWorkbench,
			ComposerStyle: ComposerStyleDocked, MessageStyle: MessageStyleCard,
			ButtonChrome: ButtonChromeGhost, TabStyle: TabStyleFlush,
		}) {
			t.Errorf("dark=%v: One style changed: %+v", dark, got.Style)
		}
		got.Style, got.isOne = Style{}, false
		if got != want {
			t.Errorf("dark=%v\ngot  %+v\nwant %+v", dark, got, want)
		}
	}
}

// oneThemeBaseline 记录改动前 One 的各个角色值，不调用主题装配器。
func oneThemeBaseline(dark bool) Theme {
	// 1. 记录两种模式共用的字体、尺寸和动效。
	baseline := Theme{
		Dark:       dark,
		Typography: Typography{Font: "system-ui", MonoFont: "monospace", BodySize: 14, CaptionSize: 12, HeadingSize: 16, CodeSize: 12},
		Metrics: Metrics{Grid: 4, CompactHeight: 20, ControlHeight: 28, HeaderHeight: 36, TabBarHeight: 32, PaneToolbarHeight: 36,
			TabActionSize: 22, TabCloseSize: 18, TabActionInset: 6, StatusHeight: 28, Radius: 4, RadiusLarge: 8, PanelListRadius: 0},
		Motion: Motion{Fade: 120_000_000, DisclosureOpen: 200_000_000, DisclosureClose: 150_000_000, Reduced: false},
	}
	// 2. 记录各模式的完整颜色与语法色。
	h := ui.Hex
	if dark {
		baseline.Colors = Colors{
			GitCreated: h("#a1c181"), GitModified: h("#dec184"), GitDeleted: h("#d07277"),
			Background: h("#3b414d"), Panel: h("#2f343e"), Editor: h("#282c33"), Elevated: h("#2f343e"), CodeBackground: h("#2c3039"), InsetControl: h("#22262d"),
			TabBar: h("#2f343e"), TabInactive: h("#2f343e"), TabActive: h("#282c33"),
			Text: h("#dce0e5"), Muted: h("#a9afbc"), Placeholder: h("#878a98"), Disabled: h("#878a98"), TextSupporting: h("#c3c3c3"), TextMetadata: h("#9da3b0"),
			Border: h("#464b57"), BorderVariant: h("#363c46"), BorderFocused: h("#47679e"), BorderSelected: h("#293b5b"),
			Hover: h("#363c46"), Active: h("#454a56"), Selected: h("#50596a"), HoverOverlay: h("#dce0e512"), ActiveOverlay: h("#dce0e521"),
			Accent: h("#74ade8"), AccentText: h("#282c33"), AccentSubtle: h("#74ade833"), Danger: h("#d07277"), Warning: h("#dec184"), Success: h("#a1c181"),
			Input: h("#282c33"), Selection: h("#74ade83d"), Added: h("#a1c1811a"), Deleted: h("#d072771a"),
			ANSI: [16]ui.Color{h("#282c34"), h("#e06c75"), h("#98c379"), h("#e5c07b"), h("#61afef"), h("#c678dd"), h("#56b6c2"), h("#abb2bf"),
				h("#636d83"), h("#ea858b"), h("#aad581"), h("#ffd885"), h("#85c1ff"), h("#d398eb"), h("#6ed5de"), h("#fafafa")},
		}
		baseline.Syntax = SyntaxColors{Keyword: h("#b477cf"), String: h("#a1c181"), Function: h("#73ade9"), Type: h("#6eb4bf"), Number: h("#bf956a"), Comment: h("#5d636f"), Property: h("#d07277"), Operator: h("#6eb4bf")}
	} else {
		baseline.Colors = Colors{
			GitCreated: h("#669f59"), GitModified: h("#a48819"), GitDeleted: h("#d36151"),
			Background: h("#dcdcdd"), Panel: h("#ebebec"), Editor: h("#fafafa"), Elevated: h("#ebebec"), CodeBackground: h("#f3f3f3"), InsetControl: h("#dcdde0"),
			TabBar: h("#ebebec"), TabInactive: h("#ebebec"), TabActive: h("#fafafa"),
			Text: h("#242529"), Muted: h("#58585a"), Placeholder: h("#7e8086"), Disabled: h("#7e8086"), TextSupporting: h("#454444"), TextMetadata: h("#676769"),
			Border: h("#c9c9ca"), BorderVariant: h("#dfdfe0"), BorderFocused: h("#7d82e8"), BorderSelected: h("#cbcdf6"),
			Hover: h("#dfdfe0"), Active: h("#cacaca"), Selected: h("#c2c8d3"), HoverOverlay: h("#24252912"), ActiveOverlay: h("#24252921"),
			Accent: h("#5c78e2"), AccentText: h("#fafafa"), AccentSubtle: h("#5c78e226"), Danger: h("#d1383d"), Warning: h("#b48a00"), Success: h("#3f953a"),
			Input: h("#fafafa"), Selection: h("#5c78e23d"), Added: h("#3f953a1a"), Deleted: h("#d1383d1a"),
			ANSI: [16]ui.Color{h("#000000"), h("#de3e35"), h("#3f953a"), h("#d2b67b"), h("#2f5af3"), h("#950095"), h("#1d8991"), h("#bbbbbb"),
				h("#555555"), h("#de3e35"), h("#3f953a"), h("#d2b67b"), h("#2f5af3"), h("#950095"), h("#1d8991"), h("#ffffff")},
		}
		baseline.Syntax = SyntaxColors{Keyword: h("#a449ab"), String: h("#649f57"), Function: h("#5b79e3"), Type: h("#3882b7"), Number: h("#ad6e25"), Comment: h("#a2a3a7"), Property: h("#d3604f"), Operator: h("#3882b7")}
	}
	return baseline
}

// themeContrast 先将半透明文字按 sRGB 源覆盖合成，再计算 WCAG 相对亮度比。
func themeContrast(foreground, background ui.Color) float64 {
	// 1. 使用未取整的合成通道计算亮度；背景已经与实际承载面合成。
	linear := func(channel float64) float64 {
		if channel <= .04045 {
			return channel / 12.92
		}
		return math.Pow((channel+.055)/1.055, 2.4)
	}
	luminance := func(r, g, b float64) float64 {
		return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
	}
	a := float64(foreground.A) / 255
	blend := func(fg, bg uint8) float64 { return (a*float64(fg) + (1-a)*float64(bg)) / 255 }
	fg := luminance(blend(foreground.R, background.R), blend(foreground.G, background.G), blend(foreground.B, background.B))
	bg := luminance(float64(background.R)/255, float64(background.G)/255, float64(background.B)/255)
	return (max(fg, bg) + .05) / (min(fg, bg) + .05)
}

// oneContrastExceptions 锁定 One 在改动前未达到 WCAG 门槛的组合。
var oneContrastExceptions = map[string]float64{
	"light/Focus/Panel":                   2.829242518574,
	"light/Focus/Elevated":                2.829242518574,
	"light/TextMetadata/Background":       4.118607722935,
	"light/Focus/Background":              2.459678231789,
	"light/TextMetadata/InsetControl":     4.155581745631,
	"light/Focus/InsetControl":            2.481759528403,
	"light/TextMetadata/Hover":            4.238079199318,
	"light/Focus/Hover":                   2.531027923128,
	"light/Muted/Active":                  4.330747317455,
	"light/TextMetadata/Active":           3.443450254122,
	"light/Focus/Active":                  2.056466699935,
	"light/Muted/Selected":                4.223877922889,
	"light/TextMetadata/Selected":         3.358476595559,
	"light/Focus/Selected":                2.005719488182,
	"light/AccentText/Accent":             3.839704371931,
	"light/AccentText/KitAccentHover":     4.482390134054,
	"light/String/Editor":                 3.030613562908,
	"light/Function/Editor":               3.804029330198,
	"light/Type/Editor":                   3.988015017118,
	"light/Number/Editor":                 3.996768324795,
	"light/Comment/Editor":                2.414386945739,
	"light/Property/Editor":               3.621326586779,
	"light/Operator/Editor":               3.988015017118,
	"light/String/CodeBackground":         2.850748210414,
	"light/Function/CodeBackground":       3.578262150659,
	"light/Type/CodeBackground":           3.751328381916,
	"light/Number/CodeBackground":         3.759562185295,
	"light/Comment/CodeBackground":        2.271094325272,
	"light/Property/CodeBackground":       3.406402720867,
	"light/Operator/CodeBackground":       3.751328381916,
	"light/ANSI[1]/Editor":                4.151444777563,
	"light/ANSI[1]/TerminalSelection":     3.144276059521,
	"light/ANSI[2]/Editor":                3.611186487414,
	"light/ANSI[2]/TerminalSelection":     2.735088102390,
	"light/ANSI[3]/Editor":                1.877250400093,
	"light/ANSI[3]/TerminalSelection":     1.421816694429,
	"light/ANSI[4]/TerminalSelection":     3.929894516862,
	"light/ANSI[6]/Editor":                3.992454404038,
	"light/ANSI[6]/TerminalSelection":     3.023857831180,
	"light/ANSI[9]/Editor":                4.151444777563,
	"light/ANSI[9]/TerminalSelection":     3.144276059521,
	"light/ANSI[10]/Editor":               3.611186487414,
	"light/ANSI[10]/TerminalSelection":    2.735088102390,
	"light/ANSI[11]/Editor":               1.877250400093,
	"light/ANSI[11]/TerminalSelection":    1.421816694429,
	"light/ANSI[12]/TerminalSelection":    3.929894516862,
	"light/ANSI[14]/Editor":               3.992454404038,
	"light/ANSI[14]/TerminalSelection":    3.023857831180,
	"light/ANSI[8]/ANSI[7]":               3.883316884361,
	"dark/Focus/Editor":                   2.470629223243,
	"dark/Focus/Panel":                    2.201289743768,
	"dark/Focus/Elevated":                 2.201289743768,
	"dark/Focus/CodeBackground":           2.329667888542,
	"dark/TextMetadata/Background":        4.049987663265,
	"dark/Focus/Background":               1.806393670722,
	"dark/Focus/Input":                    2.470629223243,
	"dark/Focus/InsetControl":             2.676305429661,
	"dark/TextMetadata/Hover":             4.387425245269,
	"dark/Focus/Hover":                    1.956899095201,
	"dark/Muted/Active":                   4.032716410812,
	"dark/TextMetadata/Active":            3.506403791125,
	"dark/Focus/Active":                   1.563941952894,
	"dark/Muted/Selected":                 3.205044659155,
	"dark/TextSupporting/Selected":        4.000610724673,
	"dark/TextMetadata/Selected":          2.786752054634,
	"dark/Focus/Selected":                 1.242959656154,
	"dark/Focus/TabActive":                2.470629223243,
	"dark/AccentText/NativeAccentPressed": 2.711761639926,
	"dark/Keyword/Editor":                 4.325162908982,
	"dark/Comment/Editor":                 2.322437573288,
	"dark/Property/Editor":                4.241666870003,
	"dark/Keyword/CodeBackground":         4.078391466827,
	"dark/Comment/CodeBackground":         2.189931288245,
	"dark/Property/CodeBackground":        3.999659280306,
	"dark/ANSI[1]/Editor":                 4.385875481078,
	"dark/ANSI[1]/TerminalSelection":      2.798739428954,
	"dark/ANSI[2]/TerminalSelection":      4.436692464939,
	"dark/ANSI[4]/TerminalSelection":      3.784830183477,
	"dark/ANSI[5]/TerminalSelection":      3.037447336147,
	"dark/ANSI[6]/TerminalSelection":      3.775975398455,
	"dark/ANSI[7]/TerminalSelection":      4.195992108740,
	"dark/ANSI[8]/Editor":                 2.700210844946,
	"dark/ANSI[8]/TerminalSelection":      1.723073669292,
	"dark/ANSI[9]/TerminalSelection":      3.503586018034,
	"dark/ANSI[13]/TerminalSelection":     4.029312826430,
}

// TestThemeContrast 在真实承载面上测量全部内置主题的文字和焦点辨识度。
func TestThemeContrast(t *testing.T) {
	for _, preset := range PalettePresets() {
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			t.Run(preset.ID+"/"+mode, func(t *testing.T) {
				styleID := "floating"
				if preset.ID == "one" {
					styleID = "workbench"
				}
				theme, _ := BuildTheme(styleID, preset.ID, dark)
				c := theme.Colors
				type namedColor struct {
					name  string
					color ui.Color
				}
				minText, minFocus := math.Inf(1), math.Inf(1)
				var minTextRole, minFocusRole string
				seenExceptions := 0
				check := func(fg, bg namedColor, threshold float64) {
					ratio := themeContrast(fg.color, bg.color)
					combination := fg.name + "/" + bg.name
					if threshold == 3 {
						if ratio < minFocus {
							minFocus, minFocusRole = ratio, combination
						}
					} else if ratio < minText {
						minText, minTextRole = ratio, combination
					}
					key := mode + "/" + combination
					if historical, ok := oneContrastExceptions[key]; preset.ID == "one" && ok {
						seenExceptions++
						if math.Abs(ratio-historical) <= 1e-10 {
							return
						}
						t.Errorf("%s: One 基线 %.12f:1 → %.12f:1 (fg=%v bg=%v)", key, historical, ratio, fg.color, bg.color)
						return
					}
					if ratio < threshold {
						t.Errorf("%s: %.12f:1 < %.1f:1 (fg=%v bg=%v)", key, ratio, threshold, fg.color, bg.color)
					}
				}

				// 1. 测量实际表面上的正文、辅助文字、标签、焦点与主按钮三态。
				text := namedColor{"Text", c.Text}
				foregrounds := []namedColor{text, {"Muted", c.Muted}, {"TextSupporting", c.TextSupporting}, {"TextMetadata", c.TextMetadata}}
				for _, bg := range []namedColor{{"Editor", c.Editor}, {"Panel", c.Panel}, {"Elevated", c.Elevated}, {"CodeBackground", c.CodeBackground},
					{"Background", c.Background}, {"Input", c.Input}, {"InsetControl", c.InsetControl}, {"Hover", c.Hover}, {"Active", c.Active}, {"Selected", c.Selected}, {"TabActive", c.TabActive}} {
					for _, fg := range foregrounds {
						check(fg, bg, 4.5)
					}
					check(namedColor{"Focus", c.BorderFocused}, bg, 3)
				}
				if preset.ID != "one" {
					for _, fg := range []namedColor{{"GitCreated", c.GitCreated}, {"GitModified", c.GitModified}, {"GitDeleted", c.GitDeleted}} {
						for _, bg := range []namedColor{{"Editor", c.Editor}, {"Panel", c.Panel}, {"Selected", c.Selected}} {
							check(fg, bg, 4.5)
						}
					}
				}
				switch theme.Style.TabStyle {
				case TabStyleUnderline:
					check(namedColor{"TabUnderline", c.Accent}, namedColor{"TabBar", c.TabBar}, 3)
				case TabStylePill:
					check(namedColor{"TabPillOutline", c.Accent}, namedColor{"TabBar", c.TabBar}, 3)
					check(namedColor{"TabPillOutline", c.Accent}, namedColor{"TabActive", c.TabActive}, 3)
				}
				var native ui.Theme
				ui.NewTester(func(ctx *ui.Context) { ApplyTheme(ctx, theme); native = *ctx.Theme() }, 80, 40)
				for _, bg := range []namedColor{{"Accent", c.Accent}, {"KitAccentHover", c.Accent.Mix(c.Text, .12)}, {"KitAccentPressed", c.Accent.Mix(c.Text, .22)},
					{"NativeAccentHover", native.AccentHover}, {"NativeAccentPressed", native.AccentPressed}} {
					check(namedColor{"AccentText", c.AccentText}, bg, 4.5)
				}

				// 2. 逐项检查代码和终端角色，并按真实底色合成选区。
				for _, bg := range []namedColor{{"Editor", c.Editor}, {"CodeBackground", c.CodeBackground}} {
					for _, fg := range []namedColor{{"Keyword", theme.Syntax.Keyword}, {"String", theme.Syntax.String}, {"Function", theme.Syntax.Function}, {"Type", theme.Syntax.Type},
						{"Number", theme.Syntax.Number}, {"Comment", theme.Syntax.Comment}, {"Property", theme.Syntax.Property}, {"Operator", theme.Syntax.Operator}} {
						check(fg, bg, 4.5)
					}
					check(text, namedColor{bg.name + "+Selection", c.Selection.Over(bg.color)}, 4.5)
				}
				ansi := func(i int) namedColor { return namedColor{fmt.Sprintf("ANSI[%d]", i), c.ANSI[i]} }
				for i := range c.ANSI {
					if dark && i == 0 || !dark && (i == 7 || i == 15) {
						continue // 这些颜色是本模式的底色，下面用实际的黑白搭配测量。
					}
					threshold := 4.5
					if i == 8 && preset.ID == "one" {
						threshold = 3
					}
					check(ansi(i), namedColor{"Editor", c.Editor}, threshold)
					check(ansi(i), namedColor{"TerminalSelection", c.Selection.Over(c.Editor)}, threshold)
				}
				if dark {
					check(ansi(7), ansi(0), 4.5)
					check(ansi(15), ansi(0), 4.5)
				} else {
					for _, bg := range []int{7, 15} {
						check(ansi(0), ansi(bg), 4.5)
						check(ansi(8), ansi(bg), 4.5)
					}
				}

				// 3. 检查 Patch 实际代码底色以及原生 Diff 画出的增删行和词背景。
				state := editor.DiffState{Old: editor.NewBuffer("before\n"), New: editor.NewBuffer("after\n"), Layout: editor.DiffSplit, ExpandUnchanged: true}
				frame := ui.NewTester(func(ctx *ui.Context) { ApplyTheme(ctx, theme); Diff(ctx, &state).Fill() }, 420, 100).Image()
				wordOpacity := float32(.15)
				if dark {
					wordOpacity = .2
				}
				for _, diff := range []struct {
					name          string
					x             int
					patch, status ui.Color
				}{{"Added", 330, c.Added, c.Success}, {"Deleted", 140, c.Deleted, c.Danger}} {
					patch := diff.patch.Over(c.CodeBackground)
					check(text, namedColor{"Patch" + diff.name, patch}, 4.5)
					check(text, namedColor{"Patch" + diff.name + "+Selection", c.Selection.Over(patch)}, 4.5)
					pixel := frame.RGBAAt(diff.x, 9)
					line := ui.RGB(pixel.R, pixel.G, pixel.B)
					if line == c.Editor {
						t.Fatalf("Diff%s: no row tint at sampled pixel", diff.name)
					}
					check(text, namedColor{"DiffLine" + diff.name, line}, 4.5)
					check(text, namedColor{"DiffWord" + diff.name, diff.status.Alpha(wordOpacity).Over(line)}, 4.5)
				}
				if preset.ID == "one" {
					for key := range oneContrastExceptions {
						if strings.HasPrefix(key, mode+"/") {
							seenExceptions--
						}
					}
					if seenExceptions != 0 {
						t.Errorf("%d unmatched historical contrast measurements", seenExceptions)
					}
				}
				t.Logf("minimum 4.5 threshold: %.4f (%s); minimum 3 threshold: %.4f (%s)", minText, minTextRole, minFocus, minFocusRole)
			})
		}
	}
}

// TestThemePopupKeyboardHighlight 检查方向键移动后弹层高亮的实际像素。
func TestThemePopupKeyboardHighlight(t *testing.T) {
	open := true
	value := "first"
	for _, popup := range []struct {
		name      string
		draw      func(*ui.Context)
		oneFill   func(Colors) ui.Color
		downCount int
	}{
		{"command", func(c *ui.Context) {
			CommandPalette(c, &open, []Command{{ID: "first", Title: "First"}, {ID: "second", Title: "Second"}})
		}, func(c Colors) ui.Color { return c.Hover }, 1},
		{"menu", func(c *ui.Context) {
			MenuButton(c, Button(c, "Open"), []MenuItem{{Title: "First"}, {Title: "Second"}})
		}, func(c Colors) ui.Color { return c.Selected }, 2},
		{"select", func(c *ui.Context) {
			Select(c, &value, SelectOpt{Label: "Open", TriggerLabel: func(option SelectOption) string { return "Current: " + option.Label }, Options: []SelectOption{{Value: "first", Label: "First"}, {Value: "second", Label: "Second"}}})
		}, func(c Colors) ui.Color { return c.Selected }, 1},
	} {
		for _, preset := range PalettePresets() {
			for _, dark := range []bool{false, true} {
				mode := "light"
				if dark {
					mode = "dark"
				}
				t.Run(popup.name+"/"+preset.ID+"/"+mode, func(t *testing.T) {
					styleID := "floating"
					if preset.ID == "one" {
						styleID = "workbench"
					}
					theme, _ := BuildTheme(styleID, preset.ID, dark)
					tester := ui.NewTester(func(c *ui.Context) {
						ApplyTheme(c, theme)
						popup.draw(c)
					}, 640, 360)
					if popup.name != "command" {
						if err := tester.Click("Open"); err != nil {
							t.Fatal(err)
						}
					}
					for range popup.downCount {
						tester.Key(0, ui.KeyDown)
					}
					for _, direction := range []struct{ highlighted, idle string }{{"Second", "First"}, {"First", "Second"}} {
						row, found := tester.Find(direction.highlighted)
						idle, foundIdle := tester.Find(direction.idle)
						if !found || !foundIdle {
							t.Fatalf("missing popup rows: %v, %v", found, foundIdle)
						}
						frame := tester.Image()
						read := func(bounds ui.Rect, dx int) ui.Color {
							pixel := frame.RGBAAt(int(bounds.X)+dx, int(bounds.Y+bounds.H/2))
							return ui.RGB(pixel.R, pixel.G, pixel.B)
						}
						base, fill, marker := read(idle, 2), read(row, 6), read(row, 2)
						if base != theme.Colors.Elevated {
							t.Fatalf("idle row %s: got %v, want Elevated %v", direction.idle, base, theme.Colors.Elevated)
						}
						if preset.ID == "one" {
							if want := popup.oneFill(theme.Colors); fill != want || marker != want {
								t.Fatalf("One highlight for %s: fill=%v marker=%v want=%v", direction.highlighted, fill, marker, want)
							}
						} else {
							if want := theme.Colors.AccentSubtle.Over(base); fill != want || fill == base {
								t.Fatalf("highlight tint for %s: got %v want %v (Elevated %v)", direction.highlighted, fill, want, base)
							}
							if marker != theme.Colors.Accent || read(row, 1) != marker {
								t.Fatalf("missing 2pt accent marker at the left edge for %s: got %v", direction.highlighted, marker)
							}
							for dx := 3; dx < 8; dx++ {
								if got := read(row, dx); got != fill {
									t.Errorf("%s: expected 5pt of clear space before the text, pixel at x+%d = %v, want %v", direction.highlighted, dx, got, fill)
								}
							}
							contrast := themeContrast(marker, base)
							if contrast < 3 || themeContrast(marker, fill) < 3 {
								t.Fatalf("marker contrast %.3f:1 against Elevated, %.3f:1 against tint", contrast, themeContrast(marker, fill))
							}
							t.Logf("%s: marker/Elevated %.3f:1, tint/Elevated %.3f:1", direction.highlighted, contrast, themeContrast(fill, base))
						}
						tester.Key(0, ui.KeyUp)
					}
				})
			}
		}
	}
}

// TestBuildTheme 验证公开目录及样式与配色的完整组合。
func TestBuildTheme(t *testing.T) {
	// 1. 验证两个目录的顺序，以及目录项可独立修改。
	styles, palettes := StylePresets(), PalettePresets()
	wantStyles := [3]StylePreset{{"workbench", "Workbench"}, {"floating", "Floating"}, {"sharp", "Sharp"}}
	wantPalettes := [7]PalettePreset{{"one", "Zed One"}, {"neutral", "Neutral"}, {"crimson", "Crimson"}, {"stone", "Stone"}, {"catppuccin", "Catppuccin"}, {"gruvbox", "Gruvbox"}, {"tokyo-night", "Tokyo Night"}}
	if len(styles) != len(wantStyles) || [3]StylePreset(styles) != wantStyles || len(palettes) != len(wantPalettes) || [7]PalettePreset(palettes) != wantPalettes {
		t.Fatalf("unexpected directories: %v and %v", styles, palettes)
	}
	styles[0], palettes[0] = StylePreset{}, PalettePreset{}
	if StylePresets()[0] != wantStyles[0] || PalettePresets()[0] != wantPalettes[0] {
		t.Fatal("directory leaked mutation")
	}

	// 2. 检查 42 组组合的样式、明暗配色和返回值隔离。
	workbench := Style{WorkspaceStyle: WorkspaceStyleFlush, ChromeStyle: ChromeStyleWorkbench,
		ComposerStyle: ComposerStyleDocked, MessageStyle: MessageStyleCard, ButtonChrome: ButtonChromeGhost, TabStyle: TabStyleFlush}
	floating := Style{WorkspaceStyle: WorkspaceStyleIsland, ChromeStyle: ChromeStyleMinimal,
		ComposerStyle: ComposerStyleFloating, MessageStyle: MessageStyleBubble, ButtonChrome: ButtonChromeSurface, TabStyle: TabStyleUnderline, FocusOutside: true}
	regularMotion := Motion{Fade: 120 * time.Millisecond, DisclosureOpen: 200 * time.Millisecond, DisclosureClose: 150 * time.Millisecond}
	for _, tc := range []struct {
		id      string
		style   Style
		metrics [4]float32
		motion  Motion
	}{
		{"workbench", workbench, [4]float32{4, 8, 0, 28}, regularMotion},
		{"floating", floating, [4]float32{8, 12, 8, 30}, regularMotion},
		{"sharp", workbench, [4]float32{0, 0, 0, 28}, Motion{Fade: 60 * time.Millisecond, DisclosureOpen: 80 * time.Millisecond, DisclosureClose: 60 * time.Millisecond}},
	} {
		for _, palette := range wantPalettes {
			t.Run(tc.id+"/"+palette.ID, func(t *testing.T) {
				light, _ := BuildTheme(tc.id, palette.ID, false)
				dark, _ := BuildTheme(tc.id, palette.ID, true)
				if light.Colors.Editor == dark.Colors.Editor || light.Syntax == dark.Syntax || light.Colors.ANSI == dark.Colors.ANSI {
					t.Error("light and dark mode must supply distinct palettes")
				}
				for _, mode := range []bool{false, true} {
					theme, ok := BuildTheme(tc.id, palette.ID, mode)
					if !ok || theme.Dark != mode {
						t.Fatalf("dark=%v: unavailable", mode)
					}
					style, metrics := theme.Style, theme.Metrics
					if tc.id == "floating" {
						if style.PopupShadow.Color.A == 0 || style.DialogShadow.Color.A == 0 {
							t.Error("floating shadows are missing")
						}
						style.PopupShadow, style.DialogShadow = Shadow{}, Shadow{}
					}
					if style != tc.style || ([4]float32{metrics.Radius, metrics.RadiusLarge, metrics.PanelListRadius, metrics.ControlHeight}) != tc.metrics || theme.Motion != tc.motion {
						t.Errorf("dark=%v: unexpected style, metrics or motion: %+v, %+v, %+v", mode, style, metrics, theme.Motion)
					}
					baseline, _ := BuildTheme("workbench", palette.ID, mode)
					if palette.ID == "one" && tc.id == "floating" && mode {
						baseline.Colors.Background = theme.Colors.Background
					}
					if theme.Colors != baseline.Colors || theme.Syntax != baseline.Syntax || theme.Typography != baseline.Typography {
						t.Errorf("dark=%v: style changed the palette or typography", mode)
					}
					modified := theme
					modified.Typography.Font = "custom"
					modified.Colors.ANSI[3], modified.Syntax.Comment = ui.Transparent, ui.Transparent
					modified.Style.PopupShadow.Blur++
					if next, _ := BuildTheme(tc.id, palette.ID, mode); next != theme || next == modified {
						t.Fatal("theme value leaked mutation")
					}
				}
			})
		}
	}

	// 3. 未知 ID 不回退到默认主题。
	for _, ids := range [][2]string{{"", "one"}, {"workbench", ""}, {"Floating", "one"}, {"floating", "soft"}, {"workbench", "sharp"}} {
		if got, ok := BuildTheme(ids[0], ids[1], false); ok || got != (Theme{}) {
			t.Errorf("unregistered IDs %q returned a theme", ids)
		}
	}
}

// TestIslandThemeSurfaceContrast 验证岛式布局的两个内容表面都比底色稍亮。
func TestIslandThemeSurfaceContrast(t *testing.T) {
	// 1. 检查每个岛式预设的明暗表面亮度顺序和反差。
	for _, preset := range PalettePresets() {
		for _, mode := range []struct {
			name string
			dark bool
		}{{"light", false}, {"dark", true}} {
			theme, _ := BuildTheme("floating", preset.ID, mode.dark)
			t.Run(preset.ID+"/"+mode.name, func(t *testing.T) {
				c := theme.Colors
				white := ui.RGB(255, 255, 255)
				for _, surface := range []struct {
					name  string
					color ui.Color
				}{{"Panel", c.Panel}, {"Editor", c.Editor}} {
					if themeContrast(white, c.Background) <= themeContrast(white, surface.color) {
						t.Errorf("%s must be lighter than Background", surface.name)
					}
					if ratio := themeContrast(surface.color, c.Background); ratio < 1.05 || ratio > 1.35 {
						t.Errorf("%s/Background contrast = %.3f:1; want 1.05–1.35:1", surface.name, ratio)
					}
				}
			})
		}
	}
}

// TestNeutralAndCrimsonSurfaces 验证中性配色的主表面与 Crimson 发丝边。
func TestNeutralAndCrimsonSurfaces(t *testing.T) {
	// 1. 在浮卡的明暗配色上核对主表面及窗底。
	for _, tc := range []struct {
		palette            string
		dark               bool
		background, editor string
	}{
		{"neutral", false, "#f4f4f6", "#ffffff"},
		{"neutral", true, "#101013", "#18181b"},
		{"crimson", false, "#f4f4f6", "#ffffff"},
		{"crimson", true, "#0f0f11", "#161618"},
	} {
		theme, _ := BuildTheme("floating", tc.palette, tc.dark)
		c := theme.Colors
		if c.Background != ui.Hex(tc.background) || c.Editor != ui.Hex(tc.editor) {
			t.Errorf("%s dark=%v: got window and editor %v and %v", tc.palette, tc.dark, c.Background, c.Editor)
		}
		if tc.palette != "crimson" {
			continue
		}
		for _, surface := range []ui.Color{c.Background, c.Panel, c.Editor, c.Elevated, c.CodeBackground, c.InsetControl} {
			if max(surface.R, surface.G, surface.B)-min(surface.R, surface.G, surface.B) > 4 {
				t.Errorf("crimson dark=%v: structural surface is not neutral: %v", tc.dark, surface)
			}
		}
		if c.BorderVariant.A != 18 {
			t.Errorf("crimson dark=%v: hairline opacity = %d/255, want 7%%", tc.dark, c.BorderVariant.A)
		}
	}
}

// TestThemeWindowSwitch 验证切换预设和窗口字体覆盖不会跨窗口污染主题。
func TestThemeWindowSwitch(t *testing.T) {
	// 1. 分别建立两个窗口，再切换一个窗口的预设。
	crimson, _ := BuildTheme("floating", "crimson", false)
	sharp, _ := BuildTheme("sharp", "stone", true)
	tokyo, _ := BuildTheme("workbench", "tokyo-night", true)
	firstTheme := crimson
	firstTheme.Typography.Font = "first-window-font"
	var first, second Theme
	firstWindow := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, firstTheme); first = GetTheme(c) }, 80, 40)
	secondWindow := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, tokyo); second = GetTheme(c) }, 80, 40)
	firstWindow.Frame()
	if first != firstTheme || second != tokyo {
		t.Fatal("first and second windows do not retain independently applied themes")
	}
	firstTheme = sharp
	firstWindow.Frame()
	secondWindow.Frame()
	if first != sharp || second != tokyo {
		t.Fatal("switching the first window's preset changed the second window")
	}
	if fromDirectory, _ := BuildTheme("floating", "crimson", false); fromDirectory != crimson {
		t.Fatal("first window's custom font affected the directory")
	}
}

// TestThemeTextRoleLineHeight 验证每个角色的固定行高和零值回退。
func TestThemeTextRoleLineHeight(t *testing.T) {
	// 1. 每次只覆盖一个角色，核对该角色和所有其余角色的实际文本高度。
	roles := []struct {
		name      string
		role      TextRole
		oneHeight float32
		set       func(*Typography, float32)
	}{
		{"prose", TextProse, 24, func(ty *Typography, height float32) { ty.ProseLineHeight = height }},
		{"ui", TextUI, 20, func(ty *Typography, height float32) { ty.UILineHeight = height }},
		{"caption", TextCaption, 16, func(ty *Typography, height float32) { ty.CaptionLineHeight = height }},
		{"token", TextToken, 20, func(ty *Typography, height float32) { ty.TokenLineHeight = height }},
		{"code", TextCode, 20, func(ty *Typography, height float32) { ty.CodeLineHeight = height }},
		{"code-label", TextCodeLabel, 16, func(ty *Typography, height float32) { ty.CodeLabelLineHeight = height }},
		{"title", TextTitle, 24, func(ty *Typography, height float32) { ty.TitleLineHeight = height }},
	}
	for override := -1; override < len(roles); override++ {
		name, theme := "one", OneLight()
		if override >= 0 {
			name = roles[override].name
			theme.Metrics.Grid = 5
			roles[override].set(&theme.Typography, 37)
		}
		t.Run(name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				ui.Column(c).Children(func() {
					for _, role := range roles {
						theme.TextRole(ui.Text(c, role.name), role.role)
					}
				})
			}, 160, 300)
			for i, role := range roles {
				want := role.oneHeight * theme.Metrics.Grid / 4
				if i == override {
					want = 37
				}
				if bounds, ok := tt.Find(role.name); !ok || bounds.H != want {
					t.Errorf("%s height=%v (found=%v), want %v", role.name, bounds.H, ok, want)
				}
			}
		})
	}
}

// TestThemeAccentControlStates 验证原生与 kit 主按钮保持各自的强调色路径。
func TestThemeAccentControlStates(t *testing.T) {
	// 1. 对照 One 的固定像素值，以及非蓝预设的原生按钮三态。
	for _, tc := range []struct {
		name         string
		dark, native bool
		id           string
		colors       [3]string
	}{
		{"one-native-light", false, true, "one", [3]string{"#5c78e2", "#1d4ed8", "#1e40af"}},
		{"one-native-dark", true, true, "one", [3]string{"#74ade8", "#60a5fa", "#2563eb"}},
		{"one-kit-light", false, false, "one", [3]string{"#5c78e2", "#556ecc", "#5066b9"}},
		{"one-kit-dark", true, false, "one", [3]string{"#74ade8", "#80b3e8", "#8bb8e7"}},
		{"crimson-native-light", false, true, "crimson", [3]string{"#b82635", "#a52533", "#962431"}},
		{"crimson-native-dark", true, true, "crimson", [3]string{"#ff858a", "#fe9297", "#fd9da2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", tc.id, tc.dark)
			build := PrimaryButton
			if tc.native {
				build = ui.PrimaryButton
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				ui.Row(c).Padding(10).Children(func() { build(c, "Primary").Label("Primary button").Width(120) })
			}, 160, 60)
			bounds, ok := tt.Find("Primary button")
			if !ok {
				t.Fatal("missing primary button")
			}
			x, y := bounds.X+bounds.W-12, bounds.Y+bounds.H/2
			for i, paint := range tc.colors {
				switch i {
				case 1:
					tt.Move(x, y)
				case 2:
					tt.Press(x, y)
				}
				if !pixelNear(tt, x, y, ui.Hex(paint), 0) {
					t.Errorf("state %d: got %v, want %s", i, tt.Image().RGBAAt(int(x), int(y)), paint)
				}
			}
		})
	}
}
