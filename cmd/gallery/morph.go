package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	morphIndex  = ui.NewSignal(0)
	morphValues = []string{"Reading files", "Reading config", "Running tests", "Running 3 tests", "正在读取文件", "正在运行测试"}
)

func init() {
	register(page{name: "MorphText", order: 46, view: func() {
		theme := kit.GetTheme()
		pageBody(func() {
			ui.Column().Style(s.Gap(theme.Space(2))).Children(func() {
				kit.MorphText(func() string { return t(morphValues[morphIndex.Get()]) })
				kit.Button(t("Next status")).OnClick(func() {
					morphIndex.Set((morphIndex.Peek() + 1) % len(morphValues))
				})
			})
		})
	}})
}
