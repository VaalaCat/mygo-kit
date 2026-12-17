package kit

import (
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

// settingPageMaxWidth 是 SettingPage 内容区的最大宽度。
const settingPageMaxWidth = 720

// FieldOpt 是表单字段的标签、说明和错误；说明和错误都为空时控件下方不留空。
type FieldOpt struct {
	Label, Description, Error string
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
		element.Description(opt.Description).Error(opt.Error)
		// 3. 说明和错误在控件下方，错误优先。
		switch {
		case opt.Error != "":
			FieldMessage(MessageError, opt.Error)
		case opt.Description != "":
			FieldMessage(MessageDescription, opt.Description)
		}
	})
}

// FieldMessage 创建一行 12/16 的说明、警告或错误文字，颜色由 kind 决定，可换行。
func FieldMessage(kind MessageKind, text string) ui.Element {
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

// InlineHint 创建列表里的一行次要提示，用于加载中或空列表；loading 为真时行首显示转圈，message 为空时用库内置的「加载中」。
func InlineHint(message string, loading bool) ui.Element {
	return InlineHintWith(message, loading, InlineHintOpt{})
}

// InlineHintWith 同 InlineHint，按 opt 指定左对齐线。
func InlineHintWith(message string, loading bool, opt InlineHintOpt) ui.Element {
	// 1. 一行 28 高，文字左对齐线默认与列表行的文字起点一致（12）。
	t := GetTheme()
	inset := opt.Inset
	if inset == 0 && !opt.Flush {
		inset = t.Space(3)
	}
	if message == "" && loading {
		message = text("loading")
	}

	return ui.Row().Style(s.Height(t.Metrics.ControlHeight), s.NoShrink(true), s.Padding(0, inset), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		if loading {
			Spinner(IconSizeDefault)
		}

		t.TextRole(ui.Text(message).Style(s.SingleLine(true), s.Shrink(1)), TextCaption).Style(s.TextColor(t.Colors.TextTertiary))
	})
}

// SettingsHeaderHeight 让设置导航和正文页头为操作按钮上下各留至少 6 点。
func (t Theme) SettingsHeaderHeight() float32 {
	// 1. 为普通控件留白，并保留自定义的更高栏高。
	return max(t.Metrics.TabBarHeight, t.Metrics.ControlHeight+t.Space(3))
}

// SettingPage 创建设置页：右侧是 actions，内容区在页头下方滚动，页头始终可见；
// 桌面内容靠左，触控内容居中，末行留出底部安全区。
func SettingPage(title string, actions, content func()) ui.Element {
	// 1. 标题栏不随内容滚动，标题文字起点与内容左边距同在 16。
	t := GetTheme()

	background, headerBackground := t.Colors.Grouped, t.Colors.TabBar
	page := ui.Column().Style(s.Grow(1), s.Gap(0), s.Background(background))
	return page.Children(func() {
		if !t.Touch || title != "" || actions != nil {
			header := ui.Row().Style(s.Padding(0, t.Space(2), 0, t.Space(4)), s.Gap(t.Space(3)), s.Align(s.Center), s.Background(headerBackground))

			if !t.Touch {
				stylePanelTopBar(header, ui.Element{}, nil, nil)
			}
			header.Style(s.Height(t.SettingsHeaderHeight()), s.NoShrink(true)).Children(func() {
				t.TextRole(ui.Text(title).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1), s.Shrink(1)), TextUI)

				if actions != nil {
					ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(3)), s.Align(s.Center)).Children(actions)
				}
			})
		}
		// 2. 触控内容水平居中，底部跟随系统导航栏和键盘。
		var view ui.Element
		if t.Touch {
			slot := ui.Column().Style(s.Grow(1), s.MinHeight(0))
			margin, top := floatingBarInset(slot)
			slot.Children(func() {
				view = ui.ScrollView().Style(s.Grow(1), s.MarginTop(margin), s.PaddingTop(top))
			})
		} else {
			view = ui.ScrollView().Style(s.Grow(1))
		}
		view.Children(func() {
			column := ui.Column().Style(s.MaxWidth(settingPageMaxWidth), s.Padding(t.Space(4)), s.Gap(t.Space(4)))
			if t.Touch {
				const touchSettingsWidth = 640
				// MyGo 已将贴底滚动视口和滚动范围同时延长一个底部安全区。
				column.Style(s.Gap(0), s.AlignSelf(s.Center), s.Width(s.Fill), s.MaxWidth(touchSettingsWidth), s.Padding(0, t.Space(4), t.Space(6)))
			}
			column.Children(content)
		})
	})
}

// SettingSection 创建设置小节：标题和设置项共用左边距，行间由小节绘制分隔线。
func SettingSection(title string, rows func(), actions ...func()) ui.Element {
	// 1. 标题与第一行相距 8，行间没有额外间距。
	t := GetTheme()

	return ui.Column().Style(s.Gap(t.Space(2))).Children(func() {
		header := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center))
		if t.Touch {
			header.Style(s.Padding(t.Metrics.SectionTop, t.Space(4), 0))
		}
		header.Children(func() {
			label := ui.Text(title).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1))
			if t.Touch {
				t.TextRole(label, TextSection).Style(s.TextColor(t.Colors.TextSecondary))
			} else {
				t.TextRole(label, TextTitle)
			}
			for _, action := range actions {
				action()
			}
		})
		// 2. 触控分组内缩行与行间线，末行不追加分隔线。
		group := ui.Column().Style(s.Gap(0))
		if t.Touch {
			group.Style(s.Radius(t.NestedRadius(t.Space(4), 0)), s.Background(t.Colors.Panel), s.Overflow(s.Clip), s.Padding(0, t.Space(4)))
			group.Children(func() {
				WithListSeparators(ui.Column().Style(s.Gap(0))).Children(func() {
					root := ui.Current().Root()
					previous := windowThemes[root]
					groupTheme := t
					groupTheme.Metrics.HighlightInset = 0
					windowThemes[root] = &groupTheme
					defer func() { windowThemes[root] = previous }()
					rows()
				})
			})
		} else {
			WithListSeparators(group).Children(rows)
		}
	})
}

