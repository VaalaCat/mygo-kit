package kit

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestSheet 验证抽屉由按钮打开，Escape 或点遮罩关闭，并贴靠指定一侧。
func TestSheet(t *testing.T) {
	// 1. 每个用例使用一个打开按钮和一个抽屉。
	tests := []struct {
		name  string
		side  SheetSide
		close func(*ui.Tester)
		left  bool
	}{
		{"left-escape", SheetLeft, func(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) }, true},
		{"right-escape", SheetRight, func(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) }, false},
		{"right-backdrop", SheetRight, func(tt *ui.Tester) { tt.ClickAt(ui.Point{X: 20, Y: 300}) }, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())

				Button("Open").OnClick(func() {
					open.Set(true)
				})
				Sheet(open, test.side, 300, func() { ui.Text("Sheet body") })
			}, 800, 600)
			if tt.HasText("Sheet body") {
				t.Fatal("open before click")
			}
			tt.Click("Open")
			tt.Advance(time.Second)
			body, ok := tt.Find("Sheet body")
			if !open.Peek() || !ok {
				t.Fatal("sheet did not open")
			}
			if test.left && body.X > 300 || !test.left && body.X < 800-300 {
				t.Fatalf("sheet is on the wrong side: %v", body)
			}
			test.close(tt)
			tt.Advance(time.Second)
			if open.Peek() || tt.HasText("Sheet body") {
				t.Fatal("sheet did not close")
			}
		})
	}
}

// TestSheetWithoutTitleBar 验证窗口没有 TitleBar 时抽屉和遮罩铺满整个窗口，顶部点击落在遮罩上。
func TestSheetWithoutTitleBar(t *testing.T) {
	// 1. 抽屉打开后点窗口最上方的一点，遮罩接住点击并关闭抽屉。
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		Sheet(open, SheetRight, 300, func() { ui.Text("Sheet body") })
	}, 800, 600)
	tt.Frame()
	if body, _ := tt.Find("Sheet body"); body.Y >= 36 {
		t.Fatalf("sheet reserves a title bar band that does not exist: %v", body)
	}
	tt.ClickAt(ui.Point{X: 100, Y: 4})
	if open.Peek() {
		t.Fatal("click on the top strip did not hit the scrim")
	}
}

// TestSheetBelowTitleBar 验证抽屉和遮罩从顶栏下缘开始：顶栏按钮仍能点击，点遮罩才关闭。
func TestSheetBelowTitleBar(t *testing.T) {
	// 1. 顶栏占窗口最上方一行，抽屉打开后分别点顶栏按钮和遮罩。
	ui.TakeTurn(t)
	tests := []struct {
		name        string
		side        SheetSide
		width       float32
		touch       bool
		wantBarHit  bool
		wantStillOn bool
	}{
		{"left-click-title-bar", SheetLeft, 800, false, true, true},
		{"right-click-title-bar", SheetRight, 800, false, true, true},
		{"tablet-left-title-bar", SheetLeft, 1194, true, true, true},
		{"tablet-right-title-bar", SheetRight, 1194, true, true, true},
		{"left-click-scrim", SheetLeft, 800, false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: test.touch})
			open, barHit := ui.NewSignal(true), false
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					TitleBar(func() {
						ui.Spacer()

						Button("Bar action").OnClick(func() {
							barHit = true
						})
					})
				})
				Sheet(open, test.side, 300, func() { ui.Text("Sheet body") })
			}, test.width, 600)
			defer tt.Close()
			tt.Advance(time.Second)
			body, _ := tt.Find("Sheet body")
			if body.Y < theme.Metrics.HeaderHeight {
				t.Fatalf("sheet starts inside the title bar: %v", body)
			}
			if test.wantBarHit {
				bar, _ := tt.Find("Bar action")
				if test.touch {
					tt.FingerDown(bar.Center())
					tt.FingerUp(bar.Center())
				} else {
					tt.ClickAt(bar.Center())
				}
			} else {
				tt.ClickAt(ui.Point{X: 700, Y: 300})
			}
			if barHit != test.wantBarHit || open.Peek() != test.wantStillOn {
				t.Fatalf("barHit=%v open=%v", barHit, open)
			}
		})
	}
}

// TestBottomSheet 验证原生抓手、实际内容高度、窗口上限与安全区。
func TestBottomSheet(t *testing.T) {
	open := ui.NewSignal(false)
	extra := ui.NewSignal(float32(0))
	var body ui.Element
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		BottomSheet(open, "Tabs", func() {
			SheetItem(ListRowOpt{Title: "First"})
			SheetSeparator()
			body = ui.Box().Style(s.Height(extra), s.NoShrink(true))
			SheetItem(ListRowOpt{Title: "Last"})
		})
	}, 390, 844)
	defer tt.Close()
	tt.SetInsets(0, 0, 34, 0)
	open.Set(true)
	for _, h := range []float32{0, 72, 900, 0} {
		extra.Set(h)
		tt.Frame()
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		panel, ok := tt.Find("Tabs")
		last, _ := tt.Find("Last")
		if !ok || panel.H > 634 || panel.H < 150 || body.Bounds().H != h || h < 900 && abs(int(last.Y+last.H-794)) > 1 || h == 900 && panel.H < 632 {
			t.Fatalf("extra=%v panel=%v last=%v body=%v", h, panel, last, body.Bounds())
		}
		img := tt.Image()
		if img.RGBAAt(195, int(panel.Y)+10) == img.RGBAAt(100, int(panel.Y)+10) {
			t.Fatal("missing native grabber")
		}
	}
}

