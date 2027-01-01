package kit

import (
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// SheetSide 选择侧边抽屉贴靠的窗口边缘。
type SheetSide int

// 抽屉贴靠左侧或右侧。
const (
	SheetLeft SheetSide = iota
	SheetRight
)

// Sheet 创建贴靠窗口左侧或右侧的模态抽屉；点遮罩或按 Escape 关闭抽屉。
// 窗口里有 TitleBar 时抽屉和遮罩从顶栏下缘开始，顶栏和系统窗口按钮不被盖住；触控模式下同时避开系统安全区。
func Sheet(open *ui.Signal[bool], side SheetSide, width float32, content func()) {
	sheetBelow(open, side, width, nil, content)
}

// sheetBelow 按顶栏位置布置抽屉。触控窄窗中遮罩覆盖全窗，只有内容避让安全区。
func sheetBelow[W s.LengthValue](open *ui.Signal[bool], side SheetSide, width W, interactiveProgress *ui.Animated, content func(), preload ...func() bool) {
	// 1. 根据抽屉方向和安全区布置遮罩与内容。
	t, c := GetTheme(), ui.Current()
	progress := interactiveProgress
	var visible func() bool
	if progress == nil {
		if t.Touch {
			progress = touchSideSheetProgress(open)
		} else {
			progress, visible = motionProgress(open.Get, *t.Motion.Panel)
		}
	}
	if visible == nil {
		visible = func() bool { return open.Get() || !progress.Settled() || progress.Get() > 0 }
	}
	shownProgress := func() float32 { return max(0, min(1, progress.Get())) }
	resident := t.Touch && len(preload) != 0 && preload[0] != nil
	mount := visible
	if resident {
		mounted := ui.NewSignal(false)
		ui.Watch(visible, func(shown, _ bool) {
			if shown {
				mounted.Set(true)
			}
		})
		ui.Watch(func() bool { return !mounted.Get() && preload[0]() }, func(ready, _ bool) {
			if ready {
				ui.OnCleanup(c.After(150*time.Millisecond, func() { mounted.Set(true) }))
			}
		})
		mount = mounted.Get
	}
	ui.Show(mount, func() {
		ui.Overlay(func() {
			close := func() { open.Set(false) }
			back := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0))
			if resident {
				back.Hidden(func() bool { return !visible() })
			} else {
				back.OverlayShortcut(0, ui.KeyEscape, close)
			}
			edge := s.Start
			divider := dividerRight
			if side == SheetRight {
				edge = s.End
				divider = dividerLeft
			}

			safe, size := ui.Current().SafeArea(), ui.Current().Size()
			// 2. 整窗遮罩独占输入，露出的顶栏仍可点击。
			full := func() bool { return t.Touch && size.Get().Width < workspaceNarrowWidth }
			modal := ui.Untrack(full) || titleBars[ui.Current().Root()] == nil
			entered := ui.NewSignal(interactiveProgress == nil || open.Peek())
			ui.Watch(open.Get, func(isOpen, _ bool) {
				if resident && isOpen && c.FocusTakesText() {
					c.Blur()
				}
				if isOpen {
					entered.Set(true)
				}
			})
			if resident {
				ui.Watch(visible, func(shown, _ bool) {
					if !shown {
						entered.Set(false)
					}
				})
			} else if modal {
				ui.Watch(entered.Get, func(entered, _ bool) {
					if entered {
						back.Modal()
					}
				})
			}
			back.PassThrough(func() bool { return !entered.Get() })
			back.Style(s.Top(func() s.Length {
				if full() {
					return s.Offset(0)
				}
				return s.Offset(getTitleBarHeight() + safe.Get().Top)
			}), s.Bottom(func() s.Length {
				if full() {
					return s.Offset(0)
				}
				return s.Offset(safe.Get().Bottom)
			}))
			padding := s.Padding(func() s.Edges {
				if !full() {
					return s.Pad(0)
				}
				insets := safe.Get()
				if side == SheetRight {
					return s.Pad(insets.Top, insets.Right, insets.Bottom, 0)
				}
				return s.Pad(insets.Top, 0, insets.Bottom, insets.Left)
			})
			back.Style(s.Direction(s.Horizontal), s.Justify(edge), s.Align(s.Stretch))
			back.Children(func() {
				if resident {
					ui.Box().Style(s.Position(s.Absolute)).Hidden(func() bool { return !open.Get() }).
						OverlayShortcut(0, ui.KeyEscape, close).OverlayShortcut(0, ui.KeyBack, close)
				}
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(t.Colors.Scrim), ui.LiveOpacity(shownProgress)).PassThrough(func() bool { return !entered.Get() }).OnClick(close)
				panel := ui.Column().Role(ui.RoleDialog).TabStop(false).FocusRing(false)
				if interactiveProgress != nil {
					panel.IgnoreInput(func() bool { return !open.Get() })
				}
				panel.Style(s.Direction(s.Vertical), s.Gap(0), s.Width(width), s.MaxWidth(s.Percent(90)), s.Overflow(s.Clip), s.Background(t.Colors.Panel), padding)
				if t.Touch {
					shadow := t.Style.DrawerShadow
					if side == SheetRight {
						shadow.X = -shadow.X
					}
					applyPanelShadow(panel, shadow)
				} else {
					panel.DrawOver(func(p *ui.Painter, r ui.Rect) { paintDivider(p, r, divider, t.Colors.Border) })
				}
				drawerMotion(back, panel, side, open, progress, entered, shownProgress, t.Touch)
				panel.Children(content)
			})
		})
	})
}

