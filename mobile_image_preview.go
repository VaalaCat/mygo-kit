package kit

import (
	"context"
	"fmt"
	"math"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// ImagePreviewAnchor 指定缩略图元素、圆角和是否居中裁切原图。
type ImagePreviewAnchor struct {
	Element ui.Element
	radius  float32
	cover   bool
}

// NewImagePreviewAnchor 登记用于触控预览的缩略图和裁切方式。
func NewImagePreviewAnchor(element ui.Element, cover bool, concealed func() bool) ImagePreviewAnchor {
	// 1. 隐藏时保留缩略图的布局和裁切位置。
	element.Style(ui.LiveOpacity(func() float32 {
		if concealed() {
			return 0
		}
		return 1
	}))
	return ImagePreviewAnchor{Element: element, radius: GetTheme().Metrics.Radius, cover: cover}
}

// MobileImagePreviewOpt 提供本次预览的图片序列与仍可见的缩略图。
type MobileImagePreviewOpt struct {
	Page, Count func() int
	SelectPage  func(int)
	Image       func(index int) ImageResource
	Anchor      func(index int) ImagePreviewAnchor
}

// MobileImagePreview 在同一模态图层内展开缩略图、处理手势并退回对话。
func MobileImagePreview(open *ui.Signal[bool], opt MobileImagePreviewOpt) {
	// 1. 一次打开只创建一个预览；图片、页码和手势不重建模态层。
	t, c := GetTheme(), ui.Current()
	ui.Show(open, func() {
		v := &mobileImagePreview{theme: t, context: c, opt: opt, open: open,
			poses: make(map[int]imagePreviewPose), fingers: make(map[uint64]imagePreviewFinger), pose: ui.NewSignal(imagePreviewPose{scale: 1})}
		v.motion = ui.NewAnimated(1, t.Motion.imagePreviewFlight())
		v.layout()
	})
}

// imagePreviewFlight 描述从缩略图展开或归位的减速曲线。
func (m Motion) imagePreviewFlight() ui.Animation {
	// 1. 打开、归位与短拖复位共用曲线。
	return ui.Animation{Duration: 380 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)}
}

// imagePreviewSwipe 描述手指松开后补足一页的过渡。
func (m Motion) imagePreviewSwipe() ui.Animation {
	// 1. 切页和轻点放大使用相同的短减速过渡。
	return ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)}
}

type imagePreviewPose struct {
	scale, x, y, pageX, dismissY float32
}

type imagePreviewFrame struct {
	image, mask, clip ui.Rect
	radius            float32
}

type imagePreviewFinger struct{ start, point ui.Point }

type imagePreviewRasterRequest struct {
	svg      *ui.SVG
	longSide int
}

type imagePreviewRaster struct {
	svg    *ui.SVG
	bitmap ui.ImageSource
}

type mobileImagePreview struct {
	theme                                Theme
	context                              *ui.Context
	opt                                  MobileImagePreviewOpt
	open                                 *ui.Signal[bool]
	photos                               *ui.Memo[[3]ImageResource]
	rasterizedSVG                        *ui.Signal[imagePreviewRaster]
	canvas, backdrop                     ui.Element
	motion                               *ui.Animated
	poses                                map[int]imagePreviewPose
	pose                                 *ui.Signal[imagePreviewPose]
	from, to                             imagePreviewPose
	settle                               func()
	flying, closing, fadeFlight          bool
	flightFrom, flightTo                 imagePreviewFrame
	flightCoverFrom                      float32
	fingers                              map[uint64]imagePreviewFinger
	gestureAxis                          s.Axis
	locked, multi, twoFingerTap          bool
	panOnly, turningPage, closeAfterPage bool
	gestureAt, tapAt, moveAt             time.Time
	lastTap, tapPivot, velocity          ui.Point
}

