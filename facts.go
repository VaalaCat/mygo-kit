package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Fact 是一行事实：标签与值。
type Fact struct {
	Label, Value string
	Activate     func()
	Running      func() bool
	LiveValue    func() string
}

// factLabelWidth 是 Facts 标签列的宽度。
const factLabelWidth float32 = 112

// Facts 创建两列事实组（标签列宽 112，同一组事实的值共用一条左对齐线）：左列标签用 12/16 次要色，右列值用等宽 12/20 并可选择，两列按首行基线对齐。
func Facts(facts ...Fact) ui.Element {
	// 1. 行与行之间不留间距，列宽固定让所有值共用左对齐线。
	t := GetTheme()
	return ui.Column().Style(s.Gap(0)).Children(func() {
		for i, fact := range facts {
			ui.Row().Key(i).Style(s.Gap(t.Space(3)), s.Align(s.Baseline)).Children(func() {
				t.TextRole(ui.Text(fact.Label).Style(s.SingleLine(true), s.Width(factLabelWidth), s.NoShrink(true)), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
				if fact.Activate != nil {
					ui.ButtonBase().Style(s.Align(s.Center), s.Gap(t.Space(1))).Label(fact.Value).OnClick(fact.Activate).Children(func() {
						t.TextRole(ui.Text(fact.Value), TextCode).Style(s.TextColor(t.Colors.Accent))
						ui.Icon(IconChevronRight).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall))
					})
					return
				}
				if fact.Running != nil {
					ui.Show(fact.Running, func() {
						spinnerWithColor(IconSizeLarge, t.Colors.TextSecondary).Style(s.AlignSelf(s.Center)).AccessHidden(true)
					})
				}
				value := fact.LiveValue
				if value == nil {
					value = func() string { return fact.Value }
				}
				t.TextRole(ui.Text(value).Selectable().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)), TextCode)
			})
		}
	})
}
