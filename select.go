package kit

import (
	"cmp"
	"slices"
	"strings"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// SelectOption 保存独立的选项值、显示文字及禁用状态。
type SelectOption struct {
	Value, Label string
	// Description 显示在选项行右侧，12/16 次要色单行；触发器不显示它，同名分组标题已经可见时不重复显示。
	Description string
	// Status 在候选项显示次要色状态点与文字，不显示在选择按钮上。
	Status   string
	Disabled bool
	Icon     *ui.SVG
	// Header 让这一项成为分组标题：不可选，方向键跳过，Value 被忽略；
	// 搜索时只在组内有匹配项时保留。
	Header bool
}

// SelectOpt 设置选项、空选择提示和可访问名称。
type SelectOpt struct {
	Options            []SelectOption
	Placeholder, Label string
	Disabled           func() bool
	Searchable         bool
	SearchPlaceholder  string
	EmptyText          string
	TriggerIcon        *ui.SVG
	// Bordered 让触发器与表单输入框外观一致；工具栏保持无边框。
	Bordered bool
	// ShowLabel 在同一触发器内左置字段名，右置选中值和箭头。
	ShowLabel bool
	// TriggerLabel 非空时决定触发器上显示的文字，参数是当前选中的选项；选项行仍显示各自的 Label。
	// 例如选项是「自动 / 低 / 中 / 高」，触发器显示「推理：自动」。没有选中任何选项时仍显示 Placeholder 或原值。
	TriggerLabel func(selected SelectOption) string
	// FallbackLabel 设置未匹配到选项的非空值的显示文字。
	FallbackLabel func(value string) string
}

// SelectOptionsOpt 设置面板选项、筛选词和选择回调。
type SelectOptionsOpt struct {
	Options   []SelectOption
	Query     func() string
	Selected  func() string
	Disabled  func() bool
	EmptyText string
	OnSelect  func(option SelectOption)

	showDescriptions bool
}

// SelectOptions 在面板内绘制分组选项和空状态。
func SelectOptions(opt SelectOptionsOpt) {
	// 1. 按查询词筛选选项并保留匹配的分组标题。
	reserveIconSlot := slices.ContainsFunc(opt.Options, func(option SelectOption) bool { return !option.Header && option.Icon != nil })
	ui.Dynamic(func() {
		options := opt.Options
		if opt.Query != nil {
			options = selectVisibleOptions(options, strings.TrimSpace(opt.Query()), true)
		}
		if len(options) == 0 {
			InlineHint(cmp.Or(opt.EmptyText, text("noResults")), false)
			return
		}

		// 2. 选中标记和前置图标使用面板列表的槽位。
		var selected string
		if opt.Selected != nil {
			selected = opt.Selected()
		}
		for _, option := range options {
			if option.Header {
				SheetSection(option.Label)
				continue
			}
			row := ListRowOpt{Title: option.Label, Icon: option.Icon, ReserveIconSlot: reserveIconSlot,
				Disabled: option.Disabled, Selected: opt.Selected != nil && option.Value == selected}
			if opt.showDescriptions {
				row.Description = option.Description
			}
			if option.Status != "" {
				row.Trailing = func() { SelectOptionStatus(option.Status) }
			}
			item := SheetItem(row).Role(ui.RoleOption)
			if !option.Disabled && opt.Disabled != nil {
				item.Disabled(opt.Disabled)
			}
			if opt.OnSelect != nil {
				item.OnClick(func() { opt.OnSelect(option) })
			}
		}
	})
}

// 下拉面板的最小宽度和最大高度。
const (
	selectMinWidth  = 160
	selectMaxHeight = 320
)

// Select 显示工具栏选择器，搜索时方向键移动高亮、Enter 选中、Esc 关闭。
func Select(value *ui.Signal[string], opt SelectOpt) ui.Element {
	return selectControl(value, opt, false)
}

// SheetSelect 在抽屉内用一整行显示字段和选中值。
func SheetSelect(value *ui.Signal[string], opt SelectOpt) ui.Element {
	t := GetTheme()
	opt.ShowLabel = true
	return Select(value, opt).Style(s.Width(s.Fill), s.AlignSelf(s.Stretch), s.Height(t.Metrics.RowHeight), s.PaddingX(t.Metrics.HighlightInset))
}

func selectControl(value *ui.Signal[string], opt SelectOpt, setting bool) ui.Element {
	// 桌面下拉使用瞬切档，不延迟键盘导航。
	// 1. 触发器显示选项名称，未匹配时显示原值或占位符。
	c := ui.Current()
	t := GetTheme()
	var parts *ui.SelectParts[string]
	var trigger ui.Element
	var open func() bool
	var sheet *ui.Signal[bool]
	if t.Touch {
		sheet = ui.NewSignal(false)
		open = sheet.Get
		trigger = ui.ButtonBase().Role(ui.RolePopUpButton).Expanded(open).OnClick(func() { sheet.Set(true) })
	} else {
		parts = ui.SelectBase(value)
		trigger = parts.Trigger
		open = parts.Open
	}
	disabled := func() bool { return opt.Disabled != nil && opt.Disabled() }
	m := t.Metrics
	chevron := t.RowIcons().Chevron
	icon := IconChevronDown
	if t.Touch && opt.ShowLabel {
		icon = IconChevronRight
	}
	start, end, gap := t.ControlInset(), t.ControlInset(), t.Space(1)
	height, radius, faceInset := m.ControlHeight, m.Radius, float32(0)
	if setting {
		start = m.settingsRowInset - m.cardControlInset
		end = start - settingIconEndGap(icon, chevron)
		gap = settingChevronGap(t, icon)
		faceHeight := t.settingControlHeight(m.cardControlInset)
		height = max(faceHeight, m.MinTargetSize)
		faceInset = (height - faceHeight) / 2
		radius = t.NestedRadius(m.RadiusLarge, m.cardControlInset)
		trigger.Style(s.MarginEnd(-start))
	}
	minWidth := start + chevron + end + gap
	if opt.TriggerIcon != nil {
		minWidth += t.RowIcons().Leading + gap
	}
	if opt.ShowLabel {
		minWidth += gap + t.Space(1)
	}
	if t.Touch {
		minWidth = max(minWidth, m.MinTargetSize)
		if !opt.Bordered {
			trigger.Style(s.AlignSelf(s.Center))
		}
	}
	trigger.Disabled(disabled).Style(s.Height(height), s.Padding(0, end, 0, start), s.Gap(gap), s.Radius(radius), s.Align(s.Center), s.Justify(s.SpaceBetween), s.MinWidth(minWidth), s.Shrink(1))
	if opt.Label != "" {
		trigger.Label(opt.Label)
	}
	if setting {
		styleSelectTriggerFace(trigger, open, t, radius, faceInset)
	} else if opt.Bordered || !t.Touch {
		StyleSelectTrigger(trigger, open, opt.Bordered)
	} else {
		trigger.Style(s.TextColor(t.Colors.TextSecondary))
	}
	selected := ui.NewMemo(func() *SelectOption {
		v := value.Get()
		for i, option := range opt.Options {
			if !option.Header && option.Value == v {
				return &opt.Options[i]
			}
		}
		return nil
	})
	label := func() string {
		if option := selected.Get(); option != nil {
			if opt.TriggerLabel != nil {
				return opt.TriggerLabel(*option)
			}
			return option.Label
		}
		if v := value.Get(); v != "" {
			if opt.FallbackLabel != nil {
				return opt.FallbackLabel(v)
			}
			return v
		}
		return opt.Placeholder
	}
	trigger.Children(func() {
		if opt.ShowLabel {
			t.TextRole(ui.Text(opt.Label).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), TextUI).Style(s.TextColor(t.Colors.Text), s.MarginEnd(t.Space(1)))
		}
		if opt.TriggerIcon != nil {
			size := t.RowIcons().Leading
			ui.Icon(opt.TriggerIcon).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(t.RowIcons().Foreground))
		}
		text := t.TextRole(ui.Text(label).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), TextUI)
		if opt.Bordered {
			text.Style(s.TextColor(func() s.Color {
				if selected.Get() == nil && value.Get() == "" {
					return t.Colors.TextTertiary
				}
				return t.Colors.Text
			}))
		}
		ui.Icon(icon).Style(s.Width(chevron), s.Height(chevron), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
	})
	// 2. 触控单选用底部面板；不另挂桌面弹层。
	if t.Touch {
		title := opt.Label
		if title == "" {
			title = opt.Placeholder
		}
		BottomSheet(sheet, title, func() {
			var query func() string
			if opt.Searchable {
				search := ui.NewSignal("")
				SheetSearch(search, SearchFieldOpt{Placeholder: opt.SearchPlaceholder})
				query = search.Get
			}
			SelectOptions(SelectOptionsOpt{Options: opt.Options, Query: query, Selected: value.Get, Disabled: disabled,
				EmptyText: opt.EmptyText, showDescriptions: true, OnSelect: func(option SelectOption) {
					sheet.Set(false)
					if option.Value != value.Peek() {
						value.Set(option.Value)
						trigger.SetChanged()
					}
				}})
		})
		return trigger
	}
	// 2. 按触发器两侧的可用空间限高，固定搜索框并滚动选项区。
	parts.Popup(func(panel ui.Element) {
		gap := t.Space(1)
		verticalGap := 2 * gap
		StylePopupPanel(panel).Disabled(disabled).Style(s.MinWidth(selectMinWidth), s.MaxHeight(func() float32 {
			anchor := trigger.Bounds()
			height := c.Size().Get().Height
			return max(0, min(selectMaxHeight, max(anchor.Y, height-anchor.Y-anchor.H)-verticalGap))
		}), s.Overflow(s.Clip))
		query := ui.NewSignal("")
		highlighted := ui.NewSignal(0)
		var enabled []SelectOption
		var rows []ui.Element
		choose := func(i int) {
			if i >= len(enabled) || disabled() {
				return
			}
			if v := enabled[i].Value; v != value.Peek() {
				value.Set(v)
				trigger.SetChanged()
			}
			parts.Close()
		}
		if opt.Searchable {
			var search *ui.TextInputElement
			ui.Row().Style(s.NoShrink(true), s.MarginBottom(gap)).Children(func() {
				search = SearchField(query, SearchFieldOpt{Placeholder: opt.SearchPlaceholder, FocusOnOpen: true})
			})
			search.OnChange(func() { highlighted.Set(0) }).OnSubmit(func() { choose(highlighted.Peek()) })
			search.OnTextKey(func(k ui.TextKey) bool {
				if k.Mods != 0 || len(rows) == 0 {
					return false
				}
				i := highlighted.Peek()
				switch k.Key {
				case ui.KeyDown:
					i = min(i+1, len(rows)-1)
				case ui.KeyUp:
					i = max(i-1, 0)
				default:
					return false
				}
				highlighted.Set(i)
				rows[i].ScrollIntoView(ui.ScrollIntoViewOptions{})
				return true
			})
		}
		// 3. 普通选项使用原生导航；搜索时焦点留在输入框。
		ui.ScrollView().Style(s.Gap(0), s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				visible := selectVisibleOptions(opt.Options, query.Get(), opt.Searchable)
				enabled = nil
				rows = nil
				chosen := value.Get()
				groupLabel := ""
				for i, option := range visible {
					if option.Header {
						groupLabel = option.Label
						header := ui.Row().Style(s.Height(t.Metrics.CompactHeight), s.Padding(0, t.Space(2)), s.Align(s.Center)).Role(ui.RoleListItem).Label(option.Label)
						if i > 0 {
							header.Style(s.Margin(t.Space(1), 0, 0, 0))
						}
						if option.Icon != nil {
							header.Style(s.Padding(0, t.RowInset()), s.Gap(t.Space(2)))
						}
						header.Children(func() {
							if option.Icon != nil {
								iconSlot(option.Icon, t.RowIcons().Foreground)
							}
							t.TextRole(ui.Text(option.Label).Style(s.SingleLine(true)), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
						})
						continue
					}
					if option.Disabled {
						item := ui.Row().Disabled(true).Role(ui.RoleListItem).Label(option.Label)
						StyleSelectOption(item, false, func() { selectOptionText(option, groupLabel) })
						continue
					}
					if !opt.Searchable {
						item := parts.Item(option.Value).Label(option.Label)
						StyleSelectOption(item, option.Value == chosen, func() { selectOptionText(option, groupLabel) })
						continue
					}
					index := len(enabled)
					enabled = append(enabled, option)
					item := ui.Row().Role(ui.RoleOption).Label(option.Label).KeepFocus()
					rows = append(rows, item)
					StyleSelectOption(item, option.Value == chosen, func() { selectOptionText(option, groupLabel) })
					item.OnHover(func(in bool) {
						if in {
							highlighted.Set(index)
						}
					}).OnClick(func() { choose(index) })
					item.Draw(func(p *ui.Painter, r ui.Rect) { paintPopupChoice(p, r, &t, item, highlighted.Peek() == index) })
					ui.Watch(func() bool { return highlighted.Get() == index }, func(_, _ bool) { item.Repaint() })
				}
				if len(visible) == 0 {
					if opt.EmptyText != "" {
						InlineHint(opt.EmptyText, false)
					} else {
						t.TextRole(ui.Text(text("noResults")), TextUI).Style(s.Padding(t.Space(2)), s.TextColor(t.Colors.TextSecondary))
					}
				}
			})
		})
	}, ui.Placement{Offset: t.Space(1)})
	return trigger
}

