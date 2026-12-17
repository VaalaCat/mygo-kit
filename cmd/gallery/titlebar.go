package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "TitleBar", order: 25, view: func() {
		ui.Column().Style(s.Grow(1)).Children(func() {
			kit.TitleBar(func() {
				kit.IconButton(kit.IconFolder, t("Workspace"))
				ui.Text("~/code/project")
			})
			kit.EmptyState(t("Window content"), t("The title bar drags the window and keeps clear of system buttons."))
		})
	}})
}
