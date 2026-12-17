package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var workspaceState = kit.WorkspaceState{SidebarOpen: true, Right: kit.DockState{Open: true, ActivePanel: "outline"}, Bottom: kit.DockState{Open: true, ActivePanel: "terminal"}}

func init() {
	register(page{name: "Workspace", order: 29, full: true, view: func() {
		theme := kit.GetTheme()
		muted := func(text string) {
			ui.Text(text).Style(s.Padding(12), s.TextColor(theme.Colors.TextSecondary))
		}
		kit.Workspace(&workspaceState, kit.WorkspaceOpt{
			TitleBar: func() {
				kit.IconButton(kit.IconChevronLeft, t("Back to gallery")).OnClick(func() {
					showPage("Overview")
				})
				ui.Text("~/code/project")
			},
			Sidebar: func() {
				kit.Header(t("CONVERSATIONS"), nil)
				kit.Divider(kit.DividerHorizontal)
				for _, name := range []string{"Refactor the parser", "Fix flaky test", "Explain this error"} {
					kit.ListRow(kit.ListRowOpt{Title: t(name), Selected: name == "Fix flaky test"})
				}
			},
			Center: func() {
				kit.EmptyState(t("Conversation"), t("Drag the dividers; narrow the window below 900 to get sheets."))
			},
			RightPanels: []kit.Panel{
				{ID: "outline", Title: t("Outline"), Icon: kit.IconFiles, Content: func() { muted(t("Files touched by the agent")) }},
				{ID: "info", Title: t("Details"), Icon: kit.IconInfo, Content: func() { muted(t("Model, usage and context")) }},
			},
			BottomPanels: []kit.Panel{
				{ID: "terminal", Title: t("Terminal"), Icon: kit.IconTerminal, Content: func() { muted("$ go test ./...") }},
			},
			StatusLeft: func() {
				ui.Text(t("Connected"))
				kit.Badge(t("local"), kit.BadgeNeutral)
			},
			StatusRight: func() {
				kit.ProgressRing(.42, 14)
			},
		})
	}})
}
