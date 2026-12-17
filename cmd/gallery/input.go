package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	inputValue     = ui.NewSignal("")
	invalidValue   = ui.NewSignal("not a valid name")
	readOnlyValue  = ui.NewSignal("provider-id")
	searchValue    = ui.NewSignal("")
	longLeading    = ui.NewSignal("/Users/example/projects/workspace/packages/application/internal/desktop/very/long/nested/directory/name")
	borderless     = ui.NewSignal("")
	areaBorderless = ui.NewSignal("")
)

func init() {
	register(page{name: "Input", order: 11, view: func() {
		pageBody(func() {
			sectionTitle(t("TextInput"))

			kit.TextInput(inputValue).Placeholder(t("A project name")).Label(t("Name"))
			sectionTitle(t("TextArea"))
			kit.TextArea(inputValue).Placeholder(t("Multi-line text and IME")).Label(t("Description")).Style(s.Height(100))
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Invalid"))
			kit.TextInputWith(invalidValue, kit.InputOpt{Invalid: true}).Label(t("Invalid name"))
			// 只读值没有边线和底色，看起来就是一段可选中复制的文字；文字起点、28 高与普通输入一致，放进 Field 时与可编辑字段对齐。
			sectionTitle(t("ReadOnly (a plain selectable value, aligned with editable fields)"))
			kit.Field(kit.FieldOpt{Label: t("Provider ID")}, func() ui.Element {
				return kit.TextInputWith(readOnlyValue, kit.InputOpt{ReadOnly: true}).Element
			})
			kit.Field(kit.FieldOpt{Label: t("Name (editable, for comparison)")}, func() ui.Element {
				return kit.TextInput(inputValue).Placeholder(t("A project name")).Element
			})
			sectionTitle(t("Leading icon"))
			kit.TextInputWith(searchValue, kit.InputOpt{Leading: kit.IconSearch, Placeholder: t("Search")}).Label(t("Search"))
			sectionTitle(t("Leading icon with long text (the text is clipped beside the icon)"))
			kit.TextInputWith(longLeading, kit.InputOpt{Leading: kit.IconFolder}).Label(t("Directory"))
			sectionTitle(t("Borderless (the surrounding box decides the look)"))

			box := ui.Column().Style(s.Gap(0), s.Padding(kit.GetTheme().Space(3)), s.Radius(kit.GetTheme().Metrics.RadiusLarge))
			box.Children(func() {
				kit.TextAreaWith(areaBorderless, kit.InputOpt{Borderless: true, Placeholder: t("Message")}).Label(t("Message")).Style(s.MinHeight(kit.GetTheme().Space(12)))
				kit.TextInputWith(borderless, kit.InputOpt{Borderless: true, Leading: kit.IconSearch, Placeholder: t("Filter")}).Label(t("Filter"))
			})
		})
	}})
}