// layout 挂载图层、图片画布与安全区工具栏。
func (v *mobileImagePreview) layout() {
	// 1. 只读当前页和相邻页的图片；尺寸变化不替换画布。
	v.photos = ui.NewMemoFunc(func() [3]ImageResource {
		page, count := v.opt.Page(), v.opt.Count()
		var photos [3]ImageResource
		for i := range photos {
			if index := page + i - 1; index >= 0 && index < count {
				photos[i] = v.opt.Image(index)
			}
		}
		return photos
	}, nil)
	// 2. 只准备当前 SVG 的放大纹理，初始飞入与等待期间仍用原矢量图。
	v.rasterizedSVG = ui.NewSignal(imagePreviewRaster{})
	raster := ui.NewAsync(func() imagePreviewRasterRequest {
		svg, _ := v.photos.Get()[1].Source.(*ui.SVG)
		if svg == nil {
			return imagePreviewRasterRequest{}
		}
		win, dpi := v.context.Size().Get(), v.context.Scale().Get()
		fit := previewFitRect(svg, ui.Rect{W: win.Width, H: win.Height}, false)
		pixels := max(fit.W, fit.H) * dpi
		if 8*pixels <= 4096 {
			return imagePreviewRasterRequest{}
		}
		return imagePreviewRasterRequest{svg, min(1536, max(1, int(pixels*1.5)))}
	}, func(_ context.Context, request imagePreviewRasterRequest) (imagePreviewRaster, error) {
		if request.svg == nil {
			return imagePreviewRaster{}, nil
		}
		w, h := request.svg.Size()
		scale := float32(request.longSide) / max(w, h)
		bitmap := ui.NewBitmap(request.svg.WithDark(v.theme.Dark).Image(max(1, int(w*scale)), max(1, int(h*scale)), nil))
		return imagePreviewRaster{request.svg, bitmap}, nil
	})
	ui.Watch(raster.Get, func(photo, _ imagePreviewRaster) { v.setRasterizedSVG(photo) })
	v.flightFrom = v.anchor(v.opt.Page(), v.photos.Peek()[1].Source)
	v.flying = !v.theme.Motion.Reduced && !ui.Untrack(v.context.Preferences).ReduceMotion
	v.fadeFlight = v.flightFrom.image.Empty()
	layerStyle := s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))
	ui.Overlay(func() {
		root := ui.Box().Style(layerStyle).Modal().Role(ui.RoleDialog).Label(text("imagePreview"))
		root.OverlayShortcut(0, ui.KeyEscape, v.close).OverlayShortcut(0, ui.KeyBack, v.close)
		root.OverlayShortcut(0, ui.KeyLeft, func() { v.navigate(-1) }).OverlayShortcut(0, ui.KeyRight, func() { v.navigate(1) })
		root.Children(func() {
			v.backdrop = ui.Box().Style(layerStyle).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, s.RGB(0, 0, 0).Alpha(v.cover()), 0)
			})
			v.canvas = ui.Box().Style(layerStyle, ui.LiveOpacity(v.photoOpacity)).OnPointer(func(ui.PointerEvent) {}).OnTouch(v.touch)
			v.canvas.Draw(v.draw)
			v.canvas.Children(func() {
				ui.Dynamic(func() {
					photo := v.photos.Get()[1]
					if photo.Source == nil {
						ui.Box().Style(layerStyle, s.Align(s.Center), s.Justify(s.Center)).Children(func() { Image(photo) })
					} else {
						ui.Box().Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
							v.context.Size().Get()
							v.context.SafeArea().Get()
							bounds := previewFitRect(photo.Source, v.viewport(), false)
							return s.Of(s.Left(bounds.X), s.Top(bounds.Y), s.Width(bounds.W), s.Height(bounds.H))
						})).PassThrough(true).Role(ui.RoleImage).Label(photo.Alt)
					}
				})
			})
			v.buildToolbar()
		})
	})
	// 2. 在真实布局就位后启动飞入；首帧仍画在点击位置。
	if v.flying {
		v.motion.Jump(0)
	}
	ui.OnFrame(func(ui.Frame) bool {
		if v.canvas.LayoutBounds().Empty() {
			return true
		}
		if v.flying && !v.closing {
			v.animate(v.theme.Motion.imagePreviewFlight(), func() { v.flying = false })
		}
		return false
	})
	ui.Watch(v.motion.Settled, func(done, _ bool) {
		if done && v.settle != nil {
			finish := v.settle
			v.settle = nil
			finish()
			v.canvas.Repaint()
		}
	})
	ui.Effect(func() {
		v.photos.Get()
		v.rasterizedSVG.Get()
		v.pose.Get()
		v.motion.Get()
		v.context.SafeArea().Get()
		v.canvas.Repaint()
		v.backdrop.Repaint()
	})
}

