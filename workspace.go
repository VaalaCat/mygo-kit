package kit

import (
	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Panel 是 Dock 里的一个面板；同一 Dock 同时只显示一个。
type Panel struct {
	OnTitleClick func() // 在抽屉标题后显示下拉箭头。
	ID           string
	Title        string
	TitleSuffix  string // 只在标题栏显示，不改变状态栏按钮名。
	Icon         *ui.SVG
	Content      func()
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

	sidebarDrawerOpen, rightDrawerOpen *ui.Signal[bool]
	sidebarProgress, rightProgress     *ui.Animated
	narrow                             *ui.Memo[bool]
	layoutChanged                      *ui.Signal[struct{}]
}

// WorkspaceOpt 指定各区域内容；nil 的区域不显示。
type WorkspaceOpt struct {
	Navigation                   func() // 触控顶栏内容，替代桌面 TitleBar。
	Title                        string // 默认触控导航栏标题。
	OnNavigate, OnTitleClick     func()
	SidebarHeader, SidebarFooter func()
	Grouped                      func() bool // 分组表单显示期间，主区的顶栏和安全区跟随分组画布。
	Settings                     func() bool // 设置显示期间使用设置页的独立表面。
	TitleBar                     func()      // 顶栏左侧内容（窗口按钮避让由 Workspace 处理）
	Sidebar                      func()
	SidebarPreload               func() bool // 触控窄窗口在列表加载后预挂左侧栏。
	Center                       func()
	// TabbedCenter 返回中心区是否由标签组绘制浮卡；未提供时由工作台绘制。
	TabbedCenter func() bool
	RightPanels  []Panel
	BottomPanels []Panel
	StatusLeft   func() // 状态栏左侧额外项，排在侧栏开关之后
	StatusRight  func() // 状态栏右侧额外项，排在面板按钮之前
	PanelsLabel  string // 状态栏折叠后用于打开面板菜单。
}

// 工作台默认尺寸与窄窗口阈值；尺寸为零时采用默认值。
const (
	workspaceDefaultSidebarWidth = 240
	workspaceDefaultRightSize    = 360
	workspaceDefaultBottomSize   = 240
	workspaceNarrowWidth         = 900
	workspaceIslandGap           = 8
	workspaceDrawerMaxWidth      = 340
	workspaceDrawerWidthRatio    = .84
)

// Workspace 绘制顶栏、侧栏、中间区、右 Dock、下 Dock 和状态栏；拖动分隔线后把新尺寸写回 state。
func Workspace(state *WorkspaceState, opt WorkspaceOpt) ui.Element {
	// 宽屏常驻分栏瞬切，窄屏抽屉由面板档接管。
	// 1. 尺寸为零时采用默认值；窄窗口里侧栏和右 Dock 改用抽屉。
	c := ui.Current()
	t := GetTheme()
	if state.SidebarWidth == 0 {
		state.SidebarWidth = workspaceDefaultSidebarWidth
	}
	if state.Right.Size == 0 {
		state.Right.Size = workspaceDefaultRightSize
	}
	if state.Bottom.Size == 0 {
		state.Bottom.Size = workspaceDefaultBottomSize
	}
	size := c.Size()
	state.narrow = ui.NewMemo(func() bool { return size.Get().Width < workspaceNarrowWidth })
	state.sidebarDrawerOpen, state.rightDrawerOpen = ui.NewSignal(false), ui.NewSignal(false)
	if t.Touch {
		state.sidebarProgress = touchSideSheetProgress(state.sidebarDrawerOpen)
		state.rightProgress = touchSideSheetProgress(state.rightDrawerOpen)
	}
	state.layoutChanged = ui.NewSignal(struct{}{})
	ui.Watch(state.narrow.Get, func(narrow, _ bool) {
		if !narrow {
			state.sidebarDrawerOpen.Set(false)
			state.rightDrawerOpen.Set(false)
		}
	})
	// 2. 计算画布外距、底栏和两侧分割槽占用的空间。
	island := t.Style.WorkspaceStyle == WorkspaceStyleIsland
	showStatus := t.Style.ChromeStyle != ChromeStyleMinimal
	var gap float32
	background := t.Colors.Canvas
	if island {
		gap = workspaceIslandGap
		background = t.Colors.Window
	}
	sidebarWidth := ui.NewSignal(state.SidebarWidth)
	ui.Watch(sidebarWidth.Get, func(width, _ float32) { state.SidebarWidth = width })
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Background(background))
	canvas := func() style.Color {
		return workspacePageColor(t, opt, background)
	}
	if t.Touch {
		safe := c.SafeArea()
		// 把分栏裁剪边界延伸到窗口底边，非滚动内容仍由各列的内距避让系统栏。
		root.Style(style.Background(canvas), style.NoShrink(true), style.Height(func() style.Length { return style.Px(size.Get().Height - safe.Get().Top) }))
		ui.Effect(func() {
			safe.Get()
			canvas()
			sidebarWidth.Get()
			state.layoutChanged.Get()
			state.narrow.Get()
			root.Repaint()
		})
		root.Draw(func(p *ui.Painter, r ui.Rect) {
			insets := safe.Peek()
			p.Fill(ui.Rect{X: r.X, Y: r.Y - insets.Top, W: r.W, H: insets.Top}, ui.Untrack(canvas), 0)

			if opt.Sidebar != nil && state.SidebarOpen && !state.narrow.Peek() {
				width := min(max(sidebarWidth.Peek(), defaultSplitMinimum), r.W-defaultSplitMinimum)
				strip := ui.Rect{X: r.X, Y: r.Y - insets.Top, W: width, H: insets.Top}
				if c.Direction() == ui.RightToLeft {
					strip.X += r.W - width
				}
				p.Fill(strip, workspaceSidebarColor(t, opt, t.Colors.Panel), 0)
				if gap == 0 {
					if c.Direction() != ui.RightToLeft {
						strip.X += width
					}
					paintDivider(p, strip, dividerLeft, t.Colors.Border)
				}
			}
		})
	}
	if t.Touch && opt.SidebarPreload != nil && opt.Sidebar != nil {
		root.AccessHidden(state.sidebarDrawerOpen.Get)
	}
	root.Children(func() {
		if opt.TitleBar != nil && !t.Touch {
			TitleBar(opt.TitleBar)
			if !island {
				Divider(DividerHorizontal)
			}
		}
		// 3. 主体左侧是侧栏，右侧自上而下是「中间区 + 右 Dock」和下 Dock。
		body := ui.Column().Style(style.Grow(1), style.Shrink(1), style.Gap(0))
		if !t.Touch {
			body.Style(style.Padding(gap))
		}
		main := func() {
			if !t.Touch {
				workspaceMain(t, state, opt, gap)
				return
			}
			// 触控顶栏只属于主内容列，左栏与它从同一安全区上缘开始。
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0)).Children(func() {
				header := opt.Navigation
				if header == nil && (opt.OnNavigate != nil || opt.OnTitleClick != nil || opt.Title != "") {
					header = func() {
						nav := NavBarOpt{Title: opt.Title, OnTitleClick: opt.OnTitleClick}
						if opt.OnNavigate != nil {
							nav.Leading = &IconAction{Icon: IconMenu, Label: text("toggleSidebar"), OnClick: opt.OnNavigate}
						}
						NavBar(nav)
					}
				}
				if header == nil {
					header = opt.TitleBar
				}
				top := gap
				if header != nil {
					top += t.Metrics.HeaderHeight
					bar := TitleBar(header).Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.ZIndex(1), style.Background(style.Transparent)).PassThrough(true)
					registerFloatingBar(bar, gap)
					ui.Effect(func() { canvas(); bar.Repaint() })
					bar.Draw(func(p *ui.Painter, r ui.Rect) {
						bg := ui.Untrack(canvas)
						p.FillGradient(r, ui.LinearGradient{From: bg, To: bg.Alpha(0), Angle: 180, Start: (r.H - t.Space(4)) / r.H, End: 1}, 0)
					})
					if opt.Navigation != nil || opt.OnNavigate != nil || opt.OnTitleClick != nil || opt.Title != "" {
						bar.Style(style.PaddingEnd(0))
					}
				}
				ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(func() style.Edges {
					bottom := gap
					if c.SafeArea().Get().Bottom > 0 {
						bottom = 0
					}
					return style.Pad(top, gap, bottom)
				})).Children(func() { workspaceMain(t, state, opt, gap) })
			})
		}
		body.Children(func() {
			ui.Show(func() bool {
				state.layoutChanged.Get()
				return opt.Sidebar != nil && state.SidebarOpen && !state.narrow.Get()
			}, func() {
				splitPanels(sidebarWidth, SplitRow, splitLeading, defaultSplitMinimum, gap, func() {
					sidebar := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(func() style.Color { return workspaceSidebarColor(t, opt, t.Colors.Panel) }))
					if island && !t.Touch {
						sidebar.Style(style.Padding(0, t.Space(1)), style.Background(t.Colors.Window), style.Overflow(style.Clip))
					}
					workspaceBottomInset(sidebar)
					sidebar.Children(func() { workspaceSidebar(t, opt) })
				}, main).Style(style.Grow(1))
			}, main)
		})
		if showStatus {
			if !island {
				Divider(DividerHorizontal)
			}
			workspaceStatusBar(state, opt)
		}
	})
	// 4. 窄窗口里侧栏和右 Dock 是临时抽屉，开关不写回 state，变宽后恢复原布局；抽屉从顶栏下缘开始，没有顶栏时铺满窗口。
	ui.Show(state.narrow, func() {

		if opt.Sidebar != nil {
			drawerWidth := func() float32 {
				if t.Touch {
					return min(workspaceDrawerMaxWidth, size.Get().Width*workspaceDrawerWidthRatio)
				}
				return state.SidebarWidth
			}
			sheetBelow(state.sidebarDrawerOpen, SheetLeft, drawerWidth, state.sidebarProgress, func() {
				sidebar := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
				if island {
					sidebar.Style(style.Padding(0, t.Space(3)))
					if !t.Touch {
						sidebar.Style(style.Background(t.Colors.Window))
					}
				}

				sidebar.Children(func() { workspaceSidebar(t, opt) })
			}, opt.SidebarPreload)
		}
		if len(opt.RightPanels) > 0 {
			sheetBelow(state.rightDrawerOpen, SheetRight, state.Right.Size, state.rightProgress, func() {
				ui.DynamicOn(func() string { state.layoutChanged.Get(); return state.Right.ActivePanel }, func(id string) {
					dockView(func() { state.rightDrawerOpen.Set(false) }, getDockPanel(id, opt.RightPanels), IconPanelRightClose, false, t.Touch)
				})
			})
		}
	})
	return root
}

