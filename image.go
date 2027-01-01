package kit

import (
	"fmt"
	"math"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// ImageResource 是调用方准备好的图片及加载状态；本库不读磁盘或下载。
type ImageResource struct {
	Source  ui.ImageSource
	Alt     string
	Loading bool
	Error   string
	Retry   func()
}

// 图片缩略图共用正文和消息图片栏的高度上限。
const imageThumbnailMaxHeight = 160

// Image 按原图比例显示图片或明确的加载／错误内容。
func Image(image ImageResource) ui.Element {
	return renderImageResource(image, false)
}

func renderImageResource(image ImageResource, thumbnail bool) ui.Element {
	// 1. 不可用资源保留可访问说明与重试入口。
	t := GetTheme()
	if image.Source == nil {
		box := ui.Column().Style(s.Radius(t.Metrics.RadiusLarge), s.Padding(t.Space(2)), s.Gap(t.Space(1)), s.Background(t.Colors.Panel)).Role(ui.RoleImage).Label(image.Alt)
		box.Children(func() {
			label := image.Alt
			if image.Loading {
				label = text("loadingImage")
			}
			if image.Error != "" {
				label = image.Error
			}
			if label == "" {
				label = text("imageUnavailable")
			}

			t.TextRole(ui.Text(label), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))

			if image.Error != "" && image.Retry != nil {
				Button(text("retryImage")).OnClick(image.Retry)
			}
		})
		return box
	}
	// 2. 按原始宽高比绘制，不添加隐式圆角。
	w, h := ui.ImageSize(image.Source)

	if w > 0 && h > 0 {
		box := ui.Box().Style(s.Width(s.Fill), s.MaxWidth(w), s.AspectRatio(w/h), s.AlignSelf(s.Start), s.Radius(t.Metrics.Radius), s.Overflow(s.Clip)).Role(ui.RoleImage).Label(image.Alt)
		if thumbnail {
			box.Style(s.Width(min(w, imageThumbnailMaxHeight*w/h)), s.MaxWidth(s.Percent(100))).DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Border(r, t.Colors.Border, 1, t.Metrics.Radius)
			})
		}
		return box.Children(func() {
			ui.Image(func() ui.ImageSource { return image.Source }).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
		})
	}
	return ui.Image(func() ui.ImageSource { return image.Source }).Style(s.Radius(t.Metrics.Radius), s.MaxWidth(s.Percent(100))).Label(image.Alt)
}

// 图片预览零值适应窗口；手动模式用 Zoom 指定倍率，原始大小为 1。
const (
	ImageFit = iota
	ImageManual
)

// ImagePreviewState 保存当前缩放模式和手动倍率。
type ImagePreviewState struct {
	PageIndex func() int // 当前图片的零起点序号。
	PageCount int        // 单张不显示页码。
	Mode      *ui.Signal[int]
	Zoom      *ui.Signal[float32]
	// Navigate 接收弹窗的方向键，上一张为 -1，下一张为 1；未设置时方向键切换缩放模式。
	Navigate func(delta int)
	// Image 提供弹窗当前图片，切换图片时保留弹窗及打开前的焦点。
	Image func() ImageResource
}

// ImagePreview 显示图片、缩放工具栏和双向滚动区域。
func ImagePreview(image ImageResource, state *ImagePreviewState) ui.Element {
	// 1. 内嵌预览使用相同的工具栏和图片区域。
	return imagePreview(image, state, nil, nil)
}

// ImageFilePreview 在缩放工具栏左边放文件页的路径，不再显示独立图片标题。
func ImageFilePreview(image ImageResource, state *ImagePreviewState, path func()) ui.Element {
	return imagePreview(image, state, nil, path)
}

