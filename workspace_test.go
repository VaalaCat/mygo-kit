package kit

import (
	"crypto/sha256"
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// workspaceFixture 返回带侧栏、两个右面板和一个下面板的工作台；state 由测试持有。
func workspaceFixture(state *WorkspaceState) func(*ui.Context) {
	return func(c *ui.Context) {
		ApplyTheme(c, OneLight())
		Workspace(c, state, WorkspaceOpt{
			TitleBar: func() { ui.Text(c, "Title") },
			Sidebar:  func() { ui.Text(c, "Sidebar body") },
			Center:   func() { ui.Text(c, "Center body") },
			RightPanels: []Panel{
				{ID: "outline", Title: "Outline", Icon: IconFiles, Content: func() { ui.Text(c, "Outline body") }},
				{ID: "info", Title: "Info", Icon: IconInfo, Content: func() { ui.Text(c, "Info body") }},
			},
			BottomPanels: []Panel{{ID: "terminal", Title: "Terminal", Icon: IconTerminal, Content: func() { ui.Text(c, "Terminal body") }}},
		})
	}
}

// TestWorkspace 验证状态栏按钮开关 Dock、切换面板，以及窄窗口把侧栏改为抽屉。
func TestWorkspace(t *testing.T) {
	// 1. 每个用例使用独立状态和离屏窗口。
	tests := []struct {
		name  string
		width int
		state WorkspaceState
		run   func(*testing.T, *ui.Tester, *WorkspaceState)
	}{
		{"status-button-toggles-right-dock", 1200, WorkspaceState{}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			if tt.HasText("Outline body") {
				t.Fatal("dock open by default")
			}
			// Dock 标题行与状态栏按钮同名，先记下关闭状态时按钮的位置。
			outline, _ := tt.Find("Outline")
			info, _ := tt.Find("Info")
			click := func(r ui.Rect) { tt.ClickAt(r.X+r.W/2, r.Y+r.H/2) }
			click(outline)
			if !s.Right.Open || s.Right.ActivePanel != "outline" || !tt.HasText("Outline body") {
				t.Fatalf("not opened: %+v %v", s.Right, tt.Texts())
			}
			click(info)
			if !s.Right.Open || s.Right.ActivePanel != "info" || tt.HasText("Outline body") || !tt.HasText("Info body") {
				t.Fatalf("not switched: %+v", s.Right)
			}
			click(info)
			if s.Right.Open || tt.HasText("Info body") {
				t.Fatalf("not closed: %+v", s.Right)
			}
		}},
		{"status-button-toggles-bottom-dock", 1200, WorkspaceState{}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			tt.Click("Terminal")
			if !s.Bottom.Open || s.Bottom.ActivePanel != "terminal" || !tt.HasText("Terminal body") || s.Right.Open {
				t.Fatalf("bottom=%+v right=%+v", s.Bottom, s.Right)
			}
			tt.Click("Close")
			if s.Bottom.Open || tt.HasText("Terminal body") {
				t.Fatalf("close button did not close: %+v", s.Bottom)
			}
		}},
		{"default-sizes-and-resize-write-back", 1200, WorkspaceState{SidebarOpen: true, Right: DockState{Open: true, ActivePanel: "outline"}, Bottom: DockState{Open: true, ActivePanel: "terminal"}}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			if s.SidebarWidth != 240 || s.Right.Size != 360 || s.Bottom.Size != 240 {
				t.Fatalf("defaults: %+v", s)
			}
			outline, _ := tt.Find("Outline body")
			if outline.X < 1200-362 || outline.X > 1200-340 {
				t.Fatalf("right dock is not 360 wide: x=%v", outline.X)
			}
			terminal, _ := tt.Find("Terminal body")
			if terminal.Y < 760-240-12 || terminal.Y > 760-240+40 {
				t.Fatalf("bottom dock is not 240 high: y=%v", terminal.Y)
			}
			// 拖动右 Dock 分隔线后，宽度写回状态。
			tt.Press(1200-360, 300)
			tt.Move(1200-300, 300)
			tt.Release(1200-300, 300)
			if s.Right.Size > 320 || s.Right.Size < 280 {
				t.Fatalf("right size not written back: %v", s.Right.Size)
			}
		}},
		{"narrow-sidebar-renders-as-sheet", 700, WorkspaceState{}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			s.SidebarOpen = false
			tt.Frame()
			if tt.HasText("Sidebar body") {
				t.Fatal("sidebar visible while closed")
			}
			tt.Click("Toggle sidebar")
			if s.SidebarOpen || !tt.HasText("Sidebar body") {
				t.Fatal("sidebar sheet missing or written back to state")
			}
			body, _ := tt.Find("Sidebar body")
			center, _ := tt.Find("Center body")
			if body.X > 240 || center.X > 100 {
				// 抽屉覆盖在中间区上，不挤压中间区。
				t.Fatalf("sidebar=%v center=%v", body, center)
			}
			tt.Key(0, ui.KeyEscape)
			if tt.HasText("Sidebar body") {
				t.Fatal("Escape did not close sheet")
			}
		}},
		{"narrow-drawer-starts-below-title-bar", 700, WorkspaceState{}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			// 抽屉和遮罩从顶栏下缘开始：顶栏文字始终可见，点遮罩上方的顶栏区域不会关闭抽屉。
			if !s.IsNarrow() {
				t.Fatal("IsNarrow is false at 700 wide")
			}
			s.ShowSidebar()
			tt.Frame()
			title, _ := tt.Find("Title")
			body, _ := tt.Find("Sidebar body")
			if body.Y < OneLight().Metrics.HeaderHeight || title.Y+title.H > OneLight().Metrics.HeaderHeight {
				t.Fatalf("title=%v body=%v", title, body)
			}
			tt.ClickAt(600, 10)
			if !tt.HasText("Sidebar body") {
				t.Fatal("click on the title bar closed the drawer")
			}
			tt.ClickAt(600, 300)
			if tt.HasText("Sidebar body") {
				t.Fatal("click on the scrim did not close the drawer")
			}
		}},
		{"wide-window-is-not-narrow", 1200, WorkspaceState{}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			if s.IsNarrow() {
				t.Fatal("IsNarrow is true at 1200 wide")
			}
		}},
		{"narrow-right-dock-renders-as-sheet", 700, WorkspaceState{Right: DockState{Open: true, ActivePanel: "info"}}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			// 保存的布局里右 Dock 打开，窄窗口启动时不自动弹出抽屉。
			if tt.HasText("Info body") {
				t.Fatal("drawer opened on startup")
			}
			tt.Click("Info")
			body, ok := tt.Find("Info body")
			if !ok || body.X < 700-360 {
				t.Fatalf("right sheet missing or misplaced: %v %v", body, ok)
			}
			tt.Key(0, ui.KeyEscape)
			if !s.Right.Open || tt.HasText("Info body") {
				t.Fatal("Escape did not close right sheet or changed saved layout")
			}
		}},
		{"narrow-methods-drive-drawers", 700, WorkspaceState{}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			// 命令入口：窄窗口里 ShowPanel 打开右抽屉但不改写 Right.Open。
			s.ShowPanel(&s.Right, "info")
			tt.Frame()
			if !s.IsPanelShown(&s.Right, "info") || s.IsPanelShown(&s.Right, "outline") || s.Right.Open || !tt.HasText("Info body") {
				t.Fatalf("ShowPanel: right=%+v shown=%v", s.Right, s.IsPanelShown(&s.Right, "info"))
			}
			s.ToggleSidebar()
			tt.Frame()
			if s.IsPanelShown(&s.Right, "info") || tt.HasText("Info body") || !tt.HasText("Sidebar body") {
				t.Fatal("ToggleSidebar did not swap drawers")
			}
			s.ToggleDock(&s.Right)
			tt.Frame()
			if !s.IsPanelShown(&s.Right, "info") || tt.HasText("Sidebar body") || s.SidebarOpen {
				t.Fatal("ToggleDock did not open right drawer")
			}
			s.TogglePanel(&s.Right, "info")
			tt.Frame()
			if s.IsPanelShown(&s.Right, "info") || tt.HasText("Info body") {
				t.Fatal("TogglePanel did not close drawer")
			}
			// 底部 Dock 在窄窗口里仍然按 Dock 显示。
			s.ShowPanel(&s.Bottom, "terminal")
			tt.Frame()
			if !s.Bottom.Open || !s.IsPanelShown(&s.Bottom, "terminal") || !tt.HasText("Terminal body") {
				t.Fatalf("bottom: %+v", s.Bottom)
			}
		}},
		{"wide-methods-drive-docks", 1200, WorkspaceState{}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			s.ShowPanel(&s.Right, "info")
			s.ToggleSidebar()
			tt.Frame()
			if !s.Right.Open || !s.SidebarOpen || !s.IsPanelShown(&s.Right, "info") || !tt.HasText("Info body") {
				t.Fatalf("state=%+v", s)
			}
			s.ToggleDock(&s.Right)
			tt.Frame()
			if s.Right.Open || s.IsPanelShown(&s.Right, "info") {
				t.Fatal("ToggleDock did not close dock")
			}
		}},
		{"wide-sidebar-stays-in-layout", 1200, WorkspaceState{SidebarOpen: true}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			body, _ := tt.Find("Sidebar body")
			center, _ := tt.Find("Center body")
			if center.X <= body.X+100 {
				t.Fatalf("sidebar=%v center=%v", body, center)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := test.state
			tt := ui.NewTester(workspaceFixture(&state), test.width, 760)
			test.run(t, tt, &state)
		})
	}
}

