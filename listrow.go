package kit

import (
	"github.com/egoist/mygo/ui"
)

// ListRowOpt 描述 ListRow 的内容和状态。
type ListRowOpt struct {
	// Icon 是行首图标，14，画在 16 宽的图标位中央；为空时不留图标位。
	Icon *ui.SVG
	// Leading 绘制固定 16 宽的前置位，替代 Icon；空函数仍保留位置。
	Leading     func()
	Title       string
	TitleSuffix string // 紧接标题的次要文字。
	// Description 非空时显示两行：普通行高 44，菜单行高 40。说明用 12/16 次要色单行截断。
	Description string
	Selected    bool
	Disabled    bool
	// Depth 是缩进层级，每级向右 16。
	Depth int
	// Trailing 画行尾的状态或徽标；单行时与标题按基线对齐，两行时在整行垂直居中。
	Trailing func()
	// Actions 画行尾的操作按钮（28 见方的 IconButton）；只在悬停、选中或键盘聚焦到行内时显示，不显示时仍占位，行内容不会跳动。
	Actions func()
}

// RowTitle 绘制列表和表单的主标题或选中值。
func RowTitle(c *ui.Context, title string) ui.Element {
	t := GetTheme(c)
	return t.TextRole(ui.Text(c, title), TextUI).TextColor(t.Colors.Text)
}

// RowDescription 绘制行内说明、路径和计数，使用小号次要文字。
func RowDescription(c *ui.Context, description string) ui.Element {
	t := GetTheme(c)
	return t.TextRole(ui.Text(c, description), TextCaption).TextColor(t.Colors.Muted)
}

// ListRow 创建整行列表项：28 高（带说明时 44），整行是一个按钮，调用方用 Clicked 响应选择，用 FillWidth、Key、Label 调整。
// 图标在 16 宽的图标位里居中，标题和行尾文字按基线对齐；Popover 内沿用菜单行高及对勾。
func ListRow(c *ui.Context, opt ListRowOpt) ui.Element {
	return listRow(c, opt, false)
}

// PanelListRow 绘制面板列表项，保留普通行的布局，使用直角选中底色和焦点边线。
func PanelListRow(c *ui.Context, opt ListRowOpt) ui.Element {
	return listRow(c, opt, true)
}

func listRow(c *ui.Context, opt ListRowOpt, panel bool) ui.Element {
	// 1. 行高、缩进和内边距：文字起点在 12 加每级 16；有图标按钮时右侧留 8（按钮自带 7 内留白且避开 3~7 的悬浮滚动条），无按钮留 12。
	t := GetTheme(c)
	height, top := t.Metrics.ControlHeight, float32(0)
	if opt.Description != "" {
		// 两行的文字块 36 高，上下各留 Space(1)，行共 44 高。
		height, top = t.Metrics.HeaderHeight+t.Space(2), t.Space(1)
	}
	right := t.Space(3)
	if opt.Actions != nil {
		right = t.Space(2)
	}
	row := ui.ButtonBase(c).Gap(t.Space(2)).Justify(ui.Start).AlignItems(ui.Center).Radius(0).Label(opt.Title + opt.TitleSuffix).Disabled(opt.Disabled)
	popover := *ui.Local(c.Root(), popoverRowsKey{}, func() *popoverChoices { return nil }) != nil
	if popover {
		stylePopupRow(&t, row, opt.Description != "")
	} else {
		row.Height(height).Padding(top, right, top, t.Space(3)+float32(opt.Depth)*t.Space(4))
	}
	if !popover && *settingSectionRows(c) {
		styleSelectableRow(c, row, opt.Selected, 0, 0)
	} else if panel {
		StylePanelListRow(c, row, opt.Selected)
	} else {
		StyleSelectableRow(c, row, opt.Selected)
	}
	// 2. 操作按钮是否显示在构建子元素之前确定，避免本帧子元素改变悬停判断。
	showActions := opt.Selected || row.Hovered() || row.FocusWithin()
	row.Children(func() {
		if opt.Leading != nil {
			ui.Row(c).Size(IconSizeLarge, IconSizeLarge).Shrink(0).Center().Children(opt.Leading)
		} else if opt.Icon != nil {
			iconSlot(c, opt.Icon, t.Colors.Muted)
		}
		// 3. 单行：标题与行尾按基线对齐；两行：标题和说明竖排，行尾在整行居中。
		if opt.Description == "" {
			ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(t.Space(2)).AlignItems(ui.Baseline).Children(func() {
				t.TextRole(TextWithMutedSuffix(c, opt.Title, opt.TitleSuffix), TextUI).TextColor(t.Colors.Text).SingleLine().Grow(1).Shrink(1).MinWidth(0)
				if opt.Trailing != nil {
					opt.Trailing()
				}
			})
		} else {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(0).Children(func() {
				t.TextRole(TextWithMutedSuffix(c, opt.Title, opt.TitleSuffix), TextUI).TextColor(t.Colors.Text).SingleLine()
				RowDescription(c, opt.Description).SingleLine()
			})
			if opt.Trailing != nil {
				ui.Row(c).Shrink(0).Gap(t.Space(2)).AlignItems(ui.Center).Children(opt.Trailing)
			}
		}
		if popover && opt.Trailing == nil {
			popupChoiceCheck(c, &t, opt.Selected)
		}
		// 4. 操作按钮不显示时透明并让指针穿过，仍占着位置。
		if opt.Actions != nil {
			actions := ui.Row(c).Shrink(0).Gap(t.Space(1)).AlignItems(ui.Center).Children(IconButtonGroup(c, IconButtonCompact, opt.Actions))
			if !showActions {
				actions.Opacity(0).PassThrough()
			}
		}
	})
	return row
}

