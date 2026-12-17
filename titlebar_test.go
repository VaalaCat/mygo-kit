package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"testing"
)

// TestNavBarCenter 验证手机地址栏的剩余宽度及分栏导航基线。
func TestNavBarCenter(t *testing.T) {
	for _, width := range []float32{390, 1194} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			ui.Row().Style(s.Gap(0)).Children(func() {
				if width > 900 {
					ui.Column().Style(s.Width(320)).Children(func() { NavBar(NavBarOpt{Title: "Chats", Leading: &IconAction{Icon: IconPlus, Label: "New"}}) })
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					NavBar(NavBarOpt{Leading: &IconAction{Icon: IconMenu, Label: "Menu"}, Center: func() { TextInput(ui.NewSignal("example.com")).Label("Address") }, Trailing: []IconAction{{Icon: IconEllipsis, Label: "More"}}})
				})
			})
		}, width, 300)
		address, _ := tt.Find("Address")
		menu, _ := tt.Find("Menu")
		more, _ := tt.Find("More")
		if address.X != menu.X+menu.W+4 || address.X+address.W != more.X-4 || address.Center().Y != menu.Center().Y {
			t.Fatalf("menu=%v address=%v more=%v", menu, address, more)
		}
		if width > 900 {
			newButton, _ := tt.Find("New")
			if newButton.Center().Y != menu.Center().Y {
				t.Fatalf("split=%v/%v", newButton, menu)
			}
		}
		tt.Close()
	}
}

// TestSidebarTitleWidth 验证窄侧栏保留标题和两个完整操作热区。
func TestSidebarTitleWidth(t *testing.T) {
	for _, w := range []float32{224, 240, 320} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("floating", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			Sidebar(func() {
				NavBar(NavBarOpt{Title: "Conversations", OnTitleClick: func() {}, Trailing: []IconAction{{Icon: IconSearch, Label: "Search"}, {Icon: IconPlus, Label: "New"}}})
			}, func() {}, nil)
		}, w, 500)
		title, _ := tt.Find("Conversations")
		search, _ := tt.Find("Search")
		add, _ := tt.Find("New")
		if title.W < 100 || title.X+title.W > search.X || search.W < 44 || add.W < 44 {
			t.Errorf("width=%v title=%v search=%v add=%v", w, title, search, add)
		}
		tt.Close()
	}
}

// TestTouchActionColumns 验证侧栏导航、组头、普通行、底栏和抽屉共用末端操作列。
func TestTouchActionColumns(t *testing.T) {
	theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
	for _, size := range []IconButtonSize{IconButtonNav, IconButtonToolbar, IconButtonRow} {
		if spec := theme.IconButtonStyle(size); spec.Glyph != 20 || spec.Target != 44 {
			t.Errorf("size=%v glyph=%v target=%v", size, spec.Glyph, spec.Target)
		}
	}
	for _, w := range []float32{224, 328} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			actions := func(prefix string) []IconAction {
				return []IconAction{{Icon: IconPlus, Label: prefix + "1"}, {Icon: IconEllipsis, Label: prefix + "2"}}
			}
			Sidebar(func() { NavBar(NavBarOpt{Title: "Chats", Trailing: actions("nav")}) }, func() {
				PanelListRow(ListRowOpt{Group: true, Title: "Group", Buttons: actions("group")})
				PanelListRow(ListRowOpt{Title: "Item", Buttons: actions("row")})
				NavBar(NavBarOpt{Title: "Agent", OnClose: func() {}})
				PanelListRow(ListRowOpt{Title: "Usage", Meta: "↑0 ↓0"})
			}, func() { StylePillButton(Button("Local")); ui.Spacer(); IconButton(IconSettings, "Settings") })
		}, w, 500)
		gear, _ := tt.Find("Settings")
		pill, _ := tt.Find("Local")
		title, _ := tt.Find("Chats")
		if gear.W != 44 || gear.Center().X != w-34 || pill.X != 16 || pill.X != title.X {
			t.Errorf("gear=%v pill=%v title=%v", gear, pill, title)
		}
		for _, prefix := range []string{"nav", "group", "row"} {
			a, _ := tt.Find(prefix + "1")
			b, _ := tt.Find(prefix + "2")
			if a.W != 44 || b.W != 44 || a.Center().X != w-78 || b.Center().X != w-34 {
				t.Errorf("%s %v %v", prefix, a, b)
			}
		}
		close, _ := tt.Find("Close")
		meta, _ := tt.Find("↑0 ↓0")
		if close.X+close.W != meta.X+meta.W {
			t.Errorf("close=%v meta=%v", close, meta)
		}
		tt.Close()
	}
}
