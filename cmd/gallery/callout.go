package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Callout", order: 43, view: func() {
		theme := kit.GetTheme()
		pageBody(func() {
			ui.Column().Style(s.MaxWidth(640), s.Gap(theme.Space(2))).Children(func() {
				kit.Callout(kit.CalloutError, t("Model request failed"), t("The provider returned 429: rate limit exceeded. Retry in a few seconds."), func() {
					kit.Button(t("Resend"))
				})
				kit.Callout(kit.CalloutWarning, t("Context is nearly full"), t("86% of the window is used; older turns may be compacted."), nil)
				kit.Callout(kit.CalloutInfo, t("Conversation forked"), "", func() {
					kit.Button(t("Open"))
					kit.IconButton(kit.IconX, t("Dismiss"))
				})
			})
		})
	}})
}
