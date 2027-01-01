// Package kit 为 MyGo 原生界面提供连续面板、直角控件和通用内容阅读组件。
package kit

import (
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/VaalaCat/mygo/ui/markdown"
)

// Colors 按界面职责保存颜色，不携带应用状态；AccentSubtle 是带透明度的强调色浅底，用于选中的分段等强调态。
type Colors struct {
	MenuDimmed                                                               s.Color // 二级菜单打开时一级卡片的底色。
	ComposerControl, ComposerControlHover, ComposerControlActive             s.Color // 输入卡内嵌控件的静止、悬停和按压底色。
	UserBubble                                                               s.Color // 用户消息气泡。
	Composer                                                                 s.Color // 输入卡表面。
	Conversation                                                             s.Color // 消息面板底色。
	Window, Canvas, Grouped, Panel, Raised, Inset, CodeSurface, Input, Scrim s.Color
	Text, TextSecondary, TextTertiary                                        s.Color
	TextSupporting, TextMetadata                                             s.Color // 仅由组件的分组头与元信息槽读取，业务层不直接使用。
	GitCreated, GitModified, GitDeleted                                      s.Color
	TabBar, TabInactive, TabActive                                           s.Color
	Border, BorderVariant, BorderFocused, BorderSelected                     s.Color
	Hover, Active, Selected                                                  s.Color
	HoverOverlay, ActiveOverlay                                              s.Color // 图标按钮叠在所在表面上的交互色
	Accent, AccentText, AccentSubtle                                         s.Color
	Danger, Warning, Success                                                 s.Color
	Selection, Added, Deleted                                                s.Color
	ANSI                                                                     [16]s.Color
}

// SyntaxColors 保存代码语法角色的颜色。
type SyntaxColors struct{ Keyword, String, Function, Type, Number, Comment, Property, Operator s.Color }

// Typography 保存界面、正文和代码的字体、字号和行高。
type TextStyle struct {
	Size, LineHeight float32
	Weight           s.Weight
}

// Typography 保存主题排版与标题阶梯。
type Typography struct {
	TerminalSize         float32
	terminalKey          TextStyle
	CountWeight          s.Weight
	LargeTitle, NavTitle TextStyle
	Headings             [3]TextStyle

	CountSize                                    float32 // 触控分组标题与计数图标字号。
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
	TextLargeTitle
	TextNavTitle
	TextHeading1
	TextHeading2
	TextHeading3
	TextSection
	TextTitle // 16/24：小节和页面标题，字重 400
)

// IconButtonStyle 定义同一档按钮的图标视框、可见底框、点击区和状态色。
type IconButtonStyle struct {
	Glyph, Surface, Target, Radius float32
	Foreground, Hover, Active      s.Color
}

// IconButtonStyle 按按钮用途计算尺寸；工具栏与标签栏共享同一档。
func (t Theme) IconButtonStyle(size IconButtonSize) IconButtonStyle {
	if size == IconButtonProcessRow {
		size = IconButtonRow
	}
	v := t.iconButtons[size]
	v.Foreground, v.Hover, v.Active = t.Colors.TextSecondary, t.Colors.Hover, t.Colors.Active
	return v
}

// RowIcons 统一带文字控件的前置图标、占位宽度和尾部指示符。
type RowIcons struct {
	Leading, Slot, Chevron, Segment float32
	Foreground                      s.Color
}

// RowIcons 返回菜单、列表和文字按钮共用的图标规格。
func (t Theme) RowIcons() RowIcons {
	m := t.Metrics
	return RowIcons{Leading: m.IconRow, Slot: m.IconSlot, Chevron: m.IconInline, Segment: m.SegmentIcon, Foreground: t.Colors.TextSecondary}
}

// ConcentricRadius 根据内圆角和两侧等距留白计算外圆角。
func (t Theme) ConcentricRadius(inner, inset float32) float32 { return inner + inset }

