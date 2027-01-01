package kit

import (
	"math"
	"runtime"
	"time"

	"github.com/VaalaCat/mygo/style"
)

// StylePreset 保存布局和控件外观的稳定 ID 与展示名称。
type StylePreset struct {
	ID   string
	Name string
}

// PalettePreset 保存配色的稳定 ID 与展示名称。
type PalettePreset struct {
	ID   string
	Name string
}

// StylePresets 按设置界面的顺序返回样式目录。
func StylePresets() []StylePreset {
	// 1. 列出工作台、浮卡与直角样式。
	return []StylePreset{{"workbench", "Workbench"}, {"floating", "Floating"}, {"sharp", "Sharp"}}
}

// PalettePresets 按设置界面的顺序返回配色目录。
func PalettePresets() []PalettePreset {
	// 1. 复制每组明暗配色的目录项。
	presets := make([]PalettePreset, 0, len(palettePresets))
	for _, preset := range palettePresets {
		presets = append(presets, preset.PalettePreset)
	}
	return presets
}

// ThemeOptions 指定与窗口布局无关的控件密度。
type ThemeOptions struct {
	LineSpacing float32 // 阅读行距倍率；零保留主题行距。
	RowDensity  int     // 列表行密度：-1 紧凑，0 主题默认，1 宽松。
	// 字号为零时保留对应密度的默认值，三个字号独立调节。
	BodySize, CodeSize, TerminalSize float32
	// Touch 为触摸操作设置独立的点击区和正文排版。
	Touch bool
}

