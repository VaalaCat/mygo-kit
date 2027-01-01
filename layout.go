package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"time"
)

// TextWithMutedSuffix 在名称后紧接次要色后缀，继承调用处的字体和名称颜色。
func TextWithMutedSuffix(name, suffix string) ui.Element {
	if suffix == "" {
		return ui.Text(name)
	}
	return ui.RichText(func() { ui.Text(name); ui.Text(suffix).Style(s.TextColor(GetTheme().Colors.TextSecondary)) })
}

// HeaderOpt 设置标题栏的左内边距和左侧内容。
type HeaderOpt struct {
	TitleSuffix string // 紧接标题的次要文字。
	// Inset 是标题文字距左缘的距离，对齐所在列的左对齐线：侧栏和 Dock 用 12，对话区用 16；零值取 12。
	Inset float32
	// Leading 替换标题文字，例如放一组分段控件；为空时显示 title。内容从 Inset 处开始，标题栏高度不变。
	Leading func()
}

// Header 创建紧凑面板标题栏，标题距左缘 12。
func Header(title string, actions func()) ui.Element {
	// 1. 左内边距取侧栏和 Dock 的 12。
	return HeaderWith(title, HeaderOpt{}, actions)
}

// HeaderWith 创建紧凑面板标题栏，左内边距和左侧内容由 opt 决定。
func HeaderWith(title string, opt HeaderOpt, actions func()) ui.Element {
	// 1. 标题与工具按钮共用连续背景，浮卡操作区沿用标签栏的右边距。
	t := GetTheme()
	inset := opt.Inset
	if inset == 0 {
		inset = t.Space(3)
	}
	right := t.Space(1)
	if t.Style.WorkspaceStyle == WorkspaceStyleIsland {
		right = t.Metrics.TabActionInset
	}

	row := ui.Row().Style(s.Height(t.Metrics.HeaderHeight), s.NoShrink(true), s.Padding(0, right, 0, inset), s.Gap(t.Space(1)), s.Align(s.Center), s.Background(t.Colors.Panel))
	row.Children(func() {
		// 2. 左侧是自定义内容或标题文字，其后撑开空白，工具按钮靠右。
		if opt.Leading != nil {
			opt.Leading()
		} else {
			t.TextRole(TextWithMutedSuffix(title, opt.TitleSuffix).Style(s.SingleLine(true), s.Shrink(1), s.Ellipsis("…")), TextUI)
		}
		ui.Spacer()
		if actions != nil {
			actions()
		}
	})
	return row
}

// PanelTopBar 摆放工作台面板的第一行，整栏与标签栏等高，底线计入栏高。
func PanelTopBar(content func() ui.Element) ui.Element {
	// 1. 子行铺满顶栏，父布局统一画底线。
	bar := ui.Column().Style(s.Gap(0)).Children(func() { content().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(GetTheme().Colors.TabBar)) })
	return stylePanelTopBar(bar, ui.Element{}, nil, nil)
}

// PageTopBar 将页面标题与正文起点对齐；content 绘制标题和右侧操作。
func PageTopBar(content func()) ui.Element {
	// 1. 普通页面标题从 16pt 内边距起排，操作贴右。
	t := GetTheme()
	return PanelTopBar(func() ui.Element {
		return ui.Row().Style(s.Padding(0, t.Space(1), 0, t.Space(4)), s.Gap(t.Space(1)), s.Align(s.Center)).Children(content)
	})
}

// PaneToolbarDivider 在桌面顶栏下分隔正文，渐隐主题把边缘交给滚动视口。
func PaneToolbarDivider() {
	t := GetTheme()
	if t.Style.TopBarEdge == TopBarEdgeLine {
		Divider(DividerHorizontal).Style(s.Background(t.PaneToolbarDividerColor()))
	}
}

