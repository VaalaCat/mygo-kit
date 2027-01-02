package kit

import (
	"cmp"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"strconv"
)

// MessageKind 是 FieldMessage 的语义：说明、警告或错误。
type MessageKind int

// 提示文字的语义，分别用次要色、警告色和危险色。
const (
	MessageDescription MessageKind = iota
	MessageWarning
	MessageError
)

// FieldOpt 是表单字段的标签、说明和错误；说明和错误都为空时控件下方不留空。
type FieldOpt struct {
	Label, Description, Error string
	// DynamicDescription 取代静态说明；返回空串时隐藏说明。
	DynamicDescription func() string
}

// Field 创建竖排表单字段：标签在上、控件在中、说明或错误在下，各段间距 4。
// 标签和说明接到 control 返回元素的可访问名称与描述上，错误还会把它标为无效；点击标签聚焦控件。
// 说明和错误同时存在时只显示错误。输入类控件的危险色边线由调用方用 InputOpt.Invalid 设置。
func Field(opt FieldOpt, control func() ui.Element) {
	// 1. 字段是一列：标签用正文色，控件由调用方绘制。
	t := GetTheme()

	ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
		var label ui.Element
		if opt.Label != "" {
			label = RowTitle(opt.Label)
		}
		element := control()
		// 2. 把标签、说明、错误接到控件上，让读屏和测试都能按名称找到它。
		if opt.Label != "" {
			element.Label(opt.Label)
			label.OnClick(func() {
				element.Focus()
			})
		}
		description := opt.DynamicDescription
		if description == nil {
			description = func() string { return opt.Description }
		}
		element.Description(description).Error(opt.Error)
		// 3. 说明和错误在控件下方，错误优先。
		switch {
		case opt.Error != "":
			FieldMessage(MessageError, opt.Error)
		case opt.DynamicDescription != nil || opt.Description != "":
			fieldMessage(MessageDescription, description).Hidden(func() bool { return description() == "" })
		}
	})
}

// FieldMessage 创建一行 12/16 的说明、警告或错误文字，颜色由 kind 决定，可换行。
func FieldMessage(kind MessageKind, text string) ui.Element {
	// 1. 绘制静态说明或错误文字。
	return fieldMessage(kind, func() string { return text })
}

// fieldMessage 绘制说明或错误文字。
func fieldMessage(kind MessageKind, text func() string) ui.Element {
	// 1. 说明用次要色，警告和错误用语义色。
	t := GetTheme()
	color := t.Colors.TextSecondary
	switch kind {
	case MessageWarning:
		color = t.Colors.Warning
	case MessageError:
		color = t.Colors.Danger
	}

	return t.TextRole(ui.Text(text), TextCaption).Style(s.TextColor(color))
}

// InlineHintOpt 设置 InlineHint 的左对齐线：列表里用 12（零值），对话列用 16。
type InlineHintOpt struct {
	Inset float32
	// Flush 让提示贴齐设置项左侧。
	Flush bool
}

// InlineHint 创建列表里的次要提示，用于加载中或空列表；loading 为真时行首显示转圈，message 为空时用库内置的「加载中」。
func InlineHint(message string, loading bool) ui.Element {
	return InlineHintWith(message, loading, InlineHintOpt{})
}

// InlineHintWith 同 InlineHint，按 opt 指定左对齐线。
func InlineHintWith(message string, loading bool, opt InlineHintOpt) ui.Element {
	// 1. 保留单行的最小高度，提示文字较长时换行。
	t := GetTheme()
	inset := opt.Inset
	if inset == 0 && !opt.Flush {
		inset = t.Space(3)
	}
	if message == "" && loading {
		message = text("loading")
	}

	return ui.Row().Style(s.MinHeight(t.Metrics.ControlHeight), s.NoShrink(true), s.Padding(0, inset), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		if loading {
			Spinner(IconSizeDefault)
		}

		t.TextRole(ui.Text(message).Style(s.Shrink(1), s.MinWidth(0)), TextCaption).Style(s.TextColor(t.Colors.TextTertiary))
	})
}

