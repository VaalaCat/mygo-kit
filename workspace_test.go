package kit

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	mygostyle "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// workspaceFixture 返回带侧栏、两个右面板和一个下面板的工作台；state 由测试持有。
func workspaceFixture(state *WorkspaceState) func() {
	return func() {
		ApplyTheme(OneLight())
		Workspace(state, WorkspaceOpt{
			TitleBar: func() { ui.Text("Title") },
			Sidebar:  func() { ui.Text("Sidebar body") },
			Center:   func() { ui.Text("Center body") },
			RightPanels: []Panel{
				{ID: "outline", Title: "Outline", Icon: IconFiles, Content: func() { ui.Text("Outline body") }},
				{ID: "info", Title: "Info", Icon: IconInfo, Content: func() { ui.Text("Info body") }},
			},
			BottomPanels: []Panel{{ID: "terminal", Title: "Terminal", Icon: IconTerminal, Content: func() { ui.Text("Terminal body") }}},
		})
	}
}

// TestWorkspace 验证状态栏按钮开关 Dock、切换面板，以及窄窗口把侧栏改为抽屉。
func TestWorkspace(t *testing.T) {
	ui.TakeTurn(t)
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
			click := func(r ui.Rect) { tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}) }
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
			tt.Press(ui.Point{X: 1200 - 360, Y: 300}, 0)
			tt.MoveTo(ui.Point{X: 1200 - 300, Y: 300})
			tt.Release(ui.Point{X: 1200 - 300, Y: 300})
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
			tt.Advance(time.Second)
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
			tt.ClickAt(ui.Point{X: 600, Y: 10})
			if !tt.HasText("Sidebar body") {
				t.Fatal("click on the title bar closed the drawer")
			}
			tt.ClickAt(ui.Point{X: 600, Y: 300})
			tt.Advance(time.Second)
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
			tt.Advance(time.Second)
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
			tt.Advance(time.Second)
			if s.IsPanelShown(&s.Right, "info") || tt.HasText("Info body") || !tt.HasText("Sidebar body") {
				t.Fatal("ToggleSidebar did not swap drawers")
			}
			s.ToggleDock(&s.Right)
			tt.Frame()
			tt.Advance(time.Second)
			if !s.IsPanelShown(&s.Right, "info") || tt.HasText("Sidebar body") || s.SidebarOpen {
				t.Fatal("ToggleDock did not open right drawer")
			}
			s.TogglePanel(&s.Right, "info")
			tt.Frame()
			tt.Advance(time.Second)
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
		{"resize-restores-saved-docks", 1200, WorkspaceState{SidebarOpen: true, Right: DockState{Open: true, ActivePanel: "info"}, Bottom: DockState{Open: true}}, func(t *testing.T, tt *ui.Tester, s *WorkspaceState) {
			// 1. 缩窄时暂时隐藏侧栏和右 Dock，底部 Dock 继续显示。
			tt.Resize(700, 760)
			tt.Frame()
			if !s.IsNarrow() || tt.HasText("Sidebar body") || tt.HasText("Info body") || !tt.HasText("Terminal body") {
				t.Fatalf("窄窗面板：%v", tt.Texts())
			}
			s.ShowSidebar()
			tt.Frame()
			// 2. 再次变宽后按原尺寸恢复，重新缩窄时上次的临时抽屉已关闭。
			tt.Resize(1400, 820)
			tt.Frame()
			tt.Frame()
			right, ok := tt.Find("Info body")
			if s.IsNarrow() || !tt.HasText("Sidebar body") || !ok || right.X != 1040 || s.Right.Size != 360 || s.Bottom.Size != 240 {
				t.Fatalf("宽窗面板：%v，布局：%+v", right, s)
			}
			tt.Resize(700, 760)
			tt.Frame()
			if tt.HasText("Sidebar body") {
				t.Fatal("临时抽屉未关闭")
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
			tt := ui.NewTester(workspaceFixture(&state), float32(test.width), 760)
			tt.Frame()
			test.run(t, tt, &state)
		})
	}
}

// TestWorkspaceTabStrip 验证 Dock 标题栏的标签条在标签放不下时横向滚动：滚轮移动标签条，新选中的标签被滚进可见区。
func TestWorkspaceTabStrip(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 窄窗口里放二十个标签，选中项和下 Dock 状态由测试持有。
	const width = 600
	tests := []struct {
		name string
		run  func(t *testing.T, tt *ui.Tester, selected *ui.Signal[int])
	}{
		{"wheel-moves-last-tab-into-view", func(t *testing.T, tt *ui.Tester, selected *ui.Signal[int]) {
			if last, _ := tt.Find("Tab 19"); last.X < width {
				t.Fatalf("last tab already visible: %v", last)
			}
			for range 80 {
				tt.Wheel(ui.Point{X: 100, Y: 510}, 0, 120, false, 0)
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
				tt.Wheel(ui.Point{X: 100, Y: 510}, 0, -120, false, 0)
				tt.Advance(100 * time.Millisecond)
			}
			if first, _ := tt.Find("Tab 0"); first.X < 0 {
				t.Fatalf("strip did not scroll back: %v", first)
			}
		}},
		{"selecting-last-tab-reveals-it", func(t *testing.T, tt *ui.Tester, selected *ui.Signal[int]) {
			selected.Set(19)
			tt.Frame()
			tt.Frame()
			if last, _ := tt.Find("Tab 19"); last.X >= width || last.X < 0 {
				t.Fatalf("selected tab not revealed: %v", last)
			}
			selected.Set(0)
			tt.Frame()
			tt.Frame()
			if first, _ := tt.Find("Tab 0"); first.X < 0 {
				t.Fatalf("first tab not revealed again: %v", first)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			state := WorkspaceState{Bottom: DockState{Open: true, ActivePanel: "terminal"}}
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Workspace(&state, WorkspaceOpt{
					Center: func() { ui.Text("Center body") },
					BottomPanels: []Panel{{ID: "terminal", Title: "Terminal", Icon: IconTerminal, Content: func() { ui.Text("Terminal body") }, Header: func() ([]ui.Element, int) {
						var tabs []ui.Element
						for i := range 20 {
							tab := Tab(TabOpt{Title: fmt.Sprint("Tab ", i), Selected: i == selected.Get(), CloseLabel: "Close tab"})
							tabs = append(tabs, tab)
						}
						return tabs, selected.Get()
					}}},
				})
			}, width, 760)
			test.run(t, tt, selected)
		})
	}
}

