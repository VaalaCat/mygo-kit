package kit

import "github.com/egoist/mygo/ui"

// Panel 是 Dock 里的一个面板，应用每帧传入；同一 Dock 同时只显示一个。
type Panel struct {
	ID          string
	Title       string
	TitleSuffix string // 只在标题栏显示，不改变状态栏按钮名。
	Icon        *ui.SVG
	Content     func()
	// Header 替换 Dock 标题栏里的标题文字，例如放一排 Tab；Tab 从标题栏左缘开始、与标题栏同高。为空时显示 Title。
	Header func() ([]ui.Element, int)
	// Actions 是标题栏右端、关闭按钮之前的按钮，例如新建。
	Actions func()
	// CloseIcon 覆盖关闭按钮图标；为空时跟随 Dock 所在边（下 Dock 用 IconPanelBottomClose，右 Dock 用 IconPanelRightClose）。
	CloseIcon *ui.SVG
}

// DockState 保存一个 Dock 是否打开、当前面板和尺寸。
type DockState struct {
	Open        bool    `json:"open"`
	ActivePanel string  `json:"active_panel"`
	Size        float32 `json:"size"`
}

// WorkspaceState 保存侧栏和两个 Dock 的布局；应用持有并负责持久化。
// 窄窗口里侧栏和右 Dock 的抽屉开关只存在于内存，不写入持久化数据。
type WorkspaceState struct {
	SidebarOpen  bool      `json:"sidebar_open"`
	SidebarWidth float32   `json:"sidebar_width"`
	Right        DockState `json:"right"`
	Bottom       DockState `json:"bottom"`

	sidebarDrawerOpen bool // 窄窗口里侧栏抽屉是否打开
	rightDrawerOpen   bool // 窄窗口里右 Dock 抽屉是否打开
	narrow            bool // 最近一帧窗口是否处于窄窗口
}

// WorkspaceOpt 指定各区域内容；nil 的区域不显示。
type WorkspaceOpt struct {
	TitleBar     func() // 顶栏左侧内容（窗口按钮避让由 Workspace 处理）
	Sidebar      func()
	Center       func()
	RightPanels  []Panel
	BottomPanels []Panel
	StatusLeft   func() // 状态栏左侧额外项，排在侧栏开关之后
	StatusRight  func() // 状态栏右侧额外项，排在面板按钮之前
}

// 工作台默认尺寸与窄窗口阈值；尺寸为零时采用默认值。
const (
	workspaceDefaultSidebarWidth = 240
	workspaceDefaultRightSize    = 360
	workspaceDefaultBottomSize   = 240
	workspaceNarrowWidth         = 900
	workspaceIslandGap           = 8
)

