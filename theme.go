// Package kit 为 MyGo 原生界面提供连续面板、直角控件和通用内容阅读组件。
package kit

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Colors 按界面职责保存颜色，不携带应用状态；AccentSubtle 是带透明度的强调色浅底，用于选中的分段等强调态。
type Colors struct {
	GitCreated, GitModified, GitDeleted                  ui.Color
	Background, Panel, Editor, Elevated                  ui.Color
	CodeBackground, InsetControl                         ui.Color // 嵌入阅读块、附件和浮动按钮的底色
	TabBar, TabInactive, TabActive                       ui.Color
	Text, Muted, Placeholder, Disabled                   ui.Color
	TextSupporting, TextMetadata                         ui.Color
	Border, BorderVariant, BorderFocused, BorderSelected ui.Color
	Hover, Active, Selected                              ui.Color
	HoverOverlay, ActiveOverlay                          ui.Color // 图标按钮叠在所在表面上的交互色
	Accent, AccentText, AccentSubtle                     ui.Color
	Danger, Warning, Success                             ui.Color
	Input, Selection, Added, Deleted                     ui.Color
	ANSI                                                 [16]ui.Color
}

// SyntaxColors 保存代码语法角色的颜色。
type SyntaxColors struct{ Keyword, String, Function, Type, Number, Comment, Property, Operator ui.Color }

// Typography 保存界面、正文和代码的字体、字号和行高。
type Typography struct {
	Font, MonoFont                               string
	BodySize, CaptionSize, HeadingSize, CodeSize float32
	ProseLineHeight, UILineHeight                float32
	CaptionLineHeight, TokenLineHeight           float32
	CodeLineHeight, CodeLabelLineHeight          float32
	TitleLineHeight                              float32
}

// TextRole 是组件选择的文字角色，字号、行高、字体、字重和数字样式由主题统一给出。
type TextRole int

// 文字角色：下列注释中的字号和行高为 One 的默认值。
const (
	TextProse     TextRole = iota // 14/24：Markdown 正文、详情说明
	TextUI                        // 14/20：行标题、按钮、输入框、工具名
	TextCaption                   // 12/16：时间、提示、次要状态
	TextToken                     // 12/20：token 数，等宽数字
	TextCode                      // 12/20：代码、JSON、工具输出、RPC 行，等宽字体
	TextCodeLabel                 // 12/16：工具详情里的小节标签和内容框标题，等宽字体，调用方配次要色
	TextTitle                     // 16/24：小节和页面标题，字重 400
)

// Metrics 保存四像素网格、三档高度（20/28/36）及圆角尺寸。
type Metrics struct {
	Grid                                        float32
	CompactHeight, ControlHeight, HeaderHeight  float32 // 紧凑控件 20、普通控件和列表行 28、标题栏 36
	TabBarHeight, PaneToolbarHeight             float32 // 标签栏和正文工具栏
	TabActionSize, TabCloseSize, TabActionInset float32 // 栏内图标按钮、关闭按钮及操作区外侧留白
	StatusHeight                                float32
	Radius, RadiusLarge                         float32 // 控件 4，浮层和卡片 8
	PanelListRadius                             float32 // 面板列表 0
}

// 图标尺寸三档，照 Zed agent_ui：14 是行首图标、标签和文字工具按钮的默认值；
// 12 用于 20 高紧凑控件和行尾指示（下拉箭头）；16 用于纯图标按钮与状态位。
const (
	IconSizeSmall   float32 = 12
	IconSizeDefault float32 = 14
	IconSizeLarge   float32 = 16
)

// RadiusFull 是圆形控件的圆角，大于任何控件边长的一半，实际绘制时贴合成圆。
const RadiusFull float32 = 9999

// Motion 保存通用界面过渡时长；Reduced 关闭本库的动画。
type Motion struct {
	Fade, DisclosureOpen, DisclosureClose time.Duration
	Reduced                               bool
}

// ButtonChrome 指定普通文字按钮的常态外观。
type ButtonChrome string