// TestWorkspaceDockCloseIcon 验证 Dock 关闭按钮的图标跟随所在边：下 Dock 用向下收起、右 Dock 用向右收起，Panel.CloseIcon 可覆盖。
func TestWorkspaceDockCloseIcon(t *testing.T) {
	ui.TakeTurn(t)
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
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Workspace(&state, WorkspaceOpt{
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
				ref := ui.NewTester(func() {
					ApplyTheme(OneLight())
					// 参照按钮放在与实际按钮相同的小数偏移处，抗锯齿结果才可逐像素比较。
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Padding(button.Y-float32(int(button.Y)), 0, 0, button.X-float32(int(button.X))), mygostyle.Background(OneLight().Colors.Panel)).Children(func() { IconButtonWith(icon, "Close", IconButtonOpt{Size: IconButtonToolbar}) })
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
	ui.TakeTurn(t)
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
				if got := img.RGBAAt(line.x, line.y); got != border && got != (color.RGBA{R: 229, G: 229, B: 229, A: 255}) {
					t.Errorf("%s：连接点没有线 got=%v border=%v", line.name, got, border)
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
	ui.TakeTurn(t)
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
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{
					TitleBar: func() { ui.Text("Title") },
					Sidebar:  func() { ui.Text("Sidebar body") },
					Center: func() {
						ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(theme.Colors.Canvas)).Children(func() { ui.Text("Canvas body") })
					},
					RightPanels: []Panel{{ID: "right", Title: "Right", Content: func() { ui.Text("Right body") }}},
					StatusLeft:  func() { ui.Text("Bottom status") },
				})
			}, float32(test.width), 760)
			tt.Frame()
			img := tt.Image()
			pixel := func(x, y float32, color mygostyle.Color) {
				t.Helper()
				if !pixelNear(tt, x, y, color, 1) {
					t.Errorf("pixel (%g, %g) = %v, want %v", x, y, tt.Image().RGBAAt(int(x), int(y)), color)
				}
			}
			if tt.HasText("Bottom status") || tt.HasText("Toggle sidebar") {
				t.Fatal("minimal chrome drew a bottom status bar")
			}
			pixel(0, 350, theme.Colors.Window)
			pixel(float32(test.width-1), 350, theme.Colors.Window)
			pixel(350, 40, theme.Colors.Window)
			pixel(350, 751, theme.Colors.BorderVariant.Over(theme.Colors.Canvas))
			shadow := func(x, y int) {
				t.Helper()
				got := img.RGBAAt(x, y)
				if delta := int(theme.Colors.Window.R) - int(got.R); delta < 1 || delta > 30 {
					t.Errorf("pixel (%d, %d) = %v, want subtle shadow over %v", x, y, got, theme.Colors.Window)
				}
			}
			shadow(350, 752)
			pixel(350, 759, theme.Colors.Window)

			// 2. 窄窗抽屉盖住主岛，不改写宽窗保存的开关。
			if state.IsNarrow() {
				pixel(8, 44, theme.Colors.Window)
				pixel(8, 340, theme.Colors.BorderVariant.Over(theme.Colors.Canvas))
				if tt.HasText("Sidebar body") || tt.HasText("Right body") {
					t.Fatal("drawers were initially open")
				}
				canvas, _ := tt.Find("Canvas body")
				state.ToggleSidebar()
				tt.Frame()
				tt.Advance(time.Second)
				if body, ok := tt.Find("Sidebar body"); !ok || body.Y < theme.Metrics.HeaderHeight || body.X != 12 {
					t.Fatalf("sidebar drawer is missing or overlaps the title bar: %v", body)
				}
				if body, _ := tt.Find("Canvas body"); body != canvas {
					t.Fatalf("opening the drawer moved the editor: %v -> %v", canvas, body)
				}
				state.ToggleDock(&state.Right)
				tt.Frame()
				tt.Advance(time.Second)
				if tt.HasText("Sidebar body") || !tt.HasText("Right body") {
					t.Fatal("right drawer did not replace sidebar drawer")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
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
				pixel(x, 340, theme.Colors.Window)
			}
			shadow(255, 340)
			shadow(831, 340)
			for _, island := range []struct {
				x, width float32
				surface  mygostyle.Color
			}{
				{256, 568, theme.Colors.Canvas}, {832, 360, theme.Colors.Panel},
			} {
				pixel(island.x, 44, theme.Colors.Window)
				pixel(island.x, 340, theme.Colors.BorderVariant.Over(island.surface))
				pixel(island.x+2, 340, island.surface)
				pixel(island.x+island.width-1, 340, theme.Colors.BorderVariant.Over(island.surface))
			}
			// 4. 两个 8pt 槽仅在聚焦、悬停或拖动时显示中央的 2×32pt 短柄。
			const centerY = 398
			pixel(252, centerY, theme.Colors.Window)
			pixel(828, centerY, theme.Colors.Window)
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
				tt.MoveTo(ui.Point{X: slot.start, Y: centerY - 60})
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
				tt.Press(ui.Point{X: slot.start, Y: centerY - 60}, 0)
				tt.MoveTo(ui.Point{X: slot.start + slot.drag, Y: 15})
				pixel(x+slot.drag, centerY, theme.Colors.BorderFocused)
				tt.Release(ui.Point{X: slot.start + slot.drag, Y: 15})
				if wantSize := oldSize + slot.sizeDelta; *slot.size != wantSize {
					t.Fatalf("drag at %g: got pane size %g, want %g", x, *slot.size, wantSize)
				}
			}
		})
	}
}

// TestWorkspaceTabbedDockSurface 验证带标签栏的右 Dock 正文底色。
func TestWorkspaceTabbedDockSurface(t *testing.T) {
	ui.TakeTurn(t)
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
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{
					Center: func() {},
					RightPanels: []Panel{{ID: "right", Header: func() ([]ui.Element, int) {
						tab := Tab(TabOpt{Title: "Outline", Selected: true})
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

// TestWorkspaceDockFirstFrame 验证首帧布局直接为中心区分配剩余宽高。
func TestWorkspaceDockFirstFrame(t *testing.T) {
	for _, tc := range []struct {
		name            string
		sidebar, bottom bool
		width, height   float32
	}{{"right", false, false, 920, 791}, {"sidebar and right", true, false, 680, 791}, {"all docks", true, true, 680, 551}} {
		t.Run(tc.name, func(t *testing.T) {
			state := WorkspaceState{SidebarOpen: tc.sidebar, Right: DockState{Open: true, ActivePanel: "info"}, Bottom: DockState{Open: tc.bottom, ActivePanel: "output"}}
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Workspace(&state, WorkspaceOpt{Sidebar: func() { ui.Text("Sidebar") }, Center: func() {
					ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Label("Center")
				}, RightPanels: []Panel{{ID: "info", Title: "Info", Content: func() { ui.Text("Info body") }}}, BottomPanels: []Panel{{ID: "output", Title: "Output", Content: func() { ui.Text("Output body") }}}})
			}, 1280, 820)
			defer tt.Close()
			if r, ok := tt.Find("Center"); !ok || r.W != tc.width || r.H != tc.height {
				t.Fatalf("first frame center=%v want %.0fx%.0f", r, tc.width, tc.height)
			}
		})
	}
}

// TestWorkspaceCenterFrame 验证切换标签组时，工作台只切换外框，不重新挂载正文。
func TestWorkspaceCenterFrame(t *testing.T) {
	theme, _ := BuildTheme("floating", "neutral", false)
	tabbed := ui.NewSignal(true)
	var center ui.Element
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		Workspace(&WorkspaceState{}, WorkspaceOpt{TabbedCenter: tabbed.Get, Center: func() {
			center = ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(theme.Colors.Canvas))
		}})
	}, 1200, 760)
	defer tt.Close()
	original := center
	bounds := center.Bounds()
	for _, group := range []bool{true, false, true} {
		tabbed.Set(group)
		tt.Frame()
		if center != original || center.Bounds() != bounds {
			t.Fatalf("center changed: %v -> %v", bounds, center.Bounds())
		}
		corner, edge := theme.Colors.Canvas, theme.Colors.Canvas
		if !group {
			corner = theme.Colors.Window
			edge = theme.Colors.BorderVariant.Over(theme.Colors.Canvas)
		}
		if !pixelNear(tt, bounds.X, bounds.Y, corner, 1) || !pixelNear(tt, bounds.X+100, bounds.Y, edge, 1) {
			t.Fatalf("tabbed=%v corner=%v edge=%v", group, tt.Image().RGBAAt(int(bounds.X), int(bounds.Y)), tt.Image().RGBAAt(int(bounds.X+100), int(bounds.Y)))
		}
	}
}

