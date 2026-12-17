package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
)

func init() {
	register(page{name: "Patch", order: 36, view: func() {
		number := 42
		kit.PatchLines([]kit.PatchLine{{Kind: kit.PatchHeader, Text: "@@ component.go @@"}, {Kind: kit.PatchDeleted, Text: "return oldValue"}, {Kind: kit.PatchAdded, Text: "return newValue", NewLine: &number}}, kit.PatchOpt{Source: "@@ component.go @@\n-return oldValue\n+return newValue\n"}).Style(s.Grow(1))
	}})
}