// buildToolbar 保留关闭、页码、恢复适配和翻页操作。
func (v *mobileImagePreview) buildToolbar() {
	// 1. 工具栏使用安全区以及触控行按钮，黑幕变浅时一起淡出。
	t, safe := v.theme, v.context.SafeArea()
	light := OneDark()
	toolbar := ui.Row().Style(s.Position(s.Absolute), s.Top(func() float32 { return safe.Get().Top }),
		s.Left(func() float32 { return safe.Get().Left }), s.Right(func() float32 { return safe.Get().Right }),
		s.Height(t.Metrics.MinTargetSize), s.Padding(0, t.Space(2)), s.Align(s.Center), s.Gap(t.Space(1)),
		ui.LiveOpacity(func() float32 { return v.cover() * v.cover() })).PassThrough(true).Role(ui.RoleToolbar)
	toolbar.Children(func() {
		if v.opt.Count() > 1 {
			t.TextRole(ui.Text(func() string { return fmt.Sprintf("%d / %d", v.opt.Page()+1, v.opt.Count()) }), TextCaption).Style(s.TextColor(light.Colors.Text))
		}
		ui.Spacer()
		button := func(icon *ui.SVG, label string, click func()) ui.Element {
			return IconButtonWith(icon, label, IconButtonOpt{Size: IconButtonRow, Tone: iconButtonMediaOverlay}).OnClick(click)
		}
		if v.opt.Count() > 1 {
			button(IconChevronLeft, text("previousImage"), func() { v.navigate(-1) }).Disabled(func() bool { return v.opt.Page() == 0 })
			button(IconChevronRight, text("nextImage"), func() { v.navigate(1) }).Disabled(func() bool { return v.opt.Page()+1 == v.opt.Count() })
		}
		button(IconFitImage, text("fit"), func() { v.zoom(1, v.viewport().Center()) })
		button(IconX, text("close"), v.close).AutoFocus(ui.FocusOptions{PreventScroll: true})
	})
}

// viewport 是预留安全区和工具栏后的适配矩形。
func (v *mobileImagePreview) viewport() ui.Rect {
	// 1. 在无布局首帧使用窗口大小。
	r := v.canvas.LayoutBounds()
	if r.Empty() {
		size := v.context.Size().Peek()
		r = ui.Rect{W: size.Width, H: size.Height}
	}
	safe := v.context.SafeArea().Peek()
	top := safe.Top + v.theme.Metrics.MinTargetSize
	return ui.Rect{X: r.X + safe.Left, Y: r.Y + top, W: max(1, r.W-safe.Left-safe.Right), H: max(1, r.H-top-safe.Bottom)}
}

// anchor 在动画开始时读取缩略图的真实图片矩形及裁剪。
func (v *mobileImagePreview) anchor(index int, source ui.ImageSource) imagePreviewFrame {
	// 1. 同一个源像素在裁切图和非裁切图之间等比变换。
	var thumb ImagePreviewAnchor
	if v.opt.Anchor != nil {
		thumb = v.opt.Anchor(index)
	}
	clip := thumb.Element.Shown()
	if clip.Empty() {
		return imagePreviewFrame{}
	}
	x, y := thumb.Element.LocalToWindow(clip.X, clip.Y)
	clip.X, clip.Y = x, y
	box := thumb.Element.Bounds()
	return imagePreviewFrame{image: previewFitRect(source, box, thumb.cover), mask: box, clip: clip, radius: thumb.radius}
}

func previewFitRect(source ui.ImageSource, box ui.Rect, cover bool) ui.Rect {
	w, h := ui.ImageSize(source)
	if w <= 0 || h <= 0 || box.Empty() {
		return ui.Rect{}
	}
	scale := min(box.W/w, box.H/h)
	if cover {
		scale = max(box.W/w, box.H/h)
	}
	center := box.Center()
	w, h = w*scale, h*scale
	return ui.Rect{X: center.X - w/2, Y: center.Y - h/2, W: w, H: h}
}

