package kit

import (
	"github.com/egoist/mygo/ui"
)

// paintTab 绘制标签的选中、按下和悬停底色。
func paintTab(p *ui.Painter, r ui.Rect, t *Theme, selected bool, state controlState) {
	// 1. 选中页使用正文底色，未选页叠加交互底色。
	if selected {
		p.Fill(r, t.Colors.TabActive, 0)
		return
	}
	p.Fill(r, t.Colors.TabInactive, 0)
	switch {
	case state.Pressed:
		p.Fill(r, t.Colors.ActiveOverlay, 0)
	case state.Hovered:
		p.Fill(r, t.Colors.HoverOverlay, 0)
	}
}

// tabsSelectionKey 标识页签条上一帧的选中序号。
type tabsSelectionKey struct{}

// Tabs 绘制连续页签条，方向键导航由 MyGo TabsBase 提供。
// 焦点环由页签自己在边界内绘制（见 paintFocusRing），只在键盘聚焦时显示，并始终跟随选中的页签。
func Tabs(c *ui.Context, selected *int, labels []string) ui.Element {
	// 1. 选中项两侧用竖线分隔，取正文底色并断开底线，与下方内容连成一片。
	t := GetTheme(c)
	parts := ui.TabsBase(c, selected, len(labels))
	parts.List.Gap(0).Background(t.Colors.TabBar)
	tabs := make([]ui.Element, len(labels))
	parts.List.Children(func() {
		for i, label := range labels {
			tab := parts.Tab(i).Height(t.Metrics.TabBarHeight).Padding(0, t.Space(1)).Radius(0).AlignItems(ui.Center).Label(label).FocusRing(false)
			tabs[i] = tab
			active := i == *selected
			if active {
				tab.TextColor(t.Colors.Text)
			} else {
				tab.TextColor(t.Colors.Muted)
			}
			tab.Draw(func(p *ui.Painter, r ui.Rect) {
				paintTab(p, r, &t, active, controlState{Pressed: tab.Pressed(), Hovered: tab.Hovered()})
			})
			tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if tab.FocusVisible() {
					paintFocusRing(p, r, &t, 0)
				}
			})
			tab.Children(func() { t.TextRole(ui.Text(c, label).SingleLine(), TextUI) })
		}
		ui.Spacer(c)
	})
	drawTabStripLines(c, parts.List, parts.List, ui.Element{}, tabs, *selected, t.Colors.Border, c.Direction() == ui.RightToLeft)
	// 2. 选中项被点击、方向键以外的方式改变时，停在旧页签上的焦点跟到选中的页签，环不会留在原处。
	previous := ui.Local(parts.List, tabsSelectionKey{}, func() int { return *selected })
	if *previous != *selected && *selected < len(tabs) {
		for i, tab := range tabs {
			if i != *selected && tab.Focused() {
				tabs[*selected].Focus()
				break
			}
		}
	}
	*previous = *selected
	return parts.List
}

// tabStripScrollKey 标识标签条保存的滚动位置。
type tabStripScrollKey struct{}

// TabStrip 绘制可横向滚动的标签条；竖直滚轮也能移动标签。tabs 返回本帧顺序排列的标签及选中序号。
func TabStrip(c *ui.Context, tabs func() ([]ui.Element, int), actions func()) (tail ui.Element) {
	// 1. 滚动位置由元素保存，高度取主题的标签栏档位。
	t := GetTheme(c)
	bar := ui.Row(c).Gap(0).AlignItems(ui.Center).Background(t.Colors.TabBar)
	var strip, actionGroup ui.Element
	var elements []ui.Element
	var selected int
	bar.Children(func() {
		strip = ui.ScrollHorizontal(c).Height(t.Metrics.TabBarHeight).Shrink(1).MinWidth(0).Gap(0).Background(t.Colors.TabBar)
		scroll := ui.Local(strip, tabStripScrollKey{}, func() ui.ScrollState { return ui.ScrollState{} })
		strip.TrackScroll(scroll)
		// 2. 鼠标滚轮只有竖直增量，换成横向移动；触控板的横向增量交给容器，到头后继续向外传递。
		strip.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputScroll || ev.DY == 0 || ev.DX != 0 {
				return false
			}
			next := min(max(scroll.X+ev.DY, 0), scroll.MaxX)
			if next == scroll.X {
				return false
			}
			scroll.X = next
			return true
		})
		strip.Children(func() { elements, selected = tabs() })
		// 3. 末端空白是追加落点，操作区固定在滚动区域之外。
		tail = ui.Box(c).Grow(1).MinWidth(t.Space(3)).Height(t.Metrics.TabBarHeight)
		if actions != nil {
			actionGroup = ui.Row(c).Height(t.Metrics.TabBarHeight).Shrink(0).Padding(0, t.Metrics.TabActionInset).Gap(t.Space(1)).AlignItems(ui.Center).Children(IconButtonGroup(c, IconButtonTabAction, actions))
		}
	})
	drawTabStripLines(c, bar, strip, actionGroup, elements, selected, t.Colors.Border, c.Direction() == ui.RightToLeft)
	return tail
}