// selectVisibleOptions 返回搜索后显示的选项：搜索词匹配标签、值和说明；分组标题只在它下面至少有一项匹配时保留。
func selectVisibleOptions(options []SelectOption, query string, searchable bool) []SelectOption {
	// 1. 没有搜索时全部显示。
	if !searchable || query == "" {
		return options
	}
	// 2. 逐项过滤，标题先放进去，随后一项都没有匹配就撤回。
	needle := strings.ToLower(query)
	var visible []SelectOption
	headerAt := -1
	for _, option := range options {
		if option.Header {
			if headerAt >= 0 {
				visible = visible[:headerAt]
			}
			headerAt = len(visible)
			visible = append(visible, option)
			continue
		}
		if !strings.Contains(strings.ToLower(option.Label+" "+option.Value+" "+option.Description), needle) {
			continue
		}
		headerAt = -1
		visible = append(visible, option)
	}
	if headerAt >= 0 {
		visible = visible[:headerAt]
	}
	return visible
}

// selectOptionText 绘制选项行内容：标签在左，说明在右（12/16 次要色，放不下时截断）。
func selectOptionText(option SelectOption, groupLabel string) {
	// 1. 标签与图标在左侧并排，说明占剩余宽度。
	if option.Icon == nil && option.Status == "" {
		RowTitle(option.Label).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
	} else {
		t := GetTheme()
		ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)), s.Shrink(1), s.MinWidth(0)).Children(func() {
			if option.Icon != nil {
				iconSlot(option.Icon, t.RowIcons().Foreground)
			}
			RowTitle(option.Label).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
			if option.Status != "" {
				SelectOptionStatus(option.Status)
			}
		})
	}
	if option.Description != "" && option.Description != groupLabel {
		RowDescription(option.Description).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
	}
}