func previewFrameRect(base ui.Rect, pose imagePreviewPose, shift float32) ui.Rect {
	center := base.Center()
	w, h := base.W*pose.scale, base.H*pose.scale
	return ui.Rect{X: center.X - w/2 + pose.x + shift, Y: center.Y - h/2 + pose.y + pose.dismissY, W: w, H: h}
}

func previewLerp(a, b, p float32) float32 { return a + (b-a)*p }

func previewLerpRect(a, b ui.Rect, p float32) ui.Rect {
	return ui.Rect{X: previewLerp(a.X, b.X, p), Y: previewLerp(a.Y, b.Y, p), W: previewLerp(a.W, b.W, p), H: previewLerp(a.H, b.H, p)}
}

func (v *mobileImagePreview) readPose(p float32) imagePreviewPose {
	if v.settle == nil || v.flying {
		return v.pose.Get()
	}
	a, b := v.from, v.to
	return imagePreviewPose{previewLerp(a.scale, b.scale, p), previewLerp(a.x, b.x, p), previewLerp(a.y, b.y, p), previewLerp(a.pageX, b.pageX, p), previewLerp(a.dismissY, b.dismissY, p)}
}

func (v *mobileImagePreview) cover() float32 {
	p, pose := v.motion.Get(), v.pose.Get()
	if v.flying {
		if v.closing {
			return v.flightCoverFrom * (1 - p)
		}
		return p
	}
	if v.settle != nil {
		pose = v.readPose(p)
	}
	return max(0, 1-2.2*previewAbs(pose.dismissY)/max(1, v.context.Size().Get().Height))
}

func (v *mobileImagePreview) photoOpacity() float32 {
	p := v.motion.Get()
	if !v.flying || !v.fadeFlight {
		return 1
	}
	if v.closing {
		return 1 - p
	}
	return p
}

// draw 绘制当前画面和同轨相邻页。飞行动画分别插值原图、圆角遮盖和可见区域。
func (v *mobileImagePreview) draw(p *ui.Painter, box ui.Rect) {
	// 1. 飞入与退场都从当前帧接续，遮盖区域不改变图片比例。
	photos := v.photos.Peek()
	progress := v.motion.Peek()
	if v.flying {
		photo := photos[1].Source
		fit := previewFitRect(photo, v.viewport(), false)
		from, to := v.flightFrom, v.flightTo
		if !v.closing {
			to = imagePreviewFrame{image: fit, mask: fit, clip: box}
			if v.fadeFlight {
				from = to
			}
		}
		image := previewLerpRect(from.image, to.image, progress)
		mask := previewLerpRect(from.mask, to.mask, progress)
		clip := previewLerpRect(from.clip, to.clip, progress)
		p.Clip(clip, 0, func() {
			p.Clip(mask, previewLerp(from.radius, to.radius, progress), func() { p.Image(v.paintSource(photo), image, ui.FillBox) })
		})
		return
	}
	// 2. 相邻页跟随同一偏移量，放大图仍裁在自己的页内。
	pose := v.readPose(progress)
	for i, photo := range photos {
		if photo.Source == nil || i != 1 && pose.pageX == 0 {
			continue
		}
		shift := (float32(i)-1)*box.W + v.visiblePageOffset(pose.pageX, box.W)
		pageClip := box
		pageClip.X += shift
		pagePose := pose
		if i != 1 {
			pagePose = v.poses[v.opt.Page()+i-1]
			if pagePose.scale == 0 {
				pagePose.scale = 1
			}
		}
		viewport := v.viewport()
		fit := previewFitRect(photo.Source, viewport, false)
		pagePose = v.visiblePose(photo.Source, fit, viewport, pagePose)
		image := previewFrameRect(fit, pagePose, shift)
		p.Clip(pageClip.Intersect(box), 0, func() { p.Image(v.paintSource(photo.Source), image, ui.FillBox) })
	}
}