// IsNarrow 当前窗口是否以抽屉显示侧栏和右 Dock？
func (s *WorkspaceState) IsNarrow() bool { return s.narrow != nil && s.narrow.Get() }

// TrackSideSheetSwipe 在可横拖的阅读区接入触控侧栏。
func (s *WorkspaceState) TrackSideSheetSwipe(reading ui.Element) {
	// 1. 只在触屏窄工作台启用，使用框架的主轴与滚动分派。
	t, c := GetTheme(), ui.Current()
	if !t.Touch || s.narrow == nil {
		return
	}
	const edgeInset float32 = 24
	size := c.Size()
	var start, from, sign, width float32
	var progress *ui.Animated
	var open *ui.Signal[bool]
	var samples dragSamples
	var candidate bool
	resetPreview := func() {
		candidate = false
		if progress != nil {
			if !open.Peek() {
				progress.Jump(0)
			}
			progress = nil
		}
	}
	// 尺寸改变后旧手指的起点不再对应当前阅读区。
	ui.Watch(size.Get, func(next, previous ui.Size) {
		if next.Width != previous.Width || next.Height != previous.Height {
			resetPreview()
		}
	})
	// 手机宿主会取消主指针；WASM 宿主只忽略附加指针，仍需在这里中止侧栏预览。
	var fingers int
	reading.OnTouch(func(ev ui.Touch) {
		switch ev.Phase {
		case ui.TouchBegan:
			fingers++
			if fingers > 1 {
				candidate = false
				if progress != nil {
					settleSheet(progress, 0, 0)
					progress = nil
				}
			}
		case ui.TouchCanceled, ui.TouchEnded:
			fingers = max(0, fingers-1)
		}
	})
	ui.OnCleanup(resetPreview)
	reading.DragAxis(style.Horizontal).OnPointer(func(event ui.PointerEvent) {
		x, now := event.Window.X, c.Now()
		switch event.Kind {
		case ui.PointerPress:
			// 2. 预览中不开启模态输入；原手指仍交给同一阅读区。
			candidate = event.Pointer == ui.PointerTouch && fingers <= 1 && s.IsNarrow() &&
				!s.sidebarDrawerOpen.Peek() && !s.rightDrawerOpen.Peek() &&
				x > edgeInset && x < ui.Untrack(size.Get).Width-edgeInset
			start = x
			samples.reset(now, event.Time, event.Window)
		case ui.PointerMove:
			if !candidate {
				return
			}
			if progress == nil {
				if x == start {
					return
				}
				leftward := (x < start) != (ui.Untrack(c.Direction) == ui.RightToLeft)
				// 退场仍露着哪一侧，就接住哪一侧，不按方向另开面板。
				if s.rightProgress.Peek() > 0 || s.sidebarProgress.Peek() > 0 {
					leftward = s.rightProgress.Peek() > s.sidebarProgress.Peek()
				}
				sign = 1
				if leftward {
					sign = -1
					progress, open, width = s.rightProgress, s.rightDrawerOpen, min(s.Right.Size, ui.Untrack(size.Get).Width*.9)
				} else {
					progress, open = s.sidebarProgress, s.sidebarDrawerOpen
					width = min(workspaceDrawerMaxWidth, ui.Untrack(size.Get).Width*workspaceDrawerWidthRatio)
				}
				if ui.Untrack(c.Direction) == ui.RightToLeft {
					sign = -sign
				}
				from = progress.Peek()
			}
			samples.add(now, event.Time, event.Window)
			progress.Jump(max(0, min(1, from+sign*(x-start)/width)))
		case ui.PointerRelease, ui.PointerCancel:
			// 3. 复用侧栏松手判定，确认打开后才启用遮罩输入。
			candidate = false
			if progress == nil {
				return
			}
			settleSideSheet(open, progress, false, sign*samples.pointerVelocity(now, event).X, width)
			progress = nil
		}
	})
}