// FormKind 决定表单控件的排列方式。
type FormKind uint8

const (
	FormKindValue     FormKind = iota // 短值、开关或操作按钮。
	FormKindText                      // 单行或多行文本输入。
	FormKindSegmented                 // 至多五项的分段选择，更多选项使用普通值行。
)

// FormRowOpt 由控件种类选择排法，控件自行绑定值与校验。
type FormRowOpt struct {
	Value              *ui.Signal[string] // 非空时使用 Select 配置，替代自定义 Control。
	Select             SelectOpt
	Title, Description string
	Kind               FormKind
	Control            func()
}

// FormRow 在桌面左右排布；触控下输入独占行宽，短值靠右。
func FormRow(opt FormRowOpt) ui.Element {
	t := GetTheme()
	title, description, control := opt.Title, opt.Description, opt.Control
	if opt.Value != nil {
		choices := opt.Select
		choices.Label = title
		choices.ShowLabel = true
		if opt.Kind == FormKindSegmented && canSegment(choices) {
			if len(choices.Options) < 5 {
				return formSegments(t, opt.Value, choices)
			}
			// 五段等宽，按最长标签和实际容器宽度决定是否平铺。
			maxLabel := float32(0)
			font := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize))
			for _, choice := range choices.Options {
				maxLabel = max(maxLabel, ui.ShapeText(choice.Label, font, 0).Width)
			}
			required := float32(len(choices.Options)) * max(t.Metrics.MinTargetSize, maxLabel+2*t.ControlInset())
			host := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
			size := host.Size()
			return host.Children(func() {
				ui.DynamicOn(func() bool { return size.Get().Width >= required }, func(fits bool) {
					var row ui.Element
					if fits {
						row = formSegments(t, opt.Value, choices)
					} else {
						opt.Kind = FormKindValue
						row = FormRow(opt)
					}
					row.OnChange(func() { host.SetChanged() })
				})
			})
		}
		row := Select(opt.Value, choices).Style(s.Width(s.Fill), s.AlignSelf(s.Stretch))
		if t.Touch {
			row.Style(s.Height(t.Metrics.RowHeight), s.Padding(0, t.Metrics.HighlightInset))
		}
		return row
	}
	if t.Touch && opt.Kind == FormKindText {
		return ui.Column().Style(s.Padding(t.Space(3), 0), s.Gap(t.Metrics.FieldGap), s.Align(s.Stretch)).Children(func() {
			if title != "" {
				RowDescription(title)
			}
			// 只在本行创建输入控件时应用分组内嵌外观。
			root := ui.Current().Root()
			previous := windowThemes[root]
			embedded := t
			embedded.formInput = true
			windowThemes[root] = &embedded
			defer func() { windowThemes[root] = previous }()
			control()
			if description != "" {
				RowDescription(description)
			}
		})
	}
	if t.Touch {
		return ui.Column().Style(s.MinHeight(t.Metrics.HeaderHeight), s.Padding(t.Space(3), 0), s.Gap(t.Metrics.FieldGap), s.Justify(s.Center)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
				RowTitle(title).Style(s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.Shrink(1), s.MinWidth(0))
				ui.Row().Style(s.MaxWidth(s.Percent(60)), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.End)).Children(control)
			})
			if description != "" {
				RowDescription(description).Style(s.Width(s.Fill))
			}
		})
	}
	// 2. 桌面模式下说明与标题同列，右侧控件保持原宽。
	return ui.Row().Style(s.MinHeight(t.Metrics.HeaderHeight), s.Padding(t.Space(2), 0), s.Gap(t.Space(4)), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() {
			RowTitle(title)
			if description != "" {
				RowDescription(description)
			}
		})

		if opt.Kind == FormKindText {
			const fieldMinWidth = 240
			ui.Column().Style(s.Grow(1), s.MinWidth(fieldMinWidth), s.Align(s.Stretch)).Children(control)
		} else {
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(2)), s.Justify(s.End), s.Align(s.Center)).Children(func() {
				root := ui.Current().Root()
				previous := windowThemes[root]
				valueTheme := t
				valueTheme.formValue = true
				windowThemes[root] = &valueTheme
				defer func() { windowThemes[root] = previous }()
				control()
			})
		}
	})
}

// Stepper 用行级加减按钮调整整数，达到上下限时禁用对应按钮。
func Stepper(value *ui.Signal[int], min, max int, suffix ...string) ui.Element {
	t := GetTheme()
	unit := ""
	if len(suffix) > 0 {
		unit = suffix[0]
	}
	row := ui.Row().Style(s.Align(s.Center), s.NoShrink(true))
	return row.Children(func() {
		button := func(icon *ui.SVG, label string, delta int, disabled func() bool) {
			IconButtonWith(icon, label, IconButtonOpt{Size: IconButtonRow}).Disabled(disabled).OnClick(func() { value.Set(value.Peek() + delta); row.SetChanged() })
		}
		button(IconMinus, "−", -1, func() bool { return value.Get() <= min })
		t.TextRole(ui.Text(func() string { return strconv.Itoa(value.Get()) + unit }), TextUI).Style(s.Font(t.Typography.MonoFont), s.MinWidth(t.Space(8)+t.Space(2)), s.TextAlign(s.Center), s.SingleLine(true))
		button(IconPlus, "+", 1, func() bool { return value.Get() >= max })
	})
}