// visiblePageOffset 返回当前页的可见拖动距离，包括首尾阻尼。
func (v *mobileImagePreview) visiblePageOffset(offset, width float32) float32 {
	// 1. 没有邻页时按拖动距离逐渐加大阻尼。
	if page := v.opt.Page(); page == 0 && offset > 0 || page+1 == v.opt.Count() && offset < 0 {
		return offset * .33 / (1 + previewAbs(offset)/max(1, width))
	}
	return offset
}

// paintSource 使用已准备的 SVG 放大纹理，未完成时保留原图。
func (v *mobileImagePreview) paintSource(source ui.ImageSource) ui.ImageSource {
	// 1. 只用与当前原图对应的纹理。
	raster := v.rasterizedSVG.Peek()
	if svg, ok := source.(*ui.SVG); ok && svg == raster.svg && raster.bitmap != nil {
		return raster.bitmap
	}
	return source
}

// limitSVGZoom 限制尚无放大纹理的 SVG 不超过原生绘制尺寸。
func (v *mobileImagePreview) limitSVGZoom(source ui.ImageSource, fit ui.Rect, scale float32) float32 {
	// 1. 栅格就绪后允许完整的缩放范围。
	if svg, ok := source.(*ui.SVG); ok && v.paintSource(source) == svg {
		return min(scale, 4094/max(1, max(fit.W, fit.H)*v.context.Scale().Peek()))
	}
	return scale
}

// visiblePose 将还没有放大纹理的 SVG 降到可绘制倍率，并保留视口中心的图片位置。
func (v *mobileImagePreview) visiblePose(source ui.ImageSource, fit, viewport ui.Rect, pose imagePreviewPose) imagePreviewPose {
	// 1. 使用安全倍率缩放平移，并约束在实际图片边缘。
	scale := v.limitSVGZoom(source, fit, pose.scale)
	if scale == pose.scale {
		return pose
	}
	ratio := scale / pose.scale
	pose.scale = scale
	pose.x, pose.y = pose.x*ratio, pose.y*ratio
	return pose.clampPan(fit, viewport)
}

// setRasterizedSVG 接入已完成的纹理，并从仍可见的姿态恢复保存的倍率。
func (v *mobileImagePreview) setRasterizedSVG(photo imagePreviewRaster) {
	// 1. 离开 SVG 时保留最后一张纹理；只替换当前图的结果。
	if photo.bitmap == nil || v.photos.Peek()[1].Source != photo.svg {
		return
	}
	viewport := v.viewport()
	fit := previewFitRect(photo.svg, viewport, false)
	pose := v.pose.Peek()
	shown := v.visiblePose(photo.svg, fit, viewport, pose)
	if v.settle != nil && !v.flying {
		v.from = v.visiblePose(photo.svg, fit, viewport, v.from)
		v.to = v.visiblePose(photo.svg, fit, viewport, v.to)
	}
	v.rasterizedSVG.Set(photo)
	// 2. 停留在该页时从受限画面恢复；有手势或退场时沿用当前视觉位置。
	if shown != pose && v.settle == nil && !v.flying {
		v.pose.Set(shown)
		if len(v.fingers) == 0 {
			v.move(pose, v.theme.Motion.imagePreviewSwipe(), nil)
		}
	}
}

// clampPan 将图片的平移限制在当前倍率的边缘内。
func (p imagePreviewPose) clampPan(fit, viewport ui.Rect) imagePreviewPose {
	// 1. 每轴的范围由放大后超出视口的距离决定。
	x, y := max(0, (fit.W*p.scale-viewport.W)/2), max(0, (fit.H*p.scale-viewport.H)/2)
	p.x, p.y = min(x, max(-x, p.x)), min(y, max(-y, p.y))
	return p
}

func (v *mobileImagePreview) animate(animation ui.Animation, finish func()) {
	v.settle = finish
	v.motion.Jump(0)
	if v.theme.Motion.Reduced || v.context.Preferences().ReduceMotion {
		v.motion.Jump(1)
	} else {
		v.motion.Animate(1, animation)
	}
	if v.motion.Peek() == 1 && v.settle != nil {
		v.settle = nil
		finish()
	}
	v.canvas.Repaint()
}

func (v *mobileImagePreview) move(to imagePreviewPose, animation ui.Animation, finish func()) {
	v.from, v.to = v.readPose(v.motion.Peek()), to
	v.animate(animation, func() {
		v.pose.Set(v.to)
		if finish != nil {
			finish()
		}
	})
}