// TestWorkspaceTabStrip 验证 Dock 标题栏的标签条在标签放不下时横向滚动：滚轮移动标签条，新选中的标签被滚进可见区。
func TestWorkspaceTabStrip(t *testing.T) {
	// 1. 窄窗口里放二十个标签，选中项和下 Dock 状态由测试持有。
	const width = 600
	tests := []struct {
		name string
		run  func(t *testing.T, tt *ui.Tester, selected *int)
	}{
		{"wheel-moves-last-tab-into-view", func(t *testing.T, tt *ui.Tester, selected *int) {
			if last, _ := tt.Find("Tab 19"); last.X < width {
				t.Fatalf("last tab already visible: %v", last)
			}
			for range 80 {
				tt.Wheel(100, 510, 0, 120)
				tt.Advance(100 * time.Millisecond)
			}
			if last, _ := tt.Find("Tab 19"); last.X >= width {
				t.Fatalf("wheel did not scroll the strip: %v", last)
			}
			if first, _ := tt.Find("Tab 0"); first.X+first.W > 0 {
				t.Fatalf("first tab did not scroll away: %v", first)
			}
			// 反向滚动回到起点。
			for range 80 {
				tt.Wheel(100, 510, 0, -120)
				tt.Advance(100 * time.Millisecond)
			}
			if first, _ := tt.Find("Tab 0"); first.X < 0 {
				t.Fatalf("strip did not scroll back: %v", first)
			}
		}},
		{"selecting-last-tab-reveals-it", func(t *testing.T, tt *ui.Tester, selected *int) {
			*selected = 19
			tt.Frame()
			tt.Frame()
			if last, _ := tt.Find("Tab 19"); last.X >= width || last.X < 0 {
				t.Fatalf("selected tab not revealed: %v", last)
			}
			*selected = 0
			tt.Frame()
			tt.Frame()
			if first, _ := tt.Find("Tab 0"); first.X < 0 {
				t.Fatalf("first tab not revealed again: %v", first)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selected := 0
			state := WorkspaceState{Bottom: DockState{Open: true, ActivePanel: "terminal"}}
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				Workspace(c, &state, WorkspaceOpt{
					Center: func() { ui.Text(c, "Center body") },
					BottomPanels: []Panel{{ID: "terminal", Title: "Terminal", Icon: IconTerminal, Content: func() { ui.Text(c, "Terminal body") }, Header: func() ([]ui.Element, int) {
						var tabs []ui.Element
						for i := range 20 {
							tab, _, _ := Tab(c.Key(fmt.Sprint("tab-", i)), TabOpt{Title: fmt.Sprint("Tab ", i), Selected: i == selected, CloseLabel: "Close tab"})
							tabs = append(tabs, tab)
						}
						return tabs, selected
					}}},
				})
			}, width, 760)
			test.run(t, tt, &selected)
		})
	}
}