const (
	ButtonChromeGhost   ButtonChrome = "ghost"
	ButtonChromeSurface ButtonChrome = "surface"
)

// TabStyle 指定标签轨道与选中态的外观。
type TabStyle string

const (
	TabStyleFlush     TabStyle = "flush"
	TabStyleUnderline TabStyle = "underline"
	TabStylePill      TabStyle = "pill"
)

// WorkspaceStyle 指定工作区面板布局；零值按 WorkspaceStyleFlush 处理。
type WorkspaceStyle string

const (
	WorkspaceStyleFlush  WorkspaceStyle = "flush"
	WorkspaceStyleIsland WorkspaceStyle = "island"
)

// ChromeStyle 指定应用框架的外观；零值按 ChromeStyleWorkbench 处理。
type ChromeStyle string

const (
	ChromeStyleWorkbench ChromeStyle = "workbench"
	ChromeStyleMinimal   ChromeStyle = "minimal"
)

// ComposerStyle 指定消息输入区的布局；零值按 ComposerStyleDocked 处理。
type ComposerStyle string

const (
	ComposerStyleDocked   ComposerStyle = "docked"
	ComposerStyleFloating ComposerStyle = "floating"
)

// MessageStyle 指定消息的呈现方式；零值按 MessageStyleCard 处理。
type MessageStyle string

const (
	MessageStyleCard   MessageStyle = "card"
	MessageStyleBubble MessageStyle = "bubble"
)

// Shadow 保存弹层阴影参数；Color 完全透明表示没有阴影。
type Shadow struct {
	X, Y   float32
	Blur   float32
	Spread float32
	Color  ui.Color
}

// Style 保存布局、控件外观、焦点位置与弹层阴影。
type Style struct {
	WorkspaceStyle WorkspaceStyle
	ChromeStyle    ChromeStyle
	ComposerStyle  ComposerStyle
	MessageStyle   MessageStyle
	ButtonChrome   ButtonChrome
	TabStyle       TabStyle
	FocusOutside   bool
	PopupShadow    Shadow
	DialogShadow   Shadow
}

// Theme 是可复制的主题值，由应用保存，每帧交给 ApplyTheme。
type Theme struct {
	Dark       bool
	Colors     Colors
	Typography Typography
	Metrics    Metrics
	Motion     Motion
	Syntax     SyntaxColors
	Style      Style
	isOne      bool // One 使用原生按钮的历史交互色。
}

type themeKey struct{}
type frameTheme struct {
	value  Theme
	native ui.Theme
}

// OneLight 返回基于 Zed One Light 的明色工作台主题。
func OneLight() Theme {
	// 1. 读取语义颜色并设置统一尺寸。
	return makeOneTheme(false)
}

// OneDark 返回基于 Zed One Dark 的暗色工作台主题。
func OneDark() Theme {
	// 1. 读取语义颜色并设置统一尺寸。
	return makeOneTheme(true)
}

// compactTheme 提供紧凑工作台的文字、尺寸与动效。
func compactTheme(dark bool) Theme {
	// 1. 设置共用的排版与紧凑控件。
	return Theme{
		Dark:       dark,
		Typography: Typography{Font: "system-ui", MonoFont: "monospace", BodySize: 14, CaptionSize: 12, HeadingSize: 16, CodeSize: 12},
		Metrics: Metrics{Grid: 4, CompactHeight: 20, ControlHeight: 28, HeaderHeight: workspaceTitleBarHeight, TabBarHeight: 32, PaneToolbarHeight: 36,
			TabActionSize: 22, TabCloseSize: 18, TabActionInset: 6, StatusHeight: 28, Radius: 4, RadiusLarge: 8, PanelListRadius: 0},
		Motion: Motion{Fade: 120 * time.Millisecond, DisclosureOpen: 200 * time.Millisecond, DisclosureClose: 150 * time.Millisecond},
		Style: Style{
			WorkspaceStyle: WorkspaceStyleFlush, ChromeStyle: ChromeStyleWorkbench,
			ComposerStyle: ComposerStyleDocked, MessageStyle: MessageStyleCard,
			ButtonChrome: ButtonChromeGhost, TabStyle: TabStyleFlush,
		},
	}
}

