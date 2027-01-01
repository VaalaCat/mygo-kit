package kit

import (
	"strconv"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Button 创建使用主题外观的普通文字按钮。
func Button(label string) ui.Element {
	return themedButton(label, nil)
}

func themedButton(label string, selected func() bool) ui.Element {
	// 1. 按主题选择常态底色。
	variant := buttonGhost
	if GetTheme().Style.ButtonChrome == ButtonChromeSurface {
		variant = buttonSurface
	}
	return buttonWithSelection(label, variant, selected)
}

// GhostButton 创建常态无底色、无边框的文字按钮。
func GhostButton(label string) ui.Element {
	// 1. 使用透明变体并保留按钮的交互样式。
	return button(label, buttonGhost)
}

// SurfaceButton 放在已有底色的表面上，复用列表行的叠色与键盘焦点环；内容由调用方绘制。
func SurfaceButton(label string) ui.Element {
	t := GetTheme()

	b := ui.ButtonBase().Label(label).Style(s.Height(t.Metrics.ControlHeight), s.Align(s.Center), s.Padding(0, t.ControlInset()), s.Gap(t.Space(1)), s.Radius(t.Metrics.Radius), s.TextColor(t.Colors.TextSecondary))
	styleButtonCursor(b)
	b.FocusRing(false)
	styleSurfaceInteraction(t, b, false, 0, t.Metrics.Radius, false)

	b.Style(s.Hover(s.TextColor(t.Colors.Text)), s.FocusVisible(s.TextColor(t.Colors.Text)))
	return b
}

// FlushButton 创建无水平内边距的文字按钮，文字贴齐所在列的左对齐线；悬停和按压只改变文字颜色。
func FlushButton(label string) ui.Element {
	// 1. 使用 flush 变体，其余行为与 Button 相同。
	return button(label, buttonFlush)
}

// PrimaryButton 创建突出主要操作的实色按钮。
func PrimaryButton(label string) ui.Element {
	// 1. 使用强调色显示主要操作。
	return button(label, buttonPrimary)
}

// DangerButton 创建文字强调危险操作的按钮。
func DangerButton(label string) ui.Element {
	// 1. 使用危险色，悬停前不添加外框。
	return button(label, buttonDanger)
}

// buttonVariant 选择按钮的外观变体。
type buttonVariant int

// 普通按钮外观分透明与实底，其余变体由调用方选择。
const (
	buttonGhost buttonVariant = iota
	buttonSurface
	buttonFlush
	buttonPrimary
	buttonDanger
)

var suppressButtonFocus = make(map[ui.Element]bool)

// button 绘制按钮文字、尺寸和指针状态。
func button(label string, variant buttonVariant) ui.Element {
	return buttonWithSelection(label, variant, nil)
}

func buttonWithSelection(label string, variant buttonVariant, selected func() bool) ui.Element {
	b := ui.ButtonBase().Label(label)
	styleTextButton(b, label, variant, selected, GetTheme().Metrics.ControlHeight)
	return b
}

func styleTextButton(b ui.Element, label string, variant buttonVariant, selected func() bool, height float32) {
	// 1. 使用同一套控件排版和交互外观。
	t := GetTheme()
	radius := t.Metrics.Radius
	if variant == buttonPrimary && t.Metrics.PrimaryRadius == RadiusFull {
		radius = t.Metrics.PrimaryRadius
	}

	b.Style(s.Height(height), s.Padding(0, t.ControlInset()), s.Gap(t.Space(1)), s.Radius(radius), s.Justify(s.Start)).FocusRing(false)
	styleButtonCursor(b)
	if variant == buttonFlush {
		b.Style(s.Padding(0), s.Hover(s.TextColor(t.Colors.Text)), s.FocusVisible(s.TextColor(t.Colors.Text)), s.Pressed(s.TextColor(t.Colors.Accent)))
	}
	fg := t.Colors.TextSecondary
	switch variant {
	case buttonPrimary:
		fg = t.Colors.AccentText
	case buttonDanger:
		fg = t.Colors.Danger
	}

	b.Style(s.TextColor(fg))
	if variant == buttonPrimary {
		b.Style(s.Disabled(s.Opacity(t.disabledPrimaryOpacity), s.TextColor(t.disabledPrimaryFG)))
	}
	// 2. 底色由状态函数给出；禁用由框架统一半透明。
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if variant == buttonFlush {
			return
		}
		state := controlState{Disabled: p.Disabled(), Pressed: p.Pressed(), Selected: selected != nil && selected(), Hovered: p.Hovered() || (b.FocusVisible() && !suppressButtonFocus[b])}
		bg := controlBackground(&t, state)
		if variant == buttonPrimary {
			bg = t.Colors.Accent
			switch {
			case state.Disabled:
				bg = t.disabledPrimaryBG
			case state.Pressed:
				bg = t.Colors.Accent.Mix(t.Colors.Text, .22)
			case state.Hovered:
				bg = t.Colors.Accent.Mix(t.Colors.Text, .12)
			}
		}
		if variant == buttonSurface && bg == s.Transparent {
			bg = t.Colors.Raised
		}
		inset := max(0, (height-t.Metrics.ControlHeight)/2)
		r.Y += inset
		r.H -= 2 * inset
		p.Fill(r, bg, radius)
		if variant == buttonSurface {
			p.Border(r, t.Colors.Border, 1, t.Metrics.Radius)
		}
	})
	if selected != nil {
		ui.Watch(selected, func(_, _ bool) { b.Repaint() })
	}
	if t.Style.FocusOutside || !t.isOne && t.Style.ButtonChrome != "" {
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !b.FocusVisible() || p.Disabled() || suppressButtonFocus[b] {
				return
			}
			if variant == buttonPrimary && !t.Style.FocusOutside {
				p.Border(r, t.Colors.AccentText, 1, radius)
				return
			}
			paintFocusRing(p, r, &t, radius)
		})
	}
	if label != "" {
		b.Children(func() { t.TextRole(ui.Text(label).Style(s.SingleLine(true)), TextUI) })
	}
}

