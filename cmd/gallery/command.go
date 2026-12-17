package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	commandOpen   = ui.NewSignal(false)
	commandResult = ui.NewSignal("(none)")
)

func init() {
	register(page{name: "CommandPalette", order: 28, view: func() {
		pageBody(func() {
			kit.Button(t("Open command palette")).Style(s.AlignSelf(s.Start)).OnClick(func() {
				commandOpen.Set(true)
			})

			ui.Text(func() string { return t("Last command: ") + t(commandResult.Get()) }).Style(s.TextColor(kit.GetTheme().Colors.TextSecondary))
			kit.CommandPalette(commandOpen, []kit.Command{
				{ID: "conversation.new", Title: t("New conversation"), Group: t("Conversation"), Keys: "⌘N", Icon: kit.IconPlus},
				{ID: "conversation.archive", Title: t("Archive conversation"), Group: t("Conversation"), Keys: "⌘E"},
				{ID: "conversation.delete", Title: t("Delete conversation"), Group: t("Conversation"), Disabled: true},
				{ID: "view.sidebar", Title: t("Toggle sidebar"), Group: t("View"), Keys: "⌘B", Icon: kit.IconPanelLeft},
				{ID: "view.terminal", Title: t("Toggle terminal"), Group: t("View"), Keys: "⌘J", Icon: kit.IconTerminal},
				{ID: "app.settings", Title: t("Open settings"), Group: t("Application"), Keys: "⌘,", Icon: kit.IconSettings},
			}, commandResult.Set)
		})
	}})
}