// NestedRadius 根据外圆角和两侧等距留白计算内圆角。
func (t Theme) NestedRadius(outer, inset float32) float32 {
	return min(outer, max(t.Metrics.RadiusMin, outer-inset))
}

// ControlInset 返回文字到交互底框的最小水平留白。
func (t Theme) ControlInset() float32 { return t.Metrics.PillInset }

// RowInset 返回菜单项和列表文字的水平留白。
func (t Theme) RowInset() float32 { return t.Space(3) }

// Metrics 保存四像素网格、控件与栏高及圆角尺寸。
type Metrics struct {
	CompletionRadius, CodeCopyRadius                                                                  float32
	RadiusMin, SheetInset, HighlightInset, RowHighlightInset, ComposerToolbarOutset, CompletionInset  float32
	ActionGap, NavEndInset, DrawerEndInset, SidebarFooterHeight, SidebarFooterStart                   float32
	navStartInset                                                                                     float32
	ComposerStroke                                                                                    float32
	ComposerGap, ComposerContentWidth, ComposerEdge, ComposerFoot, ComposerWideEdge, ComposerWideFoot float32
	ComposerToolGap                                                                                   float32 // 输入栏相邻无底色操作的图形间距。
	ComposerInputHeight, ComposerInputPadding                                                         float32
	ComposerMinLines, ComposerMaxLines                                                                int
	MessageMaxWidth, MessageInset, ComposerRadius                                                     float32
	BubbleMaxWidth, BubbleWidthPercent, BubbleInset                                                   float32
	ComposerMinHeight, ComposerInset, ComposerTop, ComposerBottom                                     float32
	skeletonBlockHeight, skeletonLineHeight                                                           float32
	ThumbnailSize, ThumbnailGridSize                                                                  float32
	TabCloseSlot, PrimaryRadius                                                                       float32
	IconNav, IconRow, IconInline, IconSlot, SegmentIcon                                               float32
	RowHeight, DoubleRowHeight, PopupRowHeight, PopupDoubleHeight, RowIndent                          float32
	NavInset, RowActionInset, TreeInset, FrameHeaderHeight, JumpInset                                 float32
	TerminalInsetX, TerminalMinLineHeight, terminalLineTightening                                     float32
	CodeInset, CodeTopInset                                                                           float32

	FieldGap, RowActionSize                                                  float32 // 触控字段间距、列表操作图标及底框。
	PillHeight, PillInset                                                    float32 // 紧凑胶囊的视觉高度与水平内边距。
	SolidButtonSize, SolidIconSize                                           float32 // 实心圆及其图标的视觉尺寸。
	settingsPageWidth, settingsRowInset, settingsRowHeight, cardControlInset float32
	settingsDoubleHeight, settingsInsetHeight                                float32
	MinTargetSize                                                            float32 // 紧凑按钮的最小点击尺寸。
	Grid                                                                     float32
	CompactHeight, ControlHeight, HeaderHeight                               float32 // 紧凑控件 20、普通控件和列表行 28 或 32、标题栏 36
	TabBarHeight, PaneToolbarHeight                                          float32 // 标签栏和正文工具栏
	TabActionSize, TabCloseSize, TabActionInset                              float32 // 栏内图标按钮、关闭按钮及操作区外侧留白
	StatusHeight                                                             float32
	Radius, RadiusLarge                                                      float32 // 控件 4，浮层和卡片 8
	PanelListRadius                                                          float32 // 面板列表 0
}

// 图标尺寸按用途选取，和设备密度、底框、点击区无关。
const (
	IconSizeSmall   float32 = 12 // 辅助标记。
	IconSizeDefault float32 = 14 // 次要操作和小型指示。
	IconSizeLarge   float32 = 16 // 标准列表、菜单、消息和工具图标。
	IconSizePrimary float32 = 20 // 一级导航和主要操作。
)

// RadiusFull 是圆形控件的圆角，大于任何控件边长的一半，实际绘制时贴合成圆。
const RadiusFull float32 = 9999

