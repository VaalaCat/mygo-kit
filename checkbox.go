package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// checkBoxSize 是复选框方框的边长，Checkbox 与 Markdown 任务列表共用。
const checkBoxSize = 16

// Checkbox 创建复选框及可点击标签；传入浮层的共享高亮信号时使用菜单行尺寸。
func Checkbox(checked *ui.Signal[bool], label string, popoverHighlight ...*ui.Signal[ui.Element]) ui.Element {
	// 1. 创建复选项并设置普通或菜单行的尺寸。
	t := GetTheme()

	e := ui.CheckboxBase(checked).Style(s.Height(t.Metrics.ControlHeight), s.Gap(t.Space(2)), s.Align(s.Center)).Label(label).FocusRing(false)
	boxSize, boxInset := float32(checkBoxSize), float32(0)
	inPopover := len(popoverHighlight) > 0 && popoverHighlight[0] != nil
	if inPopover {
		stylePopupRow(&t, e, false)
		stylePopoverHighlight(e, popoverHighlight[0])
		boxSize = IconSizeDefault
		boxInset = (IconSizeLarge - boxSize) / 2
	}
	// 2. 绘制复选框和标签。
	e.Children(func() {
		box := ui.Box().Style(s.Width(boxSize), s.Height(boxSize), s.Margin(0, boxInset), s.Radius(t.Metrics.Radius), s.BorderWidth(1), s.BorderColor(t.Colors.Border)).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !inPopover && e.FocusVisible() && !p.Disabled() {
				paintFocusRing(p, r, &t, t.Metrics.Radius)
			}
		})
		ui.Effect(func() { e.FocusVisible(); box.Repaint() })
		box.Style(s.Background(func() s.Color {
			if checked.Get() {
				return t.Colors.Accent
			}
			return s.Transparent
		})).Draw(func(p *ui.Painter, r ui.Rect) {
			if checked.Peek() {
				checkMark(p, r, t.Colors.AccentText)
			}
		})
		t.TextRole(ui.Text(label), TextUI)
	})
	return e
}

// checkMark 在 r 内画选中的勾；勾形按 16 见方的方框设计，其他边长等比缩放。
func checkMark(p *ui.Painter, r ui.Rect, color s.Color) {
	// 1. 三个折点按方框边长换算，描边固定 1.5。
	unit := r.W / checkBoxSize
	path := &ui.Path{}
	path.MoveTo(r.X+4*unit, r.Y+8*unit).LineTo(r.X+7*unit, r.Y+11*unit).LineTo(r.X+12*unit, r.Y+5*unit)
	p.StrokePath(path, 1.5, color)
}
