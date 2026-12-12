package kit

import (
	"github.com/egoist/mygo/ui"
	"time"
)

// TextWithMutedSuffix 在名称后紧接次要色后缀，继承调用处的字体和名称颜色。
func TextWithMutedSuffix(c *ui.Context, name, suffix string) ui.Element {
	if suffix == "" {
		return ui.Text(c, name)
	}
	return ui.RichText(c, ui.Span{Text: name}, ui.Span{Text: suffix, Color: GetTheme(c).Colors.Muted})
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
func Header(c *ui.Context, title string, actions func()) ui.Element {
	// 1. 左内边距取侧栏和 Dock 的 12。
	return HeaderWith(c, title, HeaderOpt{}, actions)
}

// HeaderWith 创建紧凑面板标题栏，左内边距和左侧内容由 opt 决定。
func HeaderWith(c *ui.Context, title string, opt HeaderOpt, actions func()) ui.Element {
	// 1. 标题与工具按钮共用连续背景，右侧给图标按钮留出 4 像素。
	t := GetTheme(c)
	inset := opt.Inset
	if inset == 0 {
		inset = t.Space(3)
	}
	row := ui.Row(c).Height(t.Metrics.HeaderHeight).Shrink(0).Padding(0, t.Space(1), 0, inset).Gap(t.Space(1)).AlignItems(ui.Center).Background(t.Colors.Panel)
	row.Children(func() {
		// 2. 左侧是自定义内容或标题文字，其后撑开空白，工具按钮靠右。
		if opt.Leading != nil {
			opt.Leading()
		} else {
			t.TextRole(TextWithMutedSuffix(c, title, opt.TitleSuffix).SingleLine().Shrink(1).Ellipsis("…"), TextUI)
		}
		ui.Spacer(c)
		if actions != nil {
			actions()
		}
	})
	return row
}

// PanelTopBar 摆放工作台面板的第一行，整栏与标签栏等高，底线计入栏高。
func PanelTopBar(c *ui.Context, content func() ui.Element) ui.Element {
	// 1. 子行铺满顶栏，父布局统一画底线。
	bar := ui.Column(c).Gap(0).Children(func() { content().Fill().Background(GetTheme(c).Colors.TabBar) })
	return stylePanelTopBar(c, bar, ui.Element{}, ui.Element{}, nil)
}

// PageTopBar 将页面标题与正文起点对齐；content 绘制标题和右侧操作。
func PageTopBar(c *ui.Context, content func()) ui.Element {
	// 1. 普通页面标题从 16pt 内边距起排，操作贴右。
	t := GetTheme(c)
	return PanelTopBar(c, func() ui.Element {
		return ui.Row(c).Padding(0, t.Space(1), 0, t.Space(4)).Gap(t.Space(1)).AlignItems(ui.Center).Children(content)
	})
}

// stylePanelTopBar 统一工作台顶栏高度与底线，只在可见的选中标签下方留空。
func stylePanelTopBar(c *ui.Context, bar, viewport, selected ui.Element, seams func(*ui.Painter, ui.Rect)) ui.Element {
	t := GetTheme(c)
	return bar.Height(t.Metrics.TabBarHeight).Shrink(0).DrawOver(func(p *ui.Painter, r ui.Rect) {
		// 1. 底线与栏底对齐；有选中标签时扣除它在滚动视口内的部分。
		bounds, clip := selected.Bounds(), viewport.Bounds()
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
func EmptyState(c *ui.Context, title, detail string) ui.Element {
	return EmptyStateWith(c, title, detail, EmptyStateOpt{})
}

// EmptyStateWith 同 EmptyState，可在文字下方带一个主操作按钮。
func EmptyStateWith(c *ui.Context, title, detail string, opt EmptyStateOpt) ui.Element {
	// 1. 标题用次要色，说明用占位色，两者居中。
	t := GetTheme(c)
	return emptyStateArea(c, t).Children(func() {
		t.TextRole(ui.Text(c, title), TextUI).TextColor(t.Colors.Muted).TextAlign(ui.Center)
		if detail != "" {
			t.TextRole(ui.Text(c, detail), TextCaption).TextColor(t.Colors.Placeholder).TextAlign(ui.Center)
		}
		// 2. 主操作在文字下方居中。
		if opt.ActionLabel != "" && PrimaryButton(c, opt.ActionLabel).AlignSelf(ui.Center).Margin(t.Space(2), 0, 0, 0).Clicked() && opt.OnAction != nil {
			opt.OnAction()
		}
	})
}

// emptyStateArea 将提示放在标题与工具栏之间剩余空间的中央。
func emptyStateArea(c *ui.Context, t Theme) ui.Element {
	return ui.Column(c).Grow(1).Center().Gap(t.Space(1)).Padding(t.Space(6))
}

// LoadingStateOpt 设置列表内的进度行或失败后的重试操作。
type LoadingStateOpt struct {
	Inline     bool
	RetryLabel string
	OnRetry    func()
}

// LoadingState 在空区域中央或列表的一行内显示加载进度，失败时以重试替换转圈。
func LoadingState(c *ui.Context, message string, opt LoadingStateOpt) ui.Element {
	t := GetTheme(c)
	content := func(row ui.Element, role TextRole) ui.Element {
		return row.Unselectable().Center().Gap(t.Space(2)).Children(func() {
			if opt.OnRetry == nil {
				Spinner(c, IconSizeDefault)
			}
			label := t.TextRole(ui.Text(c, message).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0), role).TextColor(t.Colors.Muted)
			if opt.OnRetry != nil {
				Tooltip(c, label, message)
				if Link(c, opt.RetryLabel).Shrink(0).Clicked() {
					opt.OnRetry()
				}
			}
		})
	}
	if opt.Inline {
		return content(ui.Row(c).Height(t.Metrics.ControlHeight).Shrink(0), TextCaption)
	}
	return emptyStateArea(c, t).Children(func() { content(ui.Row(c).MaxWidthPercent(100), TextUI) })
}

// copiedFeedbackDuration 是复制成功后按钮显示「已复制」的时长。
const copiedFeedbackDuration = 2 * time.Second

type frameCopiedKey struct{}

// frameHeader 绘制输出或补丁的标题与复制按钮。
func frameHeader(c *ui.Context, frame ui.Element, title, copyLabel string, copyDisabled bool, copy func()) {
	t := GetTheme(c)
	row := ui.Row(c).Unselectable().Height(t.Metrics.HeaderHeight).Shrink(0).Padding(0, t.Space(1), 0, t.Space(2)).Gap(t.Space(1)).AlignItems(ui.Center)
	row.Children(func() {
		t.TextRole(ui.Text(c, title).SingleLine().Shrink(1), TextCodeLabel).TextColor(t.Colors.Muted)
		ui.Spacer(c)
		frameCopyButton(c, frame, copyLabel, copyDisabled, copy)
	})
}

// frameCopyButton 点击后复制正文，在原位显示两秒「已复制」。
func frameCopyButton(c *ui.Context, frame ui.Element, label string, disabled bool, copy func()) ui.Element {
	copiedAt := ui.Local(frame, frameCopiedKey{}, func() time.Time { return time.Time{} })
	icon := IconCopy
	if remaining := copiedFeedbackDuration - c.Now().Sub(*copiedAt); !copiedAt.IsZero() && remaining > 0 {
		icon, label = IconCheck, text(c, "copied")
		c.After(remaining)
	}
	button := IconButton(c, icon, label).Disabled(disabled)
	Tooltip(c, button, label).AttachTo(frame, ui.AnchorTopEnd, ui.AnchorBottomEnd).Margin(0, 0, GetTheme(c).Space(1), 0)
	if button.Clicked() {
		copy()
		*copiedAt = c.Now()
		c.After(copiedFeedbackDuration)
	}
	return button
}

// contentFrame 设置嵌入阅读组件的底色和裁剪范围。
func contentFrame(c *ui.Context, e ui.Element) ui.Element {
	t := GetTheme(c)
	return e.Radius(t.Metrics.RadiusLarge).Clip().Background(t.Colors.CodeBackground).Border(1, t.Colors.BorderVariant)
}

// dividerEdge 表示分隔线紧贴容器的哪一边。
type dividerEdge uint8

const (
	dividerTop dividerEdge = iota
	dividerBottom
	dividerLeft
	dividerRight
)

func paintDivider(p *ui.Painter, r ui.Rect, edge dividerEdge, color ui.Color) {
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
func Divider(c *ui.Context, direction DividerDirection) ui.Element {
	return divider(c, direction, GetTheme(c).Colors.Border)
}

// ContentDivider 在内容区内部画次级分隔线。
func ContentDivider(c *ui.Context, direction DividerDirection) ui.Element {
	return divider(c, direction, GetTheme(c).Colors.BorderVariant)
}

func divider(c *ui.Context, direction DividerDirection, color ui.Color) ui.Element {
	line := ui.Box(c).Shrink(0).AlignSelf(ui.Stretch).Background(color)
	if direction == DividerVertical {
		return line.Width(1)
	}
	return line.Height(1)
}

// WithListSeparators 为等列或等行的内容容器加 1pt 行间线，不在容器首尾补线。
func WithListSeparators(c *ui.Context, e ui.Element) ui.Element {
	return e.Dividers(1, GetTheme(c).Colors.BorderVariant)
}

type popoverRowsKey struct{}
type popoverNavigationKey struct{}

// popoverChoices 记录本帧弹层行的编号和键鼠位置。
type popoverChoices struct {
	count, focused, hovered, highlighted int
}

// popoverNavigation 保留上帧的键鼠位置和高亮来源。
type popoverNavigation struct {
	focused, hovered int
	usePointer       bool
}

// MenuPadding 返回直角菜单从边框外沿到内容的默认距离。
func (t Theme) MenuPadding() float32 { return t.Space(1) }

// StyleMenuPanel 设置菜单面板的同心内缩、圆角、底色与边框，不添加阴影。
func StyleMenuPanel(c *ui.Context, panel ui.Element) ui.Element {
	// 1. 圆角菜单按内外半径差内缩，直角菜单使用默认内缩。
	t := GetTheme(c)
	const borderWidth float32 = 1
	inset := t.MenuPadding()
	if t.Metrics.RadiusLarge > 0 {
		inset = t.Metrics.RadiusLarge - t.Metrics.Radius
	}
	return panel.Column().Gap(0).Padding(max(0, inset-borderWidth)).Margin(t.Space(1), 0, 0, 0).
		Radius(t.Metrics.RadiusLarge).Background(t.Colors.Elevated).Border(borderWidth, t.Colors.Border)
}

// StylePopupPanel 设置菜单浮层的面板样式与主题阴影。
func StylePopupPanel(c *ui.Context, panel ui.Element) ui.Element {
	// 1. 给真实浮层应用菜单面板样式和阴影。
	applyPanelShadow(StyleMenuPanel(c, panel), GetTheme(c).Style.PopupShadow)
	return panel
}

// applyPanelShadow 在面板上绘制主题指定的非透明阴影。
func applyPanelShadow(panel ui.Element, shadow Shadow) {
	// 1. 只追加需要绘制的阴影。
	if shadow.Color.A > 0 {
		panel.Shadow(shadow.X, shadow.Y, shadow.Blur, shadow.Spread, shadow.Color)
	}
}

// MenuSeparator 绘制菜单内的分组线，上下各留 4 点。
func MenuSeparator(c *ui.Context) ui.Element {
	return ContentDivider(c, DividerHorizontal).Margin(GetTheme(c).Space(1), 0)
}

// Popover 创建圆角浮层并复用框架的定位、关闭和焦点处理。
func Popover(c *ui.Context, anchor ui.Element, open *bool, content func()) ui.Element {
	// 1. 仅为现有浮层添加外观。
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		StylePopupPanel(c, panel)
		choices := &popoverChoices{focused: -1, hovered: -1, highlighted: -1}
		rows := ui.Local(c.Root(), popoverRowsKey{}, func() *popoverChoices { return nil })
		previous := *rows
		*rows = choices
		panel.Children(content)
		*rows = previous

		navigation := ui.Local(panel, popoverNavigationKey{}, func() popoverNavigation { return popoverNavigation{focused: -1, hovered: -1} })
		if choices.focused != navigation.focused {
			navigation.usePointer = false
		}
		if choices.hovered != navigation.hovered {
			navigation.usePointer = choices.hovered >= 0
		}
		navigation.focused, navigation.hovered = choices.focused, choices.hovered
		choices.highlighted = choices.focused
		if navigation.usePointer {
			choices.highlighted = choices.hovered
		}
	})
}

// tooltipMaxWidth 是宽窗口里的提示宽度上限。
const tooltipMaxWidth float32 = 288

type tooltipHoverKey struct{}
type tooltipHover struct {
	since   time.Time
	hovered bool
}

// Tooltip 在悬停后显示，说明文字仍交给辅助技术。
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	t := GetTheme(c)
	width, height := c.Size()
	gap := t.Space(1)
	anchor.Description(text)
	hover := ui.Local(anchor, tooltipHoverKey{}, func() tooltipHover { return tooltipHover{} })
	hovered := anchor.Hovered()
	if hovered && !hover.hovered {
		hover.since = c.Now()
	}
	hover.hovered = hovered
	const delay = 600 * time.Millisecond
	remaining := delay - c.Now().Sub(hover.since)
	if hovered && remaining > 0 {
		c.After(remaining)
	}
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		bounds := anchor.Bounds()
		maxHeight := max(0, max(bounds.Y, height-bounds.Y-bounds.H)-2*gap)
		maxWidth := min(tooltipMaxWidth, max(0, width-2*gap))
		tip.Hidden(!hovered || remaining > 0).MaxWidth(maxWidth).MaxHeight(maxHeight).Clip().
			AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(gap, 0, 0, 0).Radius(t.Metrics.RadiusLarge).Padding(gap, t.Space(2)).Background(t.Colors.Elevated).Border(1, t.Colors.Border)
		tip.Children(func() {
			t.TextRole(ui.Text(c, text).MinWidth(0).MaxLines(max(1, int((maxHeight-2*gap-2)/t.Space(4)))).Ellipsis("…"), TextCaption)
		})
	})
}

