package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var progressValue = ui.NewSignal(float32(.42))

func init() {
	register(page{name: "Progress", order: 23, view: func() {
		pageBody(func() {
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				for _, value := range []float32{0, .14, .25, .5, .84, .85, .94, .95, 1} {
					kit.ProgressRing(value, 20)
				}
			})
			sectionTitle(t("ProgressBar (4 high)"))
			ui.Column().Style(s.Gap(8), s.Width(320)).Children(func() {
				kit.ProgressBar(0)
				kit.ProgressBar(.25)
				ui.DynamicOn(progressValue.Get, func(v float32) { kit.ProgressBar(v) })
				kit.ProgressBar(1)
			})
			sectionTitle(t("Context usage"))
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(progressValue.Get, func(v float32) { kit.ProgressRing(v, 16) })

				ui.Text(t("Context window")).Style(s.TextColor(kit.GetTheme().Colors.TextSecondary))

				kit.Button("−10%").OnClick(func() {
					progressValue.Set(max(progressValue.Peek()-.1, 0))
				})
				kit.Button("+10%").OnClick(func() {
					progressValue.Set(min(progressValue.Peek()+.1, 1))
				})
			})
		})
	}})
}
