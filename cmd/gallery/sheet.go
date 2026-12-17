package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var sheetLeft, sheetRight = ui.NewSignal(false), ui.NewSignal(false)

func init() {
	register(page{name: "Sheet", order: 26, view: func() {
		pageBody(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				kit.Button(t("Open left sheet")).OnClick(func() {
					sheetLeft.Set(true)
				})
				kit.Button(t("Open right sheet")).OnClick(func() {
					sheetRight.Set(true)
				})
			})
			kit.Sheet(sheetLeft, kit.SheetLeft, 280, func() {
				kit.Header(t("Conversations"), nil)

				ui.Text(t("Click the backdrop or press Escape.")).Style(s.Padding(12), s.TextColor(kit.GetTheme().Colors.TextSecondary))
			})
			kit.Sheet(sheetRight, kit.SheetRight, 360, func() {
				kit.Header(t("Details"), nil)

				ui.Text(t("A drawer from the right edge.")).Style(s.Padding(12), s.TextColor(kit.GetTheme().Colors.TextSecondary))
			})
		})
	}})
}