// StyleSelectableRow 给侧栏行绘制选中底色和焦点边线，弹层行使用弹层高亮样式。
func StyleSelectableRow(c *ui.Context, row ui.Element, selected bool) {
	t := GetTheme(c)
	styleSelectableRow(c, row, selected, t.Space(1), t.Metrics.Radius)
}

// StylePanelListRow 给侧栏和 Dock 行使用整宽的直角底色和焦点边线。
func StylePanelListRow(c *ui.Context, row ui.Element, selected bool) {
	t := GetTheme(c)
	styleSelectableRow(c, row, selected, 0, t.Metrics.PanelListRadius)
}

func styleSelectableRow(c *ui.Context, row ui.Element, selected bool, inset, radius float32) {
	t := GetTheme(c)
	styleButtonCursor(row)
	row.Checked(selected).FocusRing(false)
	if choices := *ui.Local(c.Root(), popoverRowsKey{}, func() *popoverChoices { return nil }); choices != nil {
		index := choices.count
		choices.count++
		if row.Hovered() {
			choices.hovered = index
		}
		if row.FocusVisible() {
			choices.focused = index
		}
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			paintPopupChoice(p, r, &t, row, choices.highlighted == index)
		})
		return
	}
	styleSurfaceInteraction(t, row, selected, inset, radius, true)
}

// styleSurfaceInteraction 在所在表面上叠加悬停、按下底色，按主题绘制键盘焦点。
func styleSurfaceInteraction(t Theme, row ui.Element, selected bool, inset, radius float32, keepFocusInHitArea bool) {
	paintRect := func(r ui.Rect) ui.Rect {
		if keepFocusInHitArea {
			return surfaceRowRect(r, &t, inset)
		}
		return insetRowRect(r, inset)
	}
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if row.IsDisabled() {
			return
		}
		var bg ui.Color
		switch {
		case selected:
			bg = t.Colors.Selected
		case row.Pressed():
			bg = t.Colors.ActiveOverlay
		case row.Hovered():
			bg = t.Colors.HoverOverlay
		}
		p.Fill(paintRect(r), bg, radius)
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if row.FocusVisible() && !row.IsDisabled() {
			paintFocusRing(p, paintRect(r), &t, radius)
		}
	})
}

func styleListRowLead(lead ui.Element, t Theme) ui.Element {
	return lead.Padding(0).Gap(t.Space(2)).AlignItems(ui.Center)
}

// StyleInlineListRow 绘制内容列里的单行项，沿用菜单项内边距，悬停底色占满行宽。
func StyleInlineListRow(c *ui.Context, row ui.Element) ui.Element {
	t := GetTheme(c)
	styleSelectableRow(c, row, false, 0, t.Metrics.Radius)
	return styleListRowLead(row.FillWidth().Height(t.Metrics.ControlHeight).Shrink(0).Justify(ui.Start), t).Padding(0, menuRowInset(t))
}

// RevealListRowActions 在光标、焦点或菜单位于行内时显示按钮；隐藏时保留布局和键盘焦点顺序。
func RevealListRowActions(row ui.Element, buttons ...ui.Element) {
	if row.Hovered() || row.FocusWithin() {
		return
	}
	for _, button := range buttons {
		if button.FocusVisible() || IsMenuButtonOpen(button) {
			return
		}
	}
	for _, button := range buttons {
		button.Opacity(0).PassThrough()
	}
}