// stylePanelTopBar 统一工作台顶栏高度与底线，只在可见的选中标签下方留空。
func stylePanelTopBar(bar, viewport ui.Element, selected func() ui.Element, seams func(*ui.Painter, ui.Rect)) ui.Element {
	t := GetTheme()

	return bar.Style(s.Height(t.Metrics.TabBarHeight), s.NoShrink(true)).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if t.Style.TopBarEdge == TopBarEdgeFade {
			return
		}
		// 1. 底线与栏底对齐；有选中标签时扣除它在滚动视口内的部分。
		var bounds, clip ui.Rect
		if selected != nil {
			bounds, clip = selected().Bounds(), viewport.Bounds()
		}
		offset := r.X - bar.Bounds().X
		start, end := max(bounds.X, clip.X)+offset, min(bounds.X+bounds.W, clip.X+clip.W)+offset
		if start < end {
			paintDivider(p, ui.Rect{X: r.X, Y: r.Y, W: start - r.X, H: r.H}, dividerBottom, t.Colors.Border)
			paintDivider(p, ui.Rect{X: end, Y: r.Y, W: r.X + r.W - end, H: r.H}, dividerBottom, t.Colors.Border)
		} else {
			paintDivider(p, r, dividerBottom, t.Colors.Border)
		}
		if seams != nil {
			seams(p, r)
		}
	})
}

// EmptyStateOpt 设置空状态的可选主操作。
type EmptyStateOpt struct {
	// ActionLabel 非空时在文字下方居中显示一个主按钮，点击时调用 OnAction。
	ActionLabel string
	OnAction    func()
}

// EmptyState 在区域中央显示一行提示，可附带一行次要说明。
func EmptyState(title, detail string) ui.Element {
	return EmptyStateWith(title, detail, EmptyStateOpt{})
}

// EmptyStateWith 同 EmptyState，可在文字下方带一个主操作按钮。
func EmptyStateWith(title, detail string, opt EmptyStateOpt) ui.Element {
	// 1. 标题用次要色，说明用占位色，两者居中。
	t := GetTheme()
	return emptyStateArea(t).Children(func() {
		t.TextRole(ui.Text(title), TextUI).Style(s.TextColor(t.Colors.TextSecondary), s.TextAlign(s.Center))
		if detail != "" {
			t.TextRole(ui.Text(detail), TextCaption).Style(s.TextColor(t.Colors.TextTertiary), s.TextAlign(s.Center))
		}
		// 2. 主操作在文字下方居中。
		if opt.ActionLabel != "" {
			button := PrimaryButton(opt.ActionLabel).Style(s.AlignSelf(s.Center), s.Margin(t.Space(2), 0, 0, 0))
			if opt.OnAction != nil {
				button.OnClick(opt.OnAction)
			}
		}
	})
}

// emptyStateArea 将提示放在标题与工具栏之间剩余空间的中央。
func emptyStateArea(t Theme) ui.Element {
	return ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(6)))
}

// LoadingStateOpt 设置列表内的进度行或失败后的重试操作。
type LoadingStateOpt struct {
	Inline     bool
	RetryLabel string
	OnRetry    func()
}

// LoadingState 显示加载进度，失败时显示可换行的消息与重试操作。
func LoadingState(message string, opt LoadingStateOpt) ui.Element {
	// 1. 常驻列表用说明字号，空页面用正文字号并居中。
	t := GetTheme()
	role := TextUI
	content := func() ui.Element {
		if opt.OnRetry != nil {
			return ui.Row().Unselectable().Style(s.Wrap(true), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.MinHeight(t.Metrics.ControlHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(2))).Children(func() {
				t.TextRole(ui.Text(message), role).Style(s.MaxWidth(s.Percent(100)), s.TextColor(t.Colors.TextSecondary), s.TextAlign(s.Center))
				Link(opt.RetryLabel).OnClick(opt.OnRetry)
			})
		}
		row := ui.Row().Unselectable().Style(s.MaxWidth(s.Percent(100)), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(2)))
		if opt.Inline {
			row.Style(s.Height(t.Metrics.ControlHeight), s.NoShrink(true))
		}
		return row.Children(func() {
			Spinner(IconSizeDefault)
			t.TextRole(ui.Text(message).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0)), role).Style(s.TextColor(t.Colors.TextSecondary))
		})
	}
	if opt.Inline {
		role = TextCaption
		return content()
	}
	return emptyStateArea(t).Children(func() { content() })
}

// CopiedFeedbackDuration 是复制成功后按钮显示「已复制」的时长。
const CopiedFeedbackDuration = 2 * time.Second

// readerFrameInsets 返回满高阅读器的正文内距和工具栏末端内距。
func readerFrameInsets(t Theme) (body, headerEnd float32) {
	body = t.Metrics.SheetInset
	button := t.IconButtonStyle(IconButtonInline)
	return body, max(0, body-(button.Target-button.Glyph)/2)
}

