package kit

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// menuTestItems 返回测试用菜单：第二项禁用，第三项前有分隔线。
func menuTestItems(chosen *[]string) []MenuItem {
	pick := func(name string) func() { return func() { *chosen = append(*chosen, name) } }
	return []MenuItem{
		{Icon: IconPencil, Title: "Rename", Shortcut: "F2", OnSelect: pick("Rename")},
		{Title: "Export", Disabled: true, OnSelect: pick("Export")},
		{Separator: true},
		{Title: "Archive", OnSelect: pick("Archive")},
		{Title: "Delete", Danger: true, OnSelect: pick("Delete")},
	}
}

// TestMenuItemTooltip 验证禁用菜单项的提示只在桌面显示。
func TestMenuItemTooltip(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{{"desktop", false}, {"touch", true}} {
		t.Run(tc.name, func(t *testing.T) {
			clicked := false
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				ui.Column().Style(s.Padding(40)).Children(func() {
					MenuButton(Button("More"), []MenuItem{{Title: "Export", Tooltip: "No data to export", Disabled: true, OnSelect: func() { clicked = true }}})
				})
			}, 520, 280)
			defer tt.Close()
			tt.Click("More")
			tt.Advance(time.Second)
			row, ok := tt.AccessByRole(ui.RoleMenuItem, "Export")
			if !ok || !row.Disabled {
				t.Fatalf("disabled row missing: %+v", row)
			}
			tt.MoveTo(row.Bounds.Center())
			tt.Advance(time.Second)
			if shown := tt.HasText("No data to export"); shown == tc.touch {
				t.Fatalf("touch=%v tooltip shown=%v", tc.touch, shown)
			}
			tt.ClickAt(row.Bounds.Center())
			if clicked {
				t.Fatal("selected a disabled menu item")
			}
		})
	}
}

// TestMenuButton 验证菜单按钮的点击、键盘、禁用项、首字母跳转和焦点归还。
func TestMenuButton(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T, *ui.Tester, *[]string)
	}{
		{"click-opens-and-click-item-selects", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			if tt.HasText("Rename") {
				t.Fatal("menu visible while closed")
			}
			tt.Click("More")
			if !tt.HasText("Rename") || !tt.HasText("F2") {
				t.Fatal(tt.Texts())
			}
			tt.Click("Archive")
			if len(*chosen) != 1 || (*chosen)[0] != "Archive" || tt.HasText("Rename") {
				t.Fatalf("chosen=%v texts=%v", *chosen, tt.Texts())
			}
		}},
		{"click-disabled-item-does-nothing", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			tt.Click("More")
			tt.Click("Export")
			if len(*chosen) != 0 || !tt.HasText("Rename") {
				t.Fatalf("chosen=%v texts=%v", *chosen, tt.Texts())
			}
		}},
		{"tab-and-shift-tab-close-the-menu", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			for _, mods := range []ui.Modifiers{0, ui.Shift} {
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnter)
				if !tt.HasText("Rename") {
					t.Fatalf("mods %v: Enter did not open the menu", mods)
				}
				tt.Key(mods, ui.KeyTab)
				if tt.HasText("Rename") || len(*chosen) != 0 {
					t.Fatalf("mods %v: menu still open or chose %v", mods, *chosen)
				}
			}
		}},
		{"keyboard-open-highlights-first-and-enter-selects", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if !tt.HasText("Rename") {
				t.Fatal("Enter did not open the menu")
			}
			tt.Key(0, ui.KeyEnter)
			if len(*chosen) != 1 || (*chosen)[0] != "Rename" || tt.HasText("Archive") {
				t.Fatalf("chosen=%v", *chosen)
			}
		}},
		{"arrows-skip-disabled-and-separators-and-wrap", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			tt.Click("More")
			// 鼠标点开时没有高亮：Down 到第一项，再 Down 跳过 Export 和分隔线到 Archive。
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			tt.Click("More")
			// Up 从没有高亮开始取最后一项，再 Down 绕回第一项。
			tt.Key(0, ui.KeyUp)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			tt.Click("More")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			tt.Click("More")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyEnter)
			want := []string{"Archive", "Rename", "Delete", "Rename"}
			if len(*chosen) != len(want) {
				t.Fatalf("chosen=%v want %v", *chosen, want)
			}
			for i := range want {
				if (*chosen)[i] != want[i] {
					t.Fatalf("chosen=%v want %v", *chosen, want)
				}
			}
		}},
		{"first-letter-jumps", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			tt.Click("More")
			tt.Key(0, ui.KeyD)
			tt.Key(0, ui.KeyEnter)
			if len(*chosen) != 1 || (*chosen)[0] != "Delete" {
				t.Fatalf("chosen=%v", *chosen)
			}
		}},
		{"escape-closes-and-returns-focus-to-trigger", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			tt.Click("More")
			if tt.Focused("More") {
				t.Fatal("focus stayed on the trigger while the menu is open")
			}
			tt.Key(0, ui.KeyEscape)
			if tt.HasText("Rename") || !tt.Focused("More") || len(*chosen) != 0 {
				t.Fatalf("texts=%v focused=%v chosen=%v", tt.Texts(), tt.Focused("More"), *chosen)
			}
		}},
		{"items-are-24-high-and-panel-is-8-radius-padded", func(t *testing.T, tt *ui.Tester, _ *[]string) {
			tt.Click("More")
			tt.Advance(time.Second)
			rename, _ := tt.Find("Rename")
			archive, _ := tt.Find("Archive")
			if rename.H != 24 || archive.H != 24 {
				t.Fatalf("item heights %v %v", rename.H, archive.H)
			}
			// 两项之间隔着禁用项（24）和分隔线（1 加上下各 4 的外边距）。
			if got := archive.Y - rename.Y; got != 24+24+9 {
				t.Fatalf("Rename to Archive distance %v", got)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var chosen []string
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Row().Style(s.Padding(40)).Children(func() {

					MenuButton(IconButton(IconEllipsis, "More"), menuTestItems(&chosen))
				})
			}, 400, 300)
			test.run(t, tt, &chosen)
		})
	}
}

// TestMenuButtonWith 验证调用方和按钮使用同一个开关。
func TestMenuButtonWith(t *testing.T) {
	for _, tc := range []struct {
		name      string
		openMenu  func(*ui.Tester, *ui.Signal[bool])
		closeMenu func(*ui.Tester, *ui.Signal[bool])
	}{
		{"external", func(tt *ui.Tester, open *ui.Signal[bool]) { open.Set(true); tt.Frame() },
			func(tt *ui.Tester, open *ui.Signal[bool]) { open.Set(false); tt.Frame() }},
		{"input", func(tt *ui.Tester, _ *ui.Signal[bool]) { tt.Click("More") },
			func(tt *ui.Tester, _ *ui.Signal[bool]) { tt.Key(0, ui.KeyEscape) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var trigger ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				trigger = Button("More")
				MenuButtonWith(trigger, open, []MenuItem{{Title: "Rename"}})
			}, 400, 300)
			defer tt.Close()
			for _, wantOpen := range []bool{true, false} {
				if wantOpen {
					tc.openMenu(tt, open)
				} else {
					tc.closeMenu(tt, open)
				}
				if open.Peek() != wantOpen || IsMenuButtonOpen(trigger) != wantOpen || tt.HasText("Rename") != wantOpen {
					t.Fatalf("open=%v, want %v; texts=%v", open.Peek(), wantOpen, tt.Texts())
				}
			}
		})
	}
}

