package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"regexp"
	"strings"
)

// ListRowOpt 描述 ListRow 的内容和状态。
type ListRowOpt struct {
	ReserveIconSlot bool // 同组有图标时，纯文字行保留相同的前导位。
	Group           bool // 分组头由展开状态确定箭头。
	Expanded        bool
	LiveExpanded    func() bool   // 非空时原位更新分组箭头和展开状态。
	Meta            string        // 与标题同行的元信息。
	LiveMeta        func() string // 非空时替代 Meta，原位更新文字。
	Buttons         []IconAction  // 行尾最多两项操作。

	// PopoverHighlight 是浮层中各行共用的高亮项；为空时按普通列表行绘制。
	PopoverHighlight *ui.Signal[ui.Element]
	Dialog           bool // 弹窗列表在窄屏下沿用底部面板的操作列。
	// Icon 是行首图标，14，画在 16 宽的图标位中央；为空时不留图标位。
	Icon *ui.SVG
	// Leading 绘制固定 16 宽的前置位，替代 Icon；空函数仍保留位置。
	Leading     func()
	Title       string
	LiveTitle   func() string // 非空时替代 Title，原位更新文字。
	TitleSuffix string        // 紧接标题的次要文字。
	// Description 非空时显示两行：普通行高 44，菜单行高 40。说明用 12/16 次要色单行截断。
	Description string
	Selected    bool
	Disabled    bool
	// Depth 是缩进层级，每级向右 16。
	Depth int
	// Trailing 画行尾的状态或徽标；单行时与标题按基线对齐，两行时在整行垂直居中。
	Trailing func()
	Detail   *ListRowDetailOpt // 非空时使用两行对齐的面板详情布局。
}

// ListRowDetailOpt 描述两行面板列表的并列信息。
type ListRowDetailOpt struct {
	Muted           bool
	Query           func() string
	LiveDescription func() string
	SecondaryText   func() string
	TitleEnd        func() string
	Status          func()
	ReserveAction   func() bool
	Tooltip         func(title, description, secondary ui.Element) string
}

// RowTitle 绘制列表和表单的主标题或选中值。
func RowTitle(title string) ui.Element {
	t := GetTheme()

	return t.TextRole(ui.Text(title), TextUI).Style(s.TextColor(t.Colors.Text))
}