// close 将当前画面送回当前页可见的缩略图；不可见时原位淡出。
func (v *mobileImagePreview) close() {
	// 1. 读取当前显示的变换，而非先复位再退场。
	if v.closing {
		return
	}
	if v.turningPage {
		v.closeAfterPage = true
		return
	}
	pose, box := v.readPose(v.motion.Peek()), v.canvas.LayoutBounds()
	photo := v.photos.Peek()[1].Source
	viewport := v.viewport()
	fit := previewFitRect(photo, viewport, false)
	pose = v.visiblePose(photo, fit, viewport, pose)
	picture := previewFrameRect(fit, pose, v.visiblePageOffset(pose.pageX, box.W))
	from := imagePreviewFrame{image: picture, mask: picture, clip: box}
	cover := v.cover()
	if v.flying && !v.fadeFlight {
		p := v.motion.Peek()
		from.image = previewLerpRect(v.flightFrom.image, picture, p)
		from.mask = previewLerpRect(v.flightFrom.mask, picture, p)
		from.clip = previewLerpRect(v.flightFrom.clip, box, p)
		from.radius = v.flightFrom.radius * (1 - p)
	}
	v.flightFrom, v.flightTo = from, v.anchor(v.opt.Page(), photo)
	v.fadeFlight = v.flightTo.image.Empty()
	if v.fadeFlight {
		v.flightTo = from
		v.flightTo.image = previewFrameRect(from.image, imagePreviewPose{scale: .97}, 0)
		v.flightTo.mask = v.flightTo.image
	}
	v.flightCoverFrom, v.closing, v.flying = cover, true, true
	// 2. 只在落回去后清除图层，焦点随模态层还给底层。
	v.animate(v.theme.Motion.imagePreviewFlight(), func() { v.open.Set(false) })
}

// navigate 让旧图离场与新图进场共用一条翻页轨道。
func (v *mobileImagePreview) navigate(delta int) {
	// 1. 在页边缘回弹；完成动画才把新页设为当前页。
	if v.flying || v.turningPage {
		return
	}
	page := v.opt.Page()
	to := v.readPose(v.motion.Peek())
	to.dismissY = 0
	if page+delta < 0 || page+delta >= v.opt.Count() {
		to.pageX = 0
		v.move(to, v.theme.Motion.imagePreviewSwipe(), nil)
		return
	}
	to.pageX = -float32(delta) * v.canvas.LayoutBounds().W
	v.turningPage = true
	v.move(to, v.theme.Motion.imagePreviewSwipe(), func() {
		to.pageX = 0
		v.poses[page] = to
		newPose := v.poses[page+delta]
		if newPose.scale == 0 {
			newPose.scale = 1
		}
		v.pose.Set(newPose)
		v.opt.SelectPage(page + delta)
		v.turningPage = false
		if v.closeAfterPage {
			v.close()
		}
	})
}

// zoom 以手指中点为锚放大或恢复适配。
func (v *mobileImagePreview) zoom(scale float32, at ui.Point) {
	// 1. 点击放大和回到适配都从当前尺度开始。
	if v.flying || v.turningPage {
		return
	}
	from := v.readPose(v.motion.Peek())
	to := v.zoomPose(from, scale, at, at)
	v.move(to, v.theme.Motion.imagePreviewSwipe(), nil)
}

func (v *mobileImagePreview) zoomPose(from imagePreviewPose, scale float32, old, next ui.Point) imagePreviewPose {
	viewport := v.viewport()
	source := v.photos.Peek()[1].Source
	fit := previewFitRect(source, viewport, false)
	from = v.visiblePose(source, fit, viewport, from)
	scale = v.limitSVGZoom(source, fit, scale)
	center := viewport.Center()
	a := scale / from.scale
	// 使用实际可见的图片中心；外层拖动的偏移随动画回到零。
	pageX := v.visiblePageOffset(from.pageX, v.canvas.LayoutBounds().W)
	return (imagePreviewPose{
		scale: scale,
		x:     next.X - center.X - (old.X-center.X-from.x-pageX)*a,
		y:     next.Y - center.Y - (old.Y-center.Y-from.y-from.dismissY)*a,
	}).clampPan(fit, viewport)
}

