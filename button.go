package kit

import (
	"github.com/egoist/mygo/ui"
)

// Button 创建使用主题外观的普通文字按钮。
func Button(c *ui.Context, label string) ui.Element {
	// 1. 按主题选择常态底色。
	variant := buttonGhost
	if GetTheme(c).Style.ButtonChrome == ButtonChromeSurface {
		variant = buttonSurface
	}
	return button(c, label, variant)
}

// GhostButton 创建常态无底色、无边框的文字按钮。
func GhostButton(c *ui.Context, label string) ui.Element {
	// 1. 使用透明变体并保留按钮的交互样式。
	return button(c, label, buttonGhost)
}

// SurfaceButton 放在已有底色的表面上，复用列表行的叠色与键盘焦点环；内容由调用方绘制。
func SurfaceButton(c *ui.Context, label string) ui.Element {
	t := GetTheme(c)
	b := ui.ButtonBase(c).Label(label).Height(t.Metrics.ControlHeight).AlignItems(ui.Center).Padding(0, t.Space(2)).Gap(t.Space(1)).Radius(t.Metrics.Radius).TextColor(t.Colors.Muted)
	styleButtonCursor(b)
	b.FocusRing(false)
	styleSurfaceInteraction(t, b, false, 0, t.Metrics.Radius, false)
	if b.Hovered() || b.FocusVisible() {
		b.TextColor(t.Colors.Text)
	}
	return b
}

// FlushButton 创建无水平内边距的文字按钮，文字贴齐所在列的左对齐线；悬停只改变底色。
func FlushButton(c *ui.Context, label string) ui.Element {
	// 1. 使用 flush 变体，其余行为与 Button 相同。
	return button(c, label, buttonFlush)
}

// PrimaryButton 创建突出主要操作的实色按钮。
func PrimaryButton(c *ui.Context, label string) ui.Element {
	// 1. 使用强调色显示主要操作。
	return button(c, label, buttonPrimary)
}

// DangerButton 创建文字强调危险操作的按钮。
func DangerButton(c *ui.Context, label string) ui.Element {
	// 1. 使用危险色，悬停前不添加外框。
	return button(c, label, buttonDanger)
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

type suppressButtonFocusKey struct{}

// button 绘制按钮文字、尺寸和指针状态。
func button(c *ui.Context, label string, variant buttonVariant) ui.Element {
	// 1. 复用原生基础按钮并设置密度；文字从内边距起点开始，被拉宽时也不居中；flush 变体没有水平内边距。
	t := GetTheme(c)
	b := ui.ButtonBase(c).Height(t.Metrics.ControlHeight).Padding(0, t.Space(2)).Gap(t.Space(1)).Radius(t.Metrics.Radius).Justify(ui.Start).Label(label).FocusRing(false)
	styleButtonCursor(b)
	if variant == buttonFlush {
		b.Padding(0)
	}
	fg := t.Colors.Muted
	switch variant {
	case buttonPrimary:
		fg = t.Colors.AccentText
	case buttonDanger:
		fg = t.Colors.Danger
	}
	b.TextColor(fg)
	// 2. 底色由状态函数给出；禁用由框架统一半透明。
	suppressFocus := ui.Local(b, suppressButtonFocusKey{}, func() bool { return false })
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		state := controlState{Disabled: b.IsDisabled(), Pressed: b.Pressed(), Hovered: b.Hovered() || (b.FocusVisible() && !*suppressFocus)}
		bg := controlBackground(&t, state)
		if variant == buttonPrimary {
			bg = t.Colors.Accent
			switch {
			case state.Disabled:
			case state.Pressed:
				bg = t.Colors.Accent.Mix(t.Colors.Text, .22)
			case state.Hovered:
				bg = t.Colors.Accent.Mix(t.Colors.Text, .12)
			}
		}
		if variant == buttonSurface && bg == ui.Transparent {
			bg = t.Colors.Elevated
		}
		p.Fill(r, bg, t.Metrics.Radius)
		if variant == buttonSurface {
			p.Stroke(r, t.Colors.Border, t.Metrics.Radius, 1)
		}
	})
	if t.Style.FocusOutside || !t.isOne && t.Style.ButtonChrome != "" {
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !b.FocusVisible() || b.IsDisabled() || *suppressFocus {
				return
			}
			if variant == buttonPrimary && !t.Style.FocusOutside {
				p.Stroke(r, t.Colors.AccentText, t.Metrics.Radius, 1)
				return
			}
			paintFocusRing(p, r, &t, t.Metrics.Radius)
		})
	}
	if label != "" {
		b.Children(func() { t.TextRole(ui.Text(c, label).SingleLine(), TextUI) })
	}
	return b
}