// TestWorkspaceDockCloseIcon 验证 Dock 关闭按钮的图标跟随所在边：下 Dock 用向下收起、右 Dock 用向右收起，Panel.CloseIcon 可覆盖。
func TestWorkspaceDockCloseIcon(t *testing.T) {
	// 1. 每项只打开一个 Dock，把“关闭”按钮的像素与三种候选图标的独立按钮比对，最接近的就是实际图标。
	candidates := map[string]*ui.SVG{"bottom-close": IconPanelBottomClose, "right-close": IconPanelRightClose, "x": IconX}
	tests := []struct {
		name  string
		state WorkspaceState
		close *ui.SVG
		want  string
	}{
		{"bottom-dock-collapses-down", WorkspaceState{Bottom: DockState{Open: true, ActivePanel: "terminal"}}, nil, "bottom-close"},
		{"right-dock-collapses-right", WorkspaceState{Right: DockState{Open: true, ActivePanel: "outline"}}, nil, "right-close"},
		{"panel-override-wins", WorkspaceState{Right: DockState{Open: true, ActivePanel: "outline"}}, IconX, "x"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := test.state
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				Workspace(c, &state, WorkspaceOpt{
					Center:       func() {},
					RightPanels:  []Panel{{ID: "outline", Title: "Outline", Icon: IconFiles, CloseIcon: test.close, Content: func() {}}},
					BottomPanels: []Panel{{ID: "terminal", Title: "Terminal", Icon: IconTerminal, CloseIcon: test.close, Content: func() {}}},
				})
			}, 1200, 760)
			tt.Frame()
			button, ok := tt.Find("Close")
			if !ok {
				t.Fatalf("no close button: %v", tt.Texts())
			}
			got := cropImage(tt.Image(), button)
			best, bestDiff := "", -1
			for name, icon := range candidates {
				ref := ui.NewTester(func(c *ui.Context) {
					ApplyTheme(c, OneLight())
					// 参照按钮放在与实际按钮相同的小数偏移处，抗锯齿结果才可逐像素比较。
					ui.Column(c).Fill().Padding(button.Y-float32(int(button.Y)), 0, 0, button.X-float32(int(button.X))).Background(OneLight().Colors.Panel).Children(func() { IconButtonWith(c, icon, "Close", IconButtonOpt{Size: IconButtonTabAction}) })
				}, 200, 100)
				ref.Frame()
				refButton, _ := ref.Find("Close")
				if diff := imageDiff(got, cropImage(ref.Image(), refButton)); bestDiff < 0 || diff < bestDiff {
					best, bestDiff = name, diff
				}
			}
			if best != test.want {
				t.Fatalf("close icon = %s want %s", best, test.want)
			}
		})
	}
}