func (v *mobileImagePreview) panLimit(scale float32) ui.Point {
	box := v.viewport()
	fit := previewFitRect(v.photos.Peek()[1].Source, box, false)
	return ui.Point{X: max(0, (fit.W*scale-box.W)/2), Y: max(0, (fit.H*scale-box.H)/2)}
}

func previewAbs(x float32) float32 { return max(x, -x) }

func previewDistance(a, b ui.Point) float32 {
	return float32(math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)))
}

func previewCenter(a, b ui.Point) ui.Point { return ui.Point{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2} }

// touch 在同一画布内识别轻点、缩放、推页和上下退出。
func (v *mobileImagePreview) touch(event ui.Touch) {
	if v.flying || v.turningPage {
		return
	}
	x, y := v.canvas.LocalToWindow(event.X, event.Y)
	at, now := ui.Point{X: x, Y: y}, v.context.Now()
	finger, tracked := v.fingers[event.ID]
	switch event.Phase {
	case ui.TouchBegan:
		// 1. 接住正在回弹的姿态；第二根手指取消本轮拖动意图。
		if len(v.fingers) == 0 {
			v.gestureAt, v.moveAt, v.velocity = now, now, ui.Point{}
			v.locked, v.multi, v.panOnly = false, false, false
		}
		v.fingers[event.ID] = imagePreviewFinger{at, at}
		if len(v.fingers) == 2 {
			pose := v.readPose(v.motion.Peek())
			v.multi, v.twoFingerTap = true, !v.locked && pose.pageX == 0 && pose.dismissY == 0
			for id, other := range v.fingers {
				if id != event.ID {
					v.tapPivot = previewCenter(other.point, at)
				}
			}
			if pose.pageX != 0 || pose.dismissY != 0 {
				pose.pageX, pose.dismissY = 0, 0
				v.move(pose, v.theme.Motion.imagePreviewSwipe(), nil)
			}
			v.tapAt = time.Time{}
		} else if len(v.fingers) > 2 {
			v.twoFingerTap = false
		}
	case ui.TouchMoved:
		if !tracked {
			return
		}
		// 2. 两指以中点缩放；单指先平移，越界位移再交给翻页或退出。
		if len(v.fingers) == 2 {
			for id, other := range v.fingers {
				if id == event.ID {
					continue
				}
				if max(previewDistance(at, finger.start), previewDistance(other.point, other.start)) > 8 {
					v.twoFingerTap = false
				}
				if !v.twoFingerTap {
					oldCenter, nextCenter := previewCenter(finger.point, other.point), previewCenter(at, other.point)
					oldDistance, nextDistance := previewDistance(finger.point, other.point), previewDistance(at, other.point)
					pose := v.readPose(v.motion.Peek())
					if oldDistance > 1 && pose.pageX == 0 && pose.dismissY == 0 {
						v.settle = nil
						v.pose.Set(v.zoomPose(pose, min(8, max(1, pose.scale*nextDistance/oldDistance)), oldCenter, nextCenter))
					}
				}
			}
		} else if v.panOnly {
			pose := v.readPose(v.motion.Peek())
			if pose.pageX == 0 && pose.dismissY == 0 {
				v.settle = nil
				lim := v.panLimit(pose.scale)
				pose.x = min(lim.X, max(-lim.X, pose.x+at.X-finger.point.X))
				pose.y = min(lim.Y, max(-lim.Y, pose.y+at.Y-finger.point.Y))
				v.pose.Set(pose)
			}
		} else if !v.multi {
			dx, dy := at.X-finger.point.X, at.Y-finger.point.Y
			if !v.locked {
				dx, dy = at.X-finger.start.X, at.Y-finger.start.Y
				if max(previewAbs(dx), previewAbs(dy)) < 8 {
					return
				}
				viewport, source := v.viewport(), v.photos.Peek()[1].Source
				v.pose.Set(v.visiblePose(source, previewFitRect(source, viewport, false), viewport, v.readPose(v.motion.Peek())))
				v.settle = nil
				v.locked = true
				v.gestureAxis = s.Vertical
				if previewAbs(dx) >= previewAbs(dy) {
					v.gestureAxis = s.Horizontal
				}
			}
			if dt := now.Sub(v.moveAt).Seconds(); dt > 0 {
				v.velocity = ui.Point{X: dx / float32(dt), Y: dy / float32(dt)}
			}
			v.moveAt = now
			v.drag(dx, dy)
		}
		finger.point = at
		v.fingers[event.ID] = finger
	case ui.TouchEnded, ui.TouchCanceled:
		if !tracked {
			return
		}
		// 3. 取消不提交；两指结束后不借剩下的一指触发切图或退出。
		delete(v.fingers, event.ID)
		canceled := event.Phase == ui.TouchCanceled
		if v.multi {
			if canceled || previewDistance(at, finger.start) > 8 {
				v.twoFingerTap = false
			}
			if len(v.fingers) == 1 && !v.twoFingerTap && !canceled {
				v.panOnly = true
			}
			if len(v.fingers) == 0 && v.twoFingerTap && now.Sub(v.gestureAt) < 310*time.Millisecond {
				v.toggleZoom(v.tapPivot)
			}
			return
		}
		if !v.locked && !canceled {
			if !v.tapAt.IsZero() && now.Sub(v.tapAt) < 350*time.Millisecond && previewDistance(v.lastTap, at) < 24 {
				v.tapAt = time.Time{}
				v.toggleZoom(at)
			} else {
				v.tapAt, v.lastTap = now, at
			}
			return
		}
		v.tapAt = time.Time{}
		v.release(canceled, now.Sub(v.moveAt) < 95*time.Millisecond)
	}
}

