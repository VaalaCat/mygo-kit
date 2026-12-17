package main

import (
	"testing"
	"time"

	"github.com/VaalaCat/mygo/ui"
)

// TestGalleryPages 逐页挂载画廊，检查切页、弹层选择和流式追加。
func TestGalleryPages(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 使用同一窗口依次切页。
	previous := app.current.Peek()
	defer app.current.Set(previous)
	tt := ui.NewTester(view, 1180, 760)
	defer tt.Close()
	for _, p := range pages {
		t.Run(p.name, func(t *testing.T) {
			showPage(p.name)
			tt.Frame()
			if !p.full && !tt.HasText("Native UI  ·  "+p.name) {
				t.Fatalf("page not mounted: %s", p.name)
			}
			// 2. 驱动需要在挂载后继续响应的示例。
			switch p.name {
			case "CommandPalette":
				if err := tt.Click("Open command palette"); err != nil {
					t.Fatal(err)
				}
				tt.Type("archive")
				tt.Key(0, ui.KeyEnter)
				if !tt.HasText("Last command: conversation.archive") {
					t.Fatal(tt.Texts())
				}
			case "MessageScroller":
				if err := tt.Click("Start streaming"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(240 * time.Millisecond)
				if !tt.HasText("Stop streaming") || !tt.HasText("Streaming reply: token") {
					t.Fatal(tt.Texts())
				}
			case "Dialog":
				if err := tt.Click("With input"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnter)
				if !tt.HasText("Last result: rename: Refactor the parser") {
					t.Fatal(tt.Texts())
				}
			}
		})
	}
}