// TestWorkspaceCustomDockFrame 验证文件标题、后缀和操作按钮共用右侧 Dock 的浮卡外框。
func TestWorkspaceCustomDockFrame(t *testing.T) {
	theme, _ := BuildTheme("floating", "neutral", false)
	state := WorkspaceState{Right: DockState{Open: true, ActivePanel: "files"}}
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		Workspace(&state, WorkspaceOpt{RightPanels: []Panel{{ID: "files", Header: func() ([]ui.Element, int) { TextWithMutedSuffix("Files", " local"); return nil, 0 }, Actions: func() { IconButtonWith(IconRefresh, "Refresh", IconButtonOpt{Size: IconButtonToolbar}) }, Content: func() {
			ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(theme.Colors.Panel))
		}}}})
	}, 1200, 760)
	defer tt.Close()
	if _, ok := tt.Find("Refresh"); !ok {
		t.Fatal("missing header action")
	}
	// 下方圆角叠有少量卡片阴影。
	for _, point := range [][2]float32{{832, 8}, {1191, 8}, {832, 751}, {1191, 751}} {
		if !pixelNear(tt, point[0], point[1], theme.Colors.Window, 2) {
			t.Errorf("corner %v: %v", point, tt.Image().RGBAAt(int(point[0]), int(point[1])))
		}
	}
	for _, point := range [][2]float32{{1000, 8}, {1000, 751}, {832, 400}, {1191, 400}} {
		if !pixelNear(tt, point[0], point[1], theme.Colors.BorderVariant.Over(theme.Colors.Panel), 1) {
			t.Errorf("edge %v: %v", point, tt.Image().RGBAAt(int(point[0]), int(point[1])))
		}
	}
	if pixelNear(tt, 1000, 752, theme.Colors.Window, 0) {
		t.Fatal("missing shadow below dock")
	}
}

// TestWorkspaceTouchLayout 验证触控尺寸不改变宽窗三栏和窄窗抽屉的切换条件。
func TestWorkspaceTouchLayout(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height float32
		narrow        bool
	}{{"tablet", 1194, 834, false}, {"phone", 390, 844, true}, {"breakpoint", 900, 820, false}, {"below breakpoint", 899, 820, true}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 同一套触控主题和工作台状态分别挂载在四种窗口尺寸下。
			theme, _ := BuildTheme("floating", "one", false, ThemeOptions{Touch: true})
			state := WorkspaceState{SidebarOpen: true, Right: DockState{Open: true, ActivePanel: "files"}}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{
					Sidebar: func() { Button("Sidebar") }, Center: func() { Button("Center") },
					RightPanels: []Panel{{ID: "files", Title: "Files", Content: func() { Button("Dock") }}},
				})
			}, tc.width, tc.height)
			defer tt.Close()
			center, ok := tt.Find("Center")
			if !ok || center.H != 36 || state.IsNarrow() != tc.narrow {
				t.Fatalf("center=%v narrow=%v", center, state.IsNarrow())
			}
			left, hasLeft := tt.Find("Sidebar")
			right, hasRight := tt.Find("Dock")
			if !tc.narrow {
				if !hasLeft || !hasRight || left.H != 36 || right.H != 36 || left.X >= center.X || center.X >= right.X {
					t.Fatalf("columns=%v %v %v", left, center, right)
				}
				return
			}
			// 2. 手机启动时只显示中心区，展开侧栏后仍保留中心区。
			if hasLeft || hasRight {
				t.Fatal("drawers visible before opening")
			}
			state.ToggleSidebar()
			tt.Frame()
			if drawer, ok := tt.Find("Sidebar"); !ok || drawer.H != 36 || !tt.HasText("Center") {
				t.Fatalf("drawer=%v content=%v", drawer, tt.Texts())
			}
		})
	}
}

// TestWorkspaceTouchChrome 验证顶栏间距、窄屏抽屉尺寸以及没有底栏时的正文下缘。
func TestWorkspaceTouchChrome(t *testing.T) {
	for _, styleID := range []string{"workbench", "floating", "sharp"} {
		t.Run(styleID, func(t *testing.T) {
			theme, _ := BuildTheme(styleID, "one", false, ThemeOptions{Touch: true})
			state := WorkspaceState{SidebarWidth: 260}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{
					TitleBar: func() { IconButton(IconPlus, "Start"); ui.Spacer(); Button("End") },
					Sidebar: func() {
						ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Label("Drawer")
					},
					Center: func() {
						ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Label("Page")
					},
				})
			}, 390, 844)
			defer tt.Close()
			// 1. 图标热区上下留 6pt，普通按钮上下留 10pt。
			start, _ := tt.Find("Start")
			end, _ := tt.Find("End")
			if start.X != 16 || start.Y != 6 || start.H != 44 || end.X+end.W != 374 || end.Y != 10 || end.H != 36 {
				t.Fatalf("start=%v end=%v", start, end)
			}
			page, _ := tt.Find("Page")
			top, bottom := float32(56), float32(844)
			inset := float32(0)
			if styleID == "floating" {
				top += workspaceIslandGap
				bottom -= workspaceIslandGap
				inset = 2 * theme.Space(3)
			}
			if page.Y != top || page.Y+page.H != bottom {
				t.Fatalf("page=%v want bottom=%v", page, bottom)
			}
			// 2. 展开后旋转窗口，抽屉宽度随可用空间变化，不覆盖宽屏侧栏偏好。
			state.ToggleSidebar()
			tt.Frame()
			tt.Advance(time.Second)
			for _, width := range []float32{390, 600, 350} {
				tt.Resize(width, 844)
				drawer, ok := tt.Find("Drawer")
				want := min(width*.84, 340)
				if !ok || drawer.W+inset < want-.5 || drawer.W+inset > want+.5 || drawer.Y != 0 || state.SidebarWidth != 260 {
					t.Fatalf("window=%v drawer=%v want=%v", width, drawer, want)
				}
			}
			// 3. 遮罩覆盖顶栏，抽屉内容独立避让状态栏、Home 条和软键盘。
			if !pixelNear(tt, 100, 1, theme.Colors.Panel, 1) || pixelNear(tt, 345, 1, theme.Colors.Canvas, 5) {
				t.Fatal("drawer or overlay does not cover the title bar")
			}

			tt.Resize(390, 844)
			for _, safe := range []struct{ top, bottom float32 }{{53, 34}, {53, 300}, {0, 0}} {
				tt.SetInsets(safe.top, 0, safe.bottom, 0)
				drawer, ok := tt.Find("Drawer")
				if !ok || drawer.Y != safe.top || drawer.Y+drawer.H != 844-safe.bottom {
					t.Fatalf("insets=%v drawer=%v", safe, drawer)
				}
			}

		})
	}
}

// TestTouchSplitView 验证宽屏触控侧栏通顶，主标题栏只占右侧。
func TestTouchSplitView(t *testing.T) {
	for _, styleID := range []string{"workbench", "floating", "sharp"} {
		t.Run(styleID, func(t *testing.T) {
			theme, _ := BuildTheme(styleID, "one", false, ThemeOptions{Touch: true})
			state := WorkspaceState{SidebarOpen: true, SidebarWidth: 260}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{
					TitleBar: func() { Button("Title") },
					Sidebar: func() {
						ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Label("Sidebar")
					},
					Center: func() {
						ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Label("Content")
					},
				})
			}, 1194, 834)
			defer tt.Close()
			tt.SetInsets(24, 0, 20, 0)
			side, ok := tt.Find("Sidebar")
			bar, _ := tt.Find("Title")
			body, _ := tt.Find("Content")
			if !ok || side.Y != 24 || side.Y+side.H != 814 || side.W != 260 || bar.X < side.X+side.W || bar.Y != 34 || body.Y < 80 || body.W <= 0 {
				t.Fatalf("sidebar=%v title=%v content=%v", side, bar, body)
			}
			tt.Resize(390, 844)
			if title, _ := tt.Find("Title"); title.X != 16 || title.Y != 34 {
				t.Fatalf("phone title=%v", title)
			}
		})
	}
}