// TestMenuSubmenuPointerPolicy 验证桌面悬停与触控点击，以及外部点按的关闭范围。
func TestMenuSubmenuPointerPolicy(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{{"desktop", false}, {"touch", true}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			open := ui.NewSignal(true)
			outsideClicks := 0
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Button("Elsewhere").Style(s.Position(s.Absolute), s.Left(420), s.Top(360)).OnClick(func() { outsideClicks++ })
				MenuButtonWith(Button("More").Style(s.Position(s.Absolute), s.Left(160), s.Top(40)), open,
					[]MenuItem{{Title: "Servers", Children: []MenuItem{{Title: "Local"}}}})
			}, 540, 440)
			defer tt.Close()
			tt.Advance(time.Second)
			if err := tt.Hover("Servers"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if tt.HasText("Local") == tc.touch {
				t.Fatalf("悬停后子菜单=%v，触控=%v", tt.HasText("Local"), tc.touch)
			}
			if tc.touch {
				row, _ := tt.Find("Servers")
				tt.FingerDown(row.Center())
				tt.FingerUp(row.Center())
				tt.Advance(time.Second)
				if !tt.HasText("Local") {
					t.Fatal("点击未打开触控子菜单")
				}
			}
			outside, _ := tt.Find("Elsewhere")
			tt.ClickAt(outside.Center())
			if tt.HasText("Local") || open.Peek() != tc.touch || (outsideClicks == 0) != tc.touch {
				t.Fatalf("子菜单=%v，父菜单=%v，外部按钮点击数=%d", tt.HasText("Local"), open.Peek(), outsideClicks)
			}
		})
	}
}

// TestMenuPanelMotion 验证一级菜单从实际锚边缩放淡入，沿同一锚边缩回并淡出。
func TestMenuPanelMotion(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		touch, above, context       bool
		systemReduced, themeReduced bool
	}{
		{name: "desktop-below"},
		{name: "touch-above", touch: true, above: true},
		{name: "context", context: true},
		{name: "system-reduced", touch: true, systemReduced: true},
		{name: "theme-reduced", touch: true, themeReduced: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: tc.touch})
			theme.Motion.Reduced = tc.themeReduced
			theme.Colors.Canvas, theme.Colors.Raised = s.Hex("#000000"), s.Hex("#ffffff")
			triggerTop := float32(40)
			if tc.above {
				triggerTop = 360
			}
			tt := ui.NewTesterWith(func() {
				ApplyTheme(theme)
				ui.Current().Root().Style(s.Background(theme.Colors.Canvas))
				trigger := Button("More").Style(s.Position(s.Absolute), s.Left(240), s.Top(triggerTop))
				items := []MenuItem{{Title: "First"}, {Title: "Second"}, {Title: "Third"}, {Title: "Last"}}
				if tc.context {
					ContextMenu(trigger, items)
				} else {
					MenuButton(trigger, items)
				}
			}, 540, 440, ui.TesterOptions{ReduceMotion: tc.systemReduced})
			defer tt.Close()
			trigger, _ := tt.Find("More")
			anchor := trigger.Center()
			if tc.context {
				tt.RightClickAt(anchor)
			} else {
				tt.ClickAt(anchor)
			}
			enter, shown := tt.AccessByRole(ui.RoleMenu, "")
			if !shown {
				t.Fatal("一级菜单没有打开")
			}
			if !tc.systemReduced {
				tt.Frame()
			}
			enterPixel := tt.Image().RGBAAt(int(enter.Bounds.Center().X), int(enter.Bounds.Center().Y)).R
			tt.Advance(time.Second)
			menu, _ := tt.AccessByRole(ui.RoleMenu, "")
			full := menu.Bounds
			x, y := int(full.Center().X), int(full.Center().Y)
			fullPixel := tt.Image().RGBAAt(x, y).R
			tt.Key(0, ui.KeyEscape)
			tt.Advance(32 * time.Millisecond)
			exitFrame := tt.Image()
			exitPixel := exitFrame.RGBAAt(x, y).R
			if enterPixel == 0 || enterPixel >= fullPixel || exitPixel == 0 || exitPixel >= fullPixel {
				t.Fatalf("菜单进出场未淡化，进场/静止/退场=%d/%d/%d", enterPixel, fullPixel, exitPixel)
			}
			// 1. 锚边保持原位，远边向内收；退出帧用实际像素检查。
			nearEnterY, nearFullY := enter.Bounds.Y, full.Y
			nearSampleY, farSampleY := full.Y+2, full.Y+full.H-2
			if tc.above {
				nearEnterY, nearFullY = enter.Bounds.Y+enter.Bounds.H, full.Y+full.H
				nearSampleY, farSampleY = farSampleY, nearSampleY
			}
			nearPixel := exitFrame.RGBAAt(x, int(nearSampleY)).R
			farPixel := exitFrame.RGBAAt(x, int(farSampleY)).R
			if tc.systemReduced || tc.themeReduced {
				if enter.Bounds != full || farPixel == 0 {
					t.Fatalf("减少动效时仅淡化：进场=%v，静止=%v，退出远边=%d", enter.Bounds, full, farPixel)
				}
			} else if enter.Bounds.W < full.W*.89 || enter.Bounds.W > full.W*.95 || nearEnterY < nearFullY-.5 || nearEnterY > nearFullY+.5 || nearPixel == 0 || farPixel != 0 {
				t.Fatalf("未沿锚边缩放：进场=%v，静止=%v，退出锚边=%d、远边=%d", enter.Bounds, full, nearPixel, farPixel)
			}
			tt.Advance(time.Second)
			if tt.Image().RGBAAt(x, y).R != 0 {
				t.Fatal("菜单退场后仍然可见")
			}
		})
	}
}

// TestContextMenu 验证右键在指针处弹出，以及键盘唤出、选中和关闭。
func TestContextMenu(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T, *ui.Tester, *[]string)
	}{
		{"right-click-opens-at-pointer-and-enter-selects", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			tt.RightClickAt(ui.Point{X: 150, Y: 100})
			rename, ok := tt.Find("Rename")
			if !ok || rename.X < 150 || rename.Y < 100 {
				t.Fatalf("menu at %v, pointer at (150,100)", rename)
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if len(*chosen) != 1 || (*chosen)[0] != "Rename" || tt.HasText("Archive") {
				t.Fatalf("chosen=%v", *chosen)
			}
		}},
		{"shift-f10-and-menu-key-open-below-target", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			for _, key := range []struct {
				mods ui.Modifiers
				key  ui.Key
			}{{ui.Shift, ui.KeyF10}, {0, ui.KeyContextMenu}} {
				tt.Click("Area")
				tt.Key(key.mods, key.key)
				if !tt.HasText("Rename") {
					t.Fatalf("key %v did not open the menu", key)
				}
				tt.Key(0, ui.KeyEscape)
				if tt.HasText("Rename") || !tt.Focused("Area") {
					t.Fatalf("Escape: menu visible=%v, target focused=%v", tt.HasText("Rename"), tt.Focused("Area"))
				}
			}
		}},
		{"click-outside-closes", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			tt.RightClickAt(ui.Point{X: 150, Y: 100})
			tt.ClickAt(ui.Point{X: 390, Y: 290})
			if tt.HasText("Rename") || len(*chosen) != 0 {
				t.Fatalf("texts=%v chosen=%v", tt.Texts(), *chosen)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var chosen []string
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				area := ui.Column().Key("area").Style(s.Width(360), s.Height(160), s.Margin(20)).Focusable().Label("Area")
				ContextMenu(area, menuTestItems(&chosen))
			}, 400, 300)
			test.run(t, tt, &chosen)
		})
	}
}

