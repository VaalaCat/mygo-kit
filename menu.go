package kit

import (
	"math"
	"strings"

	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// menuMinWidth 是菜单面板的最小宽度。
const (
	menuMinWidth    = 160
	menuSliderWidth = 240
	menuTouchMin    = 200
	menuTouchMax    = 280
	menuInset       = 6
	menuRadius      = 16
)

// MenuItem 是菜单的一个条目；Separator 为真时只画一条分隔线，其余字段忽略。
type MenuItem struct {
	Slider      *MenuSlider          // 非空时绘制滑条，Title 用于无障碍名称。
	IconActions []IconAction         // 弹出菜单中的一排等宽图标操作，选择后关闭菜单。
	Rows        func() []MenuItem    // 在当前位置插入随数据变化的菜单行，更新时保留菜单和其他分组。
	Value       string               // 行尾当前值。
	Children    []MenuItem           // 二级菜单，忽略本行的选择回调。
	KeepOpen    bool                 // 操作后保留菜单，便于连续多选。
	State       func() MenuItemState // 覆盖静态勾选、禁用、值和说明，读取调用方信号。
	Checked     bool                 // 在行尾显示选中对勾。
	Section     string               // 非空时只绘制分组标题，不参与选择。
	// Icon 是条目图标，14；任一条目有图标时，没有图标的条目也留出图标位，标题对齐。
	Icon  *ui.SVG
	Title string
	// Tooltip 是行旁的悬停提示，禁用项也可显示。
	Tooltip string
	// Shortcut 是行尾右对齐显示的快捷键提示，例如 "⌘N"，只显示不注册。
	Shortcut string
	// Danger 让标题和图标用危险色。
	Danger bool
	// Secondary 用次要色显示附属操作，例如队列行的操作。
	Secondary bool
	// Disabled 让条目变淡且不可选，方向键、首字母跳转都会跳过它。
	Disabled  bool
	Separator bool
	// OnSelect 在选择叶子项时调用；KeepOpen 不关闭菜单。
	OnSelect func()
}

// MenuSlider 在拖动时更新预览值，松手或用键盘改值时提交。
type MenuSlider struct {
	Value          *ui.Signal[float64]
	Dragging       *ui.Signal[bool] // 可选；拖动过程中为真。
	Min, Max, Step float64
	OnCommit       func(float64)
}

// MenuItemState 是菜单打开期间可更新的行状态。
type MenuItemState struct {
	Checked, Disabled  bool
	Value, Description string
}

func (item MenuItem) state() MenuItemState {
	if item.State != nil {
		return item.State()
	}
	return MenuItemState{Checked: item.Checked, Disabled: item.Disabled, Value: item.Value}
}

var menuOpen = make(map[ui.Element]*ui.Signal[bool])

// MenuButton 给按钮挂载菜单并返回开关。
func MenuButton(trigger ui.Element, items []MenuItem) *ui.Signal[bool] {
	// 1. 创建菜单开关并挂载菜单。
	open := ui.NewSignal(false)
	MenuButtonWith(trigger, open, items)
	return open
}

// MenuButtonWith 给按钮挂载由调用方提供开关的菜单。
func MenuButtonWith(trigger ui.Element, open *ui.Signal[bool], items []MenuItem) {
	// 1. 绑定按钮的展开状态和菜单面板。
	menuOpen[trigger] = open
	ui.OnCleanup(func() { delete(menuOpen, trigger) })
	ui.Effect(func() { open.Get(); trigger.Repaint() })
	menuPanel(trigger.MenuBase(open), ui.Element{}, items)
}

// IsMenuButtonOpen 按钮的菜单是否打开？
func IsMenuButtonOpen(trigger ui.Element) bool {
	// 1. 没有菜单的按钮始终未打开。
	open := menuOpen[trigger]
	return open != nil && open.Peek()
}

// ContextMenu 在指针或键盘位置打开菜单，选中的文字可直接复制。
func ContextMenu(target ui.Element, items []MenuItem) *ui.Signal[bool] {
	// 1. 每次打开时读取选区。
	open := ui.NewSignal(false)
	menuPanel(ui.ContextMenuBase(target, open), target, items)
	return open
}

// menuEntries 在打开时读取选区，复制操作保留当时选中的原文。
func menuEntries(target ui.Element, entries []MenuItem) []MenuItem {
	c := ui.Current()
	items := entries
	if target.Valid() {
		if selected := selectedText(target); selected != "" {
			items = append([]MenuItem{{Icon: IconCopy, Title: text("copy"), OnSelect: func() { c.WriteClipboard(selected) }}, {Separator: true}}, entries...)
		}
	}
	return items
}

// renderMenuItems 按原顺序绘制固定条目和动态列表。
func renderMenuItems(items []MenuItem, draw func(MenuItem, bool)) {
	// 1. 仅替换有变化的分组，其他条目保留焦点与子菜单。
	for i, item := range items {
		if item.Rows != nil {
			ui.Dynamic(func() { renderMenuItems(item.Rows(), draw) })
			continue
		}
		draw(item, i > 0 && !items[i-1].Separator)
	}
}

// MenuSheet 为已有打开信号挂载带标题的底部菜单。
func MenuSheet(open *ui.Signal[bool], title string, items []MenuItem) {
	BottomSheet(open, title, func() {
		hasIcon := false
		for _, item := range items {
			if item.Icon != nil && !item.Separator {
				hasIcon = true
				break
			}
		}

		renderMenuItems(items, func(item MenuItem, _ bool) {
			if item.Separator {
				SheetSeparator()
				return
			}
			if item.Section != "" {
				SheetSection(item.Section)
				return
			}
			if item.Slider != nil {
				t := GetTheme()
				menuSlider(t, item, t.Metrics.MinTargetSize, ui.Element{})
				return
			}
			ui.DynamicOn(item.state, func(st MenuItemState) {
				meta := st.Value
				if meta == "" {
					meta = item.Shortcut
				}
				row := SheetItem(ListRowOpt{Title: item.Title, Selected: st.Checked, Description: st.Description, Icon: item.Icon, ReserveIconSlot: hasIcon, Meta: meta, Disabled: st.Disabled})
				if len(item.Children) > 0 {
					MenuButton(row, item.Children)
					return
				}
				row.OnClick(func() {
					if !item.KeepOpen {
						open.Set(false)
					}
					if item.OnSelect != nil {
						item.OnSelect()
					}
				})
			})
		})
	})
}

// selectedText 返回 Selectable 容器当前选中的文字，段落之间用换行连接；没有选中时返回空串。
func selectedText(target ui.Element) string {
	// 1. 每段取选区覆盖的字符区间。
	var parts []string
	for _, part := range target.SelectedTexts() {
		parts = append(parts, string([]rune(part.Text)[part.Start:part.End]))
	}
	return strings.Join(parts, "\n")
}

// menuIconColor 返回条目图标颜色：危险项用危险色，其余用次要色。
func menuIconColor(t *Theme, item MenuItem) style.Color {
	if item.Danger {
		return t.Colors.Danger
	}
	return t.RowIcons().Foreground
}

// menuPanel 让按钮和长按菜单共享选区、焦点与关闭栈。
func menuPanel(menu *ui.MenuParts, target ui.Element, entries []MenuItem) {
	// 1. 选择触控菜单的弹出位置。
	t := GetTheme()
	var placement []ui.Placement
	if t.Touch {
		p := ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: t.Space(2), EdgeMargin: t.Space(3)}
		if target.Valid() {
			p.Align = style.Start
			p.Offset = 0
		}
		placement = append(placement, p)
	} else if !target.Valid() {
		placement = append(placement, ui.Placement{Offset: t.Space(1)})
	}
	// 2. 挂载按实际锚点缩放和淡入淡出的一级菜单。
	menu.Popup(func(panel ui.Element) {
		items := menuEntries(target, entries)
		styleMenuCard(t, panel, menu.Trigger, target.Valid(), false)
		closed := style.Opacity(0)
		if !t.Motion.Reduced {
			closed = style.Of(style.Scale(.9), closed)
		}
		panel.Style(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Colors: true, Pose: true, Opacity: true}), style.Enter(closed), style.Exit(closed))
		menuRows(t, menu, panel, items, false)
	}, placement...)
}