// Workspace 绘制顶栏、侧栏、中间区、右 Dock、下 Dock 和状态栏；拖动分隔线后把新尺寸写回 state。
func Workspace(c *ui.Context, state *WorkspaceState, opt WorkspaceOpt) ui.Element {
	// 1. 尺寸为零时采用默认值；窄窗口里侧栏和右 Dock 改用抽屉。
	t := GetTheme(c)
	if state.SidebarWidth == 0 {
		state.SidebarWidth = workspaceDefaultSidebarWidth
	}
	if state.Right.Size == 0 {
		state.Right.Size = workspaceDefaultRightSize
	}
	if state.Bottom.Size == 0 {
		state.Bottom.Size = workspaceDefaultBottomSize
	}
	width, height := c.Size()
	narrow := width < workspaceNarrowWidth
	state.narrow = narrow
	if !narrow {
		state.sidebarDrawerOpen, state.rightDrawerOpen = false, false
	}
	rightPanel := getActivePanel(&state.Right, opt.RightPanels)
	bottomPanel := getActivePanel(&state.Bottom, opt.BottomPanels)
	// 2. 计算画布外距、底栏和两侧分割槽占用的空间。
	island := t.Style.WorkspaceStyle == WorkspaceStyleIsland
	showStatus := t.Style.ChromeStyle != ChromeStyleMinimal
	var gap float32
	background := t.Colors.Editor
	if island {
		gap = workspaceIslandGap
		background = t.Colors.Background
	}
	bodyWidth, bodyHeight := width-2*gap, height-2*gap
	showSidebar := opt.Sidebar != nil && state.SidebarOpen && !narrow
	if showSidebar {
		sidebarWidth := state.SidebarWidth
		if island {
			limit := bodyWidth - gap
			sidebarWidth = min(max(sidebarWidth, defaultSplitMinimum), limit-defaultSplitMinimum)
		}
		bodyWidth -= sidebarWidth + gap
	}
	if showStatus {
		bodyHeight -= t.Metrics.StatusHeight
	}
	if opt.TitleBar != nil {
		bodyHeight -= max(c.TitleBar().Height, t.Metrics.HeaderHeight)
	}
	root := ui.Column(c).Fill().Gap(0).Background(background)
	root.Children(func() {
		if opt.TitleBar != nil {
			TitleBar(c, opt.TitleBar)
			if !island {
				Divider(c, DividerHorizontal)
			}
		}
		// 3. 主体左侧是侧栏，右侧自上而下是「中间区 + 右 Dock」和下 Dock。
		body := ui.Column(c).Grow(1).Shrink(1).Gap(0).Padding(gap)
		if h := body.LayoutBounds().H; h > 0 {
			bodyHeight = h - 2*gap
		}
		main := func() {
			workspaceMain(c, t, state, opt.Center, rightPanel, !narrow, bodyWidth, bodyHeight, gap, bottomPanel)
		}
		body.Children(func() {
			if !showSidebar {
				main()
				return
			}
			split, _ := splitPanels(c.Key("workspace-sidebar-split"), &state.SidebarWidth, SplitRow, false, defaultSplitMinimum, gap, func() {
				sidebar := ui.Column(c).Fill().Background(t.Colors.Panel)
				if island {
					sidebar.Padding(0, t.Space(1)).Background(t.Colors.Background).Clip()
				}
				sidebar.Children(opt.Sidebar)
			}, main)
			split.Grow(1)
		})
		if showStatus {
			if !island {
				Divider(c, DividerHorizontal)
			}
			workspaceStatusBar(c, state, opt)
		}
	})
	// 4. 窄窗口里侧栏和右 Dock 是临时抽屉，开关不写回 state，变宽后恢复原布局；抽屉从顶栏下缘开始，没有顶栏时铺满窗口。
	if narrow {
		drawerTop := float32(0)
		if opt.TitleBar != nil {
			drawerTop = max(c.TitleBar().Height, t.Metrics.HeaderHeight)
		}
		if opt.Sidebar != nil {
			sheetBelow(c.Key("workspace-sidebar-sheet"), &state.sidebarDrawerOpen, SheetLeft, state.SidebarWidth, drawerTop, func() {
				sidebar := ui.Column(c).Fill()
				if island {
					sidebar.Padding(0, t.Space(3)).Background(t.Colors.Background)
				}
				sidebar.Children(opt.Sidebar)
			})
		}
		if panel := getDrawerPanel(state.Right.ActivePanel, opt.RightPanels); panel != nil {
			sheetBelow(c.Key("workspace-right-sheet"), &state.rightDrawerOpen, SheetRight, state.Right.Size, drawerTop, func() { dockView(c, &state.rightDrawerOpen, *panel, IconPanelRightClose, false) })
		}
	}
	return root
}

// IsNarrow 最近一帧窗口是否处于窄窗口（宽度小于 900，侧栏和右 Dock 改用抽屉）？
func (s *WorkspaceState) IsNarrow() bool { return s.narrow }

// ToggleSidebar 切换侧栏：宽窗口改写 SidebarOpen，窄窗口切换侧栏抽屉并收起右 Dock 抽屉。
func (s *WorkspaceState) ToggleSidebar() {
	if !s.narrow {
		s.SidebarOpen = !s.SidebarOpen
		return
	}
	if s.sidebarDrawerOpen {
		s.sidebarDrawerOpen = false
		return
	}
	s.ShowSidebar()
}

// ShowSidebar 显示侧栏：宽窗口里置 SidebarOpen，窄窗口里打开侧栏抽屉并收起右 Dock 抽屉。
func (s *WorkspaceState) ShowSidebar() {
	if !s.narrow {
		s.SidebarOpen = true
		return
	}
	s.sidebarDrawerOpen, s.rightDrawerOpen = true, false
}

// ToggleDock 切换 Dock：窄窗口里的右 Dock 切换抽屉并收起侧栏抽屉，其余情况改写 Dock.Open。
func (s *WorkspaceState) ToggleDock(dock *DockState) {
	if !s.isDrawer(dock) {
		dock.Open = !dock.Open
		return
	}
	s.rightDrawerOpen = !s.rightDrawerOpen
	if s.rightDrawerOpen {
		s.sidebarDrawerOpen = false
	}
}

