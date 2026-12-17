package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	selectChoice    = ui.NewSignal("One Light")
	selectModel     = ui.NewSignal("claude-sonnet-5-5")
	selectReasoning = ui.NewSignal("auto")
)

func init() {
	register(page{name: "Select", order: 12, view: func() {
		pageBody(func() {
			options := []kit.SelectOption{{Value: "One Light", Label: "One Light"}, {Value: "One Dark", Label: "One Dark"}, {Value: "System", Label: t("System")}}
			sectionTitle(t("Toolbar select"))
			kit.Select(selectChoice, kit.SelectOpt{Searchable: true, Options: options}).Label(t("Appearance")).Style(s.AlignSelf(s.Start))
			sectionTitle(t("Bordered select"))

			kit.Select(selectChoice, kit.SelectOpt{Bordered: true, Options: options}).Label(t("Theme")).Style(s.Width(240))
			sectionTitle(t("Descriptions and group headers"))
			models := []kit.SelectOption{
				{Label: "Anthropic", Header: true, Icon: kit.IconBot},
				{Value: "claude-sonnet-5-5", Label: "Claude Sonnet 5.5", Description: "Anthropic", Icon: kit.IconBot},
				{Value: "claude-opus-5", Label: "Claude Opus 5", Description: "Anthropic", Icon: kit.IconBot},
				{Label: "OpenAI", Header: true},
				{Value: "gpt-5", Label: "GPT-5", Description: "OpenAI"},
				{Value: "gpt-5-mini", Label: "GPT-5 mini", Description: "OpenAI", Disabled: true},
				{Label: t("Local"), Header: true, Icon: kit.IconMonitor},
				{Value: "qwen3", Label: "Qwen3 32B", Description: "Ollama", Icon: kit.IconMonitor},
			}
			kit.Select(selectModel, kit.SelectOpt{Searchable: true, Options: models, TriggerIcon: kit.IconBot}).Label(t("Model")).Style(s.AlignSelf(s.Start))
			sectionTitle(t("Custom trigger text (options read just the level)"))
			levels := []kit.SelectOption{{Value: "auto", Label: t("Auto")}, {Value: "low", Label: t("Low")}, {Value: "medium", Label: t("Medium")}, {Value: "high", Label: t("High")}}
			kit.Select(selectReasoning, kit.SelectOpt{Options: levels, TriggerLabel: func(selected kit.SelectOption) string { return t("Reasoning: ") + selected.Label }}).Label(t("Reasoning")).Style(s.AlignSelf(s.Start))
		})
	}})
}
