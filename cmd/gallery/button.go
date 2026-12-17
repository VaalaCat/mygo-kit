package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Button", order: 10, view: func() {
		pageBody(func() {
			sectionTitle(t("Actions"))
			ui.Row().Style(s.Gap(8)).Children(func() {
				kit.Button(t("Ghost"))
				kit.PrimaryButton(t("Primary"))
				kit.DangerButton(t("Delete"))
				kit.Button(t("Disabled")).Disabled(true)
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Icon and tool buttons"))
			ui.Row().Style(s.Gap(8)).Children(func() {
				kit.IconButton(kit.IconSettings, t("Settings"))
				kit.IconButton(kit.IconPlus, t("Add"))
				kit.ToolButton(kit.IconBranch, "main", true)
				kit.ToolButton(kit.IconFolder, t("Workspace"), false)
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("IconButtonTip (hover for the tooltip)"))
			ui.Row().Style(s.Gap(8)).Children(func() {
				kit.IconButtonTip(kit.IconCopy, t("Copy"))
				kit.IconButtonTip(kit.IconRefresh, t("Refresh"))
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Compact icon button (20)"))
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				kit.IconButton(kit.IconCopy, t("Copy"))
				kit.IconButton(kit.IconX, t("Close"))
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Flush buttons align with the text line above"))
			ui.Column().Style(s.Gap(0), s.Align(s.Start)).Children(func() {
				ui.Text(t("Provider list")).Style(s.TextColor(kit.GetTheme().Colors.TextSecondary))
				kit.FlushButton(t("Refresh"))
				kit.FlushButton(t("Disabled")).Disabled(true)
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Link"))
			kit.Link(t("MyGo documentation"))
		})
	}})
}