// SettingsHeaderHeight 让设置导航和正文页头为操作按钮上下各留至少 6 点。
func (t Theme) SettingsHeaderHeight() float32 {
	// 1. 为普通控件留白，并保留自定义的更高栏高。
	return max(t.Metrics.TabBarHeight, t.Metrics.ControlHeight+t.Space(3))
}

// settingControlHeight 按上下留白计算设置行内控件的高度。
func (t Theme) settingControlHeight(inset float32) float32 {
	return t.Metrics.settingsRowHeight - 2*inset
}

// SettingsNavigationTopBar 绘制设置侧栏标题，底色跟随侧栏。
func SettingsNavigationTopBar(content func() ui.Element) ui.Element {
	t := GetTheme()
	bar := content()
	if t.Style.WorkspaceStyle != WorkspaceStyleIsland {
		stylePanelTopBar(bar, ui.Element{}, nil, nil)
	}
	return bar.Style(s.Height(t.SettingsHeaderHeight()), s.NoShrink(true))
}

// SettingPageOpt 描述固定页头和页面滚动位置。
type SettingPageOpt struct {
	Title       string
	LiveTitle   func() string
	Back        func()
	BackVisible func() bool
	transparent bool
	titleInset  bool
	sheet       bool
	Status      func()
	Actions     func()
	Scroll      *ui.ScrollState
}

// SettingPage 将设置页内容放在固定页头下独立滚动。
func SettingPage(opt SettingPageOpt, content func()) ui.Element {
	t := GetTheme()
	page := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Gap(0))
	if opt.sheet {
		page.Focusable().TabStop(false).FocusRing(false).AutoFocus(ui.FocusOptions{PreventScroll: true})
	}
	if !opt.transparent {
		page.Style(s.Background(t.settingsPage))
	}
	return page.Children(func() {
		hasHeader := opt.Title != "" || opt.LiveTitle != nil || opt.Back != nil || opt.Actions != nil || opt.Status != nil
		if hasHeader {
			header := ui.Column().Style(s.Align(s.Stretch))
			if !t.Touch {
				stylePanelTopBar(header, ui.Element{}, nil, nil)
			}
			headerHeight, titleRole := t.SettingsHeaderHeight(), TextTitle
			if opt.sheet {
				titleRole = TextNavTitle
				// 标题和操作的中心对齐普通抽屉的标题行。
				titleHeight := t.Typography.NavTitle.LineHeight + 2*t.Space(2)
				headerHeight = max(titleHeight, t.Metrics.MinTargetSize)
				header.Style(s.MarginTop((titleHeight - headerHeight) / 2))
			}
			header.Style(s.Height(headerHeight), s.NoShrink(true)).Children(func() {
				bar := ui.Row().Style(s.Width(s.Fill), s.MaxWidth(t.Metrics.settingsPageWidth), s.Grow(1), s.Padding(0, t.Space(4)), s.Gap(t.Space(2)), s.Align(s.Center))
				if t.Touch {
					bar.Style(s.AlignSelf(s.Center))
				}
				bar.Children(func() {
					if opt.Back != nil {
						back := func() { IconButton(IconChevronLeft, text("back")).OnClick(opt.Back) }
						if opt.BackVisible == nil {
							back()
						} else {
							ui.Show(opt.BackVisible, back)
						}
					}
					title := opt.LiveTitle
					if title == nil {
						title = func() string { return opt.Title }
					}
					titleText := t.TextRole(ui.Text(title), titleRole).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
					if opt.titleInset {
						titleText.Style(s.MarginStart(func() float32 {
							if opt.Back != nil && (opt.BackVisible == nil || opt.BackVisible()) {
								return 0
							}
							return t.Metrics.settingsRowInset
						}))
					}
					if opt.Status != nil {
						ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(opt.Status)
					}
					ui.Box().Style(s.Grow(1), s.MinWidth(0))
					if opt.Actions != nil {
						ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(opt.Actions)
					}
				})
			})
		}
		body := func(view ui.Element) {
			view.TrackScroll(opt.Scroll).Children(func() {
				contentColumn := ui.Column().Style(s.Width(s.Fill), s.MaxWidth(t.Metrics.settingsPageWidth), s.Padding(t.Space(4)), s.Gap(t.Space(6)))
				if t.Touch {
					top := t.Space(4)
					if !hasHeader {
						top = 0
					}
					contentColumn.Style(s.AlignSelf(s.Center), s.Padding(top, t.Space(4), t.Space(6)))
				}
				contentColumn.Children(content)
			})
		}
		if t.Touch && !hasHeader {
			slot := ui.Column().Style(s.Grow(1), s.MinHeight(0))
			margin, top := floatingBarInset(slot)
			slot.Children(func() { body(ui.ScrollView().Style(s.Grow(1), s.MarginTop(margin), s.PaddingTop(top))) })
		} else {
			body(ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)))
		}
	})
}

