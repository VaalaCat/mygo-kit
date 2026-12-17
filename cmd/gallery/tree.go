package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	treeChildren = map[string][]string{
		"workspace": {"cmd", "internal", "README.md"},
		"cmd":       {"gallery", "server"},
		"internal":  {"desktop", "runtime"},
	}
)

func init() {
	register(page{name: "Tree", order: 37, view: func() {
		kit.Tree([]string{"workspace"}, func(id string) string { return id }, func(id string) []string { return treeChildren[id] }, func(id string, _ ui.TreeRow) {
			ui.Row().Style(s.Height(28), s.Padding(0, 8), s.Align(s.Center)).Children(func() {
				ui.Text(id).Style(s.SingleLine(true))
			})
		}).Style(s.Grow(1))
	}})
}
