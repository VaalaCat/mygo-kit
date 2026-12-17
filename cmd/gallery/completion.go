package main

import (
	"strings"

	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	completionText  = ui.NewSignal("/re")
	completionState = ui.NewSignal(0)
	completionPick  = ui.NewSignal("(none)")
)

var completionSkills = []kit.CompletionItem{
	{Icon: kit.IconBookOpen, Title: "/review", Description: "Review the pending changes and list the problems found"},
	{Icon: kit.IconBookOpen, Title: "/refactor", Description: "Restructure code without changing its behavior"},
	{Icon: kit.IconBookOpen, Title: "/release-notes", Description: "Draft release notes from the commit history"},
	{Icon: kit.IconBookOpen, Title: "/rename", Description: "Rename a symbol everywhere"},
	{Icon: kit.IconBookOpen, Title: "/research", Description: "Read the code and answer a question"},
	{Icon: kit.IconBookOpen, Title: "/rebase", Description: "Rebase the branch"},
	{Icon: kit.IconBookOpen, Title: "/retry", Description: "Retry the last tool call"},
	{Icon: kit.IconBookOpen, Title: "/revert", Description: "Revert a commit"},
	{Icon: kit.IconBookOpen, Title: "/rewrite", Description: "Rewrite the selected text"},
	{Icon: kit.IconBookOpen, Title: "/restore", Description: "Restore a deleted file"},
}

func init() {
	register(page{name: "CompletionMenu", order: 55, view: func() {
		theme := kit.GetTheme()
		ui.Column().Style(s.Grow(1), s.Padding(24), s.Gap(16)).Children(func() {
			kit.Segmented(completionState, []string{t("Items"), t("Loading"), t("Empty"), t("Error")}).Label(t("State")).Style(s.AlignSelf(s.Start))

			ui.Text(func() string {
				return t("Last chosen: ") + t(completionPick.Get()) + t("   (type / to open; Up/Down, Enter or Tab, Esc)")
			}).Style(s.TextColor(theme.Colors.TextSecondary))
			ui.Spacer()
			// 1. 输入框在页面底部，补全浮层浮在它上方，输入区高度不变。

			box := ui.Column().Key("composer").Style(s.Padding(theme.Space(2)), s.Radius(theme.Metrics.RadiusLarge), s.Background(theme.Colors.Canvas))
			var input *ui.TextAreaElement
			box.Children(func() {
				input = kit.TextAreaWith(completionText, kit.InputOpt{Borderless: true, Placeholder: t("Message, / for skills")})
				input.Label(t("Message")).Style(s.MinHeight(theme.Space(12)))
			})
			options := func() kit.CompletionOpt {
				opt := kit.CompletionOpt{Open: strings.HasPrefix(completionText.Get(), "/"), Empty: t("No matching skills")}
				switch completionState.Get() {
				case 0:
					query := strings.TrimPrefix(completionText.Get(), "/")
					for _, item := range completionSkills {
						if strings.Contains(item.Title, query) {
							item.Description = t(item.Description)
							opt.Items = append(opt.Items, item)
						}
					}
				case 1:
					opt.Loading = true
				case 3:
					opt.Error = t("Could not load skills: connection refused")
				}
				return opt
			}
			kit.CompletionMenu(box, input, options, func(i int) {
				title := options().Items[i].Title
				completionPick.Set(title)
				completionText.Set(title + " ")
			})
		})
	}})
}