// TestSheetHighlightInsets 验证真实面板的高亮边界和内容列，避免只测点击区域。
func TestSheetHighlightInsets(t *testing.T) {
	for _, kind := range []string{"single", "menu", "icon", "select"} {
		t.Run(kind, func(t *testing.T) {
			const first = "█第一项"
			const second = "█第二项"
			const title = "█选项"
			var lead ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				switch kind {
				case "select":
					Select(ui.NewSignal("a"), SelectOpt{Label: title, Options: []SelectOption{{Label: first, Value: "a"}, {Label: second, Value: "b"}}})
				case "menu":
					open := ui.NewSignal(false)
					Button(title).OnClick(func() { open.Set(true) })
					MenuSheet(open, title, []MenuItem{{Title: first, Shortcut: "F2"}, {Title: second}})
				default:
					open := ui.NewSignal(false)
					Button(title).OnClick(func() { open.Set(true) })
					BottomSheet(open, title, func() {
						row := ListRowOpt{Title: first, Selected: true}
						if kind == "icon" {
							row.Leading = func() { lead = ui.Icon(IconServer).Style(s.Width(18), s.Height(18)) }
						}
						SheetItem(row)
						SheetSeparator()
						SheetItem(ListRowOpt{Title: second})
					})
				}
			}, 390, 844)
			defer tt.Close()
			tt.Click(title)
			tt.Advance(time.Second)
			tt.Frame()
			unselected, _ := tt.Find(second)
			if kind == "menu" {
				tt.Hover(first)
				tt.Frame()
			}
			y := int(unselected.Center().Y) - 44
			if kind == "icon" || kind == "single" {
				y -= 17
			}
			tt.Press(ui.Point{X: 190, Y: float32(y)}, 0)
			im := tt.Image()
			bg := im.RGBAAt(2, y)
			left, right := 0, 390
			for left < 390 && im.RGBAAt(left, y) == bg {
				left++
			}
			for right > 0 && im.RGBAAt(right-1, y) == bg {
				right--
			}
			ink := func(y int) int {
				for x := 0; x < 390; x++ {
					if im.RGBAAt(x, y).R < 140 {
						return x
					}
				}
				return -1
			}
			start := ink(y)
			if lead.Valid() {
				start = int(lead.Bounds().X)
			}
			other := ink(int(unselected.Center().Y))
			end := 0
			if kind == "menu" {
				shortcut, _ := tt.Find("F2")
				end = int(shortcut.X + shortcut.W)
			} else {
				// 取标题实绘列，避免把同名触发器或面板的无障碍标签当成文字。
				if x := ink(y - 44); x != other {
					t.Errorf("title=%d row=%d", x, other)
				}
			}
			if kind != "menu" {
				// 对勾左右路径端点关于图标中心对称，以整幅墨迹的中点还原图标视框右缘。
				lo, hi := 390, 0
				for j := y - 18; j <= y+18; j++ {
					for x := 300; x < 390; x++ {
						if im.RGBAAt(x, j).R < 180 {
							lo = min(x, lo)
							hi = max(hi, x+1)
						}
					}
				}
				end = (lo+hi)/2 + 10
			}
			if left != 16 || right != 374 || start-left < 12 || right-end != start-left || other != 28 {
				t.Errorf("highlight=%d..%d content=%d..%d other=%d y=%d", left, right, start, end, other, y)
			}
		})
	}
}