// RowDescription 绘制行内说明、路径和计数，使用小号次要文字。
func RowDescription(description string) ui.Element {
	t := GetTheme()

	return t.TextRole(ui.Text(description), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
}

// ListRow 创建整行列表项：28 高（带说明时 44），整行是一个按钮，调用方用 Clicked 响应选择，用 FillWidth、Key、Label 调整。
// 图标在 16 宽的图标位里居中，标题和行尾文字按基线对齐；Popover 内沿用菜单行高及对勾。
func ListRow(opt ListRowOpt) ui.Element {
	return listRow(opt, false)
}

// PanelListRow 绘制面板列表项，保留普通行的布局，使用直角选中底色和焦点边线。
func PanelListRow(opt ListRowOpt) ui.Element {
	if opt.Detail != nil {
		return panelDetailRow(opt)
	}
	return listRow(opt, true)
}

// panelDetailRow 绘制标题和说明对齐的双行面板条目。
func panelDetailRow(opt ListRowOpt) ui.Element {
	// 1. 设置行高、缩进和行尾操作列。
	t := GetTheme()
	detail := opt.Detail
	height := max(t.Metrics.DoubleRowHeight, t.Metrics.ControlHeight+t.Space(5))
	lineHeight := t.Metrics.ControlHeight
	actionHeight := lineHeight
	if t.Touch {
		actionHeight = height
	}
	actionLayout := t.RowActionLayout(actionHeight, 0, t.Metrics.PanelListRadius)
	actionSize := t.IconButtonStyle(IconButtonRow).Target
	inset := t.RowInset()
	hasAction := len(opt.Buttons) != 0
	title := opt.LiveTitle
	if title == nil {
		title = func() string { return opt.Title }
	}
	row := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, inset, 0, inset+float32(opt.Depth)*t.Space(4)), s.Justify(s.Start), s.Align(s.Stretch), s.Gap(t.Space(2))).Label(title)
	StylePanelListRow(row, opt.Selected)
	if hasAction {
		row.Style(s.PaddingEnd(actionLayout.EndInset))
	}
	reservedAction := func() bool { return !hasAction && detail.ReserveAction != nil && detail.ReserveAction() }
	row.Style(s.When(reservedAction, s.PaddingEnd(actionLayout.EndInset)))
	var titleLabel, descriptionLabel, secondaryLabel ui.Element
	// 2. 标题、相对时间和图标共用首行；模型、标签和用量共用次行。
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(0)).Children(func() {
			ui.Row().Style(s.Height(lineHeight), s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
				ui.Icon(opt.Icon).Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
				ink := t.Colors.Text
				if detail.Muted && !opt.Selected {
					ink = t.Colors.TextSecondary
				}
				titleLabel = t.TextRole(panelMatchedText(title, detail.Query, t.Colors.Selection), TextUI).Style(s.TextColor(ink), s.Grow(1), s.MinWidth(0))
				if detail.TitleEnd != nil {
					ui.Show(func() bool { return detail.TitleEnd() != "" }, func() {
						t.TextRole(ui.Text(detail.TitleEnd).Style(s.SingleLine(true), s.NoShrink(true)), TextCaption).Style(s.TextColor(t.Colors.TextTertiary))
					})
				}
				if detail.Status != nil {
					ui.Row().Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.NoShrink(true), s.Align(s.Center)).Children(detail.Status)
				}
			})
			ui.Row().Style(s.PaddingStart(IconSizeLarge+t.Space(2)), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					if detail.LiveDescription != nil {
						descriptionLabel = t.TextRole(panelMatchedText(detail.LiveDescription, detail.Query, t.Colors.Selection), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
					}
					if detail.SecondaryText != nil {
						secondaryLabel = t.TextRole(panelMatchedText(detail.SecondaryText, detail.Query, t.Colors.Selection), TextCaption).Style(s.TextColor(t.Colors.TextTertiary))
					}
				})
				if opt.LiveMeta != nil {
					t.TextRole(ui.Text(opt.LiveMeta).Style(s.SingleLine(true), s.NoShrink(true)), TextCodeLabel).Style(s.TextColor(t.Colors.TextSecondary))
				}
			})
		})
		if hasAction {
			actions := ui.Row().Style(s.Height(actionHeight), s.NoShrink(true), s.Gap(t.Metrics.ActionGap), s.Align(s.Center)).Children(func() {
				for _, action := range opt.Buttons[:min(2, len(opt.Buttons))] {
					actionLayout.StyleButton(action.render(IconButtonRow))
				}
			})
			if !t.Touch && !opt.Selected {
				RevealListRowActions(row, actions)
			}
		} else {
			ui.Show(reservedAction, func() { ui.Box().Style(s.Width(actionSize), s.NoShrink(true)) })
		}
	})
	// 3. 在左侧展示被截断的文字和状态说明。
	if detail.Tooltip != nil && !t.Touch {
		TooltipWith(row, TooltipOpt{Placement: ui.Placement{Side: ui.SideLeft, Align: s.Start}, DynamicText: func() string {
			return detail.Tooltip(titleLabel, descriptionLabel, secondaryLabel)
		}})
	}
	return row
}

// panelMatchedText 在单行文字中标出所有匹配片段。
func panelMatchedText(text, query func() string, background s.Color) ui.Element {
	// 1. 空查询保留普通单行，有查询时给匹配的文字片段上色。
	var result ui.Element
	if query == nil {
		result = ui.Text(text)
	} else {
		matcher := ui.NewMemo(func() *regexp.Regexp {
			key := strings.TrimSpace(query())
			if key == "" {
				return nil
			}
			return regexp.MustCompile("(?i)" + regexp.QuoteMeta(key))
		})
		result = ui.RichText(func() {
			ui.Spans(func() []ui.Span {
				value := text()
				pattern := matcher.Get()
				if pattern == nil {
					return []ui.Span{{Text: value}}
				}
				var spans []ui.Span
				end := 0
				for _, match := range pattern.FindAllStringIndex(value, -1) {
					spans = append(spans, ui.Span{Text: value[end:match[0]]}, ui.Span{Text: value[match[0]:match[1]], Style: s.Background(background)})
					end = match[1]
				}
				return append(spans, ui.Span{Text: value[end:]})
			})
		})
	}
	return result.Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
}