// ShowPanel 打开 Dock 并显示指定面板；窄窗口里的右 Dock 打开抽屉并收起侧栏抽屉，不改写 Right.Open。
func (s *WorkspaceState) ShowPanel(dock *DockState, panelID string) {
	if !s.isDrawer(dock) {
		dock.Open, dock.ActivePanel = true, panelID
		return
	}
	dock.ActivePanel = panelID
	s.rightDrawerOpen, s.sidebarDrawerOpen = true, false
}

// TogglePanel 显示指定面板；它已经是显示中的面板时关闭 Dock（窄窗口里关闭抽屉）。
func (s *WorkspaceState) TogglePanel(dock *DockState, panelID string) {
	if s.IsPanelShown(dock, panelID) {
		if s.isDrawer(dock) {
			s.rightDrawerOpen = false
			return
		}
		dock.Open = false
		return
	}
	s.ShowPanel(dock, panelID)
}

// IsPanelShown 指定面板此刻是否正在显示（宽窗口里作为 Dock，窄窗口里作为右侧抽屉）？
func (s *WorkspaceState) IsPanelShown(dock *DockState, panelID string) bool {
	if s.isDrawer(dock) {
		return s.rightDrawerOpen && dock.ActivePanel == panelID
	}
	return dock.Open && dock.ActivePanel == panelID
}

// isDrawer 此刻这个 Dock 是否以抽屉形式显示（窄窗口里的右 Dock）？
func (s *WorkspaceState) isDrawer(dock *DockState) bool {
	return s.narrow && dock == &s.Right
}

// workspaceMain 绘制中间区、右 Dock 和下 Dock，并把拖动结果写回对应尺寸。
func workspaceMain(c *ui.Context, t Theme, state *WorkspaceState, center func(), rightPanel *Panel, rightAsSplit bool, bodyWidth, bodyHeight, gap float32, bottomPanel *Panel) {
	// 1. 上半部分：中间区，宽窗口里右侧并排右 Dock。
	top := func() {
		centerView := func() {
			canvas := ui.Column(c).Fill().Background(t.Colors.Editor)
			if gap > 0 {
				styleWorkspaceIsland(canvas, t)
			}
			canvas.Children(center)
		}
		if rightPanel == nil || !rightAsSplit {
			centerView()
			return
		}
		first := bodyWidth - gap - state.Right.Size
		split, changed := splitPanels(c.Key("workspace-right-split"), &first, SplitRow, false, defaultSplitMinimum, gap, centerView, func() {
			dockView(c, &state.Right.Open, *rightPanel, IconPanelRightClose, gap > 0)
		})
		split.Grow(1)
		if changed {
			state.Right.Size = bodyWidth - gap - first
		}
	}
	if bottomPanel == nil {
		top()
		return
	}
	// 2. 下 Dock 横跨中间区和右 Dock，用竖向分隔线调整高度。
	first := bodyHeight - gap - state.Bottom.Size
	_, changed := splitPanels(c.Key("workspace-bottom-split"), &first, SplitColumn, false, defaultSplitMinimum, gap, top, func() {
		dockView(c, &state.Bottom.Open, *bottomPanel, IconPanelBottomClose, gap > 0)
	})
	if changed {
		state.Bottom.Size = bodyHeight - gap - first
	}
}

// styleWorkspaceIsland 为浮动面板绘制阴影、裁切内容，再叠加圆角细边。
func styleWorkspaceIsland(view ui.Element, t Theme) {
	// 1. 在卡片外绘制阴影，暗色主题加深阴影。
	radius := t.Metrics.RadiusLarge
	alpha := float32(0.10)
	if t.Dark {
		alpha = 0.22
	}
	view.Radius(radius).Shadow(0, 2, 4, 0, ui.RGBA(0, 0, 0, alpha))
	// 2. 裁切内容，并在面板内绘制 1pt 描边。
	view.Clip().DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, t.Colors.BorderVariant, radius, 1)
	})
}

