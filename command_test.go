package kit

import (
	"fmt"
	"slices"
	"testing"

	"github.com/VaalaCat/mygo/ui"
)

// TestCommandPalette 验证搜索过滤、键盘选择、禁用项、点击和 Escape。
func TestCommandPalette(t *testing.T) {
	ui.TakeTurn(t)
	commands := []Command{
		{ID: "conversation.new", Title: "New conversation", Group: "Conversation", Keys: "⌘N"},
		{ID: "conversation.archive", Title: "Archive conversation", Group: "Conversation"},
		{ID: "conversation.delete", Title: "Delete conversation", Group: "Conversation", Disabled: true},
		{ID: "view.sidebar", Title: "Toggle sidebar", Group: "View", Keys: "⌘B"},
	}
	// 1. 每个用例都从已打开的面板开始，记录选中回调收到的命令。
	tests := []struct {
		name     string
		run      func(*testing.T, *ui.Tester)
		wantID   []string
		wantOpen bool
	}{
		{"typing-filters", func(t *testing.T, tt *ui.Tester) {
			tt.Type("arch")
			if tt.HasText("New conversation") || !tt.HasText("Archive conversation") {
				t.Fatal(tt.Texts())
			}
		}, nil, true},
		{"typing-ignores-group-name", func(t *testing.T, tt *ui.Tester) {
			tt.Type("view")
			if tt.HasText("Toggle sidebar") || !tt.HasText("No results") {
				t.Fatal(tt.Texts())
			}
		}, nil, true},
		{"no-match-shows-empty-state", func(t *testing.T, tt *ui.Tester) {
			tt.Type("zzz")
			if !tt.HasText("No results") {
				t.Fatal(tt.Texts())
			}
		}, nil, true},
		{"down-enter-returns-id", func(t *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
		}, []string{"conversation.archive"}, false},
		{"enter-takes-first-command", func(t *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyEnter)
		}, []string{"conversation.new"}, false},
		{"down-skips-disabled", func(t *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
		}, []string{"view.sidebar"}, false},
		{"filter-resets-highlight", func(t *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyDown)
			tt.Type("side")
			tt.Key(0, ui.KeyEnter)
		}, []string{"view.sidebar"}, false},
		{"click-returns-id", func(t *testing.T, tt *ui.Tester) {
			if err := tt.Click("Toggle sidebar"); err != nil {
				t.Fatal(err)
			}
		}, []string{"view.sidebar"}, false},
		{"disabled-click-ignored", func(t *testing.T, tt *ui.Tester) {
			tt.Click("Delete conversation")
		}, nil, true},
		{"escape-closes", func(t *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyEscape)
		}, nil, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var got []string
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				CommandPalette(open, commands, func(id string) {
					got = append(got, id)
				})
			}, 800, 600)
			test.run(t, tt)
			tt.Frame()
			if !slices.Equal(got, test.wantID) || open.Peek() != test.wantOpen {
				t.Fatalf("got=%v open=%v, want=%v open=%v", got, open.Peek(), test.wantID, test.wantOpen)
			}
		})
	}
}

// TestCommandPaletteViewportPadding 验证短列表收缩，长列表滚动时视口四边留白不动。
func TestCommandPaletteViewportPadding(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name  string
		count int
	}{
		{"short", 2}, {"scrolling", 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var commands []Command
			for i := range tc.count {
				text := fmt.Sprintf("Command %02d", i)
				commands = append(commands, Command{ID: text, Title: text})
			}
			theme := OneLight()
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				CommandPalette(open, commands, nil)
			}, 800, 560)
			panel, _ := tt.Find("Type a command…")
			first, _ := tt.Find(commands[0].Title)
			second, _ := tt.Find(commands[1].Title)
			dividerBottom := panel.Y + 1 + 8 + theme.Metrics.ControlHeight + 8 + 1
			if first.Y-dividerBottom != 4 || first.X-panel.X != 5 || panel.X+panel.W-first.X-first.W != 5 || second.Y != first.Y+first.H {
				t.Fatalf("list must have fixed 4pt insets and contiguous rows: panel=%v first=%v second=%v", panel, first, second)
			}
			if tc.count > 2 {
				// 滚到视口中间，把光标停在首个可见行，让它画出高亮。
				x, y := first.X+first.W-24, first.Y+2
				tt.Scroll(ui.Point{X: x, Y: y}, 0, 101)
				tt.MoveTo(ui.Point{X: x, Y: y})
				if !pixelNear(tt, x, y, theme.Colors.Hover, 1) || !pixelNear(tt, x, dividerBottom+1, theme.Colors.Raised, 1) {
					t.Fatal("scrolled rows do not respect fixed padding below the search header")
				}
				tt.Scroll(ui.Point{X: x, Y: y}, 0, 2000)
			}
			last, _ := tt.Find(commands[len(commands)-1].Title)
			after, _ := tt.Find("Type a command…")
			if last.H != 28 || panel.Y+panel.H-last.Y-last.H != 5 || after != panel {
				t.Fatalf("last command must leave 4pt above the border; panel=%v after=%v last=%v", panel, after, last)
			}
		})
	}
}
