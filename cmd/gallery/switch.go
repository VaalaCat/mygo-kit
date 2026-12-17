package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var switchOn, switchOff, switchBare = ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)

func init() {
	register(page{name: "Switch", order: 50, view: func() {
		pageBody(func() {
			sectionTitle(t("With label (the whole row toggles; Space toggles while focused)"))
			ui.Row().Style(s.Gap(24)).Children(func() {
				kit.Switch(switchOn, t("Reduce motion"))
				kit.Switch(switchOff, t("Notify when done"))
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Track only (name it with Label)"))
			kit.Switch(switchBare, "").Label(t("Auto-save")).Style(s.AlignSelf(s.Start))
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Disabled (framework opacity)"))
			ui.Row().Style(s.Gap(24)).Children(func() {
				kit.Switch(switchOn, t("On")).Disabled(true)
				kit.Switch(switchOff, t("Off")).Disabled(true)
			})
		})
	}})
}
