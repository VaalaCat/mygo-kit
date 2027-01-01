package kit

import (
	"cmp"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// paintTab 绘制标签的选中、按下和悬停底色。
func paintTab(p *ui.Painter, r ui.Rect, t *Theme, selected bool, state controlState) {
	// 1. 绘制选中标记；未选标签只在交互时改变底色。
	background, radius := tabVisualRect(r, t)
	switch t.Style.TabStyle {
	case TabStyleUnderline:
		if selected {
			const underlineHeight float32 = 2
			p.Fill(ui.Rect{X: r.X + t.Space(1), Y: min(background.Y+background.H, r.Y+r.H-1) - underlineHeight, W: max(0, r.W-2*t.Space(1)), H: underlineHeight}, t.Colors.Accent, 0)
			return
		}
	case TabStylePill:
		if selected {
			p.Fill(background, t.Colors.TabActive, radius)
			p.Border(background, t.Colors.Accent, 1, radius)
			return
		}
	default:
		if selected {
			p.Fill(r, t.Colors.TabActive, 0)
			return
		}
		p.Fill(r, t.Colors.TabInactive, 0)
	}
	switch {
	case state.Pressed:
		p.Fill(background, t.Colors.ActiveOverlay, radius)
	case state.Hovered:
		p.Fill(background, t.Colors.HoverOverlay, radius)
	}
}

// tabVisualRect 返回标签底色和焦点轮廓所用的矩形及半径。
func tabVisualRect(r ui.Rect, t *Theme) (ui.Rect, float32) {
	// 1. 胶囊在点击区内留白；外焦点在轨道内有两点绘制空间。
	var inset, radius, track float32
	switch t.Style.TabStyle {
	case TabStylePill:
		inset, radius = t.Space(1), t.Metrics.Radius
	case TabStyleUnderline:
		if t.Style.FocusOutside {
			inset, track = outsideFocusWidth, 1
		}
	}
	return ui.Rect{X: r.X + inset, Y: r.Y + inset, W: max(0, r.W-2*inset), H: max(0, r.H-2*inset-track)}, radius
}

// Tabs 绘制连续页签条，方向键导航由 MyGo TabsBase 提供。
func Tabs(selected *ui.Signal[int], labels []string) ui.Element {
	// 1. 按主题绘制标签及轨道。
	t := GetTheme()
	parts := ui.TabsBase(selected)
	parts.List.Style(s.Gap(0), s.Background(t.Colors.TabBar))
	inset := t.Space(1)
	if t.Style.TabStyle == TabStylePill {
		inset += t.ControlInset()
	}
	tabs := make([]ui.Element, len(labels))
	parts.List.Children(func() {
		for i, label := range labels {
			tab := parts.Tab().Style(s.Height(t.Metrics.TabBarHeight), s.Padding(0, inset), s.Radius(0), s.Align(s.Center)).Label(label).FocusRing(false)
			tabs[i] = tab
			tab.Style(s.TextColor(func() s.Color {
				if selected.Get() == i {
					return t.Colors.Text
				}
				return t.Colors.TextSecondary
			}))
			tab.Draw(func(p *ui.Painter, r ui.Rect) {
				paintTab(p, r, &t, selected.Peek() == i, controlState{Pressed: p.Pressed(), Hovered: p.Hovered()})
			})
			tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if tab.FocusVisible() && !p.Disabled() {
					outline, radius := tabVisualRect(r, &t)
					paintFocusRing(p, outline, &t, radius)
				}
			})
			tab.Children(func() { t.TextRole(ui.Text(label).Style(s.SingleLine(true)), TextUI) })
		}
		ui.Spacer()
	})
	drawTabStripLines(&t, parts.List, parts.List, ui.Element{}, func() ([]ui.Element, int) { return tabs, selected.Peek() })
	// 2. 外部切换标签时，焦点跟随原来已聚焦的标签。
	ui.Watch(selected.Get, func(index, _ int) {
		parts.List.Repaint()
		if index < 0 || index >= len(tabs) {
			return
		}
		for i, tab := range tabs {
			if i != index && tab.Focused() {
				tabs[index].Focus()
				break
			}
		}
	})
	return parts.List
}

// TabStripOpt 指定标签所属的面板、内容表面和两组操作。
type TabStripOpt struct {
	// Pane 是由标签栏绘制浮卡轮廓的面板；留空时由容器绘制外框。
	Pane    ui.Element
	Surface s.Color
	NewTab  func()
	Actions func()
}

