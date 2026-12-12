package kit

import (
	"github.com/egoist/mygo/ui"
)

// Disclosure 绘制无边框整行标题及可折叠内容。
func Disclosure(c *ui.Context, label string, open *bool, content func()) ui.Element {
	// 1. 标题保留框架的展开语义及键盘处理。
	t := GetTheme(c)
	parts := ui.CollapsibleBase(c, open)
	tr := parts.Trigger.Height(t.Metrics.ControlHeight).Padding(0, t.Space(1)).Gap(t.Space(1)).AlignItems(ui.Center).Label(label).TextColor(t.Colors.Muted)
	StyleControlFocus(c, tr)
	// 底色在绘制时读状态，调用方随后链式设置的 Disabled 也会生效。
	tr.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, controlBackground(&t, controlState{Disabled: tr.IsDisabled(), Pressed: tr.Pressed(), Hovered: tr.Hovered()}), t.Metrics.Radius)
	})
	tr.Children(func() {
		arrow := IconChevronRight
		if *open {
			arrow = IconChevronDown
		}
		ui.Icon(c, arrow).Size(IconSizeDefault, IconSizeDefault).Shrink(0)
		RowTitle(c, label).SingleLine().Shrink(1)
	})
	// 2. 展开内容交给共用的高度过渡。
	disclosureBody(c, *open, [4]float32{t.Space(1), 0, t.Space(2), t.Space(6)}, content)
	return tr
}

// DisclosureBody 绘制自定义标题下可折叠的内容，关闭时立即禁用其中的控件。
func DisclosureBody(c *ui.Context, open bool, content func()) ui.Element {
	// 1. 绘制不带内缩的折叠正文。
	return disclosureBody(c, open, [4]float32{}, content)
}

// disclosureBody 按当前展开进度裁切内容；padding 依次为上、右、下、左。
func disclosureBody(c *ui.Context, open bool, padding [4]float32, content func()) ui.Element {
	// 1. 依据当前主题和展开方向取过渡进度。
	t := GetTheme(c)
	body := ui.Column(c).ClipY().Disabled(!open)
	target, duration := float32(0), t.Motion.DisclosureClose
	if open {
		target, duration = 1, t.Motion.DisclosureOpen
	}
	progress := target
	if !t.Motion.Reduced {
		progress = body.Animate("kit-disclosure", target, duration)
	}
	if progress <= 0 {
		return body.Hidden(true)
	}

	// 2. 绘制正文，并在过渡时裁切到当前高度。
	var inner ui.Element
	body.Children(func() {
		inner = ui.Column(c).Shrink(0).Gap(t.Space(2)).Padding(padding[0], padding[1], padding[2], padding[3])
		inner.Children(content)
	})
	if progress < 1 {
		body.Height(inner.Bounds().H * progress)
	}
	return body
}