// signalLayoutChanged 通知已挂载的工作台更新布局。
func (s *WorkspaceState) signalLayoutChanged() {
	if s.layoutChanged != nil {
		s.layoutChanged.Notify()
	}
}

// ToggleSidebar 切换侧栏或窄窗口里的侧栏抽屉。
func (s *WorkspaceState) ToggleSidebar() {
	if s.IsNarrow() {
		s.rightDrawerOpen.Set(false)
		s.sidebarDrawerOpen.Set(!s.sidebarDrawerOpen.Peek())
		return
	}
	s.SidebarOpen = !s.SidebarOpen
	s.signalLayoutChanged()
}

// ShowSidebar 显示侧栏或窄窗口里的侧栏抽屉。
func (s *WorkspaceState) ShowSidebar() {
	if s.IsNarrow() {
		s.rightDrawerOpen.Set(false)
		s.sidebarDrawerOpen.Set(true)
		return
	}
	s.SidebarOpen = true
	s.signalLayoutChanged()
}

// CloseSidebarDrawer 收起窄窗口的临时抽屉，不改变常驻侧栏的显示状态。
func (s *WorkspaceState) CloseSidebarDrawer() {
	if s.IsNarrow() {
		s.sidebarDrawerOpen.Set(false)
	}
}

// ToggleDock 切换 Dock 或窄窗口里的右抽屉。
func (s *WorkspaceState) ToggleDock(dock *DockState) {
	if s.IsNarrow() && dock == &s.Right {
		s.sidebarDrawerOpen.Set(false)
		s.rightDrawerOpen.Set(!s.rightDrawerOpen.Peek())
		return
	}
	dock.Open = !dock.Open
	s.signalLayoutChanged()
}

