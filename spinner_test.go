package kit

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestSpinnerGrid 检查九点布局、顺时针亮点与减少动效后的静态渲染。
func TestSpinnerGrid(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		size                        float32
		themeReduced, windowReduced bool
	}{
		{name: "animated", size: 30},
		{name: "theme reduced", size: 18, themeReduced: true},
		{name: "window reduced", size: 30, windowReduced: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			theme.Motion.Reduced = tc.themeReduced
			tt := ui.NewTester(func() { ApplyTheme(theme); Spinner(tc.size) }, 120, 80)
			defer tt.Close()
			if tc.windowReduced {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}

			// 1. 每格中心有圆点，格线处留空，中心点较淡。
			cell := int(tc.size) / 3
			inset := cell / 2
			first := tt.Image()
			bg := first.RGBAAt(100, 70)
			for row := range 3 {
				for col := range 3 {
					if first.RGBAAt(inset+col*cell, inset+row*cell) == bg {
						t.Fatalf("格子 (%d, %d) 没有圆点", col, row)
					}
				}
			}
			if first.RGBAAt(cell, inset) != bg {
				t.Fatal("圆点之间没有留空")
			}
			center := inset + cell
			if first.RGBAAt(center, center).R <= first.RGBAAt(inset, inset).R {
				t.Fatal("中心点不比左上角圆点淡")
			}

			// 2. 四分之一周期后亮点到右上角，中心保持不变；静态点阵整帧不变。
			tt.Advance(209 * time.Millisecond)
			second := tt.Image()
			if tc.themeReduced || tc.windowReduced {
				if !bytes.Equal(first.Pix, second.Pix) || tt.FrameRequested() {
					t.Fatal("减少动效时点阵仍在动画")
				}
				return
			}
			if second.RGBAAt(inset+2*cell, inset).R >= second.RGBAAt(inset, inset).R || second.RGBAAt(center, center) != first.RGBAAt(center, center) {
				t.Fatal("亮点没有顺时针移到右上角，或中心点发生变化")
			}
		})
	}
}

// TestSpinnerPixels 核对不同缩放、滚动和平移位置下九点的像素几何。
func TestSpinnerPixels(t *testing.T) {
	sizes := [...]float32{12, 14, 16, 24}
	for _, tc := range []struct {
		scale           float32
		diameters, gaps [len(sizes)]int
	}{
		{1, [4]int{3, 3, 4, 6}, [4]int{1, 1, 2, 2}},
		{1.25, [4]int{4, 4, 5, 7}, [4]int{1, 2, 2, 3}},
		{1.5, [4]int{4, 5, 6, 9}, [4]int{2, 2, 2, 3}},
		{1.75, [4]int{5, 6, 7, 10}, [4]int{2, 2, 3, 4}},
		{2, [4]int{6, 7, 8, 11}, [4]int{2, 3, 3, 5}},
		{2.625, [4]int{7, 9, 10, 15}, [4]int{3, 4, 4, 6}},
		{3, [4]int{9, 10, 11, 17}, [4]int{3, 4, 5, 7}},
	} {
		for i, size := range sizes {
			t.Run(fmt.Sprintf("%g/%g", tc.scale, size), func(t *testing.T) {
				theme := OneLight()
				theme.Motion.Reduced = true
				offset := ui.NewSignal(float32(0))
				var spinner, scroller ui.Element
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					scroller = ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Box().Style(s.Height(10), s.NoShrink(true))
						ui.Column().Style(s.PaddingX(10), s.Y(offset.Get)).Children(func() {
							spinner = Spinner(size).Style(s.MarginStart(func() float32 { return offset.Get() / 2 }))
						})
						ui.Box().Style(s.Height(64), s.NoShrink(true))
					})
				}, 64, 64)
				defer tt.Close()
				tt.SetScale(tc.scale)
				for _, at := range []struct{ shift, scroll float32 }{{0, 0}, {.2, 0}, {.5, 0}, {.9, 0}, {0, 1.7}, {.5, 2.3}} {
					offset.Set(at.shift)
					scroller.ScrollTo(0, at.scroll)
					tt.Frame()
					im := tt.Image()
					bg := im.RGBAAt(0, 0).R
					x, y := spinnerPixelRuns(im, bg, false), spinnerPixelRuns(im, bg, true)
					d, gap := tc.diameters[i], tc.gaps[i]
					step := d + gap
					if len(x) == 0 || len(y) == 0 {
						t.Fatal("no dots")
					}
					x0, y0 := x[0].X, y[0].X
					w, h := x[len(x)-1].Y-x0-2*step, y[len(y)-1].Y-y0-2*step
					if at.shift == 0 {
						for _, runs := range [][]image.Point{x, y} {
							if len(runs) != 3 {
								t.Fatalf("runs = %v, want three separated dots", runs)
							}
							for j, run := range runs {
								if run.Y-run.X != d || run.X != runs[0].X+j*step {
									t.Fatalf("runs = %v, want %d px diameter and %d px gap", runs, d, gap)
								}
							}
						}
						if at.scroll == 0 {
							center := spinner.Bounds().Center()
							span := float32(2*step + d)
							if math.Abs(float64(float32(x0)+span/2-center.X*tc.scale)) > .501 || math.Abs(float64(float32(y0)+span/2-center.Y*tc.scale)) > .501 {
								t.Fatalf("dots not centered: x=%v y=%v center=%v", x, y, center)
							}
						}
					} else if w < d || w > d+1 || h < d || h > d+1 {
						t.Fatalf("shift %g / scroll %g: x=%v y=%v, want span %d or %d px", at.shift, at.scroll, x, y, 2*step+d, 2*step+d+1)
					}
					// 小数平移允许各点出现相同的抗锯齿外缘，按整像素步距比较同帧的点。
					for row := range 3 {
						for col := range 3 {
							for dy := range h {
								for dx := range w {
									ref := im.RGBAAt(x0+dx, y0+dy).R
									got := im.RGBAAt(x0+col*step+dx, y0+row*step+dy).R
									if row == 1 && col == 1 {
										// 中心点有意较淡：折算后核对相同覆盖率，允许合成取整。
										if math.Abs(float64(bg-got)-float64(bg-ref)*.25/.48) <= 1.5 {
											continue
										}
									} else if got == ref {
										continue
									}
									t.Fatalf("shift %g / scroll %g: dot (%d,%d) pixel (%d,%d) = %d, reference %d", at.shift, at.scroll, col, row, dx, dy, got, ref)
								}
							}
						}
					}
				}
			})
		}
	}
}