// TestContextMenuOnSelectableText 验证 Selectable 文字容器上的右键菜单：弹出 kit 自己的菜单而不是系统菜单，
// 有选中文字时带「复制」，拖选照常工作。
func TestContextMenuOnSelectableText(t *testing.T) {
	// 1. 每个场景在容器里拖选一段文字后用真实右键驱动。
	const body = "alpha beta gamma"
	tests := []struct {
		name string
		run  func(*testing.T, *ui.Tester, *[]string)
	}{
		{"right-click-on-selection-shows-kit-menu-with-copy", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			x, y := dragSelectText(tt, body, 0, 1)
			tt.RightClickAt(ui.Point{X: x, Y: y})
			if len(tt.Menu()) != 0 {
				t.Fatalf("native text menu opened: %v", tt.Menu())
			}
			if !tt.HasText("Rename") || !tt.HasText("Copy") {
				t.Fatalf("kit menu missing items: %v", tt.Texts())
			}
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != body || tt.HasText("Rename") {
				t.Fatalf("clipboard=%q texts=%v", tt.Clipboard(), tt.Texts())
			}
		}},
		{"partial-selection-copies-only-selected-text", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			x, y := dragSelectText(tt, body, 0, 0.3)
			tt.RightClickAt(ui.Point{X: x, Y: y})
			tt.Click("Copy")
			if got := tt.Clipboard(); got == "" || got == body || !strings.HasPrefix(body, got) {
				t.Fatalf("clipboard=%q", got)
			}
		}},
		{"caller-items-still-work-after-copy-item", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			x, y := dragSelectText(tt, body, 0, 1)
			tt.RightClickAt(ui.Point{X: x, Y: y})
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if len(*chosen) != 1 || (*chosen)[0] != "Rename" || tt.Clipboard() != "" {
				t.Fatalf("chosen=%v clipboard=%q", *chosen, tt.Clipboard())
			}
		}},
		{"right-click-without-selection-has-no-copy", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			text, _ := tt.Find(body)
			tt.RightClickAt(ui.Point{X: text.X + text.W/2, Y: text.Y + text.H/2})
			if len(tt.Menu()) != 0 || !tt.HasText("Rename") || tt.HasText("Copy") {
				t.Fatalf("native=%v texts=%v", tt.Menu(), tt.Texts())
			}
		}},
		{"dragging-still-selects-text", func(t *testing.T, tt *ui.Tester, chosen *[]string) {
			x, y := dragSelectText(tt, body, 0, 1)
			tt.RightClickAt(ui.Point{X: x, Y: y})
			if !tt.HasText("Copy") {
				t.Fatal("drag did not select text")
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var chosen []string
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				area := ui.Column().Key("area").Style(s.Width(360), s.Height(160), s.Margin(20)).Selectable().Children(func() {
					ui.Text(body).Style(s.SingleLine(true))
				})
				ContextMenu(area, menuTestItems(&chosen))
			}, 400, 300)
			test.run(t, tt, &chosen)
		})
	}
}

// dragSelectText 在文字 body 上从 from 拖到 to（占文字宽度的比例），返回拖选范围内的一个点。
func dragSelectText(tt *ui.Tester, body string, from, to float32) (x, y float32) {
	text, _ := tt.Find(body)
	y = text.Y + text.H/2
	start := text.X + 1 + (text.W-2)*from
	end := text.X + 1 + (text.W-2)*to
	tt.Press(ui.Point{X: start, Y: y}, 0)
	tt.MoveTo(ui.Point{X: (start + end) / 2, Y: y})
	tt.MoveTo(ui.Point{X: end, Y: y})
	tt.Release(ui.Point{X: end, Y: y})
	return (start + end) / 2, y
}

// TestMenuClosed 验证菜单关闭的那一帧 MenuButton 和 ContextMenu 都返回 true，调用方可以在这一帧把焦点放到别处。
func TestMenuClosed(t *testing.T) {
	// 1. 每个场景记录返回 true 的帧数。
	tests := []struct {
		name string
		run  func(*testing.T, *ui.Tester)
	}{
		{"menu-button-escape", func(t *testing.T, tt *ui.Tester) {
			tt.Click("More")
			tt.Key(0, ui.KeyEscape)
		}},
		{"menu-button-click-outside", func(t *testing.T, tt *ui.Tester) {
			tt.Click("More")
			tt.ClickAt(ui.Point{X: 390, Y: 290})
		}},
		{"menu-button-item-selected", func(t *testing.T, tt *ui.Tester) {
			tt.Click("More")
			tt.Click("Archive")
		}},
		{"context-menu-escape", func(t *testing.T, tt *ui.Tester) {
			tt.RightClickAt(ui.Point{X: 200, Y: 200})
			tt.Key(0, ui.KeyEscape)
		}},
		{"context-menu-click-outside", func(t *testing.T, tt *ui.Tester) {
			tt.RightClickAt(ui.Point{X: 200, Y: 200})
			tt.ClickAt(ui.Point{X: 5, Y: 5})
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var chosen []string
			closedFrames := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				// 关闭的那一帧把焦点放到旁边的元素上，框架归还给触发元素的焦点不能盖过它。
				other := ui.Box().Key("other").Style(s.Position(s.Absolute), s.Left(300), s.Top(10), s.Width(40), s.Height(40)).Focusable().Label("Other")
				ui.Row().Style(s.Padding(40)).Children(func() {

					ui.Watch(MenuButton(IconButton(IconEllipsis, "More"), menuTestItems(&chosen)).Get, func(open, wasOpen bool) {
						if wasOpen && !open {
							closedFrames++
							ui.Current().Post(func() { other.Focus() })
						}
					})
				})
				area := ui.Column().Key("area").Style(s.Position(s.Absolute), s.Left(100), s.Top(150), s.Width(250), s.Height(120)).Focusable().Label("Area")
				ui.Watch(ContextMenu(area, menuTestItems(&chosen)).Get, func(open, wasOpen bool) {
					if wasOpen && !open {
						closedFrames++
						ui.Current().Post(func() { other.Focus() })
					}
				})
			}, 400, 300)
			test.run(t, tt)
			if closedFrames != 1 || !tt.Focused("Other") {
				t.Fatalf("closed reported in %d frames, other focused=%v", closedFrames, tt.Focused("Other"))
			}
		})
	}
}

// TestPopupMenuDensity 检查三种下拉的点击区从上一行边缘开始，菜单分组仍有呼吸空间。
func TestPopupMenuDensity(t *testing.T) {
	for _, tc := range []struct {
		name      string
		show      func(*ui.Signal[bool], *ui.Signal[string])
		separated bool
	}{
		{"menu", func(_ *ui.Signal[bool], pick *ui.Signal[string]) {
			MenuButton(Button("Open"), []MenuItem{{Title: "First"}, {Title: "Second", OnSelect: func() { pick.Set("second") }}, {Separator: true}, {Title: "Third"}})
		}, true},
		{"popover", func(open *ui.Signal[bool], pick *ui.Signal[string]) {
			anchor := Button("Open")

			anchor.OnClick(func() {
				open.Set(!open.Peek())
			})
			Popover(anchor, open, func(_ ui.Element, highlight *ui.Signal[ui.Element]) {
				ListRow(ListRowOpt{PopoverHighlight: highlight, Title: "First"})

				ListRow(ListRowOpt{PopoverHighlight: highlight, Title: "Second"}).OnClick(func() {
					pick.Set("second")
				})
				MenuSeparator()
				ListRow(ListRowOpt{PopoverHighlight: highlight, Title: "Third", Description: "Destination address"})
			})
		}, true},
		{"select", func(_ *ui.Signal[bool], pick *ui.Signal[string]) {
			Select(pick, SelectOpt{Label: "Open", Options: []SelectOption{{Value: "first", Label: "First"}, {Value: "second", Label: "Second"}, {Value: "third", Label: "Third"}}})
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open, picked := ui.NewSignal(false), ui.NewSignal("")
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(28), s.Align(s.Start)).Children(func() { tc.show(open, picked) })
			}, 400, 360)
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			first, firstShown := tt.Find("First")
			second, secondShown := tt.Find("Second")
			third, thirdShown := tt.Find("Third")
			if !firstShown || !secondShown || !thirdShown || first.H != 24 || second.H != 24 || second.Y != first.Y+first.H {
				t.Fatalf("menu rows must be 24 high and contiguous: first=%+v second=%+v third=%+v", first, second, third)
			}
			if tc.separated && third.Y-(second.Y+second.H) != 9 {
				t.Fatalf("menu separator should use a 1 pt line slot and 4 pt margins: second=%+v third=%+v", second, third)
			}
			if tc.name == "popover" {
				description, shown := tt.Find("Destination address")
				bottom := third.Y + third.H - description.Y - description.H
				if third.H != 40 || !shown || bottom < 1 || bottom > 3 {
					t.Fatalf("two-line popover row must be 40 high and leave room below the text: row=%+v description=%+v", third, description)
				}
			}
			tt.ClickAt(ui.Point{X: second.X + 2, Y: second.Y + 1})
			if picked.Peek() != "second" {
				t.Fatalf("row edge click did not select the second item: %q", picked)
			}
		})
	}
}