func listRow(opt ListRowOpt, panel bool) ui.Element {
	// 1. 文字沿用列表内边距；桌面单行操作以实际高亮底框计算留白。
	t := GetTheme()
	height, top := t.Metrics.RowHeight, float32(0)
	if opt.Description != "" {
		height, top = t.Metrics.DoubleRowHeight, t.Space(1)
	}
	popover := opt.PopoverHighlight != nil
	inset, radius := t.Metrics.RowHighlightInset, t.Metrics.Radius
	if panel {
		inset, radius = 0, t.Metrics.PanelListRadius
	}
	actionLayout := t.RowActionLayout(height, inset, radius)
	right := t.RowInset()
	alignActions := len(opt.Buttons) > 0 && opt.Description == "" && !popover
	if len(opt.Buttons) > 0 {
		right = t.Metrics.RowActionInset
		if alignActions {
			right = actionLayout.EndInset
		}
		if opt.Dialog && t.Touch && t.isSheetDialog(ui.Current().Size().Peek().Width) {
			right = 0
		}
	}
	row := ui.ButtonBase().Style(s.Gap(t.Space(2)), s.Justify(s.Start), s.Align(s.Center), s.Radius(0)).Disabled(opt.Disabled)
	if opt.LiveTitle == nil {
		row.Label(opt.Title + opt.TitleSuffix)
	} else {
		row.Label(func() string { return opt.LiveTitle() + opt.TitleSuffix })
	}
	titleText := func() ui.Element {
		if opt.LiveTitle == nil {
			return TextWithMutedSuffix(opt.Title, opt.TitleSuffix)
		}
		if opt.TitleSuffix == "" {
			return ui.Text(opt.LiveTitle)
		}
		return ui.RichText(func() { ui.Text(opt.LiveTitle); ui.Text(opt.TitleSuffix).Style(s.TextColor(t.Colors.TextSecondary)) })
	}

	if popover {
		stylePopupRow(&t, row, opt.Description != "")
	} else {
		left := t.RowInset()

		row.Style(s.Height(height), s.Padding(top, right, top, left+float32(opt.Depth)*t.Metrics.RowIndent))
	}
	if popover {
		StylePopoverRow(row, opt.Selected, opt.PopoverHighlight)
	} else if panel {
		StylePanelListRow(row, opt.Selected)
	} else {
		StyleSelectableRow(row, opt.Selected)
	}
	// 2. 操作按钮是否显示在构建子元素之前确定，避免本帧子元素改变悬停判断。
	row.Children(func() {
		if opt.Group {
			if opt.LiveExpanded != nil {
				ListRowIconSlot().Children(func() {
					size := t.RowIcons().Leading
					DisclosureChevron(opt.LiveExpanded).Style(s.Width(size), s.Height(size), s.TextColor(t.Colors.TextSecondary))
				})
				row.Expanded(opt.LiveExpanded)
			} else {
				icon := IconChevronRight
				if opt.Expanded {
					icon = IconChevronDown
				}
				iconSlot(icon, t.Colors.TextSecondary)
				row.Expanded(opt.Expanded)
			}
		} else if opt.Leading != nil {
			ListRowIconSlot().Children(opt.Leading)
		} else if opt.Icon != nil {
			iconSlot(opt.Icon, t.RowIcons().Foreground)
		} else if opt.ReserveIconSlot {
			ListRowIconSlot()
		}
		titleInk, weight := t.Colors.Text, s.Weight(400)
		if opt.Group {
			if t.Touch {
				weight = s.Semibold
			} else {
				titleInk = t.Colors.TextSupporting
			}
		}
		// 3. 单行：标题与行尾按基线对齐；两行：标题和说明竖排，行尾在整行居中。
		if opt.Description == "" {
			align := s.Baseline
			if t.Touch && opt.Trailing != nil {
				align = s.Center
			}
			ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Gap(t.Space(2)), s.Align(align)).Children(func() {
				t.TextRole(titleText(), TextUI).Style(s.TextColor(titleInk), s.FontWeight(weight), s.Ellipsis("…"), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0))
				if opt.Trailing != nil {
					opt.Trailing()
				}
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Gap(0)).Children(func() {
				t.TextRole(titleText(), TextUI).Style(s.TextColor(titleInk), s.FontWeight(weight), s.Ellipsis("…"), s.SingleLine(true))
				RowDescription(opt.Description).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
			})
			if opt.Trailing != nil {
				ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(opt.Trailing)
			}
		}
		if popover && opt.Trailing == nil {
			popupChoiceCheck(&t, opt.Selected)
		}
		if opt.LiveMeta != nil || opt.Meta != "" {
			var meta ui.Element
			if opt.LiveMeta != nil {
				meta = ui.Text(opt.LiveMeta)
			} else {
				meta = ui.Text(opt.Meta)
			}
			t.TextRole(meta.Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"), s.Overflow(s.ClipX)), TextToken).Style(s.TextColor(t.Colors.TextMetadata))
		}
		// 4. 同一行最多两个操作，桌面未选中时仅在悬停或聚焦时显示。
		if len(opt.Buttons) > 0 {
			actions := ui.Row().Style(s.Gap(t.Metrics.ActionGap), s.NoShrink(true), s.Align(s.Center)).Children(func() {
				for _, a := range opt.Buttons[:min(2, len(opt.Buttons))] {
					button := a.render(IconButtonRow)
					if t.Touch {
						spec := t.IconButtonStyle(IconButtonRow)
						d := (spec.Target - spec.Surface) / 2
						r := t.NestedRadius(t.Metrics.Radius, d)
						RowActionLayout{nestedRadius: &r}.StyleButton(button)
					} else if alignActions {
						actionLayout.StyleButton(button)
					}
				}
			})
			if !t.Touch && !opt.Selected {
				RevealListRowActions(row, actions)
			}
		}
	})
	return row
}