// dockView 绘制 Dock 顶部的面板标题栏和面板内容；关闭按钮图标取 panel.CloseIcon，为空时用 dockCloseIcon（跟随 Dock 所在边）。
func dockView(c *ui.Context, open *bool, panel Panel, dockCloseIcon *ui.SVG, island bool) {
	// 1. 标题栏与侧栏、中间区的标题栏同高同字号，底线连成一条；面板自带标题栏内容时替换标题文字。
	t := GetTheme(c)
	dock := ui.Column(c).Fill().Gap(0).Background(t.Colors.Panel)
	if island {
		styleWorkspaceIsland(dock, t)
	}
	dock.Children(func() {
		closeIcon := dockCloseIcon
		if panel.CloseIcon != nil {
			closeIcon = panel.CloseIcon
		}
		closeButton := func() {
			if IconButtonTip(c.Key("dock-close-"+panel.ID), closeIcon, text(c, "close")).Clicked() {
				*open = false
			}
		}
		if panel.Header == nil {
			PanelTopBar(c, func() ui.Element {
				return HeaderWith(c, panel.Title, HeaderOpt{TitleSuffix: panel.TitleSuffix}, IconButtonGroup(c, IconButtonTabAction, func() {
					if panel.Actions != nil {
						panel.Actions()
					}
					closeButton()
				}))
			})
		} else {
			// 标签栏负责底线和操作区的接缝。
			TabStrip(c, panel.Header, func() {
				if panel.Actions != nil {
					panel.Actions()
				}
				closeButton()
			})
		}
		// 2. 内容占满剩余空间并裁切。
		body := ui.Column(c).Grow(1).Shrink(1).Gap(0).Clip()
		if panel.Header != nil && !island {
			surface := t.Colors.TabActive
			if t.Style.TabStyle == TabStyleUnderline || t.Style.TabStyle == TabStylePill {
				surface = t.Colors.Editor
			}
			body.Background(surface)
		}
		body.Children(panel.Content)
	})
}

// workspaceStatusBar 绘制底部状态栏：左侧侧栏开关，右侧右 Dock 与下 Dock 的面板按钮。
func workspaceStatusBar(c *ui.Context, state *WorkspaceState, opt WorkspaceOpt) {
	t := GetTheme(c)
	StatusBar(c, func() {
		// 1. 左侧：侧栏开关，其后是应用的额外项。
		if opt.Sidebar != nil {
			title := text(c, "toggleSidebar")
			open := state.SidebarOpen
			if state.narrow {
				open = state.sidebarDrawerOpen
			}
			button := StatusButton(c.Key("workspace-sidebar-toggle"), IconPanelLeft, title, open)
			Tooltip(c, button, title)
			if button.Clicked() {
				state.ToggleSidebar()
			}
		}
		if opt.StatusLeft != nil {
			opt.StatusLeft()
		}
		ui.Spacer(c)
		// 2. 右侧：应用的额外项、右 Dock 按钮、竖分隔、下 Dock 按钮。
		if opt.StatusRight != nil {
			opt.StatusRight()
		}
		ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
			dockButtons(c, state, &state.Right, opt.RightPanels, "right")
			if len(opt.RightPanels) > 0 && len(opt.BottomPanels) > 0 {
				ContentDivider(c, DividerVertical).AlignSelf(ui.Center).Height(t.Space(4)).Margin(0, t.Space(1))
			}
			dockButtons(c, state, &state.Bottom, opt.BottomPanels, "bottom")
		})
	})
}

// dockButtons 为 Dock 的每个面板绘制状态栏按钮；正在显示的面板使用选中底色。
func dockButtons(c *ui.Context, state *WorkspaceState, dock *DockState, panels []Panel, name string) {
	for _, panel := range panels {
		button := StatusButton(c.Key("workspace-"+name+"-"+panel.ID), panel.Icon, panel.Title, state.IsPanelShown(dock, panel.ID))
		Tooltip(c, button, panel.Title)
		if button.Clicked() {
			state.TogglePanel(dock, panel.ID)
		}
	}
}

// getDrawerPanel 返回抽屉里显示的右 Dock 面板；当前面板 ID 无效时采用第一个，没有面板时返回 nil。
func getDrawerPanel(panelID string, panels []Panel) *Panel {
	for i := range panels {
		if panels[i].ID == panelID {
			return &panels[i]
		}
	}
	if len(panels) == 0 {
		return nil
	}
	return &panels[0]
}

// getActivePanel 返回 Dock 当前显示的面板；Dock 关闭或没有面板时返回 nil，当前面板 ID 无效时采用第一个面板。
func getActivePanel(dock *DockState, panels []Panel) *Panel {
	// 1. 只有打开且有面板的 Dock 才显示内容。
	if !dock.Open || len(panels) == 0 {
		return nil
	}
	for i := range panels {
		if panels[i].ID == dock.ActivePanel {
			return &panels[i]
		}
	}
	return &panels[0]
}