// TestDrawerMotion 验证左右抽屉进出场和遮罩同步，拖回过半关闭，否则回弹。
func TestDrawerMotion(t *testing.T) {
	for _, side := range []SheetSide{SheetLeft, SheetRight} {
		for _, distance := range []float32{80, 180} {
			open := ui.NewSignal(false)
			var panel ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				Sheet(open, side, 280, func() { panel = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("Panel") })
			}, 390, 700)
			open.Set(true)
			tt.Frame()
			tt.Advance(70 * time.Millisecond)
			tt.Frame()
			x := panel.Bounds().X
			off := func() float32 {
				if side == SheetRight {
					return panel.Bounds().X - 110
				}
				return -panel.Bounds().X
			}
			shade := tt.Image().RGBAAt(350, 350).R
			if side == SheetRight {
				shade = tt.Image().RGBAAt(20, 350).R
			}
			if off() <= 0 || off() >= 280 || shade >= 248 || shade <= 148 {
				t.Fatalf("enter x=%g shade=%d", x, shade)
			}
			tt.Advance(time.Second)
			tt.Frame()
			start, sign := float32(245), float32(-1)
			if side == SheetRight {
				start, sign = 145, 1
			}
			pt := func(dx float32) ui.Point { return ui.Point{X: start + sign*dx, Y: 220} }
			tt.FingerDown(pt(0))
			tt.FingerMove(pt(15))
			tt.Advance(300 * time.Millisecond)
			tt.FingerMove(pt(distance))
			if off() < distance-16 {
				t.Fatalf("drag offset=%g", off())
			}
			tt.Advance(250 * time.Millisecond)
			tt.FingerUp(pt(distance))
			if open.Peek() != (distance < 140) {
				t.Fatalf("open=%v distance=%g", open.Peek(), distance)
			}
			tt.Advance(time.Second)
			tt.Frame()
			if open.Peek() {
				if off() != 0 {
					t.Fatal(off())
				}
				open.Set(false)
				tt.Frame()
				tt.Advance(65 * time.Millisecond)
				tt.Frame()
				if !panel.Valid() || off() <= 0 || off() >= 280 {
					t.Fatal("missing exit")
				}
				tt.Advance(time.Second)
				tt.Frame()
			}
			if panel.Valid() {
				t.Fatal("not unmounted")
			}
			tt.Close()
		}
	}
}

// TestSheetControls 验证触控面板打开时不唤起键盘，选中项带勾，正文撑满。
func TestSheetControls(t *testing.T) {
	for _, id := range []string{"workbench", "floating"} {
		theme, _ := BuildTheme(id, "one", false, ThemeOptions{Touch: true})
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			BottomSheet(open, "Options", func() {
				TextInput(ui.NewSignal("")).Label("Search")
				SheetItem(ListRowOpt{Title: "Current", Selected: true})
			})
		}, 390, 844)
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		r, _ := tt.Find("Search")
		if r.W != 358 || tt.Focused("Search") {
			t.Errorf("%s input=%v focus=%v", id, r, tt.Focused("Search"))
		}
		row, _ := tt.Find("Current")
		im := tt.Image()
		ink := false
		for x := 342; x < 362; x++ {
			for y := int(row.Y); y < int(row.Y+row.H); y++ {
				c := im.RGBAAt(x, y)
				if int(c.B)-int(c.R) > 60 {
					ink = true
				}
			}
		}
		if !ink {
			t.Error("missing check")
		}
		tt.Click("Search")
		if !tt.Focused("Search") || !pixelNear(tt, r.Center().X, r.Y, theme.Colors.BorderFocused, 1) {
			t.Error("missing focus border")
		}
		tt.Close()
	}
}

// TestSheetSectionAlignment 检查纯文字分组与混合图标分组的文字列。
func TestSheetSectionAlignment(t *testing.T) {
	for _, icons := range []bool{false, true} {
		open := ui.NewSignal(false)
		var section ui.Element
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			BottomSheet(open, "Options", func() {
				section = SheetSection("█Group")
				opt := ListRowOpt{Title: "█First"}
				if icons {
					opt.Icon = IconServer
				}
				SheetItem(opt)
				SheetItem(ListRowOpt{Title: "█Second", ReserveIconSlot: icons})
			})
		}, 390, 844)
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		im := tt.Image()
		first, _ := tt.Find("█First")
		second, _ := tt.Find("█Second")
		ink := func(y, start int) int {
			for x := start; x < 150; x++ {
				if im.RGBAAt(x, y).R < 150 {
					return x
				}
			}
			return -1
		}
		heading := ink(int(section.Bounds().Y+25), 0)
		start := 0
		want := 28
		if icons {
			start = 50
			want = 52
		}
		a, b := ink(int(first.Center().Y), start), ink(int(second.Center().Y), start)
		if heading != 28 || a != want || b != a || first.W != 358 {
			t.Errorf("icons=%v heading=%v first=%v second=%v width=%v", icons, heading, a, b, first.W)
		}
		tt.Close()
	}
}

// TestBottomSheetFrames 检查首次打开和再次打开的每一帧，关闭后再卸载。
func TestBottomSheetFrames(t *testing.T) {
	open := ui.NewSignal(false)
	var body ui.Element
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		BottomSheet(open, "Panel", func() { body = ui.Box().Style(s.Height(320), s.NoShrink(true)) })
	}, 390, 844)
	defer tt.Close()
	tt.SetInsets(40, 0, 34, 0)
	for _, show := range []bool{true, false, true, false} {
		open.Set(show)
		var ys []int
		for range 45 {
			tt.Frame()
			r, ok := tt.Find("Panel")
			if !ok {
				ys = append(ys, 844)
			} else {
				ys = append(ys, int(r.Y))
			}
		}
		moves := 0
		for i := 1; i < len(ys); i++ {
			delta := ys[i] - ys[i-1]
			if show {
				delta = -delta
			}
			if delta < 0 || delta > 50 {
				t.Fatalf("show=%v discontinuous at %d: %v", show, i, ys)
			}
			if delta > 0 {
				moves++
			}
		}
		if moves < 10 || show && (ys[0] < 840 || ys[len(ys)-1] != 415) || !show && ys[len(ys)-1] != 844 {
			t.Fatalf("show=%v frames=%v", show, ys)
		}
		if show != body.Valid() {
			t.Fatal("mount", show)
		}
	}
}