// ShowPanel 打开指定面板，窄窗口的右抽屉不改写宽窗开关。
func (s *WorkspaceState) ShowPanel(dock *DockState, panelID string) {
	dock.ActivePanel = panelID
	if s.IsNarrow() && dock == &s.Right {
		s.sidebarDrawerOpen.Set(false)
		s.rightDrawerOpen.Set(true)
	} else {
		dock.Open = true
	}
	s.signalLayoutChanged()
}

// TogglePanel 显示指定面板，重复选择时关闭。
func (s *WorkspaceState) TogglePanel(dock *DockState, panelID string) {
	if s.IsPanelShown(dock, panelID) {
		s.ToggleDock(dock)
		return
	}
	s.ShowPanel(dock, panelID)
}

// IsPanelShown 指定面板当前是否以 Dock 或抽屉显示？
func (s *WorkspaceState) IsPanelShown(dock *DockState, panelID string) bool {
	if s.layoutChanged != nil {
		s.layoutChanged.Get()
	}
	if s.IsNarrow() && dock == &s.Right {
		return s.rightDrawerOpen.Get() && dock.ActivePanel == panelID
	}
	return dock.Open && dock.ActivePanel == panelID
}

// floatingBars 只登记触控主内容列的浮动导航栏，位置直接读取布局结果。
var floatingBars = map[ui.Element]map[ui.Element]float32{}

