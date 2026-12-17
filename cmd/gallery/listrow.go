package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var listRowSelected = ui.NewSignal("Refactor the parser")

func init() {
	register(page{name: "ListRow", order: 16, view: func() {
		theme := kit.GetTheme()
		list := func(title string, rows func()) {
			ui.Column().Key(title).Style(s.Gap(0), s.Width(300)).Children(func() {
				kit.GetTheme().TextRole(ui.Text(t(title)), kit.TextCaption).Style(s.TextColor(theme.Colors.TextSecondary), s.Padding(0, 0, 4, 0))

				ui.Column().Style(s.Gap(0), s.Background(theme.Colors.Panel)).Children(rows)
			})
		}
		row := func(opt kit.ListRowOpt) {
			renderOpt := opt
			if opt.Icon != kit.IconFolder && opt.Icon != kit.IconFileText && opt.Title != "local · 001" {
				renderOpt.Title = t(opt.Title)
				if opt.Description != "" {
					renderOpt.Description = t(opt.Description)
				}
			}

			kit.ListRow(renderOpt).OnClick(func() {
				listRowSelected.Set(opt.Title)
			})
		}
		pageBody(func() {
			ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
				ui.Dynamic(func() {
					list("Single line · icon · selection", func() {
						for _, name := range []string{"Refactor the parser", "Fix flaky test", "Explain this error"} {
							row(kit.ListRowOpt{Icon: kit.IconMessageSquare, Title: name, Selected: name == listRowSelected.Get()})
						}
					})
				})
				list("Two lines (44) · trailing", func() {
					row(kit.ListRowOpt{Title: "Add retry to the client", Description: "openvaala · 3 minutes ago", Trailing: func() { kit.Spinner(kit.IconSizeDefault) }})
					row(kit.ListRowOpt{Title: "Update the changelog", Description: "docs · yesterday", Trailing: func() { kit.StatusDot(theme.Colors.Accent).Label(t("Unread")) }})
					row(kit.ListRowOpt{Title: "Draft release notes", Description: "docs · 2 days ago"})
				})
			})
			ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
				list("Depth (16 per level)", func() {
					row(kit.ListRowOpt{Icon: kit.IconFolder, Title: "internal"})
					row(kit.ListRowOpt{Icon: kit.IconFolder, Title: "desktop", Depth: 1})
					row(kit.ListRowOpt{Icon: kit.IconFileText, Title: "composer.go", Depth: 2})
					row(kit.ListRowOpt{Icon: kit.IconFileText, Title: "settings.go", Depth: 2})
				})
				ui.Dynamic(func() {
					list("Actions on hover / selected / focus", func() {
						for _, name := range []string{"Hover this row", "Or select it", "Tab into it"} {
							row(kit.ListRowOpt{Icon: kit.IconBot, Title: name, Selected: name == listRowSelected.Get(), Trailing: func() { kit.Badge(t("local"), kit.BadgeNeutral) }, Buttons: []kit.IconAction{{Icon: kit.IconEllipsis, Label: t("More")}}})
						}
					})
				})
			})
			list("Trailing text on the title baseline · disabled", func() {
				row(kit.ListRowOpt{Icon: kit.IconTerminal, Title: "local · 001", Trailing: func() {
					theme.TextRole(ui.Text(t("running")), kit.TextCaption).Style(s.TextColor(theme.Colors.TextSecondary))
				}})
				kit.ListRow(kit.ListRowOpt{Icon: kit.IconBan, Title: t("Unavailable")}).Disabled(true)
			})
		})
	}})
}