// TestSheetTabAlignment 验证单行标题不因行尾关闭按钮或勾选标记落到下一行。
func TestSheetTabAlignment(t *testing.T) {
	for _, selected := range []bool{true, false} {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			BottomSheet(open, "Tabs", func() {
				SheetItem(ListRowOpt{Title: "AGENTS.md", Icon: IconBranch, Selected: selected, Trailing: func() { IconButton(IconX, "Close") }})
			})
		}, 390, 844)
		defer tt.Close()
		open.Set(true)
		tt.Advance(time.Second)
		tt.Frame()
		row, _ := tt.Find("AGENTS.md")
		close, _ := tt.Find("Close")
		img := tt.Image()
		minY, maxY := 844, 0
		for y := int(row.Y) - 5; y < int(row.Y+row.H)+20 && y < 844; y++ {
			for x := 54; x < 170; x++ {
				if img.RGBAAt(x, y).R < 130 {
					minY = min(y, minY)
					maxY = max(y, maxY)
				}
			}
		}
		if abs((minY+maxY)/2-int(close.Center().Y)) > 3 || row.Center().Y != close.Center().Y {
			t.Errorf("selected=%v row=%v close=%v ink=%d..%d", selected, row, close, minY, maxY)
		}
	}
}

// TestSheetActionColumn 验证勾选标记与关闭按钮共用同一操作列。
func TestSheetActionColumn(t *testing.T) {
	for _, width := range []float32{390, 600} {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			BottomSheet(open, "Options", func() {
				SheetItem(ListRowOpt{Title: "Chosen", Selected: true})
				SheetItem(ListRowOpt{Title: "Other", Buttons: []IconAction{{Icon: IconX, Label: "Close", OnClick: func() {}}}})
			})
		}, width, 844)
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		chosen, _ := tt.Find("Chosen")
		close, ok := tt.Find("Close")
		lo, hi := int(width), 0
		im := tt.Image()
		for x := int(width) - 80; x < int(width)-20; x++ {
			for y := int(chosen.Center().Y) - 12; y < int(chosen.Center().Y)+12; y++ {
				if im.RGBAAt(x, y).R < 180 {
					lo = min(lo, x)
					hi = max(hi, x+1)
				}
			}
		}
		center := float32(lo+hi) / 2
		diff := center - close.Center().X
		if !ok || diff < -.5 || diff > .5 || close.W != 44 || close.H != 44 || close.Center().X != width-38 || chosen.X+chosen.W != close.X+close.W {
			t.Errorf("check=%g close=%v chosen=%v", center, close, chosen)
		}
		tt.Close()
	}
}

// TestSheetSearch 验证搜索框与分段、选中行的底色齐边，标题内缩，清除不收键盘。
func TestSheetSearch(t *testing.T) {
	for _, dark := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		query := ui.NewSignal("")
		open := ui.NewSignal(false)
		var section ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			BottomSheet(open, "Models", func() {
				SheetSearch(query, SearchFieldOpt{Placeholder: "Filter"})
				section = SheetSection("█Models")
				SegmentedWith(ui.NewSignal(0), []SegmentedItem{{Label: "Low"}, {Label: "High"}}, SegmentedOpt{FullWidth: true})
				SheetItem(ListRowOpt{Title: "Chosen", Selected: true})
			})
		}, 390, 844)
		defer tt.Close()
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find("Filter")
		if !ok || r.X != 16 || r.X+r.W != 374 || r.H != 44 || tt.Focused("Filter") {
			t.Fatal(r)
		}
		left, _ := tt.Find("Low")
		right, _ := tt.Find("High")
		for dy := 0; dy < 44; dy++ {
			if pixelNear(tt, left.X+24, left.Y+float32(dy)+.5, theme.Colors.Inset, 1) != (dy < 4 || dy >= 40) {
				t.Errorf("sheet slider dark=%v y=%v dy=%d", dark, left.Y, dy)
			}
		}
		chosen, _ := tt.Find("Chosen")
		if left.X != r.X || right.X+right.W != r.X+r.W || chosen.X != r.X || chosen.W != r.W || left.H != 44 || right.H != 44 || chosen.H != 44 {
			t.Fatal(r, left, right, chosen)
		}
		if !pixelNear(tt, 100, chosen.Center().Y, theme.Colors.Raised, 1) {
			t.Fatal("idle selection fill")
		}
		tt.Press(chosen.Center(), 0)
		for _, box := range []ui.Rect{r, left, chosen} {
			if box != chosen && theme.Colors.Inset == theme.Colors.Raised {
				continue
			}
			for _, x := range []float32{15, 16, 373, 374} {
				if pixelNear(tt, x, box.Center().Y, theme.Colors.Raised, 1) != (x == 15 || x == 374) {
					t.Fatalf("box=%v x=%g", box, x)
				}
			}
		}
		tt.Release(chosen.Center())
		y := section.Bounds().Y + 25
		if pixelNear(tt, 28, y, theme.Colors.Raised, 2) || !pixelNear(tt, 27, y, theme.Colors.Raised, 2) || !pixelNear(tt, 19, r.Center().Y, theme.Colors.Inset, 1) {
			t.Fatal("section or field inset")
		}
		tt.FingerDown(r.Center())
		tt.FingerUp(r.Center())
		tt.Type("foo")
		clear, ok := tt.Find("Clear search")
		if !ok || clear.H != 44 || clear.W != 44 {
			t.Fatal(clear)
		}
		tt.FingerDown(clear.Center())
		tt.FingerUp(clear.Center())
		if query.Peek() != "" || !tt.Focused("Filter") {
			t.Fatal(query.Peek())
		}
	}
}