func registerFloatingBar(bar ui.Element, gap float32) {
	root := ui.Current().Root()
	bars := floatingBars[root]
	if bars == nil {
		bars = map[ui.Element]float32{}
		floatingBars[root] = bars
	}
	bars[bar] = gap
	ui.OnCleanup(func() {
		delete(bars, bar)
		if len(bars) == 0 {
			delete(floatingBars, root)
		}
	})
}

// floatingBarInset 将视口延伸到栏顶，但正文只避让栏高，不重复保留浮卡间距。
func floatingBarInset(slot ui.Element) (margin, padding func() float32) {
	root := ui.Current().Root()
	size := slot.Size()
	type inset struct{ gap, height float32 }
	overlap := ui.NewMemo(func() inset {
		size.Get()
		r := slot.LayoutBounds()
		for bar, gap := range floatingBars[root] {
			bar.Size().Get()
			b := bar.LayoutBounds()
			delta := r.Y - b.Y - b.H - gap
			if delta > -.5 && delta < .5 && r.X < b.X+b.W && r.X+r.W > b.X {
				return inset{gap, b.H}
			}
		}
		return inset{}
	})
	return func() float32 { v := overlap.Get(); return -v.height - v.gap }, func() float32 { return overlap.Get().height }
}

// workspaceBottomInset 只避让本列与系统底栏或键盘重叠的部分，抽屉由 Sheet 处理。
func workspaceBottomInset(column ui.Element) {
	if !GetTheme().Touch {
		return
	}
	c := ui.Current()
	safe, window, size := c.SafeArea(), c.Size(), column.Size()
	column.Style(style.PaddingBottom(func() float32 {
		// SafeArea.Bottom 已包含键盘；拖动分隔条时按列的实际布局重新计算。
		height := size.Get().Height
		distance := window.Get().Height - column.Bounds().Y - height
		return max(0, safe.Get().Bottom-distance)
	}))
}

// workspacePageColor 为设置主区和安全区选用同一底色。
func workspacePageColor(t Theme, opt WorkspaceOpt, fallback style.Color) style.Color {
	if opt.Settings != nil && opt.Settings() {
		return t.settingsPage
	}
	if t.Touch && opt.Grouped != nil && opt.Grouped() {
		return t.Colors.Grouped
	}
	return fallback
}

// workspaceSidebarColor 只在一体式设置导航中延续页面底色。
func workspaceSidebarColor(t Theme, opt WorkspaceOpt, fallback style.Color) style.Color {
	if t.Style.WorkspaceStyle != WorkspaceStyleIsland && opt.Settings != nil && opt.Settings() {
		return t.settingsPage
	}
	return fallback
}

