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

// TestNavBarTrailing 验证触屏主导航显示三个末端操作，间距与热区保持一致。
func TestNavBarTrailing(t *testing.T) {
	// 1. 在手机和窄分栏宽度下挂载标签数、详情和连接状态操作。
	for _, tc := range []struct {
		name                      string
		width, target, start, end float32
		touch                     bool
	}{{"phone", 390, 44, 0, 12, true}, {"narrow pane", 224, 44, 0, 12, true}, {"desktop", 390, 28, 4, 4, false}, {"narrow desktop", 180, 28, 4, 4, false}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			actions := []IconAction{{Label: "Tabs", Count: func() int { return 2 }}, {Icon: IconEllipsis, Label: "Details"}, {Icon: IconSettings, Label: "Disconnected"}}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				NavBar(NavBarOpt{Title: "Conversation", Leading: &IconAction{Icon: IconMenu, Label: "Menu"}, Trailing: actions})
			}, tc.width, 100)
			defer tt.Close()

			// 2. 检查三项按顺序出现，并且热区没有重叠或超出导航栏。
			previous, _ := tt.Find("Menu")
			if previous.X != tc.start {
				t.Errorf("leading inset: %v", previous)
			}
			for _, action := range actions {
				bounds, ok := tt.Find(action.Label)
				if !ok || bounds.W != tc.target || bounds.X < previous.X+previous.W || bounds.X+bounds.W > tc.width || bounds.Center().Y != previous.Center().Y {
					t.Fatalf("%s: found=%t bounds=%v previous=%v", action.Label, ok, bounds, previous)
				}
				if action.Label != "Tabs" && bounds.X-(previous.X+previous.W) != theme.Metrics.ActionGap {
					t.Fatalf("%s: unexpected gap from previous action: %v → %v", action.Label, previous, bounds)
				}
				previous = bounds
			}
			if tc.width-previous.X-previous.W != tc.end {
				t.Errorf("trailing inset: %v", previous)
			}
		})
	}
}

// TestNavBarTextAndTrailingActions 验证设置页的文本操作与连接状态图标并排显示。
func TestNavBarTextAndTrailingActions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width float32
	}{{"phone", 390}, {"narrow phone", 320}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 挂载包含草稿操作和断连状态的触屏设置栏。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				NavBar(NavBarOpt{
					Title:     "Settings",
					Leading:   &IconAction{Icon: IconMenu, Label: "Menu"},
					Secondary: &NavAction{Label: "Discard", OnClick: func() {}},
					Primary:   &NavAction{Label: "Save", OnClick: func() {}},
					Trailing:  []IconAction{{Icon: IconSettings, Label: "Disconnected", OnClick: func() {}}},
				})
			}, tc.width, 100)
			defer tt.Close()

			// 2. 核对文本和图标的顺序、间距及热区。
			discard, discardOK := tt.Find("Discard")
			save, saveOK := tt.Find("Save")
			status, statusOK := tt.Find("Disconnected")
			gap := theme.Space(1)
			if !discardOK || !saveOK || !statusOK || status.W != 44 || status.H != 44 || status.X+status.W > tc.width ||
				save.X-discard.X-discard.W != gap || status.X-save.X-save.W != gap ||
				discard.Center().Y != save.Center().Y || save.Center().Y != status.Center().Y {
				t.Fatalf("discard=%v (%t), save=%v (%t), status=%v (%t)", discard, discardOK, save, saveOK, status, statusOK)
			}
		})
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
	for _, tc := range []struct {
		size  IconButtonSize
		glyph float32
	}{{IconButtonNav, 20}, {IconButtonToolbar, 16}, {IconButtonRow, 16}} {
		if spec := theme.IconButtonStyle(tc.size); spec.Glyph != tc.glyph || spec.Target != 44 {
			t.Errorf("size=%v glyph=%v target=%v", tc.size, spec.Glyph, spec.Target)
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

// TestNavBarSubtitleBadge 检查副标题、徽标和标题按钮的布局与热区。
func TestNavBarSubtitleBadge(t *testing.T) {
	for _, tc := range []struct {
		name, project, badge string
		width                float32
		icon                 *ui.SVG
		clickable            bool
	}{
		{"plain", "Project", "", 390, nil, false},
		{"badge only", "", "Local", 390, IconMonitor, true},
		{"badge without icon", "Project", "Local", 390, nil, true},
		{"narrow", "A project name that is much too long for the phone header", "vaamini / gpu-box", 280, IconServer, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			clicks := 0
			var action func()
			if tc.clickable {
				action = func() { clicks++ }
			}
			view := ui.NewTester(func() {
				ApplyTheme(theme)
				NavBar(NavBarOpt{Title: "Conversation", Subtitle: tc.project, SubtitleBadge: tc.badge, SubtitleIcon: tc.icon, OnTitleClick: action,
					Leading: &IconAction{Label: "Menu", Icon: IconMenu}, Trailing: []IconAction{{Label: "More", Icon: IconEllipsis}}})
			}, tc.width, 100)
			defer view.Close()
			more, _ := view.Find("More")
			project, hasProject := view.Find(tc.project)
			badge, hasBadge := view.Find(tc.badge)
			if tc.project != "" && !hasProject || tc.badge != "" && !hasBadge {
				t.Fatal(view.Texts())
			}
			if tc.badge != "" {
				if badge.X+badge.W > more.X || badge.W <= 0 {
					t.Fatalf("badge=%v more=%v", badge, more)
				}
				if tc.project != "" && (project.X+project.W > badge.X || project.Center().Y != badge.Center().Y) {
					t.Fatalf("project=%v badge=%v", project, badge)
				}
			}
			if tc.project != "" && tc.badge != "" {
				separator, ok := view.Find("·")
				gap := theme.Space(1)
				wantBadgeOffset := gap
				if tc.icon != nil {
					wantBadgeOffset += IconSizeSmall + gap
				}
				if !ok || separator.X-project.X-project.W != gap || badge.X-separator.X-separator.W != wantBadgeOffset {
					t.Fatalf("project=%v separator=%v badge=%v, want gaps %v and %v", project, separator, badge, gap, wantBadgeOffset)
				}
			}
			if tc.name == "narrow" {
				// 1. 宽屏测量同一项目和徽标未压缩时的自然宽度。
				view.Resize(900, 100)
				wideProject, _ := view.Find(tc.project)
				wideBadge, _ := view.Find(tc.badge)
				if project.W >= wideProject.W || badge.W != wideBadge.W {
					t.Fatalf("narrow project=%v badge=%v; wide project=%v badge=%v", project, badge, wideProject, wideBadge)
				}
				view.Resize(tc.width, 100)
			}
			button, found := view.AccessByRole(ui.RoleButton, "Conversation")
			if found != tc.clickable {
				t.Fatalf("title button found=%t", found)
			}
			if tc.clickable {
				if button.Bounds.H != theme.Metrics.HeaderHeight || button.Bounds.Center().Y != more.Center().Y {
					t.Fatalf("title heat zone=%v more=%v", button.Bounds, more)
				}
				view.FingerDown(badge.Center())
				view.FingerUp(badge.Center())
				if clicks != 1 {
					t.Fatalf("badge taps=%d", clicks)
				}
			}
		})
	}
}