// StyleSelectableRow 给侧栏行绘制选中底色和焦点边线，弹层行使用弹层高亮样式。
func StyleSelectableRow[V bool | func() bool](row ui.Element, selected V) {
	t := GetTheme()
	styleSelectableRow(row, selected, t.Metrics.RowHighlightInset, t.Metrics.Radius)
}

// PanelListInset 返回浮卡列表与面板边缘之间的留白。
func (t Theme) PanelListInset() float32 {
	// 1. 普通面板保留整宽列表。
	if t.Style.WorkspaceStyle == WorkspaceStyleIsland {
		return t.Space(1)
	}
	return 0
}

// StylePanelListRow 为侧栏和 Dock 行绘制选中底色和焦点边线。
func StylePanelListRow[V bool | func() bool](row ui.Element, selected V) {
	t := GetTheme()
	styleSelectableRow(row, selected, 0, t.Metrics.PanelListRadius)
}

func styleSelectableRow[V bool | func() bool](row ui.Element, selected V, inset, radius float32) {
	t := GetTheme()
	styleButtonCursor(row)
	row.Checked(selected).FocusRing(false)

	styleSurfaceInteraction(t, row, selected, inset, radius, true)
}

// StylePopoverRow 设置菜单行的选中状态和共享高亮。
func StylePopoverRow(row ui.Element, selected bool, choices *ui.Signal[ui.Element]) {
	// 1. 设置选中状态和高亮。
	row.Checked(selected)
	stylePopoverHighlight(row, choices)
}

// stylePopoverHighlight 绘制浮层内的指针和键盘高亮。
func stylePopoverHighlight(row ui.Element, choices *ui.Signal[ui.Element]) {
	// 1. 注册指针和焦点事件，并绘制共享的高亮项。
	t := GetTheme()
	styleButtonCursor(row)
	row.FocusRing(false)
	row.OnHover(func(in bool) {
		if in {
			choices.Set(row)
		} else if choices.Peek() == row {
			choices.Set(ui.Element{})
		}
	})
	row.OnFocus(func(in bool) {
		if in && row.FocusVisible() {
			choices.Set(ui.Element{})
		}
	})
	ui.Effect(func() { choices.Get(); row.Repaint() })
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		highlight := choices.Peek()
		paintPopupChoice(p, r, &t, row, highlight == row || !highlight.Valid() && row.FocusVisible())
	})
}

// styleSurfaceInteraction 在所在表面上叠加悬停、按下底色，按主题绘制键盘焦点。
func styleSurfaceInteraction[V bool | func() bool](t Theme, row ui.Element, selected V, inset, radius float32, keepFocusInHitArea bool) {
	isSelected := func() bool { return false }
	switch value := any(selected).(type) {
	case bool:
		isSelected = func() bool { return value }
	case func() bool:
		isSelected = value
		ui.Effect(func() { value(); row.Repaint() })
	}
	paintRect := func(r ui.Rect) ui.Rect {
		if keepFocusInHitArea {
			return surfaceRowRect(r, &t, inset)
		}
		return insetRowRect(r, inset)
	}
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if p.Disabled() {
			return
		}
		var bg s.Color

		switch {
		case isSelected():
			bg = t.Colors.Selected
		case p.Pressed():
			bg = t.Colors.ActiveOverlay
		case p.Hovered():
			bg = t.Colors.HoverOverlay
		}
		p.Fill(paintRect(r), bg, radius)
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if row.FocusVisible() && !p.Disabled() {
			paintFocusRing(p, paintRect(r), &t, radius)
		}
	})
}

