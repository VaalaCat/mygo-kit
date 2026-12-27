package main

import (
	"fmt"
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var menuLast = ui.NewSignal("(none)")
var menuRatio = ui.NewSignal(60.0)

func init() {
	register(page{name: "Menu", order: 54, view: func() {
		theme := kit.GetTheme()
		pick := func(name string) func() { return func() { menuLast.Set(name) } }
		items := []kit.MenuItem{
			{Icon: kit.IconPencil, Title: t("Rename"), Shortcut: "F2", OnSelect: pick("Rename")},
			{Icon: kit.IconGitFork, Title: t("Fork"), OnSelect: pick("Fork")},
			{Icon: kit.IconCopy, Title: t("Export"), Disabled: true, OnSelect: pick("Export")},
			{Separator: true},
			{Icon: kit.IconArchive, Title: t("Archive"), Shortcut: "⌘E", OnSelect: pick("Archive")},
			{Icon: kit.IconX, Title: t("Delete"), Danger: true, OnSelect: pick("Delete")},
		}
		pageBody(func() {
			sectionTitle(t("MenuButton (Up/Down, Enter, Esc, first letter)"))
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				kit.MenuButton(kit.IconButton(kit.IconEllipsis, t("More")), items)
				kit.MenuButton(kit.Button(t("Scale")), []kit.MenuItem{
					{Title: t("Scale"), KeepOpen: true, State: func() kit.MenuItemState { return kit.MenuItemState{Value: fmt.Sprintf("%.0f%%", menuRatio.Get())} }},
					{Title: t("Scale"), Slider: &kit.MenuSlider{Value: menuRatio, Min: 20, Max: 100, Step: 5}},
				})
				kit.MenuButton(kit.ToolButton(kit.IconFolder, t("Workspace"), true), []kit.MenuItem{
					{Title: t("Local"), OnSelect: pick("Local")}, {Title: t("Remote"), OnSelect: pick("Remote")}, {Title: t("Sandbox"), OnSelect: pick("Sandbox")},
				})
			})

			ui.Text(func() string { return t("Last chosen: ") + t(menuLast.Get()) }).Style(s.TextColor(theme.Colors.TextSecondary))
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("ContextMenu (right click, Shift+F10 or the Menu key while focused)"))

			area := ui.Column().Key("context-area").Style(s.Height(120), s.Width(360), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.Metrics.RadiusLarge)).Focusable().Children(func() {
				ui.Text(t("Right click here")).Style(s.TextColor(theme.Colors.TextSecondary))
			})
			kit.ContextMenu(area, items)
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("ContextMenu on Selectable text (drag to select, then right click: Copy is built in)"))

			text := ui.Column().Key("context-text").Style(s.Width(360), s.Gap(4), s.Padding(12), s.Radius(theme.Metrics.RadiusLarge)).Selectable().Children(func() {
				ui.Text(t("Select any part of this text, then right click."))

				ui.Text(t("The menu is kit's own, not the system's.")).Style(s.TextColor(theme.Colors.TextSecondary))
			})
			kit.ContextMenu(text, items)
		})
	}})
}