// BottomSheet 使用原生抓手和拖动关闭行为，按内容高度展开，超过窗口的 75% 后滚动。
func BottomSheet(open *ui.Signal[bool], title string, content func()) {
	t := GetTheme()
	bottomSheet(open, title, func() {
		// 1. 滚动区按正文高度排布，空间不足时只收缩视口。
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			body := ui.Column().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Gap(0), s.NoShrink(true), s.Padding(t.Space(2), t.Metrics.SheetInset, t.Space(4)))
			if t.Touch {
				body.Focusable().FocusRing(false).AutoFocus(ui.FocusOptions{PreventScroll: true})
			}
			body.Children(func() {
				if title != "" {
					t.TextRole(ui.Text(title), TextNavTitle).Style(s.Padding(0, t.Metrics.HighlightInset, t.Space(3)), s.NoShrink(true))
				}
				content()
			})
		})
	})
}

// bottomSheet 挂载按内容撑开的底部面板，最高占窗口的 75%。
func bottomSheet(open *ui.Signal[bool], title string, content func()) {
	// 1. 由原生面板布置抓手、安全区和拖拽关闭。
	t := GetTheme()
	bottomSheetPanel(open, bottomSheetOpt{
		label: title, background: t.Colors.Raised, fitContent: true, desktop: !t.Touch,
		detents: func() []float32 { return []float32{.75} },
	}, content)
}

const activityDetailsDefaultFraction float32 = .6

// ActivityDetailsSheet 显示当前过程详情，默认固定在中档，只有长内容可拉到满档。
func ActivityDetailsSheet(open *ui.Signal[bool], label string, followEnd func() bool, content func()) {
	// 1. 以正文实测高度和标题栏位置计算停靠高度。
	t, c := GetTheme(), ui.Current()
	if !t.Touch {
		return
	}
	size, safe := c.Size(), c.SafeArea()
	contentHeight := ui.NewSignal(float32(0))
	bottomSheetPanel(open, bottomSheetOpt{
		label: label, background: t.Colors.Raised, detents: func() []float32 {
			height := size.Get().Height
			if height <= 0 {
				return []float32{activityDetailsDefaultFraction}
			}
			// 抓手和底部安全区由面板布置。
			full := 1 - (safe.Get().Top+getTitleBarHeight())/height
			medium := min(activityDetailsDefaultFraction, full)
			if full <= medium {
				return []float32{medium}
			}
			return []float32{medium, full}
		},
		upperDetentAvailable: func() bool {
			return contentHeight.Get()+bottomSheetGrabberInset+safe.Get().Bottom > activityDetailsDefaultFraction*size.Get().Height
		},
	}, func() {
		// 2. 正文复用同一个视口，只有打开时正在运行的过程从底部开始。
		scroll := ui.ScrollView().Style(s.Grow(1), s.MinHeight(0))
		if ui.Untrack(followEnd) {
			scroll.FollowEnd()
		}
		scroll.Children(func() {
			body := ui.Column().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Gap(t.Space(2)), s.NoShrink(true), s.Padding(t.Space(2), t.Metrics.SheetInset, t.Space(4)))
			bodySize := body.Size()
			ui.Watch(func() float32 { return bodySize.Get().Height }, func(height, _ float32) { contentHeight.Set(height) })
			ui.OnCleanup(func() { contentHeight.Set(0) })
			body.Children(content)
		})
	})
}