func styleListRowLead(lead ui.Element, t Theme) ui.Element {
	return lead.Style(s.Padding(0), s.Gap(t.Space(2)), s.Align(s.Center))
}

// RowActionLayout 是一行图标操作的末端内距与按钮圆角。
type RowActionLayout struct {
	EndInset     float32
	nestedRadius *float32
}

// RowActionLayout 按行高、行高亮的水平内缩与圆角计算操作位置。
// highlightInset 是画高亮时传给列表样式的基础内缩，浮动主题的外焦点已在内部计入。
func (t Theme) RowActionLayout(height, highlightInset, highlightRadius float32) RowActionLayout {
	if t.Touch {
		return RowActionLayout{EndInset: t.Metrics.RowActionInset}
	}
	face := min(t.IconButtonStyle(IconButtonRow).Target, t.Metrics.RowHeight)
	highlight := surfaceRowRect(ui.Rect{W: height, H: height}, &t, highlightInset)
	gap := max(0, (highlight.H-face)/2)
	layout := RowActionLayout{EndInset: highlight.X + gap}
	if highlightRadius > gap {
		radius := t.NestedRadius(highlightRadius, gap)
		layout.nestedRadius = &radius
	}
	return layout
}

// StyleButton 将与行同心的圆角用于已有的行档位图标按钮，不改变按钮尺寸或交互。
func (g RowActionLayout) StyleButton(button ui.Element) ui.Element {
	if radius := rowIconButtonRadius[button]; radius != nil && g.nestedRadius != nil {
		*radius = *g.nestedRadius
		button.Style(s.Radius(*radius)).Repaint()
	}
	return button
}

// StyleInlineListRow 绘制内容列里的单行项，沿用菜单项内边距，悬停底色占满行宽。
func StyleInlineListRow(row ui.Element) ui.Element {
	t := GetTheme()
	styleSelectableRow(row, false, 0, t.Metrics.Radius)

	return styleListRowLead(row.Style(s.Width(s.Fill), s.Height(t.Metrics.ControlHeight), s.NoShrink(true), s.Justify(s.Start)), t).Style(s.Padding(0, t.RowInset()))
}

// RevealListRowActions 在触控端常显操作；桌面端只在悬停、聚焦或菜单打开时显示。
func RevealListRowActions(row ui.Element, buttons ...ui.Element) {
	if GetTheme().Touch {
		return
	}
	hover := ui.NewSignal(false)
	row.OnHover(hover.Set)
	hidden := func() bool {
		if hover.Get() || row.FocusWithin() {
			return false
		}
		for _, button := range buttons {
			if button.FocusVisible() {
				return false
			}
			if open := menuOpen[button]; open != nil && open.Get() {
				return false
			}
		}
		return true
	}
	for _, button := range buttons {
		button.Style(ui.LiveOpacity(func() float32 {
			if hidden() {
				return 0
			}
			return 1
		})).PassThrough(hidden)
	}
}

// StyleListSectionHeader 给可折叠组头设置指针；拖放目标和键盘焦点只标记标题行。
func StyleListSectionHeader(header ui.Element, titleHeight float32, dropTarget bool) {
	t := GetTheme()
	titleRect := func(r ui.Rect) ui.Rect {
		r.H = min(r.H, titleHeight)
		return insetRowRect(r, t.Space(1))
	}

	header.Style(s.Cursor(s.CursorPointer)).FocusRing(false).Draw(func(p *ui.Painter, r ui.Rect) {
		if dropTarget {
			p.Fill(titleRect(r), t.Colors.HoverOverlay, t.Metrics.Radius)
		}
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if header.FocusVisible() && !p.Disabled() {
			paintFocusRing(p, titleRect(r), &t, t.Metrics.Radius)
		}
	})
}

// stylePopupRow 统一菜单和选择项的点击区；两行项在 40 点内居中排列。
func stylePopupRow(t *Theme, row ui.Element, twoLines bool) ui.Element {
	row.Style(s.NoShrink(true), s.Padding(0, t.RowInset()), s.Align(s.Center), s.Radius(t.Metrics.Radius))
	if twoLines {
		return row.Style(s.Height(t.Metrics.PopupDoubleHeight))
	}

	return row.Style(s.Height(t.Metrics.PopupRowHeight))
}

