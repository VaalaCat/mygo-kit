package kit

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestImage 验证资源错误重试和预览缩放。
func TestImage(t *testing.T) {
	// 1. 错误图片重试只调用应用回调。
	retries := 0
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		Image(ImageResource{Alt: "Photo", Error: "unavailable", Retry: func() { retries++ }})
	}, 400, 200)
	tt.Click("Retry image")
	if retries != 1 {
		t.Fatal(retries)
	}
	// 2. 预览状态由调用方持有，恢复原始大小不替换资源。
	state := ImagePreviewState{}
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 100, 60)))
	tt = ui.NewTester(func() {
		ApplyTheme(OneDark())
		ImagePreview(ImageResource{Source: bitmap, Alt: "Preview"}, &state).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 500, 300)
	tt.Click("Original size")
	if state.Mode.Peek() != ImageManual || state.Zoom.Peek() != 1 {
		t.Fatal(state)
	}
	tt.Click("Zoom in")
	if state.Zoom.Peek() <= 1 {
		t.Fatal(state)
	}
	tt.Click("Original size")
	if state.Mode.Peek() != ImageManual || state.Zoom.Peek() != 1 {
		t.Fatal(state)
	}
	tt.Click("Fit to window")
	if state.Mode.Peek() != ImageFit {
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
		{"zoomed out", 400, 200, ImagePreviewState{Mode: ui.NewSignal(ImageManual), Zoom: ui.NewSignal(float32(.5))}, image.Rect(150, 118, 350, 218), false},
		{"original size", 800, 400, ImagePreviewState{Mode: ui.NewSignal(ImageManual), Zoom: ui.NewSignal(float32(1))}, image.Rect(12, 36, 488, 300), true},
		{"original size wider than viewport", 800, 200, ImagePreviewState{Mode: ui.NewSignal(ImageManual), Zoom: ui.NewSignal(float32(1))}, image.Rect(12, 36, 488, 236), false},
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
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ImagePreview(ImageResource{Source: bitmap, Alt: "Preview"}, &tc.state).Style(s.Width(s.Fill), s.Height(s.Fill))
			}, 500, 300)
			for frameIndex := range 2 {
				if frameIndex == 0 && tc.state.Mode.Peek() != ImageFit {
					continue
				}
				if frameIndex != 0 {
					tt.Frame()
				}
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
					t.Fatalf("visible image at frame %d = %v, want %v", frameIndex, visible, tc.visible)
				}
			}
			// 2. 超出视口时可滚到右下角。
			if tc.scroll {
				tt.Scroll(ui.Point{X: 250, Y: 170}, 800, 400)
				if got := tt.Image().RGBAAt(460, 270); got != end {
					t.Fatalf("bottom-right mark = %v, want %v", got, end)
				}
			}
		})
	}
}

// TestImagePreviewDialog 验证自定义面板尺寸和切图控件保留内置关闭操作。
func TestImagePreviewDialog(t *testing.T) {
	for _, tc := range []struct {
		name   string
		custom bool
	}{{"default", false}, {"navigation", true}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 打开预览，按需添加切图控件。
			open := ui.NewSignal(true)
			var state ImagePreviewState
			index := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				resource := ImageResource{Alt: "Photo", Source: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 80, 60)))}
				if !tc.custom {
					ImagePreviewDialog(open, resource, &state)
					return
				}
				ImagePreviewDialog(open, resource, &state, func(panel ui.Element) {
					panel.Label("Preview panel").Style(s.Width(620), s.Height(320))
					panel.Children(func() {
						ui.Row().Children(func() {
							Button("Previous").OnClick(func() { index-- })
							Button("Next").OnClick(func() { index++ })
						})
					})
				})
			}, 800, 500)
			defer tt.Close()
			// 2. 实测面板尺寸，点击前后切图后从工具栏关闭。
			if tc.custom {
				if r, ok := tt.Find("Preview panel"); !ok || r.W != 620 || r.H != 320 {
					t.Fatalf("panel=%v found=%v", r, ok)
				}
				for _, step := range []struct {
					button string
					want   int
				}{{"Next", 1}, {"Previous", 0}} {
					if err := tt.Click(step.button); err != nil || index != step.want {
						t.Fatalf("%s: index=%d err=%v", step.button, index, err)
					}
				}
			}
			if err := tt.Click("Close"); err != nil || open.Peek() {
				t.Fatalf("close: open=%v err=%v", open.Peek(), err)
			}
		})
	}
}