// frameHeader 绘制输出或补丁的标题与复制按钮。
func frameHeader(frame ui.Element, embedded bool, title, copyLabel string, copyDisabled bool, copy func()) {
	t := GetTheme()

	if embedded && title == "" {
		target := t.IconButtonStyle(IconButtonInline).Target
		minimum := max(t.Typography.CodeLineHeight, target-2*t.Space(2))
		frame.Style(s.PaddingEnd(target), s.MinHeight(minimum))
		frameCopyButton(copyLabel, copyDisabled, copy).Style(s.Position(s.Absolute), s.Top(-t.Space(2)), s.InsetEnd(-t.Space(2))).Unselectable()
		return
	}
	height := t.Metrics.FrameHeaderHeight
	row := ui.Row().Unselectable().Style(s.Height(height), s.NoShrink(true), s.PaddingStart(t.Space(2)), s.PaddingEnd(frameHeaderCopyInset(t)), s.Gap(t.Space(1)), s.Align(s.Center))
	row.Children(func() {
		t.TextRole(ui.Text(title).Style(s.SingleLine(true), s.Shrink(1)), TextCodeLabel).Style(s.TextColor(t.Colors.TextSecondary))
		ui.Spacer()
		frameCopyButton(copyLabel, copyDisabled, copy)
	})
}

// frameHeaderCopyInset 按可见底框计算上下和末端的等距留白。
func frameHeaderCopyInset(t Theme) float32 {
	return (t.Metrics.FrameHeaderHeight - t.IconButtonStyle(IconButtonInline).Target) / 2
}

// CopyButton 在原位显示复制反馈，提示浮层跟随按钮。
func CopyButton[V ui.BoolValue](_ ui.Element, label string, disabled V, copy func()) ui.Element {
	return frameCopyButton(label, disabled, copy)
}

// frameCopyButton 点击后复制正文，在原位显示两秒「已复制」。
func frameCopyButton[V ui.BoolValue](label string, disabled V, copy func(), radius ...float32) ui.Element {
	// 1. 保留按钮及其焦点，仅切换图标和名称。
	c := ui.Current()
	copied := ui.NewSignal(false)
	title := func() string {
		if copied.Get() {
			return text("copied")
		}
		return label
	}
	var nested *float32
	if len(radius) > 0 {
		nested = &radius[0]
	}
	button := IconButtonWith(nil, label, IconButtonOpt{nestedRadius: nested, Size: IconButtonInline, IconFunc: func() *ui.SVG {
		if copied.Get() {
			return IconCheck
		}
		return IconCopy
	}}).Label(title).Disabled(disabled)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	button.OnClick(func() {
		copy()
		copied.Set(true)
		if cancel != nil {
			cancel()
		}
		cancel = c.After(CopiedFeedbackDuration, func() { copied.Set(false) })
	})
	return TooltipWith(button, TooltipOpt{DynamicText: title, Placement: ui.Placement{Side: ui.SideTop, Align: s.End}})
}

// contentFrame 设置嵌入阅读组件的底色和裁剪范围。
func contentFrame(e ui.Element) ui.Element {
	t := GetTheme()

	return e.Style(s.Radius(t.Metrics.RadiusLarge), s.Overflow(s.Clip), s.Background(t.Colors.CodeSurface), s.BorderWidth(1), s.BorderColor(t.Colors.BorderVariant))
}

// CommandBlock 显示可换行、可原样复制的命令。
func CommandBlock(text, copyLabel string, copy func()) ui.Element {
	t := GetTheme()
	return ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
		t.TextRole(ui.Text(text).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)), TextCode)
		SettingIconButton(IconCopy, copyLabel).OnClick(copy)
	})
}

// dividerEdge 表示分隔线紧贴容器的哪一边。
type dividerEdge uint8

const (
	dividerTop dividerEdge = iota
	dividerBottom
	dividerLeft
	dividerRight
)

func paintDivider(p *ui.Painter, r ui.Rect, edge dividerEdge, color s.Color) {
	const line float32 = 1
	switch edge {
	case dividerBottom:
		r.Y += r.H - line
		fallthrough
	case dividerTop:
		r.H = line
	case dividerRight:
		r.X += r.W - line
		fallthrough
	case dividerLeft:
		r.W = line
	}
	p.Fill(r, color, 0)
}