// TabStrip 绘制可横向滚动的标签条；竖直滚轮也能移动标签。tabs 返回按顺序排列的标签及选中序号。
func TabStrip(tabs func() ([]ui.Element, int), opt TabStripOpt) (tail ui.Element) {
	// 标签切换和溢出菜单使用瞬切档。
	if opt.Pane.Valid() && GetTheme().Touch {
		return ui.Element{}
	}
	// 1. 滚动位置由元素保存，高度取主题的标签栏档位。
	c := ui.Current()
	t := GetTheme()
	island := t.Style.WorkspaceStyle == WorkspaceStyleIsland
	track := t.Colors.TabBar
	if island {
		track = s.Transparent
	}
	bar := ui.Row().Style(s.Gap(0), s.Align(s.Center), s.Background(track))
	if island {
		bar.Style(s.Padding(t.Space(1), 0, 0, 0), s.Shrink(0))
		if opt.Actions != nil {
			bar.Style(s.PaddingEnd(t.Metrics.TabActionInset))
		}
	}
	var strip, actionGroup ui.Element
	var elements []ui.Element
	var selected int
	bar.Children(func() {
		strip = ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(t.Metrics.TabBarHeight), s.Shrink(1), s.MinWidth(0), s.Gap(0), s.Background(track)).Scrollbars(false)
		if island {
			strip.Style(s.Gap(t.Space(1)))
		}
		scroll := ui.NewScrollState()
		strip.TrackScroll(scroll)
		// 2. 鼠标滚轮只有竖直增量，换成横向移动；触控板的横向增量交给容器，到头后继续向外传递。
		strip.OnScroll(func(ev ui.ScrollEvent) bool {
			if ev.DY == 0 || ev.DX != 0 {
				return false
			}
			next := min(max(scroll.X()+ev.DY, 0), scroll.MaxX())
			if next == scroll.X() {
				return false
			}
			scroll.ScrollTo(next, 0)
			return true
		})
		strip.Children(func() {
			ui.Dynamic(func() {
				elements, selected = tabs()
				bar.Repaint()
				if island {
					opt.Pane.Repaint()
				}
				if selected < 0 || selected >= len(elements) {
					return
				}
				active := elements[selected]
				if island {
					active.Style(s.Dynamic(func() s.Attr {
						available := tail.Size().Get().Width
						if opt.Actions != nil {
							available = max(0, available-t.Space(3))
						}
						width := strip.Size().Get().Width + available
						if width <= 0 {
							return s.Of()
						}
						return s.MaxWidth(width)
					}))
				}
				// 3. 只在选中项、前置标签或视口尺寸改变时滚入，不跟随手动滚动。
				ui.Effect(func() {
					strip.Size().Get()
					for _, tab := range elements[:selected+1] {
						tab.Size().Get()
					}
					active.ScrollIntoView(ui.ScrollIntoViewOptions{})
				})
			})
		})
		ui.Effect(func() {
			scroll.X()
			scroll.MaxX()
			strip.Repaint()
			bar.Repaint()
			if island {
				opt.Pane.Repaint()
			}
		})
		if island {
			strip.DrawOver(func(p *ui.Painter, r ui.Rect) {
				rtl := c.Direction() == ui.RightToLeft
				if selected < 0 || selected >= len(elements) {
					return
				}
				tab := elements[selected].Bounds()
				clip := strip.Bounds()
				inside := tab.X >= clip.X && tab.X+tab.W <= clip.X+clip.W
				// 1. 仅在溢出侧覆盖轨道底色，避开完整选中项及其圆弧。
				left, right := scroll.X(), scroll.MaxX()-scroll.X()
				if rtl {
					left, right = right, left
				}
				fade := min(t.Space(5), r.W/2)
				for _, edge := range []struct{ hidden, x, angle float32 }{{left, r.X, 90}, {right, r.X + r.W - fade, 270}} {
					if edge.hidden <= 0 || fade <= 0 {
						continue
					}
					start := tab.X - clip.X + r.X
					if inside && start-t.Metrics.Radius < edge.x+fade && start+tab.W+t.Metrics.Radius > edge.x {
						continue
					}
					bg := t.Colors.Window
					p.FillGradient(ui.Rect{X: edge.x, Y: r.Y + t.Space(1), W: fade, H: r.H - 2*t.Space(1)}, ui.LinearGradient{From: bg.Alpha(min(1, edge.hidden/fade)), To: bg.Alpha(0), Angle: edge.angle, Start: 0.05, End: 1}, 0)
				}
			})
		}
		// 3. 浮卡新增按钮紧随视口，普通工作台的按钮集中在末端。
		if island && opt.NewTab != nil {
			ui.Row().Style(s.NoShrink(true), s.PaddingStart(t.Space(2))).Children(opt.NewTab)
		}
		buildActions := func() {
			actionGroup = ui.Row().Style(s.Height(t.Metrics.TabBarHeight), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center))
			if !island {
				actionGroup.Style(s.Padding(0, t.Metrics.TabActionInset))
			}
			actionGroup.Children(func() {
				if !island && opt.NewTab != nil {
					opt.NewTab()
				}
				if opt.Actions != nil {
					opt.Actions()
				}
			})
		}
		if !island && (opt.NewTab != nil || opt.Actions != nil) {
			// 操作区也是末尾拖放区；拥挤时无需单独保留空白落点。
			tail = ui.Row().Style(s.Grow(1), s.NoShrink(true), s.Height(t.Metrics.TabBarHeight), s.Justify(s.End)).Children(buildActions)
		} else {
			tail = ui.Box().Style(s.Grow(1), s.MinWidth(t.Space(3)), s.Height(t.Metrics.TabBarHeight))
			if island && opt.Actions == nil {
				tail.Style(s.MinWidth(0))
			}
			if opt.Actions != nil {
				buildActions()
			}
		}
	})
	// 4. 浮卡由标签组画轮廓，普通工作台由标签栏画分隔线。
	if island && opt.Pane.Valid() {
		styleTabIsland(opt.Pane, strip, func() ui.Element {
			if selected >= 0 && selected < len(elements) {
				return elements[selected]
			}
			return ui.Element{}
		}, opt.Surface, t)
	} else if !island {
		drawTabStripLines(&t, bar, strip, actionGroup, func() ([]ui.Element, int) { return elements, selected })
	}
	return tail
}