// StyleListSectionHeader 给可折叠组头设置指针；拖放目标和键盘焦点只标记标题行。
func StyleListSectionHeader(c *ui.Context, header ui.Element, titleHeight float32, dropTarget bool) {
	t := GetTheme(c)
	titleRect := func(r ui.Rect) ui.Rect {
		r.H = min(r.H, titleHeight)
		return insetRowRect(r, t.Space(1))
	}
	header.Cursor(ui.CursorPointer).FocusRing(false).Draw(func(p *ui.Painter, r ui.Rect) {
		if dropTarget {
			p.Fill(titleRect(r), t.Colors.HoverOverlay, t.Metrics.Radius)
		}
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if header.FocusVisible() && !header.IsDisabled() {
			paintFocusRing(p, titleRect(r), &t, t.Metrics.Radius)
		}
	})
}

// menuRowInset 返回菜单项内容的横向内边距。
func menuRowInset(t Theme) float32 { return t.Space(2) }

// stylePopupRow 统一菜单和选择项的点击区；两行项在 40 点内居中排列。
func stylePopupRow(t *Theme, row ui.Element, twoLines bool) ui.Element {
	row.Shrink(0).Padding(0, menuRowInset(*t)).AlignItems(ui.Center).Radius(t.Metrics.Radius)
	if twoLines {
		return row.Height(t.Metrics.HeaderHeight + t.Space(1))
	}
	return row.Height(t.Space(6))
}

// StyleSelectOption 绘制弹层选项：方向键和指针共用高亮，当前值用行尾对勾标记。
func StyleSelectOption(c *ui.Context, row ui.Element, selected bool, content func()) {
	t := GetTheme(c)
	inset := t.Space(1)
	stylePopupRow(&t, row, false).Checked(selected).FocusRing(false).Gap(inset).Draw(func(p *ui.Painter, r ui.Rect) {
		paintPopupChoice(p, r, &t, row, row.Highlighted())
	}).Children(func() {
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).AlignItems(ui.Center).Gap(t.Space(2)).Justify(ui.SpaceBetween).Children(content)
		popupChoiceCheck(c, &t, selected)
	})
}

// paintPopupChoice 绘制弹层行的底色和当前项标记。
func paintPopupChoice(p *ui.Painter, r ui.Rect, t *Theme, row ui.Element, highlighted bool) {
	// 1. One 沿用原底色；其余主题在弹层底色上叠加交互色。
	if t.isOne {
		bg := controlBackground(t, controlState{Disabled: row.IsDisabled(), Pressed: row.Pressed(), Selected: highlighted})
		p.Fill(r, bg, t.Metrics.Radius)
		return
	}
	if row.IsDisabled() {
		return
	}
	if row.Pressed() {
		p.Fill(r, t.Colors.ActiveOverlay.Over(t.Colors.Elevated), t.Metrics.Radius)
	} else if highlighted {
		p.Fill(r, t.Colors.AccentSubtle.Over(t.Colors.Elevated), t.Metrics.Radius)
	}

	// 2. 沿行左缘画 2pt 强调色标记，上下各留 4pt。
	if highlighted {
		p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 4, W: 2, H: r.H - 8}, t.Colors.Accent, 1)
	}
}

// popupChoiceCheck 在选项右缘保留等宽的对勾位置。
func popupChoiceCheck(c *ui.Context, t *Theme, selected bool) {
	if selected {
		ui.Icon(c, IconCheck).Size(IconSizeDefault, IconSizeDefault).Shrink(0).TextColor(t.Colors.Muted)
	} else {
		ui.Box(c).Size(IconSizeDefault, IconSizeDefault).Shrink(0)
	}
}