// SettingSectionOpt 是卡片上方的小标题和下方的说明。
type SettingSectionOpt struct {
	Title, Footer string
	// LiveFooter 是响应式文字说明；返回空串时不占空间。
	LiveFooter func() string
	// FooterContent 绘制自定义页脚。
	FooterContent func()
	// FooterVisible 为假时不挂载自定义页脚。
	FooterVisible func() bool
}

const settingDividerWidth float32 = 1
const settingInputWidth float32 = 56

// SettingSection 以同一细线绘制卡片的内描边和行间分隔。
func SettingSection(opt SettingSectionOpt, rows func()) ui.Element {
	t := GetTheme()
	caption := func(label string) {
		t.TextRole(ui.Text(label), TextCaption).Style(s.FontWeight(s.Medium), s.TextColor(t.Colors.TextSecondary), s.MarginX(t.Metrics.settingsRowInset))
	}
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(2))).Children(func() {
		if opt.Title != "" {
			caption(opt.Title)
		}
		radius := t.Metrics.RadiusLarge
		card := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(settingDividerWidth), s.Radius(radius), s.Background(t.settingsCard), s.Overflow(s.Clip))
		card.Dividers(s.Rule{Width: settingDividerWidth, Color: t.settingsLine}).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Border(r, t.settingsLine, settingDividerWidth, radius)
		}).Children(rows)
		if opt.Footer != "" {
			caption(opt.Footer)
		}
		if opt.LiveFooter != nil {
			ui.DynamicOn(opt.LiveFooter, func(label string) {
				if label != "" {
					caption(label)
				}
			})
		}
		if opt.FooterContent != nil {
			footer := func() {
				ui.Column().Style(s.MinWidth(0), s.Gap(0), s.MarginX(t.Metrics.settingsRowInset)).Children(opt.FooterContent)
			}
			if opt.FooterVisible == nil {
				footer()
			} else {
				ui.Show(opt.FooterVisible, footer)
			}
		}
	})
}

// FormRowOpt 描述设置里的一行。除 Open 与 Switch 可同时使用，其余控件必须互斥。
type FormRowOpt struct {
	InputLabel                string
	SecondInputLabel          string
	SecondText                *ui.Signal[string]
	SecondInput               InputOpt
	RevealPassword, Search    bool
	Title, Description, Error string
	Subtitle                  string // 标题下方单行省略的次要文字。
	DescriptionMaxLines       int    // 大于零时限制说明的行数。
	LiveError                 func() string
	Text, Multiline           *ui.Signal[string]
	Select                    *ui.Signal[string]
	Switch                    *ui.Signal[bool]
	Check                     *ui.Signal[bool]
	CheckMixed                func() bool // 部分选中时显示横线，点击仍选中。
	Open                      func()
	Menu                      []MenuItem
	Link                      string
	Action                    func()
	Body                      func()
	Input                     InputOpt
	Choices                   SelectOpt
	Danger                    bool
	SwitchLabel               string // 分离的开关可用不同的辅助名称。
	PlainAction               bool
	Disabled                  func() bool
	Trailing                  func()
}