// TestSheetSearchSpacing 验证搜索框和首个选项之间留出独立间距。
func TestSheetSearchSpacing(t *testing.T) {
	for _, dark := range []bool{true, false} {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			BottomSheet(open, "Models", func() {
				SheetSearch(ui.NewSignal(""), SearchFieldOpt{Placeholder: "Filter"})
				SheetItem(ListRowOpt{Title: "Auto", Selected: true})
			})
		}, 390, 844)
		defer tt.Close()
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		r, _ := tt.Find("Filter")
		item, _ := tt.Find("Auto")
		if item.Y-r.Y-r.H < 8 {
			t.Fatal(r, item)
		}
	}
}

// TestBottomSheetRemoveRow 检查删行期间的收拢、淡出和面板高度。
func TestBottomSheetRemoveRow(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name          string
		count, remove int
	}{
		{"first", 3, 0}, {"middle", 3, 1}, {"last", 3, 2}, {"scrolling", 18, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			rows := make([]int, tc.count)
			for i := range rows {
				rows[i] = i
			}
			items := ui.NewSignalFunc(rows, nil)
			const title = "Tabs"
			removedName := fmt.Sprintf("Tab %d", tc.remove)
			clicks := 0
			ink := s.RGB(180, 30, 50)
			var removeRow ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				BottomSheet(ui.NewSignal(true), title, func() {
					ui.For(items, func(i int) int { return i }, func(i int) {
						opt := ListRowOpt{Title: fmt.Sprintf("Tab %d", i)}
						if i == tc.remove {
							opt.Buttons = []IconAction{{Icon: IconX, Label: "Close tab", OnClick: func() {
								items.Set(append(append([]int{}, rows[:tc.remove]...), rows[tc.remove+1:]...))
							}}}
						}
						row := SheetItem(opt).OnClick(func() {
							if i == tc.remove {
								clicks++
							}
						}).Style(SheetRowTransition())
						if i == tc.remove {
							removeRow = row.Style(s.Background(ink))
						}
					})
					SheetItem(ListRowOpt{Title: "Add"})
				})
			}, 390, 844)
			defer tt.Close()
			tt.SetInsets(40, 0, 34, 0)
			tt.Advance(time.Second)
			initial, _ := tt.Find(title)
			oldRow := removeRow.Bounds()
			if oldRow.Empty() || !pixelNear(tt, oldRow.X+oldRow.W-16, oldRow.Center().Y, ink, 1) {
				t.Fatal(oldRow)
			}
			footer, _ := tt.Find("Add")
			first := fmt.Sprintf("Tab %d", 0)
			if tc.remove == 0 {
				first = "Tab 1"
			}
			beforeFirst, _ := tt.Find(first)

			// 2. 删除后不再响应输入，尚在离场的行同时收拢和淡出。
			closeButton, ok := tt.Find("Close tab")
			if !ok {
				t.Fatal("close button missing")
			}
			tt.FingerDown(closeButton.Center())
			tt.FingerUp(closeButton.Center())
			midway, fading := false, false
			prevHeight := initial.H
			for frame := range 9 {
				if frame > 0 {
					tt.Frame()
				}
				if tc.count == 3 {
					add, ok := tt.Find("Add")
					if !ok || math.Abs(float64(add.Y-footer.Y)) > 1 {
						t.Fatalf("frame %d: add button Y=%g, before deletion %g", frame, add.Y, footer.Y)
					}
				}
				panel, _ := tt.Find(title)
				row := removeRow.Bounds()
				if tt.HasExactText(removedName) || panel.H > prevHeight+.1 || math.Abs(float64(panel.Y+panel.H-initial.Y-initial.H)) > 1 {
					t.Fatalf("frame %d: panel %v, exiting row %v", frame, panel, row)
				}
				image := tt.Image()
				coloredRows := 0
				for y := 0; y < image.Bounds().Dy(); y++ {
					pixel := image.RGBAAt(int(oldRow.X+oldRow.W-16), y)
					if int(pixel.R)-int(pixel.G) > 12 {
						coloredRows++
						fading = fading || pixel.G > ink.G
					}
				}
				midway = midway || coloredRows > 0 && float32(coloredRows) < oldRow.H-1
				if !row.Empty() && math.Abs(float64(row.Y-panel.Y-(oldRow.Y-initial.Y))) > 1 {
					t.Fatalf("frame %d: empty space appeared above the rows: panel=%v row=%v", frame, panel, row)
				}
				if tc.count > 3 && math.Abs(float64(panel.H-initial.H)) > .1 {
					t.Fatalf("capped panel changed height %v -> %v", initial, panel)
				}
				if frame == 0 {
					tt.ClickAt(oldRow.Center())
				}
				prevHeight = panel.H
			}
			tt.Advance(time.Second)
			panel, _ := tt.Find(title)
			if !midway || !fading || clicks > 0 || removeRow.Valid() {
				t.Fatalf("row collapse=%v fade=%v clicks=%d row still mounted=%v", midway, fading, clicks, removeRow.Valid())
			}
			if tc.count == 3 {
				last, _ := tt.Find("Add")
				afterFirst, _ := tt.Find(first)
				gap := beforeFirst.Y - initial.Y
				if tc.remove == 0 {
					gap -= oldRow.H
				}
				if math.Abs(float64(initial.H-panel.H-oldRow.H)) > 1 || math.Abs(float64(last.Y-footer.Y)) > 1 || math.Abs(float64(afterFirst.Y-panel.Y-gap)) > 1 {
					t.Fatalf("panel %v -> %v, footer %v -> %v, first gap %g -> %g", initial, panel, footer, last, gap, afterFirst.Y-panel.Y)
				}
			}
		})
	}
}

