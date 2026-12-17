package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// InputOpt 设置输入框的提示、状态和外观变体；零值就是普通的可编辑输入。
type InputOpt struct {
	Placeholder string
	// Invalid 让边线显示危险色，优先于焦点色。
	Invalid bool
	// ReadOnly 把输入显示成一段可选中复制的值：没有边线、没有底色，文字起点和 28 高与普通输入一致（字段对齐不变），
	// 不随焦点和悬停变化，键盘聚焦仍有焦点环；需要「看起来可编辑」时不要用它。放进 Field 作为只读字段的正文。
	ReadOnly bool
	// Borderless 去掉边框、底色、内边距和焦点环，用于侧栏搜索、输入区这类由所在容器决定外观的输入。
	Borderless bool
	// Leading 是输入框左侧的前缀图标，14，次要色；文字区从图标右侧开始，滚动的长文字被裁在图标之外。
	Leading *ui.SVG
}

// TextInput 创建单行输入，返回原生元素以设置提示和键盘处理；等于零值 InputOpt 的 TextInputWith。
func TextInput(value *ui.Signal[string]) *ui.TextInputElement {
	// 1. 普通输入没有额外选项。
	return TextInputWith(value, InputOpt{})
}

// TextInputWith 创建 28 高的单行输入，文字在高度内垂直居中。
func TextInputWith(value *ui.Signal[string], opt InputOpt) *ui.TextInputElement {
	// 1. 复用原生输入状态并应用统一样式，单行输入不写竖向内边距。
	t := GetTheme()

	input := ui.TextInputBase(value).Placeholder(opt.Placeholder).ReadOnly(opt.ReadOnly)
	e := input.Style(s.Height(t.Metrics.ControlHeight))
	inputStyle(&t, e, opt, 0)
	if t.Touch {
		size := e.Size()
		font := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize))
		inset := inputInsets[e]
		ui.Effect(func() {
			width := size.Get().Width
			if e.Focused() || width <= 0 || ui.ShapeText(value.Get(), font, 0).Width <= width-2*inset {
				e.Mask()
				return
			}
			opaque := s.RGB(0, 0, 0)
			end := max(0, 1-t.ControlInset()/width)
			edge := max(0, end-t.Space(5)/width)
			e.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{{Color: opaque, At: 0}, {Color: opaque, At: edge}, {Color: s.Transparent, At: end}, {Color: s.Transparent, At: 1}}}})
		})
	}
	return input
}

// SearchFieldOpt 指定搜索提示和打开时是否主动聚焦。
type SearchFieldOpt struct {
	Placeholder string
	FocusOnOpen bool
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
	height := t.Metrics.ControlHeight
	if t.Touch {
		height = t.Metrics.MinTargetSize
	}
	var input *ui.TextInputElement
	ui.Row().Style(s.Height(height), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Background(t.Colors.Inset), s.Radius(t.Metrics.Radius)).Children(func() {
		input = TextInputWith(query, InputOpt{Placeholder: opt.Placeholder, Borderless: true})
		icon := t.Metrics.IconRow
		pad := t.ControlInset()
		if t.Touch {
			pad = t.Metrics.HighlightInset
		}
		slot := t.IconButtonStyle(IconButtonRow).Target
		input.Label(opt.Placeholder).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(height), s.BorderWidth(0, slot, 0, pad+icon+t.Space(2)))
		if opt.FocusOnOpen {
			input.AutoFocus()
		}
		ui.Icon(IconSearch).Style(s.Position(s.Absolute), s.InsetStart(pad), s.Top((height-icon)/2), s.Width(icon), s.Height(icon), s.TextColor(t.Colors.TextSecondary)).PassThrough(true)
		ui.Show(func() bool { return query.Get() != "" }, func() {
			IconButtonWith(IconX, text("clearSearch"), IconButtonOpt{Size: IconButtonRow}).Style(s.Position(s.Absolute), s.InsetEnd(0), s.Top((height-slot)/2)).KeepFocus().OnClick(func() { query.Set(""); input.SetChanged() })
		})
	})
	return input
}

// TextArea 创建多行输入，内容与撤销状态由 MyGo 管理；等于零值 InputOpt 的 TextAreaWith。
func TextArea(value *ui.Signal[string]) *ui.TextAreaElement {
	// 1. 普通输入没有额外选项。
	return TextAreaWith(value, InputOpt{})
}

// textAreaMinHeight 是多行输入的最小高度：两行 20 的文字加上下各 4 的内边距再加边线。
const textAreaMinHeight float32 = 56

// TextAreaWith 创建最小两行高的多行输入，保留原生组字、选区和受控值处理。
func TextAreaWith(value *ui.Signal[string], opt InputOpt) *ui.TextAreaElement {
	// 1. 竖向内边距 4，使第一行与单行输入的文字位置一致。
	t := GetTheme()
	input := ui.TextAreaBase(value).Placeholder(opt.Placeholder).ReadOnly(opt.ReadOnly)
	e := input.Style(s.MinHeight(textAreaMinHeight))
	inputStyle(&t, e, opt, t.Space(1))
	return input
}