// FormRow 按内容种类排版，窄卡片只将文本输入移到标题下。
func FormRow(opt FormRowOpt) ui.Element {
	t := GetTheme()
	kinds := 0
	for _, set := range []bool{opt.Text != nil, opt.Multiline != nil, opt.Select != nil, opt.Switch != nil, opt.Check != nil, opt.Open != nil, opt.Menu != nil, opt.Action != nil, opt.Body != nil, opt.Link != ""} {
		if set {
			kinds++
		}
	}
	if kinds > 1 && !(kinds == 2 && opt.Open != nil && opt.Switch != nil) {
		panic("kit: a form row may have only one control")
	}
	if opt.Open != nil && opt.Switch != nil {
		return splitSettingSwitch(t, opt)
	}
	minHeight := t.Metrics.settingsRowHeight
	if opt.Title != "" && (opt.Subtitle != "" || opt.Description != "" || opt.Error != "") {
		minHeight = t.Metrics.settingsDoubleHeight
	}
	if opt.Text != nil {
		return settingTextRow(t, opt)
	}
	if opt.Body != nil && opt.Title == "" {
		minHeight = t.Metrics.settingsInsetHeight + 2*t.Metrics.cardControlInset
	}
	descUnderTitle := opt.Multiline == nil && opt.Title != "" && opt.Error == "" && opt.Description != ""
	interactive := opt.Open != nil || opt.Menu != nil || opt.Action != nil || opt.Link != ""
	var row ui.Element
	if interactive {
		row = ui.ButtonBase().FocusRing(false).Label(opt.Title).Description(opt.Description)
		styleButtonCursor(row)
		styleSettingsRow(t, row)
		if opt.Link != "" {
			context := ui.Current()
			row.Role(ui.RoleLink).OnClick(func() { context.OpenURL(opt.Link) })
		}
		if opt.Open != nil {
			row.OnClick(opt.Open)
		}
		if opt.Action != nil {
			row.OnClick(opt.Action)
		}
		if opt.Menu != nil {
			MenuButton(row, opt.Menu)
		}
	} else {
		row = ui.Column()
	}
	inset, d := t.Metrics.settingsRowInset, t.Metrics.cardControlInset
	vertical := t.Space(1)
	if descUnderTitle || opt.Subtitle != "" {
		vertical = 0
	}
	if opt.Multiline != nil {
		vertical = (minHeight - t.Typography.UILineHeight) / 2
	} else if opt.Body != nil && opt.Title == "" {
		vertical = d
	}
	row.Style(s.Direction(s.Vertical), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(minHeight), s.Padding(vertical, inset), s.Gap(t.Space(1)), s.Justify(s.Center), s.Align(s.Stretch), s.Radius(0))
	if opt.Disabled != nil {
		row.Disabled(opt.Disabled)
	}
	return row.Children(func() {
		if opt.Title != "" || opt.Select != nil || opt.Switch != nil || opt.Check != nil || opt.Trailing != nil {
			var icon *ui.SVG
			switch {
			case opt.Open != nil:
				icon = IconChevronRight
			case opt.Menu != nil:
				icon = IconChevronDown
			case opt.Link != "":
				icon = IconArrowUpRight
			}
			gap := t.Space(2)
			if icon != nil && opt.Trailing != nil {
				gap = settingChevronGap(t, icon)
			}
			primary := ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(gap))
			trailingOnly := opt.Trailing != nil && icon == nil && opt.Select == nil && opt.Switch == nil && opt.Check == nil
			labelInset := inset - min(d, settingActionTargetInset(t, IconButtonRow))
			if trailingOnly {
				// 标题先缩到零；行尾控件可用到卡片的控件内距。
				primary.Style(s.MarginStart(-labelInset), s.Gap(0), s.Justify(s.End))
			}
			primary.Children(func() {
				if opt.Title != "" {
					ink := t.Colors.Text
					if opt.Danger {
						ink = t.Colors.Danger
					} else if opt.Action != nil && !opt.PlainAction {
						ink = t.Colors.Accent
					}
					label := ui.Column().Style(s.MinWidth(0), s.Gap(0), s.Shrink(1), s.Grow(1))
					if trailingOnly {
						var content ui.Element
						label.Children(func() {
							content = ui.Column().Style(s.MinWidth(0), s.MarginStart(labelInset), s.MarginEnd(gap))
						})
						label = content
					}
					label.Children(func() {
						t.TextRole(ui.Text(opt.Title), TextUI).Style(s.TextColor(ink), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
						if descUnderTitle || opt.Subtitle != "" {
							label.Style(s.Gap(t.Space(1)), s.PaddingY(t.settingTwoLinePadding()))
						}
						if opt.Subtitle != "" {
							RowDescription(opt.Subtitle).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
						}
						if descUnderTitle {
							description := RowDescription(opt.Description).Style(s.MinWidth(0))
							if opt.DescriptionMaxLines > 0 {
								description.Style(s.MaxLines(opt.DescriptionMaxLines))
							} else {
								description.Style(s.BreakAll(true))
							}
						}
					})
				}
				if opt.Trailing != nil {
					trailing := ui.Row().Style(s.Align(s.Center), s.NoShrink(true), s.Gap(t.Space(2)))
					if trailingOnly {
						trailing.Style(s.Width(s.Fit), s.Shrink(1), s.MinWidth(0), s.Justify(s.End))
					}
					trailing.Children(opt.Trailing)
				}
				var control ui.Element
				switch {
				case opt.Select != nil:
					choices := opt.Choices
					choices.Label, choices.ShowLabel, choices.Bordered = opt.Title, false, false
					control = selectControl(opt.Select, choices, true).Style(s.MaxWidth(s.Percent(60)))
				case opt.Switch != nil:
					control = switchControl(opt.Switch, "", true)
				case opt.Check != nil:
					control = checkboxControl(opt.Check, "", true, nil, opt.CheckMixed)
				case icon != nil:
					size := t.RowIcons().Chevron
					settingTrailingIcon(icon, size, t.Colors.TextSecondary)
				}
				if control.Valid() {
					label := opt.Title
					if opt.Switch != nil {
						label = cmp.Or(opt.SwitchLabel, label)
					}
					control.Label(label).Description(opt.Description).Error(opt.Error).OnChange(func() { row.SetChanged() })
					if opt.Disabled != nil {
						control.Disabled(opt.Disabled)
					}
				}
			})
		}
		if opt.Multiline != nil {
			input := opt.Input
			input.Role = InputRoleEmbedded
			area := TextAreaWith(opt.Multiline, input).Lines(3, 12)
			area.Label(cmp.Or(opt.InputLabel, opt.Title))
			area.OnChange(func() { row.SetChanged() })
			if opt.Disabled != nil {
				area.Disabled(opt.Disabled)
			}
		}

		if opt.Body != nil {
			ui.Column().Style(s.MinWidth(0), s.Width(s.Fill), s.Gap(t.Space(2))).Children(opt.Body)
		}
		if opt.Error != "" {
			FieldMessage(MessageError, opt.Error)
		} else if opt.Description != "" && !descUnderTitle {
			description := FieldMessage(MessageDescription, opt.Description)
			if opt.DescriptionMaxLines > 0 {
				description.Style(s.MaxLines(opt.DescriptionMaxLines))
			}
		}
	})
}