// Motion 保存通用界面过渡时长；Reduced 关闭本库的动画。
type Motion struct {
	Reveal                                              markdown.Reveal
	Follow                                              *ui.Animation
	Fade, DisclosureOpen, DisclosureClose, TooltipDelay time.Duration
	Panel, Scroll                                       *ui.Animation // 共享预设，保持 Theme 可作为信号值比较。
	spinnerPeriod, skeletonPeriod                       time.Duration
	Reduced                                             bool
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
	Color  s.Color
}

// TopBarEdge 指定顶栏和正文之间的分隔方式。
type TopBarEdge uint8

const (
	TopBarEdgeLine TopBarEdge = iota
	TopBarEdgeFade
)

// Style 保存各控件的呈现方式。
type Style struct {
	TopBarEdge       TopBarEdge
	BrowserAlign     s.Alignment // 浏览器画布沿纵向的对齐方式。
	FitBubbleContent bool        // 短消息气泡按实际内容宽度收紧。
	WorkspaceStyle   WorkspaceStyle
	ChromeStyle      ChromeStyle
	ComposerStyle    ComposerStyle
	MessageStyle     MessageStyle
	ButtonChrome     ButtonChrome
	TabStyle         TabStyle
	FocusOutside     bool
	IslandShadow     Shadow
	DrawerShadow     Shadow
	PopupShadow      Shadow
	DialogShadow     Shadow
}

// Theme 是可复制的主题值，由应用通过 Themed 或 ApplyTheme 提供。
type Theme struct {
	disabledPrimaryBG, disabledPrimaryFG s.Color
	disabledPrimaryOpacity               float32
	countFrame                           *ui.SVG
	processRowHeight                     float32 // 思考和工具标题共享的行高。
	processTitleMarkerOffset             float32 // 工具标题的状态标记与文字墨迹对齐的偏移。

	settingsPage, settingsCard, settingsLine s.Color
	iconButtons                              [iconButtonStepper + 1]IconButtonStyle

	Dark       bool
	Touch      bool // 使用触控热区与窄屏抽屉布局。
	Colors     Colors
	Typography Typography
	Metrics    Metrics
	Motion     Motion
	Syntax     SyntaxColors
	Style      Style
	isOne      bool // One 使用原生按钮的历史交互色。
}

// 窗口根元素拥有工作台主题，卸载时释放。
var windowThemes = make(map[ui.Element]*Theme)

// 局部主题跟随 MyGo 的主题容器及其浮层。
var localThemes = make(map[*ui.Theme]*Theme)

// Themed 在主题切换时重新挂载工作台，应用状态由外部信号保留。
func Themed(theme func() Theme, content func()) {
	// 1. 只订阅主题，内容自行建立绑定。
	ui.DynamicOn(theme, func(t Theme) { ApplyTheme(t); content() })
}

// OneLight 返回基于 Zed One Light 的明色工作台主题。
func OneLight() Theme {
	// 1. 读取语义颜色并设置统一尺寸。
	t, _ := BuildTheme("workbench", "one", false)
	return t
}

// OneDark 返回基于 Zed One Dark 的暗色工作台主题。
func OneDark() Theme {
	// 1. 读取语义颜色并设置统一尺寸。
	t, _ := BuildTheme("workbench", "one", true)
	return t
}