// TestImagePreviewNavigation 验证模式按钮有焦点时，左右键优先切图，单图仍切换缩放模式。
func TestImagePreviewNavigation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		navigate bool
	}{{"single", false}, {"multiple", true}} {
		t.Run(tc.name, func(t *testing.T) {
			state := ImagePreviewState{}
			index := 0
			if tc.navigate {
				state.Navigate = func(delta int) { index += delta }
			}
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ImagePreviewDialog(ui.NewSignal(true), ImageResource{Alt: "Photo", Source: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 80, 60)))}, &state)
			}, 800, 500)
			defer tt.Close()
			if err := tt.Focus("Fit to window"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyRight)
			if tc.navigate {
				if index != 1 || state.Mode.Peek() != ImageFit {
					t.Fatalf("right: index=%d mode=%d", index, state.Mode.Peek())
				}
			} else if state.Mode.Peek() != ImageManual {
				t.Fatal("right did not select original size")
			}
			tt.Key(0, ui.KeyLeft)
			if index != 0 || state.Mode.Peek() != ImageFit {
				t.Fatalf("left: index=%d mode=%d", index, state.Mode.Peek())
			}
		})
	}
}

// TestImagePreviewFocusAfterNavigation 验证切图后关闭同一个弹窗，焦点回到原来的按钮。
func TestImagePreviewFocusAfterNavigation(t *testing.T) {
	index := ui.NewSignal(0)
	open := ui.NewSignal(false)
	photos := []ImageResource{{Alt: "First photo"}, {Alt: "Second photo"}}
	state := ImagePreviewState{Image: func() ImageResource { return photos[index.Get()] }, Navigate: func(delta int) { index.Set(index.Peek() + delta) }}
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		Button("Preview").OnClick(func() { open.Set(true) })
		ImagePreviewDialog(open, ImageResource{}, &state)
	}, 800, 500)
	defer tt.Close()
	if err := tt.Focus("Preview"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("First photo") {
		t.Fatal(tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Second photo") || tt.HasText("First photo") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("Close"); err != nil || open.Peek() || !tt.Focused("Preview") {
		t.Fatalf("focus restored=%v open=%v err=%v", tt.Focused("Preview"), open.Peek(), err)
	}
}

// TestMessageImage 检查横向图片栏中的缩略图等比缩放，宽图不会超出视口。
func TestMessageImage(t *testing.T) {
	for _, tc := range []struct {
		touch         bool
		width, height int
		wantW, wantH  float32
	}{{false, 480, 960, 80, 160}, {true, 480, 960, 80, 160}, {true, 1560, 400, 390, 100}, {true, 60, 40, 60, 40}} {
		bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, tc.width, tc.height)))
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			ApplyTheme(theme)
			strip := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
			strip.Children(func() {
				MessageImage(ImageResource{Source: bitmap, Alt: "Preview"}, strip)
			})
		}, 390, 844)
		tt.Frame()
		r, ok := tt.Find("Preview")
		tt.Close()
		if !ok || r.W != tc.wantW || r.H != tc.wantH {
			t.Fatalf("touch=%v source=%dx%d preview=%v", tc.touch, tc.width, tc.height, r)
		}
	}
}

// TestImagePinch 验证窄屏安全区、缩放中心和恢复适应。
func TestImagePinch(t *testing.T) {
	for _, top := range []float32{0, 47} {
		open := ui.NewSignal(false)
		state := ImagePreviewState{PageIndex: func() int { return 1 }, PageCount: 5}
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			ImagePreviewDialog(open, ImageResource{Source: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 780, 1560))), Alt: "Photo"}, &state)
		}, 390, 844)
		defer tt.Close()
		tt.SetInsets(top, 0, 34, 0)
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		close, _ := tt.Find("Close")
		page, _ := tt.Find("2 / 5")
		if page.X != 28 || close.Center().X != 340 || close.Center().Y != top+22 || !tt.HasText("2 / 5") {
			t.Errorf("close=%v text=%v", close, tt.Texts())
		}
		p := ui.Point{X: 150, Y: 350}
		before, _ := tt.Find("Photo")
		tt.Pinch(p, 2)
		tt.Frame()
		after, _ := tt.Find("Photo")
		if state.Mode.Peek() != ImageManual || abs(int(after.W-2*before.W)) > 1 || abs(int(after.X-(2*before.X-p.X))) > 1 || abs(int(after.Y-(2*before.Y-p.Y))) > 1 {
			t.Errorf("before=%v after=%v", before, after)
		}
		tt.Pinch(p, .25)
		tt.Frame()
		if state.Mode.Peek() != ImageFit {
			t.Fatal("not fit")
		}
		// 慢速张开时，每一帧的微小增量都要累积。
		for range 30 {
			tt.Pinch(p, 1.02)
		}
		tt.Frame()
		enlarged, _ := tt.Find("Photo")
		if ratio := enlarged.W / before.W; ratio < 1.80 || ratio > 1.82 {
			t.Errorf("30 slow pinch frames: ratio=%.4f", ratio)
		}
		tt.Pinch(p, .5)
		tt.Frame()
		restored, _ := tt.Find("Photo")
		if state.Mode.Peek() != ImageFit || restored.W != before.W {
			t.Fatalf("after shrinking: before=%v restored=%v", before, restored)
		}
	}
}

