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
