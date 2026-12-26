package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// FloatingComposerOpt 指定触发位置、确认后的落点和本次输入内容。
type FloatingComposerOpt struct {
	Origin    func() ui.Rect                                     // 点击时的窗口矩形，空矩形从底部淡入。
	Target    func() (chip ui.Element, confirmed bool)           // 已确认但尚未布局时返回空元素和 true。
	Preview   func() string                                      // 引用来源与摘录，可用高度不足时收起。
	Content   func(card, content ui.Element) *ui.TextAreaElement // 返回需要聚焦的正文控件。
	OnCancel  func()                                             // 返回键或 Esc 请求放弃本次编辑。
	OnDismiss func()                                             // 离场动画完成，底层输入可以恢复焦点。
}

// FloatingComposer 从触发位置展开输入卡，确认后缩回目标卡，取消时淡出。
func FloatingComposer(open *ui.Signal[bool], opt FloatingComposerOpt) {
	// 1. 背板与键盘焦点在整次编辑期间由同一浮层持有。
	t, c := GetTheme(), ui.Current()
	safe, size := c.SafeArea(), c.Size()
	shown := ui.NewSignal(false)
	ui.Watch(open.Get, func(v, _ bool) {
		if v {
			shown.Set(true)
		}
	})
	ui.Show(shown, func() {
		reduced := t.Motion.Reduced || ui.Untrack(c.Preferences).ReduceMotion
		viewport := func() ui.Rect {
			in, win := safe.Peek(), size.Peek()
			return ui.Rect{X: in.Left, Y: in.Top, W: win.Width - in.Left - in.Right, H: win.Height - in.Top - in.Bottom}
		}
		origin := opt.Origin().Intersect(viewport())
		// 2. 同一窗口内每次打开各用一个匹配标识，按钮外壳先参与一帧布局。
		initial := "editor"
		if !reduced && !origin.Empty() {
			initial = "origin"
		}
		stage := ui.NewSignal(initial)
		flight := ui.Animate(&ui.Transition{Match: stage, Fly: true, ScaleContent: true, Animation: t.Motion.disclosure(t.Motion.DisclosureOpen)})
		opacity := float32(1)
		if !reduced && origin.Empty() {
			opacity = 0
		}
		fade := ui.NewAnimated(opacity, t.Motion.micro())
		scrim := ui.NewAnimated(0, t.Motion.micro())
		closing := func() bool { return !open.Get() }
		shell := s.Of(ui.LiveOpacity(func() float32 { return min(1, fade.Get()*1.5) }), ui.LivePose(func() s.Transform {
			return s.Transform{Scale: .97 + .03*fade.Get(), OriginX: s.Frac(.5), OriginY: s.Frac(1)}
		}))
		target := ui.NewSignal(ui.Rect{})
		dismiss := func() { shown.Set(false); opt.OnDismiss() }
		ui.Overlay(func() {
			back := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0)).Modal()
			back.OverlayShortcut(0, ui.KeyEscape, opt.OnCancel).OverlayShortcut(0, ui.KeyBack, opt.OnCancel)
			back.Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Background(t.Colors.Scrim.Alpha(.35)), ui.LiveOpacity(scrim)).Focusable().FocusRing(false).AutoFocus().OnClick(func() {})
				ui.DynamicOn(stage.Get, func(phase string) {
					switch phase {
					case "origin":
						start := ui.Box().Style(flight, shell, s.Position(s.Absolute), s.Left(origin.X), s.Top(origin.Y), s.Width(origin.W), s.Height(origin.H), s.Radius(t.Metrics.Radius), s.Background(t.Colors.Raised))
						ui.OnFrame(func(ui.Frame) bool {
							if start.Bounds().Empty() {
								return true
							}
							if open.Peek() {
								stage.Set("editor")
							}
							return false
						})
					case "editor":
						// 3. 全屏浮层只扣一次系统安全区，键盘上移时不重建输入框。
						dock := ui.Column().Style(s.Position(s.Absolute), s.Left(func() float32 { return safe.Get().Left }), s.Right(func() float32 { return safe.Get().Right }), s.Bottom(func() float32 { return safe.Get().Bottom }))
						dock.Children(func() {
							Composer(ComposerOpt{Content: func(card, content ui.Element) {
								card.IgnoreInput(closing).AccessHidden(closing).Style(shell)
								if !reduced {
									card.Style(flight)
								}
								// 取消时先淡去文字，再露出下面的消息正文。
								content.Style(ui.LiveOpacity(func() float32 { return max(0, 3*fade.Get()-2) }))
								m := t.Metrics
								previewHeight := m.ComposerGap + t.Typography.CaptionLineHeight
								spare := func() float32 {
									in, win := safe.Get(), size.Get()
									foot := m.ComposerFoot
									if win.Width-in.Left-in.Right >= m.MessageMaxWidth {
										foot = m.ComposerWideFoot
									}
									return win.Height - in.Top - in.Bottom - foot - m.ComposerMinHeight
								}
								preview := opt.Preview()
								showPreview := func() bool { return spare() >= previewHeight }
								ui.Show(showPreview, func() {
									MarkdownQuote(func() { RowDescription(preview).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)) })
								})
								input := opt.Content(card, content)
								ComposerInput(card, content, input, nil)
								input.Style(s.MaxHeight(func() float32 {
									extra := spare()
									if showPreview() {
										extra -= previewHeight
									}
									return m.ComposerInputHeight + max(0, extra)
								}))
								moving := card.Transitioning()
								ui.OnFrame(func(ui.Frame) bool {
									if !open.Peek() {
										return false
									}
									if card.Bounds().Empty() || moving.Get() || !fade.Settled() {
										return true
									}
									input.Focus()
									return false
								})
							}})
						})
					case "chip":
						// 4. 目标卡已占位；键盘和原输入区回弹时跟随其实际位置。
						end := ui.Box().IgnoreInput(true).AccessHidden(true).Style(flight, shell, s.Position(s.Absolute), s.Left(func() float32 { return target.Get().X }), s.Top(func() float32 { return target.Get().Y }), s.Width(func() float32 { return target.Get().W }), s.Height(func() float32 { return target.Get().H }), s.Radius(t.NestedRadius(t.Metrics.ComposerRadius, t.Metrics.ComposerInset)), s.Background(t.Colors.ComposerControl))
						moving := end.Transitioning()
						ui.OnFrame(func(ui.Frame) bool {
							chip, _ := opt.Target()
							r := chip.Bounds()
							if r.Intersect(viewport()).Empty() {
								fade.Set(0)
								return false
							}
							if end.Bounds().Empty() || moving.Get() {
								target.Set(r)
								return true
							}
							dismiss()
							return false
						})
					}
				})
			})
		})
		// 5. 确认时等待根标签和新卡布局；取消或没有可见落点时直接淡出。
		ui.Watch(open.Get, func(v, _ bool) {
			if v {
				scrim.Set(1)
				fade.Set(1)
				return
			}
			if reduced {
				dismiss()
				return
			}
			scrim.Set(0)
			deadline := c.Now().Add(t.Motion.DisclosureOpen)
			ui.OnFrame(func(frame ui.Frame) bool {
				chip, confirmed := opt.Target()
				if confirmed {
					rect := chip.Bounds()
					if rect.Empty() && frame.Now.Before(deadline) {
						return true
					}
					if !rect.Intersect(viewport()).Empty() {
						target.Set(rect)
						stage.Set("chip")
						return false
					}
				}
				fade.Set(0)
				return false
			})
			ui.Watch(fade.Settled, func(done, _ bool) {
				if done && fade.Get() == 0 {
					dismiss()
				}
			})
		})
	})
}
