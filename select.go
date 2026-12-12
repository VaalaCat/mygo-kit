package kit

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// SelectOption 保存独立的选项值、显示文字及禁用状态。
type SelectOption struct {
	Value, Label string
	// Description 显示在选项行右侧，12/16 次要色单行；触发器不显示它，同名分组标题已经可见时不重复显示。
	Description string
	Disabled    bool
	// Header 让这一项成为分组标题：只显示 Label，是 12/16 次要色的小标题，不可选，方向键跳过，Value 被忽略；
	// 搜索时只在组内有匹配项时保留。
	Header bool
}

// SelectOpt 设置选项、空选择提示和可访问名称。
type SelectOpt struct {
	Options            []SelectOption
	Placeholder, Label string
	Disabled           bool
	Searchable         bool
	SearchPlaceholder  string
	// Bordered 让触发器与表单输入框外观一致；工具栏保持无边框。
	Bordered bool
	// ShowLabel 在同一触发器内左置字段名，右置选中值和箭头。
	ShowLabel bool
	// TriggerLabel 非空时决定触发器上显示的文字，参数是当前选中的选项；选项行仍显示各自的 Label。
	// 例如选项是「自动 / 低 / 中 / 高」，触发器显示「推理：自动」。没有选中任何选项时仍显示 Placeholder 或原值。
	TriggerLabel func(selected SelectOption) string
}

// 下拉面板的最小宽度和最大高度。
const (
	selectMinWidth  = 160
	selectMaxHeight = 320
)

type selectSearchKey struct{}
type selectFilterKey struct{}

// Select 显示工具栏选择器；整组禁用使用 opt.Disabled，同时禁用触发器和已打开的弹层。
// 带搜索的弹层里：输入过滤词，↑↓ 移动高亮，Enter 选中高亮项（没有高亮时选第一个匹配项）并关闭弹层，Esc 只关闭弹层。
func Select(c *ui.Context, value *string, opt SelectOpt) ui.Element {
	// 1. 使用真实值绑定，显示名称与保存值独立。
	t := GetTheme(c)
	parts := ui.SelectBase(c, value)
	trigger := parts.Trigger.Disabled(opt.Disabled).Height(t.Metrics.ControlHeight).Padding(0, t.Space(2)).Gap(t.Space(1)).Radius(t.Metrics.Radius).AlignItems(ui.Center).Justify(ui.SpaceBetween)
	if opt.Label != "" {
		trigger.Label(opt.Label)
	}
	StyleSelectTrigger(c, trigger, parts.Open(), opt.Bordered)
	label := opt.Placeholder
	matched := false
	for _, option := range opt.Options {
		if !option.Header && option.Value == *value {
			label = option.Label
			if opt.TriggerLabel != nil {
				label = opt.TriggerLabel(option)
			}
			matched = true
			break
		}
	}
	if !matched && *value != "" {
		label = *value
	}
	trigger.Children(func() {
		if opt.ShowLabel {
			t.TextRole(ui.Text(c, opt.Label).SingleLine().Grow(1).Shrink(1).MinWidth(0), TextUI).TextColor(t.Colors.Text).MarginEnd(t.Space(1))
		}
		text := t.TextRole(ui.Text(c, label).SingleLine().Shrink(1), TextUI)
		if opt.Bordered && !matched && *value == "" {
			text.TextColor(t.Colors.Placeholder)
		}
		ui.Icon(c, IconChevronDown).Size(IconSizeSmall, IconSizeSmall).Shrink(0).TextColor(t.Colors.Muted)
	})
	query := ui.Local(trigger, selectSearchKey{}, func() string { return "" })
	filtered := ui.Local(trigger, selectFilterKey{}, func() string { return "" })
	if !parts.Open() {
		*query = ""
		*filtered = ""
	}
	firstMatch, highlighted := "", ""
	hasMatch, submitted := false, false
	var enabled []string
	// 2. 按触发器两侧的可用空间限高，固定搜索框并滚动选项区。
	parts.Popup(func(panel ui.Element) {
		_, windowHeight := c.Size()
		anchor := trigger.Bounds()
		gap := t.Space(1)
		maxHeight := min(selectMaxHeight, max(anchor.Y, windowHeight-anchor.Y-anchor.H)-2*gap)
		StylePopupPanel(c, panel).Disabled(opt.Disabled).MinWidth(selectMinWidth).MaxHeight(max(0, maxHeight)).Clip()
		// 搜索框不向外层 DialogWith 报告提交。
		if opt.Searchable {
			placeholder := opt.SearchPlaceholder
			if placeholder == "" {
				placeholder = text(c, "search")
			}
			search := ui.TextInputBase(c.Key("select-search"), query).Height(t.Metrics.ControlHeight)
			inputStyle(&t, search, InputOpt{Placeholder: placeholder}, 0)
			search.Label(placeholder).AutoFocus().Shrink(0).Margin(0, 0, gap, 0)
			submitted = search.Submitted()
		}
		ui.Scroll(c.Key("select-options")).Gap(0).Shrink(1).MinHeight(0).Children(func() {
			visible := selectVisibleOptions(opt.Options, query, opt.Searchable)
			groupLabel := ""
			for i, option := range visible {
				if option.Header {
					groupLabel = option.Label
					header := ui.Row(c).Height(t.Metrics.CompactHeight).Padding(0, t.Space(2)).AlignItems(ui.Center).Role(ui.RoleListItem).Label(option.Label)
					if i > 0 {
						header.Margin(t.Space(1), 0, 0, 0)
					}
					header.Children(func() { t.TextRole(ui.Text(c, option.Label).SingleLine(), TextCaption).TextColor(t.Colors.Muted) })
					continue
				}
				if option.Disabled {
					item := ui.Row(c).Disabled(true).Role(ui.RoleListItem).Label(option.Label)
					StyleSelectOption(c, item, false, func() { selectOptionText(c, option, groupLabel) })
					continue
				}
				if !hasMatch {
					firstMatch = option.Value
					hasMatch = true
				}
				enabled = append(enabled, option.Value)
				item := parts.Item(option.Value).Label(option.Label)
				if item.Highlighted() {
					highlighted = option.Value
				}
				StyleSelectOption(c, item, option.Value == *value, func() { selectOptionText(c, option, groupLabel) })
			}
			if len(visible) == 0 {
				t.TextRole(ui.Text(c, text(c, "noResults")), TextUI).Padding(t.Space(2)).TextColor(t.Colors.Muted)
			}
		})
		// 搜索框拿着焦点时 ↑↓ 到不了触发器，由弹层接管并移动高亮；其余焦点在触发器上时由框架处理。
		if opt.Searchable {
			switch {
			case panel.OverlayShortcut(0, ui.KeyDown):
				parts.Highlight(selectNeighbor(enabled, highlighted, 1))
			case panel.OverlayShortcut(0, ui.KeyUp):
				parts.Highlight(selectNeighbor(enabled, highlighted, -1))
			}
		}
	})
	// 3. 搜索词变化时高亮回到第一个匹配项。
	if *filtered != *query {
		if hasMatch {
			parts.Highlight(firstMatch)
		}
		*filtered = *query
	}
	// 4. 搜索框按 Enter：选中高亮项并关闭弹层；没有匹配项时什么也不做。
	if submitted && hasMatch {
		if highlighted == "" {
			highlighted = firstMatch
		}
		*value = highlighted
		trigger.SetChanged()
		*ui.Local(trigger, selectOpenKey, func() bool { return false }) = false
	}
	return trigger
}

