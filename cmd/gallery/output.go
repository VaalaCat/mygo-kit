package main

import (
	"strings"

	s "github.com/VaalaCat/mygo/style"

	kit "github.com/VaalaCat/mygo-kit"
)

func init() {
	register(page{name: "Output", order: 32, view: func() {
		kit.ANSIOutput("$ go test ./...\n\x1b[32mPASS\x1b[0m  controls\n\x1b[36mINFO\x1b[0m  keyboard and selection ready\n\x1b[33mWARN\x1b[0m  software-rendered preview\n"+strings.Repeat("a long line  ", 30)+"\n", kit.ANSIOutputOpt{FollowEnd: true}).Style(s.Grow(1))
	}})
}
