package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var segmentedAppearance, segmentedView, segmentedSections, segmentedFull, segmentedDisabled = ui.NewSignal(0), ui.NewSignal(1), ui.NewSignal(0), ui.NewSignal(1), ui.NewSignal(0)

func init() {
	register(page{name: "Segmented", order: 51, view: func() {
		pageBody(func() {
			sectionTitle(t("Text only, hugging content (arrows move the choice)"))

			kit.Segmented(segmentedAppearance, []string{t("System"), t("Light"), t("Dark")}).Label(t("Appearance")).Style(s.AlignSelf(s.Start))
			sectionTitle(t("Two segments, second selected"))
			kit.Segmented(segmentedView, []string{t("Conversations"), t("Archive")}).Label(t("View")).Style(s.AlignSelf(s.Start))
			sectionTitle(t("With icons and tooltips"))
			sections := []kit.SegmentedItem{
				{Icon: kit.IconFolder, Label: t("Workspace"), Tooltip: t("Executor and directory")},
				{Icon: kit.IconServerCog, Label: "MCP", Tooltip: t("Connected MCP servers")},
				{Icon: kit.IconBookOpen, Label: t("Skill"), Tooltip: t("Skills this conversation can use")},
			}
			kit.SegmentedWith(segmentedSections, sections, kit.SegmentedOpt{}).Label(t("Sections")).Style(s.AlignSelf(s.Start))
			sectionTitle(t("Full width, equal segments"))
			kit.SegmentedWith(segmentedFull, sections, kit.SegmentedOpt{FullWidth: true}).Label(t("Full width"))
			sectionTitle(t("Disabled"))
			kit.Segmented(segmentedDisabled, []string{t("One"), t("Two"), t("Three")}).Label(t("Disabled")).Disabled(true).Style(s.AlignSelf(s.Start))
		})
	}})
}
