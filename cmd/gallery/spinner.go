package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Spinner", order: 22, view: func() {
		pageBody(func() {
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				kit.Spinner(12)
				kit.Spinner(16)
				kit.Spinner(24)
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					kit.Spinner(14)

					ui.Text(t("Thinking…")).Style(s.TextColor(kit.GetTheme().Colors.TextSecondary))
				})
			})
		})
	}})
}
