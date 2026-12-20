package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/VaalaCat/mygo/ui/mobile"
	"time"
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
	sheetBelow(open, side, width, content)
}

// sheetBelow 按顶栏位置布置抽屉。触控窄窗中遮罩覆盖全窗，只有内容避让安全区。
func sheetBelow[W s.LengthValue](open *ui.Signal[bool], side SheetSide, width W, content func()) {
	// 1. 根据抽屉方向和安全区布置遮罩与内容。
	t := GetTheme()
	progress, visible := motionProgress(open.Get, *t.Motion.Panel)
	ui.Show(visible, func() {
		ui.Overlay(func() {
			close := func() { open.Set(false) }
			back := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0)).OverlayShortcut(0, ui.KeyEscape, close)
			edge := s.Start
			divider := dividerRight
			if side == SheetRight {
				edge = s.End
				divider = dividerLeft
			}

			safe, size := ui.Current().SafeArea(), ui.Current().Size()
			// 2. 整窗遮罩独占输入，露出的顶栏仍可点击。
			full := func() bool { return t.Touch && size.Get().Width < workspaceNarrowWidth }
			if ui.Untrack(full) || titleBars[ui.Current().Root()] == nil {
				back.Modal()
			}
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
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(t.Colors.Scrim), ui.LiveOpacity(progress)).OnClick(close)
				panel := ui.Column().Role(ui.RoleDialog).TabStop(false).FocusRing(false)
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
				drawerMotion(panel, side, open, progress, t)
				panel.Children(content)
			})
		})
	})
}

// BottomSheet 使用原生抓手和拖动关闭行为，按内容高度展开，超过窗口的 75% 后滚动。
func BottomSheet(open *ui.Signal[bool], title string, content func()) {
	t := GetTheme()
	measuredSheet(open, title, func(measure func(ui.Element)) {
		// 1. 滚动区按正文高度排布，空间不足时只收缩视口。
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			body := ui.Column().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Gap(0), s.NoShrink(true), s.Padding(t.Space(2), t.Metrics.SheetInset, t.Space(4)))
			if t.Touch {
				body.Focusable().FocusRing(false).AutoFocus(ui.FocusOptions{PreventScroll: true})
			}
			measure(body)

			body.Children(func() {
				if title != "" {
					t.TextRole(ui.Text(title), TextNavTitle).Style(s.Padding(0, t.Metrics.HighlightInset, t.Space(3)), s.NoShrink(true))
				}
				content()
			})
		})
	})
}

// measuredSheet 汇总固定区与滚动正文的自然高度，统一处理原生拖回与安全区。
func measuredSheet(open *ui.Signal[bool], title string, build func(measure func(ui.Element))) {
	// 1. 原生面板负责底部安全区和抓手，内容高度由布局引擎测量。
	t := GetTheme()
	c := ui.Current()
	size, safe := c.Size(), c.SafeArea()
	height := ui.NewAnimated(0, *t.Motion.Panel)
	const nativeGrabberHeight = 5 + 12 // mobile.Sheet 的抓手与下方留白。
	mobile.Sheet(open, mobile.SheetOptions{Label: title, Background: t.Colors.Raised, DetentsFunc: func() []float32 {
		return []float32{min(.75, max(1, height.Get())/max(1, size.Get().Height))}
	}}, func() {
		// 2. 面板收缩时，空出的高度留在标题上方，正文和页脚一起贴底。
		ui.Spacer()
		var parts []func() ui.Size
		build(func(el ui.Element) { parts = append(parts, el.Size().Get) })
		// 3. 首次布局直接使用封顶后的高度，之后只对可见高度的变化做过渡。
		ui.Watch(func() float32 {
			var h float32
			for _, part := range parts {
				h += part().Height
			}
			if h == 0 {
				return 0
			}
			return min(h+nativeGrabberHeight+safe.Get().Bottom, .75*size.Get().Height)
		}, func(h, previous float32) {
			if previous == 0 {
				height.Jump(h)
				height.Stop() // 首次测高不向后续调整传递拖动速度。
				return
			}
			height.Set(h)
		})
		ui.OnCleanup(func() { height.Jump(0) })
	})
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

// drawerMotion 只移动合成层；弹簧越过终点时由外侧出血填补缝隙。
func drawerMotion(panel ui.Element, side SheetSide, open *ui.Signal[bool], progress *ui.Animated, t Theme) {
	c := ui.Current()
	sign := float32(-1)
	if (side == SheetRight) != (ui.Untrack(c.Direction) == ui.RightToLeft) {
		sign = 1
	}
	panel.Style(ui.LivePose(func() s.Transform { return s.Transform{XPercent: sign * 100 * (1 - progress.Get())} }))
	bleed := t.Space(6)
	panel.Draw(func(p *ui.Painter, r ui.Rect) {
		if sign < 0 {
			r.X -= bleed
		} else {
			r.X += r.W
		}
		r.W = bleed
		p.Fill(r, t.Colors.Panel, 0)
	})
	var start, from, last, velocity float32
	var active bool
	var at time.Time
	panel.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		x := ev.Window.X
		now := c.Now()
		switch ev.Kind {
		case ui.PointerPress:
			active = ev.Button == 0 && open.Peek()
			if !active {
				return
			}
			start, from, last, at, velocity = x, progress.Peek(), x, now, 0
		case ui.PointerMove:
			if !active {
				return
			}
			if dt := now.Sub(at); dt > 0 {
				velocity = sign * (x - last) / float32(dt.Seconds())
			}
			last, at = x, now
			progress.Jump(max(0, min(1, from-sign*(x-start)/panel.Bounds().W)))
		case ui.PointerRelease, ui.PointerCancel:
			if !active {
				return
			}
			active = false
			if !open.Peek() {
				progress.Set(0)
				return
			}
			if ev.Kind == ui.PointerRelease && (progress.Peek() < .5 || velocity > 500 && now.Sub(at) < t.Motion.Fade) {
				open.Set(false)
			} else {
				progress.Set(1)
			}
		}
	})
}
