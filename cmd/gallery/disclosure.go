package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	"github.com/VaalaCat/mygo/ui"
)

var disclosureOpen = ui.NewSignal(true)

func init() {
	register(page{name: "Disclosure", order: 15, view: func() {
		pageBody(func() {
			kit.Disclosure(t("More settings"), disclosureOpen, func() { ui.Text(t("Native keyboard behavior, independently styled.")) })
		})
	}})
}