// surfaceRowRect 返回行底色的矩形；外焦点保留在滚动视口可见的命中区内。
func surfaceRowRect(r ui.Rect, t *Theme, inset float32) ui.Rect {
	// 1. 外环在底色四周使用命中区留白。
	if t.Style.FocusOutside {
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

// iconSlot 绘制行首图标位：14 的图标在 16 见方的盒子里居中，图标位左缘就是所在列的文字起点基准。
func iconSlot(c *ui.Context, icon *ui.SVG, color ui.Color) ui.Element {
	// 1. 盒子固定 16，图标取默认 14，居中。
	return ListRowIconSlot(c).Children(func() {
		ui.Icon(c, icon).Size(IconSizeDefault, IconSizeDefault).Shrink(0).TextColor(color)
	})
}

// ListRowIconSlot 返回与过程标题共用的 16 点居中图标位。
func ListRowIconSlot(c *ui.Context) ui.Element {
	return ui.Row(c).Size(IconSizeLarge, IconSizeLarge).Shrink(0).Center()
}

// ProjectTreeRowOpt 指定工作区文件行的内容、深度与面板选择状态。
type ProjectTreeRowOpt struct {
	Title                  string
	Icon                   *ui.SVG
	Depth                  int
	Selected, PanelFocused bool
	// Status 是右侧 Git 状态缩写（M/A/D/R/?），没有改动时不占位。
	Status string
}

// ProjectTreeList 共享同一内容列，宽度至少占满视口，可滚动到最宽一行的末尾。
func ProjectTreeList(c *ui.Context, rows func()) ui.Element {
	scroll := ui.ScrollBoth(c).MinHeight(0).Gap(0).Padding(0)
	scroll.Children(func() { ui.Column(c).AlignSelf(ui.Start).MinWidth(scroll.Bounds().W).Shrink(0).Gap(0).Children(rows) })
	return scroll
}

// ProjectTreeRow 绘制整宽的文件行，背景不随层级缩进。
func ProjectTreeRow(c *ui.Context, opt ProjectTreeRowOpt) ui.Element {
	t := GetTheme(c)
	const inset float32 = 6
	right := inset
	if opt.Status != "" {
		right += t.Space(3)
	}
	row := ui.ButtonBase(c).Label(opt.Title).AlignSelf(ui.Stretch).Height(t.Space(6)).Shrink(0).AlignItems(ui.Center).Justify(ui.Start).Gap(inset).Padding(0, right, 0, inset+t.Space(5)*float32(opt.Depth))
	width, _ := c.MeasureText(0, ui.Span{Text: opt.Title, Font: t.Typography.Font, Size: t.Typography.BodySize})
	width += right + inset + t.Space(5)*float32(opt.Depth)
	if opt.Icon != nil {
		width += inset + IconSizeLarge
	}
	if opt.Status != "" {
		w, _ := c.MeasureText(0, ui.Span{Text: opt.Status, Font: t.Typography.Font, Size: t.Typography.CaptionSize})
		width += w + inset
	}
	row.MinWidth(width)
	StyleProjectTreeRow(c, row, opt.Selected, opt.PanelFocused)
	row.Children(func() {
		if opt.Icon != nil {
			ui.Icon(c, opt.Icon).Size(IconSizeLarge, IconSizeLarge).Shrink(0).TextColor(t.Colors.Muted)
		}
		t.TextRole(ui.Text(c, opt.Title).SingleLine().NoWrap().Grow(1).Shrink(0), TextUI).TextColor(t.Colors.Muted)
		if opt.Status != "" {
			color := t.Colors.GitModified
			switch opt.Status {
			case "A", "?":
				color = t.Colors.GitCreated
			case "D":
				color = t.Colors.GitDeleted
			case "R":
				color = t.Colors.Accent
			}
			t.TextRole(ui.Text(c, opt.Status).Shrink(0), TextCaption).TextColor(color)
		}
	})
	return row
}

// StyleProjectTreeRow 设置文件层级行和改动行的选中底色、悬停和焦点。
func StyleProjectTreeRow(c *ui.Context, row ui.Element, selected, panelFocused bool) {
	// 1. 在行的命中区内绘制底色，并为外焦点留出空间。
	t := GetTheme(c)
	radius := t.Metrics.PanelListRadius
	row.Checked(selected).Cursor(ui.CursorPointer).FocusRing(false).Radius(radius)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		r = surfaceRowRect(r, &t, 0)
		switch {
		case selected && panelFocused:
			p.Fill(r, t.Colors.Selected, radius)
		case selected:
			p.Fill(r, t.Colors.Selected.Alpha(.55), radius)
		case row.Hovered():
			p.Fill(r, t.Colors.Hover, radius)
		}
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if row.FocusVisible() && !row.IsDisabled() {
			paintFocusRing(p, surfaceRowRect(r, &t, 0), &t, radius)
		} else if selected && panelFocused {
			p.Stroke(surfaceRowRect(r, &t, 0), t.Colors.BorderSelected, radius, 1)
		}
	})
}
