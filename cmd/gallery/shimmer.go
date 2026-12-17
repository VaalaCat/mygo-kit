package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Shimmer", order: 45, view: func() {
		theme := kit.GetTheme()
		pageBody(func() {
			ui.Column().Style(s.Gap(theme.Space(2))).Children(func() {
				kit.Shimmer(t("Thinking…"))
				kit.Shimmer(t("Generating a title for this conversation"))
				kit.Shimmer("正在思考…")
			})
		})
	}})
}