// TestSheetTouchFocus 验证触控抽屉独占键盘导航，首个输入框等待点按。
func TestSheetTouchFocus(t *testing.T) {
	ui.TakeTurn(t)
	for _, side := range []SheetSide{SheetLeft, SheetRight} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			// 1. 在编辑中的页面上打开左、右抽屉。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				TextInput(ui.NewSignal("")).Label("Page")
				Sheet(open, side, 280, func() { TextInput(ui.NewSignal("")).Label("Filter") })
			}, 390, 844)
			defer tt.Close()
			page, _ := tt.Find("Page")
			tt.FingerDown(page.Center())
			tt.FingerUp(page.Center())
			if !tt.Focused("Page") {
				t.Fatal("输入框未进入编辑")
			}
			open.Set(true)
			tt.Advance(time.Second)
			if _, visible := tt.AccessNamed("Page"); visible {
				t.Fatal("抽屉未隔离背景页面")
			}
			if active, _ := tt.TextInputActive(); active {
				t.Fatal("打开抽屉后仍在编辑")
			}
			// 2. 点遮罩关闭后不重新激活原输入框。
			scrim := ui.Point{X: 375, Y: 400}
			if side == SheetRight {
				scrim.X = 15
			}
			tt.FingerDown(scrim)
			tt.FingerUp(scrim)
			tt.Advance(time.Second)
			if active, _ := tt.TextInputActive(); open.Peek() || active {
				t.Fatal("关闭抽屉后重新激活了背景输入框")
			}
			// 3. 再次打开时，Tab 只在抽屉内移动。
			open.Set(true)
			tt.Advance(time.Second)
			for range 2 {
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Filter") {
					t.Fatal("焦点离开抽屉")
				}
			}
		})
	}
}

// TestBottomSheetModelEntrance 检查长列表在不同首帧时序下的滑入轨迹。
func TestBottomSheetModelEntrance(t *testing.T) {
	ui.TakeTurn(t)
	var first [4]float32
	for _, tc := range []struct {
		count   int
		atFrame bool
	}{{50, false}, {50, true}, {200, false}, {500, false}} {
		t.Run(fmt.Sprintf("models=%d/atFrame=%t", tc.count, tc.atFrame), func(t *testing.T) {
			// 1. 在帧间或布局前打开同样的搜索面板。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			open, query := ui.NewSignal(false), ui.NewSignal("")
			options := make([]SelectOption, tc.count)
			for i := range options {
				options[i] = SelectOption{Label: fmt.Sprintf("Model %d", i), Icon: IconBot}
			}
			var c *ui.Context
			tt := ui.NewTester(func() {
				c = ui.Current()
				ApplyTheme(theme)
				BottomSheet(open, "Models", func() {
					SheetSearch(query, SearchFieldOpt{Placeholder: "Filter"})
					SelectOptions(SelectOptionsOpt{Options: options, Query: query.Get})
				})
			}, 390, 844)
			defer tt.Close()
			if tc.atFrame {
				c.After(16*time.Millisecond, func() { open.Set(true) })
			} else {
				open.Set(true)
			}
			// 2. 从布局首帧起，在 0、80、160、320ms 读取搜索框位置。
			var y [4]float32
			for i, frames := range []int{1, 5, 5, 10} {
				for range frames {
					tt.Frame()
				}
				field, ok := tt.Find("Filter")
				if !ok {
					t.Fatal("未找到搜索框")
				}
				y[i] = field.Y
			}
			t.Logf("搜索框 Y：%v", y)
			if y[0] < 844 || y[1] >= 844 || y[1] <= y[2] || y[2] <= y[3] {
				t.Fatalf("未从底部平滑滑入：%v", y)
			}
			if first == [4]float32{} {
				first = y
			} else if first != y {
				t.Fatalf("搜索框轨迹 %v，期望 %v", y, first)
			}
			tt.Advance(time.Second)
			panel, _ := tt.Find("Models")
			row, ok := tt.Find("Model 0")
			if panel.H != 844*.75 || !ok || row.Y < panel.Y || row.Y+row.H > 844 {
				t.Fatalf("panel=%v first=%v", panel, row)
			}
		})
	}
}