// StyleSelectOption 绘制弹层选项：方向键和指针共用高亮，当前值用行尾对勾标记。
func StyleSelectOption(row ui.Element, selected bool, content func()) {
	t := GetTheme()
	inset := t.Space(1)

	stylePopupRow(&t, row, false).Checked(selected).FocusRing(false).Style(s.Gap(inset)).Draw(func(p *ui.Painter, r ui.Rect) {
		paintPopupChoice(p, r, &t, row, row.Focused())
	}).Children(func() {
		ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(2)), s.Justify(s.SpaceBetween)).Children(content)
		popupChoiceCheck(&t, selected)
	})
}

// paintPopupChoice 绘制弹层行的底色和当前项标记。
func paintPopupChoice(p *ui.Painter, r ui.Rect, t *Theme, row ui.Element, highlighted bool) {
	// 1. One 沿用原底色；其余主题在弹层底色上叠加交互色。
	if t.isOne {
		bg := controlBackground(t, controlState{Disabled: p.Disabled(), Pressed: p.Pressed(), Selected: highlighted})
		p.Fill(r, bg, t.Metrics.Radius)
		return
	}
	if p.Disabled() {
		return
	}

	if p.Pressed() {
		p.Fill(r, t.Colors.ActiveOverlay.Over(t.Colors.Raised), t.Metrics.Radius)
	} else if highlighted {
		p.Fill(r, t.Colors.AccentSubtle.Over(t.Colors.Raised), t.Metrics.Radius)
	}

	// 2. 沿行左缘画 2pt 强调色标记，上下各留 4pt。
	if highlighted {
		p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 4, W: 2, H: r.H - 8}, t.Colors.Accent, 1)
	}
}

// popupChoiceCheck 在选项右缘保留等宽的对勾位置。
func popupChoiceCheck(t *Theme, selected bool) {
	icons := t.RowIcons()
	if selected {
		ui.Icon(IconCheck).Style(s.Width(icons.Leading), s.Height(icons.Leading), s.NoShrink(true), s.TextColor(icons.Foreground))
	} else {
		ui.Box().Style(s.Width(icons.Leading), s.Height(icons.Leading), s.NoShrink(true))
	}
}

// surfaceRowRect 返回行底色的矩形；外焦点保留在滚动视口可见的命中区内。
func surfaceRowRect(r ui.Rect, t *Theme, inset float32) ui.Rect {
	// 1. 外环在底色四周使用命中区留白。
	if t.Style.FocusOutside && !t.Touch {
		inset = max(inset, outsideFocusWidth)
		r.Y += outsideFocusWidth
		r.H = max(0, r.H-2*outsideFocusWidth)
	}
	return insetRowRect(r, inset)
}

func insetRowRect(r ui.Rect, inset float32) ui.Rect {
	r.X += inset
	r.W = max(0, r.W-2*inset)
	return r
}

// iconSlot 绘制行首图标位：图标在主题指定的槽位中居中，图标位左缘就是所在列的文字起点基准。
func iconSlot(icon *ui.SVG, color s.Color) ui.Element {
	icons := GetTheme().RowIcons()
	return ListRowIconSlot().Children(func() {
		ui.Icon(icon).Style(s.Width(icons.Leading), s.Height(icons.Leading), s.NoShrink(true), s.TextColor(color))
	})
}

// ListRowIconSlot 返回与过程标题共用的居中图标位。
func ListRowIconSlot() ui.Element {
	slot := GetTheme().RowIcons().Slot
	return ui.Row().Style(s.Width(slot), s.Height(slot), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
}

// ProjectTreeRowOpt 指定工作区文件行的内容、深度与面板选择状态。
type ProjectTreeRowOpt struct {
	Title                  string
	Icon                   *ui.SVG
	Depth                  int
	Selected, PanelFocused bool
	// PanelFocusWithin 跟随面板内的焦点变化；设置时优先于静态的 PanelFocused。
	PanelFocusWithin func() bool
	// Status 是 Git 状态缩写（M/A/D/R/?）；有图标时放行尾，否则占用行首图标位。
	Status string
}

// ProjectTreeList 共享同一内容列，宽度至少占满视口，可滚动到最宽一行的末尾。
func ProjectTreeList(rows func()) ui.Element {
	// 1. 滚动视口在浮卡内留出外距，行背景随整列滚动。
	inset := GetTheme().PanelListInset()

	scroll := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.MinHeight(0), s.Gap(0), s.Padding(inset))
	scroll.Children(func() {
		width := func() s.Length { return s.Px(max(0, scroll.Size().Get().Width-2*inset)) }

		ui.Column().Style(s.AlignSelf(s.Start), s.MinWidth(width), s.NoShrink(true), s.Gap(0)).Children(rows)
	})
	return scroll
}

