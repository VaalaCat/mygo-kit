package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "Virtual list", order: 35, view: func() {
		items := make([]int, 10000)
		for i := range items {
			items[i] = i
		}
		kit.List(items, func(i int) int { return i }, func(i int, _ ui.ListRow) {
			ui.Row().Style(s.Height(float32(28+i%3*8)), s.Padding(0, 16), s.Align(s.Center)).Children(func() {
				ui.Textf(t("Item %05d"), i).Style(s.Font(kit.GetTheme().Typography.MonoFont))
				ui.Spacer()

				ui.Text(t("Variable height")).Style(s.TextColor(kit.GetTheme().Colors.TextSecondary))
			})
		}).Style(s.Grow(1))
	}})
}