// DividerDirection 指定父布局中分隔线的方向。
type DividerDirection string

const (
	DividerHorizontal DividerDirection = "horizontal"
	DividerVertical   DividerDirection = "vertical"
)

// Divider 在两个相邻区域之间绘制贯穿父内容区的1pt 分隔线。
func Divider(direction DividerDirection) ui.Element {
	return divider(direction, GetTheme().Colors.Border)
}

// ContentDivider 在内容区内部画次级分隔线。
func ContentDivider(direction DividerDirection) ui.Element {
	return divider(direction, GetTheme().Colors.BorderVariant)
}

func divider(direction DividerDirection, color s.Color) ui.Element {
	line := ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Stretch), s.Background(color))
	if direction == DividerVertical {
		return line.Style(s.Width(1))
	}

	return line.Style(s.Height(1))
}

// WithListSeparators 为等列或等行的内容容器加 1pt 行间线，不在容器首尾补线。
func WithListSeparators(e ui.Element) ui.Element {
	return e.Dividers(s.Rule{Width: 1, Color: GetTheme().Colors.BorderVariant})
}

// MenuPadding 返回直角菜单从边框外沿到内容的默认距离。
func (t Theme) MenuPadding() float32 { return t.Space(1) }

const popupBorderWidth = 1

// StyleMenuPanel 设置菜单面板的同心内缩、圆角、底色与边框，不添加阴影。
func StyleMenuPanel(panel ui.Element) ui.Element {
	// 1. 圆角菜单按内外半径差内缩，直角菜单使用默认内缩。
	t := GetTheme()
	inset := t.Metrics.cardControlInset

	return panel.Style(s.Direction(s.Vertical), s.Gap(0), s.Padding(max(0, inset-popupBorderWidth)), s.Radius(t.Metrics.RadiusLarge), s.Background(t.Colors.Raised), s.BorderWidth(popupBorderWidth), s.BorderColor(t.Colors.Border))
}

// StylePopupPanel 设置菜单浮层的面板样式与主题阴影。
func StylePopupPanel(panel ui.Element) ui.Element {
	// 1. 给真实浮层应用菜单面板样式和阴影。
	applyPanelShadow(StyleMenuPanel(panel), GetTheme().Style.PopupShadow)
	return panel
}

// applyPanelShadow 在面板上绘制主题指定的非透明阴影。
func applyPanelShadow(panel ui.Element, shadow Shadow) {
	// 1. 只追加需要绘制的阴影。
	if shadow.Color.A > 0 {
		panel.Style(s.Shadow(s.BoxShadow{X: shadow.X, Y: shadow.Y, Blur: shadow.Blur, Spread: shadow.Spread, Color: shadow.Color}))
	}
}

// MenuSeparator 绘制菜单内的分组线，上下各留 4 点。
func MenuSeparator() ui.Element {
	return ContentDivider(DividerHorizontal).Style(s.Margin(GetTheme().Space(1), 0))
}

// Popover 创建圆角浮层并复用框架的定位、关闭和焦点处理。
func Popover(anchor ui.Element, open *ui.Signal[bool], content func(panel ui.Element, highlight *ui.Signal[ui.Element])) {
	PopoverWith(anchor, open, ui.Placement{}, content)
}

// PopoverWith 按指定方向和对齐方式挂载浮层，每次打开重新创建行高亮状态。
func PopoverWith(anchor ui.Element, open *ui.Signal[bool], placement ui.Placement, content func(panel ui.Element, highlight *ui.Signal[ui.Element])) {
	// 1. 将锚点间距交给浮层定位。
	t := GetTheme()
	if placement.Offset == 0 {
		placement.Offset = t.Space(1)
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		StylePopupPanel(panel).Style(microTransition(t, true))
		content(panel, ui.NewSignal(ui.Element{}))
	}, placement)
}

// TooltipOpt 指定提示文字、位置和显示条件。
type TooltipOpt struct {
	Text        string
	DynamicText func() string // 非空时取代 Text。
	Placement   ui.Placement
	Suppressed  func() bool // 返回真时不显示提示。
	Truncated   bool        // 仅在锚点文字被截断时显示；未指定文字时提示完整锚点文字。
}

// Tooltip 在锚点悬停或键盘聚焦时显示文字提示。
func Tooltip(el ui.Element, text string) ui.Element {
	// 1. 以默认位置挂载文字提示。
	return TooltipWith(el, TooltipOpt{Text: text})
}