// IconButtonSize 指定图标按钮的交互区域和图标大小。
type IconButtonSize uint8

const (
	iconButtonRegular    IconButtonSize = iota // 普通操作。
	IconButtonNav                              // 一级导航和主操作。
	IconButtonToolbar                          // 工具栏操作。
	IconButtonRow                              // 列表行和组头操作。
	IconButtonInline                           // 内容内联操作。
	iconButtonTerminal                         // 软键盘辅助条。
	iconButtonTabClose                         // 页签内部关闭。
	IconButtonProcessRow                       // 过程行操作，沿用列表行的图标和宽度。
	iconButtonStepper                          // 设置行加减操作。

)

// IconButtonTone 区分普通操作、主要操作与中止操作。
type IconButtonTone uint8

const (
	IconButtonNeutral IconButtonTone = iota
	IconButtonPrimary
	IconButtonDanger
	iconButtonCirclePrimary
	iconButtonDrawerClose  // 抽屉在指针下出现时不绘制悬停底色。
	IconButtonSolid        // 实心圆形主操作，禁用时仍显示柔和底色。
	iconButtonMediaOverlay // 图片上保持浅色图标和半透明深色底。
	iconButtonMenuAction   // 图标居中，底框和热区沿用所在菜单行。
)

// IconButtonOpt 描述尺寸、强调色、开关状态和悬停提示。
type IconButtonOpt struct {
	nestedRadius     *float32
	nestedFace       func() bool // 让拉伸的热区保持原尺寸，底框仍居中且为正方形。
	circleFaceEndPad float32     // 只给圆形视觉面留白，不改变按钮热区。
	innerTargetTrim  float32     // 成对按钮的内侧热区裁量：正值裁右，负值裁左。
	Size             IconButtonSize
	Tone             IconButtonTone
	Active           bool
	ActiveFunc       func() bool    // 非空时取代 Active。
	ActiveLabel      string         // 工具栏按钮选中时显示的文字。
	IconFunc         func() *ui.SVG // 非空时替代静态图标，更新时保留按钮焦点。
	BadgeCount       func() int     // 正数绘制在右上角，不占用布局空间。
	Tooltip          string
}

