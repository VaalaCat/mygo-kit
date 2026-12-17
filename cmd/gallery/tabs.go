package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var tabsSelected = ui.NewSignal(0)

func init() {
	register(page{name: "Tabs", order: 14, view: func() {
		ui.Column().Style(s.Grow(1), s.Gap(0)).Children(func() {
			kit.Tabs(tabsSelected, []string{t("General"), t("Editor"), t("Advanced")})
			ui.Text(func() string {
				return []string{t("General settings"), t("Editor settings"), t("Advanced settings")}[tabsSelected.Get()]
			}).Style(s.Padding(16))
		})
	}})
}