// BuildTheme 先选取明暗配色，再应用样式；任一 ID 未知时返回空主题与 false。
func BuildTheme(styleID, paletteID string, dark bool, options ...ThemeOptions) (Theme, bool) {
	// 1. 从配色目录选取当前模式的颜色与语法角色。
	var theme Theme
	if paletteID == "one" {
		theme = makeOneTheme(dark)
	} else {
		var palette themePalette
		for _, preset := range palettePresets {
			if preset.ID == paletteID {
				palette = preset.light
				if dark {
					palette = preset.dark
				}
				break
			}
		}
		if palette.background == "" {
			return Theme{}, false
		}
		theme = compactTheme(dark)
		theme.Colors, theme.Syntax = palette.colors()
	}

	// 2. 设置布局、控件尺寸与过渡。
	switch styleID {
	case "workbench":
	case "floating":
		theme.Style = Style{
			WorkspaceStyle: WorkspaceStyleIsland, ChromeStyle: ChromeStyleMinimal,
			ComposerStyle: ComposerStyleFloating, MessageStyle: MessageStyleBubble,
			ButtonChrome: ButtonChromeSurface, TabStyle: TabStyleUnderline, FocusOutside: true,
			PopupShadow:  Shadow{Y: 4, Blur: 16, Color: style.Hex("#00000022")},
			DialogShadow: Shadow{Y: 10, Blur: 30, Color: style.Hex("#00000036")},
		}
		theme.Metrics.Radius, theme.Metrics.RadiusLarge, theme.Metrics.PanelListRadius, theme.Metrics.ControlHeight = 8, 12, 8, 32
		alpha := float32(0.10)
		if dark {
			alpha = 0.22
		}
		theme.Style.IslandShadow = Shadow{Y: 2, Blur: 4, Color: style.RGBA(0, 0, 0, alpha)}
		theme.Metrics.TabActionSize, theme.Metrics.TabCloseSize, theme.Metrics.TabActionInset = 24, 20, 8
	case "sharp":
		theme.Metrics.Radius, theme.Metrics.RadiusLarge, theme.Metrics.PanelListRadius = 0, 0, 0
		theme.Motion.Fade, theme.Motion.DisclosureOpen, theme.Motion.DisclosureClose = 60*time.Millisecond, 80*time.Millisecond, 60*time.Millisecond
	default:
		return Theme{}, false
	}
	// 默认界面使用中性灰阶；语法、终端和强调色保留原配色。
	c := &theme.Colors
	c.UserBubble = c.Inset
	touch := len(options) > 0 && options[0].Touch
	if theme.isOne || touch {
		h := style.Hex
		if dark {
			c.Canvas = h("#171717")
			if touch {
				c.Canvas = h("#000000")
			}
			c.Panel, c.Raised, c.Inset = h("#171717"), h("#262626"), h("#262626")
			c.Hover, c.Active, c.UserBubble = h("#2f2f2f"), h("#383838"), h("#2f2f2f")
			c.Text, c.TextSecondary, c.TextMetadata = h("#ececec"), h("#a3a3a3"), h("#8a8a8a")
			c.Border, c.BorderVariant = style.RGBA(255, 255, 255, .08), style.RGBA(255, 255, 255, .05)
		} else {
			c.Canvas, c.Panel, c.Raised, c.Inset = h("#ffffff"), h("#f9f9f9"), h("#ffffff"), h("#f4f4f4")
			c.Hover, c.Active, c.UserBubble = h("#ececec"), h("#e0e0e0"), c.Inset
			c.Text, c.TextSecondary, c.TextMetadata = h("#0d0d0d"), h("#5d5d5d"), h("#737373")
			c.Border, c.BorderVariant = style.RGBA(0, 0, 0, .08), style.RGBA(0, 0, 0, .05)
		}
		c.Window, c.TabBar, c.TabInactive, c.TabActive = c.Canvas, c.Panel, c.Panel, c.Canvas
		if !touch && styleID == "floating" {
			c.Window = h("#e8e8e8")
			if dark {
				c.Window = h("#090909")
			}
		}
		c.TextSupporting, c.TextTertiary = c.TextSecondary, c.TextMetadata
		c.Selected, c.Input = c.Active, c.Inset
		if touch {
			c.HoverOverlay, c.ActiveOverlay = c.Text.Alpha(.06), c.Text.Alpha(.10)
		}
	}
	// 3. 先计算桌面档位，再按触控密度替换。
	m, ty := &theme.Metrics, &theme.Typography
	theme.Style.BrowserAlign = style.Center
	theme.Colors.Composer = theme.Colors.Canvas
	theme.Colors.Conversation = theme.Colors.Panel
	theme.Colors.Grouped, theme.Colors.Scrim = theme.Colors.Canvas, style.RGBA(0, 0, 0, .4)
	m.TabCloseSlot, m.PrimaryRadius = 14, m.Radius
	m.IconNav, m.IconRow, m.IconInline, m.IconSlot, m.SegmentIcon = IconSizePrimary, IconSizeLarge, IconSizeDefault, IconSizeLarge, IconSizeDefault
	m.RowHeight, m.DoubleRowHeight, m.PopupRowHeight, m.PopupDoubleHeight, m.RowIndent = m.ControlHeight, 44, 24, 40, 16
	m.MinTargetSize, m.RowActionSize, m.PillHeight, m.PillInset = m.CompactHeight, m.CompactHeight, m.ControlHeight, 8
	m.SolidButtonSize, m.SolidIconSize, m.FieldGap = m.ControlHeight, m.IconNav, 8
	m.settingsPageWidth, m.settingsRowInset, m.settingsRowHeight = 720, 12, 40
	m.settingsDoubleHeight, m.settingsInsetHeight = 60, 32
	m.NavInset, m.RowActionInset, m.TreeInset, m.FrameHeaderHeight, m.JumpInset = 12, 8, 6, m.HeaderHeight, 12
	if theme.Style.WorkspaceStyle == WorkspaceStyleIsland {
		m.TreeInset = 8
	}
	m.CodeInset, m.CodeTopInset = 8, 8
	m.TerminalInsetX, m.TerminalMinLineHeight = theme.Space(3), theme.Space(4)
	const desktopComposerInputHeight = 56
	m.ComposerGap, m.ComposerContentWidth, m.ComposerInputHeight, m.ComposerInputPadding = 4, 808, desktopComposerInputHeight, 4
	m.ComposerMinLines, m.ComposerMaxLines = 2, 8
	m.SheetInset, m.HighlightInset, m.RowHighlightInset = theme.Space(4), theme.Space(2), theme.Space(1)
	m.MessageMaxWidth, m.MessageInset, m.ComposerRadius = 800, MessageColumnInset, m.RadiusLarge
	m.BubbleMaxWidth, m.BubbleWidthPercent, m.BubbleInset = 620, 78, 8
	m.ComposerMinHeight, m.ComposerInset, m.ComposerTop, m.ComposerBottom = m.ComposerInputHeight+m.ControlHeight+theme.Space(5), 12, 8, 8
	if theme.Style.ComposerStyle == ComposerStyleFloating {
		theme.Colors.Composer = theme.Colors.Inset
		if dark {
			theme.Colors.Composer = theme.Colors.Raised
		}
		m.ComposerInset = 4
		m.ComposerEdge, m.ComposerFoot, m.ComposerWideEdge, m.ComposerWideFoot = 8, 8, 8, 8
		m.ComposerRadius = m.Radius
	}
	m.ThumbnailSize, m.ThumbnailGridSize = 40, 40
	ty.ProseLineHeight, ty.UILineHeight, ty.CaptionLineHeight, ty.TokenLineHeight, ty.CodeLineHeight, ty.CodeLabelLineHeight, ty.TitleLineHeight = 24, 20, 16, 20, 20, 16, 24
	ty.LargeTitle, ty.NavTitle = TextStyle{24, 32, 600}, TextStyle{14, 20, 600}
	ty.Headings = [3]TextStyle{{20, 28, 600}, {16, 24, 600}, {14, 22, 600}}
	ty.CountSize, ty.CountWeight = 20.0/3, style.Medium
	// 4. 触控模式给按钮和列表留出独立的间距，不显示桌面状态栏。
	if len(options) > 0 && options[0].Touch {
		theme.Touch = true
		theme.processRowHeight = 36
		if runtime.GOOS == "linux" {
			theme.processTitleMarkerOffset = 1
		}
		theme.Style.TopBarEdge = TopBarEdgeFade
		theme.Style.ComposerStyle = ComposerStyleFloating
		m.MessageMaxWidth = 680
		m.settingsPageWidth, m.settingsRowInset, m.settingsRowHeight = 640, 16, 56
		m.settingsDoubleHeight, m.settingsInsetHeight = 72, 36
		m.ComposerGap, m.ComposerContentWidth, m.ComposerInputHeight, m.ComposerInputPadding = 8, 648, 24, 0
		m.ComposerEdge, m.ComposerFoot, m.ComposerWideEdge, m.ComposerWideFoot = 16, 10, 24, 16
		m.ComposerMinLines, m.ComposerMaxLines = 1, 5
		ty.Font = "system-ui, PingFang SC, Noto Sans CJK SC"
		theme.Style.ChromeStyle = ChromeStyleMinimal
		theme.Style.MessageStyle = MessageStyleBubble
		theme.Typography.BodySize, theme.Typography.ProseLineHeight = 15, 26
		theme.Typography.CodeSize, theme.Typography.CodeLineHeight = 13, 20
		ty.CaptionSize, ty.CaptionLineHeight, ty.CountSize, ty.CountWeight = 13, 18, 11.5, style.Semibold
		ty.LargeTitle, ty.NavTitle = TextStyle{28, 34, 600}, TextStyle{17, 22, 600}
		ty.Headings = [3]TextStyle{{22, 30, 600}, {18, 26, 600}, {16, 24, 600}}
		theme.Style.DrawerShadow = Shadow{X: 4, Blur: 16, Color: style.RGBA(0, 0, 0, .08)}
		m.TabCloseSlot, m.PrimaryRadius = 44, RadiusFull
		m.NavInset, m.RowActionInset, m.TreeInset, m.FrameHeaderHeight, m.JumpInset = 16, 12, 12, 44, 12
		m.RowHeight, m.DoubleRowHeight, m.PopupRowHeight, m.PopupDoubleHeight, m.RowIndent = 44, 56, 44, 56, m.IconSlot+theme.Space(2)
		m.CodeInset, m.CodeTopInset = 12, 4
		m.TerminalInsetX, m.TerminalMinLineHeight, m.terminalLineTightening = theme.Space(1), theme.Space(1), 1
		m.BubbleWidthPercent, m.BubbleInset = 80, 12
		m.ComposerMinHeight, m.ComposerInset = 96, 16
		m.ThumbnailSize, m.ThumbnailGridSize = 56, 56
		m.FieldGap, m.RowActionSize = 6, 32
		m.ControlHeight, m.HeaderHeight = 36, 56
		m.MinTargetSize, m.TabActionSize, m.TabCloseSize = 44, 44, 44
		m.PillHeight, m.PillInset = 36, 10
		m.SolidButtonSize, m.SolidIconSize = m.PillHeight, m.IconNav
		m.ComposerToolGap = 18

		m.TabBarHeight, m.PaneToolbarHeight = 48, 48
		m.Radius, m.RadiusLarge = 12, 20

		// 4. 阅读画布、卡片和系统浮层按明暗模式分层，保留各配色的强调色。
		c := &theme.Colors
		if dark {
			c.Added, c.Deleted = c.Success.Alpha(.22), c.Danger.Alpha(.22)
			theme.Style.IslandShadow = Shadow{Y: 4, Blur: 18, Color: style.RGBA(0, 0, 0, .18)}
		} else {
			theme.Style.IslandShadow = Shadow{Y: 4, Blur: 18, Color: style.RGBA(0, 0, 0, .07)}
		}
		theme.Style.BrowserAlign = style.Start
		theme.Style.FitBubbleContent = true
		m.ComposerStroke = 1
		m.ComposerRadius = theme.ConcentricRadius(m.SolidButtonSize/2, theme.Space(2))
		m.ComposerBottom = m.ComposerRadius - m.MinTargetSize/2 - m.ComposerStroke
		m.ComposerToolbarOutset = m.ComposerInset - m.ComposerBottom
		m.ComposerTop = m.ComposerMinHeight - 2*m.ComposerStroke - m.ComposerBottom - m.MinTargetSize - m.ComposerGap - m.ComposerInputHeight
		m.RadiusMin, m.HighlightInset, m.RowHighlightInset, m.CompletionInset = theme.Space(1), theme.Space(3), 0, theme.Space(3)
		c.Composer = c.Raised
		c.Conversation = c.Canvas
		c.Grouped = c.Canvas
		if !dark {
			c.Grouped = style.Hex("#f4f4f4")
		}
		c.Input = c.Inset
		c.Selected = c.Text.Alpha(.06)
		if dark {
			c.Selected = c.Text.Alpha(.10)
		}
		theme.Style.PopupShadow, theme.Style.DialogShadow = theme.Style.IslandShadow, theme.Style.IslandShadow
	}
	c.MenuDimmed = style.Hex("#f0f0f0")
	if dark {
		c.MenuDimmed = style.Hex("#131313")
	}
	c.ComposerControl, c.ComposerControlHover, c.ComposerControlActive = c.Inset, c.Hover, c.Active
	if dark && (theme.isOne || touch) {
		c.ComposerControl, c.ComposerControlHover, c.ComposerControlActive = c.Hover, c.Active, style.Hex("#424242")
	}
	// 设置卡片抬高一层；输入与未选标签沿用设置页底色。
	theme.settingsCard = c.Canvas
	theme.settingsPage = c.Canvas.Mix(c.Text, .06)
	theme.settingsLine = c.Canvas.Mix(c.Text, .135)
	if dark {
		theme.settingsPage = c.Canvas
		raise := float32(.135)
		if touch {
			raise = .195
		}
		theme.settingsCard = theme.settingsPage.Mix(c.Text, raise)
		theme.settingsLine = theme.settingsCard.Mix(c.Text, .135)
	}
	m.cardControlInset = theme.MenuPadding()
	if m.RadiusLarge > 0 {
		m.cardControlInset = m.RadiusLarge - m.Radius
	}
	m.CompletionRadius = theme.NestedRadius(m.RadiusLarge, 1+theme.Space(1))
	m.CodeCopyRadius = m.CompletionRadius
	m.ActionGap, m.DrawerEndInset, m.SidebarFooterHeight, m.SidebarFooterStart = theme.Space(1), theme.Space(1), m.HeaderHeight, theme.Space(2)
	theme.disabledPrimaryBG, theme.disabledPrimaryFG, theme.disabledPrimaryOpacity = theme.Colors.Accent, theme.Colors.AccentText, .5
	theme.countFrame = countIconFrame
	if theme.Touch {
		theme.disabledPrimaryBG, theme.disabledPrimaryFG, theme.disabledPrimaryOpacity = theme.Colors.Inset, theme.Colors.TextTertiary, 1
		m.ActionGap, m.NavEndInset, m.DrawerEndInset, m.SidebarFooterHeight, m.SidebarFooterStart = 0, m.RowActionInset, m.RowActionInset, m.RowHeight, m.NavInset
		theme.countFrame = touchCountIconFrame
	}
	// 5. 设置图标按钮的公开档位及组件专用档位。
	set := func(size IconButtonSize, glyph, surface, target float32) {
		radius := m.Radius
		if theme.Touch {
			radius = surface / 2
		}
		theme.iconButtons[size] = IconButtonStyle{Glyph: glyph, Surface: surface, Target: target, Radius: radius}
	}
	set(IconButtonNav, m.IconNav, m.ControlHeight, max(m.ControlHeight, m.MinTargetSize))
	set(iconButtonRegular, m.IconRow, m.ControlHeight, max(m.ControlHeight, m.MinTargetSize))
	set(IconButtonRow, m.IconRow, m.RowActionSize, m.MinTargetSize)
	if theme.Touch {
		theme.iconButtons[iconButtonStepper] = theme.iconButtons[IconButtonRow]
	} else {
		stepperSize := theme.Space(6)
		set(iconButtonStepper, m.IconRow, stepperSize, stepperSize)
		m.navStartInset = (m.HeaderHeight - m.ControlHeight) / 2
		m.NavEndInset = m.navStartInset
	}
	terminalGlyph := IconSizeSmall
	if theme.Touch {
		terminalGlyph = IconSizeDefault
	}
	set(iconButtonTerminal, terminalGlyph, theme.Space(6), theme.Space(6)+theme.Space(1))
	if theme.Touch {
		theme.iconButtons[IconButtonToolbar] = theme.iconButtons[iconButtonRegular]
		set(IconButtonInline, m.IconInline, 30, m.MinTargetSize)
		theme.iconButtons[iconButtonTabClose] = theme.iconButtons[IconButtonInline]
	} else {
		set(IconButtonToolbar, m.IconRow, m.TabActionSize, m.TabActionSize)
		set(IconButtonInline, m.IconInline, 18, 18)
		set(iconButtonTabClose, m.IconInline, m.TabCloseSize, m.TabCloseSize)
	}
	ty.TerminalSize = ty.CodeSize
	ty.terminalKey = TextStyle{ty.CaptionSize, ty.CaptionLineHeight, 400}
	if len(options) > 0 {
		opt := options[0]
		ty.applySizes(opt)
		if opt.LineSpacing != 0 {
			spacing := min(float32(1.5), max(float32(.8), opt.LineSpacing))
			ty.ProseLineHeight = float32(math.Round(float64(ty.ProseLineHeight * spacing)))
			ty.CodeLineHeight = float32(math.Round(float64(ty.CodeLineHeight * spacing)))
		}
		if opt.RowDensity != 0 {
			density := float32(min(1, max(-1, opt.RowDensity)))
			baseHeight, densityStep := float32(28), float32(4)
			if theme.Touch {
				baseHeight, densityStep = 44, 6
			}
			delta := densityStep * density
			height := baseHeight + delta
			theme.processRowHeight += delta
			m.DoubleRowHeight += height - m.RowHeight
			m.PopupDoubleHeight += height - m.PopupRowHeight
			m.RowHeight, m.PopupRowHeight = height, height
		}
	}
	return theme, true
}