// IconButton 创建普通尺寸的纯图标按钮。
func IconButton(icon *ui.SVG, label string) ui.Element {
	return IconButtonWith(icon, label, IconButtonOpt{})
}

// CirclePrimaryIconButton 创建使用强调色的圆形图标按钮，键盘焦点显示在圆形外侧。
func CirclePrimaryIconButton(icon *ui.SVG, label string) ui.Element {
	// 1. 使用圆形外观，保留图标按钮的尺寸和交互。
	return IconButtonWith(icon, label, IconButtonOpt{Size: IconButtonNav, Tone: iconButtonCirclePrimary})
}

// IconButtonWith 绘制图标按钮，工具栏按钮可在选中时显示文字。
func IconButtonWith(icon *ui.SVG, label string, opt IconButtonOpt) ui.Element {
	// 1. 创建原生按钮，并应用统一样式。
	button := ui.ButtonBase().Label(label)
	styleIconButton(button, icon, opt)
	return button
}

// InlineIconAction 是回答等正文下方的无底色图标操作。
type InlineIconAction struct {
	Icon     *ui.SVG
	IconFunc func() *ui.SVG
	Label    string
	OnClick  func()
}

// InlineIconButtonPair 沿正文左缘放置一对内联按钮，点击区在图标中点相接。
func InlineIconButtonPair(first, second InlineIconAction) {
	t := GetTheme()
	spec := t.IconButtonStyle(IconButtonInline)
	step := spec.Glyph + t.Metrics.ComposerToolGap
	trim := max(0, (spec.Target-step)/2)
	ui.Row().Style(s.MarginStart((spec.Glyph-spec.Target)/2), s.Height(t.Metrics.ControlHeight), s.Align(s.Start)).Children(func() {
		IconButtonWith(first.Icon, first.Label, IconButtonOpt{Size: IconButtonInline, IconFunc: first.IconFunc, innerTargetTrim: trim}).OnClick(first.OnClick)
		IconButtonWith(second.Icon, second.Label, IconButtonOpt{Size: IconButtonInline, IconFunc: second.IconFunc, innerTargetTrim: -trim}).OnClick(second.OnClick)
	})
}

// CountIconButton 在图标按钮内显示当前数量，超过九项显示 9+。
func CountIconButton(count func() int, label string, options ...IconButtonOpt) ui.Element {
	// 1. 按钮和普通图标共用尺寸、交互和前景色。
	var opt IconButtonOpt
	if len(options) > 0 {
		opt = options[0]
	}
	button := ui.ButtonBase().Label(label)
	number := ui.NewMemo(func() string {
		n := count()
		if n > 9 {
			return "9+"
		}
		return strconv.Itoa(max(0, n))
	})
	button.Value(number)
	ui.Effect(func() { number.Get(); button.Repaint() })
	frame := GetTheme().countFrame
	styleIconButton(button, frame, opt, number)
	return button
}

// 数字框沿用 Lucide 的 24 点视框和居中描边。
var countIconFrame = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75"><rect x="3" y="3" width="18" height="18" rx="3"/></svg>`))

var touchCountIconFrame = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65"><rect x="3" y="3" width="18" height="18" rx="5"/></svg>`))

// rowIconButtonRadius 让组装现有按钮的行更新绘制圆角。
var rowIconButtonRadius = make(map[ui.Element]*float32)