// TestImageGestureNavigation 验证双击放大、恢复与适应态水平翻页。
func TestImageGestureNavigation(t *testing.T) {
	for _, touch := range []bool{true, false} {
		open := ui.NewSignal(true)
		page := 1
		state := ImagePreviewState{PageIndex: func() int { return page }, PageCount: 3, Navigate: func(delta int) { page += delta }}
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
			ApplyTheme(theme)
			ImagePreviewDialog(open, ImageResource{Source: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 780, 1560))), Alt: "Photo"}, &state)
		}, 390, 844)
		defer tt.Close()
		tt.Advance(time.Second)
		tt.Frame()
		p := ui.Point{X: 200, Y: 380}
		tt.ClickCount(p, 2)
		if state.Mode.Peek() != ImageManual {
			t.Error("double click")
		}
		tt.ClickCount(p, 2)
		if state.Mode.Peek() != ImageFit {
			t.Error("reset")
		}
		tt.FingerDown(p)
		p.X -= 30
		tt.FingerMove(p)
		p.X -= 100
		tt.FingerMove(p)
		tt.FingerUp(p)
		if page != 2 {
			t.Errorf("page=%v", page)
		}
	}
}

// TestImagePreviewToolbarSpacing 验证桌面关闭按钮的同心留白和缩放控件分组。
func TestImagePreviewToolbarSpacing(t *testing.T) {
	for _, tc := range []struct {
		id    string
		inset float32
	}{{"workbench", 4}, {"floating", 2}, {"sharp", 4}} {
		t.Run(tc.id, func(t *testing.T) {
			theme, _ := BuildTheme(tc.id, "one", false)
			theme.Motion.Reduced = true
			state := ImagePreviewState{Mode: ui.NewSignal(ImageManual), Zoom: ui.NewSignal(float32(1.42))}
			bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 80, 60)))
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ImagePreviewDialog(ui.NewSignal(true), ImageResource{Alt: "Photo", Source: bitmap}, &state)
			}, 800, 500)
			defer tt.Close()
			bar, ok := tt.AccessByRole(ui.RoleToolbar, "")
			if !ok {
				t.Fatal("missing toolbar")
			}
			bounds := func(label string) ui.Rect {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatal(label)
				}
				return r
			}
			minus, zoom, plus, close := bounds("Zoom out"), bounds("142%"), bounds("Zoom in"), bounds("Close")
			if top, bottom, right := close.Y-bar.Bounds.Y, bar.Bounds.Y+bar.Bounds.H-close.Y-close.H, bar.Bounds.X+bar.Bounds.W-close.X-close.W; top != tc.inset || bottom != tc.inset || right != tc.inset {
				t.Fatalf("top/bottom/right = %g/%g/%g; want %g", top, bottom, right, tc.inset)
			}
			if a, b, c := zoom.X-minus.X-minus.W, plus.X-zoom.X-zoom.W, close.X-plus.X-plus.W; a != 4 || b != 4 || c != 8 {
				t.Fatalf("gaps = %g/%g/%g; want 4/4/8", a, b, c)
			}
			tt.MoveTo(close.Center())
			if !pixelNear(tt, close.Center().X, close.Y+1, theme.Colors.Hover, 1) {
				t.Error("close hover does not fill to its top edge")
			}
			if got, wantRounded := !pixelNear(tt, close.X+1, close.Y+1, theme.Colors.Hover, 1), tc.id != "sharp"; got != wantRounded {
				t.Error("close hover corner does not match outer corner")
			}
		})
	}
}

// TestImageShrinksWithRatio 检查大图缩窄到可用宽度时高度按原始比例缩小。
func TestImageShrinksWithRatio(t *testing.T) {
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1600, 800)))
	for _, tc := range []struct {
		name  string
		touch bool
	}{{"desktop", false}, {"touch", true}} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				ui.Column().Children(func() { Image(ImageResource{Source: bitmap, Alt: "Photo"}) })
			}, 400, 1000)
			defer tt.Close()
			tt.Frame()
			if r, ok := tt.Find("Photo"); !ok || r.W != 400 || r.H != 200 {
				t.Fatalf("image=%v", r)
			}
		})
	}
}