// workspaceMain 绘制中间区、右 Dock 和下 Dock。
func workspaceMain(t Theme, state *WorkspaceState, opt WorkspaceOpt, gap float32) {
	// 1. 宽窗口的右 Dock 和中间区并排。
	bottomOpen := func() bool { state.layoutChanged.Get(); return state.Bottom.Open && len(opt.BottomPanels) > 0 }
	center := func() {
		canvas := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(func() style.Color {
			return workspacePageColor(t, opt, t.Colors.Canvas)
		}))
		workspaceBottomInset(canvas)
		if gap > 0 {
			frameless := opt.TabbedCenter
			grouped := func() bool {
				return state.narrow.Get() && (opt.Settings != nil && opt.Settings() || opt.Grouped != nil && opt.Grouped())
			}
			if t.Touch && (opt.Settings != nil || opt.Grouped != nil) {
				frameless = func() bool { return grouped() || opt.TabbedCenter != nil && opt.TabbedCenter() }
			}
			styleWorkspaceIsland(canvas, t, frameless)
			if t.Touch {
				canvas.Style(style.Overflow(style.ClipX))
			}
			if t.Touch && (opt.Settings != nil || opt.Grouped != nil) {
				canvas.Style(style.Dynamic(func() style.Attr {
					if grouped() {
						return style.Background(workspacePageColor(t, opt, t.Colors.Canvas))
					}
					return style.Attr{}
				}))
			}
		}
		if opt.Center != nil {
			canvas.Children(opt.Center)
		}
	}
	top := func() {
		ui.Show(func() bool {
			state.layoutChanged.Get()
			return !state.narrow.Get() && state.Right.Open && len(opt.RightPanels) > 0
		}, func() {
			workspaceDockSplit(state, &state.Right, opt.RightPanels, SplitRow, gap, center)
		}, center)
	}
	// 2. 下 Dock 横跨中间区和右 Dock。
	ui.Show(bottomOpen, func() {
		workspaceDockSplit(state, &state.Bottom, opt.BottomPanels, SplitColumn, gap, top)
	}, top)
}

// workspaceDockSplit 固定末端 Dock 的尺寸，中心区占据剩余空间。
func workspaceDockSplit(state *WorkspaceState, dock *DockState, panels []Panel, direction SplitDirection, gap float32, first func()) {
	// 1. 切换面板时只替换 Dock 内容。
	length := ui.NewSignal(dock.Size)
	icon := IconPanelRightClose
	if direction == SplitColumn {
		icon = IconPanelBottomClose
	}
	splitPanels(length, direction, splitTrailing, defaultSplitMinimum, gap, first, func() {
		ui.DynamicOn(func() string { state.layoutChanged.Get(); return dock.ActivePanel }, func(id string) {
			body := dockView(func() { state.ToggleDock(dock) }, getDockPanel(id, panels), icon, gap > 0, direction == SplitRow && GetTheme().Touch)
			workspaceBottomInset(body)
		})
	}).Style(style.Grow(1))
	// 2. 拖动分隔柄时保存 Dock 尺寸。
	ui.Watch(length.Get, func(value, _ float32) { dock.Size = value })
}

// styleWorkspaceIsland 为浮动面板绘制阴影、裁切内容，再叠加圆角细边。
func styleWorkspaceIsland(view ui.Element, t Theme, tabbed func() bool) {
	// 1. 标签组自绘外框时，中心区只保留画布背景。
	radius := t.Metrics.RadiusLarge
	shadow := t.Style.IslandShadow
	frame := style.Of(style.Radius(radius), style.Shadow(style.BoxShadow{X: shadow.X, Y: shadow.Y, Blur: shadow.Blur, Spread: shadow.Spread, Color: shadow.Color}), style.Overflow(style.Clip))
	var group *ui.Memo[bool]
	if tabbed == nil {
		view.Style(frame)
	} else {
		group = ui.NewMemo(tabbed)
		view.Style(style.Dynamic(func() style.Attr {
			if group.Get() {
				return style.Background(t.Colors.Window)
			}
			return frame
		}))
	}
	// 2. 内容绘制后在卡片内侧描边。
	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if group == nil || !group.Peek() {
			p.Border(r, t.Colors.BorderVariant, 1, radius)
		}
	})
}