// TestTouchRightDrawer 验证右侧工具抽屉及遮罩通顶，内容避让系统栏。
func TestTouchRightDrawer(t *testing.T) {
	theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
	state := WorkspaceState{Right: DockState{Size: 280, ActivePanel: "tools"}}
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		Workspace(&state, WorkspaceOpt{TitleBar: func() { Button("Main") }, Center: func() {}, RightPanels: []Panel{{ID: "tools", Title: "Tools", Content: func() {
			ui.Box().Label("Panel").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
		}}}})
	}, 390, 844)
	defer tt.Close()
	tt.SetInsets(53, 0, 34, 0)
	before := tt.Image().RGBAAt(10, 0)
	state.ShowPanel(&state.Right, "tools")
	tt.Frame()
	tt.Advance(time.Second)
	r, ok := tt.Find("Panel")
	if !ok || r.Y != 53+theme.Metrics.HeaderHeight || r.Y+r.H != 810 || tt.Image().RGBAAt(10, 0) == before || !pixelNear(tt, 300, 0, theme.Colors.Panel, 1) {
		t.Fatalf("drawer=%v top=%v", r, tt.Image().RGBAAt(300, 0))
	}
}

// TestTouchDockActions 验证手机和宽屏右面板都能切换标题、刷新并关闭。
func TestTouchDockActions(t *testing.T) {
	for _, width := range []float32{390, 1194} {
		state := WorkspaceState{Right: DockState{Open: true, ActivePanel: "tools", Size: 300}}
		picks, refresh := 0, 0
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			Workspace(&state, WorkspaceOpt{Center: func() {}, RightPanels: []Panel{{ID: "tools", Title: "Agent", OnTitleClick: func() { picks++ }, Actions: func() { IconButton(IconRefresh, "Refresh").OnClick(func() { refresh++ }) }, Content: func() { ui.Text("Details") }}}})
		}, width, 834)
		if width < 900 {
			state.ShowPanel(&state.Right, "tools")
			tt.Frame()
			tt.Advance(time.Second)
		}
		tt.Click("Agent")
		tt.Click("Refresh")
		tt.Click("Close")
		tt.Advance(time.Second)
		if refresh != 1 || picks != 1 || tt.HasText("Details") {
			t.Errorf("width=%v picks=%d refresh=%d texts=%v", width, picks, refresh, tt.Texts())
		}
		tt.Close()
	}
}

// TestWorkspaceSafeSurfaces 验证表单和分栏上缘、下缘的安全区随页面切换。
func TestWorkspaceSafeSurfaces(t *testing.T) {
	grouped := ui.NewSignal(true)
	theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
	state := WorkspaceState{SidebarOpen: true, SidebarWidth: 260}
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		Workspace(&state, WorkspaceOpt{Grouped: grouped.Get, TitleBar: func() { NavBar(NavBarOpt{Title: "Title"}) }, Sidebar: func() {}, Center: func() {}})
	}, 1194, 834)
	defer tt.Close()
	tt.SetInsets(40, 0, 24, 0)
	for _, page := range []bool{true, false} {
		grouped.Set(page)
		tt.Frame()
		ink := theme.Colors.Canvas
		if page {
			ink = theme.Colors.Grouped
		}
		for _, y := range []float32{5, 60, 830} {
			if !pixelNear(tt, 600, y, ink, 1) {
				t.Errorf("grouped=%v y=%v pixel=%v want=%v", page, y, tt.Image().RGBAAt(600, int(y)), ink)
			}
		}
		for _, y := range []float32{0, 39, 40, 809, 810, 833} {
			bg := ink

			if !pixelNear(tt, 60, y, theme.Colors.Panel, 1) || !pixelNear(tt, 260, y, theme.Colors.Border.Over(bg), 1) {
				t.Errorf("y=%v panel=%v divider=%v want=%v", y, tt.Image().RGBAAt(60, int(y)), tt.Image().RGBAAt(260, int(y)), theme.Colors.Border)
			}
		}
	}
}

// TestWorkspaceNavigationSlots 验证标题点击、导航入口与侧栏头尾独立存在。
func TestWorkspaceNavigationSlots(t *testing.T) {
	state := WorkspaceState{SidebarOpen: true}
	nav, title := 0, 0
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		Workspace(&state, WorkspaceOpt{Title: "Workspace", OnNavigate: func() { nav++ }, OnTitleClick: func() { title++ }, TitleBar: func() { ui.Text("Desktop") }, SidebarHeader: func() { ui.Text("Header") }, SidebarFooter: func() { ui.Text("Footer") }, Sidebar: func() { ui.Text("Sidebar") }, Center: func() { ui.Text("Main") }})
	}, 1194, 834)
	defer tt.Close()
	tt.Click("Workspace")
	tt.ClickAt(ui.Point{X: 280, Y: 28})
	header, _ := tt.Find("Header")
	footer, _ := tt.Find("Footer")
	if title != 1 || nav != 1 || tt.HasText("Desktop") || footer.Y < 780 || header.Y > 40 {
		t.Fatalf("nav=%d title=%d header=%v footer=%v %v", nav, title, header, footer, tt.Texts())
	}
}

// TestWorkspaceDockSafeArea 验证每个贴底列只避让一次手势区或键盘，非贴底列不额外缩短。
func TestWorkspaceDockSafeArea(t *testing.T) {
	for _, tc := range []struct {
		name          string
		w, h, inset   float32
		right, bottom bool
	}{{"ipad-right", 1194, 834, 24, true, false}, {"ipad-bottom", 1194, 834, 24, true, true}, {"ipad-keyboard", 1194, 834, 320, true, false}, {"ipad-bottom-keyboard", 1194, 834, 320, true, true}, {"phone", 390, 844, 34, false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			state := WorkspaceState{SidebarOpen: true, SidebarWidth: 240, Right: DockState{Open: tc.right, ActivePanel: "right", Size: 320}, Bottom: DockState{Open: tc.bottom, ActivePanel: "bottom", Size: 240}}
			columns := map[string]ui.Element{}
			column := func(name string) func() {
				return func() {
					ui.ScrollView().Style(mygostyle.Grow(1), mygostyle.MinHeight(0)).Label(name + " scroll").Children(func() {
						ui.Box().Style(mygostyle.Height(1500), mygostyle.NoShrink(true))
						columns[name] = ui.Box().Style(mygostyle.Height(32), mygostyle.NoShrink(true))
					})
					ui.Box().Style(mygostyle.Height(44), mygostyle.NoShrink(true)).Label(name + " fixed")
				}
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{Title: "Workspace", Sidebar: column("left"), Center: column("center"), RightPanels: []Panel{{ID: "right", Title: "Right", Content: column("right")}}, BottomPanels: []Panel{{ID: "bottom", Title: "Bottom", Content: column("bottom")}}})
			}, tc.w, tc.h)
			defer tt.Close()
			tt.SetInsets(40, 0, 24, 0)
			tt.Frame()
			tt.SetInsets(40, 0, tc.inset, 0)
			tt.Frame()
			names := []string{"center"}
			if tc.right {
				names = append(names, "left", "right")
			}
			if tc.bottom && tc.inset < state.Bottom.Size {
				names = append(names, "bottom")
			}
			for _, name := range names {
				view, ok := tt.Find(name + " scroll")
				fixed, found := tt.Find(name + " fixed")
				if !ok || !found {
					t.Fatalf("missing %s: %v", name, tt.Texts())
				}
				tt.Scroll(view.Center(), 0, 3000)
				tt.Frame()
				last := columns[name].Bounds()
				want := tc.h - tc.inset
				if tc.bottom && (name == "center" || name == "right") {
					want = min(want, tc.h-state.Bottom.Size)
				}
				if fixed.Y+fixed.H != want || last.Y+last.H != fixed.Y {
					t.Errorf("%s last=%v fixed=%v want bottom=%g", name, last, fixed, want)
				}
			}
		})
	}
}