// selectOpenKey 是 ui.SelectBase 保存弹层开关的元素本地状态键（MyGo v0.7.3），搜索框 Enter 选中后用它关闭弹层。
const selectOpenKey = "open"

// selectNeighbor 返回 values 里 current 前后第 step 个值；到头时停在头尾，current 不在其中时取第一个。
func selectNeighbor(values []string, current string, step int) string {
	// 1. 没有可选项时返回空串，Highlight 对空串不做任何事。
	if len(values) == 0 {
		return ""
	}
	// 2. 找到当前高亮，按 step 移动并限制在范围内。
	at := -1
	for i, v := range values {
		if v == current {
			at = i
			break
		}
	}
	if at < 0 {
		return values[0]
	}
	return values[max(0, min(at+step, len(values)-1))]
}

// selectVisibleOptions 返回搜索后显示的选项：搜索词匹配标签、值和说明；分组标题只在它下面至少有一项匹配时保留。
func selectVisibleOptions(options []SelectOption, query *string, searchable bool) []SelectOption {
	// 1. 没有搜索时全部显示。
	if !searchable || *query == "" {
		return options
	}
	// 2. 逐项过滤，标题先放进去，随后一项都没有匹配就撤回。
	needle := strings.ToLower(*query)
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
func selectOptionText(c *ui.Context, option SelectOption, groupLabel string) {
	// 1. 标签不收缩，说明占剩余宽度。
	RowTitle(c, option.Label).SingleLine().Shrink(0)
	if option.Description != "" && option.Description != groupLabel {
		RowDescription(c, option.Description).SingleLine().Shrink(1).MinWidth(0)
	}
}

// StyleSelectTrigger 给选择器和带品牌图标的选择器使用同一套触发器外观。
func StyleSelectTrigger(c *ui.Context, trigger ui.Element, open, bordered bool) {
	t := GetTheme(c)
	trigger.FocusRing(false).TextColor(t.Colors.Muted)
	if t.Style.FocusOutside {
		StyleControlFocus(c, trigger)
	}
	if bordered {
		trigger.TextColor(t.Colors.Text)
		border := t.Colors.Border
		if !trigger.IsDisabled() && (open || !t.Style.FocusOutside && trigger.FocusVisible()) {
			border = t.Colors.BorderFocused
		}
		bg := t.Colors.Input
		if !trigger.IsDisabled() && trigger.Hovered() {
			bg = t.Colors.HoverOverlay.Over(bg)
		}
		trigger.Background(bg).Border(1, border)
		return
	}
	trigger.Background(controlBackground(&t, controlState{Disabled: trigger.IsDisabled(), Selected: open || trigger.Pressed(), Hovered: trigger.Hovered() || trigger.FocusVisible()}))
	if !t.isOne && t.Style.ButtonChrome != "" && !t.Style.FocusOutside {
		StyleControlFocus(c, trigger)
	}
}