// IconButtonSize 指定图标按钮的交互区域和图标大小。
type IconButtonSize uint8

const (
	IconButtonInherit   IconButtonSize = iota // 随容器；未指定时使用普通尺寸。
	IconButtonRegular                         // 36 高标题栏：28 见方、16 图标。
	IconButtonTabAction                       // 标签栏和工具栏：22 见方、14 图标。
	iconButtonTabClose                        // 标签内部：18 见方、14 图标。
	IconButtonCompact                         // 28 高状态栏或列表行：20 见方、14 图标。
)

type iconButtonSizeKey struct{}

// IconButtonGroup 给本容器的 Children 指定尺寸，绘制结束后恢复外层尺寸。
func IconButtonGroup(c *ui.Context, size IconButtonSize, content func()) func() {
	return func() {
		scope := ui.Local(c.Root(), iconButtonSizeKey{}, func() IconButtonSize { return IconButtonRegular })
		previous := *scope
		*scope = size
		defer func() { *scope = previous }()
		content()
	}
}

// IconButtonTone 区分普通操作、主要操作与中止操作。
type IconButtonTone uint8

const (
	IconButtonNeutral IconButtonTone = iota
	IconButtonPrimary
	IconButtonDanger
	iconButtonCirclePrimary
)

// IconButtonOpt 描述尺寸、强调色、开关状态和悬停提示。
type IconButtonOpt struct {
	Size    IconButtonSize
	Tone    IconButtonTone
	Active  bool
	Tooltip string
}

// IconButton 创建随容器尺寸的纯图标按钮。
func IconButton(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	return IconButtonWith(c, icon, label, IconButtonOpt{})
}

// CirclePrimaryIconButton 创建使用强调色的圆形图标按钮，键盘焦点显示在圆形外侧。
func CirclePrimaryIconButton(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	// 1. 使用圆形外观，保留图标按钮的尺寸和交互。
	return IconButtonWith(c, icon, label, IconButtonOpt{Tone: iconButtonCirclePrimary})
}

// IconButtonWith 绘制带交互状态的纯图标按钮。
func IconButtonWith(c *ui.Context, icon *ui.SVG, label string, opt IconButtonOpt) ui.Element {
	// 1. 创建原生按钮，并应用统一样式。
	button := ui.ButtonBase(c).Label(label)
	styleIconButton(c, button, icon, opt)
	return button
}

