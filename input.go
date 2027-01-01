package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// InputRole 决定输入框由自己还是由所在容器绘制边界。
type InputRole string

const (
	InputRoleField    InputRole = "field"    // 表单字段，默认。
	InputRoleUtility  InputRole = "utility"  // 搜索和工具栏。
	InputRoleEmbedded InputRole = "embedded" // 边界由所在容器绘制。
	inputRoleSetting  InputRole = "setting"
)

// InputOpt 设置输入框的提示、状态和外观。
type InputOpt struct {
	Placeholder string
	Role        InputRole
	// Invalid 和 DynamicInvalid 任一为真时显示错误状态。
	Invalid        bool
	DynamicInvalid func() bool
	// ReadOnly 显示可选中复制的值，保留留白与键盘焦点标记。
	ReadOnly bool
	// Borderless 在未设置 Role 时等同 InputRoleEmbedded。
	Borderless bool
	// Leading 是内置的前缀图标。
	Leading             *ui.SVG
	Password, AutoFocus bool
	OnSubmit            func()
	settingFlat         func() bool
}

// TextInput 创建普通单行输入。
func TextInput(value *ui.Signal[string]) *ui.TextInputElement {
	return TextInputWith(value, InputOpt{})
}

// TextInputWith 创建单行输入并保留原生编辑接口。
func TextInputWith(value *ui.Signal[string], opt InputOpt) *ui.TextInputElement {
	return textInputWith(value, opt, IconSizeDefault, 0)
}

// textInputWith 按角色布局单行输入，预留图标和尾部操作的空间。
func textInputWith(value *ui.Signal[string], opt InputOpt, iconSize, trailing float32) *ui.TextInputElement {
	t := GetTheme()
	input := ui.TextInputBase(value).Placeholder(opt.Placeholder).ReadOnly(opt.ReadOnly).Password(opt.Password)
	if opt.AutoFocus {
		input.AutoFocus()
	}
	if opt.OnSubmit != nil {
		input.OnSubmit(opt.OnSubmit)
	}
	if opt.inputRole() != InputRoleEmbedded {
		input.Style(s.Height(t.inputHeight()))
	}
	inputStyle(t, input.Element, opt, 0, iconSize, trailing, value)
	return input
}

// SearchFieldOpt 指定搜索提示和打开时是否主动聚焦。
type SearchFieldOpt struct {
	Placeholder string
	FocusOnOpen bool
	OnClear     func() // 非空时始终显示清除按钮，清空输入后调用。
}

// SearchField 绘制带放大镜和清除操作的搜索框，返回输入控件供注册键盘操作。
func SearchField(query *ui.Signal[string], opts ...SearchFieldOpt) *ui.TextInputElement {
	var opt SearchFieldOpt
	if len(opts) > 0 {
		opt = opts[0]
	}
	if opt.Placeholder == "" {
		opt.Placeholder = text("search")
	}
	t := GetTheme()
	height := t.inputHeight()
	clear := t.IconButtonStyle(IconButtonRow)
	slot := clear.Target
	// 热区仍用图标按钮的规格；底色在框内等距，触控保留 44pt 点击区。
	offset := (height - slot) / 2
	faceInset := (height - clear.Surface) / 2
	radius := t.NestedRadius(t.Metrics.Radius, faceInset)
	var input *ui.TextInputElement
	ui.Row().Style(s.Height(height), s.Grow(1), s.MinWidth(0), s.Align(s.Center)).Children(func() {
		input = textInputWith(query, InputOpt{Role: InputRoleUtility, Placeholder: opt.Placeholder, Leading: IconSearch}, t.Metrics.IconRow, slot+offset)
		input.Label(opt.Placeholder).Style(s.Width(s.Fill), s.MinWidth(0))
		if opt.FocusOnOpen {
			input.AutoFocus()
		}
		ui.Show(func() bool { return opt.OnClear != nil || query.Get() != "" }, func() {
			IconButtonWith(IconX, text("clearSearch"), IconButtonOpt{Size: IconButtonRow, nestedRadius: &radius}).Style(s.Position(s.Absolute), s.InsetEnd(offset), s.Top(offset)).KeepFocus().OnClick(func() {
				query.Set("")
				input.SetChanged()
				if opt.OnClear != nil {
					opt.OnClear()
				}
			})
		})
	})
	return input
}

// TextArea 创建普通多行输入。
func TextArea(value *ui.Signal[string]) *ui.TextAreaElement {
	return TextAreaWith(value, InputOpt{})
}

// TextAreaWith 默认显示两至八行，嵌入型从一行起；调用 Lines 可指定其他范围。
func TextAreaWith(value *ui.Signal[string], opt InputOpt) *ui.TextAreaElement {
	t := GetTheme()
	minLines := 2
	if opt.inputRole() == InputRoleEmbedded {
		minLines = 1
	}
	input := ui.TextAreaBase(value).Placeholder(opt.Placeholder).ReadOnly(opt.ReadOnly).Lines(minLines, 8)
	inputStyle(t, input.Element, opt, t.Space(1), IconSizeDefault, 0, nil)
	return input
}

func (opt InputOpt) inputRole() InputRole {
	if opt.Role != "" {
		return opt.Role
	}
	if opt.Borderless {
		return InputRoleEmbedded
	}
	return InputRoleField
}

var inputInsets = make(map[ui.Element]float32)

