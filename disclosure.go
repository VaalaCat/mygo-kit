package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Disclosure 绘制无边框整行标题及可折叠内容。
func Disclosure(label string, open *ui.Signal[bool], content func()) ui.Element {
	// 1. 标题保留框架的展开语义及键盘处理。
	t := GetTheme()
	parts := ui.CollapsibleBase(open)

	tr := parts.Trigger.Style(s.Height(t.Metrics.ControlHeight), s.Padding(0, t.Space(1)), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(t.Colors.TextSecondary)).Label(label)
	StyleControlFocus(tr)
	// 底色在绘制时读状态，调用方随后链式设置的 Disabled 也会生效。
	tr.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, controlBackground(&t, controlState{Disabled: p.Disabled(), Pressed: p.Pressed(), Hovered: p.Hovered()}), t.Metrics.Radius)
	})
	tr.Children(func() {
		arrow := func() *ui.SVG {
			if open.Get() {
				return IconChevronDown
			}
			return IconChevronRight
		}
		ui.Icon(arrow).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.NoShrink(true))
		RowTitle(label).Style(s.SingleLine(true), s.Shrink(1))
	})
	// 2. 展开内容交给共用的高度过渡。
	disclosureBody(open, [4]float32{t.Space(1), 0, t.Space(2), t.Space(6)}, content)
	return tr
}

// DisclosureBody 绘制自定义标题下可折叠的内容，关闭时立即禁用其中的控件。
func DisclosureBody(open *ui.Signal[bool], content func()) ui.Element {
	// 1. 绘制不带内缩的折叠正文。
	return disclosureBody(open, [4]float32{}, content)
}

// disclosureBody 按当前展开进度裁切内容；padding 依次为上、右、下、左。
func disclosureBody(open *ui.Signal[bool], padding [4]float32, content func()) ui.Element {
	// 1. 依据当前主题和展开方向取过渡进度。
	t := GetTheme()
	body := ui.Column().Style(s.Overflow(s.ClipY)).Disabled(func() bool { return !open.Get() }).DimDisabled(false)
	progress := DisclosureProgress(open, false)
	visible := func() bool { return open.Get() || progress.Get() > 0 }
	body.Hidden(func() bool { return !visible() }).Children(func() {
		ui.Show(visible, func() {
			inner := ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(2)), s.Padding(padding[0], padding[1], padding[2], padding[3])).Children(content)
			size := inner.Size()
			ui.Effect(func() {
				height := size.Get().Height
				value := progress.Get()
				if value < 1 {
					body.Style(s.Height(height * value))
				} else {
					body.Style(s.Height(s.Auto))
				}
			})
		})
	})
	return body
}

// DisclosureProgress 为自定义折叠布局提供展开进度，大型虚拟正文可指定 instant 跳过高度过渡。
func DisclosureProgress(open *ui.Signal[bool], instant bool) *ui.Animated {
	t := GetTheme()
	initial := float32(0)
	if open.Peek() {
		initial = 1
	}
	progress := ui.NewAnimated(initial, ui.Animation{})
	ui.Watch(open.Get, func(value, previous bool) {
		target, duration := float32(0), t.Motion.DisclosureClose
		if value {
			target, duration = 1, t.Motion.DisclosureOpen
		}
		if instant || t.Motion.Reduced || ui.Current().Preferences().ReduceMotion {
			progress.Jump(target)
		} else {
			progress.Animate(target, ui.Animation{Duration: duration, Ease: ui.EaseOut})
		}
	})
	return progress
}
