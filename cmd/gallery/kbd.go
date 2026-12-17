package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Kbd", order: 20, view: func() {
		pageBody(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(t("Open the command palette"))
				kit.Kbd("⌘K")
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(t("New conversation"))
				kit.Kbd("Ctrl+N")
			})
		})
	}})
}
