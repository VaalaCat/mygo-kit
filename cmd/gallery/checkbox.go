package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	"github.com/VaalaCat/mygo/ui"
)

var checkboxChecked = ui.NewSignal(false)

func init() {
	register(page{name: "Checkbox", order: 13, view: func() {
		pageBody(func() {
			kit.Checkbox(checkboxChecked, t("Auto-save"))

			kit.Checkbox(checkboxChecked, t("Disabled")).Disabled(true)
		})
	}})
}