// TestGroupedBottomEdge 验证窄屏设置页的分组底色覆盖到安全区底边。
func TestGroupedBottomEdge(t *testing.T) {
	for _, id := range []string{"workbench", "floating", "sharp"} {
		theme, _ := BuildTheme(id, "one", true, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			Workspace(&WorkspaceState{}, WorkspaceOpt{Grouped: func() bool { return true }, Center: func() {
				SettingPage(SettingPageOpt{Title: ""}, func() { SettingSection(SettingSectionOpt{Title: "Display"}, func() { ui.Text("Theme") }) })
			}})
		}, 390, 844)
		defer tt.Close()
		tt.SetInsets(47, 0, 34, 0)
		tt.Frame()
		for y := 820; y < 844; y++ {
			if !pixelNear(tt, 8, float32(y), theme.Colors.Grouped, 1) {
				t.Errorf("%s y=%d got=%v want=%v", id, y, tt.Image().RGBAAt(8, y), theme.Colors.Grouped)
				break
			}
		}
	}
}

// TestFloatingSiblingMargin 验证负外边距扩出的区域可接收点击和滚动，浮栏控件仍在最上层。
func TestFloatingSiblingMargin(t *testing.T) {
	var view, first ui.Element
	clicked, nav := false, false
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		ui.Column().Style(mygostyle.Height(mygostyle.Fill)).Children(func() {
			ui.Column().Style(mygostyle.Grow(1), mygostyle.PaddingTop(56)).Children(func() {
				view = ui.ScrollView().Style(mygostyle.MarginTop(-56), mygostyle.Grow(1)).Children(func() {
					first = ui.ButtonBase().Style(mygostyle.Height(120), mygostyle.NoShrink(true)).OnClick(func() { clicked = true })
					ui.Box().Style(mygostyle.Height(900), mygostyle.NoShrink(true))
				})
			})
			ui.Row().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Height(56)).PassThrough(true).Children(func() { IconButton(IconMenu, "Menu").OnClick(func() { nav = true }) })
		})
	}, 390, 844)
	defer tt.Close()
	tt.Frame()
	p := ui.Point{X: 170, Y: 38}
	tt.ClickAt(p)
	tt.Click("Menu")
	before := first.Bounds()
	tt.Scroll(p, 0, 60)
	tt.Advance(time.Second)
	if view.Bounds().Y != 0 || view.Bounds().H != 844 || !clicked || !nav || first.Bounds().Y >= before.Y {
		t.Fatalf("view=%v before=%v after=%v clicked=%t nav=%t", view.Bounds(), before, first.Bounds(), clicked, nav)
	}
	t.Log(view.Bounds(), before, first.Bounds())
}

// TestWorkspaceFloatingBar 验证消息列表铺到安全区顶，首末行留白仍以浮层为界。
func TestWorkspaceFloatingBar(t *testing.T) {
	for _, keyboard := range []float32{0, 300} {
		theme, _ := BuildTheme("floating", "one", true, ThemeOptions{Touch: true})
		var list *ui.ListElement[int, int]
		var dock ui.Element
		var rows [12]ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			Workspace(&WorkspaceState{}, WorkspaceOpt{Title: "Title", Center: func() {
				ConversationStage(func(composerInset func() float32) {
					list = MessageScroller([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, func(i int) int { return i }, MessageScrollerOpt[int, int]{ComposerInset: composerInset, PinnedKey: func() (int, bool) { return 5, true }}, func(i int, _ MessageListRow) {
						rows[i] = ui.Box().Style(mygostyle.Height(120), mygostyle.Background(mygostyle.Hex("#ffffff")))
					})
				}, func(func() float32) { dock = ui.Box().Style(mygostyle.Height(100)) })
			}})
		}, 390, 844)
		defer tt.Close()
		tt.SetInsets(40, 0, keyboard, 0)
		tt.Advance(time.Second)
		list.ScrollTo(0, mygostyle.Start)
		tt.Advance(time.Second)
		if list.Bounds().Y != 40 || rows[0].Bounds().Y != 112 {
			t.Error(list.Bounds(), rows[0].Bounds())
		}
		list.ScrollBy(84)
		tt.Advance(time.Second)
		im := tt.Image()
		for y := 40; y < 80; y++ {
			if v := im.RGBAAt(100, y).R; v != 0 {
				t.Errorf("正文透过标题区 y=%d gray=%d", y, v)
				break
			}
		}
		var samples []uint8
		for y := 80; y < 96; y++ {
			v := im.RGBAAt(100, y).R
			samples = append(samples, v)
			if abs(int(v)-((y-80)*16+8)) > 2 {
				t.Errorf("keyboard=%g y=%d gray=%d", keyboard, y, v)
			}
		}
		t.Log("fade", keyboard, samples)
		list.ScrollToEnd()
		tt.Advance(time.Second)
		r := rows[11].Bounds()
		t.Log("end", r, dock.Bounds())
		if !list.AtEnd() || r.Y+r.H != dock.Bounds().Y-16 {
			t.Error(r, dock.Bounds())
		}
		list.ScrollTo(5, mygostyle.Start)
		tt.Advance(time.Second)
		if y := rows[5].Bounds().Y; y != 112 {
			t.Errorf("pin=%v", y)
		}
		list.Reveal(2, 0, 20)
		tt.Advance(time.Second)
		if y := rows[2].Bounds().Y; y != 112 {
			t.Errorf("reveal=%v", y)
		}
	}
}

// TestWorkspaceBarPanes 验证只有贴住导航栏的滚动视口向上延伸。
func TestWorkspaceBarPanes(t *testing.T) {
	for _, kind := range []string{"horizontal", "vertical", "toolbar", "settings", "desktop"} {
		t.Run(kind, func(t *testing.T) {
			preset := "floating"
			if kind == "desktop" {
				preset = "workbench"
			}
			theme, _ := BuildTheme(preset, "one", false, ThemeOptions{Touch: kind != "desktop"})
			var list *ui.ListElement[int, int]
			var peer, settings ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&WorkspaceState{}, WorkspaceOpt{Title: "Title", TitleBar: func() { ui.Text("Title") }, Center: func() {
					messages := func() {
						list = MessageScroller([]int{0}, func(i int) int { return i }, MessageScrollerOpt[int, int]{}, func(i int, _ MessageListRow) { ui.Box().Style(mygostyle.Height(40)) })
					}
					other := func() { peer = ui.Box().Style(mygostyle.Height(mygostyle.Fill)) }
					switch kind {
					case "horizontal":
						SplitPercent(SplitRow, ui.NewSignal(float32(50)), messages, other).Style(mygostyle.Height(mygostyle.Fill))
					case "vertical":
						SplitPercent(SplitColumn, ui.NewSignal(float32(50)), other, messages).Style(mygostyle.Height(mygostyle.Fill))
					case "toolbar":
						peer = ui.Box().Style(mygostyle.Height(48), mygostyle.NoShrink(true))
						messages()
					case "settings":
						SettingPage(SettingPageOpt{Title: ""}, func() {
							settings = ui.Box().Style(mygostyle.Height(1200), mygostyle.Background(mygostyle.Hex("#000000")))
						})
					default:
						messages()
					}
				}})
			}, 1194, 844)
			defer tt.Close()
			tt.Advance(time.Second)
			if kind == "settings" {
				if settings.Bounds().Y != 56 {
					t.Fatal(settings.Bounds())
				}
				tt.Scroll(ui.Point{X: 600, Y: 180}, 0, 120)
				tt.Advance(time.Second)
				if v := tt.Image().RGBAAt(500, 48).R; v < 100 || v > 150 {
					t.Fatal(v, settings.Bounds())
				}
				return
			}
			a, b := list.Bounds(), peer.Bounds()
			t.Log(a, b)
			switch kind {
			case "horizontal":
				if a.Y != 0 || b.Y != 64 {
					t.Fatal(a, b)
				}
			case "vertical":
				if a.Y < b.Y+b.H || b.Y != 64 {
					t.Fatal(a, b)
				}
			case "toolbar":
				if a.Y != 112 || b.Y != 64 {
					t.Fatal(a, b)
				}
			case "desktop":
				if a.Y != theme.Metrics.HeaderHeight+1 {
					t.Fatal(a)
				}
			}
		})
	}
}