// Split 并排放置两个可调整宽度的面板，分隔线不占面板宽度。
func Split(c *ui.Context, size *float32, first, second func()) ui.Element {
	view, _ := splitPanels(c, size, SplitRow, false, defaultSplitMinimum, 0, first, second)
	return view
}

// SplitDirection 指定两个面板的排列方向。
type SplitDirection string

const (
	SplitRow    SplitDirection = "row"
	SplitColumn SplitDirection = "column"
)

// SplitPercent 以百分比排列可调整的两块，首块在前或在上，比例范围为 0–100。
func SplitPercent(c *ui.Context, direction SplitDirection, percent *float32, first, second func()) ui.Element {
	// 1. 使用与固定尺寸分屏相同的交界和交互。
	return SplitPercentMin(c, direction, percent, defaultSplitMinimum, first, second)
}

const defaultSplitMinimum float32 = 40

// SplitPercentMin 在两侧各保留 minPane 点；容器不足两倍最小尺寸时平分。
func SplitPercentMin(c *ui.Context, direction SplitDirection, percent *float32, minPane float32, first, second func()) ui.Element {
	view, _ := splitPanels(c, percent, direction, true, minPane, 0, first, second)
	return view
}

// splitPanels 布局两个面板和可拖动分隔柄；gap 为零时柄覆盖接缝。
func splitPanels(c *ui.Context, size *float32, direction SplitDirection, percent bool, minPane, gap float32, first, second func()) (ui.Element, bool) {
	// 1. 首块尺寸受可用宽度或高度约束；窗口变窄不覆盖保存的偏好。
	t := GetTheme(c)
	vertical := direction == SplitColumn
	var view ui.Element
	if vertical {
		view = ui.Column(c)
	} else {
		view = ui.Row(c)
	}
	view.Fill().Gap(gap).AlignItems(ui.Stretch)
	if gap == 0 {
		view.Background(t.Colors.Editor)
	}
	bounds := view.LayoutBounds()
	limit := bounds.W
	if vertical {
		limit = bounds.H
	}
	limit = max(0, limit-gap)
	fit := func(value, limit float32) float32 {
		if limit <= 0 {
			return max(value, 0)
		}
		least := min(minPane, limit/2)
		return min(max(value, least), limit-least)
	}
	paneSize := func(length float32) float32 {
		value := *size
		if percent {
			value = value * length / 100
		}
		return fit(value, length)
	}
	shown, changed := paneSize(limit), false
	rtl := !vertical && c.Direction() == ui.RightToLeft
	view.Children(func() {
		// 2. 可聚焦的拖动区留在两个面板的键盘顺序之间。
		pane := ui.Box(c).Shrink(0)
		if gap == 0 {
			pane.Clip()
		}
		if vertical {
			pane.Height(shown).MinHeight(0)
		} else {
			pane.Width(shown).MinWidth(0)
		}
		pane.Children(first)
		grip := t.Space(3)
		if gap > 0 {
			grip = gap
		}
		handle := ui.Box(c).Absolute().Focusable().Role(ui.RoleSplitter).Label(text(c, "splitter")).FocusRing(false)
		if vertical {
			handle.Left(0).Right(0).Top(shown + (gap-grip)/2).Height(grip).Cursor(ui.CursorResizeNS)
		} else {
			handle.Top(0).Bottom(0).Start(shown + (gap-grip)/2).Width(grip).Cursor(ui.CursorResizeEW)
		}
		step := t.Space(2)
		handle.Range(float64(min(minPane, limit/2)), float64(max(limit-minPane, limit/2)), float64(shown)).Step(float64(step))
		dx, dy, held := handle.Dragged()
		delta, back, forth := dx, ui.KeyLeft, ui.KeyRight
		if vertical {
			delta, back, forth = dy, ui.KeyUp, ui.KeyDown
		} else if rtl {
			delta, back, forth = -dx, ui.KeyRight, ui.KeyLeft
		}
		if handle.Shortcut(0, back) {
			delta -= step
		}
		if handle.Shortcut(0, forth) {
			delta += step
		}
		if delta != 0 {
			value := fit(shown+delta, limit)
			if percent && limit > 0 {
				value = value * 100 / limit
			}
			if value != *size {
				*size, changed = value, true
				c.AnimationFrame()
			}
		}
		// 3. 面板画完后在接缝画线，按下、悬停和键盘焦点沿用调整提示。
		view.DrawOver(func(p *ui.Painter, r ui.Rect) {
			length := r.W
			if vertical {
				length = r.H
			}
			length = max(0, length-gap)
			if length != limit && shown != paneSize(length) {
				p.AnimationFrame()
			}
			engaged := held || handle.Hovered() || handle.FocusVisible()
			if gap > 0 {
				if engaged {
					// 4. 在透明槽的中心画短拖动条。
					const thickness, gripLength = 2, 32
					position := shown + gap/2
					if vertical {
						length := min(gripLength, r.W)
						p.Fill(ui.Rect{X: r.X + (r.W-length)/2, Y: r.Y + position - thickness/2, W: length, H: thickness}, t.Colors.BorderFocused, thickness/2)
					} else {
						if rtl {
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
				if rtl {
					r.X += r.W - shown
				} else {
					r.X += shown
				}
				paintDivider(p, r, dividerLeft, color)
			}
		})
		tail := ui.Box(c).Grow(1).Shrink(1).MinWidth(0).MinHeight(0)
		if gap == 0 {
			tail.Clip()
		}
		if vertical {
			tail.Height(0)
		} else {
			tail.Width(0)
		}
		tail.Children(second)
	})
	return view, changed
}

// List 创建紧凑虚拟列表，行位置和稳定 Key 由调用方的 ListState 管理。
func List(c *ui.Context, state *ui.ListState, count int, row func(int)) ui.Element {
	// 1. 长列表沿用框架的可见行构建与滚动锚点。
	return ui.List(c, state, count, row).Gap(0).Padding(0).Radius(0).Background(GetTheme(c).Colors.Editor)
}

// Tree 显示紧凑虚拟树，沿用框架的稳定键、展开与方向键导航。
func Tree[K comparable](c *ui.Context, state *ui.OutlineState[K], roots []K, children func(K) []K, row func(K)) ui.Element {
	// 1. 只增加通用工作台外观，不复制树和滚动状态。
	t := GetTheme(c)
	return ui.Outline(c, state, roots, children, row).Gap(0).Radius(0).Background(t.Colors.Editor).TextColor(t.Colors.Text)
}