// dockView 绘制 Dock 顶部的面板标题栏和面板内容；关闭按钮图标取 panel.CloseIcon，为空时用 dockCloseIcon（跟随 Dock 所在边）。
func dockView(closeDock func(), panel Panel, dockCloseIcon *ui.SVG, island, drawer bool) (body ui.Element) {
	// 1. 标题栏与侧栏、中间区的标题栏同高同字号，底线连成一条；面板自带标题栏内容时替换标题文字。
	t := GetTheme()
	dock := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Background(t.Colors.Panel))
	if island {
		styleWorkspaceIsland(dock, t, nil)
	}
	dock.Children(func() {
		closeIcon := dockCloseIcon
		if panel.CloseIcon != nil {
			closeIcon = panel.CloseIcon
		}
		closeButton := func() {
			IconButtonWith(closeIcon, text("close"), IconButtonOpt{Size: IconButtonToolbar, Tooltip: text("close")}).OnClick(closeDock)
		}
		if drawer {
			navBar(NavBarOpt{Title: panel.Title, Subtitle: panel.TitleSuffix, OnClose: closeDock, OnTitleClick: panel.OnTitleClick}, panel.Actions)
			if panel.Header != nil {
				TabStrip(panel.Header, TabStripOpt{})
			}
		} else if panel.Header == nil {
			header := func() ui.Element {
				return HeaderWith(panel.Title, HeaderOpt{TitleSuffix: panel.TitleSuffix}, func() {
					if panel.Actions != nil {
						panel.Actions()
					}
					closeButton()
				})
			}
			PanelTopBar(header)
		} else {
			// 自定义标题栏只布置标题和操作，外框由 Dock 统一绘制。
			TabStrip(panel.Header, TabStripOpt{Actions: func() {
				if panel.Actions != nil {
					panel.Actions()
				}
				closeButton()
			}})
		}
		// 2. 内容占满剩余空间并裁切。
		body = ui.Column().Style(style.Grow(1), style.Shrink(1), style.Gap(0), style.Overflow(style.Clip))
		if panel.Header != nil && !island {
			surface := t.Colors.TabActive
			if t.Style.TabStyle == TabStyleUnderline || t.Style.TabStyle == TabStylePill {
				surface = t.Colors.Canvas
			}
			body.Style(style.Background(surface))
		}
		if panel.Content != nil {
			body.Children(panel.Content)
		}
	})
	return body
}

// CompactWorkspaceChrome 当前桌面窗口需要折叠低频的工作台操作吗？
func CompactWorkspaceChrome() func() bool {
	size, touch := ui.Current().Size(), GetTheme().Touch
	return func() bool { return !touch && size.Get().Width < 480 }
}

// IsCompactConversationPane 对话栏是否太矮，需要把根会话工具条并入标签行？
func IsCompactConversationPane(pane ui.Element) func() bool {
	const minimumSeparateToolbarPaneHeight = 240
	size, touch := pane.Size(), GetTheme().Touch
	return func() bool {
		height := size.Get().Height
		return !touch && height > 0 && height < minimumSeparateToolbarPaneHeight
	}
}