// ActivityDetailsReaderHeight 返回详情内虚拟阅读器的最大高度。
func ActivityDetailsReaderHeight() float32 {
	// 1. 从默认档扣除抓手、标题和正文留白。
	t, c := GetTheme(), ui.Current()
	return max(t.Metrics.ControlHeight, c.Size().Get().Height*activityDetailsDefaultFraction-c.SafeArea().Get().Bottom-bottomSheetGrabberInset-t.processRowHeight-t.Space(8))
}

// SheetRowTransition 为按键保留的列表行设置离场淡出与纵向收拢。
func SheetRowTransition() s.Attr {
	// 1. 行退出时缩至零高；其余行仍按自然高度排布。
	t := GetTheme()
	return s.Of(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Opacity: true}), s.Exit(s.Collapse(true), s.Opacity(0)))
}

// SheetSearch 将搜索框底色与选中行对齐，放大镜与标题对齐。
func SheetSearch(query *ui.Signal[string], opts ...SearchFieldOpt) *ui.TextInputElement {
	var input *ui.TextInputElement
	ui.Row().Style(s.NoShrink(true), s.MarginBottom(GetTheme().Space(2))).Children(func() { input = SearchField(query, opts...) })
	return input
}

// SheetSection 绘制与选项内容同列的分组标题。
func SheetSection(title string) ui.Element {
	t := GetTheme()
	return t.TextRole(ui.Text(title), TextCaption).Style(s.NoShrink(true), s.TextColor(t.Colors.TextSecondary), s.Padding(t.Space(4), t.Metrics.HighlightInset, t.Space(2)))
}

// SheetItem 在底部面板中绘制一行操作。
func SheetItem(opt ListRowOpt) ui.Element {
	t := GetTheme()
	checked := opt.Selected
	if t.Touch && checked {
		opt.Selected = false
		trailing := opt.Trailing
		opt.Trailing = func() {
			if trailing != nil {
				trailing()
			}
			slot := t.IconButtonStyle(IconButtonRow).Target
			ui.Box().Style(s.Width(slot), s.Height(min(slot, t.Metrics.RowHeight)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(IconCheck).Style(s.Width(t.Metrics.IconRow), s.Height(t.Metrics.IconRow), s.TextColor(t.Colors.Accent))
			})
		}
	}
	row := listRow(opt, false)
	if t.Touch {
		row.Checked(checked)
		end := t.Metrics.HighlightInset
		if checked || len(opt.Buttons) > 0 {
			end = 0
		}
		row.Style(s.MinHeight(t.Metrics.RowHeight), s.Padding(0, end, 0, t.Metrics.HighlightInset), s.Radius(t.Metrics.Radius), s.NoShrink(true))
	}
	return row
}

// SheetSeparator 在面板操作组之间插入带留白的分隔线。
func SheetSeparator() {
	t := GetTheme()
	Divider(DividerHorizontal).Style(s.Margin(t.Space(2), t.Metrics.HighlightInset), s.NoShrink(true))
}

// drawerMotion 只移动合成层，露出范围不越过侧栏两端。
func drawerMotion(back, panel ui.Element, side SheetSide, open *ui.Signal[bool], progress *ui.Animated, entered *ui.Signal[bool], shownProgress func() float32, touch bool) {
	c := ui.Current()
	sign := float32(-1)
	if (side == SheetRight) != (ui.Untrack(c.Direction) == ui.RightToLeft) {
		sign = 1
	}
	panel.Style(ui.LivePose(func() s.Transform { return s.Transform{XPercent: sign * 100 * (1 - shownProgress())} }))
	var start, from float32
	var active, dragged, wasOpen, canceledTouch bool
	var fingers int
	var samples dragSamples
	target := panel
	if touch {
		target = back
	}
	ui.Watch(open.Get, func(isOpen, wasOpen bool) {
		if !isOpen && wasOpen {
			active, canceledTouch = false, fingers > 0
		}
	})
	target.OnTouch(func(ev ui.Touch) {
		switch ev.Phase {
		case ui.TouchBegan:
			if fingers == 0 {
				canceledTouch = false
			}
			fingers++
			if fingers > 1 && active && dragged {
				active = false
				settleSheet(progress, sideSheetTarget(open.Peek()), 0)
			}
		case ui.TouchCanceled, ui.TouchEnded:
			fingers = max(0, fingers-1)
		}
	})
	target.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		x, now := ev.Window.X, c.Now()
		switch ev.Kind {
		case ui.PointerPress:
			wasOpen = open.Peek()
			active = ev.Button == 0 && (wasOpen || touch && entered.Peek()) && fingers <= 1 && !(canceledTouch && fingers > 0)
			start, from, dragged = x, shownProgress(), false
			samples.reset(now, ev.Time, ev.Window)
		case ui.PointerMove:
			if !active {
				return
			}
			if touch && !dragged {
				if x > start-8 && x < start+8 {
					return
				}
				from = shownProgress()
			}
			dragged = true
			samples.add(now, ev.Time, ev.Window)
			progress.Jump(max(0, min(1, from-sign*(x-start)/panel.Bounds().W)))
		case ui.PointerRelease, ui.PointerCancel:
			if !active {
				return
			}
			active = false
			v := -sign * samples.pointerVelocity(now, ev).X
			if touch {
				if dragged {
					settleSideSheet(open, progress, wasOpen, v, panel.Bounds().W)
				}
			} else if !open.Peek() || !sideSheetStaysOpen(progress.Peek(), v, .5) {
				open.Set(false)
				progress.Set(0)
			} else {
				progress.Set(1)
			}
		}
	})
}