// cropImage 返回 img 中 r 范围的像素，坐标取整。
func cropImage(img *image.RGBA, r ui.Rect) *image.RGBA {
	return img.SubImage(image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))).(*image.RGBA)
}

// imageDiff 返回两张同尺寸图片逐像素通道差的总和。
func imageDiff(a, b *image.RGBA) int {
	total := 0
	for y := range a.Bounds().Dy() {
		for x := range a.Bounds().Dx() {
			pa := a.RGBAAt(a.Bounds().Min.X+x, a.Bounds().Min.Y+y)
			pb := b.RGBAAt(b.Bounds().Min.X+x, b.Bounds().Min.Y+y)
			total += abs(int(pa.R)-int(pb.R)) + abs(int(pa.G)-int(pb.G)) + abs(int(pa.B)-int(pb.B))
		}
	}
	return total
}

// TestWorkspaceDividerJunctions 检查分隔线在 1× 和 2× 都只占 1pt，并接到另一条线。
func TestWorkspaceDividerJunctions(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 2} {
		t.Run(fmt.Sprintf("%gx", scale), func(t *testing.T) {
			opt := WorkspaceState{SidebarOpen: true, SidebarWidth: 240, Right: DockState{Open: true, Size: 360}, Bottom: DockState{Open: true, Size: 240}}
			tt := ui.NewTester(workspaceFixture(&opt), 1200, 760)
			tt.SetScale(scale)
			tt.Frame()
			tt.Frame()
			img := tt.Image()
			border := img.RGBAAt(0, int(36*scale))
			if border == img.RGBAAt(0, int(36*scale)-1) {
				t.Fatal("标题栏分隔线向上越界")
			}
			for _, line := range []struct {
				name     string
				x, y     int
				vertical bool
			}{
				{"左分隔线接标题栏", int(240 * scale), int(37 * scale), true},
				{"右分隔线接底部 Dock", int(840 * scale), int((760-28-241)*scale) - 1, true},
				{"底部 Dock 接侧栏", int(241 * scale), int((760-28-240)*scale) - 1, false},
				{"侧栏接状态栏", int(240 * scale), int((760-29)*scale) - 1, true},
			} {
				if img.RGBAAt(line.x, line.y) != border {
					t.Errorf("%s：连接点没有线", line.name)
				}
				if line.vertical && img.RGBAAt(line.x+int(scale), line.y) == border || !line.vertical && img.RGBAAt(line.x, line.y-int(scale)) == border {
					t.Errorf("%s：线超过 1pt", line.name)
				}
			}
		})
	}
}

