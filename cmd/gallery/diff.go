package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"

	"github.com/VaalaCat/mygo/ui/editor"
)

var diffState = editor.DiffState{Old: editor.NewBuffer("package main\n\nfunc message() string {\n    return \"before\"\n}\n"), New: editor.NewBuffer("package main\n\nfunc message() string {\n    return \"native workspace\"\n}\n"), Layout: editor.DiffUnified, ExpandUnchanged: true}

func init() {
	register(page{name: "Diff", order: 33, view: func() {
		kit.Diff(&diffState, kit.DiffOpt{}).Style(s.Grow(1))
	}})
}