// TestWorkspaceSideSheetSwipe 用真实触控检查方向、位移和阅读区手势竞争。
func TestWorkspaceSideSheetSwipe(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name                   string
		to                     ui.Point
		start                  ui.Point
		width                  float32
		touch, overflow, shown bool
		want                   string
	}{
		{"right opens sidebar", ui.Point{X: 330, Y: 260}, ui.Point{X: 100, Y: 260}, 390, true, false, false, "Conversations"},
		{"left opens details", ui.Point{X: 60, Y: 260}, ui.Point{X: 290, Y: 260}, 390, true, false, false, "Session details"},
		{"short returns", ui.Point{X: 156, Y: 260}, ui.Point{X: 100, Y: 260}, 390, true, false, false, ""},
		{"vertical stays in reading", ui.Point{X: 130, Y: 140}, ui.Point{X: 100, Y: 600}, 390, true, false, false, ""},
		{"horizontal code scrolls first", ui.Point{X: 60, Y: 260}, ui.Point{X: 290, Y: 260}, 390, true, true, false, ""},
		{"sidebar already open", ui.Point{X: 120, Y: 500}, ui.Point{X: 360, Y: 500}, 390, true, false, true, ""},
		{"desktop stays closed", ui.Point{X: 330, Y: 260}, ui.Point{X: 100, Y: 260}, 390, false, false, false, ""},
		{"wide touch stays closed", ui.Point{X: 330, Y: 260}, ui.Point{X: 100, Y: 260}, 1024, true, false, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state WorkspaceState
			var code *ui.ScrollState
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{Sidebar: func() { ui.Text("Conversations") }, RightPanels: []Panel{{ID: "details", Title: "Session details", Content: func() {}}}, Center: func() {
					reading := ui.Column().Style(mygostyle.Height(mygostyle.Fill), mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1))
					state.TrackSideSheetSwipe(reading)
					reading.Children(func() {
						ui.ScrollView().Style(mygostyle.Grow(1)).Children(func() {
							if tc.overflow {
								code = ui.NewScrollState()
								ui.Box().Style(mygostyle.Height(530), mygostyle.Width(350), mygostyle.Overflow(mygostyle.ScrollX)).TrackScroll(code).Children(func() { ui.Box().Style(mygostyle.Width(1024), mygostyle.NoShrink(true), mygostyle.Height(510)) })
							}
							ui.Button("Reading").OnClick(func() { t.Error("swipe triggered a click") })
							ui.Box().Style(mygostyle.NoShrink(true), mygostyle.Height(1200))
						})
					})
				}})
			}, tc.width, 844)
			defer tt.Close()
			tt.Advance(time.Second)
			if tc.shown {
				state.ShowSidebar()
				tt.Advance(time.Second)
			}
			drag := func(from, to ui.Point) {
				tt.FingerDown(from)
				for i := 1; i <= 12; i++ {
					fraction := float32(i) / 12
					tt.FingerMove(ui.Point{X: from.X + (to.X-from.X)*fraction, Y: from.Y + (to.Y-from.Y)*fraction})
					tt.Advance(24 * time.Millisecond)
				}
				tt.Advance(300 * time.Millisecond)
				tt.FingerUp(to)
				tt.Advance(time.Second)
			}
			drag(tc.start, tc.to)
			if tc.want == "Conversations" && !state.sidebarDrawerOpen.Peek() || tc.want == "Session details" && !state.rightDrawerOpen.Peek() || tc.want == "" && (state.rightDrawerOpen.Peek() || state.sidebarDrawerOpen.Peek() && !tc.shown) {
				t.Fatalf("visible %q", tt.Texts())
			}
			if tc.want != "" && !tt.HasText(tc.want) {
				t.Fatal(tt.Texts())
			}
			if tc.overflow {
				if code.X() <= 0 {
					t.Fatalf("code did not scroll: %v", code.X())
				}
				code.ScrollTo(50, 0)
				tt.Advance(time.Second)
				drag(tc.to, tc.start)
				if code.X() != 0 || state.sidebarDrawerOpen.Peek() {
					t.Fatalf("same swipe escaped code at %v", code.X())
				}
				drag(tc.to, tc.start)
				if !state.sidebarDrawerOpen.Peek() {
					t.Fatal("second swipe at code start did not open left sidebar")
				}
				state.CloseSidebarDrawer()
				tt.Advance(time.Second)
				code.ScrollTo(10000, 0)
				tt.Advance(time.Second)
				end := code.X()
				drag(tc.start, tc.to)
				if code.X() != end || !state.rightDrawerOpen.Peek() {
					t.Fatalf("swipe at code end did not open right sidebar, code %v → %v", end, code.X())
				}
			}

		})
	}
}

// TestWorkspaceSideSheetSwipeUnmount 检查换掉阅读区时未打开的两侧预览都退场。
func TestWorkspaceSideSheetSwipeUnmount(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name     string
		from, to float32
	}{
		{"sidebar", 100, 320}, {"details", 290, 70},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state WorkspaceState
			mounted := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{Sidebar: func() { ui.Text("Conversations") }, RightPanels: []Panel{{ID: "details", Title: "Session details", Content: func() {}}}, Center: func() {
					ui.Show(mounted.Get, func() {
						reading := ui.Column().Style(mygostyle.Grow(1), mygostyle.Width(mygostyle.Fill))
						state.TrackSideSheetSwipe(reading)
						reading.Children(func() { ui.Text("Reading") })
					})
				}})
			}, 390, 844)
			defer tt.Close()
			tt.FingerDown(ui.Point{X: tc.from, Y: 260})
			tt.FingerMove(ui.Point{X: tc.to, Y: 260})
			tt.Advance(40 * time.Millisecond)
			progress := state.sidebarProgress
			if tc.name == "details" {
				progress = state.rightProgress
			}
			before := progress.Peek()
			if before <= 0 || before >= 1 {
				t.Fatalf("preview did not start: %g", before)
			}
			mounted.Set(false)
			tt.Advance(time.Second)
			t.Logf("preview progress %.3f → %.3f", before, progress.Peek())
			if progress.Peek() != 0 || state.sidebarDrawerOpen.Peek() || state.rightDrawerOpen.Peek() {
				t.Fatal("preview outlived reading area")
			}
		})
	}
}