// styleIconButton 给原生按钮或框架提供的操作按钮应用同一套外观。
func styleIconButton(button ui.Element, icon *ui.SVG, opt IconButtonOpt, number ...*ui.Memo[string]) {
	// 1. 按尺寸级别设置图标和点击区。
	t := GetTheme()
	if opt.Tone == iconButtonMenuAction {
		button.Draw(func(p *ui.Painter, r ui.Rect) {
			size := IconSizeLarge
			p.Icon(icon, ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, t.RowIcons().Foreground)
		})
		return
	}
	spec := t.IconButtonStyle(opt.Size)
	defaultRadius := spec.Radius
	if opt.nestedRadius != nil && opt.nestedFace == nil {
		spec.Radius = *opt.nestedRadius
	}
	side, glyph := spec.Target, spec.Glyph
	switch opt.Tone {
	case IconButtonSolid:
		glyph = t.Metrics.SolidIconSize
		spec.Surface = min(spec.Surface, t.Metrics.SolidButtonSize)
	case iconButtonMediaOverlay:
		glyph = IconSizePrimary
	}
	active := opt.Active
	badge := ""
	if opt.ActiveFunc != nil || opt.IconFunc != nil || opt.BadgeCount != nil {
		ui.Effect(func() {
			if opt.ActiveFunc != nil {
				active = opt.ActiveFunc()
			}
			if opt.IconFunc != nil && len(number) == 0 {
				icon = opt.IconFunc()
			}
			if opt.BadgeCount != nil {
				n := opt.BadgeCount()
				badge = ""
				if n > 0 {
					badge = strconv.Itoa(min(n, 99))
				}
			}
			button.Repaint()
		})
	}
	var countStyle s.Attr
	if len(number) > 0 {
		size, weight := t.Typography.CountSize, t.Typography.CountWeight
		countStyle = s.Of(s.Font(t.Typography.Font), s.FontSize(size), s.FontWeight(weight))
	}
	circle := t.Touch || opt.Tone == iconButtonCirclePrimary || opt.Tone == IconButtonSolid
	styleButtonCursor(button)

	height := side
	if opt.Size == IconButtonRow || opt.Size == IconButtonProcessRow {
		height = min(side, t.Metrics.RowHeight)
		if opt.Size == IconButtonProcessRow {
			height = min(side, t.processRowHeight)
		}
		if opt.nestedRadius == nil {
			rowIconButtonRadius[button] = &spec.Radius
			ui.OnCleanup(func() { delete(rowIconButtonRadius, button) })
		}
	}
	trim := max(opt.innerTargetTrim, -opt.innerTargetTrim)
	button.Style(s.Width(side-trim), s.Height(height), s.Padding(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(spec.Radius)).FocusRing(false)
	labelInset := t.Space(2)
	var activeLabel *ui.Memo[bool]
	if opt.Size == IconButtonToolbar && opt.ActiveLabel != "" {
		activeLabel = ui.NewMemo(func() bool {
			if opt.ActiveFunc != nil {
				return opt.ActiveFunc()
			}
			return opt.Active
		})
		button.Style(s.When(activeLabel.Get, s.Width(s.Auto), s.Padding(0, labelInset, 0, labelInset+glyph+t.Space(2))))
		button.Children(func() {
			t.TextRole(ui.Text(opt.ActiveLabel).Style(s.SingleLine(true), s.TextColor(spec.Foreground)), TextUI).
				AccessHidden(true).PassThrough(true).Hidden(func() bool { return !activeLabel.Get() })
		})
	}
	centerFace := func(r ui.Rect) ui.Rect {
		side := min(r.W, r.H, spec.Surface)
		return ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + (r.H-side)/2, W: side, H: side}
	}
	var circleFace ui.Element
	if circle && opt.circleFaceEndPad > 0 {
		button.Style(s.PaddingEnd(opt.circleFaceEndPad)).Children(func() {
			circleFace = ui.Box().Style(s.Width(spec.Surface), s.Height(spec.Surface)).PassThrough(true).AccessHidden(true)
		})
	}
	// 2. 根据指针和键盘状态绘制底色、图标和圆形焦点环。
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		hovered, selected := !disabled && p.Hovered(), !disabled && (active || IsMenuButtonOpen(button) || p.Pressed())
		bg, fg := iconButtonColors(t, spec, opt.Tone, disabled, hovered, selected, button.FocusVisible(), p.Pressed())
		target := r
		r.X += min(0, opt.innerTargetTrim)
		r.W += trim
		radius := spec.Radius
		labeled := activeLabel != nil && activeLabel.Peek()
		centered := opt.nestedFace != nil && opt.nestedFace()
		if centered {
			r = centerFace(r)
			radius = *opt.nestedRadius
		} else if circle {
			if opt.circleFaceEndPad > 0 {
				r = circleFace.LayoutBounds()
			} else {
				diameter := min(r.W, r.H, spec.Surface)
				r.Y += (r.H - diameter) / 2
				r.H = diameter
				if !labeled {
					r.X += (r.W - diameter) / 2
					r.W = diameter
				}
			}
			if (opt.nestedRadius == nil || opt.nestedFace != nil) && spec.Radius == defaultRadius {
				radius = r.H / 2
			}
		}
		iconBounds := ui.Rect{X: r.X + (r.W-glyph)/2, Y: r.Y + (r.H-glyph)/2, W: glyph, H: glyph}
		if labeled {
			iconBounds.X = r.X + labelInset
		}
		p.Fill(r, bg, radius)
		p.Icon(icon, iconBounds, fg)
		if len(number) > 0 {
			layout := p.ShapeText(number[0].Peek(), countStyle, 0)
			paintIconNumber(p, layout, iconBounds.Center(), t.Typography.CountSize, fg)
		}
		if badge != "" {
			// 数字叠在热区右上角，主图标始终以热区中心定位。
			h := min(target.H/2, t.Space(4))
			fontSize := h * .68
			text := p.ShapeText(badge, s.Of(s.Font(t.Typography.Font), s.FontSize(fontSize), s.FontWeight(s.Semibold)), 0)
			w := max(h, text.Width+t.Space(1))
			x, y := target.X+target.W-w, target.Y
			bounds := ui.Rect{X: x, Y: y, W: w, H: h}
			p.Fill(bounds, t.Colors.Danger, h/2)
			paintIconNumber(p, text, bounds.Center(), fontSize, t.Colors.Panel)
		}
		if circle && !disabled && button.FocusVisible() {
			if radius != r.H/2 {
				paintFocusRing(p, r, &t, radius)
			} else {
				paintCircleButtonFocus(p, r, t.Colors.BorderFocused)
			}
		}
	})

	// 3. 按主题绘制其他图标按钮的焦点，并按配置挂载提示。
	if !circle && (t.Style.FocusOutside || !t.isOne && t.Style.ButtonChrome != "") {
		button.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !button.FocusVisible() || p.Disabled() {
				return
			}
			if opt.nestedFace != nil && opt.nestedFace() {
				r = centerFace(r)
				paintFocusRing(p, r, &t, *opt.nestedRadius)
				return
			}
			if opt.Tone == IconButtonPrimary && !t.Style.FocusOutside {
				p.Border(r, t.Colors.AccentText, 1, spec.Radius)
				return
			}
			paintFocusRing(p, r, &t, spec.Radius)
		})
	}
	if opt.Tooltip != "" {
		Tooltip(button, opt.Tooltip)
	}
}