// drawTabStripLines 在选中项的可见区间断开底线，画出栏内真实的标签边缘及操作区接缝。
func drawTabStripLines(c *ui.Context, bar, viewport, actions ui.Element, tabs []ui.Element, selected int, color ui.Color, rtl bool) {
	var active ui.Element
	if selected >= 0 && selected < len(tabs) {
		active = tabs[selected]
	}
	stylePanelTopBar(c, bar, viewport, active, func(p *ui.Painter, r ui.Rect) {
		// 1. 只在横向视口内画出真实的标签边缘。
		offset := r.X - bar.Bounds().X
		clip := viewport.Bounds()
		lo, hi := clip.X+offset, clip.X+clip.W+offset
		// 2. 选中项之前的接缝落在下一项前沿，其余落在上一项后沿；每处只画一次。
		actionEdge := actions.Bounds().X + offset
		if rtl {
			actionEdge += actions.Bounds().W
		}
		if actions.Valid() {
			paintDivider(p, ui.Rect{X: actionEdge, Y: r.Y, H: r.H}, dividerLeft, color)
		}
		for i := 1; i <= len(tabs); i++ {
			leading := i <= selected && i < len(tabs)
			index := i - 1
			if leading {
				index = i
			}
			tab := tabs[index]
			if index == selected && tab.FocusVisible() {
				continue
			}
			b := tab.Bounds()
			left := leading != rtl
			x := b.X + offset
			if !left {
				x += b.W
			}
			if x <= r.X || x >= r.X+r.W || x < lo || x > hi || left && x == hi || !left && x == lo || actions.Valid() && x == actionEdge {
				continue
			}
			edge := dividerLeft
			if !left {
				edge = dividerRight
			}
			paintDivider(p, ui.Rect{X: x, Y: r.Y, H: r.H}, edge, color)
		}
	})
}

// tabSelectedKey 标识标签上一帧是否处于选中状态。
type tabSelectedKey struct{}

// TabOpt 指定标签的图标、标题和状态。
type TabOpt struct {
	Icon        *ui.SVG
	Title       string
	TitleSuffix string // 紧接标题的次要文字。
	Selected    bool
	// CloseLabel 是关闭按钮的可访问名称；为空则不创建关闭按钮。
	CloseLabel string
	// DirtyLabel 非空时，在关闭按钮的位置显示未保存标记并向辅助技术说明状态。
	DirtyLabel string
}

// tabMaxWidth 是标签标题的最大宽度，超出用省略号截断。
const tabMaxWidth float32 = 192
const dirtyDotSize float32 = 6

// Tab 绘制 Zed 风格的标签，返回整行命中元素，以及本帧是否点了标题或关闭按钮。
// 选中时用正文底色，关闭按钮在悬停或选中时出现。
func Tab(c *ui.Context, opt TabOpt) (element ui.Element, clicked, closed bool) {
	// 1. 标签按选中状态画底色；新选中的标签（包括刚打开的）滚进所在的标签条。
	t := GetTheme(c)
	// 两侧各留 1pt 栏线空间和 4pt 内边距；前槽 12pt、后槽 14pt，即使没有按钮也保留。
	inset := 1 + t.Space(1)
	row := ui.Row(c).Height(t.Metrics.TabBarHeight).Shrink(0).Padding(0, inset).Gap(t.Space(1)).AlignItems(ui.Center)
	var label ui.Element
	hovered := row.Hovered()
	wasSelected := ui.Local(row, tabSelectedKey{}, func() bool { return false })
	if opt.Selected && !*wasSelected {
		row.ScrollIntoView()
	}
	*wasSelected = opt.Selected
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		paintTab(p, r, &t, opt.Selected, controlState{Hovered: row.Hovered(), Pressed: label.Pressed()})
	})
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if label.FocusVisible() {
			paintFocusRing(p, r, &t, 0)
		}
	})
	// 2. 图标和标题是一个按钮，关闭按钮是它旁边的独立按钮。
	row.Children(func() {
		color := t.Colors.Muted
		if opt.Selected {
			color = t.Colors.Text
		}
		label = ui.ButtonBase(c).Height(t.Metrics.TabBarHeight).PaddingStart(t.Space(3) + t.Space(1)).Gap(t.Space(1)).AlignItems(ui.Center).Radius(0).Label(opt.Title + opt.TitleSuffix).TextColor(color).FocusRing(false)
		label.Description(opt.DirtyLabel)
		label.Children(func() {
			if opt.Icon != nil {
				ui.Icon(c, opt.Icon).Size(IconSizeDefault, IconSizeDefault).Shrink(0).TextColor(color)
			}
			t.TextRole(TextWithMutedSuffix(c, opt.Title, opt.TitleSuffix), TextUI).TextColor(color).SingleLine().Ellipsis("…").MaxWidth(tabMaxWidth)
		})
		clicked = label.Clicked()
		ui.Box(c).Size(IconSizeDefault, t.Metrics.TabCloseSize).Shrink(0).Center().Children(func() {
			if opt.CloseLabel == "" {
				return
			}
			closeButton := IconButtonWith(c, IconX, opt.CloseLabel, IconButtonOpt{Size: iconButtonTabClose, Tooltip: opt.CloseLabel}).Absolute().Top(0).Left((IconSizeDefault - t.Metrics.TabCloseSize) / 2)
			if opt.DirtyLabel != "" && !hovered && !closeButton.FocusVisible() {
				closeButton.Opacity(0)
				StatusDot(c, t.Colors.Accent).Size(dirtyDotSize, dirtyDotSize).PassThrough()
			} else if !opt.Selected && !hovered && !closeButton.FocusVisible() {
				closeButton.Opacity(0)
			}
			closed = closeButton.Clicked()
		})
	})
	return row, clicked, closed
}