// inputChrome 统一有边界的编辑框和选择器的底色、边线与交互反馈。
func inputChrome(t Theme, e ui.Element, role InputRole, invalid, focused func() bool) (base, hover s.Color) {
	base, border := t.Colors.Input, t.Colors.Border
	if role == InputRoleUtility {
		base, border = t.Colors.Inset, s.Transparent
	} else if role == inputRoleSetting {
		base, border = t.settingsPage, s.Transparent
	}
	hover = t.Colors.HoverOverlay.Over(base)
	e.FocusRing(false).Style(s.Radius(t.Metrics.Radius), s.Background(base), s.Hover(s.Background(hover)), s.BorderWidth(1), s.BorderColor(func() s.Color {
		if invalid != nil && invalid() {
			return t.Colors.Danger
		}
		if role != inputRoleSetting && t.Style.FocusOutside && !t.Touch && e.FocusVisible() {
			return border
		}
		if e.Focused() || focused != nil && focused() {
			return t.Colors.BorderFocused
		}
		return border
	}))
	return base, hover
}

// inputStyle 通过原生绘制保留编辑、密码、选区与输入法；渐隐只覆盖文字末端。
func inputStyle(t Theme, e ui.Element, opt InputOpt, vertical, iconSize, trailing float32, value *ui.Signal[string]) {
	// 1. 应用文字角色以及当前输入边线。
	role := opt.inputRole()
	invalid := func() bool { return opt.Invalid || opt.DynamicInvalid != nil && opt.DynamicInvalid() }
	t.TextRole(e, TextUI).Style(s.TextColor(t.Colors.Text), s.PlaceholderColor(t.Colors.TextTertiary))
	e.FocusRing(false)
	if opt.Invalid || opt.DynamicInvalid != nil {
		e.Invalid(invalid)
	}
	pad, edge := t.ControlInset(), float32(1)
	if role == inputRoleSetting {
		pad = t.Metrics.settingsRowInset - t.Metrics.cardControlInset - edge
		e.Style(s.PlaceholderColor(t.Colors.TextSecondary))
	}
	var base, hover s.Color
	switch {
	case role == InputRoleEmbedded:
		pad, edge, vertical = 0, 0, 0
		e.Style(s.Background(s.Transparent), s.BorderWidth(0))
	case opt.ReadOnly && role != inputRoleSetting:
		e.Style(s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(func() s.Color {
			if e.FocusVisible() && !t.Style.FocusOutside {
				return t.Colors.BorderFocused
			}
			return s.Transparent
		}), s.Radius(t.Metrics.Radius))
	default:
		base, hover = inputChrome(t, e, role, invalid, nil)
	}
	// 2. 图标和按钮预留独立空间，原生输入按内距裁掉滚动文字。
	leading := pad
	if opt.Leading != nil {
		leading += iconSize + t.Space(2)
	}
	trailing = max(pad, trailing-edge)
	e.Style(s.Padding(vertical, trailing, vertical, leading))
	if flat := opt.settingFlat; flat != nil {
		flatLeading := leading - pad
		flatStyle := s.Of(s.Background(s.Transparent), s.Hover(s.Background(s.Transparent)), s.BorderWidth(0), s.Radius(0), s.Padding(0, max(0, trailing-pad), 0, flatLeading))
		e.Style(s.When(flat, flatStyle))
	}
	inputInsets[e] = edge + leading
	ui.OnCleanup(func() { delete(inputInsets, e) })

	// 3. 仅在未聚焦且文字溢出时，用同色渐变覆盖文字区域。
	fade := t.Touch && value != nil && base.A == 255
	var overflow *ui.Memo[bool]
	if fade {
		c := ui.Current()
		size := e.Size()
		font := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize))
		overflow = ui.NewMemo(func() bool {
			width := size.Get().Width - 2*edge - leading - trailing
			return (opt.settingFlat == nil || !opt.settingFlat()) && !e.Focused() && width > 0 && c.ShapeText(value.Get(), font, 0).Width > width
		})
		ui.Effect(func() { overflow.Get(); e.Repaint() })
	}
	outsideFocus := t.Style.FocusOutside && !t.Touch && role != InputRoleEmbedded && role != inputRoleSetting
	var invalidState *ui.Memo[bool]
	if outsideFocus {
		invalidState = ui.NewMemo(invalid)
		ui.Effect(func() { invalidState.Get(); e.Repaint() })
	}
	if opt.Leading != nil || fade || outsideFocus {
		e.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if opt.Leading != nil {
				inset := edge + pad
				if opt.settingFlat != nil && opt.settingFlat() {
					inset = 0
				}
				p.Icon(opt.Leading, ui.Rect{X: r.X + inset, Y: r.Center().Y - iconSize/2, W: iconSize, H: iconSize}, t.Colors.TextSecondary)
			}
			if fade && overflow.Peek() {
				fill := base
				if p.Hovered() && !p.Disabled() {
					fill = hover
				}
				width := min(t.Space(5), max(0, r.W-2*edge-leading-trailing))
				end := r.X + r.W - edge - trailing
				p.FillGradient(ui.Rect{X: end - width, Y: r.Y + edge, W: width, H: r.H - 2*edge}, ui.LinearGradient{From: fill.Alpha(0), To: fill, Angle: 90}, 0)
			}
			if outsideFocus && e.FocusVisible() && !p.Disabled() && !invalidState.Peek() {
				paintFocusRing(p, r, &t, t.Metrics.Radius)
			}
		})
	}
}

// ToolbarInput 提供工具栏里的工具型输入，保留原生编辑和提交事件。
func ToolbarInput(value *ui.Signal[string], opts ...InputOpt) *ui.TextInputElement {
	var opt InputOpt
	if len(opts) > 0 {
		opt = opts[0]
	}
	if opt.Role == "" {
		opt.Role = InputRoleUtility
	}
	input := TextInputWith(value, opt)
	input.Style(s.Grow(1), s.MinWidth(0))
	return input
}
