package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Disclosure 绘制无边框整行标题及可折叠内容。
func Disclosure(label string, open *ui.Signal[bool], content func()) ui.Element {
	// 1. 标题保留框架的展开语义及键盘处理。
	t := GetTheme()
	root := ui.Column().Style(s.Gap(0), s.NoShrink(true), s.MinWidth(0))
	root.Children(func() {
		parts := ui.CollapsibleBase(open)

		tr := parts.Trigger.Style(s.Height(t.Metrics.ControlHeight), s.Padding(0, t.Space(1)), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(t.Colors.TextSecondary)).Label(label)
		StyleControlFocus(tr)
		// 底色在绘制时读状态，调用方随后链式设置的 Disabled 也会生效。
		tr.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, controlBackground(&t, controlState{Disabled: p.Disabled(), Pressed: p.Pressed(), Hovered: p.Hovered()}), t.Metrics.Radius)
		})
		tr.Children(func() {
			DisclosureChevron(open.Get)
			RowTitle(label).Style(s.SingleLine(true), s.Shrink(1))
		})
		// 2. 展开内容交给共用的高度过渡。
		disclosureBody(open, [4]float32{t.Space(1), 0, t.Space(2), t.Space(6)}, content)
	})
	return root
}

// DisclosureChevron 绘制随展开状态旋转的箭头。
func DisclosureChevron(open func() bool) ui.Element {
	progress := disclosureProgress(open, false)
	return ui.Icon(IconChevronRight).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.NoShrink(true),
		ui.LivePose(func() s.Transform { return s.Transform{Rotate: 90 * progress.Get()} })).AccessHidden(true)
}

// DisclosureBody 绘制自定义标题下可折叠的内容，关闭时立即禁用其中的控件。
func DisclosureBody(open *ui.Signal[bool], content func()) ui.Element {
	// 1. 绘制不带内缩的折叠正文。
	return disclosureBody(open, [4]float32{}, content)
}

// disclosureBody 按当前展开进度裁切内容；padding 依次为上、右、下、左。
func disclosureBody(open *ui.Signal[bool], padding [4]float32, content func()) ui.Element {
	return disclosureBodies(open, padding, content, nil)
}

