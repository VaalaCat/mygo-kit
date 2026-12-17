package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var overviewTab = ui.NewSignal(0)

func init() {
	register(page{name: "Overview", order: 0, view: func() {
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Padding(24), s.Gap(24)).Children(func() {
				kit.GetTheme().TextRole(ui.Text(t("A focused native workspace")), kit.TextTitle)

				ui.Text(t("Continuous panels, compact toolbars and a clear type hierarchy.\nReusable Go controls, without another application runtime.")).Style(s.TextColor(kit.GetTheme().Colors.TextSecondary))
				kit.Divider(kit.DividerHorizontal)
				kit.Tabs(overviewTab, []string{t("Preview"), t("Source"), t("Details")})
				kit.Markdown("## Reading, without a webview\n\nThe component library adds **one visual language** over MyGo's native behavior. Keyboard, selection and IME stay with the framework.\n\n- [x] Semantic One Light / One Dark themes\n- [x] Compact controls and shared borders\n- [ ] Your application's next feature\n\n```go\nkit.ApplyTheme(kit.OneLight())\nkit.Button(\"Open\").OnClick(func() {\n    // application action\n})\n```", kit.MarkdownOpt{})
				ui.Row().Style(s.Gap(8)).Children(func() {
					kit.PrimaryButton(t("Open the workspace")).OnClick(func() {
						showPage("Workspace")
					})
					kit.Button(t("Documentation"))
				})
			})
		})
	}})
}