// TestMenuConcentricGeometry 检查标题、面板边框和菜单行的真实位置。
func TestMenuConcentricGeometry(t *testing.T) {
	for _, tc := range []struct {
		style, palette string
		inset          float32
	}{
		{"workbench", "one", 4}, {"floating", "neutral", 4}, {"floating", "crimson", 4}, {"sharp", "stone", 4},
	} {
		t.Run(tc.palette, func(t *testing.T) {
			theme, _ := BuildTheme(tc.style, tc.palette, false)
			theme.Colors.Border = s.Hex("#405060")
			theme.Colors.Selected = s.Hex("#000000")
			theme.Colors.AccentSubtle = s.Hex("#000000")
			theme.Colors.Raised = s.Hex("#ffffff")
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start)).Children(func() {
					MenuButton(Button("Open"), []MenuItem{{Title: "First"}, {Title: "Second"}})
				})
			}, 400, 240)
			defer tt.Close()
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			anchor, _ := tt.Find("Open")
			first, shown := tt.Find("First")
			last, _ := tt.Find("Second")
			panelTop := anchor.Y + anchor.H + 4
			if !shown || first.Y-panelTop != tc.inset || first.X-anchor.X != tc.inset || first.Y+first.H != last.Y {
				t.Fatalf("menu inset or row continuity: anchor=%v first=%v last=%v, want inset=%v", anchor, first, last, tc.inset)
			}
			x := first.X + first.W/2
			for _, y := range []float32{panelTop + .5, last.Y + last.H + tc.inset - .5} {
				if !pixelNear(tt, x, y, theme.Colors.Border, 1) {
					t.Fatalf("missing menu border at y=%v", y)
				}
			}
			if !pixelNear(tt, x, panelTop+1.5, theme.Colors.Raised, 1) {
				t.Fatalf("menu border exceeds 1pt at y=%v", panelTop+1.5)
			}
			tt.SetScale(4)
			tt.Hover("First")
			tt.Frame()
			first, _ = tt.Find("First")
			checkHighlightCorner(t, tt, theme, first, first.X+first.W+tc.inset, panelTop)
		})
	}
}

// TestTouchContextMenu 验证长按从指针处弹出原有操作，短按不触发。
func TestTouchContextMenu(t *testing.T) {
	var chosen []string
	var open *ui.Signal[bool]
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		target := ui.Column().Style(s.Width(s.Fill), s.Height(150)).Children(func() { ui.Text("Message") })
		open = ContextMenu(target, menuTestItems(&chosen))
	}, 390, 844)
	defer tt.Close()
	pt := ui.Point{X: 100, Y: 70}
	tt.FingerDown(pt)
	tt.Advance(400 * time.Millisecond)
	if open.Peek() {
		t.Fatal("early open")
	}
	tt.Advance(200 * time.Millisecond)
	tt.FingerUp(pt)
	tt.Advance(time.Second)
	tt.Frame()
	r, ok := tt.Find("Rename")
	if !open.Peek() || !ok || r.Y < pt.Y || r.Y > pt.Y+100 {
		t.Fatalf("context menu=%v open=%v", r, open.Peek())
	}
	tt.Click("Rename")
	if open.Peek() || len(chosen) != 1 || chosen[0] != "Rename" {
		t.Fatal(chosen)
	}
}

// checkHighlightCorner 在四倍像素图上核对高亮右上角弧线，不把左侧标记和文字算进底色。
func checkHighlightCorner(t *testing.T, tt *ui.Tester, theme Theme, row ui.Rect, panelRight, panelTop float32) {
	t.Helper()
	d := row.Y - panelTop
	outer := theme.Metrics.RadiusLarge
	r := theme.NestedRadius(outer, d)
	if d != panelRight-row.X-row.W || d < 0 || outer > d && r+d != outer {
		t.Fatalf("panel right/top=%v/%v row=%v R=%g d=%g r=%g", panelRight, panelTop, row, outer, d, r)
	}
	im := tt.Image()
	right, top := int((row.X+row.W)*4), int(row.Y*4)
	for y := 0; y < int(max(1, r)*4); y++ {
		for x := 0; x < int(max(1, r)*4); x++ {
			dx, dy := r-(float32(x)+.5)/4, r-(float32(y)+.5)/4
			dist := dx*dx + dy*dy
			if r > 0 && dist > (r-.25)*(r-.25) && dist < (r+.25)*(r+.25) {
				continue
			}
			inside := r == 0 || dist <= r*r
			pixel := im.RGBAAt(right-1-x, top+y)
			if (pixel.R < 32) != inside {
				t.Fatalf("row=%v R=%g d=%g r=%g corner=(%d,%d) pixel=%v want highlight=%v", row, outer, d, r, x, y, pixel, inside)
			}
		}
	}
}

// TestCheckedMenu 验证分组标题不参与选择，触控勾选行只在按压时显示底色。
func TestCheckedMenu(t *testing.T) {
	for _, touch := range []bool{true, false} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		open := ui.NewSignal(false)
		picked := false
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			items := []MenuItem{{Section: "Servers"}, {Title: "Local", Checked: true}, {Title: "Dev", Checked: true, OnSelect: func() { picked = true }}}
			if touch {
				MenuSheet(open, "Display", items)
				return
			}
			open = MenuButton(Button("Display"), items)
		}, 390, 640)
		defer tt.Close()
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if !tt.HasText("Servers") {
			t.Fatal(tt.Texts())
		}
		if touch {
			for _, name := range []string{"Local", "Dev"} {
				r, _ := tt.Find(name)
				if !pixelNear(tt, 100, r.Center().Y, theme.Colors.Raised, 1) {
					t.Error("checked row has background", name)
				}
				ink := false
				frame := tt.Image()
				for y := int(r.Center().Y) - 8; y < int(r.Center().Y)+8; y++ {
					for x := 344; x < 360; x++ {
						if px := frame.RGBAAt(x, y); int(px.R)+24 < int(theme.Colors.Raised.R) && abs(int(px.R)-int(theme.Colors.Accent.R)) < abs(int(px.R)-int(theme.Colors.Raised.R)) {
							ink = true
							break
						}
					}
					if ink {
						break
					}
				}
				if !ink {
					t.Error("missing check", name)
				}
			}
		}
		if err := tt.Click("Dev"); err != nil || !picked || open.Peek() {
			t.Fatal(err, picked, open.Peek())
		}
	}
}

// TestMenuTriggerDrag 从列表操作按钮起拖不应抢走滚动手势。
func TestMenuTriggerDrag(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		ui.Column().Style(s.Height(s.Fill), s.Overflow(s.Scroll)).Children(func() {
			ui.Box().Style(s.Height(100), s.NoShrink(true))
			b := IconButton(IconEllipsis, "More")
			open = MenuButton(b, []MenuItem{{Title: "Delete"}})
			ui.Box().Style(s.Height(800), s.NoShrink(true))
		})
	}, 390, 400)
	defer tt.Close()
	r, _ := tt.Find("More")
	p := r.Center()
	tt.Touch(1, ui.TouchBegan, p)
	tt.FingerDown(p)
	tt.Frame()
	if open.Peek() {
		t.Error("menu opened on press")
	}
	tt.Advance(16 * time.Millisecond)
	p.Y -= 16
	tt.Touch(1, ui.TouchMoved, p)
	tt.FingerMove(p)
	tt.Advance(16 * time.Millisecond)
	p.Y -= 50
	tt.Touch(1, ui.TouchMoved, p)
	tt.FingerMove(p)
	tt.Advance(16 * time.Millisecond)
	tt.Touch(1, ui.TouchEnded, p)
	tt.FingerUp(p)
	tt.Advance(time.Second)
	after, _ := tt.Find("More")
	if open.Peek() || after.Y >= r.Y {
		t.Fatalf("open=%v before=%v after=%v", open.Peek(), r, after)
	}
}