// compactTheme 提供紧凑工作台的文字、尺寸与动效。
func compactTheme(dark bool) Theme {
	// 1. 设置共用的排版与紧凑控件。
	return Theme{
		processRowHeight: 32,
		Dark:             dark,
		Typography:       Typography{Font: "system-ui", MonoFont: FontMono, BodySize: 14, CaptionSize: 12, HeadingSize: 16, CodeSize: 12},
		Metrics: Metrics{Grid: 4, CompactHeight: 20, ControlHeight: 28, HeaderHeight: workspaceTitleBarHeight, TabBarHeight: 32, PaneToolbarHeight: 36,
			TabActionSize: 22, TabCloseSize: 18, TabActionInset: 6, StatusHeight: 28, Radius: 4, RadiusLarge: 8, PanelListRadius: 0,
			skeletonBlockHeight: 112, skeletonLineHeight: 48},
		Motion: Motion{Reveal: markdown.Reveal{Unit: markdown.ByWord, CatchUp: 200 * time.Millisecond, Fade: 200 * time.Millisecond}, Follow: &messageFollow, TooltipDelay: 600 * time.Millisecond, Panel: &ui.Snappy, Scroll: &ui.Smooth, Fade: 120 * time.Millisecond, DisclosureOpen: 200 * time.Millisecond, DisclosureClose: 150 * time.Millisecond,
			spinnerPeriod: 900 * time.Millisecond, skeletonPeriod: 1500 * time.Millisecond},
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
		t.Colors = Colors{Window: s.Hex("#3b414d"), Panel: s.Hex("#2f343e"), Canvas: s.Hex("#282c33"), CodeSurface: s.Hex("#2c3039"), Inset: s.Hex("#22262d"), Raised: s.Hex("#2f343e"), Text: s.Hex("#dce0e5"), TextSecondary: s.Hex("#a9afbc"), TextTertiary: s.Hex("#878a98"), Border: s.Hex("#464b57"), BorderVariant: s.Hex("#363c46"), BorderFocused: s.Hex("#47679e"), BorderSelected: s.Hex("#293b5b"), Hover: s.Hex("#363c46"), Active: s.Hex("#454a56"), Selected: s.Hex("#50596a"), Accent: s.Hex("#74ade8"), AccentText: s.Hex("#282c33"), AccentSubtle: s.Hex("#74ade833"), Danger: s.Hex("#d07277"), Warning: s.Hex("#dec184"), Success: s.Hex("#a1c181"), Input: s.Hex("#282c33"), Selection: s.Hex("#74ade83d"), Added: s.Hex("#a1c1811a"), Deleted: s.Hex("#d072771a")}
		t.Colors.GitCreated, t.Colors.GitModified, t.Colors.GitDeleted = t.Colors.Success, t.Colors.Warning, t.Colors.Danger
		t.Syntax = SyntaxColors{Keyword: s.Hex("#b477cf"), String: s.Hex("#a1c181"), Function: s.Hex("#73ade9"), Type: s.Hex("#6eb4bf"), Number: s.Hex("#bf956a"), Comment: s.Hex("#5d636f"), Property: s.Hex("#d07277"), Operator: s.Hex("#6eb4bf")}
		values := []string{"#282c34", "#e06c75", "#98c379", "#e5c07b", "#61afef", "#c678dd", "#56b6c2", "#abb2bf", "#636d83", "#ea858b", "#aad581", "#ffd885", "#85c1ff", "#d398eb", "#6ed5de", "#fafafa"}
		for i, v := range values {
			t.Colors.ANSI[i] = s.Hex(v)
		}
	} else {
		t.Colors = Colors{Window: s.Hex("#dcdcdd"), Panel: s.Hex("#ebebec"), Canvas: s.Hex("#fafafa"), CodeSurface: s.Hex("#f3f3f3"), Inset: s.Hex("#dcdde0"), Raised: s.Hex("#ebebec"), Text: s.Hex("#242529"), TextSecondary: s.Hex("#58585a"), TextTertiary: s.Hex("#7e8086"), Border: s.Hex("#c9c9ca"), BorderVariant: s.Hex("#dfdfe0"), BorderFocused: s.Hex("#7d82e8"), BorderSelected: s.Hex("#cbcdf6"), Hover: s.Hex("#dfdfe0"), Active: s.Hex("#cacaca"), Selected: s.Hex("#c2c8d3"), Accent: s.Hex("#5c78e2"), AccentText: s.Hex("#fafafa"), AccentSubtle: s.Hex("#5c78e226"), Danger: s.Hex("#d1383d"), Warning: s.Hex("#b48a00"), Success: s.Hex("#3f953a"), Input: s.Hex("#fafafa"), Selection: s.Hex("#5c78e23d"), Added: s.Hex("#3f953a1a"), Deleted: s.Hex("#d1383d1a")}
		t.Colors.GitCreated, t.Colors.GitModified, t.Colors.GitDeleted = s.Hex("#669f59"), s.Hex("#a48819"), s.Hex("#d36151")
		t.Syntax = SyntaxColors{Keyword: s.Hex("#a449ab"), String: s.Hex("#649f57"), Function: s.Hex("#5b79e3"), Type: s.Hex("#3882b7"), Number: s.Hex("#ad6e25"), Comment: s.Hex("#a2a3a7"), Property: s.Hex("#d3604f"), Operator: s.Hex("#3882b7")}
		values := []string{"#000000", "#de3e35", "#3f953a", "#d2b67b", "#2f5af3", "#950095", "#1d8991", "#bbbbbb", "#555555", "#de3e35", "#3f953a", "#d2b67b", "#2f5af3", "#950095", "#1d8991", "#ffffff"}
		for i, v := range values {
			t.Colors.ANSI[i] = s.Hex(v)
		}
	}
	t.Colors.TextSupporting = s.Hex("#454444")
	t.Colors.TextMetadata = s.Hex("#676769")
	if dark {
		t.Colors.TextSupporting = s.Hex("#c3c3c3")
		t.Colors.TextMetadata = s.Hex("#9da3b0")
	}
	// 标签栏与未选标签用同一底色；选中标签延续正文。
	t.Colors.TabBar, t.Colors.TabInactive, t.Colors.TabActive = t.Colors.Panel, t.Colors.Panel, t.Colors.Canvas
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
	weight := s.Weight(400)
	height, fallback := ty.UILineHeight, 5
	switch role {
	case TextLargeTitle, TextNavTitle, TextHeading1, TextHeading2, TextHeading3:
		spec := ty.LargeTitle
		if role == TextNavTitle {
			spec = ty.NavTitle
		} else if role >= TextHeading1 {
			spec = ty.Headings[role-TextHeading1]
		}
		size, height, weight = spec.Size, spec.LineHeight, spec.Weight
	case TextSection:
		size, height, weight = ty.CaptionSize, ty.CaptionLineHeight, s.Medium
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
	e = e.Style(s.Font(font), s.FontSize(size), s.FixedLineHeight(height), s.FontWeight(weight))
	if role == TextToken {
		e = e.Style(s.FontFeatures("tnum"))
	}
	return e
}

// scrollbarAlpha 是滚动条滑块在次要色上的不透明度。
const scrollbarAlpha = 0.5

// tooltipMaxWidth 是宽窗口中提示浮层的宽度上限。
const tooltipMaxWidth = 360

// ApplyTheme 在窗口根节点保存主题并应用 MyGo 的文字、焦点、滚动条和提示样式。
func ApplyTheme(t Theme) {
	// 1. 保存单份主题值，并生成框架所需的基础样式。
	c := ui.Current()

	root := c.Root()
	windowThemes[root] = &t
	ui.OnCleanup(func() {
		if windowThemes[root] == &t {
			delete(windowThemes, root)
		}
	})
	n := ui.LightTheme()
	if t.Dark {
		n = ui.DarkTheme()
	}
	n.Dark = t.Dark
	n.Background = t.Colors.Canvas
	n.Surface = t.Colors.Panel
	n.SurfaceHover = t.Colors.Hover
	n.SurfacePressed = t.Colors.Active
	n.Border = t.Colors.Border
	n.Text = t.Colors.Text
	n.TextMuted = t.Colors.TextSecondary
	n.Accent = t.Colors.Accent
	n.AccentText = t.Colors.AccentText
	if t.isOne {
		n.AccentHover, n.AccentPressed = s.Hex("#1d4ed8"), s.Hex("#1e40af")
		if t.Dark {
			n.AccentHover, n.AccentPressed = s.Hex("#60a5fa"), s.Hex("#2563eb")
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
	n.Scrollbar = t.Colors.TextSecondary.Alpha(scrollbarAlpha)
	n.ScrollbarWidth = t.Space(1)
	n.Font = t.Typography.Font
	n.FontSize = t.Typography.BodySize
	// 3. 提示采用主题的浮层颜色、说明字号与独立悬停延迟。
	n.TooltipDelay = t.Motion.TooltipDelay
	n.TooltipWarm = -1
	c.SetTheme(n)
	c.SetTooltipStyle(tooltipStyle(t))
}

// tooltipStyle 设置提示的主题色、排版和微过渡。
func tooltipStyle(t Theme) s.Attr {
	// 1. 按面板尺寸裁剪提示文字。
	captionLineHeight := t.Typography.CaptionLineHeight
	if captionLineHeight == 0 {
		captionLineHeight = t.Space(4)
	}
	return s.Of(
		s.MaxWidth(tooltipMaxWidth), s.Overflow(s.Clip), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Metrics.RadiusLarge),
		s.Background(t.Colors.Raised), s.TextColor(t.Colors.Text), s.BorderWidth(1), s.BorderColor(t.Colors.Border),
		s.FontSize(t.Typography.CaptionSize), s.FixedLineHeight(captionLineHeight), s.Shadow(s.BoxShadow{}), microTransition(t, false),
	)
}

// GetTheme 返回本窗口的主题值；未设置时采用 One Light。
func GetTheme() Theme {
	// 1. 从根节点读取窗口独立的主题。
	c := ui.Current()

	if len(localThemes) != 0 {
		if theme := localThemes[ui.Untrack(c.Theme)]; theme != nil {
			return *theme
		}
	}
	if theme := windowThemes[c.Root()]; theme != nil {
		return *theme
	}
	return OneLight()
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
	p.Border(r, t.Colors.BorderFocused, width, radius)
}

// StyleControlFocus 按主题设置控件轮廓和键盘焦点。
func StyleControlFocus(control ui.Element) {
	// 1. 控件背景和内容之后绘制可用控件的键盘焦点。
	t := GetTheme()

	control.Style(s.Radius(t.Metrics.Radius)).FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if control.FocusVisible() && !p.Disabled() {
			paintFocusRing(p, r, &t, t.Metrics.Radius)
		}
	})
}