// styleMenuCard 限制菜单宽度和当前方向可用高度，长列表仍能滚动。
func styleMenuCard(t Theme, panel, anchor ui.Element, context, nested bool) {
	size := ui.Current().Size()
	if t.Touch && nested {
		StyleMenuPanel(panel)
	} else {
		StylePopupPanel(panel)
	}
	panel.Style(style.MinWidth(menuMinWidth), style.Overflow(style.Scroll), style.MaxHeight(func() float32 {
		h := size.Get().Height
		r := anchor.Bounds()
		if nested && !t.Touch {
			return h - t.Space(2)
		}
		if !context {
			h = max(r.Y, h-r.Y-r.H)
		}
		gap := t.Space(2)
		if t.Touch {
			gap = t.Space(5)
			if nested {
				h += r.H
				gap = t.Space(3)
			}
			if context {
				gap = t.Space(6)
			}
		}
		return max(0, h-gap)
	}))
	if !t.Touch {
		return
	}
	panel.Style(style.Padding(menuInset-1), style.Radius(menuRadius), style.MinWidth(menuTouchMin), style.MaxWidth(menuTouchMax))
	if nested {
		panel.Style(style.MaxWidth(style.Auto))
	}
}

// menuRows 只让真实菜单项参加键盘导航。子菜单由原生浮层栈控制焦点和关闭。
func menuRows(t Theme, menu *ui.MenuParts, panel ui.Element, items []MenuItem, nested bool) {
	chevron := t.RowIcons().Leading
	// 1. 触控子菜单展开时缩小并调暗父菜单。
	keyboard := ui.NewSignal(false)
	dim := ui.NewSignal(false)
	opacity := ui.AnimateTo(func() float32 {
		if dim.Get() {
			return .35
		}
		return 1
	}, t.Motion.micro())
	retreat := ui.NewAnimated(1, *t.Motion.Panel)
	if t.Touch && !nested {
		ui.Watch(dim.Get, func(open, _ bool) {
			if open {
				retreat.Set(.97)
			} else {
				retreat.Animate(1, t.Motion.disclosure(t.Motion.DisclosureClose))
			}
		})
		panel.Style(style.Dynamic(func() style.Attr {
			if dim.Get() {
				return style.Background(t.Colors.MenuDimmed)
			}
			return style.Background(t.Colors.Raised)
		}), ui.LivePose(func() style.Transform {
			scale := retreat.Get()
			if scale == 1 {
				return style.Transform{}
			}
			return style.Transform{Scale: scale, OriginX: style.Frac(.5), OriginY: style.Frac(0)}
		}))
	}
	hasIcon, hasChecks := false, false
	for _, item := range items {
		hasIcon = hasIcon || item.Icon != nil
		hasChecks = hasChecks || item.Checked || item.State != nil || item.Rows != nil
	}
	// 2. 桌面允许悬停打开子菜单；触控要求点击，并消费点在子菜单外的手势。
	submenuOpt := ui.SubmenuOpt{}
	if t.Touch {
		submenuOpt = ui.SubmenuOpt{ClickOnly: true, SwallowOutside: true}
	}
	decorate := func(el ui.Element) {
		if !t.Touch {
			return
		}
		if !nested {
			el.Style(ui.LiveOpacity(opacity.Get))
		}
	}
	styleMenuRow := func(row ui.Element, hasDescription func() bool) {
		styleButtonCursor(row)
		if t.Touch {
			row.Style(style.Radius(t.NestedRadius(menuRadius, menuInset)), style.Height(func() float32 {
				if hasDescription != nil && hasDescription() {
					return t.Metrics.DoubleRowHeight
				}
				return t.Metrics.RowHeight
			}), style.Pressed(style.Background(t.Colors.ActiveOverlay)), style.Dynamic(func() style.Attr {
				if keyboard.Get() {
					return style.FocusVisible(style.Background(t.Colors.HoverOverlay))
				}
				return style.Attr{}
			})).FocusRing(false)
			row.OnKey(func(k ui.KeyEvent) bool {
				switch k.Key {
				case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
					keyboard.Set(true)
				}
				return false
			})
		} else {
			row.Style(style.Dynamic(func() style.Attr {
				if hasDescription != nil && hasDescription() {
					return style.Of(style.Height(style.Auto), style.MinHeight(t.Metrics.PopupRowHeight), style.Padding(t.Space(1), t.RowInset()))
				}
				return style.Height(t.Metrics.PopupRowHeight)
			}))
			row.Draw(func(p *ui.Painter, r ui.Rect) { paintPopupChoice(p, r, &t, row, row.Focused()) })
		}
	}
	renderMenuItems(items, func(item MenuItem, separate bool) {
		if item.Separator {
			MenuSeparator()
			return
		}
		if item.Section != "" {
			if separate {
				MenuSeparator()
			}
			decorate(RowDescription(item.Section).Style(style.Padding(t.Space(1), t.RowInset()), style.NoShrink(true)))
			return
		}
		if item.Slider != nil {
			row := menu.Item().KeepOpen().Role(ui.RoleGroup)
			styleMenuRow(row, nil)
			window := ui.Current().Size()
			row.Style(style.Padding(0), style.Width(style.Fill), style.NoShrink(true), style.MinWidth(func() float32 {
				margin := t.Space(5)
				return min(menuSliderWidth, max(0, window.Get().Width-margin-margin))
			})).Disabled(func() bool { return item.state().Disabled })
			decorate(row)
			row.Children(func() {
				height := t.Metrics.PopupRowHeight
				if t.Touch {
					height = t.Metrics.RowHeight
				}
				menuSlider(t, item, height, row)
			})
			return
		}
		if len(item.IconActions) > 0 {
			menu.Group(func(row ui.Element) {
				row.Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.NoShrink(true))
				for _, action := range item.IconActions {
					button := menu.Item().Label(action.Label).OnClick(action.OnClick)
					if action.Disabled != nil {
						button.Disabled(action.Disabled)
					}
					stylePopupRow(&t, button, false).Style(style.Width(style.Auto), style.Basis(0), style.Grow(1), style.MinWidth(0), style.Padding(0))
					styleMenuRow(button, nil)
					decorate(button)
					styleIconButton(button, action.Icon, IconButtonOpt{Tone: iconButtonMenuAction})
					Tooltip(button, action.Label)
				}
			})
			return
		}
		var row ui.Element
		var sub *ui.MenuParts
		if len(item.Children) > 0 {
			sub = menu.Submenu(submenuOpt)
			row = sub.Trigger
		} else {
			row = menu.Item()
			if item.KeepOpen {
				row.KeepOpen()
			}
			if item.OnSelect != nil {
				row.OnClick(item.OnSelect)
			}
		}
		st := ui.NewMemo(item.state)
		stylePopupRow(&t, row, false).Style(style.Gap(t.Space(2))).Label(item.Title).Disabled(func() bool { return st.Get().Disabled })
		decorate(row)
		if item.Tooltip != "" {
			TooltipWith(row, TooltipOpt{Text: item.Tooltip, Placement: ui.Placement{Side: ui.SideRight, Align: style.Center}})
		}
		if hasChecks {
			row.Checked(func() bool { return st.Get().Checked })
		}
		styleMenuRow(row, func() bool { return st.Get().Description != "" })
		ink := t.Colors.Text
		if item.Danger {
			ink = t.Colors.Danger
		} else if item.Secondary {
			ink = t.Colors.TextSecondary
		}
		row.Style(style.TextColor(ink))
		label := func(reserveIcon bool) {
			if item.Icon != nil {
				iconSlot(item.Icon, menuIconColor(&t, item))
			} else if reserveIcon {
				ListRowIconSlot()
			}
			ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(0)).Children(func() {
				t.TextRole(ui.Text(item.Title).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0)), TextUI)
				ui.Show(func() bool { return st.Get().Description != "" }, func() {
					t.TextRole(ui.Text(func() string { return st.Get().Description }).Style(style.SingleLine(true), style.Ellipsis("…")), TextCaption).Style(style.TextColor(t.Colors.TextMetadata))
				})
			})
		}
		var valueText ui.Element
		row.Children(func() {
			label(hasIcon)
			ui.Show(func() bool { return st.Get().Value != "" }, func() {
				valueText = t.TextRole(ui.Text(func() string { return st.Get().Value }).Style(style.SingleLine(true), style.Shrink(1), style.MinWidth(0), style.Ellipsis("…")), TextCaption).Style(style.TextColor(t.Colors.TextMetadata))
				if t.Touch && sub != nil {
					valueText.Style(style.MaxWidth(style.Percent(50)))
				}
			})
			if item.Shortcut != "" {
				t.TextRole(ui.Text(item.Shortcut).Style(style.SingleLine(true), style.NoShrink(true)), TextCaption).Style(style.TextColor(t.Colors.TextSecondary))
			}
			if sub != nil {
				ui.Icon(IconChevronRight).Style(style.Width(chevron), style.Height(chevron), style.NoShrink(true), style.TextColor(t.Colors.TextMetadata))
			} else if hasChecks {
				ui.DynamicOn(func() bool { return st.Get().Checked }, func(checked bool) {
					if !t.Touch {
						popupChoiceCheck(&t, checked)
					} else if checked {
						ui.Icon(IconCheck).Style(style.Width(t.Metrics.IconRow), style.Height(t.Metrics.IconRow), style.NoShrink(true), style.TextColor(t.Colors.Accent))
					}
				})
			}
		})
		if sub == nil {
			return
		}
		if !t.Touch {
			sub.Popup(func(card ui.Element) {
				styleMenuCard(t, card, row, false, true)
				menuRows(t, sub, card, item.Children, true)
			}, ui.Placement{Side: ui.SideRight, Offset: 2})
			return
		}
		size, window, safeArea := panel.Size(), ui.Current().Size(), ui.Current().SafeArea()
		ui.DynamicOn(func() bool { size.Get(); return panel.LayoutBounds().Center().X > window.Get().Width/2 }, func(right bool) {
			align := style.Start
			if right {
				align = style.End
			}
			sub.Popup(func(card ui.Element) {
				styleMenuCard(t, card, row, false, true)
				ui.Watch(card.Size().Get, func(z, _ ui.Size) { dim.Set(z.Width > 0) })
				ui.OnCleanup(func() { dim.Set(false) })
				parent := panel.LayoutBounds()
				safe := safeArea.Peek()
				margin := t.Space(3)
				left, rightEdge := safe.Left+margin, window.Peek().Width-safe.Right-margin
				width := min(float32(math.Round(float64(parent.W)*1.5)), rightEdge-left)
				height := t.Metrics.RowHeight + 2*menuInset
				anchor := row.LayoutBounds()
				value := valueText.LayoutBounds()
				measure := card.Size()
				// Enter 不接受布局宽高。按浮层实测尺寸裁剪，避免缩放文字和改变锚边。
				closed := func() style.Inset {
					z := measure.Get()
					h := z.Height
					up := card.AttachedPlacement().Side == ui.SideTop
					if h == 0 {
						h = height + 2*t.Space(1) + 1
						for _, entry := range item.Children {
							switch {
							case entry.Separator:
								h += 2*t.Space(1) + 1
							case entry.state().Description != "":
								h += t.Metrics.DoubleRowHeight
							default:
								h += t.Metrics.RowHeight
							}
						}
						up = anchor.Center().Y > window.Peek().Height/2 && anchor.Y-menuInset+h > window.Peek().Height-t.Space(3)
					}
					crop := style.Inset{Radius: menuRadius}
					if right {
						crop.Left = width - parent.W
					} else {
						crop.Right = width - parent.W
					}
					if up {
						crop.Top = h - height
					} else {
						crop.Bottom = h - height
					}
					return crop
				}
				card.Style(style.Width(width), ui.Animate(&ui.Transition{Animation: *t.Motion.Panel, Colors: true, ClipInset: true, ExitDuration: t.Motion.DisclosureClose}), style.Dynamic(func() style.Attr {
					crop := style.Of(style.ClipInset(closed()), style.BorderColor(t.Colors.Border.Alpha(0)))
					if !dim.Get() {
						return style.Of(crop, style.Exit(crop))
					}
					return style.Of(style.ClipInset(style.Inset{Radius: menuRadius}), style.BorderColor(t.Colors.Border), style.Enter(crop), style.Exit(crop))
				}), ui.LivePose(func() style.Transform {
					scale := retreat.Get()
					// 按原生浮层钳制后的横坐标补齐与父卡的差值。
					halfRetreat := (1 - scale) * anchor.W / 2
					anchorX, cardX := anchor.X+halfRetreat, parent.X
					if right {
						anchorX = anchor.X + anchor.W - halfRetreat - width
						cardX = parent.X + parent.W - width
					}
					dx := cardX - max(left, min(anchorX, rightEdge-width))
					y := anchor.Y + anchor.H - parent.Y
					if card.AttachedPlacement().Side == ui.SideTop {
						y -= anchor.H
					}
					return style.Transform{X: dx, Y: y * (1 - scale)}
				}))
				// 内容和箭头沿裁剪边同步平移，保留原始文字尺度。
				move := func(offset func(style.Inset) style.Transform, final style.Transform) style.Attr {
					return style.Of(ui.Animate(&ui.Transition{Animation: *t.Motion.Panel, Pose: true, ExitDuration: t.Motion.DisclosureClose}), style.Dynamic(func() style.Attr {
						start := style.Pose(offset(closed()))
						if !dim.Get() {
							return style.Of(start, style.Exit(start))
						}
						return style.Of(style.Pose(final), style.Exit(start))
					}))
				}
				// 浮层离场只保留自身有过渡的直接子节点。标题和箭头分开退回，避免标题跟着空容器提前卸载。
				reserve := false
				for _, entry := range item.Children {
					if entry.Icon != nil {
						reserve = true
						break
					}
				}
				iconOffset := float32(0)
				if item.Icon == nil && hasIcon != reserve {
					iconOffset = t.RowIcons().Slot + t.Space(2)
					if reserve {
						iconOffset = -iconOffset
					}
				}
				header := stylePopupRow(&t, sub.Item().KeepOpen(), false).Style(style.Gap(t.Space(2)), style.TextColor(ink), style.PaddingEnd(t.RowInset()+chevron+t.Space(2))).Label(item.Title).OnClick(sub.Close)
				header.Style(ui.Animate(&ui.Transition{Animation: *t.Motion.Panel, Pose: true, ClipInset: true, ExitDuration: t.Motion.DisclosureClose}), style.Dynamic(func() style.Attr {
					c := closed()
					start := style.Of(style.X(c.Left+iconOffset), style.Y(c.Top))
					exit := style.Exit(start, style.ClipInset(style.Inset{Right: chevron}))
					if !dim.Get() {
						return style.Of(start, exit)
					}
					return exit
				}))
				header.Children(func() { label(reserve) })
				// 当前值留在原触发行的相同位置，收回时与原文重合。
				if value.W > 0 {
					crop := closed()
					t.TextRole(ui.Text(func() string { return st.Get().Value }), TextCaption).PassThrough(true).Style(style.Position(style.Absolute), style.Left(value.X-parent.X+crop.Left-1), style.Top(menuInset-1+value.Y-anchor.Y+crop.Top), style.Width(value.W), style.TextColor(t.Colors.TextMetadata), style.SingleLine(true), style.Ellipsis("…"), ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Opacity: true, ExitDuration: t.Motion.DisclosureClose}), style.Opacity(func() float32 {
						if dim.Get() {
							return 0
						}
						return 1
					}), style.Exit(style.Opacity(1)))
				}
				ui.Icon(IconChevronRight).PassThrough(true).Style(style.Position(style.Absolute), style.Top(menuInset-1+(t.Metrics.RowHeight-chevron)/2), style.Right(t.RowInset()+menuInset-1), style.Width(chevron), style.Height(chevron), style.TextColor(t.Colors.TextMetadata), move(func(c style.Inset) style.Transform { return style.Transform{X: -c.Right, Y: c.Top} }, style.Transform{Rotate: 90}))
				ui.Column().Style(style.Gap(0), style.NoShrink(true), move(func(c style.Inset) style.Transform { return style.Transform{Y: c.Top} }, style.Transform{})).Children(func() {
					MenuSeparator().Style(style.MarginX(t.RowInset()), style.MarginTop(menuInset), style.MarginBottom(t.Space(1)-2))
					menuRows(t, sub, card, item.Children, true)
				})
			}, ui.Placement{Side: ui.SideBottom, Align: align, Offset: -(t.Metrics.RowHeight + menuInset), EdgeMargin: t.Space(3)})
		})
	})
}

