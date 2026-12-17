package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "ActivityCard", order: 41, view: func() {
		theme := kit.GetTheme()
		code := func(s string, color style.Color) {
			theme.TextRole(ui.Text(s), kit.TextCode).Style(style.TextColor(color))
		}
		inspect := func() { kit.IconButton(kit.IconBug, t("Inspect")).Style(style.TextColor(theme.Colors.TextSecondary)) }
		pageBody(func() {
			ui.Column().Style(style.MaxWidth(640), style.Gap(0)).Children(func() {
				kit.ActivityCard(ui.NewSignal(false), kit.ActivityCardOpt{Icon: kit.IconTerminal, Title: "bash", Summary: "go test -race ./... -count=1", Status: kit.ActivityRunning}, inspect, func() {
					code("$ go test -race ./... -count=1", theme.Colors.Text)
					code("ok  github.com/VaalaCat/mygo-kit  3.2s", theme.Colors.TextSecondary)
				})
				kit.ActivityCard(ui.NewSignal(true), kit.ActivityCardOpt{Icon: kit.IconFileText, Title: "read_file", Summary: "internal/desktop/app.go" + t(" · lines 1-120")}, inspect, func() {
					code("package desktop", theme.Colors.Text)
					code("// App is the desktop shell.", theme.Colors.TextSecondary)
					code("type App struct{ ... }", theme.Colors.Text)
				})
				kit.ActivityCard(ui.NewSignal(false), kit.ActivityCardOpt{Icon: kit.IconPencil, Title: "apply_patch", Summary: "internal/desktop/chat.go", Status: kit.ActivityFailed}, inspect, func() {
					code("patch does not apply: context mismatch at line 42", theme.Colors.Danger)
				})
				kit.ActivityCard(ui.NewSignal(false), kit.ActivityCardOpt{Icon: kit.IconTriangleAlert, Title: t("Model call failed"), Tone: kit.ActivityDanger}, nil, func() {
					code("rate_limit: too many requests", theme.Colors.Danger)
				})
				kit.ActivityCard(ui.NewSignal(false), kit.ActivityCardOpt{Icon: kit.IconBot, Title: "spawn_agent", Summary: t("review the diff of the last commit"), Status: kit.ActivityInterrupted}, nil, nil)
				kit.ActivityCard(ui.NewSignal(false), kit.ActivityCardOpt{Icon: kit.IconBan, Title: t("Turn interrupted"), Tone: kit.ActivityWarning}, nil, nil)
				kit.ActivityCard(ui.NewSignal(true), kit.ActivityCardOpt{Icon: kit.IconBrain, Title: t("Thinking"), Shimmer: true}, nil, func() { ui.Text(t("Reasoning in progress.")) })
				kit.ActivityCard(ui.NewSignal(false), kit.ActivityCardOpt{Icon: kit.IconReplace, Title: t("Model changed from A to B")}, nil, nil)
			})
		})
	}})
}
