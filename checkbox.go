package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// checkBoxSize 是复选框方框的边长，Checkbox 与 Markdown 任务列表共用。
const checkBoxSize = 16

// Checkbox 创建复选框及可点击标签；传入浮层的共享高亮信号时使用菜单行尺寸。
func Checkbox(checked *ui.Signal[bool], label string, popoverHighlight ...*ui.Signal[ui.Element]) ui.Element {
	var highlight *ui.Signal[ui.Element]
	if len(popoverHighlight) > 0 {
		highlight = popoverHighlight[0]
	}
	return checkboxControl(checked, label, false, highlight, nil)
}

// SheetCheckbox 将复选框与抽屉选项的前导图标和文字对齐。
func SheetCheckbox(checked *ui.Signal[bool], label string) ui.Element {
	t := GetTheme()
	return Checkbox(checked, label).Style(s.Height(t.Metrics.RowHeight), s.PaddingX(t.RowInset()), s.NoShrink(true))
}

func checkboxControl(checked *ui.Signal[bool], label string, setting bool, highlight *ui.Signal[ui.Element], partlyChecked func() bool) ui.Element {
	// 1. 创建复选项并设置普通或菜单行的尺寸。
	t := GetTheme()

	e := ui.CheckboxBase(checked).Style(s.Height(t.Metrics.ControlHeight), s.Gap(t.Space(2)), s.Align(s.Center)).Label(label).FocusRing(false)
	mixed := func() bool { return partlyChecked != nil && partlyChecked() }
	if partlyChecked != nil {
		e.AccessMixed(mixed)
	}
	boxSize, boxInset := float32(checkBoxSize), float32(0)
	inPopover := highlight != nil
	if inPopover {
		stylePopupRow(&t, e, false)
		stylePopoverHighlight(e, highlight)
		boxSize = IconSizeDefault
		boxInset = (IconSizeLarge - boxSize) / 2
	}
	// 2. 绘制复选框和标签。
	e.Children(func() {
		box := ui.Box().Style(s.Width(boxSize), s.Height(boxSize), s.Margin(0, boxInset), s.Radius(t.Metrics.Radius), s.BorderWidth(1), s.BorderColor(func() s.Color {
			if setting && !checked.Get() && !mixed() {
				return t.Colors.TextSecondary
			}
			return t.Colors.Border
		})).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !inPopover && e.FocusVisible() && !p.Disabled() {
				paintFocusRing(p, r, &t, t.Metrics.Radius)
			}
		})
		ui.Effect(func() { e.FocusVisible(); box.Repaint() })
		box.Style(s.Background(func() s.Color {
			if checked.Get() || mixed() {
				return t.Colors.Accent
			}
			return s.Transparent
		})).Draw(func(p *ui.Painter, r ui.Rect) {
			if mixed() {
				line := &ui.Path{}
				line.MoveTo(r.X+r.W/4, r.Center().Y).LineTo(r.X+3*r.W/4, r.Center().Y)
				p.StrokePath(line, 1.5, t.Colors.AccentText)
			} else if checked.Peek() {
				checkMark(p, r, t.Colors.AccentText)
			}
		})
		if label != "" {
			t.TextRole(ui.Text(label), TextUI)
		}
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