// TestMenuLiveChoices 验证一级与子菜单、显式底部菜单的连续勾选和普通选择。
func TestMenuLiveChoices(t *testing.T) {
	for _, kind := range []string{"touch", "desktop", "nested", "cascade", "sheet", "context"} {
		t.Run(kind, func(t *testing.T) {
			touch := kind != "desktop" && kind != "cascade"
			nested := kind == "nested" || kind == "cascade"
			open := ui.NewSignal(false)
			enabled := ui.NewSignal(false)
			done := false
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: touch})
				ApplyTheme(theme)
				entries := []MenuItem{{Title: "Local", KeepOpen: true, State: func() MenuItemState {
					v := "off"
					if enabled.Get() {
						v = "on"
					}
					return MenuItemState{Checked: enabled.Get(), Value: v}
				}, OnSelect: func() { enabled.Set(!enabled.Peek()) }}, {Title: "Other", State: func() MenuItemState {
					if enabled.Get() {
						return MenuItemState{Disabled: true, Description: "Keep one"}
					}
					return MenuItemState{}
				}, OnSelect: func() { done = true }}, {Title: "Finish", OnSelect: func() { done = true }}}
				if nested {
					entries = []MenuItem{{Title: "Servers", Value: "2", Children: entries, OnSelect: func() { t.Error("branch invoked") }}}
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(30), s.Align(s.End)).Children(func() {
					b := Button("More")
					switch kind {
					case "sheet":
						b.OnClick(func() { open.Set(true) })
						MenuSheet(open, "Menu", entries)
					case "context":
						open = ContextMenu(b, entries)
					default:
						open = MenuButton(b, entries)
					}
				})
			}, 640, 680)
			defer tt.Close()
			if kind == "context" {
				r, _ := tt.Find("More")
				tt.FingerDown(r.Center())
				tt.Advance(time.Second)
				tt.FingerUp(r.Center())
			} else {
				tt.Click("More")
			}
			tt.Advance(time.Second)
			if nested {
				tt.Click("Servers")
				tt.Advance(time.Second)
			}
			for _, want := range []bool{true, false} {
				if err := tt.Click("Local"); err != nil {
					t.Fatal(err, tt.Texts())
				}
				tt.Advance(time.Second)
				if enabled.Peek() != want || !open.Peek() || tt.HasText("Keep one") != want || tt.HasText("on") != want {
					t.Fatal(want, open.Peek(), enabled.Peek(), tt.Texts())
				}
				if want {
					tt.Click("Other")
					if done || !open.Peek() {
						t.Fatal("disabled action ran")
					}
				}
			}
			tt.Click("Finish")
			tt.Advance(time.Second)
			if open.Peek() || !done {
				t.Fatal(open.Peek(), done, tt.Texts())
			}
		})
	}
}

// TestSubmenuPlacement 验证按钮锚点、子卡展开方向、返回和选中关闭。
func TestSubmenuPlacement(t *testing.T) {
	for _, kind := range []string{"touch", "right", "left", "outside"} {
		t.Run(kind, func(t *testing.T) {
			touch := kind == "touch" || kind == "outside"
			var open *ui.Signal[bool]
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: touch})
				ApplyTheme(theme)
				align := s.End
				if kind == "right" {
					align = s.Start
				}
				ui.Column().Style(s.Padding(40), s.Align(align), s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Colors.Canvas)).Children(func() {
					open = MenuButton(Button("More"), []MenuItem{{Title: "First"}, {Title: "Servers", Children: []MenuItem{{Title: "Local"}, {Title: "Cloud"}}}})
				})
			}, 640, 480)
			defer tt.Close()
			tt.Click("More")
			tt.Advance(time.Second)
			b, _ := tt.Find("More")
			r, _ := tt.Find("Servers")
			first, _ := tt.Find("First")
			if touch && (r.X+r.W+6 != b.X+b.W || first.Y != b.Y+b.H+14 || r.H != 44) {
				t.Error(b, first, r)
			}
			if touch {
				tt.FingerDown(r.Center())
				tt.FingerUp(r.Center())
			} else {
				tt.Click("Servers")
			}
			tt.Advance(time.Second)
			sub, ok := tt.Find("Local")
			if !ok || touch && (sub.X+sub.W != r.X+r.W || sub.W != 288 || abs(int((sub.Y-r.Y-53)*100)) > 0) || kind == "left" && sub.X >= r.X || kind == "right" && sub.X <= r.X {
				t.Errorf("parent=%v child=%v", r, sub)
			}
			if kind == "outside" {
				tt.ClickAt(ui.Point{X: 12, Y: 450})
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Advance(time.Second)
			if !open.Peek() || tt.HasText("Local") {
				t.Fatal("first dismissal", open.Peek(), tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)
			if open.Peek() {
				t.Fatal("second dismissal")
			}
		})
	}
}

// TestTouchMenuEdges 验证长按靠近左右下角时菜单翻向上方并与窗口边缘保持间距。
func TestTouchMenuEdges(t *testing.T) {
	for _, x := range []float32{5, 385} {
		theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			target := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Colors.Canvas))
			ContextMenu(target, []MenuItem{{Title: "First", Value: "████"}, {Title: "Last"}})
		}, 390, 420)
		defer tt.Close()
		p := ui.Point{X: x, Y: 408}
		tt.FingerDown(p)
		tt.Advance(time.Second)
		tt.FingerUp(p)
		tt.Advance(time.Second)
		r, _ := tt.Find("First")
		last, _ := tt.Find("Last")
		if r.H != 44 || last.Y+last.H+6 > p.Y || r.X < 18 || r.X+r.W > 372 || x == 5 && r.X != 18 || x == 385 && r.X+r.W != 372 {
			t.Fatal(x, r, last)
		}
		if pixelNear(tt, r.X-5, r.Y-5, theme.Colors.Raised, 1) || !pixelNear(tt, r.X+14, r.Y-3, theme.Colors.Raised, 1) {
			t.Fatal("corner", r)
		}
		value, _ := tt.Find("████")
		if !pixelNear(tt, value.Center().X, value.Center().Y, s.Hex("#8a8a8a"), 1) {
			t.Fatal(value, tt.Image().RGBAAt(int(value.Center().X), int(value.Center().Y)))
		}
	}
}

// TestTouchSubmenuMotion 通过实际像素记录从触发行伸展到子菜单及退回的过程。
func TestTouchSubmenuMotion(t *testing.T) {
	theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ui.Column().Style(s.Padding(40), s.Align(s.End), s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Colors.Canvas)).Children(func() {
			MenuButton(Button("More"), []MenuItem{{Title: "████"}, {Title: "Servers", Children: []MenuItem{{Title: "Local"}, {Title: "Cloud"}}}})
		})
	}, 390, 580)
	defer tt.Close()
	tt.Click("More")
	tt.Advance(time.Second)
	r, _ := tt.Find("Servers")
	first, _ := tt.Find("████")
	p := r.Center()
	sample := func() int {
		im := tt.Image()
		n := 0
		for y := int(r.Y+r.H) + 8; y < 540; y++ {
			if im.RGBAAt(int(p.X), y).R == theme.Colors.Raised.R {
				n++
			}
		}
		return n
	}
	ink := func() int {
		im := tt.Image()
		v := 0
		for x := int(first.X); x < int(first.X+first.W); x++ {
			v = max(v, int(im.RGBAAt(x, int(first.Center().Y)).R))
		}
		return v
	}
	parent, _ := tt.AccessByRole(ui.RoleMenu, "More")
	bright := ink()
	tt.FingerDown(p)
	tt.FingerUp(p)
	tt.Frame()
	a := sample()
	tt.Advance(60 * time.Millisecond)
	b := sample()
	tt.Advance(time.Second)
	c := sample()
	retreated, _ := tt.AccessByRole(ui.RoleMenu, "More")
	if got := retreated.Bounds.W / parent.Bounds.W; got < .969 || got > .971 || retreated.Bounds.Y != parent.Bounds.Y {
		t.Errorf("父菜单未绕顶部缩至 97%%：静止=%v，退让=%v", parent.Bounds, retreated.Bounds)
	}
	dim := ink()
	if a > 12 || b <= a || b >= c || c < 85 || dim >= bright || dim < 90 {
		t.Errorf("geometry=%d/%d/%d ink=%d→%d", a, b, c, bright, dim)
	}
	tt.FingerDown(p)
	tt.FingerUp(p)
	tt.Advance(35 * time.Millisecond)
	d := sample()
	tt.Advance(time.Second)
	if d >= c || d <= 0 || tt.HasText("Local") || sample() != 0 || ink() != bright {
		t.Errorf("return=%d/%d ink=%d", d, sample(), ink())
	}
}