// TestWorkspaceIslands 检查岛式画布的像素、分割槽拖动和窄窗抽屉。
func TestWorkspaceIslands(t *testing.T) {
	for _, test := range []struct {
		name  string
		width int
		dark  bool
	}{
		{"wide-light", 1200, false},
		{"wide-dark", 1200, true},
		{"narrow", 899, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			// 1. 绘制无卡片外框的侧栏与两张浮卡。
			theme, ok := BuildTheme("floating", "neutral", test.dark)
			if !ok {
				t.Fatal("missing floating neutral theme")
			}
			state := WorkspaceState{SidebarOpen: true, Right: DockState{Open: true, ActivePanel: "right"}}
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				Workspace(c, &state, WorkspaceOpt{
					TitleBar: func() { ui.Text(c, "Title") },
					Sidebar:  func() { ui.Text(c, "Sidebar body") },
					Center: func() {
						ui.Column(c).Fill().Background(theme.Colors.Editor).Children(func() { ui.Text(c, "Canvas body") })
					},
					RightPanels: []Panel{{ID: "right", Title: "Right", Content: func() { ui.Text(c, "Right body") }}},
					StatusLeft:  func() { ui.Text(c, "Bottom status") },
				})
			}, test.width, 760)
			tt.Frame()
			img := tt.Image()
			pixel := func(x, y float32, color ui.Color) {
				t.Helper()
				if !pixelNear(tt, x, y, color, 1) {
					t.Errorf("pixel (%g, %g) = %v, want %v", x, y, tt.Image().RGBAAt(int(x), int(y)), color)
				}
			}
			if tt.HasText("Bottom status") || tt.HasText("Toggle sidebar") {
				t.Fatal("minimal chrome drew a bottom status bar")
			}
			pixel(0, 350, theme.Colors.Background)
			pixel(float32(test.width-1), 350, theme.Colors.Background)
			pixel(350, 40, theme.Colors.Background)
			pixel(350, 751, theme.Colors.BorderVariant.Over(theme.Colors.Editor))
			shadow := func(x, y int) {
				t.Helper()
				got := img.RGBAAt(x, y)
				if delta := int(theme.Colors.Background.R) - int(got.R); delta < 1 || delta > 30 {
					t.Errorf("pixel (%d, %d) = %v, want subtle shadow over %v", x, y, got, theme.Colors.Background)
				}
			}
			shadow(350, 752)
			pixel(350, 759, theme.Colors.Background)

			// 2. 窄窗抽屉盖住主岛，不改写宽窗保存的开关。
			if state.IsNarrow() {
				pixel(8, 44, theme.Colors.Background)
				pixel(8, 340, theme.Colors.BorderVariant.Over(theme.Colors.Editor))
				if tt.HasText("Sidebar body") || tt.HasText("Right body") {
					t.Fatal("drawers were initially open")
				}
				canvas, _ := tt.Find("Canvas body")
				state.ToggleSidebar()
				tt.Frame()
				if body, ok := tt.Find("Sidebar body"); !ok || body.Y < theme.Metrics.HeaderHeight || body.X != 12 {
					t.Fatalf("sidebar drawer is missing or overlaps the title bar: %v", body)
				}
				if body, _ := tt.Find("Canvas body"); body != canvas {
					t.Fatalf("opening the drawer moved the editor: %v -> %v", canvas, body)
				}
				state.ToggleDock(&state.Right)
				tt.Frame()
				if tt.HasText("Sidebar body") || !tt.HasText("Right body") {
					t.Fatal("right drawer did not replace sidebar drawer")
				}
				tt.Key(0, ui.KeyEscape)
				if tt.HasText("Right body") || !state.Right.Open || !state.SidebarOpen {
					t.Fatal("closing a narrow drawer changed saved panels")
				}
				return
			}

			// 3. 侧栏融入窗底，两张浮卡分别裁切、描边，并把阴影投到间距内。
			if body, ok := tt.Find("Sidebar body"); !ok || body.X != 12 {
				t.Fatalf("sidebar content padding: %v", body)
			}
			for _, x := range []float32{8, 9, 100, 247} {
				pixel(x, 340, theme.Colors.Background)
			}
			shadow(255, 340)
			shadow(831, 340)
			for _, island := range []struct {
				x, width float32
				surface  ui.Color
			}{
				{256, 568, theme.Colors.Editor}, {832, 360, theme.Colors.Panel},
			} {
				pixel(island.x, 44, theme.Colors.Background)
				pixel(island.x, 340, theme.Colors.BorderVariant.Over(island.surface))
				pixel(island.x+2, 340, island.surface)
				pixel(island.x+island.width-1, 340, theme.Colors.BorderVariant.Over(island.surface))
			}
			// 4. 两个 8pt 槽仅在聚焦、悬停或拖动时显示中央的 2×32pt 短柄。
			const centerY = 398
			pixel(252, centerY, theme.Colors.Background)
			pixel(828, centerY, theme.Colors.Background)
			var leftFocused, rightFocused bool
			// 关闭按钮和两个分隔柄都能用 Tab 聚焦。
			for range 3 {
				tt.Key(0, ui.KeyTab)
				leftFocused = leftFocused || pixelNear(tt, 252, centerY, theme.Colors.BorderFocused, 1)
				rightFocused = rightFocused || pixelNear(tt, 828, centerY, theme.Colors.BorderFocused, 1)
			}
			if !leftFocused || !rightFocused {
				t.Fatal("keyboard focus did not reveal both grips")
			}

			for _, slot := range []struct {
				start, drag, sizeDelta float32
				size                   *float32
			}{
				{248, 48, 48, &state.SidebarWidth}, {824, 60, -60, &state.Right.Size},
			} {
				x := slot.start + 4
				tt.Move(slot.start, centerY-60)
				pixel(x-1, centerY, theme.Colors.BorderFocused)
				pixel(x, centerY, theme.Colors.BorderFocused)
				before := tt.Image()
				for _, point := range []image.Point{{int(x) - 2, centerY}, {int(x) + 1, centerY}, {int(x), centerY - 17}, {int(x), centerY + 16}} {
					if got, want := before.RGBAAt(point.X, point.Y), img.RGBAAt(point.X, point.Y); got != want {
						t.Errorf("grip extends past 2×32pt at %v: %v != %v", point, got, want)
					}
				}
				pixel(x, centerY-15, theme.Colors.BorderFocused)
				pixel(x, centerY+14, theme.Colors.BorderFocused)
				oldSize := *slot.size
				tt.Press(slot.start, centerY-60)
				tt.Move(slot.start+slot.drag, 15)
				pixel(x+slot.drag, centerY, theme.Colors.BorderFocused)
				tt.Release(slot.start+slot.drag, 15)
				if wantSize := oldSize + slot.sizeDelta; *slot.size != wantSize {
					t.Fatalf("drag at %g: got pane size %g, want %g", x, *slot.size, wantSize)
				}
			}
		})
	}
}

