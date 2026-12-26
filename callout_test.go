package kit

import (
	"fmt"
	"testing"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestCalloutResponsive 验证窄栏正文优先占宽，操作在下方折行。
func TestCalloutResponsive(t *testing.T) {
	for _, width := range []float32{320, 390, 720} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			const detail = "The connection to the selected server could not be established. Check the network settings and try again."
			var banner ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				ui.Column().Style(s.Width(width)).Children(func() {
					banner = Callout(CalloutError, "Connection failed", detail, func() {
						Button("Copy connection error")
						Button("Reconnect to server")
						Button("Switch to local server")
					})
				})
			}, 820, 350)
			defer tt.Close()
			tt.Frame()
			body, ok := tt.Find(detail)
			bounds := banner.Bounds()
			if !ok || body.W < 240 || bounds.W != width || body.X+body.W > bounds.X+bounds.W {
				t.Fatalf("banner=%v detail=%v", bounds, body)
			}
			buttons := []string{"Copy connection error", "Reconnect to server", "Switch to local server"}
			var firstY float32
			for i, label := range buttons {
				button, found := tt.Find(label)
				if !found || button.X+button.W > bounds.X+bounds.W || button.Y+button.H > bounds.Y+bounds.H {
					t.Fatalf("banner=%v button %q=%v", bounds, label, button)
				}
				if width < 400 && button.Y < body.Y+body.H || width > 400 && button.X < body.X+body.W {
					t.Fatalf("detail=%v button=%v width=%v", body, button, width)
				}
				if i == 0 {
					firstY = button.Y
				}
				if i == len(buttons)-1 && width < 400 && button.Y <= firstY {
					t.Fatal("action group did not wrap")
				}
			}
		})
	}
}