type themePalette struct {
	background, panel, editor, elevated, code, inset string
	text, supporting, muted, metadata, placeholder   string
	accent, accentText, focus, border                string
	danger, warning, success                         string
	gitModified, gitDeleted                          string
	syntax                                           [8]string
	ansi                                             [16]string
}

// colors 将配色映射到语义表面、交互状态、语法和 ANSI 色。
func (palette themePalette) colors() (Colors, SyntaxColors) {
	// 1. 设置表面、文字、强调和状态色。
	h := style.Hex
	var colors Colors
	c := &colors
	c.Window, c.Panel, c.Canvas, c.Raised = h(palette.background), h(palette.panel), h(palette.editor), h(palette.elevated)
	c.CodeSurface, c.Inset, c.Input = h(palette.code), h(palette.inset), h(palette.inset)
	c.Text, c.TextSupporting, c.TextSecondary, c.TextMetadata = h(palette.text), h(palette.supporting), h(palette.muted), h(palette.metadata)
	c.TextTertiary = h(palette.placeholder)
	c.Accent, c.AccentText, c.BorderFocused = h(palette.accent), h(palette.accentText), h(palette.focus)
	c.Danger, c.Warning, c.Success = h(palette.danger), h(palette.warning), h(palette.success)
	c.GitCreated, c.GitModified, c.GitDeleted = c.Success, c.Warning, c.Danger
	if palette.gitModified != "" {
		c.GitModified = h(palette.gitModified)
	}
	if palette.gitDeleted != "" {
		c.GitDeleted = h(palette.gitDeleted)
	}

	// 2. 从表面与强调色派生交互层、标签、选区和差异底色。
	c.Border = h(palette.border)
	c.BorderVariant = c.Border
	if c.Border.A == 255 {
		c.BorderVariant = c.Border.Alpha(.72)
	}
	c.HoverOverlay, c.ActiveOverlay = c.Text.Alpha(.07), c.Text.Alpha(.13)
	c.Hover, c.Active = c.HoverOverlay.Over(c.Panel), c.ActiveOverlay.Over(c.Panel)
	c.AccentSubtle, c.Selection = c.Accent.Alpha(.14), c.Accent.Alpha(.16)
	c.Selected = c.AccentSubtle.Over(c.Panel)
	c.BorderSelected = c.Accent.Alpha(.38).Over(c.Panel)
	c.Added, c.Deleted = c.Success.Alpha(.12), c.Danger.Alpha(.12)
	c.TabBar, c.TabInactive, c.TabActive = c.Panel, c.Panel, c.Canvas
	// 3. 映射代码语法角色与 ANSI 索引。
	s := palette.syntax
	syntax := SyntaxColors{
		Keyword: h(s[0]), String: h(s[1]), Function: h(s[2]), Type: h(s[3]),
		Number: h(s[4]), Comment: h(s[5]), Property: h(s[6]), Operator: h(s[7]),
	}
	for i, value := range palette.ansi {
		c.ANSI[i] = h(value)
	}
	return colors, syntax
}