// styleTabIsland 将视口内的选中标签和内容卡片画成一个轮廓。
func styleTabIsland(pane, viewport ui.Element, selected func() ui.Element, surface s.Color, t Theme) {
	// 1. 以面板为原点，将可见标签的左右边接入卡片上沿。
	pane.Style(s.Background(t.Colors.Window))
	path := func(r ui.Rect) (ui.Path, ui.Rect, ui.Rect) {
		var outline ui.Path
		left, right, bottom := r.X+0.5, r.X+r.W-0.5, r.Y+r.H-0.5
		clip := viewport.Bounds()
		dx := r.X - pane.Bounds().X
		top := r.Y + t.Space(1) + 0.5
		seam := top + t.Metrics.TabBarHeight
		corner := max(0, min(t.Metrics.RadiusLarge, (right-left)/2, (bottom-seam)/2))
		const tangent = 0.55228475 // 四分之一圆的三次贝塞尔控制柄与半径之比。
		arm := corner * tangent
		var x, end float32
		if active := selected(); active.Valid() {
			tab := active.Bounds()
			if tab.X >= clip.X && tab.X+tab.W <= clip.X+clip.W {
				x = tab.X + dx + 0.5
				end = tab.X + tab.W + dx - 0.5
			}
		}
		radius := t.Metrics.Radius
		visible := end-x >= 2*radius
		flushLeft, flushRight := visible && x <= left, visible && end >= right
		if flushLeft {
			outline.MoveTo(left, top+radius)
		} else {
			bend := corner
			if visible {
				bend = min(bend, (x-left)/2)
			}
			control := bend * tangent
			outline.MoveTo(left, seam+bend).CubeTo(left, seam+bend-control, left+bend-control, seam, left+bend, seam)
			if visible {
				foot := min(radius, x-left-bend)
				handle := foot * tangent
				outline.LineTo(x-foot, seam).CubeTo(x-foot+handle, seam, x, seam-foot+handle, x, seam-foot).LineTo(x, top+radius)
			}
		}
		if visible {
			handle := radius * tangent
			outline.CubeTo(x, top+radius-handle, x+radius-handle, top, x+radius, top).
				LineTo(end-radius, top).CubeTo(end-radius+handle, top, end, top+radius-handle, end, top+radius)
		}
		// 2. 靠边的标签直接延续卡片侧边，其余标签从反弧回到上沿。
		if !flushRight {
			bend := corner
			if visible {
				bend = min(bend, (right-end)/2)
				foot := min(radius, right-end-bend)
				handle := foot * tangent
				outline.LineTo(end, seam-foot).CubeTo(end, seam-foot+handle, end+foot-handle, seam, end+foot, seam)
			}
			control := bend * tangent
			outline.LineTo(right-bend, seam).CubeTo(right-bend+control, seam, right, seam+bend-control, right, seam+bend)
		}
		outline.LineTo(right, bottom-corner).CubeTo(right, bottom-corner+arm, right-corner+arm, bottom, right-corner, bottom).
			LineTo(left+corner, bottom).CubeTo(left+corner-arm, bottom, left, bottom-corner+arm, left, bottom-corner).Close()
		card := ui.Rect{X: r.X, Y: seam - 0.5, W: r.W, H: max(0, bottom-seam+1)}
		var tab ui.Rect
		if visible {
			tab = ui.Rect{X: x - 0.5, Y: top - 0.5, W: end - x + 1, H: t.Metrics.TabBarHeight}
		}
		return outline, card, tab
	}
	// 3. 用两个圆角矩形投影，联合底色覆盖交界，最后沿外轮廓描边。
	pane.Draw(func(p *ui.Painter, r ui.Rect) {
		outline, card, tab := path(r)
		sh := t.Style.IslandShadow
		p.Shadow(card, t.Metrics.RadiusLarge, sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
		if tab.W > 0 {
			p.Shadow(tab, t.Metrics.Radius, sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
		}
		p.FillPath(&outline, surface)
	})
	pane.DrawOver(func(p *ui.Painter, r ui.Rect) {
		outline, _, _ := path(r)
		p.StrokePath(&outline, 1, t.Colors.BorderVariant)
	})
}

// drawTabStripLines 在选中项的可见区间断开底线，画出栏内真实的标签边缘及操作区接缝。
func drawTabStripLines(t *Theme, bar, viewport, actions ui.Element, items func() ([]ui.Element, int)) {
	// 1. 下划线和胶囊只画连续底线。
	c := ui.Current()
	if t.Style.TabStyle == TabStyleUnderline || t.Style.TabStyle == TabStylePill {
		stylePanelTopBar(bar, ui.Element{}, nil, nil)
		return
	}
	// 2. 连通样式在轨道上保留选中页开口和各标签接缝。
	color := t.Colors.Border
	stylePanelTopBar(bar, viewport, func() ui.Element {
		tabs, selected := items()
		if selected >= 0 && selected < len(tabs) {
			return tabs[selected]
		}
		return ui.Element{}
	}, func(p *ui.Painter, r ui.Rect) {
		rtl := c.Direction() == ui.RightToLeft
		tabs, selected := items()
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

// TabOpt 指定标签的图标、标题和状态。
type TabOpt struct {
	Icon        *ui.SVG
	Title       string
	TitleSuffix string // 紧接标题的次要文字。
	TitleFont   string // 为空时沿用界面字体。
	Selected    bool
	OnClick     func()
	OnClose     func()
	// CloseLabel 是关闭按钮的可访问名称；为空则不创建关闭按钮。
	CloseLabel string
	// DirtyLabel 非空时，在关闭按钮的位置显示未保存标记并向辅助技术说明状态。
	DirtyLabel string
	// OnDoubleClick 处理标题双击；编辑期间由 TitleEditor 替换标题按钮。
	OnDoubleClick func()
	TitleEditor   func()
}

// tabMaxWidth 是标签标题的最大宽度，超出用省略号截断。
const tabMaxWidth float32 = 192
const dirtyDotSize float32 = 6

// Tab 绘制标签，标题和关闭按钮分别触发 OnClick 和 OnClose。
func Tab(opt TabOpt) ui.Element {
	// 1. 按主题设置标签留白、选中底色和焦点环。
	t := GetTheme()
	// 普通标签在两侧留出栏线和内边距，浮卡只为可关闭标签留槽。
	island := t.Style.WorkspaceStyle == WorkspaceStyleIsland
	inset := 1 + t.Space(1)
	row := ui.Row().Style(s.Height(t.Metrics.TabBarHeight), s.NoShrink(true), s.Padding(0, inset), s.Gap(t.Space(1)), s.Align(s.Center))
	iconSize := t.RowIcons().Leading
	slotWidth, start, gap := t.Metrics.TabCloseSlot, t.Space(4), t.Space(2)
	if island {
		slotWidth, start = t.Metrics.TabCloseSize, t.Space(3)
		right := t.Space(2)
		if opt.CloseLabel == "" {
			right = t.Space(3)
		}
		row.Style(s.Padding(0, right, 0, 0))
	}
	var label ui.Element
	hovered, pressed := ui.NewSignal(false), ui.NewSignal(false)
	row.OnHover(hovered.Set)

	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if island {
			if opt.TitleEditor == nil && !opt.Selected && (p.Hovered() || pressed.Peek()) {
				fill := t.Colors.HoverOverlay
				if pressed.Peek() {
					fill = t.Colors.ActiveOverlay
				}
				r.Y += t.Space(1)
				r.H -= 2 * t.Space(1)
				p.Fill(r, fill, t.Metrics.Radius)
			}
			return
		}
		paintTab(p, r, &t, opt.Selected, controlState{Hovered: p.Hovered(), Pressed: pressed.Peek()})
	})
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if opt.TitleEditor == nil && label.FocusVisible() && !p.Disabled() {
			outline, radius := tabVisualRect(r, &t)
			if island {
				outline = ui.Rect{X: r.X + t.Space(1), Y: r.Y + t.Space(1), W: r.W - 2*t.Space(1), H: r.H - 2*t.Space(1)}
				radius = t.Metrics.Radius
			}
			paintFocusRing(p, outline, &t, radius)
		}
	})
	// 2. 图标和标题是一个按钮，关闭按钮是它旁边的独立按钮。
	row.Children(func() {
		color := t.Colors.TextSecondary
		if opt.Selected {
			color = t.Colors.Text
		}
		// 3. 编辑时用原标题排版确定宽度，输入框覆盖文字和关闭按钮区域。
		if opt.TitleEditor != nil {
			label = ui.Row()
		} else {
			label = ui.ButtonBase().Label(opt.Title + opt.TitleSuffix).FocusRing(false)
		}
		label.Style(s.Height(t.Metrics.TabBarHeight), s.PaddingStart(start), s.Gap(gap), s.Align(s.Center), s.Radius(0), s.TextColor(color))
		if island {
			label.Style(s.Shrink(1), s.MinWidth(0))
		}
		label.Description(opt.DirtyLabel)
		label.Children(func() {
			if opt.Icon != nil {
				ui.Icon(opt.Icon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true), s.TextColor(color))
			}
			font := cmp.Or(opt.TitleFont, t.Typography.Font)
			text := t.TextRole(TextWithMutedSuffix(opt.Title, opt.TitleSuffix), TextUI).Style(s.Font(font), s.TextColor(color), s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(tabMaxWidth))
			if opt.TitleEditor != nil {
				text.Style(s.Opacity(0)).AccessHidden(true)
				return
			}
			if island {
				text.Style(s.Shrink(1), s.MinWidth(0))
				cut := text.Truncated()
				TooltipWith(label, TooltipOpt{
					Text:       opt.Title + opt.TitleSuffix,
					Suppressed: func() bool { return !cut.Get() },
				})
			}
		})
		if opt.TitleEditor != nil {
			if !island || opt.CloseLabel != "" {
				ui.Box().Style(s.Width(slotWidth), s.NoShrink(true))
			}
			left := start
			if !island {
				left += inset
			}
			if opt.Icon != nil {
				left += iconSize + gap
			}
			ui.Row().Style(s.Position(s.Absolute), s.InsetStart(left), s.InsetEnd(t.Space(2)), s.Top(0), s.Bottom(0), s.Align(s.Center)).Children(opt.TitleEditor)
			return
		}
		label.OnPress(pressed.Set)
		ui.Effect(func() { pressed.Get(); label.FocusVisible(); row.Repaint() })
		if opt.OnClick != nil {
			label.OnClick(opt.OnClick)
		}
		if opt.OnDoubleClick != nil {
			label.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
					opt.OnDoubleClick()
				}
			})
		}
		if island && opt.CloseLabel == "" {
			return
		}
		ui.Box().Style(s.Width(slotWidth), s.Height(t.Metrics.TabCloseSize), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if opt.CloseLabel == "" {
				return
			}
			closeButton := IconButtonWith(IconX, opt.CloseLabel, IconButtonOpt{Size: iconButtonTabClose, Tooltip: opt.CloseLabel}).Style(s.Position(s.Absolute), s.Top(0), s.Left((slotWidth-t.Metrics.TabCloseSize)/2))
			if opt.OnClose != nil {
				closeButton.OnClick(opt.OnClose)
			}
			hidden := func() bool {
				return (opt.DirtyLabel != "" || !opt.Selected) && !hovered.Get() && !closeButton.FocusVisible()
			}
			closeButton.Style(s.Opacity(func() float32 {
				if hidden() {
					return 0
				}
				return 1
			}))
			if opt.DirtyLabel != "" {
				ui.Show(hidden, func() {
					StatusDot(t.Colors.Accent).Style(s.Width(dirtyDotSize), s.Height(dirtyDotSize)).PassThrough(true)
				})
			}
		})
	})
	return row
}

// PaneToolbarVisible 页面工具栏是否仍需独立显示？
func PaneToolbarVisible(inNavigation bool) bool { return !inNavigation || !GetTheme().Touch }