// Stepper 用行级加减按钮调整整数，达到上下限时禁用对应按钮。
func Stepper(value *ui.Signal[int], min, max int, suffix ...string) ui.Element {
	unit := ""
	if len(suffix) > 0 {
		unit = suffix[0]
	}
	return stepper(value, min, max, func(v int) string { return strconv.Itoa(v) + unit })
}

// StepperOptions 以加减按钮在有限档位间调整，值是当前档位的下标。
func StepperOptions(value *ui.Signal[int], labels []string) ui.Element {
	return stepper(value, 0, len(labels)-1, func(v int) string { return labels[v] })
}

func stepper(value *ui.Signal[int], min, max int, label func(int) string) ui.Element {
	t := GetTheme()
	end := settingActionTargetInset(t, iconButtonStepper)
	row := ui.Row().Style(s.Align(s.Center), s.Shrink(1), s.MinWidth(0), s.Gap(t.Space(1)), s.MarginEnd(end-t.Metrics.settingsRowInset))
	return row.Children(func() {
		button := func(icon *ui.SVG, label string, delta int, disabled func() bool) {
			settingsActionButton(t, icon, label, IconButtonOpt{Size: iconButtonStepper}).Disabled(disabled).OnClick(func() {
				value.Set(value.Peek() + delta)
				row.SetChanged()
			})
		}
		button(IconMinus, "−", -1, func() bool { return value.Get() <= min })
		ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
			t.TextRole(ui.Text(func() string { return label(value.Get()) }), TextUI).Style(s.Font(t.Typography.MonoFont), s.MinWidth(t.Space(8)+t.Space(2)), s.Width(s.Fill), s.TextAlign(s.Center), s.BreakAll(true))
		})
		button(IconPlus, "+", 1, func() bool { return value.Get() >= max })
	})
}