// ImagePreviewDialog 在模态弹窗中预览一张图片；可在预览创建后调整面板样式或追加控件。
func ImagePreviewDialog(open *ui.Signal[bool], image ImageResource, state *ImagePreviewState, customize ...func(panel ui.Element)) {
	// 1. 保留统一的遮罩、焦点管理和 Esc，使用预览自己的标题栏。
	t := GetTheme()
	if image.Alt == "" {
		image.Alt = text("imagePreview")
	}
	ui.DialogBase(open, func(back, panel ui.Element) {
		dialogFrame(back, panel, &t, text("imagePreview"))
		size := ui.Current().Size()
		panel.Style(s.Dynamic(func() s.Attr {
			if size.Get().Width < dialogWidth {
				return s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MaxWidth(s.Percent(100)), s.MaxHeight(s.Percent(100)), s.BorderWidth(0), s.Radius(0), s.Shadow(s.BoxShadow{}))
			}
			return s.Of(s.Width(s.Percent(90)), s.Height(s.Percent(85)), s.MaxWidth(s.Percent(90)), s.MaxHeight(s.Percent(85)), s.BorderWidth(1), s.Radius(t.Metrics.RadiusLarge))
		}))
		if state.Navigate != nil {
			panel.OnKey(state.handleNavigation)
		}
		panel.Children(func() {
			if state.Image == nil {
				imagePreview(image, state, open, nil).Style(s.Grow(1), s.MinHeight(0))
				return
			}
			ui.Dynamic(func() {
				resource := state.Image()
				imagePreview(resource, state, open, nil).Style(s.Grow(1), s.MinHeight(0))
			})
		})
		// 2. 按调用顺序应用面板定制。
		for _, configure := range customize {
			configure(panel)
		}
	})
}

// handleNavigation 是否已用无修饰的左右键切换图片？
func (state *ImagePreviewState) handleNavigation(key ui.KeyEvent) bool {
	// 1. 其余按键交给原控件处理。
	if key.Mods != 0 {
		return false
	}
	switch key.Key {
	case ui.KeyLeft:
		state.Navigate(-1)
	case ui.KeyRight:
		state.Navigate(1)
	default:
		return false
	}
	return true
}