// TestWorkspaceTabbedDockSurface 验证带标签栏的右 Dock 正文底色。
func TestWorkspaceTabbedDockSurface(t *testing.T) {
	for _, test := range []struct {
		style    string
		floating bool
	}{
		{"floating", true},
		{"workbench", false},
	} {
		t.Run(test.style, func(t *testing.T) {
			// 1. 使用同一份配色打开带自定义标题栏的 Dock。
			theme, ok := BuildTheme(test.style, "neutral", false)
			if !ok {
				t.Fatal("unknown theme")
			}
			state := WorkspaceState{Right: DockState{Open: true}}
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				Workspace(c, &state, WorkspaceOpt{
					Center: func() {},
					RightPanels: []Panel{{ID: "right", Header: func() ([]ui.Element, int) {
						tab, _, _ := Tab(c, TabOpt{Title: "Outline", Selected: true})
						return []ui.Element{tab}, 0
					}}},
				})
			}, 1200, 760)
			tt.Frame()
			// 2. 浮卡沿用 Panel 底色，贴边布局仍延续选中标签的底色。
			want := theme.Colors.TabActive
			if test.floating {
				want = theme.Colors.Panel
			}
			if !tt.HasText("Outline") || !pixelNear(tt, 1000, 400, want, 1) {
				t.Fatalf("tabbed right Dock body = %v; want %v", tt.Image().RGBAAt(1000, 400), want)
			}
		})
	}
}