// SettingNoticeLink 绘制卡片下方带操作的警告说明。
func SettingNoticeLink(message, link string, action func()) {
	t := GetTheme()
	ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
		FieldMessage(MessageDescription, message)
		LinkWithRole(link, TextCaption).OnClick(action)
	})
}

// styleSettingsRow 使用卡片裁剪悬停底色，并沿同一条边显示键盘焦点。
func styleSettingsRow(t Theme, row ui.Element) {
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if p.Disabled() {
			return
		}
		switch {
		case p.Pressed():
			p.Fill(r, t.Colors.ActiveOverlay, 0)
		case p.Hovered():
			p.Fill(r, t.Colors.HoverOverlay, 0)
		}
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if row.FocusVisible() && !p.Disabled() {
			p.Border(r, t.Colors.BorderFocused, 1, t.Metrics.RadiusLarge)
		}
	})
}

// settingIconEndGap 是 24 点图标视框右缘与描边之间的空白。
func settingIconEndGap(icon *ui.SVG, size float32) float32 {
	switch icon {
	case IconChevronRight:
		return size * 8.25 / 24
	case IconChevronDown:
		return size * 5.25 / 24
	case IconArrowUpRight:
		return size * 6.25 / 24
	default:
		return 0
	}
}

func settingTrailingIcon(icon *ui.SVG, size float32, ink s.Color) ui.Element {
	return ui.Icon(icon).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(ink), s.MarginEnd(-settingIconEndGap(icon, size)))
}

// settingChevronGap 对齐文字末尾到箭头描边的距离。
func settingChevronGap(t Theme, icon *ui.SVG) float32 {
	return t.Space(2) - settingIconEndGap(icon, t.RowIcons().Chevron)
}

// SettingValue 绘制正文字号的次要色行尾值。
func SettingValue(value string) ui.Element {
	t := GetTheme()
	return t.TextRole(ui.Text(value), TextUI).Style(s.TextColor(t.Colors.TextSecondary), s.SingleLine(true), s.Ellipsis("…"))
}

// splitSettingSwitch 保持详情入口和即时开关为两个独立的点击目标。
func splitSettingSwitch(t Theme, opt FormRowOpt) ui.Element {
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch))
	return row.Children(func() {
		FormRow(FormRowOpt{Title: opt.Title, Subtitle: opt.Subtitle, Description: opt.Description, DescriptionMaxLines: opt.DescriptionMaxLines, Action: opt.Open, PlainAction: true}).Style(s.Width(0), s.Grow(1), s.Shrink(1))
		ui.Box().Style(s.Width(settingDividerWidth), s.NoShrink(true), s.Background(t.settingsLine))
		ui.Row().Style(s.PaddingX(t.Metrics.settingsRowInset), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			control := switchControl(opt.Switch, "", true).Label(cmp.Or(opt.SwitchLabel, opt.Title)).OnChange(func() { row.SetChanged() })
			if opt.Disabled != nil {
				control.Disabled(opt.Disabled)
			}
		})
	})
}

// settingTwoLinePadding 给标题和一行说明上下留相等空间。
func (t Theme) settingTwoLinePadding() float32 {
	return (t.Metrics.settingsDoubleHeight - t.Typography.UILineHeight - t.Typography.CaptionLineHeight - t.Space(1)) / 2
}