// TooltipWith 绑定提示文字与显示条件，并挂载原生浮层。
func TooltipWith(el ui.Element, opt TooltipOpt) ui.Element {
	// 1. 读取提示文字，触控仅保留可访问描述。
	label := opt.DynamicText
	if label == nil {
		label = func() string { return opt.Text }
	}
	hasText := opt.DynamicText != nil || opt.Text != ""
	t := GetTheme()
	if t.Touch {
		if hasText {
			el.Description(label)
		}
		return el
	}
	if !hasText && !opt.Truncated {
		return el
	}

	// 2. 默认在锚点下方居中，方向、对齐和间距可单独指定。
	placement := opt.Placement
	if placement.Side == 0 {
		placement.Side = ui.SideBottom
		if placement.Align == 0 {
			placement.Align = s.Center
		}
	}
	if placement.Offset == 0 {
		placement.Offset = t.Space(1)
	}

	// 3. 绑定气泡当前的文字与可见条件。
	if !hasText {
		cut := el.Truncated()
		ui.TooltipBase(el, "", func(tip ui.Element) {
			tip.Hidden(func() bool { return !cut.Get() || opt.Suppressed != nil && opt.Suppressed() })
		})
		return el.TooltipTruncated().TooltipPlacement(placement)
	}
	if opt.DynamicText == nil && !opt.Truncated && opt.Suppressed == nil {
		return el.Tooltip(opt.Text).TooltipPlacement(placement)
	}
	var cut ui.Reader[bool]
	if opt.Truncated {
		cut = el.Truncated()
	}
	tipText := ui.NewMemo(func() string {
		if (opt.Suppressed != nil && opt.Suppressed()) || (cut != nil && !cut.Get()) {
			return ""
		}
		return label()
	})
	ui.TooltipBase(el, tipText, func(tip ui.Element) {
		tip.Style(tooltipStyle(GetTheme())).Hidden(func() bool { return tipText.Get() == "" })
		ui.Text(tipText)
	})
	return el.TooltipPlacement(placement)
}

// Split 并排放置两个可调整宽度的面板，分隔线不占面板宽度。
func Split(size *ui.Signal[float32], first, second func()) ui.Element {
	view := splitPanels(size, SplitRow, splitLeading, defaultSplitMinimum, 0, first, second)
	return view
}

// SplitRight reserves a bounded trailing pane without remounting the leading content.
func SplitRight(size *ui.Signal[float32], minWidth, maxWidth float32, shown func() bool, first, second func(), onResizeDone func(float32)) ui.Element {
	return splitPanels(size, SplitRow, splitTrailing, minWidth, 0, first, second, splitTrailingOpt{maxWidth: maxWidth, shown: shown, onResizeDone: onResizeDone})
}

type splitTrailingOpt struct {
	maxWidth     float32
	shown        func() bool
	onResizeDone func(float32)
}

// SplitDirection 指定两个面板的排列方向。
type SplitDirection string

const (
	SplitRow    SplitDirection = "row"
	SplitColumn SplitDirection = "column"
)

// SplitPercent 以百分比排列可调整的两块，首块在前或在上，比例范围为 0–100。
func SplitPercent(direction SplitDirection, percent *ui.Signal[float32], first, second func()) ui.Element {
	// 1. 浮卡分屏使用工作区的拖动槽，普通分屏共享接缝。
	var gap float32
	if GetTheme().Style.WorkspaceStyle == WorkspaceStyleIsland {
		gap = workspaceIslandGap
	}
	view := splitPanels(percent, direction, splitPercent, defaultSplitMinimum, gap, first, second)
	return view
}

const defaultSplitMinimum float32 = 40

// SplitPercentMin 在两侧各保留 minPane 点；容器不足两倍最小尺寸时平分。
func SplitPercentMin(direction SplitDirection, percent *ui.Signal[float32], minPane float32, first, second func()) ui.Element {
	view := splitPanels(percent, direction, splitPercent, minPane, 0, first, second)
	return view
}

type splitSizing int

const (
	splitLeading splitSizing = iota
	splitTrailing
	splitPercent
)

