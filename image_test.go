package kit

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestImage 验证资源错误重试和预览缩放。
func TestImage(t *testing.T) {
	// 1. 错误图片重试只调用应用回调。
	retries := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ApplyTheme(c, OneLight())
		Image(c, ImageResource{Alt: "Photo", Error: "unavailable", Retry: func() { retries++ }})
	}, 400, 200)
	tt.Click("Retry image")
	if retries != 1 {
		t.Fatal(retries)
	}
	// 2. 预览状态由调用方持有，恢复原始大小不替换资源。
	state := ImagePreviewState{}
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 100, 60)))
	tt = ui.NewTester(func(c *ui.Context) {
		ApplyTheme(c, OneDark())
		ImagePreview(c, ImageResource{Source: bitmap, Alt: "Preview"}, &state).Fill()
	}, 500, 300)
	tt.Click("Original size")
	if state.Mode != ImageManual || state.Zoom != 1 {
		t.Fatal(state)
	}
	tt.Click("Zoom in")
	if state.Zoom <= 1 {
		t.Fatal(state)
	}
	tt.Click("Original size")
	if state.Mode != ImageManual || state.Zoom != 1 {
		t.Fatal(state)
	}
	tt.Click("Fit to window")
	if state.Mode != ImageFit {
		t.Fatal(state)
	}
}

// TestImagePreviewAlignment 验证完整显示的图片居中，超出视口的图片从左上角开始滚动。
func TestImagePreviewAlignment(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		state         ImagePreviewState
		visible       image.Rectangle
		scroll        bool
	}{
		{"fit landscape", 800, 400, ImagePreviewState{}, image.Rect(12, 49, 488, 287), false},
		{"fit portrait", 400, 800, ImagePreviewState{}, image.Rect(184, 36, 316, 300), false},
		{"zoomed out", 400, 200, ImagePreviewState{Mode: ImageManual, Zoom: .5}, image.Rect(150, 118, 350, 218), false},
		{"original size", 800, 400, ImagePreviewState{Mode: ImageManual, Zoom: 1}, image.Rect(12, 36, 488, 300), true},
		{"original size wider than viewport", 800, 200, ImagePreviewState{Mode: ImageManual, Zoom: 1}, image.Rect(12, 36, 488, 236), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 用纯色位图测量实际可见区域；右下色块用于验证两轴都能滚动。
			picture := image.NewRGBA(image.Rect(0, 0, tc.width, tc.height))
			ink, end := color.RGBA{R: 34, G: 173, B: 129, A: 255}, color.RGBA{R: 221, G: 75, B: 44, A: 255}
			draw.Draw(picture, picture.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
			if tc.scroll {
				draw.Draw(picture, image.Rect(500, 280, tc.width, tc.height), image.NewUniform(end), image.Point{}, draw.Src)
			}
			bitmap := ui.NewBitmap(picture)
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				ImagePreview(c, ImageResource{Source: bitmap, Alt: "Preview"}, &tc.state).Fill()
			}, 500, 300)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			frame := tt.Image()
			var visible image.Rectangle
			for y := 36; y < 300; y++ {
				for x := range 500 {
					if pixel := frame.RGBAAt(x, y); pixel == ink || pixel == end {
						visible = visible.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if visible != tc.visible {
				t.Fatalf("visible image = %v, want %v", visible, tc.visible)
			}
			// 2. 超出视口时可滚到右下角。
			if tc.scroll {
				tt.Scroll(250, 170, 800, 400)
				if got := tt.Image().RGBAAt(460, 270); got != end {
					t.Fatalf("bottom-right mark = %v, want %v", got, end)
				}
			}
		})
	}
}
