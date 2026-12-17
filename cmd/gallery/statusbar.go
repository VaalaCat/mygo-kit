package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var statusActive = ui.NewSignal(false)

func init() {
	register(page{name: "StatusBar", order: 24, view: func() {
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.Spacer()
			kit.StatusBar(func() {
				ui.DynamicOn(statusActive.Get, func(active bool) {
					button := kit.StatusButton(kit.IconPanelLeft, t("Toggle sidebar"), active)
					kit.Tooltip(button, t("Toggle sidebar"))
					button.OnClick(func() {
						statusActive.Set(!statusActive.Peek())
					})
				})
				ui.Text(t("Connected"))
				ui.Spacer()
				kit.StatusButton(kit.IconPanelBottom, t("Terminal"), false)
				kit.StatusButton(kit.IconPanelRight, t("Outline"), true)
			})
		})
	}})
}