// TestMenuDescriptionHeight 验证动态说明撑开桌面行，移除后恢复单行高度。
func TestMenuDescriptionHeight(t *testing.T) {
	for _, dark := range []bool{true, false} {
		show := ui.NewSignal(true)
		theme, _ := BuildTheme("workbench", "one", dark)
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			MenuButton(Button("More"), []MenuItem{{Title: "Local", State: func() MenuItemState {
				if show.Get() {
					return MenuItemState{Description: "Keep one server"}
				}
				return MenuItemState{}
			}}, {Title: "Other"}})
		}, 390, 400)
		defer tt.Close()
		tt.Click("More")
		for _, v := range []bool{true, false, true} {
			show.Set(v)
			tt.Advance(time.Second)
			row, _ := tt.Find("Local")
			next, _ := tt.Find("Other")
			desc, ok := tt.Find("Keep one server")
			if ok != v || row.Y+row.H > next.Y || v && (desc.Y < row.Y+4+theme.Typography.UILineHeight || desc.Y+desc.H > row.Y+row.H-4) || !v && row.H != theme.Metrics.PopupRowHeight {
				t.Fatal(row, desc, next)
			}
		}
	}
}

// TestMenuFirstTouch 验证首次打开无静止底色，手指按压和方向键仍高亮。
func TestMenuFirstTouch(t *testing.T) {
	for _, dark := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Align(s.End)).Children(func() {
				MenuButton(IconButton(IconEllipsis, "More"), []MenuItem{{Title: "Rename", Checked: true, KeepOpen: true}, {Title: "Other"}})
			})
		}, 390, 400)
		defer tt.Close()
		b, _ := tt.Find("More")
		tt.FingerDown(b.Center())
		tt.FingerUp(b.Center())
		tt.Advance(time.Second)
		r, _ := tt.Find("Rename")
		q, _ := tt.Find("Other")
		plain := func(row ui.Rect) bool { return pixelNear(tt, row.X+row.W-56, row.Center().Y, theme.Colors.Raised, 1) }
		if !plain(r) || r.X+r.W+6 != b.X+b.W || r.Y != b.Y+b.H+14 {
			t.Errorf("first row %v trigger %v", r, b)
		}
		tt.FingerDown(r.Center())
		tt.Frame()
		if plain(r) {
			t.Error("missing pressed")
		}
		tt.FingerUp(r.Center())
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if plain(q) {
			t.Error("missing keyboard focus")
		}
	}
}

// TestMenuLockedEdge 在四个方向逐帧检查实绘外框与文字位置。
func TestMenuLockedEdge(t *testing.T) {
	for _, tc := range []struct {
		name      string
		right, up bool
	}{{"left", false, false}, {"right", true, false}, {"leftUp", false, true}, {"rightUp", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				col := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start), s.Background(theme.Colors.Canvas))
				if tc.right {
					col.Style(s.Align(s.End))
				}
				if tc.up {
					col.Style(s.Justify(s.End))
				}
				col.Children(func() {
					MenuButton(IconButton(IconEllipsis, "More"), []MenuItem{{Title: "First"}, {Icon: IconServer, Title: "Servers", Children: []MenuItem{{Title: "Local"}, {Title: "Cloud"}, {Title: "Third"}}}})
				})
			}, 390, 580)
			defer tt.Close()
			tt.Click("More")
			tt.Advance(time.Second)
			r, _ := tt.Find("Servers")
			p := r.Center()
			tt.FingerDown(p)
			tt.FingerUp(p)
			sample := func() ui.Rect {
				var card, header ui.Rect
				for _, n := range tt.AccessAll() {
					if n.Name != "Servers" {
						continue
					}
					if n.Role == ui.RoleMenu {
						card = n.Bounds
					} else {
						header = n.Bounds
					}
				}
				edge := card.X - (r.X - 6)
				if tc.right {
					edge = card.X + card.W - (r.X + r.W + 6)
				}
				vertical := card.Y - (r.Y - 6)
				if tc.up {
					vertical = card.Y + card.H - (r.Y + r.H + 6)
				}
				if edge < -.01 || edge > .01 || vertical < -.01 || vertical > .01 || header.H < 43.99 || header.H > 44.01 {
					t.Fatalf("drift: anchor %v card %v header %v", r, card, header)
				}
				return card
			}
			initial := sample()
			if initial.W != 200 || initial.H != 56 {
				t.Fatal(initial)
			}
			for range 6 {
				tt.Advance(20 * time.Millisecond)
				sample()
			}
			mid := sample()
			tt.Advance(2 * time.Second)
			full := sample()
			t.Logf("%.2fx%.2f → %.2fx%.2f → %.2fx%.2f", initial.W, initial.H, mid.W, mid.H, full.W, full.H)
			if mid.W <= 200 || mid.W >= 300 || mid.H <= 56 || mid.H >= 197 || full.W < 299.99 || full.H < 196.99 {
				t.Fatal(mid, full)
			}
			row, _ := tt.Find("Local")
			if row.Y-full.Y < 58.99 || row.Y-full.Y > 59.01 {
				t.Fatal("missing separator", row, full)
			}
			p.Y = row.Y - 31
			tt.FingerDown(p)
			tt.FingerUp(p)
			tt.Advance(60 * time.Millisecond)
			tt.Advance(time.Second)
			if tt.HasText("Local") {
				t.Error("header miss")
			}
		})
	}
}

// TestSubmenuHeaderInk 验证无图标子菜单的标题对齐，收回时仍有标题和箭头墨迹。
func TestSubmenuHeaderInk(t *testing.T) {
	for _, right := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			align := s.Start
			if right {
				align = s.End
			}
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(align)).Children(func() {
				MenuButton(IconButton(IconEllipsis, "More"), []MenuItem{{Title: "First", Icon: IconServer}, {Title: "████", Children: []MenuItem{{Title: "██"}, {Title: "Other"}}}})
			})
		}, 390, 580)
		defer tt.Close()
		tt.Click("More")
		tt.Advance(time.Second)
		r, _ := tt.Find("████")
		tt.FingerDown(r.Center())
		tt.FingerUp(r.Center())
		tt.Advance(2 * time.Second)
		q, _ := tt.Find("██")
		firstInk := func(y int) int {
			im := tt.Image()
			for x := int(q.X); x < int(q.X+q.W); x++ {
				if im.RGBAAt(x, y).R > 180 {
					return x
				}
			}
			return -1
		}
		a, b := firstInk(int(r.Center().Y)), firstInk(int(q.Center().Y))
		if a != b || a != int(q.X+.5)+12 {
			t.Errorf("header=%d option=%d row=%v", a, b, q)
		}
		tt.FingerDown(r.Center())
		tt.FingerUp(r.Center())
		tt.Advance(70 * time.Millisecond)
		x := firstInk(int(r.Center().Y))
		im := tt.Image()
		if x < 0 || im.RGBAAt(x+3, int(r.Center().Y)).R < 230 {
			t.Fatal("blank or faded title", right, x)
		}
		if !right && (x < a || x > a+int(theme.RowIcons().Slot+theme.Space(2))) {
			t.Error("title did not return along its icon slot", a, x)
		}
		hits := 0
		for y := int(r.Center().Y) - 8; y < int(r.Center().Y)+8; y++ {
			for col := x + 85; col < 390; col++ {
				c := im.RGBAAt(col, y)
				if c.R > 95 && c.R < 155 {
					hits++
				}
			}
		}
		if hits < 5 {
			t.Errorf("arrow ink missing: right=%v hits=%d", right, hits)
		}
	}
}