// makeOneTheme 组装 One 的明暗主题并保留原配色。
func makeOneTheme(dark bool) Theme {
	// 1. 采用紧凑控件与 One 的交互色。
	t := compactTheme(dark)
	t.isOne = true
	// 2. 按语义角色映射 Zed One 配色。
	if dark {
		t.Colors = Colors{Background: ui.Hex("#3b414d"), Panel: ui.Hex("#2f343e"), Editor: ui.Hex("#282c33"), CodeBackground: ui.Hex("#2c3039"), InsetControl: ui.Hex("#22262d"), Elevated: ui.Hex("#2f343e"), Text: ui.Hex("#dce0e5"), Muted: ui.Hex("#a9afbc"), Placeholder: ui.Hex("#878a98"), Disabled: ui.Hex("#878a98"), Border: ui.Hex("#464b57"), BorderVariant: ui.Hex("#363c46"), BorderFocused: ui.Hex("#47679e"), BorderSelected: ui.Hex("#293b5b"), Hover: ui.Hex("#363c46"), Active: ui.Hex("#454a56"), Selected: ui.Hex("#50596a"), Accent: ui.Hex("#74ade8"), AccentText: ui.Hex("#282c33"), AccentSubtle: ui.Hex("#74ade833"), Danger: ui.Hex("#d07277"), Warning: ui.Hex("#dec184"), Success: ui.Hex("#a1c181"), Input: ui.Hex("#282c33"), Selection: ui.Hex("#74ade83d"), Added: ui.Hex("#a1c1811a"), Deleted: ui.Hex("#d072771a")}
		t.Colors.GitCreated, t.Colors.GitModified, t.Colors.GitDeleted = t.Colors.Success, t.Colors.Warning, t.Colors.Danger
		t.Syntax = SyntaxColors{Keyword: ui.Hex("#b477cf"), String: ui.Hex("#a1c181"), Function: ui.Hex("#73ade9"), Type: ui.Hex("#6eb4bf"), Number: ui.Hex("#bf956a"), Comment: ui.Hex("#5d636f"), Property: ui.Hex("#d07277"), Operator: ui.Hex("#6eb4bf")}
		values := []string{"#282c34", "#e06c75", "#98c379", "#e5c07b", "#61afef", "#c678dd", "#56b6c2", "#abb2bf", "#636d83", "#ea858b", "#aad581", "#ffd885", "#85c1ff", "#d398eb", "#6ed5de", "#fafafa"}
		for i, v := range values {
			t.Colors.ANSI[i] = ui.Hex(v)
		}
	} else {
		t.Colors = Colors{Background: ui.Hex("#dcdcdd"), Panel: ui.Hex("#ebebec"), Editor: ui.Hex("#fafafa"), CodeBackground: ui.Hex("#f3f3f3"), InsetControl: ui.Hex("#dcdde0"), Elevated: ui.Hex("#ebebec"), Text: ui.Hex("#242529"), Muted: ui.Hex("#58585a"), Placeholder: ui.Hex("#7e8086"), Disabled: ui.Hex("#7e8086"), Border: ui.Hex("#c9c9ca"), BorderVariant: ui.Hex("#dfdfe0"), BorderFocused: ui.Hex("#7d82e8"), BorderSelected: ui.Hex("#cbcdf6"), Hover: ui.Hex("#dfdfe0"), Active: ui.Hex("#cacaca"), Selected: ui.Hex("#c2c8d3"), Accent: ui.Hex("#5c78e2"), AccentText: ui.Hex("#fafafa"), AccentSubtle: ui.Hex("#5c78e226"), Danger: ui.Hex("#d1383d"), Warning: ui.Hex("#b48a00"), Success: ui.Hex("#3f953a"), Input: ui.Hex("#fafafa"), Selection: ui.Hex("#5c78e23d"), Added: ui.Hex("#3f953a1a"), Deleted: ui.Hex("#d1383d1a")}
		t.Colors.GitCreated, t.Colors.GitModified, t.Colors.GitDeleted = ui.Hex("#669f59"), ui.Hex("#a48819"), ui.Hex("#d36151")
		t.Syntax = SyntaxColors{Keyword: ui.Hex("#a449ab"), String: ui.Hex("#649f57"), Function: ui.Hex("#5b79e3"), Type: ui.Hex("#3882b7"), Number: ui.Hex("#ad6e25"), Comment: ui.Hex("#a2a3a7"), Property: ui.Hex("#d3604f"), Operator: ui.Hex("#3882b7")}
		values := []string{"#000000", "#de3e35", "#3f953a", "#d2b67b", "#2f5af3", "#950095", "#1d8991", "#bbbbbb", "#555555", "#de3e35", "#3f953a", "#d2b67b", "#2f5af3", "#950095", "#1d8991", "#ffffff"}
		for i, v := range values {
			t.Colors.ANSI[i] = ui.Hex(v)
		}
	}
	t.Colors.TextSupporting = ui.Hex("#454444")
	t.Colors.TextMetadata = ui.Hex("#676769")
	if dark {
		t.Colors.TextSupporting = ui.Hex("#c3c3c3")
		t.Colors.TextMetadata = ui.Hex("#9da3b0")
	}
	// 标签栏与未选标签用同一底色；选中标签延续正文。
	t.Colors.TabBar, t.Colors.TabInactive, t.Colors.TabActive = t.Colors.Panel, t.Colors.Panel, t.Colors.Editor
	t.Colors.HoverOverlay = t.Colors.Text.Alpha(.07)
	t.Colors.ActiveOverlay = t.Colors.Text.Alpha(.13)
	return t
}