// splitPanels 布局两个面板和可拖动分隔柄；gap 为零时柄覆盖接缝。
func splitPanels(size *ui.Signal[float32], direction SplitDirection, sizing splitSizing, minPane, gap float32, first, second func(), trailingOpt ...splitTrailingOpt) ui.Element {
	// 1. 指定面板的尺寸受可用宽度或高度约束；窗口变窄不覆盖保存的偏好。
	c := ui.Current()
	t := GetTheme()
	vertical := direction == SplitColumn
	var view ui.Element
	if vertical {
		view = ui.Column()
	} else {
		view = ui.Row()
	}

	view.Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(gap), s.Align(s.Stretch))
	if gap == 0 {
		view.Style(s.Background(t.Colors.Canvas))
	}
	extent := view.Size()
	limit := ui.NewMemo(func() float32 {
		bounds := extent.Get()
		if vertical {
			return max(0, bounds.Height-gap)
		}
		return max(0, bounds.Width-gap)
	})
	var opt splitTrailingOpt
	if len(trailingOpt) > 0 {
		opt = trailingOpt[0]
	}
	shown := func() bool { return opt.shown == nil || opt.shown() }
	limitRange := func(length float32) (low, high float32) {
		low = min(minPane, length/2)
		high = length - low
		if opt.maxWidth > 0 {
			high = min(high, opt.maxWidth)
		}
		return low, high
	}
	fit := func(value, limit float32) float32 {
		if limit <= 0 {
			return max(value, 0)
		}
		low, high := limitRange(limit)
		return min(max(value, low), high)
	}
	shownSize := ui.NewMemo(func() float32 {
		if !shown() {
			return 0
		}
		length := limit.Get()
		value := size.Get()
		if opt.shown != nil && value <= 0 {
			value = length * .38
		}
		if sizing == splitPercent {
			value = value * length / 100
		}
		return fit(value, length)
	})
	rtl := ui.NewMemo(func() bool { return !vertical && c.Direction() == ui.RightToLeft })
	view.Children(func() {
		// 2. 固定指定面板，另一个面板从首帧起就占据剩余空间。
		paneStyle := func(fixed bool) s.Attr {
			length := func() s.Length { return s.Px(shownSize.Get()) }
			if !fixed {
				return s.Of(s.Grow(1), s.Shrink(1), s.Basis(0))
			}
			if vertical {
				return s.Of(s.NoShrink(true), s.Height(length))
			}
			return s.Of(s.NoShrink(true), s.Width(length))
		}
		trailing := sizing == splitTrailing
		pane := ui.Box().Style(s.MinWidth(0), s.MinHeight(0), paneStyle(!trailing))
		if gap == 0 {
			pane.Style(s.Overflow(s.Clip))
		}
		pane.Children(first)
		grip := t.Space(3)
		if gap > 0 {
			grip = gap
		}
		handle := ui.Box().Style(s.Position(s.Absolute)).Focusable().Role(ui.RoleSplitter).Label(text("splitter")).FocusRing(false).Hidden(func() bool { return !shown() })
		position := func() s.Length { return s.Offset(shownSize.Get() + (gap-grip)/2) }
		back, forth := ui.KeyLeft, ui.KeyRight
		if vertical {
			handle.Style(s.Left(0), s.Right(0), s.Height(grip), s.Cursor(s.CursorResizeNS))
			if trailing {
				handle.Style(s.Bottom(position))
			} else {
				handle.Style(s.Top(position))
			}
			back, forth = ui.KeyUp, ui.KeyDown
		} else {
			handle.Style(s.Top(0), s.Bottom(0), s.Width(grip), s.Cursor(s.CursorResizeEW))
			if trailing {
				handle.Style(s.InsetEnd(position))
			} else {
				handle.Style(s.InsetStart(position))
			}

		}
		step := t.Space(2)
		ui.Effect(func() {
			length := limit.Get()
			low, high := limitRange(length)
			handle.Range(float64(low), float64(high), float64(shownSize.Get())).Step(float64(step))
		})
		resize := func(value float32) {
			length := limit.Peek()
			value = fit(value, length)
			if sizing == splitPercent && length > 0 {
				value = value * 100 / length
			}
			size.Set(value)
		}
		move := func(delta float32) {
			if rtl.Peek() != trailing {
				delta = -delta
			}
			resize(shownSize.Peek() + delta)
			if opt.onResizeDone != nil {
				opt.onResizeDone(size.Peek())
			}
		}
		handle.OnShortcut(0, back, func() { move(-step) }).OnShortcut(0, forth, func() { move(step) })
		hover, held := ui.NewSignal(false), ui.NewSignal(false)
		handle.OnHover(hover.Set)
		var origin, pressSize float32
		handle.OnPointer(func(ev ui.PointerEvent) {
			at := ev.Window.X
			if vertical {
				at = ev.Window.Y
			} else if rtl.Peek() {
				at = -at
			}
			if trailing {
				at = -at
			}
			switch ev.Kind {
			case ui.PointerPress:
				held.Set(true)
				pressSize = size.Peek()
				origin = at - shownSize.Peek()
			case ui.PointerMove:
				if held.Peek() {
					resize(at - origin)
				}
			case ui.PointerCancel, ui.PointerRelease:
				if held.Peek() && size.Peek() != pressSize && opt.onResizeDone != nil {
					opt.onResizeDone(size.Peek())
				}
				held.Set(false)
			}
		})
		engagedState := ui.NewMemo(func() bool { return held.Get() || hover.Get() || handle.FocusVisible() })
		ui.Effect(func() { rtl.Get(); shownSize.Get(); engagedState.Get(); view.Repaint() })
		view.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !shown() {
				return
			}
			shown, engaged := shownSize.Peek(), engagedState.Peek()
			if trailing {
				extent := r.W
				if vertical {
					extent = r.H
				}
				shown = extent - gap - shown
			}
			if gap > 0 {
				if engaged {
					// 4. 在透明槽的中心画短拖动条。
					const thickness, gripLength = 2, 32
					position := shown + gap/2
					if vertical {
						length := min(gripLength, r.W)
						p.Fill(ui.Rect{X: r.X + (r.W-length)/2, Y: r.Y + position - thickness/2, W: length, H: thickness}, t.Colors.BorderFocused, thickness/2)
					} else {
						if rtl.Peek() {
							position = r.W - position
						}
						length := min(gripLength, r.H)
						p.Fill(ui.Rect{X: r.X + position - thickness/2, Y: r.Y + (r.H-length)/2, W: thickness, H: length}, t.Colors.BorderFocused, thickness/2)
					}
				}
				return
			}
			color := t.Colors.Border
			if engaged {
				color = t.Colors.BorderFocused
			}
			if vertical {
				r.Y += shown
				paintDivider(p, r, dividerTop, color)
			} else {
				if rtl.Peek() {
					r.X += r.W - shown
				} else {
					r.X += shown
				}
				paintDivider(p, r, dividerLeft, color)
			}
		})
		tail := ui.Box().Style(s.MinWidth(0), s.MinHeight(0), paneStyle(trailing))
		if gap == 0 {
			tail.Style(s.Overflow(s.Clip))
		}
		tail.Children(second)
	})
	return view
}