// TestSubmenuSurfaceTransition 检查开合首尾的底色连续性和父卡恢复位置。
func TestSubmenuSurfaceTransition(t *testing.T) {
	for _, dark := range []bool{true, false} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start), s.Background(theme.Colors.Canvas)).Children(func() {
				MenuButton(IconButton(IconEllipsis, "More"), []MenuItem{{Title: "First"}, {Title: "Servers", Children: []MenuItem{{Title: "Local"}, {Title: "Cloud"}}}})
			})
		}, 390, 580)
		defer tt.Close()
		tt.Click("More")
		tt.Advance(time.Second)
		r, _ := tt.Find("Servers")
		first, _ := tt.Find("First")
		p := r.Center()
		sample := func(phase string) (int, int, int) {
			im := tt.Image()
			x := int(p.X)
			parent := int(im.RGBAAt(x, int(first.Center().Y)).R)
			surface := int(im.RGBAAt(x, int(p.Y)).R)
			rim := int(im.RGBAAt(x, int(r.Y)-6).R)
			t.Log(phase, dark, parent, surface, rim)
			return parent, surface, rim
		}
		_, base, _ := sample("before")
		tt.FingerDown(p)
		tt.FingerUp(p)
		_, start, border := sample("initial")
		if start != base || border != base {
			t.Error("initial flash")
		}
		tt.Advance(50 * time.Millisecond)
		mid, _, rim := sample("50ms")
		tt.Advance(2 * time.Second)
		end, body, full := sample("open")
		if end != int(theme.Colors.MenuDimmed.R) || !pixelNear(tt, 315, p.Y, theme.Colors.Canvas, 1) {
			t.Error("unexpected surface or shadow")
		}
		if mid >= base || mid <= end || body != base || abs(rim-base) == 0 || abs(rim-base) >= abs(full-base) {
			t.Error("transition")
		}
		tt.FingerDown(p)
		tt.FingerUp(p)
		tt.Advance(theme.Motion.DisclosureClose)
		after, _, last := sample("closed")
		f, _ := tt.Find("First")
		t.Log("restored bounds", first, f)
		if after != base || last != base || f.X-first.X >= .5 || first.X-f.X >= .5 {
			t.Error("restore", f, first)
		}
	}
}

// TestSubmenuValue 检查当前值只在展开完成时隐去，开合首尾保持字形和位置。
func TestSubmenuValue(t *testing.T) {
	for _, right := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			align := s.Start
			if right {
				align = s.End
			}
			ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Align(align)).Children(func() {
				MenuButton(IconButton(IconEllipsis, "More"), []MenuItem{{Title: "Servers", Value: "1 / 3", Children: []MenuItem{{Title: "Local"}}}})
			})
		}, 390, 580)
		defer tt.Close()
		tt.Click("More")
		tt.Advance(time.Second)
		r, _ := tt.Find("1 / 3")
		row, _ := tt.Find("Servers")
		before := tt.Image()
		check := func(phase string, visible bool) {
			im := tt.Image()
			ink := 0
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				for x := int(r.X); x < int(r.X+r.W); x++ {
					a, b := before.RGBAAt(x, y), im.RGBAAt(x, y)
					if a.R > 60 {
						ink++
						if visible && a != b || !visible && b.R > 60 {
							t.Fatalf("%s %v at %d,%d: %v→%v", phase, r, x, y, a, b)
						}
					}
				}
			}
			if ink == 0 {
				t.Fatal("no reference")
			}
		}
		tap := func() { tt.FingerDown(row.Center()); tt.FingerUp(row.Center()) }
		tap()
		check("start", true)
		tt.Advance(time.Second)
		check("open", false)
		tap()
		tt.Advance(theme.Motion.DisclosureClose)
		check("closed", true)
	}
}

// TestSubmenuTextHandoff 验证触发行的标题和值在二级首帧接续原字形，随后标题平移、值原地渐隐。
func TestSubmenuTextHandoff(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, value string
		right       bool
		icon        *ui.SVG
	}{
		{"right-reserved-icon", "local", true, nil},
		{"right-window-edge", "integration-stage-executor-with-long-name", true, nil},
		{"left-real-icon", "integration-stage-executor-with-long-name", false, IconServer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				align := s.Start
				if tc.right {
					align = s.End
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24, 12), s.Align(align), s.Background(theme.Colors.Canvas)).Children(func() {
					MenuButton(IconButton(IconEllipsis, "More"), []MenuItem{{Title: "Console", Icon: IconTerminal}, {Title: "Executor", Value: tc.value, Icon: tc.icon, Children: []MenuItem{{Title: "Local"}, {Title: "Remote"}}}})
				})
			}, 390, 844)
			defer tt.Close()
			tap := func(p ui.Point) { tt.FingerDown(p); tt.FingerUp(p) }
			more, _ := tt.Find("More")
			tap(more.Center())
			tt.Advance(time.Second)
			row, _ := tt.Find("Executor")
			value, _ := tt.Find(tc.value)
			band := image.Rect(int(row.X), int(row.Center().Y)-8, int(row.X+row.W)-16, int(row.Center().Y)+8)
			before := tt.Image()
			tap(row.Center())
			sameInk := func(frame string) {
				im := tt.Image()
				diff := 0
				for y := band.Min.Y; y < band.Max.Y; y++ {
					for x := band.Min.X; x < band.Max.X; x++ {
						a, b := before.RGBAAt(x, y).R, im.RGBAAt(x, y).R
						if (a > 70 || b > 70) && abs(int(a)-int(b)) > 3 {
							diff++
						}
					}
				}
				if diff != 0 {
					t.Errorf("%s: 文字与触发行相差 %d 个像素", frame, diff)
				}
			}
			sameInk("首帧")
			// 亮色标题与次要色的值分别取样，标题形状不缩放，值只渐隐。
			ink := func(im *image.RGBA) (image.Rectangle, int) {
				var title image.Rectangle
				valueBrightness := 0
				for y := band.Min.Y - 1; y < band.Max.Y+1; y++ {
					for x := max(0, band.Min.X-48); x < band.Max.X; x++ {
						r := int(im.RGBAAt(x, y).R)
						if x < int(value.X)-4 && r > 105 {
							title = title.Union(image.Rect(x, y, x+1, y+1))
						}
						if x >= int(value.X) && x < int(value.X+value.W) {
							valueBrightness += max(0, r-int(theme.Colors.Raised.R))
						}
					}
				}
				return title, valueBrightness
			}
			start, brightness := ink(before)
			last := start
			if start.Empty() || brightness == 0 {
				t.Fatal("缺少标题或值墨迹", start, brightness)
			}
			for frame := 1; frame <= 5; frame++ {
				tt.Frame()
				box, next := ink(tt.Image())
				if box.Empty() || abs(box.Dx()-start.Dx()) > 2 || abs(box.Dy()-start.Dy()) > 2 || abs(box.Min.Y-start.Min.Y) > 1 || abs(box.Min.X-last.Min.X) > 12 || next > brightness+100 {
					t.Errorf("第 %d 帧: 标题 %v → %v (起点 %v)，值亮度 %d → %d", frame, last, box, start, brightness, next)
				}
				last, brightness = box, next
			}
			tt.Advance(time.Second)
			if _, remaining := ink(tt.Image()); remaining != 0 {
				t.Errorf("值未渐隐: %d", remaining)
			}
			tap(row.Center())
			tt.Advance(time.Second)
			sameInk("收回")
		})
	}
}

// TestSubmenuValueFade 验证子卡退场前灰值一直可见，快速重开也不会先黑一帧。
func TestSubmenuValueFade(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		value string
		quick bool
	}{
		{"settled", "workstation-01", false},
		{"reverse", "local", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Align(s.End), s.Padding(24, 12)).Children(func() {
					MenuButton(IconButton(IconEllipsis, "More"), []MenuItem{{Title: "Console", Icon: IconTerminal}, {Title: "Executor", Value: tc.value, Children: []MenuItem{{Title: "Local"}, {Title: "Remote"}}}})
				})
			}, 390, 844)
			defer tt.Close()
			tap := func(p ui.Point) { tt.FingerDown(p); tt.FingerUp(p) }
			more, _ := tt.Find("More")
			tap(more.Center())
			tt.Advance(time.Second)
			row, _ := tt.Find("Executor")
			value, _ := tt.Find(tc.value)
			contrast := func() int {
				im, total := tt.Image(), 0
				for x := int(value.X); x < int(value.X+value.W); x++ {
					background := int(im.RGBAAt(x, int(value.Y)-2).R)
					for y := int(value.Y); y < int(value.Y+value.H); y++ {
						total += max(0, background-int(im.RGBAAt(x, y).R))
					}
				}
				return total
			}
			full := contrast()
			if full == 0 {
				t.Fatal("缺少灰值墨迹", value)
			}
			track := func(name string, count int, rising bool, prev int) int {
				curve := []int{prev}
				for range count {
					v := contrast()
					curve = append(curve, v)
					if rising && v < prev-full/20 || !rising && v > prev+full/20 {
						t.Errorf("%s: 亮度反向跳变 %d → %d", name, prev, v)
					}
					prev = v
					tt.Frame()
				}
				t.Log(name, curve)
				return prev
			}
			tap(row.Center())
			frames := 14
			if tc.quick {
				frames = 3
			}
			opening := track("展开", frames, false, full)
			tap(row.Center())
			closing := track("收起", frames, true, opening)
			if tc.quick {
				tap(row.Center())
				if v := contrast(); v > closing+full/3 {
					t.Errorf("重开首帧灰值闪亮 %d → %d", closing, v)
				}
				if v := track("重开", 14, false, contrast()); v > full/20 {
					t.Error("灰值未淡出", v)
				}
			} else if closing != full {
				t.Error("收起后灰值未复原", closing, full)
			}
		})
	}
}