// ProjectTreeRow 绘制整宽的文件行，背景不随层级缩进。
func ProjectTreeRow(opt ProjectTreeRowOpt) ui.Element {
	// 1. 文件树和改动列表共用行高、缩进和图标列。
	t := GetTheme()
	inset, gap, indent := t.Metrics.TreeInset, t.Space(2), t.Space(5)
	if t.Style.WorkspaceStyle == WorkspaceStyleIsland {
		indent = t.Space(4)
	}
	iconSize := t.RowIcons().Leading

	left, right := inset+indent*float32(opt.Depth), inset
	trailing := opt.Status != "" && opt.Icon != nil

	width := ui.ShapeText(opt.Title, s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize)), 0).Width
	if opt.Icon != nil || opt.Status != "" {
		width += gap + iconSize
	}
	if trailing {
		if t.Style.WorkspaceStyle != WorkspaceStyleIsland {
			right += t.Space(3)
		}
		w := ui.ShapeText(opt.Status, s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.CaptionSize)), 0).Width
		width += w + gap
	}

	row := ui.ButtonBase().Label(opt.Title).Style(s.AlignSelf(s.Stretch), s.Height(t.Metrics.PopupRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), s.Gap(gap), s.Padding(0, right, 0, left), s.MinWidth(width+left+right))
	styleProjectTreeRow(row, opt)
	// 2. 状态和图标共用行首位置；同时显示时状态放在文件名右边。
	row.Children(func() {
		color := t.Colors.GitModified
		switch opt.Status {
		case "A", "?":
			color = t.Colors.GitCreated
		case "D":
			color = t.Colors.GitDeleted
		case "R":
			color = t.Colors.Accent
		}
		if opt.Icon != nil {
			ui.Icon(opt.Icon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
		} else if opt.Status != "" {
			t.TextRole(ui.Text(opt.Status).Style(s.Width(iconSize), s.NoShrink(true), s.TextAlign(s.Center)), TextCaption).Style(s.TextColor(color))
		}

		t.TextRole(ui.Text(opt.Title).Style(s.SingleLine(true), s.NoWrap(true), s.Grow(1), s.NoShrink(true)), TextUI).Style(s.TextColor(t.Colors.TextSecondary))
		if trailing {
			t.TextRole(ui.Text(opt.Status).Style(s.NoShrink(true)), TextCaption).Style(s.TextColor(color))
		}
	})
	return row
}

// styleProjectTreeRow 设置文件层级行和改动行的选中底色、悬停和焦点。
func styleProjectTreeRow(row ui.Element, opt ProjectTreeRowOpt) {
	// 1. 面板焦点变化时只重绘选中行。
	selected, panelFocused := opt.Selected, opt.PanelFocused
	if selected && opt.PanelFocusWithin != nil {
		ui.Effect(func() {
			panelFocused = opt.PanelFocusWithin()
			row.Repaint()
		})
	}
	// 2. 在行的命中区内绘制底色，并为外焦点留出空间。
	t := GetTheme()
	radius := t.Metrics.PanelListRadius

	row.Checked(selected).Style(s.Cursor(s.CursorPointer), s.Radius(radius)).FocusRing(false)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		r = surfaceRowRect(r, &t, 0)

		switch {
		case selected && panelFocused:
			p.Fill(r, t.Colors.Selected, radius)
		case selected:
			p.Fill(r, t.Colors.Selected.Alpha(.55), radius)
		case p.Hovered():
			p.Fill(r, t.Colors.Hover, radius)
		}
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if row.FocusVisible() && !p.Disabled() {
			paintFocusRing(p, surfaceRowRect(r, &t, 0), &t, radius)
		} else if selected && panelFocused {
			p.Border(surfaceRowRect(r, &t, 0), t.Colors.BorderSelected, 1, radius)
		}
	})
}