// settingTextRow 按卡片宽度切换单行输入的底色、排布和标签，不重建输入控件。
func settingTextRow(t Theme, opt FormRowOpt) ui.Element {
	const narrowWidth = 476
	m, ty := t.Metrics, t.Typography
	inset, d := m.settingsRowInset, m.cardControlInset
	row := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Center))
	size := row.Size()
	narrow := func() bool { return size.Get().Width < narrowWidth }
	paired, named := opt.SecondText != nil, opt.Title != ""
	height := t.Metrics.settingsInsetHeight
	errorText := func() string {
		if opt.LiveError != nil {
			return opt.LiveError()
		}
		return opt.Error
	}
	message := func() string { return cmp.Or(errorText(), opt.Description) }
	hasMessage := func() bool { return message() != "" }
	wideHeight, widePadding := height+2*d, d
	if !paired && (opt.RevealPassword || opt.Trailing != nil) {
		// 带行尾图标的单行输入与普通设置行共用高度。
		wideHeight = max(wideHeight, m.settingsRowHeight)
		widePadding = min(d, settingActionTargetInset(t, IconButtonRow))
	}
	row.Style(s.Padding(widePadding, d), s.MinHeight(wideHeight), s.When(narrow, s.MinHeight(m.settingsRowHeight), s.Padding(0, d, 0, inset)))
	if named || paired {
		row.Style(s.When(narrow, s.MinHeight(m.settingsDoubleHeight)))
	}
	row.Style(s.When(func() bool { return narrow() && (named || hasMessage()) }, s.PaddingY(t.settingTwoLinePadding())))
	if opt.Trailing == nil && !opt.Search && !opt.RevealPassword {
		row.Style(s.When(narrow, s.PaddingEnd(inset)))
	}
	if opt.Disabled != nil {
		row.Disabled(opt.Disabled)
	}
	return row.Children(func() {
		var first *ui.TextInputElement
		var focused ui.Signal[bool]
		row.OnClick(func() {
			if narrow() && !opt.Input.ReadOnly {
				first.Focus()
			}
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)), s.MinWidth(0)).Children(func() {
			fields := ui.Row().Style(s.MinWidth(0), s.Grow(1), s.Align(s.Center), s.Gap(t.Space(2)), s.When(narrow, s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(0)))
			fields.Children(func() {
				if named {
					title := func() {
						t.TextRole(ui.Text(opt.Title), TextUI).Style(s.MarginStart(inset-d), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.When(narrow,
							s.MarginStart(0), s.MarginBottom(t.Space(1)), s.Grow(0), s.FontSize(ty.CaptionSize), s.FixedLineHeight(ty.CaptionLineHeight)), s.TextColor(func() s.Color {
							if !narrow() {
								return t.Colors.Text
							}
							if errorText() != "" || opt.Input.Invalid || opt.Input.DynamicInvalid != nil && opt.Input.DynamicInvalid() {
								return t.Colors.Danger
							}
							if focused.Get() {
								return t.Colors.Accent
							}
							return t.Colors.TextSecondary
						}))
					}
					if opt.Subtitle == "" {
						title()
					} else {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
							title()
							RowDescription(opt.Subtitle).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.MarginStart(inset-d), s.When(narrow, s.MarginStart(0)))
						})
					}
				}
				pair := ui.Row().Style(s.Align(s.Center), s.MinWidth(0), s.Grow(1), s.Gap(t.Space(2)), s.When(narrow, s.Direction(s.Vertical), s.Align(s.Stretch), s.Grow(0), s.Gap(0)))
				if named {
					pair.Style(s.Width(s.Percent(settingInputWidth)), s.Grow(0), s.When(narrow, s.Width(s.Fill)))
				}
				pair.Children(func() {
					fieldHeight := m.settingsRowHeight
					if paired {
						fieldHeight = m.settingsDoubleHeight / 2
					} else if named || opt.Error != "" || opt.LiveError != nil || opt.Description != "" {
						fieldHeight = ty.UILineHeight
					}
					field := func(value *ui.Signal[string], label string, input InputOpt, trailing float32) *ui.TextInputElement {
						input.Role, input.settingFlat = inputRoleSetting, narrow
						el := textInputWith(value, input, m.IconRow, trailing)
						el.Label(cmp.Or(label, input.Placeholder)).Style(s.Height(height), s.Grow(1), s.MinWidth(0), s.When(narrow, s.Grow(0), s.Width(s.Fill), s.CaretColor(t.Colors.Accent)))
						el.Style(s.Height(func() float32 {
							if !narrow() {
								return height
							}
							if !named && !paired && !hasMessage() {
								return m.settingsRowHeight
							}
							return fieldHeight
						}))
						el.OnChange(func() { row.SetChanged() })
						return el
					}
					input := opt.Input
					invalid := input.DynamicInvalid
					input.DynamicInvalid = func() bool { return errorText() != "" || invalid != nil && invalid() }
					if opt.Search {
						input.Leading = IconSearch
					}
					label := cmp.Or(opt.InputLabel, opt.Title)
					switch {
					case opt.Search:
						clear := t.IconButtonStyle(IconButtonRow)
						offset := (height - clear.Target) / 2
						radius := t.NestedRadius(m.Radius, (height-clear.Surface)/2)
						wide := func() bool { return !narrow() }
						first = field(opt.Text, label, input, clear.Target+max(0, offset))
						IconButtonWith(IconX, text("clearSearch"), IconButtonOpt{Size: IconButtonRow, nestedRadius: &radius, nestedFace: wide}).KeepFocus().Hidden(func() bool { return opt.Text.Get() == "" }).
							Style(s.Position(s.Absolute), s.InsetEnd(0), s.Top(0), s.Bottom(0), s.Height(s.Auto), s.When(wide, s.InsetEnd(offset))).
							OnClick(func() { opt.Text.Set(""); row.SetChanged() })
					default:
						first = field(opt.Text, label, input, 0)
					}
					first.Description(opt.Description).Error(errorText).OnFocus(focused.Set)

					if paired {
						// 两个输入各占半行，文字向中间靠拢。
						nameInset := fieldHeight - ty.UILineHeight - t.Space(1)
						valueInset := fieldHeight - ty.CaptionLineHeight - t.Space(1)
						first.Style(s.When(narrow, s.PaddingTop(nameInset)))
						field(opt.SecondText, opt.SecondInputLabel, opt.SecondInput, 0).Style(s.When(narrow, s.PaddingBottom(valueInset), s.TextColor(t.Colors.TextSecondary)))
					}
				})
			})
			if opt.Trailing != nil || opt.RevealPassword {
				tools := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.MarginEnd(inset-d))
				if named && opt.RevealPassword {
					slot := min(t.IconButtonStyle(IconButtonRow).Target, m.RowHeight)
					tools.Style(s.When(narrow, s.MarginY(-max(0, slot-ty.UILineHeight-ty.CaptionLineHeight-t.Space(1))/2)))
				}
				tools.Children(func() {
					if opt.Trailing != nil {
						opt.Trailing()
					}
					if opt.RevealPassword {
						var revealed ui.Signal[bool]
						first.Password(func() bool { return !revealed.Get() })
						buttonLabel := func() string {
							if revealed.Get() {
								return text("hidePassword")
							}
							return text("showPassword")
						}
						settingIconButton(IconEye, buttonLabel(), func() *ui.SVG {
							if revealed.Get() {
								return IconEyeOff
							}
							return IconEye
						}).Label(buttonLabel).KeepFocus().OnClick(func() { revealed.Set(!revealed.Peek()) })
					}
				})
			}
		})
		ui.DynamicOn(message, func(message string) {
			if message == "" {
				return
			}
			kind := MessageDescription
			if ui.Untrack(errorText) != "" {
				kind = MessageError
			}
			description := FieldMessage(kind, message).Style(s.MarginTop(t.Space(1)), s.MarginStart(func() float32 {
				if narrow() {
					return 0
				}
				start := inset - d
				if named {
					start += (size.Get().Width - 2*d) * (1 - settingInputWidth/100)
				}
				return start
			}), s.MarginEnd(inset-d))
			if kind == MessageDescription && opt.DescriptionMaxLines > 0 {
				description.Style(s.MaxLines(opt.DescriptionMaxLines))
			}
		})
	})
}

// SettingCheckmark 标识设置卡片中已选中的项目。
func SettingCheckmark() ui.Element {
	t := GetTheme()
	return ui.Icon(IconCheck).Style(s.Width(t.Metrics.IconRow), s.Height(t.Metrics.IconRow), s.TextColor(t.Colors.Accent), s.NoShrink(true))
}