// SelectOptionStatus 显示选项旁的次要状态点和文字。
func SelectOptionStatus(label string) {
	t := GetTheme()
	ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
		StatusDot(t.Colors.TextSecondary)
		t.TextRole(ui.Text(label), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
	})
}

// StyleSelectTrigger 给选择器和带品牌图标的选择器使用同一套触发器外观。
func StyleSelectTrigger(trigger ui.Element, open func() bool, bordered bool) {
	// 1. 表单触发器使用输入框边线，工具栏触发器使用按钮底色。
	t := GetTheme()
	if bordered {
		inputChrome(t, trigger, InputRoleField, nil, open)
		if t.Style.FocusOutside && !t.Touch {
			StyleControlFocus(trigger)
		}
		trigger.Style(s.Height(t.inputHeight()), s.Padding(0, t.ControlInset()), s.TextColor(t.Colors.Text))
		return
	}
	styleSelectTriggerFace(trigger, open, t, t.Metrics.Radius, 0)
}

// styleSelectTriggerFace 绘制选择按钮的交互底框和键盘焦点。
func styleSelectTriggerFace(trigger ui.Element, open func() bool, t Theme, radius, insetY float32) {
	// 1. 按可见底框绘制交互状态。
	trigger.FocusRing(false).Style(s.TextColor(t.Colors.TextSecondary))
	ui.Effect(func() { open(); trigger.Repaint() })
	trigger.Draw(func(p *ui.Painter, r ui.Rect) {
		r.Y += insetY
		r.H -= 2 * insetY
		p.Fill(r, controlBackground(&t, controlState{Disabled: p.Disabled(), Selected: open(), Pressed: p.Pressed(), Hovered: p.Hovered() || trigger.FocusVisible()}), radius)
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if (t.Style.FocusOutside || !t.isOne && t.Style.ButtonChrome != "") && trigger.FocusVisible() && !p.Disabled() {
			r.Y += insetY
			r.H -= 2 * insetY
			paintFocusRing(p, r, &t, radius)
		}
	})
}
