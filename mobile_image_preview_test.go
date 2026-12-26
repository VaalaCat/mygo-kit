package kit

import (
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestMobileImagePreviewSVGZoom 验证高 DPI 超出原生栅格限制的 SVG 仍能读取放大内容。
func TestMobileImagePreviewSVGZoom(t *testing.T) {
	for _, scale := range []float32{2, 3} {
		name := "2x"
		if scale == 3 {
			name = "3x"
		}
		t.Run(name, func(t *testing.T) {
			open, page := ui.NewSignal(false), ui.NewSignal(0)
			svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="200"><rect width="400" height="200" fill="#e63618"/><rect x="167" y="0" width="66" height="200" fill="#0ba755"/><rect x="370" y="0" width="30" height="200" fill="#273bea"/></svg>`))
			otherSVG := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="200"><rect width="400" height="200" fill="#14418a"/><rect x="167" y="0" width="66" height="200" fill="#0ba755"/></svg>`))
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				trigger := ui.ButtonBase().Label("Open SVG").Style(s.Width(100), s.Height(50)).OnClick(func() { open.Set(true) })
				anchor := NewImagePreviewAnchor(trigger, false, open.Get)
				MobileImagePreview(open, MobileImagePreviewOpt{
					Page: page.Get, SelectPage: page.Set, Count: func() int { return 2 },
					Image: func(i int) ImageResource {
						return ImageResource{Source: []*ui.SVG{svg, otherSVG}[i], Alt: "test svg"}
					},
					Anchor: func(int) ImagePreviewAnchor { return anchor },
				})
			}, 390, 700)
			defer tt.Close()
			tt.SetScale(scale)
			if err := tt.Click("Open SVG"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(500 * time.Millisecond)
			zoomIn := func() {
				t.Helper()
				a, b := ui.Point{X: 175, Y: 360}, ui.Point{X: 215, Y: 360}
				// 异步放大纹理可能比测试时钟的第一轮手势更晚就绪。
				deadline := time.Now().Add(time.Second)
				for {
					tt.Touch(1, ui.TouchBegan, a)
					tt.Touch(2, ui.TouchBegan, b)
					tt.Touch(2, ui.TouchMoved, ui.Point{X: 535, Y: 360})
					tt.Touch(2, ui.TouchEnded, ui.Point{X: 535, Y: 360})
					tt.Touch(1, ui.TouchEnded, a)
					frame := tt.Image()
					at := frame.RGBAAt(int(372*scale), int(360*scale))
					if at.G > 140 && at.R < 30 {
						return
					}
					if time.Now().After(deadline) {
						t.Fatalf("maximum zoom did not paint SVG, sample=%v frame=%v", at, frame.Bounds())
					}
					time.Sleep(10 * time.Millisecond)
				}
			}
			zoomIn()
			// 把第一张放大图平移到远端，再打开第二张，替换放大纹理。
			start, end := ui.Point{X: 180, Y: 360}, ui.Point{X: -2050, Y: 360}
			tt.Touch(1, ui.TouchBegan, start)
			tt.Touch(1, ui.TouchMoved, end)
			tt.Touch(1, ui.TouchCanceled, end)
			tt.Advance(450 * time.Millisecond)
			tt.Key(0, ui.KeyRight)
			tt.Advance(300 * time.Millisecond)
			if page.Peek() != 1 {
				t.Fatal("did not navigate to second SVG")
			}
			zoomIn()
			tt.Key(0, ui.KeyLeft)
			// 第一张返回时先绘制受限姿态，不用旧平移量把原图推离屏幕。
			tt.Advance(130 * time.Millisecond)
			if at := tt.Image().RGBAAt(int(110*scale), int(360*scale)); at.R < 195 {
				t.Fatalf("incoming SVG with pending raster left a blank frame: %v", at)
			}
			tt.Advance(160 * time.Millisecond)
			if at := tt.Image().RGBAAt(int(110*scale), int(360*scale)); page.Peek() != 0 || at.R < 195 {
				t.Fatalf("returning SVG with pending raster left a blank frame: page=%d pixel=%v", page.Peek(), at)
			}
			// 不再发任何输入；纹理送达后主动刷新并恢复放大、平移。
			deadline := time.Now().Add(time.Second)
			for {
				tt.Advance(40 * time.Millisecond)
				at := tt.Image().RGBAAt(int(225*scale), int(360*scale))
				if at.B > 210 && at.R < 80 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("raster completion did not restore the saved pose: %v", at)
				}
				time.Sleep(10 * time.Millisecond)
			}
		})
	}
}