// Space 返回 n 个网格单位的间距；只用 1、2、3、4、6、8 档，即 4、8、12、16、24、32，5（20）只用于行高。
func (t Theme) Space(n int) float32 {
	return float32(n) * t.Metrics.Grid
}

// TextRole 把文字角色的字号、固定行高、字体和字重应用到文本或容器元素上，颜色和对齐仍由调用方决定。
func (t Theme) TextRole(e ui.Element, role TextRole) ui.Element {
	// 1. 选取角色的字体、字号和行高；未设行高时按旧网格取值。
	ty := t.Typography
	font, size := ty.Font, ty.BodySize
	height, fallback := ty.UILineHeight, 5
	switch role {
	case TextProse:
		height, fallback = ty.ProseLineHeight, 6
	case TextCaption:
		size, height, fallback = ty.CaptionSize, ty.CaptionLineHeight, 4
	case TextToken:
		font, size, height = ty.MonoFont, ty.CaptionSize, ty.TokenLineHeight
	case TextCode:
		font, size, height = ty.MonoFont, ty.CodeSize, ty.CodeLineHeight
	case TextCodeLabel:
		font, size, height, fallback = ty.MonoFont, ty.CaptionSize, ty.CodeLabelLineHeight, 4
	case TextTitle:
		size, height, fallback = ty.HeadingSize, ty.TitleLineHeight, 6
	}
	if height == 0 {
		height = t.Space(fallback)
	}

	// 2. 应用排版；token 数使用等宽数字。
	e = e.Font(font).FontSize(size).FixedLineHeight(height).FontWeight(400)
	if role == TextToken {
		e = e.FontFeatures("tnum")
	}
	return e
}

// scrollbarAlpha 是滚动条滑块在次要色上的不透明度。
const scrollbarAlpha = 0.5