// TestBottomSheetShrink 验证批量筛选直接调整面板高度，不再追踪弹簧。
func TestBottomSheetShrink(t *testing.T) {
	ui.TakeTurn(t)
	for _, count := range []int{6, 18, 500} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			// 1. 初始内容有短有长，长列表在展开后筛选。
			rows := ui.NewSignal(count)
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				BottomSheet(ui.NewSignal(true), "Models", func() {
					ui.Dynamic(func() {
						for range rows.Get() {
							SheetItem(ListRowOpt{Title: "Model"})
						}
					})
				})
			}, 390, 844)
			defer tt.Close()
			tt.Frame()
			if count > 6 {
				tt.Advance(time.Second)
			}
			// 2. 批量换行后立即使用新的自然高度。
			initial, _ := tt.Find("Models")
			rows.Set(1)
			for range 3 {
				tt.Frame()
			}
			partway, _ := tt.Find("Models")
			tt.Advance(time.Second)
			final, _ := tt.Find("Models")
			if initial.H <= partway.H || math.Abs(float64(partway.H-final.H)) > 1 || final.H <= 0 {
				t.Fatalf("height: %v -> %v -> %v", initial.H, partway.H, final.H)
			}
		})
	}
}

// TestSideSheetReleaseVelocity 用同一批派发但平台时间不同的样本验证反向抖动和停留。
func TestSideSheetReleaseVelocity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stopMS float64
		kind   ui.PointerEventKind
		want   float32
	}{
		{"1 px reversal in 1ms", 1081, ui.PointerRelease, -99 / .081},
		{"held for 200ms", 1281, ui.PointerRelease, 0},
		{"canceled", 0, ui.PointerCancel, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d dragSamples
			now := time.Unix(100, 0)
			d.reset(now, 1000, ui.Point{X: 500, Y: 100})
			d.add(now, 1040, ui.Point{X: 450, Y: 150})
			d.add(now, 1080, ui.Point{X: 400, Y: 200})
			ev := ui.PointerEvent{Kind: tc.kind, Time: tc.stopMS, Window: ui.Point{X: 401, Y: 199}}
			velocity := d.pointerVelocity(now, ev)
			if math.Abs(float64(velocity.X-tc.want)) > .1 || math.Abs(float64(velocity.Y+tc.want)) > .1 {
				t.Fatalf("松手速度 %v，预期横向 %.1f、纵向 %.1f", velocity, tc.want, -tc.want)
			}
		})
	}
}

// TestBottomSheetTouchMotion 检查手机换用短曲线，桌面窄窗仍使用原弹簧。
func TestBottomSheetTouchMotion(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		touch                    bool
		minProgress, maxProgress float32
	}{
		{"touch", true, .90, 1}, {"desktop", false, .60, .85},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				BottomSheet(open, "Panel", func() { ui.Box().Style(s.Height(300), s.NoShrink(true)) })
			}, 390, 844)
			defer tt.Close()
			start := tt.Now()
			open.Set(true)
			for tt.Now().Sub(start) < 208*time.Millisecond {
				tt.Frame()
			}
			frame, ok := tt.Find("Panel")
			tt.Advance(time.Second)
			rest, _ := tt.Find("Panel")
			if !ok || rest.Y >= 844 {
				t.Fatalf("没有测到面板：%+v → %+v", frame, rest)
			}
			progress := (844 - frame.Y) / (844 - rest.Y)
			if progress < tc.minProgress || progress > tc.maxProgress {
				t.Fatalf("200ms 后进度 %g，不在 %g–%g", progress, tc.minProgress, tc.maxProgress)
			}
		})
	}
}