// imagePreview 绘制工具栏与该工具栏控制的图片。
func imagePreview(image ImageResource, state *ImagePreviewState, open *ui.Signal[bool], path func()) ui.Element {
	t := GetTheme()
	c := ui.Current()
	window, safe := c.Size(), c.SafeArea()
	if state.Zoom == nil {
		state.Zoom = ui.NewSignal(float32(1))
	}
	if state.Mode == nil {
		state.Mode = ui.NewSignal(ImageFit)
	}
	root := ui.Column().Style(s.Gap(0), s.Background(t.Colors.Canvas))
	size := root.Size()
	narrow := func() bool { return open != nil && window.Get().Width < dialogWidth }
	const slot = 44
	headerHeight := func() float32 {
		if narrow() {
			return slot + safe.Get().Top
		}
		return t.Metrics.HeaderHeight
	}
	inset := func() float32 {
		if narrow() {
			return 0
		}
		return t.Space(3)
	}
	viewport := func() ui.Size {
		v := size.Get()
		if v.Width == 0 {
			v = window.Get()
		}
		v.Width = max(0, v.Width-2*inset())
		v.Height = max(0, v.Height-headerHeight())
		if narrow() {
			v.Height = max(0, v.Height-safe.Get().Bottom)
		}
		return v
	}
	w, h := ui.ImageSize(image.Source)
	fit := ui.NewMemo(func() float32 {
		v := viewport()
		if w <= 0 || h <= 0 || v.Width <= 0 || v.Height <= 0 {
			return 1
		}
		return min(v.Width/w, v.Height/h)
	})
	scale := ui.NewMemo(func() float32 {
		if state.Mode.Get() == ImageFit {
			return fit.Get()
		}
		return state.Zoom.Get()
	})
	scroll := ui.NewScrollState()
	// 缩放前后，指尖下方的像素留在同一位置；居中留白不参与图片缩放。
	zoomAt := func(next, x, y float32) {
		old := scale.Peek()
		v := viewport()
		if next <= fit.Peek() {
			state.Mode.Set(ImageFit)
			state.Zoom.Set(fit.Peek())
			scroll.ScrollTo(0, 0)
			return
		}
		next = min(8, next)
		offset := func(length, view, position, mid float32) float32 {
			return (position+mid-max(0, (view-length*old)/2))*next/old + max(0, (view-length*next)/2) - mid
		}
		state.Mode.Set(ImageManual)
		state.Zoom.Set(next)
		scroll.ScrollTo(offset(w, v.Width, scroll.X(), x), offset(h, v.Height, scroll.Y(), y))
	}
	reset := func() { state.Mode.Set(ImageFit); state.Zoom.Set(fit.Peek()); scroll.ScrollTo(0, 0) }
	root.Children(func() {
		ui.DynamicOn(narrow, func(compact bool) {
			header := ui.Row().Style(s.Height(headerHeight), s.NoShrink(true), s.Padding(0, t.Space(3)), s.Gap(t.Space(2)), s.Align(s.Center), s.Background(t.Colors.Panel)).Role(ui.RoleToolbar)
			var closeOptions IconButtonOpt
			if compact {
				header.Style(s.PaddingTop(func() float32 { return safe.Get().Top }), s.PaddingStart(t.Space(4)+t.Space(3)), s.PaddingEnd(t.Space(4)+t.Space(3)), s.Background(t.Colors.Canvas))
			} else if open != nil {
				inset := max(0, (t.Metrics.HeaderHeight-t.IconButtonStyle(IconButtonNav).Target)/2)
				header.Style(s.PaddingEnd(inset))
				// 对话框的 1pt 边线已在顶栏外侧。
				radius := t.NestedRadius(t.Metrics.RadiusLarge, 1+inset)
				closeOptions.nestedRadius = &radius
			}
			header.Children(func() {
				if state.PageCount > 1 && state.PageIndex != nil {
					t.TextRole(ui.Text(func() string { return fmt.Sprintf("%d / %d", state.PageIndex()+1, state.PageCount) }), TextCaption)
				}
				if compact {
					ui.Spacer()
					ui.Show(func() bool { return state.Mode.Get() != ImageFit }, func() { IconButton(IconFitImage, text("fit")).OnClick(reset) })
				} else {
					if path != nil {
						path()
					} else if open == nil {
						t.TextRole(ui.Text(image.Alt).Style(s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.Shrink(1), s.MinWidth(0)), TextUI)
					} else {
						ui.Spacer()
					}
					fitButton := IconButtonTip(IconFitImage, text("fit")).OnClick(reset)
					original := func() { state.Mode.Set(ImageManual); state.Zoom.Set(1); scroll.ScrollTo(0, 0) }
					originalButton := IconButtonTip(IconOriginalImage, text("originalSize")).OnClick(original)
					if state.Navigate == nil {
						for _, button := range []ui.Element{fitButton, originalButton} {
							button.OnKey(func(ev ui.KeyEvent) bool {
								switch ev.Key {
								case ui.KeyLeft:
									reset()
								case ui.KeyRight:
									original()
								default:
									return false
								}
								return true
							})
						}
					}
					ui.Row().Style(s.Gap(t.Metrics.ActionGap), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						IconButtonTip(IconMinus, text("zoomOut")).Disabled(func() bool { return image.Source == nil || scale.Get() <= .1 }).OnClick(func() { state.Zoom.Set(max(.1, scale.Peek()/1.25)); state.Mode.Set(ImageManual) })
						t.TextRole(ui.Text(func() string {
							if image.Source == nil {
								return "—"
							}
							return fmt.Sprintf("%d%%", int(math.Round(float64(scale.Get())*100)))
						}).Style(s.Width(t.Space(8)+t.Space(2)), s.TextAlign(s.Center)), TextToken)
						IconButtonTip(IconPlus, text("zoomIn")).Disabled(func() bool { return image.Source == nil || scale.Get() >= 8 }).OnClick(func() { state.Zoom.Set(min(8, scale.Peek()*1.25)); state.Mode.Set(ImageManual) })
					})
				}
				if open != nil {
					label := text("close")
					closeOptions.Tooltip = label
					close := IconButtonWith(IconX, label, closeOptions).OnClick(func() { open.Set(false) })
					if compact {
						close.Style(s.Width(slot), s.Height(slot))
					}
				}
			})
		})
		// 同一滚动视口处理适应、放大和单指平移。
		view := ui.ScrollView().TrackScroll(scroll).Style(s.Overflow(s.ScrollBoth), s.Grow(1), s.MinHeight(0), s.Margin(func() s.Edges {
			bottom := float32(0)
			if narrow() {
				bottom = safe.Get().Bottom
			}
			return s.Pad(0, inset(), bottom)
		}))
		if image.Source == nil {
			view.Children(func() { Image(image) })
			return
		}
		view.OnPinch(func(p ui.Pinch) { zoomAt(scale.Peek()*p.Scale, p.X, p.Y) })
		view.Children(func() {
			content := ui.Row().Style(s.Gap(0), s.NoShrink(true), s.Dynamic(func() s.Attr {
				v := viewport()

				if scale.Get() > fit.Get() && !narrow() {
					return s.Of(s.Align(s.Start), s.Justify(s.Start))
				}
				return s.Of(s.MinWidth(v.Width), s.MinHeight(v.Height), s.Align(s.Center), s.Justify(s.Center))
			}))
			content.Children(func() {
				ui.Image(func() ui.ImageSource { return image.Source }).Fit(ui.Contain).Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					return s.Of(s.Width(w*scale.Get()), s.Height(h*scale.Get()))
				})).Label(image.Alt)
			})
		})
		var start ui.Point
		root.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				start = ev.Window
				if ev.Clicks == 2 {
					r := view.Bounds()
					if state.Mode.Peek() == ImageFit {
						zoomAt(2*fit.Peek(), start.X-r.X, start.Y-r.Y)
					} else {
						reset()
					}
				}
			case ui.PointerRelease:
				if state.Mode.Peek() == ImageFit && state.Navigate != nil {
					dx := ev.Window.X - start.X
					if dx > slot {
						state.Navigate(-1)
					} else if dx < -slot {
						state.Navigate(1)
					}
				}
			}
		})
		if state.Navigate != nil && state.PageCount > 1 && state.PageIndex != nil {
			ui.Show(func() bool { return !narrow() }, func() {
				ui.Row().Style(s.Position(s.Absolute), s.Left(t.Space(2)), s.Right(t.Space(2)), s.Top(s.Percent(50)), s.Justify(s.SpaceBetween)).PassThrough(true).Children(func() {
					IconButtonTip(IconChevronLeft, text("previousImage")).Disabled(func() bool { return state.PageIndex() == 0 }).OnClick(func() { state.Navigate(-1) })
					IconButtonTip(IconChevronRight, text("nextImage")).Disabled(func() bool { return state.PageIndex()+1 >= state.PageCount }).OnClick(func() { state.Navigate(1) })
				})
			})
		}
	})
	return root
}

// MessageImage 按原图比例绘制消息缩略图，宽度不超过所在图片栏。
func MessageImage(resource ImageResource, strip ui.Element) ui.Element {
	// 1. 加载与出错时沿用图片组件的提示和重试。
	preview := Image(resource)
	if resource.Source == nil {
		return preview
	}
	// 2. 保持原图比例，横向滚动时每张图最多占满一屏。
	if w, h := ui.ImageSize(resource.Source); w > 0 && h > 0 {
		viewport := strip.Size()
		preview.Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			width := min(w, imageThumbnailMaxHeight*w/h)
			if available := viewport.Get().Width; available > 0 {
				width = min(width, available)
			}
			return s.Of(s.Width(width), s.Height(width*h/w))
		}))
	}
	return preview
}

var (
	IconFitImage      = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M8 3H3v5M16 3h5v5M3 16v5h5M21 16v5h-5"/></svg>`))
	IconOriginalImage = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="3"/><path d="m9 10 3-3v10"/></svg>`))
)