func touchSideSheetProgress(open *ui.Signal[bool]) *ui.Animated {
	position := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if to := sideSheetTarget(isOpen); position.Target() != to {
			settleSheet(position, to, 0)
		}
	})
	return position
}

func sideSheetTarget(open bool) float32 {
	if open {
		return 1
	}
	return 0
}

func settleSideSheet(open *ui.Signal[bool], progress *ui.Animated, wasOpen bool, openingVelocity, width float32) {
	const third float32 = 1.0 / 3
	stay := sideSheetStaysOpen(progress.Peek(), openingVelocity, third)
	if wasOpen {
		stay = !sideSheetStaysOpen(1-progress.Peek(), -openingVelocity, third)
	}
	open.Set(stay)
	settleSheet(progress, sideSheetTarget(stay), openingVelocity/width)
}

// sideSheetStaysOpen 松手后侧栏是否打开？
func sideSheetStaysOpen(progress, openingVelocity, threshold float32) bool {
	if openingVelocity > 500 || openingVelocity < -500 {
		return openingVelocity > 0
	}
	return progress >= threshold
}

// settleSheet 按松手速度滑向抽屉停靠点，速度单位与 position 一致，按秒计。
func settleSheet(position *ui.Animated, target, velocity float32) {
	position.Stop()
	distance := target - position.Peek()
	if distance == 0 {
		return
	}
	duration := 280 * time.Millisecond
	// 沿用起始速度，快甩缩短时长，终点速度为零。
	rate := velocity / distance
	if rate > 0 {
		duration = time.Duration(min(duration.Seconds(), 3/float64(rate)) * float64(time.Second))
	}
	slope := rate * float32(duration.Seconds())
	position.Animate(target, ui.Animation{Duration: max(time.Nanosecond, duration), Ease: func(t float32) float32 {
		u := 1 - t
		return 1 - u*u*u/2*(1+(3-slope)*t+u*(1+(4-slope)*t))
	}})
}

// dragSamples 保存最近的拖动采样，松手时取最后约 100ms 的平均速度。
type dragSamples struct {
	points [64]dragSample
	n      int
}

type dragSample struct {
	at         time.Time
	platformMS float64
	point      ui.Point
}

func (d *dragSamples) reset(at time.Time, platformMS float64, point ui.Point) {
	d.n = 0
	d.add(at, platformMS, point)
}

func (d *dragSamples) add(at time.Time, platformMS float64, point ui.Point) {
	d.points[d.n%len(d.points)] = dragSample{at, platformMS, point}
	d.n++
}

// pointerVelocity 取消没有甩动速度，只按当前位移决定停靠位置。
func (d *dragSamples) pointerVelocity(at time.Time, ev ui.PointerEvent) ui.Point {
	if ev.Kind == ui.PointerCancel {
		return ui.Point{}
	}
	return d.releaseVelocity(at, ev.Time, ev.Window)
}

func (d *dragSamples) releaseVelocity(at time.Time, platformMS float64, point ui.Point) ui.Point {
	// 1. 纳入松手位置。优先使用同一指针的原始时间，避免宿主批量派发挤在一帧。
	first := point
	var elapsed float64
	for i := 1; i <= min(d.n, len(d.points)); i++ {
		sample := d.points[(d.n-i)%len(d.points)]
		dt := at.Sub(sample.at).Seconds()
		if platformMS > 0 && sample.platformMS > 0 {
			dt = (platformMS - sample.platformMS) / 1000
		}
		if dt > .1 {
			break
		}
		if dt > elapsed {
			first, elapsed = sample.point, dt
		}
	}
	if elapsed == 0 {
		return ui.Point{}
	}
	return ui.Point{X: (point.X - first.X) / float32(elapsed), Y: (point.Y - first.Y) / float32(elapsed)}
}