// disclosureBodies 以同一进度展开正文并收起预览，反向操作从当前高度继续。
func disclosureBodies(open *ui.Signal[bool], padding [4]float32, content, collapsed func()) ui.Element {
	t := GetTheme()
	initial := float32(0)
	if open.Peek() {
		initial = 1
	}
	progress := ui.NewAnimated(initial, ui.Animation{})
	ready := ui.NewSignal([2]bool{collapsed == nil, false})
	reduced := func() bool { return t.Motion.Reduced || ui.Current().Preferences().ReduceMotion }
	root := ui.Column().Style(s.Gap(0), s.MinWidth(0), s.NoShrink(true))
	if collapsed == nil {
		root.Hidden(func() bool { return !open.Get() && progress.Get() == 0 })
	}
	root.Children(func() {
		for i, render := range []func(){collapsed, content} {
			if render == nil {
				continue
			}
			active := func() bool { return open.Get() == (i == 1) }
			fraction := func() float32 {
				if i == 0 {
					return 1 - progress.Get()
				}
				return progress.Get()
			}
			ui.Show(func() bool { return active() || fraction() > 0 }, func() {
				body := ui.Column().Style(s.Overflow(s.ClipY), s.NoShrink(true), s.MinWidth(0)).Disabled(func() bool { return !active() || fraction() == 0 }).DimDisabled(false)
				body.Children(func() {
					inset := [4]float32{}
					if i == 1 {
						inset = padding
					}
					inner := ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(2)), s.Padding(inset[0], inset[1], inset[2], inset[3]),
						ui.LivePose(func() s.Transform { return s.Transform{Y: -t.Space(1) * (1 - fraction())} }),
					).Children(render)
					size := inner.Size()
					var previewHeight *ui.Animated
					var visiblePreviewHeight func() float32
					if i == 0 {
						// 正文和预览共用一条进度。反向收起时，预览从当前
						// 可见高度走到自然高度，不再经过展开前冻结的高度。
						type previewReturn struct{ progress, from, to float32 }
						returning := ui.NewSignal(previewReturn{})
						previewHeight = ui.NewAnimated(0, ui.Animation{})
						visiblePreviewHeight = func() float32 {
							p, v := progress.Get(), returning.Get()
							if v.progress > 0 {
								return v.to + (v.from-v.to)*min(1, p/v.progress)
							}
							return previewHeight.Get() * (1 - p)
						}
						ui.Watch(open.Get, func(opened, _ bool) {
							p := progress.Peek()
							if opened {
								if returning.Peek().progress > 0 && p < 1 {
									previewHeight.Jump(visiblePreviewHeight() / (1 - p))
								}
								returning.Set(previewReturn{})
								previewHeight.Stop()
							} else if p > 0 && ready.Peek()[i] && !reduced() {
								returning.Set(previewReturn{p, visiblePreviewHeight(), size.Peek().Height})
							}
						})
						ui.Watch(func() bool { return !open.Get() && progress.Get() == 0 }, func(atRest, _ bool) {
							if !atRest {
								return
							}
							if v := returning.Peek(); v.progress > 0 {
								previewHeight.Jump(v.to)
								returning.Set(previewReturn{})
							}
							if height := size.Peek().Height; height != previewHeight.Peek() {
								previewHeight.Animate(height, disclosureBodyMotion(t, height > previewHeight.Peek()))
							}
						})
						ui.Watch(func() float32 { return size.Get().Height }, func(height, previous float32) {
							if reduced() || !ready.Peek()[i] {
								previewHeight.Jump(height)
							} else if !open.Peek() && progress.Peek() == 0 {
								previewHeight.Animate(height, disclosureBodyMotion(t, height > previous))
							}
						})
					}
					inner.Style(ui.LiveOpacity(func() float32 {
						f := fraction()
						if previewHeight != nil && ready.Get()[i] && !reduced() {
							if natural := size.Get().Height; natural > 0 {
								f = min(f, visiblePreviewHeight()/natural)
							}
						}
						return f
					}))
					ui.Effect(func() {
						f := fraction()
						switch {
						case previewHeight != nil && ready.Get()[i] && !reduced():
							body.Style(s.Height(visiblePreviewHeight()))
						case f < 1:
							body.Style(s.Height(size.Get().Height * f))
						default:
							body.Style(s.Height(s.Auto))
						}
					})
					// 等这份内容完成首次布局，空预览也可以参与过渡。
					setReady := func(value bool) {
						ready.Update(func(v [2]bool) [2]bool { v[i] = value; return v })
					}
					ui.AfterFrame(func() {
						if ready.Peek()[i] {
							return
						}
						if previewHeight != nil {
							previewHeight.Jump(inner.LayoutBounds().H)
						}
						setReady(true)
					})
					ui.OnCleanup(func() { setReady(false) })
				})
			})
		}
	})
	ui.Watch(func() int {
		i := 0
		if open.Get() {
			i = 1
		}
		if reduced() {
			return i + 2
		}
		if ready.Get()[i] {
			return i
		}
		return -1
	}, func(next, _ int) {
		if next < 0 {
			return
		}
		if next >= 2 {
			progress.Jump(float32(next - 2))
			return
		}
		progress.Animate(float32(next), disclosureBodyMotion(t, next == 1))
	})
	return root
}

func disclosureBodyMotion(t Theme, growing bool) ui.Animation {
	duration := t.Motion.DisclosureClose
	if growing {
		duration = t.Motion.DisclosureOpen
	}
	return ui.Animation{Duration: duration, Ease: func(x float32) float32 { return x * (2 - x) }}
}

// DisclosureProgress 为自定义折叠布局提供展开进度，大型虚拟正文可指定 instant 跳过高度过渡。
func DisclosureProgress(open *ui.Signal[bool], instant bool) *ui.Animated {
	return disclosureProgress(open.Get, instant)
}

func disclosureProgress(open func() bool, instant bool) *ui.Animated {
	t := GetTheme()
	initial := float32(0)
	if ui.Untrack(open) {
		initial = 1
	}
	progress := ui.NewAnimated(initial, ui.Animation{})
	ui.Watch(open, func(value, _ bool) {
		target, duration := float32(0), t.Motion.DisclosureClose
		if value {
			target, duration = 1, t.Motion.DisclosureOpen
		}
		if instant || t.Motion.Reduced || ui.Current().Preferences().ReduceMotion {
			progress.Jump(target)
		} else {
			progress.Animate(target, ui.Animation{Duration: duration, Ease: ui.EaseOut})
		}
	})
	return progress
}
