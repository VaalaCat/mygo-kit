package main

import (
	"fmt"
	"strings"
	"time"

	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

func init() {
	register(page{name: "MessageScroller", order: 40, view: func() {
		// 1. 消息以信号为稳定键，流式回复只更新最后一行。
		c := ui.Current()
		theme := kit.GetTheme()
		initial := make([]*ui.Signal[string], 1000)
		for i := range initial {
			initial[i] = ui.NewSignal(fmt.Sprintf("Message %04d. %s", i, strings.Repeat("The quick brown fox jumps over the lazy dog. ", 1+i%4)))
		}
		messages := ui.NewSignalFunc(initial, nil)
		streaming := ui.NewSignal(false)
		topLoads := ui.NewSignal(0)
		ui.Watch(streaming.Get, func(on, _ bool) {
			if !on {
				return
			}
			var cancel, tick func()
			tick = func() {
				items := messages.Peek()
				last := items[len(items)-1]
				if strings.Count(last.Peek(), " ") > 24 {
					messages.Set(append(items, ui.NewSignal("Streaming reply:")))
				} else {
					last.Set(last.Peek() + " token")
				}
				cancel = c.After(120*time.Millisecond, tick)
			}
			tick()
			ui.OnCleanup(func() { cancel() })
		})
		// 2. 工具栏显示消息数和翻到顶部的次数。
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.Dynamic(func() {
				kit.Header(fmt.Sprintf(t("%d messages · top reached %d times"), len(messages.Get()), topLoads.Get()), func() {
					label := "Start streaming"
					if streaming.Get() {
						label = "Stop streaming"
					}
					kit.Button(t(label)).OnClick(func() { streaming.Set(!streaming.Peek()) })
				})
			})
			kit.MessageScroller(messages, func(message *ui.Signal[string]) *ui.Signal[string] { return message }, kit.MessageScrollerOpt[*ui.Signal[string], *ui.Signal[string]]{OnReachTop: func() { topLoads.Set(topLoads.Peek() + 1) }}, func(message *ui.Signal[string], _ kit.MessageListRow) {
				ui.Column().Style(s.Padding(theme.Space(2), theme.Space(3)), s.Radius(theme.Metrics.RadiusLarge), s.Background(theme.Colors.Panel)).Children(func() { ui.Text(message) })
			})
		})
	}})
}