// workspaceStatusBar 绘制底部状态栏：左侧侧栏开关，右侧右 Dock 与下 Dock 的面板按钮。
func workspaceStatusBar(state *WorkspaceState, opt WorkspaceOpt) {
	t := GetTheme()
	compact := CompactWorkspaceChrome()
	StatusBar(func() {
		// 1. 左侧：侧栏开关，其后是应用的额外项。
		if opt.Sidebar != nil {
			title := text("toggleSidebar")
			ui.DynamicOn(func() bool {
				state.layoutChanged.Get()
				if state.narrow.Get() {
					return state.sidebarDrawerOpen.Get()
				}
				return state.SidebarOpen
			}, func(open bool) {
				button := StatusButton(IconPanelLeft, title, open).OnClick(state.ToggleSidebar)
				Tooltip(button, title)
			})
		}
		if opt.StatusLeft != nil {
			opt.StatusLeft()
		}
		ui.Spacer()
		// 2. 右侧：应用的额外项、右 Dock 按钮、竖分隔、下 Dock 按钮。
		if opt.StatusRight != nil {
			opt.StatusRight()
		}
		ui.Show(compact, func() {
			var items []MenuItem
			for _, group := range []struct {
				dock   *DockState
				panels []Panel
			}{{&state.Right, opt.RightPanels}, {&state.Bottom, opt.BottomPanels}} {
				for _, panel := range group.panels {
					items = append(items, MenuItem{Title: panel.Title, Icon: panel.Icon, OnSelect: func() { state.TogglePanel(group.dock, panel.ID) }})
				}
			}
			if len(items) > 0 {
				label := opt.PanelsLabel
				if label == "" {
					label = "Panels"
				}
				MenuButton(Tooltip(StatusButton(IconEllipsis, label, false), label), items)
			}
		}, func() {
			ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
				dockButtons(state, &state.Right, opt.RightPanels)
				if len(opt.RightPanels) > 0 && len(opt.BottomPanels) > 0 {
					ContentDivider(DividerVertical).Style(style.AlignSelf(style.Center), style.Height(t.Space(4)), style.Margin(0, t.Space(1)))
				}
				dockButtons(state, &state.Bottom, opt.BottomPanels)
			})
		})
	})
}

// dockButtons 为 Dock 的每个面板绘制状态栏按钮；正在显示的面板使用选中底色。
func dockButtons(state *WorkspaceState, dock *DockState, panels []Panel) {
	for _, panel := range panels {
		ui.DynamicOn(func() bool { return state.IsPanelShown(dock, panel.ID) }, func(open bool) {
			button := StatusButton(panel.Icon, panel.Title, open).OnClick(func() { state.TogglePanel(dock, panel.ID) })
			Tooltip(button, panel.Title)
		})
	}
}

// getDockPanel 从已打开的 Dock 中选择面板；保存的 ID 无效时使用第一个。
func getDockPanel(panelID string, panels []Panel) Panel {
	for i := range panels {
		if panels[i].ID == panelID {
			return panels[i]
		}
	}
	return panels[0]
}

// workspaceSidebar 将头尾固定在侧栏两端，正文拥有独立阅读区域。
func workspaceSidebar(t Theme, opt WorkspaceOpt) {
	if opt.SidebarHeader == nil && opt.SidebarFooter == nil {
		opt.Sidebar()
		return
	}
	island := t.Style.WorkspaceStyle == WorkspaceStyleIsland
	if opt.SidebarHeader != nil {
		header := func() ui.Element {
			return ui.Row().Style(style.Gap(0), style.Align(style.Center), style.NoShrink(true)).Children(opt.SidebarHeader)
		}
		switch {
		case t.Touch:
			header().Style(style.Height(t.Metrics.HeaderHeight), style.PaddingStart(t.Metrics.NavInset))
		case island:
			header().Style(style.Height(t.Metrics.TabBarHeight))
		default:
			PanelTopBar(header)
		}
	}
	ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinHeight(0), style.Gap(0)).Children(opt.Sidebar)
	if opt.SidebarFooter == nil || t.Style.ChromeStyle != ChromeStyleMinimal {
		return
	}
	m := t.Metrics
	footer := ui.Row().Style(style.NoShrink(true), style.Height(m.SidebarFooterHeight), style.Align(style.Center), style.Gap(m.ActionGap), style.Padding(0, m.RowActionInset, 0, m.SidebarFooterStart))
	if t.Touch || !island {
		footer.Style(style.BorderWidth(1, 0, 0, 0), style.BorderColor(t.Colors.BorderVariant))
	}
	footer.Children(opt.SidebarFooter)
}

// Sidebar 在需要独立切换设置导航和工作区目录时，仅给目录添加固定头尾。
func Sidebar(header, body, footer func()) ui.Element {
	t := GetTheme()
	return ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0)).Children(func() { workspaceSidebar(t, WorkspaceOpt{SidebarHeader: header, Sidebar: body, SidebarFooter: footer}) })
}