// menuSlider 绘制滑条，并把按住时的预览与松手后的提交分开。
func menuSlider(t Theme, item MenuItem, height float32, row ui.Element) {
	opt := item.Slider
	c := ui.Current()
	dragging := opt.Dragging
	if dragging == nil {
		dragging = ui.NewSignal(false)
	}
	var start float64
	commit := func() {
		if opt.OnCommit != nil {
			opt.OnCommit(opt.Value.Peek())
		}
	}
	knob, rail := t.Space(3), t.Space(1)
	railInset := t.RowInset()
	thumbInset := railInset + knob/2
	slider := ui.SliderBase(opt.Value, opt.Min, opt.Max, ui.SliderOptions{Step: opt.Step}).Label(item.Title).
		Style(style.Width(style.Fill), style.Height(height), style.NoShrink(true), style.Padding(0, thumbInset)).
		Disabled(func() bool { return item.state().Disabled })
	ui.OnCleanup(func() {
		if dragging.Peek() {
			opt.Value.Set(start)
			dragging.Set(false)
		}
	})
	slider.OnChange(func() {
		if !dragging.Peek() {
			commit()
		}
	}).OnPointer(func(event ui.PointerEvent) {
		switch event.Kind {
		case ui.PointerPress:
			if event.Button == 0 {
				if row.Valid() {
					row.Focus(ui.FocusOptions{PreventScroll: true})
				}
				start = opt.Value.Peek()
				dragging.Set(true)
			}
		case ui.PointerRelease:
			if event.Button == 0 && dragging.Peek() {
				commit()
				dragging.Set(false)
			}
		case ui.PointerCancel:
			if dragging.Peek() {
				opt.Value.Set(start)
				dragging.Set(false)
			}
		}
	})
	if row.Valid() {
		// 菜单焦点留在未命名的导航位；滑条保留自己的无障碍角色。
		slider.KeepFocus()
		row.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			v := opt.Value.Peek()
			switch k.Key {
			case ui.KeyHome:
				v = opt.Min
			case ui.KeyEnd:
				v = opt.Max
			case ui.KeyLeft, ui.KeyRight:
				step := opt.Step
				if step == 0 {
					step = (opt.Max - opt.Min) / 100
				}
				if (k.Key == ui.KeyLeft) != (c.Direction() == ui.RightToLeft) {
					step = -step
				}
				v = max(opt.Min, min(opt.Max, v+step))
			default:
				return false
			}
			if !dragging.Peek() && v != opt.Value.Peek() {
				opt.Value.Set(v)
				commit()
			}
			return true
		})
	}
	ui.Effect(func() { opt.Value.Get(); slider.Repaint() })
	slider.Draw(func(p *ui.Painter, r ui.Rect) {
		left, right, y := r.X+railInset, r.X+r.W-railInset, r.Center().Y
		travel := max(0, right-left-knob)
		f := float32(max(0, min(1, (opt.Value.Peek()-opt.Min)/(opt.Max-opt.Min))))
		x := left + knob/2 + travel*f
		activeLeft, activeRight := left, x+knob/2
		if c.Direction() == ui.RightToLeft {
			x = right - knob/2 - travel*f
			activeLeft, activeRight = x-knob/2, right
		}
		ink := t.Colors.Accent
		if p.Disabled() {
			ink = t.Colors.TextTertiary
		}
		p.Fill(ui.Rect{X: left, Y: y - rail/2, W: max(0, right-left), H: rail}, t.Colors.Border, rail/2)
		p.Fill(ui.Rect{X: activeLeft, Y: y - rail/2, W: max(0, activeRight-activeLeft), H: rail}, ink, rail/2)
		p.Fill(ui.Rect{X: x - knob/2, Y: y - knob/2, W: knob, H: knob}, ink, knob/2)
	})
}