// TestActivityDetailsKeepsDetentDuringStreaming 检查内容跨过满档门槛时每帧的顶边。
func TestActivityDetailsKeepsDetentDuringStreaming(t *testing.T) {
	for _, tc := range []struct {
		name    string
		full    bool
		heights []float32
	}{
		{"medium short to long to short", false, []float32{421, 445, 421}},
		{"medium long to short to long", false, []float32{445, 421, 445}},
		{"full long to short to long", true, []float32{445, 421, 445}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			h := ui.NewSignal(tc.heights[0])
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				ActivityDetailsSheet(open, "Details", func() bool { return false }, func() { ui.Box().Style(s.Height(h), s.NoShrink(true)) })
			}, 390, 800)
			defer tt.Close()
			tt.SetInsets(48, 0, 0, 0)
			tt.Advance(time.Second)
			edge := func() float32 {
				r, ok := tt.Find("Details")
				if !ok {
					t.Fatal("详情抽屉未挂载")
				}
				return r.Y
			}
			const medium float32 = 320
			if math.Abs(float64(edge()-medium)) > .01 {
				t.Fatalf("中档顶边 %.2f", edge())
			}
			start := ui.Point{X: 195, Y: edge() + 9}
			if tc.full {
				swipeBottomSheetTest(tt, start, ui.Point{X: 195, Y: 65})
				if math.Abs(float64(edge()-48)) > .01 {
					t.Fatalf("满档顶边 %.2f", edge())
				}
			} else if tc.heights[0] == 421 {
				swipeBottomSheetTest(tt, start, ui.Point{X: 195, Y: 65})
				if math.Abs(float64(edge()-medium)) > .01 {
					t.Fatalf("短正文不应拉到满档: %.2f", edge())
				}
			}
			anchored := edge()
			for _, height := range tc.heights[1:] {
				h.Set(height)
				lo, hi := anchored, anchored
				for range 25 {
					tt.Frame()
					y := edge()
					lo = min(lo, y)
					hi = max(hi, y)
				}
				t.Logf("正文 %gpt：顶边 %.2fpt，25 帧区间 %.2f–%.2fpt", height, anchored, lo, hi)
				if math.Abs(float64(lo-anchored)) > .001 || math.Abs(float64(hi-anchored)) > .001 {
					t.Errorf("正文变化移动了停靠点")
				}
			}
			if tc.full {
				h.Set(421)
				tt.Advance(time.Second)
				start.Y = edge() + 9
				swipeBottomSheetTest(tt, start, ui.Point{X: 195, Y: edge() + 180})
				if math.Abs(float64(edge()-medium)) > .01 {
					t.Fatalf("正文变短后主动拖回，应回中档：%.2f", edge())
				}
			}
		})
	}
}

// TestSheetCloseDuringDrag 检查外部关闭后，旧手指不能再拖回侧栏或底部抽屉。
func TestSheetCloseDuringDrag(t *testing.T) {
	for _, tc := range []struct {
		name               string
		viewport           func(*ui.Signal[bool], func())
		start, first, pull ui.Point
		escape             bool
	}{
		{"left/escape", func(open *ui.Signal[bool], content func()) { Sheet(open, SheetLeft, 280, content) }, ui.Point{X: 140, Y: 250}, ui.Point{X: 110, Y: 250}, ui.Point{X: 200, Y: 250}, true},
		{"right/program", func(open *ui.Signal[bool], content func()) { Sheet(open, SheetRight, 280, content) }, ui.Point{X: 240, Y: 250}, ui.Point{X: 270, Y: 250}, ui.Point{X: 180, Y: 250}, false},
		{"bottom/escape", func(open *ui.Signal[bool], content func()) {
			bottomSheetPanel(open, bottomSheetOpt{label: "Bottom", background: GetTheme().Colors.Raised, detents: func() []float32 { return []float32{.6, .9} }}, content)
		}, ui.Point{X: 190, Y: 330}, ui.Point{X: 190, Y: 365}, ui.Point{X: 190, Y: 245}, true},
		{"bottom/program", func(open *ui.Signal[bool], content func()) {
			bottomSheetPanel(open, bottomSheetOpt{label: "Bottom", background: GetTheme().Colors.Raised, detents: func() []float32 { return []float32{.6, .9} }}, content)
		}, ui.Point{X: 190, Y: 330}, ui.Point{X: 190, Y: 365}, ui.Point{X: 190, Y: 245}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var mark ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				tc.viewport(open, func() { mark = ui.Box().Style(s.Width(s.Fill), s.Height(30)) })
			}, 390, 800)
			defer tt.Close()
			tt.Advance(time.Second)
			edge := func() float32 {
				x, y := mark.LocalToWindow(0, 0)
				if tc.start.Y == 330 {
					return 800 - y
				}
				if tc.start.X == 140 {
					return x + mark.Bounds().W
				}
				return 390 - x
			}
			tt.FingerDown(tc.start)
			tt.FingerMove(tc.first)
			before := edge()
			if tc.escape {
				tt.Key(0, ui.KeyEscape)
			} else {
				open.Set(false)
				tt.Frame()
			}
			if open.Peek() {
				t.Fatal("未响应外部关闭")
			}
			tt.FingerMove(tc.pull)
			after := edge()
			tt.FingerUp(tc.pull)
			tt.Advance(time.Second)
			t.Logf("关前 %.2fpt；旧指反向后 %.2fpt；松手后 open=%t", before, after, open.Peek())
			if after > before+.001 || open.Peek() || mark.Valid() {
				t.Error("旧指反向移动或松手打断了外部关闭")
			}
		})
	}
}