// TestWorkspaceSideSheetRecording 回放 720px 录屏的 60fps 手指横坐标，淡出帧不算停留。
func TestWorkspaceSideSheetRecording(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name              string
		side              SheetSide
		x                 []int
		wasOpen, wantOpen bool
		hold              time.Duration
		jitter, cancel    bool
	}{
		{"0.67 fast open", SheetRight, []int{610, 610, 607, 603, 575, 563, 521, 488, 453, 420, 371, 355, 354, 355}, false, true, 0, false, false},
		{"1.40 fast open with two stationary samples", SheetRight, []int{629, 629, 629, 616, 563, 541, 475, 455, 397, 378, 328, 328, 328}, false, true, 0, false, false},
		{"3.67 fast open", SheetRight, []int{586, 583, 549, 508, 457, 429, 350, 303}, false, true, 0, false, false},
		{"4.98 fast close", SheetRight, []int{390, 390, 421, 474, 493, 537, 546, 570, 577}, true, false, 0, false, false},
		{"5.45 fast close", SheetRight, []int{370, 370, 375, 426, 471, 495, 551, 569, 616, 616, 616}, true, false, 0, false, false},
		{"6.10 fast close", SheetRight, []int{357, 357, 363, 412, 465, 496, 580, 607, 607}, true, false, 0, false, false},
		{"6.68 fast close", SheetRight, []int{325, 325, 367, 459, 526, 556, 602, 602}, true, false, 0, false, false},
		{"8.25 fast open never crosses settled edge", SheetLeft, []int{126, 126, 133, 186, 265, 290, 342, 424, 460, 547, 578, 675}, false, true, 0, false, false},
		{"13.82 fast close", SheetLeft, []int{536, 536, 483, 467, 415, 392, 364, 356, 345}, true, false, 0, false, false},
		{"14.35 fast close", SheetLeft, []int{566, 566, 566, 562, 535, 487, 468, 416, 385, 353}, true, false, 0, false, false},
		{"14.90 close beyond half", SheetLeft, []int{502, 502, 472, 455, 400, 380, 321, 277, 229, 181, 132, 132}, true, false, 0, false, false},
		{"14.90 plus 1px reversal", SheetLeft, []int{502, 502, 472, 455, 400, 380, 321, 277, 229, 181, 132, 132}, true, false, 0, true, false},
		{"14.90 with explicit pointer cancellation", SheetLeft, []int{502, 502, 472, 455, 400, 380, 321, 277, 229, 181, 132, 132}, true, false, 0, false, true},
		{"cancel opening at 37 percent", SheetLeft, []int{100, 146, 222, 276, 324}, false, true, 0, false, true},
		{"cancel opening at 60 percent", SheetLeft, []int{100, 146, 222, 312, 392, 463}, false, true, 0, false, true},
		{"1.40 held 200ms beyond one third", SheetRight, []int{629, 629, 629, 616, 563, 541, 475, 455, 397, 378, 328}, false, true, 200 * time.Millisecond, false, false},
		{"8.25 held 200ms beyond half", SheetLeft, []int{126, 126, 133, 186, 265, 290, 342, 424, 460, 547, 578, 675}, false, true, 200 * time.Millisecond, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const width float32 = 390
			const scale = width / 720
			var state WorkspaceState
			var mark ui.Element
			body := func() {
				mark = ui.Box().Style(mygostyle.Height(20), mygostyle.Width(mygostyle.Fill))
				ui.ScrollView().Style(mygostyle.Grow(1)).Children(func() {
					ui.Box().Style(mygostyle.Height(1400), mygostyle.NoShrink(true))
				})
			}
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{Sidebar: body, RightPanels: []Panel{{ID: "details", Title: "Details", Content: body}}, Center: func() {
					state.TrackSideSheetSwipe(ui.Column().Style(mygostyle.Grow(1), mygostyle.Width(mygostyle.Fill)))
				}})
			}, width, 844)
			defer tt.Close()
			open, progress, fullyOpen := state.sidebarDrawerOpen, state.sidebarProgress, width*workspaceDrawerWidthRatio
			if tc.side == SheetRight {
				open, progress, fullyOpen = state.rightDrawerOpen, state.rightProgress, min(state.Right.Size, width*.9)
			}
			open.Set(tc.wasOpen)
			tt.Advance(time.Second)
			// 测试引擎每次 FingerMove 已推进一帧（16ms）。
			last := ui.Point{X: float32(tc.x[0]) * scale, Y: 570}
			tt.FingerDown(last)
			for i, x := range tc.x[1:] {
				last.X = float32(x) * scale
				if tc.wasOpen && tc.side == SheetLeft {
					y := []int{1108, 1114, 1114, 1114, 1114, 1114, 1120, 1120, 1120, 1120, 1126}
					last.Y = 570 + float32(y[min(i, len(y)-1)]-1108)*scale
				}
				tt.FingerMove(last)
			}
			if tc.jitter {
				last.X += scale
				tt.FingerMove(last)
			}
			if tc.hold > 0 {
				tt.Advance(tc.hold)
			}
			before := progress.Peek()
			if before <= 0 || before >= 1 {
				t.Fatalf("drag did not move sheet: %.3f", before)
			}
			if tc.cancel {
				tt.FingerCancel()
			} else {
				tt.FingerUp(last)
			}
			peak := float32(0)
			for range 48 {
				tt.Advance(time.Second / 120)
				if mark.Valid() {
					x, _ := mark.LocalToWindow(0, 0)
					if tc.side == SheetLeft {
						x += mark.Bounds().W
					} else {
						x = width - x
					}
					peak = max(peak, x)
				}
			}
			tt.Advance(time.Second)
			t.Logf("progress %.3f → %.0f; displayed extent peak %.2f/%.2fpt (%.1f/%.1f recording px)", before, progress.Peek(), peak, fullyOpen, peak/scale, fullyOpen/scale)
			if open.Peek() != tc.wantOpen {
				t.Errorf("open=%t, want %t", open.Peek(), tc.wantOpen)
			}
			if peak > fullyOpen+.1 {
				t.Errorf("display crossed the fully-open edge by %.2fpt", peak-fullyOpen)
			}
		})
	}
}

// TestWorkspaceSideSheetCatch 从遮罩或面板接住移动中的侧栏。
func TestWorkspaceSideSheetCatch(t *testing.T) {
	ui.TakeTurn(t)
	for _, side := range []SheetSide{SheetLeft, SheetRight} {
		for _, opening := range []bool{true, false} {
			for _, at := range []float32{.2, .5, .8} {
				for _, pull := range []bool{true, false} {
					t.Run(fmt.Sprintf("side=%d/opening=%t/at=%.1f/pull=%t", side, opening, at, pull), func(t *testing.T) {
						const w float32 = 390
						var state WorkspaceState
						var mark ui.Element
						content := func() { mark = ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(20)) }
						tt := ui.NewTester(func() {
							theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
							ApplyTheme(theme)
							Workspace(&state, WorkspaceOpt{Sidebar: content, RightPanels: []Panel{{ID: "details", Title: "Details", Content: content}}, Center: func() {
								state.TrackSideSheetSwipe(ui.Column().Style(mygostyle.Grow(1), mygostyle.Width(mygostyle.Fill)))
							}})
						}, w, 720)
						defer tt.Close()
						open, width, sign := state.sidebarDrawerOpen, w*workspaceDrawerWidthRatio, float32(1)
						if side == SheetRight {
							open, width, sign = state.rightDrawerOpen, min(w*.9, state.Right.Size), -1
						}
						edge := func() float32 {
							if !mark.Valid() {
								return 0
							}
							x, _ := mark.LocalToWindow(0, 0)
							if side == SheetRight {
								return w - x
							}
							return x + mark.Bounds().W
						}
						if !opening {
							open.Set(true)
							tt.Advance(time.Second)
						}
						open.Set(opening)
						for i := 0; i < 50; i++ {
							tt.Frame()
							f := edge() / width
							if !opening {
								f = 1 - f
							}
							if f >= at {
								break
							}
						}
						start := edge()
						if start <= 0 || start >= width {
							t.Fatalf("missing moving edge: %.2f", start)
						}
						x := start / 2
						if !pull {
							x = (w + start) / 2
						}
						if side == SheetRight {
							x = w - x
						}
						down := ui.Point{X: x, Y: 280}
						tt.FingerDown(down)
						before := edge()
						dx := float32(16)
						if !pull {
							dx = -dx
						}
						tt.FingerMove(ui.Point{X: x + sign*dx, Y: down.Y})
						after := edge()
						delta := after - before
						if delta-dx > .15 || dx-delta > .15 {
							t.Fatalf("catch moved %.2f → %.2f (finger %+g; press edge %.2f)", before, after, dx, start)
						}
						tt.FingerCancel()
						tt.Advance(time.Second)
						t.Logf("press %.2f, catch %.2f → %.2fpt (finger %+gpt)", start, before, after, dx)
					})
				}
			}
		}
	}
}