// TestWorkspaceFlushPixels 对照浮动工作台改动前的 One 像素，再验证零值样式仍使用相同布局。
func TestWorkspaceFlushPixels(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		theme  Theme
		pixels string
	}{
		{OneLight(), "98297f59e2dbca4e56055b8736300285bd8acc0ceb75f47ec09d5c064c56ec4f"},
		{OneDark(), "8100ece391aafed85a81e2e04e8656ee4c5d51b71c0ca45954c92beb08b701f1"},
	} {
		t.Run(fmt.Sprintf("dark=%v", test.theme.Dark), func(t *testing.T) {
			// 1. 使用内置字体渲染与历史图像相同的场景。
			theme := test.theme
			theme.Typography.Font = FontSans
			render := func(theme Theme) *image.RGBA {
				state := WorkspaceState{SidebarOpen: true, Right: DockState{Open: true}, Bottom: DockState{Open: true}}
				tt := ui.NewTester(func(c *ui.Context) {
					ApplyTheme(c, theme)
					Workspace(c, &state, WorkspaceOpt{
						TitleBar:     func() { ui.Text(c, "Title") },
						Sidebar:      func() { ui.Text(c, "Sidebar") },
						Center:       func() { ui.Text(c, "Canvas") },
						RightPanels:  []Panel{{ID: "right", Title: "Right"}},
						BottomPanels: []Panel{{ID: "bottom", Title: "Bottom"}},
						StatusRight:  func() { ui.Text(c, "Status") },
					})
				}, 1200, 760)
				tt.Frame()
				return tt.Image()
			}
			explicit := render(theme)
			if got := fmt.Sprintf("%x", sha256.Sum256(explicit.Pix)); got != test.pixels {
				t.Errorf("One workspace pixel checksum = %s; historical checksum = %s", got, test.pixels)
			}
			// 2. 清空样式后再绘制一次，对照显式工作台样式。
			theme.Style.WorkspaceStyle, theme.Style.ChromeStyle, theme.Style.ComposerStyle, theme.Style.MessageStyle = "", "", "", ""
			if diff := imageDiff(explicit, render(theme)); diff != 0 {
				t.Fatalf("explicit workbench differs from the zero-value workspace: pixel delta %d", diff)
			}
		})
	}
}