// controlState 是控件当前的交互状态，供 controlBackground 取底色。
type controlState struct{ Disabled, Pressed, Selected, Hovered bool }

// controlBackground 返回控件在给定状态下的底色，优先级为禁用 > 按下 > 选中 > 悬停。
func controlBackground(t *Theme, state controlState) s.Color {
	// 1. 禁用交给框架的 0.5 透明度，不再换色，也不响应其他状态。
	switch {
	case state.Disabled:
		return s.Transparent
	case state.Pressed:
		return t.Colors.Active
	case state.Selected:
		return t.Colors.Selected
	case state.Hovered:
		return t.Colors.Hover
	}
	return s.Transparent
}

// PaneToolbarDividerColor 返回标签页顶栏与正文之间的分隔色。
func (t Theme) PaneToolbarDividerColor() s.Color {
	// 1. 浮卡内部沿用卡片轮廓色，普通工作台沿用面板分隔色。
	if t.Style.WorkspaceStyle == WorkspaceStyleIsland {
		return t.Colors.BorderVariant
	}
	return t.Colors.Border
}

// micro 统一微过渡曲线。
func (m Motion) micro() ui.Animation { return ui.Animation{Duration: m.Fade, Ease: ui.EaseOut} }
func (m Motion) disclosure(d time.Duration) ui.Animation {
	return ui.Animation{Duration: d, Ease: ui.EaseInOut}
}
func (m Motion) morph(d time.Duration) ui.Animation {
	return ui.Animation{Duration: d, Ease: ui.Linear}
}

// messageFollow 从首帧开始跟随最新消息。
var messageFollow = ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut}