// spinnerPixelRuns 返回某个轴上包含圆点墨迹的半开像素区间。
func spinnerPixelRuns(im *image.RGBA, bg uint8, vertical bool) []image.Point {
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	if vertical {
		w, h = h, w
	}
	var runs []image.Point
	for i := range w {
		for j := range h {
			x, y := i, j
			if vertical {
				x, y = j, i
			}
			if im.RGBAAt(x, y).R == bg {
				continue
			}
			if n := len(runs); n > 0 && runs[n-1].Y == i {
				runs[n-1].Y++
			} else {
				runs = append(runs, image.Pt(i, i+1))
			}
			break
		}
	}
	return runs
}

// TestPullRefreshSpinnerCenter 检查下拉刷新在完整一周中的圆弧，不把缺口当成偏心。
func TestPullRefreshSpinnerCenter(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 2.625} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			theme := OneLight()
			size := theme.Metrics.IconNav
			center := ui.Point{X: 24.5 + size/2, Y: 30.5 + size/2}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				draw := pullRefreshSpinner(theme)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *ui.Painter, _ ui.Rect) {
					draw(p, center, 1, true)
					p.AnimationFrame()
				})
			}, 80, 80)
			defer tt.Close()
			tt.SetScale(scale)
			// 每次采样推进 40ms，其中 Tester 自动推进一帧（16ms）。
			first := bytes.Clone(tt.Image().Pix)
			for phase := range 25 {
				frame := tt.Image()
				if phase == 12 && bytes.Equal(first, frame.Pix) {
					t.Error("约半秒后的画面与起始帧相同，图标没有转动")
				}
				if delta := spinnerOppositeRadii(frame, center, size, scale); delta > 0.48 {
					t.Fatalf("第 %d 帧圆弧的对向半径差 %.3fpx", phase, delta)
				}
				if phase < 24 {
					tt.Advance(24 * time.Millisecond)
				}
			}
			tt.Advance(24 * time.Millisecond)
			if !bytes.Equal(first, tt.Image().Pix) {
				t.Error("一秒后没有回到起始相位")
			}
		})
	}
}

// spinnerOppositeRadii 取画出的弧线中线。只比较两侧都画有弧的角度。
func spinnerOppositeRadii(im *image.RGBA, center ui.Point, size, scale float32) float64 {
	x, y := float64(center.X*scale), float64(center.Y*scale)
	bg := float64(im.RGBAAt(int(x), int(y)).R)
	sample := func(x, y float64) float64 {
		x, y = x-0.5, y-0.5
		i, j := int(x), int(y)
		dx, dy := x-float64(i), y-float64(j)
		a := float64(im.RGBAAt(i, j).R)*(1-dx) + float64(im.RGBAAt(i+1, j).R)*dx
		b := float64(im.RGBAAt(i, j+1).R)*(1-dx) + float64(im.RGBAAt(i+1, j+1).R)*dx
		return math.Abs(a*(1-dy) + b*dy - bg)
	}
	outer := float64(size*scale) / 2
	radius := func(dx, dy float64) float64 {
		var values [161]float64
		lo, step := outer*0.5, outer*0.5/160
		var peak float64
		for i := range values {
			r := lo + float64(i)*step
			values[i] = sample(x+r*dx, y+r*dy)
			peak = max(peak, values[i])
		}
		if peak < 50 {
			return 0
		}
		first, last := 0, len(values)-1
		for values[first] < peak/2 {
			first++
		}
		for values[last] < peak/2 {
			last--
		}
		if first == 0 || last == len(values)-1 || float64(last-first)*step < 0.5 {
			return 0
		}
		return lo + float64(first+last)*step/2
	}
	var deltas []float64
	for k := range 48 {
		dy, dx := math.Sincos(math.Pi * float64(k) / 48)
		a, b := radius(dx, dy), radius(-dx, -dy)
		if a > 0 && b > 0 {
			deltas = append(deltas, math.Abs(a-b))
		}
	}
	if len(deltas) < 24 {
		return math.Inf(1)
	}
	// 端帽与缺口附近仍可能出现交叉值，取大多数方向检验圆环。
	slices.Sort(deltas)
	return deltas[4*len(deltas)/5]
}