// TestMenuIconActions 检查图标操作的布局、无障碍名称和菜单选择行为。
func TestMenuIconActions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{{"desktop", false}, {"touch", true}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 与常规菜单行比较热区，确认禁用项仍保留等宽位置。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var chosen string
			var open *ui.Signal[bool]
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				open = MenuButton(Button("Open"), []MenuItem{{IconActions: []IconAction{
					{Icon: IconChevronLeft, Label: "Back", OnClick: func() { chosen = "Back" }},
					{Icon: IconChevronRight, Label: "Forward", Disabled: func() bool { return true }, OnClick: func() { chosen = "Forward" }},
					{Icon: IconRefresh, Label: "Reload", OnClick: func() { chosen = "Reload" }},
				}}, {Separator: true}, {Title: "Details"}})
			}, 330, 400)
			defer tt.Close()
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
			}
			click("Open")
			lookup := func(label string) ui.AccessInfo {
				t.Helper()
				item, ok := tt.AccessByRole(ui.RoleMenuItem, label)
				if !ok {
					t.Fatalf("未找到菜单项 %q", label)
				}
				return item
			}
			back, forward, reload, details := lookup("Back"), lookup("Forward"), lookup("Reload"), lookup("Details")
			a, b, c := back.Bounds, forward.Bounds, reload.Bounds
			if a.Y != b.Y || b.Y != c.Y || a.W <= 0 || math.Abs(float64(a.W-b.W)) > .01 || math.Abs(float64(b.W-c.W)) > .01 || a.H != details.Bounds.H || a.X+a.W > b.X || b.X+b.W > c.X || a.X != details.Bounds.X || c.X+c.W != details.Bounds.X+details.Bounds.W || !forward.Disabled {
				t.Fatalf("图标操作热区或禁用状态不符：%v / %v / %v，常规行 %v", a, b, c, details.Bounds)
			}
			// 2. 手指或指针不能触发禁用项，选择其他项时执行并关闭。
			p := b.Center()
			tt.FingerDown(p)
			tt.FingerUp(p)
			if chosen != "" || !open.Peek() {
				t.Fatalf("禁用项触发或关闭了菜单：%q", chosen)
			}
			click("Reload")
			if chosen != "Reload" || open.Peek() {
				t.Fatalf("点击未执行或关闭菜单：%q", chosen)
			}
			// 3. 左右键在行内跳过禁用项，上下键进出整行。
			chosen = ""
			click("Open")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)
			if !lookup("Details").Focused {
				t.Fatal("向下没有离开图标行")
			}
			tt.Key(0, ui.KeyUp)
			if !lookup("Back").Focused {
				t.Fatal("向上没有回到图标行")
			}
			tt.Key(0, ui.KeyLeft)
			if !lookup("Reload").Focused {
				t.Fatal("向左没有绕回行末")
			}
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyEnter)
			if chosen != "Reload" || open.Peek() {
				t.Fatalf("键盘未执行或关闭菜单：%q", chosen)
			}
		})
	}
}

// TestMenuSlider 验证二级菜单内的滑条键盘导航、指针捕获与提交。
func TestMenuSlider(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{{"mouse", false}, {"finger", true}} {
		t.Run(tc.name, func(t *testing.T) {
			value, dragging := ui.NewSignal(100.0), ui.NewSignal(false)
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var commits []float64
			var open *ui.Signal[bool]
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				open = MenuButton(Button("Options"), []MenuItem{{Title: "Transfer", Children: []MenuItem{
					{Title: "Automatic", KeepOpen: true},
					{Title: "Ratio", Slider: &MenuSlider{Value: value, Dragging: dragging, Min: 20, Max: 100, Step: 5, OnCommit: func(v float64) { commits = append(commits, v) }}},
					{Title: "Next", KeepOpen: true},
				}}})
			}, 510, 500)
			defer tt.Close()
			for _, name := range []string{"Options", "Transfer"} {
				if err := tt.Click(name); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
			}
			slider, ok := tt.AccessByRole(ui.RoleSlider, "Ratio")
			if !ok || tc.touch && slider.Bounds.H < 44 {
				t.Fatalf("slider bounds: %+v", slider)
			}
			center := slider.Bounds.Center()
			option, ok := tt.AccessByRole(ui.RoleMenuItem, "Automatic")
			if !ok {
				t.Fatal("missing adjacent menu option")
			}
			left, right := option.Bounds.X+theme.RowInset(), option.Bounds.X+option.Bounds.W-theme.RowInset()
			// 轨道中心横线与选项的文字列对齐，100% 时整条轨道为强调色。
			img := tt.Image()
			y, l, r := int(center.Y), int(math.Ceil(float64(left))), int(math.Floor(float64(right)))
			accent := theme.Colors.Accent
			for _, x := range []int{l + 1, r - 2} {
				px := img.RGBAAt(x, y)
				if px.R != accent.R || px.G != accent.G || px.B != accent.B {
					t.Fatalf("rail misses option inset at x=%d: %v != %v", x, px, accent)
				}
			}
			outside := ui.Point{X: slider.Bounds.X + slider.Bounds.W + 16, Y: center.Y}
			if tc.touch {
				tt.FingerDown(center)
				tt.FingerMove(outside)
			} else {
				tt.PressButton(center, 0, 1)
				tt.MoveTo(outside)
			}
			if !dragging.Peek() || len(commits) != 0 {
				t.Fatalf("during drag: %v %v", dragging.Peek(), commits)
			}
			if tc.touch {
				tt.FingerUp(outside)
			} else {
				tt.ReleaseButton(outside, 0)
			}
			check := func(want float64, n int) {
				t.Helper()
				_, shown := tt.AccessByRole(ui.RoleSlider, "Ratio")
				if !shown || !open.Peek() || value.Peek() != want || len(commits) != n {
					t.Fatalf("slide: visible=%t value=%v commits=%v; want %v, %d commits", shown, value.Peek(), commits, want, n)
				}
			}
			if dragging.Peek() {
				t.Fatal("still dragging after release")
			}
			check(100, 1)
			for _, key := range []struct {
				k       ui.Key
				value   float64
				commits int
			}{{ui.KeyRight, 100, 1}, {ui.KeyLeft, 95, 2}, {ui.KeyHome, 20, 3}, {ui.KeyLeft, 20, 3}, {ui.KeyEnd, 100, 4}, {ui.KeyRight, 100, 4}} {
				tt.Key(0, key.k)
				check(key.value, key.commits)
			}
			for i, end := range []struct{ x, value float32 }{{left, 20}, {right, 100}} {
				p := ui.Point{X: end.x, Y: center.Y}
				if tc.touch {
					tt.FingerDown(p)
					tt.FingerUp(p)
				} else {
					tt.PressButton(p, 0, 1)
					tt.ReleaseButton(p, 0)
				}
				check(float64(end.value), 5+i)
			}
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Next") {
				t.Fatal("Down did not reach next item")
			}
			tt.Key(0, ui.KeyUp)
			tt.Key(0, ui.KeyUp)
			if !tt.Focused("Automatic") {
				t.Fatal("Up did not reach previous item")
			}
			tt.Key(0, 'r')
			if !tt.Focused("Automatic") {
				t.Fatal("typeahead landed on slider")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if _, shown := tt.AccessByRole(ui.RoleSlider, "Ratio"); shown {
				t.Fatal("Escape did not close submenu")
			}
		})
	}
}
