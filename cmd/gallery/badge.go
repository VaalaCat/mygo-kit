package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Badge", order: 21, view: func() {
		pageBody(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				kit.Badge(t("Neutral"), kit.BadgeNeutral)
				kit.Badge(t("Accent"), kit.BadgeAccent)
				kit.Badge(t("Success"), kit.BadgeSuccess)
				kit.Badge(t("Warning"), kit.BadgeWarning)
				kit.Badge(t("Danger"), kit.BadgeDanger)
			})
			kit.Divider(kit.DividerHorizontal)
			theme := kit.GetTheme()
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				for _, state := range []struct {
					label string
					color s.Color
				}{{"Connected", theme.Colors.Success}, {"Connecting", theme.Colors.Warning}, {"Failed", theme.Colors.Danger}, {"Unread", theme.Colors.Accent}} {
					ui.Row().Key(state.label).Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						kit.StatusDot(state.color).Label(t(state.label))
						ui.Text(t(state.label))
					})
				}
			})
		})
	}})
}
