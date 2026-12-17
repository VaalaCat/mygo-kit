package kit

import (
	"testing"

	"github.com/VaalaCat/mygo/ui"
)

// TestStatusButtonSize 验证状态栏图标按钮在交互和选中状态改变后仍保持紧凑尺寸。
func TestStatusButtonSize(t *testing.T) {
	ui.TakeTurn(t)
	theme := OneLight()
	active := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		StatusBar(func() {
			ui.DynamicOn(active.Get, func(selected bool) {
				StatusButton(IconPanelLeft, "Toggle sidebar", selected).OnClick(func() { active.Set(!selected) })
			})
			ui.Text("Server")
		})
	}, 240, 80)
	button, found := tt.Find("Toggle sidebar")
	if !found {
		t.Fatal("missing status button")
	}
	server, _ := tt.Find("Server")
	center := ui.Point{X: button.X + button.W/2, Y: button.Y + button.H/2}
	for _, tc := range []struct {
		name     string
		input    func()
		selected bool
	}{
		{"initial", func() {}, false},
		{"keyboard-focus", func() { tt.Key(0, ui.KeyTab) }, false},
		{"hover", func() { tt.MoveTo(center) }, false},
		{"press", func() { tt.Press(center, 0) }, false},
		{"release-and-select", func() { tt.Release(center) }, true},
		{"click-and-deselect", func() { tt.ClickAt(center) }, false},
	} {
		tc.input()
		if active.Peek() != tc.selected {
			t.Fatalf("%s: selected = %v, want %v", tc.name, active.Peek(), tc.selected)
		}
		if tc.name == "keyboard-focus" && !tt.Focused("Toggle sidebar") {
			t.Fatal("status button did not receive keyboard focus")
		}
		got, ok := tt.Find("Toggle sidebar")
		t.Logf("%s: button bounds: %+v", tc.name, got)
		if !ok || got != button || got.W != theme.Metrics.CompactHeight || got.H != theme.Metrics.CompactHeight {
			t.Errorf("%s: button bounds = %+v, want initial compact bounds %+v", tc.name, got, button)
		}
		if got, ok := tt.Find("Server"); !ok || got != server {
			t.Errorf("%s: server bounds = %+v, want %+v", tc.name, got, server)
		}
	}
}
