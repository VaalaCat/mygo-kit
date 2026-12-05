package kit

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// ImageResource 是调用方准备好的图片及加载状态；本库不读磁盘或下载。
type ImageResource struct {
	Source  ui.ImageSource
	Alt     string
	Loading bool
	Error   string
	Retry   func()
}

// Image 显示直角图片或明确的加载／错误内容。
func Image(c *ui.Context, image ImageResource) ui.Element {
	// 1. 不可用资源保留可访问说明与重试入口。
	t := GetTheme(c)
	if image.Source == nil {
		box := ui.Column(c).Radius(t.Metrics.RadiusLarge).Padding(t.Space(2)).Gap(t.Space(1)).Background(t.Colors.Panel).Role(ui.RoleImage).Label(image.Alt)
		box.Children(func() {
			label := image.Alt
			if image.Loading {
				label = text(c, "loadingImage")
			}
			if image.Error != "" {
				label = image.Error
			}
			if label == "" {
				label = text(c, "imageUnavailable")
			}
			t.TextRole(ui.Text(c, label), TextCaption).TextColor(t.Colors.Muted)
			if image.Error != "" && image.Retry != nil && Button(c, text(c, "retryImage")).Clicked() {
				image.Retry()
			}
		})
		return box
	}
	// 2. 按原始宽高比绘制，不添加隐式圆角。
	w, h := ui.ImageSize(image.Source)
	e := ui.Image(c, image.Source).Radius(t.Metrics.Radius).Label(image.Alt).MaxWidthPercent(100)
	if w > 0 && h > 0 {
		e.AspectRatio(w / h)
	}
	return e
}

// 图片预览零值适应窗口；手动模式用 Zoom 指定倍率，原始大小为 1。
const (
	ImageFit = iota
	ImageManual
)

// ImagePreviewState 保存当前缩放模式和手动倍率。
type ImagePreviewState struct {
	Mode int
	Zoom float32
}

// ImagePreview 显示图片、缩放工具栏和双向滚动区域。
func ImagePreview(c *ui.Context, image ImageResource, state *ImagePreviewState) ui.Element {
	// 1. 内嵌预览使用相同的工具栏和图片区域。
	return imagePreview(c, image, state, nil, nil)
}

// ImageFilePreview 在缩放工具栏左边放文件页的路径，不再显示独立图片标题。
func ImageFilePreview(c *ui.Context, image ImageResource, state *ImagePreviewState, path func()) ui.Element {
	return imagePreview(c, image, state, nil, path)
}

// ImagePreviewDialog 在模态弹窗中预览一张图片；可点击关闭或按 Esc。
func ImagePreviewDialog(c *ui.Context, open *bool, image ImageResource, state *ImagePreviewState) ui.Element {
	// 1. 保留统一的遮罩、焦点管理和 Esc，使用预览自己的标题栏。
	t := GetTheme(c)
	if image.Alt == "" {
		image.Alt = text(c, "imagePreview")
	}
	return ui.DialogBase(c, open, func(back, panel ui.Element) {
		dialogFrame(back, panel, &t, image.Alt)
		panel.Children(func() { imagePreview(c, image, state, open, nil).Grow(1).MinHeight(0) })
	})
}

// imagePreview 绘制工具栏与该工具栏控制的图片。
func imagePreview(c *ui.Context, image ImageResource, state *ImagePreviewState, open *bool, path func()) ui.Element {
	// 1. 按图片实际像素和预览区尺寸计算显示比例。
	t := GetTheme(c)
	inset := t.Space(3)
	headerHeight := t.Metrics.HeaderHeight
	if state.Zoom <= 0 {
		state.Zoom = 1
	}
	root := ui.Column(c).Gap(0).Background(t.Colors.Editor)
	bounds := root.LayoutBounds()
	viewportWidth, viewportHeight := bounds.W-2*inset, bounds.H-headerHeight
	w, h := ui.ImageSize(image.Source)
	fit := float32(1)
	if w > 0 && h > 0 && viewportWidth > 0 && viewportHeight > 0 {
		fit = min(viewportWidth/w, viewportHeight/h)
	}
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if image.Source != nil && (r.W != bounds.W || r.H != bounds.H) {
			p.AnimationFrame()
		}
	})
	scale := func() float32 {
		if state.Mode == ImageFit {
			return fit
		}
		return state.Zoom
	}
	title := image.Alt
	if title == "" {
		title = text(c, "imagePreview")
	}
	root.Children(func() {
		// 2. 标题可省略，缩放模式、比例和关闭保持在同一水平线上。
		ui.Row(c).Height(headerHeight).Shrink(0).Padding(0, inset).Gap(t.Space(2)).AlignItems(ui.Center).Background(t.Colors.Panel).Role(ui.RoleToolbar).Children(func() {
			if path != nil {
				path()
			} else {
				t.TextRole(ui.Text(c, title).SingleLine().Ellipsis("…").Grow(1).Shrink(1).MinWidth(0), TextUI)
			}
			modes := []SegmentedItem{{Label: text(c, "fit")}, {Label: text(c, "originalSize")}}
			if SegmentedWith(c, &state.Mode, modes, SegmentedOpt{Toolbar: true}).Label(text(c, "imageZoomMode")).Changed() && state.Mode == ImageManual {
				state.Zoom = 1
			}
			ui.Row(c).Shrink(0).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
				if IconButtonTip(c.Key("zoom-out"), IconMinus, text(c, "zoomOut")).Disabled(image.Source == nil || scale() <= .1).Clicked() {
					state.Zoom, state.Mode = max(.1, scale()/1.25), ImageManual
					c.AnimationFrame()
				}
				percentage := "—"
				if image.Source != nil {
					percentage = fmt.Sprintf("%d%%", int(math.Round(float64(scale())*100)))
				}
				t.TextRole(ui.Text(c, percentage).SingleLine().Width(t.Space(8)+t.Space(2)).TextAlign(ui.Center), TextToken).TextColor(t.Colors.Muted)
				if IconButtonTip(c.Key("zoom-in"), IconPlus, text(c, "zoomIn")).Disabled(image.Source == nil || scale() >= 8).Clicked() {
					state.Zoom, state.Mode = min(8, scale()*1.25), ImageManual
					c.AnimationFrame()
				}
			})
			if open != nil && IconButtonTip(c.Key("close"), IconX, text(c, "close")).Clicked() {
				*open = false
			}
		})
		// 3. 能完整显示的图片在视口内居中，超出时从左上角开始滚动。
		ui.ScrollBoth(c).Grow(1).MinHeight(0).Margin(0, inset).Children(func() {
			if image.Source == nil {
				Image(c, image)
				return
			}
			content := ui.Row(c).Gap(0)
			if viewportWidth > 0 && viewportHeight > 0 && scale() <= fit {
				content.MinWidth(viewportWidth).MinHeight(viewportHeight).Center()
			}
			content.Children(func() {
				ui.Image(c, image.Source).Size(w*scale(), h*scale()).Shrink(0).Label(image.Alt)
			})
		})
	})
	return root
}