// iconButtonColors 按交互状态计算图标按钮的底色和前景色。
func iconButtonColors(t Theme, spec IconButtonStyle, tone IconButtonTone, disabled, hovered, selected, focus, pressed bool) (s.Color, s.Color) {
	// 1. 用同一套状态色绘制普通按钮和带过渡的按钮。
	bg, fg := s.Transparent, spec.Foreground

	switch {
	case !disabled && focus && !pressed:
		bg = spec.Hover
	case selected:
		bg = spec.Active
	case hovered && tone != iconButtonDrawerClose:
		bg = spec.Hover
	}
	if tone == iconButtonMediaOverlay {
		bg, fg = s.RGB(34, 34, 34).Alpha(.85), s.RGB(255, 255, 255)
		if selected || hovered || focus {
			bg = bg.Mix(fg, .12)
		}
	} else if tone == IconButtonSolid {
		bg, fg = t.Colors.Text, t.Colors.Panel
		if disabled {
			bg, fg = t.Colors.Active, t.Colors.TextSecondary
		} else if selected {
			bg = bg.Mix(fg, .22)
		} else if hovered || focus {
			bg = bg.Mix(fg, .12)
		}
	} else if !disabled {
		switch tone {
		case IconButtonPrimary, iconButtonCirclePrimary:
			bg, fg = t.Colors.Accent, t.Colors.AccentText
			if selected {
				bg = bg.Mix(fg, .20)
			} else if hovered || focus {
				bg = bg.Mix(fg, .10)
			}
		case IconButtonDanger:
			fg = t.Colors.Danger
			alpha := float32(.14)
			if selected {
				alpha = .28
			} else if hovered || focus {
				alpha = .22
			}
			bg = fg.Alpha(alpha)
		}
	}
	return bg, fg
}