// styleIconButton 给原生按钮或框架提供的操作按钮应用同一套外观。
func styleIconButton(c *ui.Context, button ui.Element, icon *ui.SVG, opt IconButtonOpt) {
	// 1. 按尺寸级别设置图标和点击区。
	t := GetTheme(c)
	size := opt.Size
	if size == IconButtonInherit {
		size = *ui.Local(c.Root(), iconButtonSizeKey{}, func() IconButtonSize { return IconButtonRegular })
	}
	side, glyph := t.Metrics.ControlHeight, IconSizeLarge
	switch size {
	case IconButtonCompact:
		side, glyph = t.Metrics.CompactHeight, IconSizeDefault
	case IconButtonTabAction:
		side, glyph = t.Metrics.TabActionSize, IconSizeDefault
	case iconButtonTabClose:
		side, glyph = t.Metrics.TabCloseSize, IconSizeDefault
	}
	circle := opt.Tone == iconButtonCirclePrimary
	styleButtonCursor(button)
	button.Size(side, side).Padding(0).Shrink(0).
		Center().Radius(t.Metrics.Radius).FocusRing(false)
	menu := ui.Local(button, menuButtonKey{}, newMenuState)

	// 2. 根据指针和键盘状态绘制底色、图标和圆形焦点环。
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := button.IsDisabled()
		hovered, selected := !disabled && button.Hovered(), !disabled && (opt.Active || menu.open || button.Pressed())
		bg, fg := ui.Transparent, t.Colors.Muted
		switch {
		case !disabled && button.FocusVisible() && !button.Pressed():
			bg = t.Colors.Hover
		case selected:
			bg = t.Colors.Active
		case hovered:
			bg = t.Colors.Hover
		}
		if !disabled {
			switch opt.Tone {
			case IconButtonPrimary, iconButtonCirclePrimary:
				bg, fg = t.Colors.Accent, t.Colors.AccentText
				if selected {
					bg = bg.Mix(fg, .20)
				} else if hovered || button.FocusVisible() {
					bg = bg.Mix(fg, .10)
				}
			case IconButtonDanger:
				fg = t.Colors.Danger
				alpha := float32(.14)
				if selected {
					alpha = .28
				} else if hovered || button.FocusVisible() {
					alpha = .22
				}
				bg = fg.Alpha(alpha)
			}
		}
		iconBounds := ui.Rect{X: r.X + (r.W-glyph)/2, Y: r.Y + (r.H-glyph)/2, W: glyph, H: glyph}
		radius := t.Metrics.Radius
		if circle {
			diameter := min(r.W, r.H)
			radius = diameter / 2
			r = ui.Rect{X: r.X + (r.W-diameter)/2, Y: r.Y + (r.H-diameter)/2, W: diameter, H: diameter}
		}
		p.Fill(r, bg, radius)
		p.Icon(icon, iconBounds, fg)
		if circle && !disabled && button.FocusVisible() {
			const width = outsideFocusWidth
			p.Stroke(ui.Rect{X: r.X - width, Y: r.Y - width, W: r.W + 2*width, H: r.H + 2*width}, t.Colors.BorderFocused, radius+width, width)
		}
	})

	// 3. 按主题绘制其他图标按钮的焦点，并按配置挂载提示。
	if !circle && (t.Style.FocusOutside || !t.isOne && t.Style.ButtonChrome != "") {
		button.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !button.FocusVisible() || button.IsDisabled() {
				return
			}
			if opt.Tone == IconButtonPrimary && !t.Style.FocusOutside {
				p.Stroke(r, t.Colors.AccentText, t.Metrics.Radius, 1)
				return
			}
			paintFocusRing(p, r, &t, t.Metrics.Radius)
		})
	}
	if opt.Tooltip != "" {
		Tooltip(c, button, opt.Tooltip)
	}
}

// styleButtonCursor 按启用状态设置按钮的指针。
func styleButtonCursor(button ui.Element) {
	// 1. 禁用按钮使用默认箭头。
	if button.IsDisabled() {
		button.Cursor(ui.CursorDefault)
	} else {
		button.Cursor(ui.CursorPointer)
	}
}

// ToolButton 创建图标加文字的 ghost 工具按钮：28 高、图标 14，可选尾部下拉箭头。
func ToolButton(c *ui.Context, icon *ui.SVG, label string, chevron bool) ui.Element {
	// 1. 图标、文字和箭头都使用次要色。
	t := GetTheme(c)
	b := button(c, "", buttonGhost).Padding(0, t.Space(2)).AlignItems(ui.Center).Label(label)
	// 2. 图标和文字是一组靠左；有下拉箭头时箭头贴右缘，被拉宽时文字不居中。
	b.Justify(ui.SpaceBetween)
	b.Children(func() {
		ui.Row(c).Shrink(1).MinWidth(0).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(IconSizeDefault, IconSizeDefault).Shrink(0).TextColor(t.Colors.Muted)
			}
			t.TextRole(ui.Text(c, label).SingleLine().Shrink(1), TextUI)
		})
		if chevron {
			ui.Icon(c, IconChevronDown).Size(IconSizeSmall, IconSizeSmall).Shrink(0).TextColor(t.Colors.Muted)
		}
	})
	return b
}

// IconButtonTip 创建带悬停提示的 IconButton：label 同时是可访问名称和提示文字，省去每次手写 Tooltip 和 Label；返回按钮，调用方用 Clicked 响应。
func IconButtonTip(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	// 1. 提示挂在按钮上，保留按钮自己的点击和焦点行为。
	return IconButtonWith(c, icon, label, IconButtonOpt{Tooltip: label})
}