// syntax 依次为关键字、字符串、函数、类型、数字、注释、属性和运算符；ansi 保留终端的标准 16 色顺序。
var palettePresets = [...]struct {
	PalettePreset
	light, dark themePalette
}{
	{PalettePreset: PalettePreset{"one", "One"}},
	{
		PalettePreset: PalettePreset{"neutral", "Neutral"},
		light: themePalette{
			background: "#f4f4f6", panel: "#fcfcfd", editor: "#ffffff", elevated: "#ffffff", code: "#f4f4f7", inset: "#eeeef2",
			text: "#191a20", supporting: "#353641", muted: "#4b4d5b", metadata: "#555665", placeholder: "#616374",
			accent: "#2454c7", accentText: "#ffffff", focus: "#2052c6", border: "#d2d3da",
			danger: "#a92d3e", warning: "#7b510b", success: "#216445",
			syntax: [8]string{"#6740a8", "#226342", "#1f56ad", "#14616c", "#8e4b1b", "#565969", "#9b3349", "#245087"},
			ansi:   [16]string{"#181920", "#ac293a", "#226735", "#7f540c", "#2454b8", "#803d8f", "#15636a", "#e5e5ed", "#5a5b6b", "#b52034", "#116b45", "#805009", "#2b52c3", "#852f92", "#0a6674", "#ffffff"},
		},
		dark: themePalette{
			background: "#101013", panel: "#212124", editor: "#18181b", elevated: "#2d2e37", code: "#24242e", inset: "#141419",
			text: "#eeeff4", supporting: "#d5d6e1", muted: "#bec1d1", metadata: "#b3b6c8", placeholder: "#9fa3b5",
			accent: "#8bb1ff", accentText: "#101a31", focus: "#9fbdff", border: "#444652",
			danger: "#ef8a98", warning: "#eac278", success: "#86cda7",
			syntax: [8]string{"#c0a2f1", "#96d1ad", "#93bcff", "#83cad3", "#efb484", "#acafc2", "#f49dad", "#7dbbfb"},
			ansi:   [16]string{"#111117", "#ea848e", "#8cc88a", "#e0bd76", "#88abf5", "#c38add", "#7ec5cf", "#d8dae7", "#979bb0", "#ffa5ac", "#a4dca2", "#f5d48d", "#a1bdff", "#dca3f1", "#9ce0e6", "#f8f8fe"},
		},
	},
	{
		PalettePreset: PalettePreset{"crimson", "Crimson"},
		light: themePalette{
			background: "#f4f4f6", panel: "#fcfcfd", editor: "#ffffff", elevated: "#ffffff", code: "#f5f5f7", inset: "#eeeef0",
			text: "#1d1d21", supporting: "#36363b", muted: "#4e4e56", metadata: "#55555d", placeholder: "#63636d",
			accent: "#b82635", accentText: "#ffffff", focus: "#aa2236", border: "#00000012",
			danger: "#9d2943", warning: "#84501b", success: "#256242",
			syntax: [8]string{"#854473", "#38603d", "#9d3048", "#245d73", "#8d4825", "#69515c", "#873950", "#8b3a4d"},
			ansi:   [16]string{"#241c22", "#ac3046", "#31613e", "#825015", "#3956a5", "#7f3b77", "#21626a", "#f3e4e1", "#65525c", "#b42c42", "#1e6745", "#855018", "#434eb3", "#943782", "#11666f", "#fffafa"},
		},
		dark: themePalette{
			background: "#0f0f11", panel: "#1e1e21", editor: "#161618", elevated: "#29292d", code: "#202023", inset: "#121214",
			text: "#f4f4f5", supporting: "#dfdfe3", muted: "#c4c4ca", metadata: "#b5b5be", placeholder: "#a2a2ad",
			accent: "#ff858a", accentText: "#2d1215", focus: "#ff9a9e", border: "#ffffff12",
			danger: "#fa8ba1", warning: "#edbd83", success: "#9bd3a2",
			syntax: [8]string{"#e1a1cb", "#a3d0a7", "#f7a1ae", "#99cedd", "#f0b28b", "#c8aebf", "#efa4c1", "#efb5b7"},
			ansi:   [16]string{"#1a1217", "#f1899b", "#9cc695", "#e6ba7f", "#9caef1", "#d99ccb", "#88c9d0", "#e8d4db", "#aa909f", "#ffadbc", "#b2daae", "#f7d09c", "#b3c0ff", "#f3afe1", "#a4dce3", "#fbf1f4"},
		},
	},
	{
		PalettePreset: PalettePreset{"stone", "Stone"},
		light: themePalette{
			background: "#e9e6df", panel: "#f1eee7", editor: "#faf8f2", elevated: "#fffdf7", code: "#efece4", inset: "#ece8de",
			text: "#292821", supporting: "#414037", muted: "#504d42", metadata: "#5a554a", placeholder: "#666052",
			accent: "#535c31", accentText: "#fffdf6", focus: "#525a28", border: "#a9a397",
			danger: "#9e382d", warning: "#795114", success: "#466034",
			syntax: [8]string{"#695071", "#496133", "#345977", "#2f5e58", "#874428", "#5a564a", "#963f36", "#5a533a"},
			ansi:   [16]string{"#25231e", "#a7352e", "#46622b", "#805212", "#32578e", "#77446f", "#245f5d", "#e9e5d9", "#5e584b", "#ad332b", "#40662f", "#805117", "#3a5199", "#873f77", "#1e6160", "#fffdf3"},
		},
		dark: themePalette{
			background: "#1d1c18", panel: "#2a2822", editor: "#22211c", elevated: "#37342b", code: "#2e2c24", inset: "#1b1a16",
			text: "#f0ece0", supporting: "#ddd5c2", muted: "#c9c1ad", metadata: "#c0b69f", placeholder: "#a79f89",
			accent: "#c2ce8b", accentText: "#242b12", focus: "#d0d797", border: "#6f695b",
			danger: "#f18f80", warning: "#e5ba76", success: "#b5cb88",
			syntax: [8]string{"#d3acd9", "#bdcf8f", "#9ebcde", "#9cc9b5", "#ebaf83", "#b9ad95", "#f09b8c", "#dfc58b"},
			ansi:   [16]string{"#181612", "#ee9783", "#afc77e", "#dfbb74", "#9db9d8", "#d2a3cb", "#8bc3af", "#dfd5bd", "#b3a995", "#ffa896", "#c7d895", "#f5d18a", "#b5d0ee", "#ebbbe0", "#a9dfc6", "#f8f2e3"},
		},
	},
	{
		PalettePreset: PalettePreset{"catppuccin", "Catppuccin"},
		light: themePalette{
			background: "#dce0e8", panel: "#e6e9ef", editor: "#eff1f5", elevated: "#f8f8fc", code: "#e8ebf3", inset: "#dce0eb",
			text: "#303249", supporting: "#414461", muted: "#484c66", metadata: "#515671", placeholder: "#555a74",
			accent: "#6930b7", accentText: "#fbf7ff", focus: "#7337c3", border: "#bcc0d0",
			danger: "#ab2045", warning: "#845019", success: "#32602c", gitModified: "#804d18",
			syntax: [8]string{"#7335a3", "#32632f", "#284fab", "#116371", "#8b4921", "#565973", "#94305e", "#4b499a"},
			ansi:   [16]string{"#282b42", "#ae2244", "#33642d", "#805316", "#2e52b6", "#843986", "#126276", "#e0e3ef", "#525771", "#aa1640", "#28682c", "#84501a", "#304dc8", "#902b88", "#0b657a", "#fcfcff"},
		},
		dark: themePalette{
			background: "#181825", panel: "#26263a", editor: "#1e1e2e", elevated: "#313249", code: "#27273c", inset: "#141422",
			text: "#dce3ff", supporting: "#cbd5f7", muted: "#bec8eb", metadata: "#b4bedf", placeholder: "#a6adcb",
			accent: "#cba6f7", accentText: "#231537", focus: "#d8b4ff", border: "#505275",
			danger: "#f38ba8", warning: "#f9e2af", success: "#a6e3a1",
			syntax: [8]string{"#cba6f7", "#a6e3a1", "#89b4fa", "#94e2d5", "#fab387", "#a6adca", "#f5c2e7", "#89dceb"},
			ansi:   [16]string{"#141421", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#cba6f7", "#94e2d5", "#cdd6f4", "#9da3c2", "#ffa6be", "#b9f3b3", "#fff0c9", "#a5c7ff", "#f5c2e7", "#a5f2e8", "#f5efff"},
		},
	},
	{
		PalettePreset: PalettePreset{"gruvbox", "Gruvbox"},
		light: themePalette{
			background: "#eee0b8", panel: "#f5e8c2", editor: "#fbf1c7", elevated: "#fff7d5", code: "#f6e9bf", inset: "#ebe0b8",
			text: "#322820", supporting: "#48362a", muted: "#584437", metadata: "#644d3c", placeholder: "#705947",
			accent: "#963224", accentText: "#fff5d3", focus: "#9a3b23", border: "#c9b88c",
			danger: "#a12c20", warning: "#7d4d05", success: "#4c5a18",
			syntax: [8]string{"#88326d", "#4d5a17", "#245d68", "#2d604d", "#8c431b", "#625140", "#963927", "#765014"},
			ansi:   [16]string{"#30251e", "#a32922", "#4e5c18", "#815005", "#255c6b", "#843b6e", "#2b614d", "#ebdeb0", "#675543", "#ae261d", "#526012", "#835008", "#265b79", "#943872", "#23654d", "#fff5ce"},
		},
		dark: themePalette{
			background: "#211d1a", panel: "#302922", editor: "#28231e", elevated: "#3d3328", code: "#312a21", inset: "#1f1b18",
			text: "#fbefd1", supporting: "#ebd9b3", muted: "#dfc6a0", metadata: "#d5bb93", placeholder: "#b39b7d",
			accent: "#fabd68", accentText: "#352414", focus: "#ffd27f", border: "#63513a",
			danger: "#fb8775", warning: "#f5c060", success: "#b8c776", gitDeleted: "#fb907e",
			syntax: [8]string{"#e5a7bb", "#bacb7c", "#9ebfc6", "#a6c9a4", "#f8ad75", "#c2ab8d", "#fa927f", "#ebc479"},
			ansi:   [16]string{"#1c1714", "#f79c87", "#b7bd68", "#e9bb5e", "#95b3bf", "#d998b3", "#8dbfa9", "#ebd4a8", "#bdaa95", "#ffa18b", "#cad67a", "#ffd577", "#afd0d9", "#f6b3cd", "#a7dbbd", "#fff3d2"},
		},
	},
	{
		PalettePreset: PalettePreset{"tokyo-night", "Tokyo Night"},
		light: themePalette{
			background: "#d9e0ef", panel: "#e3e8f4", editor: "#eef1f8", elevated: "#f5f7fc", code: "#e6ebf6", inset: "#dce4f2",
			text: "#252944", supporting: "#343955", muted: "#444a68", metadata: "#4b5372", placeholder: "#555b79",
			accent: "#354da9", accentText: "#faf8ff", focus: "#4249b6", border: "#b2bdd8",
			danger: "#a02a4d", warning: "#7e5219", success: "#356039", gitModified: "#7a5018",
			syntax: [8]string{"#6839a5", "#376039", "#3153a6", "#1b5f71", "#884722", "#515a79", "#913663", "#484995"},
			ansi:   [16]string{"#252841", "#aa294c", "#37633b", "#805017", "#3452b4", "#7e3e8a", "#176377", "#e1e7f6", "#515979", "#aa1f42", "#36683b", "#855116", "#394fc7", "#8a348f", "#136579", "#f9faff"},
		},
		dark: themePalette{
			background: "#151627", panel: "#22243a", editor: "#1a1b2e", elevated: "#2d304a", code: "#23263c", inset: "#131525",
			text: "#dce6ff", supporting: "#c7d4f7", muted: "#b6c4e8", metadata: "#aebce0", placeholder: "#a0acce",
			accent: "#94a9ff", accentText: "#161c41", focus: "#a9b7ff", border: "#4b5176",
			danger: "#f798ae", warning: "#e9c087", success: "#a1cf83",
			syntax: [8]string{"#bc9aff", "#a7d78c", "#8caeff", "#85d4eb", "#f1ae83", "#abaed4", "#ec9ec6", "#9ac0fa"},
			ansi:   [16]string{"#121326", "#f385a6", "#a5cb80", "#dfbd7d", "#87a5fc", "#ba98f0", "#7bc9e1", "#c8d7f8", "#969dc6", "#ffa0bb", "#b9df95", "#f7d59a", "#a3baff", "#d7b3ff", "#9bdef3", "#eff1ff"},
		},
	},
}

// 终端字号的可选范围。
const (
	TerminalFontSizeMin = 4
	TerminalFontSizeMax = 24
)

// applySizes 按当前密度的排版比例缩放界面与代码行距。
func (ty *Typography) applySizes(opt ThemeOptions) {
	clamp := func(v float32) float32 { return min(24, max(10, v)) }
	if opt.BodySize != 0 {
		size := clamp(opt.BodySize)
		scale := size / ty.BodySize
		ty.BodySize = size
		for _, v := range []*float32{&ty.CaptionSize, &ty.HeadingSize, &ty.ProseLineHeight, &ty.UILineHeight, &ty.CaptionLineHeight, &ty.TitleLineHeight, &ty.TokenLineHeight, &ty.CodeLabelLineHeight} {
			*v *= scale
		}
		for _, spec := range []*TextStyle{&ty.LargeTitle, &ty.NavTitle, &ty.Headings[0], &ty.Headings[1], &ty.Headings[2]} {
			spec.Size *= scale
			spec.LineHeight *= scale
		}
	}
	if opt.CodeSize != 0 {
		size := clamp(opt.CodeSize)
		ty.CodeLineHeight *= size / ty.CodeSize
		ty.CodeSize = size
	}
	if opt.TerminalSize != 0 {
		ty.TerminalSize = min(TerminalFontSizeMax, max(TerminalFontSizeMin, opt.TerminalSize))
	}
}

// inputHeight 返回当前设备密度下有边界的单行输入高度。
func (t Theme) inputHeight() float32 {
	if t.Touch {
		return t.Metrics.MinTargetSize
	}
	return t.Metrics.ControlHeight
}