// toggleZoom 切换适配大小和两倍半的阅读放大。
func (v *mobileImagePreview) toggleZoom(at ui.Point) {
	// 1. 保留指尖所指的内容。
	if v.readPose(v.motion.Peek()).scale > 1.02 {
		v.zoom(1, at)
	} else {
		v.zoom(2.5, at)
	}
}

// drag 先消耗图片的平移空间，再把同方向的余量送给外层手势。
func (v *mobileImagePreview) drag(dx, dy float32) {
	// 1. 反向时先收回之前推开的画布，再继续移动放大的图片。
	pose := v.pose.Peek()
	limit := v.panLimit(pose.scale)
	pan := func(position, outside, amount, maxTravel float32) (float32, float32) {
		if outside*amount < 0 {
			back := min(previewAbs(outside), previewAbs(amount))
			if amount < 0 {
				back = -back
			}
			outside, amount = outside+back, amount-back
		}
		target := min(maxTravel, max(-maxTravel, position+amount))
		return target, outside + amount - (target - position)
	}
	if v.gestureAxis == s.Horizontal {
		pose.x, pose.pageX = pan(pose.x, pose.pageX, dx, limit.X)
		pose.y = min(limit.Y, max(-limit.Y, pose.y+dy))
	} else {
		pose.y, pose.dismissY = pan(pose.y, pose.dismissY, dy, limit.Y)
		pose.x = min(limit.X, max(-limit.X, pose.x+dx))
	}
	v.pose.Set(pose)
}

// release 提交足够远或足够快的手势，否则从当前位置复位。
func (v *mobileImagePreview) release(canceled, fresh bool) {
	// 1. 速度与拖动方向一致时才可缩短距离门槛。
	pose, size := v.pose.Peek(), v.context.Size().Peek()
	if !canceled {
		if previewAbs(pose.dismissY) >= .25*size.Height || fresh && previewAbs(pose.dismissY) > 24 && v.velocity.Y*pose.dismissY > 0 && previewAbs(v.velocity.Y) > 850 {
			v.close()
			return
		}
		if previewAbs(pose.pageX) > .22*size.Width || fresh && previewAbs(pose.pageX) > 20 && v.velocity.X*pose.pageX > 0 && previewAbs(v.velocity.X) > 650 {
			delta := 1
			if pose.pageX > 0 {
				delta = -1
			}
			v.navigate(delta)
			return
		}
	}
	pose.pageX, pose.dismissY = 0, 0
	v.move(pose, v.theme.Motion.imagePreviewFlight(), nil)
}
