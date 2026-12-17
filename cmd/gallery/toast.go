package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Toast", order: 27, view: func() {
		pageBody(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				kit.Button(t("Info")).OnClick(func() {
					kit.ShowToast(kit.ToastOpt{Title: t("Conversation exported"), Kind: kit.ToastInfo})
				})
				kit.Button(t("Success with action")).OnClick(func() {
					kit.ShowToast(kit.ToastOpt{Title: t("Conversation archived"), Kind: kit.ToastSuccess, Action: t("Undo"), OnAction: func() {}})
				})
				kit.Button(t("Error")).OnClick(func() {
					kit.ShowToast(kit.ToastOpt{Title: t("Connection lost"), Description: t("The runtime stopped responding."), Kind: kit.ToastError})
				})
			})
		})
	}})
}