// ApplyTheme 在本帧根节点保存主题并应用 MyGo 的文字、焦点和滚动条颜色。
func ApplyTheme(c *ui.Context, t Theme) {
	// 1. 保存单份主题值，并生成框架所需的基础样式。
	frame := ui.Local(c.Root(), themeKey{}, func() frameTheme { return frameTheme{} })
	frame.value = t
	n := ui.LightTheme()
	if t.Dark {
		n = ui.DarkTheme()
	}
	n.Dark = t.Dark
	n.Background = t.Colors.Editor
	n.Surface = t.Colors.Panel
	n.SurfaceHover = t.Colors.Hover
	n.SurfacePressed = t.Colors.Active
	n.Border = t.Colors.Border
	n.Text = t.Colors.Text
	n.TextMuted = t.Colors.Muted
	n.Accent = t.Colors.Accent
	n.AccentText = t.Colors.AccentText
	if t.isOne {
		n.AccentHover, n.AccentPressed = ui.Hex("#1d4ed8"), ui.Hex("#1e40af")
		if t.Dark {
			n.AccentHover, n.AccentPressed = ui.Hex("#60a5fa"), ui.Hex("#2563eb")
		}
	} else {
		n.AccentHover = t.Colors.Accent.Mix(t.Colors.Text, .12)
		n.AccentPressed = t.Colors.Accent.Mix(t.Colors.Text, .22)
	}
	n.Danger = t.Colors.Danger
	n.Warning = t.Colors.Warning
	n.Success = t.Colors.Success
	n.Selection = t.Colors.Selection
	n.Focus = t.Colors.BorderFocused
	n.Radius = t.Metrics.Radius
	n.Spacing = t.Metrics.Grid
	// 2. 滚动条细一档且跟随主题次要色，所有面板共用。
	n.Scrollbar = t.Colors.Muted.Alpha(scrollbarAlpha)
	n.ScrollbarWidth = t.Space(1)
	n.Font = t.Typography.Font
	n.FontSize = t.Typography.BodySize
	frame.native = *n
	c.SetTheme(&frame.native)
}

// GetTheme 返回本窗口的主题值；未设置时采用 One Light。
func GetTheme(c *ui.Context) Theme {
	// 1. 从根节点读取窗口独立的主题。
	return ui.Local(c.Root(), themeKey{}, func() frameTheme { return frameTheme{value: OneLight()} }).value
}

const outsideFocusWidth float32 = 2

// paintFocusRing 按主题绘制内侧或外侧键盘焦点。
func paintFocusRing(p *ui.Painter, r ui.Rect, t *Theme, radius float32) {
	// 1. 画笔的描边向内绘制；外环先把矩形向四边扩张。
	width := float32(1)
	if t.Style.FocusOutside {
		width = outsideFocusWidth
		r = ui.Rect{X: r.X - width, Y: r.Y - width, W: r.W + 2*width, H: r.H + 2*width}
		if radius > 0 {
			radius += width
		}
	}
	p.Stroke(r, t.Colors.BorderFocused, radius, width)
}

// StyleControlFocus 按主题设置控件轮廓和键盘焦点。
func StyleControlFocus(c *ui.Context, control ui.Element) {
	// 1. 控件背景和内容之后绘制可用控件的键盘焦点。
	t := GetTheme(c)
	control.Radius(t.Metrics.Radius).FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if control.FocusVisible() && !control.IsDisabled() {
			paintFocusRing(p, r, &t, t.Metrics.Radius)
		}
	})
}

// controlState 是控件当前的交互状态，供 controlBackground 取底色。
type controlState struct{ Disabled, Pressed, Selected, Hovered bool }

// controlBackground 返回控件在给定状态下的底色，优先级为禁用 > 按下 > 选中 > 悬停。
func controlBackground(t *Theme, state controlState) ui.Color {
	// 1. 禁用交给框架的 0.5 透明度，不再换色，也不响应其他状态。
	switch {
	case state.Disabled:
		return ui.Transparent
	case state.Pressed:
		return t.Colors.Active
	case state.Selected:
		return t.Colors.Selected
	case state.Hovered:
		return t.Colors.Hover
	}
	return ui.Transparent
}