// TestWorkspaceSideSheetSwipeResize 检查横滑时改变尺寸不会保留预览或响应旧手指。
func TestWorkspaceSideSheetSwipeResize(t *testing.T) {
	for _, tc := range []struct {
		name        string
		w, h        float32
		returnFirst bool
	}{
		{"wide then release", 1000, 844, false}, {"wide then narrow then release", 1000, 844, true}, {"rotate then release", 844, 390, false}, {"same orientation class then release", 415, 820, false},
	} {
		for _, side := range []SheetSide{SheetLeft, SheetRight} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, side), func(t *testing.T) {
				var state WorkspaceState
				tt := ui.NewTester(func() {
					theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
					ApplyTheme(theme)
					Workspace(&state, WorkspaceOpt{Sidebar: func() { ui.Text("Sidebar") }, RightPanels: []Panel{{ID: "details", Title: "Details", Content: func() {}}}, Center: func() {
						state.TrackSideSheetSwipe(ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1)))
					}})
				}, 390, 844)
				defer tt.Close()
				start, drag, x := ui.Point{X: 100, Y: 240}, ui.Point{X: 290, Y: 240}, float32(314)
				progress := state.sidebarProgress
				if side == SheetRight {
					start.X, drag.X, x, progress = 290, 100, 76, state.rightProgress
				}
				tt.FingerDown(start)
				tt.FingerMove(drag)
				before := progress.Peek()
				if before <= .4 {
					t.Fatalf("预览未开始：%.3f", before)
				}
				tt.Resize(tc.w, tc.h)
				tt.Frame()
				resized := progress.Peek()
				if tc.returnFirst {
					tt.Resize(390, 844)
					tt.Frame()
				}
				end := ui.Point{X: x, Y: drag.Y}
				tt.FingerMove(end)
				tt.FingerUp(end)
				tt.Advance(time.Second)
				if !tc.returnFirst {
					tt.Resize(390, 844)
					tt.Advance(time.Second)
				}
				t.Logf("尺寸变化时 %.3f → %.3f，松手最终 %.3f，打开=%t/%t", before, resized, progress.Peek(), state.sidebarDrawerOpen.Peek(), state.rightDrawerOpen.Peek())
				if resized != 0 || progress.Peek() != 0 || state.sidebarDrawerOpen.Peek() || state.rightDrawerOpen.Peek() {
					t.Error("尺寸变化后旧手势提交了侧栏")
				}
				tt.FingerDown(start)
				tt.FingerMove(drag)
				tt.FingerUp(drag)
				tt.Advance(time.Second)
				if progress.Peek() != 1 {
					t.Fatal("尺寸变化后新手势未打开")
				}
			})
		}
	}
}

// TestWorkspaceResidentSidebar 检查触屏侧栏预挂、输入隔离、关闭后保留滚动及宽窄切换。
func TestWorkspaceResidentSidebar(t *testing.T) {
	for _, tc := range []struct {
		name            string
		preload, rotate bool
		closeKey        ui.Key
	}{
		{"preloaded, Android Back", true, false, ui.KeyBack},
		{"cold swipe, Escape", false, false, ui.KeyEscape},
		{"preloaded, wide then narrow", true, true, ui.KeyEscape},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state WorkspaceState
			ready := ui.NewSignal(false)
			var mounted, clicks, back int
			var scroll *ui.ScrollState
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{SidebarPreload: ready.Get, Sidebar: func() {
					mounted++
					scroll = ui.NewScrollState()
					ui.ScrollView().TrackScroll(scroll).Style(mygostyle.Height(mygostyle.Fill)).Children(func() {
						ui.Button("Sidebar action")
						ui.Box().Style(mygostyle.Height(1500), mygostyle.NoShrink(true))
					})
				}, Center: func() {
					reading := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1))
					state.TrackSideSheetSwipe(reading)
					reading.Children(func() {
						ui.Button("Reading action").OnClick(func() { clicks++ })
						ui.TextInput(ui.NewSignal("")).Label("Reading input")
					})
				}})
				ui.Shortcut(0, ui.KeyBack, func() { back++ })
				ui.Shortcut(0, ui.KeyEscape, func() { back++ })
			}, 390, 844)
			defer tt.Close()
			tt.SetInsets(40, 0, 24, 0)
			tt.Advance(time.Second)
			if mounted != 0 {
				t.Fatal("sidebar mounted before first page", mounted)
			}
			if err := tt.Focus("Reading input"); err != nil {
				t.Fatal(err)
			}
			if tc.preload {
				ready.Set(true)
				tt.Advance(time.Second)
				if mounted != 1 {
					t.Fatal("sidebar did not preload", mounted)
				}
			}
			if !tt.Focused("Reading input") {
				t.Fatal("preloading changed the input focus")
			}
			if tc.rotate {
				tt.Resize(1000, 844)
				tt.Advance(time.Second)
				tt.Resize(390, 844)
				tt.Advance(time.Second)
				if mounted != 2 {
					t.Fatal("sidebar did not remount for narrow window", mounted)
				}
			}
			assertClosed := func() {
				t.Helper()
				if _, ok := tt.AccessByRole(ui.RoleButton, "Sidebar action"); ok {
					t.Fatal("closed sidebar exposed to screen readers")
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Reading action"); !ok {
					t.Fatal("reading hidden while sidebar closed")
				}
				clicksBefore, backBefore := clicks, back
				r, ok := tt.Find("Reading action")
				if !ok {
					t.Fatal("reading button missing")
				}
				tt.FingerDown(r.Center())
				tt.FingerUp(r.Center())
				tt.Key(0, ui.KeyBack)
				tt.Key(0, ui.KeyEscape)
				if clicks != clicksBefore+1 || back != backBefore+2 {
					t.Fatal("closed sidebar intercepted reading", clicks, back)
				}
			}
			assertClosed()
			start, end := ui.Point{X: 100, Y: 300}, ui.Point{X: 320, Y: 300}
			open := func() {
				t.Helper()
				tt.FingerDown(start)
				tt.FingerMove(end)
				tt.FingerUp(end)
				tt.Advance(time.Second)
				if !tt.HasExactText("Sidebar action") {
					t.Fatal("swipe did not open sidebar", tt.Texts())
				}
			}
			if err := tt.Focus("Reading input"); err != nil {
				t.Fatal(err)
			}
			open()
			if active, _ := tt.TextInputActive(); active {
				t.Fatal("sidebar left the reading keyboard active")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Reading action"); ok {
				t.Fatal("reading exposed to screen readers behind the open sidebar")
			}
			scroll.ScrollTo(0, 120)
			tt.Frame()
			wantScroll, wantMounted, backBefore := scroll.Y(), mounted, back
			if wantScroll < 100 {
				t.Fatal("sidebar did not scroll", wantScroll)
			}
			tt.Key(0, tc.closeKey)
			tt.Advance(time.Second)
			if state.sidebarDrawerOpen.Peek() || back != backBefore {
				t.Fatal("open sidebar did not take the close key")
			}
			if active, _ := tt.TextInputActive(); active {
				t.Fatal("closing the sidebar reactivated the reading keyboard")
			}
			assertClosed()
			open()
			if scroll.Y() != wantScroll || mounted != wantMounted {
				t.Fatal("sidebar lost scroll or remounted", scroll.Y(), wantScroll, mounted, wantMounted)
			}
		})
	}
}