var inputInsets = make(map[ui.Element]float32)

// inputStyle 设置输入的文字、底色、边线、内边距和前缀图标；vertical 是普通外观的竖向内边距。
func inputStyle(t *Theme, e ui.Element, opt InputOpt, vertical float32) ui.Element {
	// 1. 文字角色固定为界面文字，提示和只读状态交给原生输入。
	t.TextRole(e, TextUI).Style(s.TextColor(t.Colors.Text))
	if t.formInput {
		opt.Borderless = true
		e.Style(s.Width(s.Fill), s.MinWidth(0))
	}
	e.Style(s.PlaceholderColor(t.Colors.TextTertiary))
	e.FocusRing(false)
	// 2. 无边框变体只留文字，外观由所在容器决定。
	pad, edge := float32(0), float32(0) // 水平内边距，边线宽度
	bg, border := s.Transparent, s.Transparent
	if opt.Borderless {
		e.Style(s.Padding(0), s.Background(bg), s.BorderWidth(0), s.BorderColor(border))
	} else {
		// 3. 边线优先级：只读（无边线无底色）> 危险 > 聚焦。
		// 只读值仍占着边线和内边距，文字起点与普通输入一致，字段对齐不变。
		pad, edge = t.Space(2), 1
		if !opt.ReadOnly {
			bg, border = t.Colors.Input, t.Colors.Border
		}
	}
	borderColor := func() s.Color {
		if opt.Borderless {
			return s.Transparent
		}
		if opt.ReadOnly {
			if !t.Touch && !t.Style.FocusOutside && e.FocusVisible() {
				return t.Colors.BorderFocused
			}
			return s.Transparent
		}
		if opt.Invalid {
			return t.Colors.Danger
		}
		if t.Touch && e.Focused() {
			return t.Colors.Inset
		}
		if e.Focused() && (!t.Style.FocusOutside || !e.FocusVisible()) {
			return t.Colors.BorderFocused
		}
		return border
	}
	if !opt.Borderless {
		e.Style(s.Radius(t.Metrics.Radius), s.Padding(vertical, pad), s.Background(bg), s.BorderWidth(edge), s.BorderColor(borderColor))
	}
	inset := edge + pad
	// 4. 前缀图标：图标和间距放进左边框，文字区（含裁剪）从图标右侧开始，滚动的文字不会画到图标下面；
	// 边线和图标由 DrawOver 画在边框之上，右侧边框与左侧对称，文字也不会画进右内边距。
	iconX := inset
	if opt.Leading != nil {
		inset += IconSizeDefault + t.Space(2)

		e.Style(s.Padding(vertical, 0), s.BorderWidth(0, iconX, 0, inset), s.BorderColor(bg))
	}
	if opt.Leading != nil || t.Style.FocusOutside && !opt.Borderless {
		e.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if opt.Leading != nil {
				// 1. 输入内容水平滚动时覆盖前缀和右侧留白。
				if edge > 0 {
					p.Fill(ui.Rect{X: r.X + edge, Y: r.Y + edge, W: inset - edge, H: r.H - 2*edge}, bg, 0)
					p.Fill(ui.Rect{X: r.X + r.W - iconX, Y: r.Y + edge, W: iconX - edge, H: r.H - 2*edge}, bg, 0)
				}
				if border := borderColor(); edge > 0 && border != s.Transparent {
					p.Border(r, border, edge, t.Metrics.Radius)
				}
				y := r.Y + (t.Metrics.ControlHeight-IconSizeDefault)/2
				p.Icon(opt.Leading, ui.Rect{X: r.X + iconX, Y: y, W: IconSizeDefault, H: IconSizeDefault}, t.Colors.TextSecondary)
			}

			if !t.Touch && t.Style.FocusOutside && !opt.Borderless && e.FocusVisible() && !p.Disabled() {
				paintFocusRing(p, r, t, t.Metrics.Radius)
			}
		})
	}

	inputInsets[e] = inset
	ui.OnCleanup(func() { delete(inputInsets, e) })
	return e
}

// ToolbarInput 提供工具栏内的无边框输入，保留原生编辑和提交事件。
func ToolbarInput(value *ui.Signal[string], opts ...InputOpt) *ui.TextInputElement {
	var opt InputOpt
	if len(opts) > 0 {
		opt = opts[0]
	}
	opt.Borderless = true
	t := GetTheme()
	height := t.Metrics.ControlHeight
	if t.Touch {
		height = t.Metrics.MinTargetSize
	}
	input := TextInputWith(value, opt)
	input.Style(s.Height(height), s.Grow(1), s.MinWidth(0), s.Radius(t.Metrics.Radius), s.Padding(0, t.ControlInset()), s.Background(t.Colors.Inset))
	return input
}
