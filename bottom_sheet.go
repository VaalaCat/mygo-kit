package kit

import (
	"slices"

	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/VaalaCat/mygo/ui/mobile"
)

const (
	bottomSheetGrabberWidth  = 36
	bottomSheetGrabberHeight = 5
	bottomSheetGrabberSpace  = 12
	bottomSheetGrabberInset  = bottomSheetGrabberHeight + bottomSheetGrabberSpace
)

// bottomSheetOpt 描述底部抽屉的停靠高度和外观。
type bottomSheetOpt struct {
	// detents 按优先顺序返回各档窗口高度比例，第一档是初始档。
	detents func() []float32
	// upperDetentAvailable 决定下次拖动是否能停在第二档，不改变已停靠的档位。
	upperDetentAvailable func() bool
	label                string
	background           style.Color
	fitContent           bool
	desktop              bool
}

// bottomSheetPanel 布置底部抽屉的停靠、拖动和退场。
func bottomSheetPanel(open *ui.Signal[bool], o bottomSheetOpt, content func()) {
	c := ui.Current()
	// 1. 计算停靠点占窗口高度的比例。
	detents := func() []float32 {
		ds := o.detents()
		if o.fitContent {
			return []float32{slices.Max(ds)}
		}
		return ds
	}
	tall := func() float32 { return slices.Max(o.detents()) }
	bg := o.background
	radius := float32(28)
	if mobile.Current() == mobile.Cupertino {
		radius = 14
	}
	shadow := style.Shadow(style.BoxShadow{Y: -2, Blur: 16, Color: style.RGBA(0, 0, 0, 0.18)})
	scrim := GetTheme().Colors.Scrim
	// 面板位置、遮罩和退场卸载共用一个进度。
	position := ui.NewAnimated(1, ui.Animation{})
	rest := func(i int) float32 {
		ds, t := detents(), tall()
		return (t - ds[min(i, len(ds)-1)]) / t
	}
	// 触控抽屉在遮罩记录返回焦点之前清除背景编辑焦点。
	if !o.desktop {
		ui.Watch(open.Get, func(isOpen, _ bool) {
			if isOpen && position.Peek() == 1 && c.FocusTakesText() {
				c.Blur()
			}
		})
	}
	shown := func() bool { return open.Get() || !position.Settled() || position.Get() < 1 }
	dismiss := func() { open.Set(false) }
	safe := c.SafeArea()
	ui.Show(shown, func() {
		ui.Overlay(func() {
			back := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0)).Modal().OverlayShortcut(0, ui.KeyEscape, dismiss).OnClick(dismiss)
			back.Children(func() {
				ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Background(scrim), ui.LiveOpacity(func() float32 { return 1 - max(0, min(1, position.Get())) })).PassThrough(true)
				panel := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0), style.Background(bg), style.Radius(radius), shadow,
					ui.LivePose(func() style.Transform { return style.Transform{YPercent: 100 * max(0, min(1, position.Get()))} })).Role(ui.RoleDialog).Label(o.label).OnClick(func() {})
				height := func() style.Length { return style.Percent(100 * tall()) }
				if o.fitContent {
					panel.Style(style.MaxHeight(height))
				} else {
					panel.Style(style.Height(height))
				}
				detent := ui.NewSignal(0)
				dragging := ui.NewSignal(false)
				var startY, startOffset float32
				var moved bool
				var samples dragSamples
				target := func() float32 {
					if !open.Get() {
						return 1
					}
					return rest(detent.Get())
				}
				settle := func(to, velocity float32) {
					if !o.desktop {
						settleSheet(position, to, velocity)
						return
					}
					animation := ui.Snappy
					if to != 1 && detent.Peek() == 0 {
						animation = ui.Smooth
					}
					position.Animate(to, animation)
				}
				var held, multi, canceledTouch bool
				var fingers int
				size := panel.Size()
				ui.Watch(func() float32 {
					if size.Get().Height <= 0 {
						return 1
					}
					return target()
				}, func(to, _ float32) {
					if position.Target() != to {
						settle(to, 0)
					}
				})
				ui.Watch(open.Get, func(isOpen, wasOpen bool) {
					if isOpen || !wasOpen {
						return
					}
					// 关闭接手当前进度；旧触摸即使还没识别成指针拖动也不能再接管。
					dragging.Set(false)
					held, canceledTouch = false, fingers > 0
					if ui.Untrack(panel.FocusWithin) {
						c.Blur()
					}
				})
				// 原始触摸暂停滑动；拖动仍交给手势轴仲裁。
				panel.OnTouch(func(ev ui.Touch) {
					switch ev.Phase {
					case ui.TouchBegan:
						if fingers == 0 {
							canceledTouch = false
						}
						fingers++
						if fingers > 1 {
							multi = true
						}
						if !canceledTouch && !position.Settled() {
							held = true
							position.Stop()
						}
					case ui.TouchEnded, ui.TouchCanceled:
						fingers = max(0, fingers-1)
						if fingers != 0 {
							return
						}
						if held && !dragging.Peek() {
							settle(ui.Untrack(target), 0)
						}
						held, multi = false, false
					}
				})
				upperDetentAvailable := func() bool { return o.upperDetentAvailable == nil || o.upperDetentAvailable() }
				panel.DragAxis(style.Vertical).DragBeforeScroll(func(dy float32) bool {
					return dy < 0 && !canceledTouch && upperDetentAvailable() && position.Peek() > 0
				}).OnPointer(func(ev ui.PointerEvent) {
					y, now := ev.Window.Y, c.Now()
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 || ev.Pointer == ui.PointerTouch && canceledTouch && fingers > 0 {
							return
						}
						position.Stop()
						startY, startOffset = y, position.Peek()*panel.Bounds().H
						moved = false
						samples.reset(now, ev.Time, ev.Window)
						dragging.Set(true)
					case ui.PointerMove:
						if !dragging.Peek() {
							return
						}
						samples.add(now, ev.Time, ev.Window)
						delta := y - startY
						moved = moved || delta > 8 || delta < -8
						if height := panel.Bounds().H; height > 0 {
							var upperOffset float32
							if !upperDetentAvailable() {
								upperOffset = min(startOffset, rest(0)*height)
							}
							position.Jump(max(upperOffset, min(height, startOffset+delta)) / height)
						}
					case ui.PointerRelease, ui.PointerCancel:
						if !dragging.Peek() {
							return
						}
						dragging.Set(false)
						held = false
						height := panel.Bounds().H
						if height <= 0 {
							return
						}
						if multi || !moved {
							settle(ui.Untrack(target), 0)
							return
						}
						velocity := samples.pointerVelocity(now, ev).Y / height
						// 2. 把松手后 150ms 的位移计入，选最近的停靠点或底边。
						projected := position.Peek() + velocity*.15
						distance := func(to float32) float32 { return max(to-projected, projected-to) }
						best, to := 0, rest(0)
						for i := 1; upperDetentAvailable() && i < len(detents()); i++ {
							if next := rest(i); distance(next) < distance(to) {
								best, to = i, next
							}
						}
						stayOpen := distance(to) <= distance(1)
						if stayOpen {
							detent.Set(best)
						} else {
							to = 1
						}
						open.Set(stayOpen)
						settle(to, velocity)
					}
				})
				panel.Children(func() {
					// 面板底色延伸到窗口底边以下。
					bleed := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(style.Percent(50)), style.Background(bg))
					if o.fitContent {
						size := c.Size()
						bleed.Style(style.Height(func() float32 { return size.Get().Height }))
					} else {
						bleed.Style(style.Dynamic(func() style.Attr { return style.Height(style.Percent(50 + 100/tall())) }))
					}
					ui.Box().Style(style.Width(bottomSheetGrabberWidth), style.Height(bottomSheetGrabberHeight), style.Radius(2.5), style.Background(style.Palette.TextMuted.Alpha(0.35)),
						style.AlignSelf(style.Center), style.NoShrink(true), style.Top(8))
					ui.Box().Style(style.Height(bottomSheetGrabberSpace), style.NoShrink(true))
					closing := func() bool { return !open.Get() }
					body := ui.Column().Style(style.Grow(1)).IgnoreInput(closing).AccessHidden(closing)
					if o.fitContent {
						body.Style(style.Shrink(1), style.MinHeight(0))
					}
					// 中档时把阅读视口的底边留在安全区之上。
					body.Style(style.PaddingBottom(func() float32 {
						bottom := safe.Get().Bottom
						if len(detents()) > 1 {
							offset := rest(detent.Get())
							if dragging.Get() {
								offset = position.Get()
							}
							bottom += offset * tall() * c.Size().Get().Height
						}
						return bottom
					}))
					body.Children(content)
				})
			})
		})
	})
}