// paintIconNumber 将数字墨迹对齐图标框或角标的中心。
func paintIconNumber(p *ui.Painter, layout *ui.TextLayout, center ui.Point, fontSize float32, color s.Color) {
	// 1. 按首行基线和约 0.7 em 的数字高度定位。
	p.Text(layout, center.X-layout.Width/2, center.Y+fontSize*.35-layout.Lines[0].Baseline, color)
}

// paintCircleButtonFocus 沿图标按钮的可见圆形底框绘制键盘焦点。
func paintCircleButtonFocus(p *ui.Painter, r ui.Rect, color s.Color) {
	const width = outsideFocusWidth
	p.Border(ui.Rect{X: r.X - width, Y: r.Y - width, W: r.W + 2*width, H: r.H + 2*width}, color, width, r.H/2+width)
}

// styleButtonCursor 按启用状态设置按钮的指针。
func styleButtonCursor(button ui.Element) {
	// 1. 禁用按钮使用默认箭头。
	button.Style(s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
}

// StylePillButton 为工具或选择按钮设置紧凑胶囊，点击区域保持完整高度。
func StylePillButton(button ui.Element) ui.Element {
	// 1. 只替换触控按钮背景，不改变按钮的回调和可访问名称。
	t := GetTheme()
	if !t.Touch {
		return button
	}
	m := t.Metrics
	button.Style(s.Grow(0), s.Justify(s.Start), s.Gap(t.Space(1)), s.Shrink(1), s.Height(m.MinTargetSize), s.MinHeight(m.MinTargetSize), s.MinWidth(m.MinTargetSize), s.Padding(0, m.PillInset), s.BorderWidth(0), s.Background(s.Transparent), s.FontSize(t.Typography.CaptionSize))
	return button.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := t.Colors.ComposerControl
		if !p.Disabled() {
			if p.Pressed() || IsMenuButtonOpen(button) {
				bg = t.Colors.ComposerControlActive
			} else if p.Hovered() || button.FocusVisible() {
				bg = t.Colors.ComposerControlHover
			}
		}
		h := min(m.PillHeight, r.H)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + (r.H-h)/2, W: r.W, H: h}, bg, h/2)
	})
}

// ToolButton 创建带标准图标和可选下拉箭头的文字工具按钮。
func ToolButton(icon *ui.SVG, label string, chevron bool) ui.Element {
	// 1. 图标、文字和箭头都使用次要色。
	t := GetTheme()

	icons := t.RowIcons()
	b := button("", buttonGhost).Style(s.Padding(0, t.ControlInset()), s.Align(s.Center)).Label(label)
	// 2. 图标和文字是一组靠左；有下拉箭头时箭头贴右缘，被拉宽时文字不居中。
	b.Style(s.Justify(s.SpaceBetween))
	b.Children(func() {
		ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(icons.Leading), s.Height(icons.Leading), s.NoShrink(true), s.TextColor(icons.Foreground))
			}
			t.TextRole(ui.Text(label).Style(s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"), s.Shrink(1)), TextUI)
		})
		if chevron {
			ui.Icon(IconChevronDown).Style(s.Width(icons.Chevron), s.Height(icons.Chevron), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
		}
	})
	return b
}

// IconButtonTip 创建带悬停提示的 IconButton：label 同时是可访问名称和提示文字，省去每次手写 Tooltip 和 Label；返回按钮，调用方用 OnClick 响应。
func IconButtonTip(icon *ui.SVG, label string) ui.Element {
	// 1. 提示挂在按钮上，保留按钮自己的点击和焦点行为。
	return IconButtonWith(icon, label, IconButtonOpt{Tooltip: label})
}