// List 创建紧凑虚拟列表，按业务键保留行。
func List[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(T, ui.ListRow)) *ui.ListElement[T, K] {
	// 1. 使用工作台背景和紧凑间距。
	return ui.List(items, key, row).Style(s.Gap(0), s.Padding(0), s.Radius(0), s.Background(GetTheme().Colors.Canvas))
}

// Tree 显示紧凑虚拟树，展开状态和方向键导航由框架管理。
func Tree[T any, K comparable, V ui.ListValue[T]](roots V, key func(T) K, children func(T) []T, row func(T, ui.TreeRow)) *ui.TreeElement[T, K] {
	// 1. 应用树的背景和文字颜色。
	t := GetTheme()
	return ui.Tree(roots, key, children, row).Style(s.Gap(0), s.Radius(0), s.Background(t.Colors.Canvas), s.TextColor(t.Colors.Text))
}

// OutputHeight 按 ANSI 输出行数计算视口高度，工具内嵌时仅预留复制热区。
func (t Theme) OutputHeight(lines int, maxHeight float32) float32 {
	height := float32(lines)*t.Typography.CodeLineHeight + 2*t.Space(1)

	return min(maxHeight, height+t.Metrics.FrameHeaderHeight+2)
}

// PatchHeight 返回带文件名与复制栏的补丁高度。
func PatchHeight(lines int, maxHeight float32) float32 {
	t := GetTheme()
	height := float32(lines)*t.Typography.CodeLineHeight + t.Metrics.FrameHeaderHeight
	height += 2
	return min(maxHeight, height)
}