// ChoiceTags 绘制可换行的标签；带勾选图标的标签保留固定图标位置。
func ChoiceTags(labels []string, isSelected func(int) bool, choose func(int), showCheck bool) ui.Element {
	return choiceTags(labels, isSelected, choose, showCheck, false)
}

// SettingTags 绘制设置行内按卡片圆角留白的选项标签。
func SettingTags(labels []string, isSelected func(int) bool, choose func(int), showCheck bool) ui.Element {
	return choiceTags(labels, isSelected, choose, showCheck, true)
}

func choiceTags(labels []string, isSelected func(int) bool, choose func(int), showCheck, setting bool) ui.Element {
	t := GetTheme()
	gap, padding := t.Space(2), t.ControlInset()
	tags := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true))
	if setting {
		gap = t.Metrics.cardControlInset
		padding = t.Metrics.settingsRowInset - gap
		tags.Style(s.Width(s.Auto), s.MarginX(-padding))
	}
	return tags.Style(s.Gap(gap)).Children(func() {
		for i, label := range labels {
			selected := func() bool { return isSelected(i) }
			var button ui.Element
			if setting {
				button = ui.ButtonBase().Style(s.Radius(t.Metrics.Radius), s.Background(t.settingsPage))
				styleButtonCursor(button)
				styleSurfaceInteraction(t, button, false, 0, t.Metrics.Radius, true)
			} else {
				button = buttonWithSelection("", buttonSurface, selected)
			}
			button.Label(label).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(2))).OnClick(func() { choose(i) })
			if setting {
				button.Style(s.Padding(0, padding), s.Height(t.Metrics.settingsInsetHeight))
			}
			button.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if setting && !selected() {
					p.Border(r, t.settingsLine, 1, t.Metrics.Radius)
				}
				if selected() {
					ink := t.Colors.TextSecondary
					if setting {
						ink = t.Colors.Text
					}
					p.Border(r, ink, 1, t.Metrics.Radius)
				}
			})
			button.Children(func() {
				if showCheck {
					ui.Icon(IconCheck).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.NoShrink(true), s.Opacity(func() float32 {
						if selected() {
							return 1
						}
						return 0
					})).AccessHidden(true)
				}
				t.TextRole(ui.Text(label).Style(s.SingleLine(true), s.TextColor(func() s.Color {
					if selected() {
						return t.Colors.Text
					}
					return t.Colors.TextSecondary
				})), TextUI)
			})
		}
	})
}

// SettingButton 绘制设置行尾按钮，文字贴齐行尾线，底色止于卡片的控件内距。
func SettingButton(label string) ui.Element {
	t := GetTheme()
	outset := t.Metrics.settingsRowInset - t.Metrics.cardControlInset
	return Button(label).Style(s.PaddingX(outset), s.MarginEnd(-outset), s.NoShrink(true))
}

// SettingIconButton 绘制设置行尾操作，图标在底框内居中。
func SettingIconButton(icon *ui.SVG, label string) ui.Element {
	return settingIconButton(icon, label, nil)
}

func settingIconButton(icon *ui.SVG, label string, iconFunc func() *ui.SVG) ui.Element {
	t := GetTheme()
	return settingsActionButton(t, icon, label, IconButtonOpt{Size: IconButtonRow, IconFunc: iconFunc, Tooltip: label}).
		Style(s.MarginEnd(settingActionTargetInset(t, IconButtonRow) - t.Metrics.settingsRowInset))
}

// settingActionTargetInset 对齐底框到单行设置的上、下、右边，触控热区在底框之外。
func settingActionTargetInset(t Theme, size IconButtonSize) float32 {
	return (t.Metrics.settingsRowHeight - t.IconButtonStyle(size).Target) / 2
}

func settingsActionButton(t Theme, icon *ui.SVG, label string, opt IconButtonOpt) ui.Element {
	surface := t.IconButtonStyle(opt.Size).Surface
	inset := (t.Metrics.settingsRowHeight - surface) / 2
	radius := t.NestedRadius(t.Metrics.RadiusLarge, inset)
	if inset < t.Metrics.RadiusLarge {
		opt.nestedRadius = &radius
	}
	return IconButtonWith(icon, label, opt)
}
