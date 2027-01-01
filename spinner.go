package kit

import (
	"math"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Spinner 绘制九点加载指示器，外圈亮点顺时针流动。
func Spinner(size float32) ui.Element { return spinnerWithColor(size, GetTheme().Colors.Text) }

// spinnerWithColor 绘制指定颜色的九点指示器。
func spinnerWithColor(size float32, ink s.Color) ui.Element {
	// 1. 以九宫格中心定位圆点，外圈从左上角顺时针排列。
	t := GetTheme()
	ring := [...]ui.Point{{}, {X: 1}, {X: 2}, {X: 2, Y: 1}, {X: 2, Y: 2}, {X: 1, Y: 2}, {Y: 2}, {Y: 1}}
	phase := loadingPhase(t.Motion, t.Motion.spinnerPeriod)
	spinner := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true))

	// 2. 相位变化时重绘点阵，不改布局。
	if !t.Motion.Reduced {
		ui.Watch(func() float32 {
			if loop := phase.Get(); loop != nil {
				return loop.Get()
			}
			return -1
		}, func(_, _ float32) { spinner.Repaint() })
	}
	return spinner.Draw(func(p *ui.Painter, box ui.Rect) {
		// 1. 在设备像素中确定点径、间距和整组起点。
		scale := p.Scale()
		round := func(px float32) float32 { return float32(math.Round(float64(px))) }
		diameterPx := round(size * scale * 2.6 / 11)
		gapPx := round(size * scale * (1.0/3 - 2.6/11))
		span := 3*diameterPx + 2*gapPx
		center := box.Center()
		x := round(center.X*scale-span/2) / scale
		y := round(center.Y*scale-span/2) / scale
		cell, diameter := (diameterPx+gapPx)/scale, diameterPx/scale
		radius := diameter / 2
		// 2. 绘制常亮中心点及亮度随相位变化的外圈。
		p.Fill(ui.Rect{X: x + cell, Y: y + cell, W: diameter, H: diameter}, ink.Alpha(.25), radius)
		loop := phase.Peek()
		var progress float64
		if loop != nil {
			progress = float64(loop.Peek())
		}
		for i, dot := range ring {
			alpha := float32(.48)
			if loop != nil {
				angle := 2 * math.Pi * (progress - float64(i)/float64(len(ring)))
				pulse := (1 + math.Cos(angle)) / 2
				alpha = .22 + .78*float32(pulse*pulse)
			}
			p.Fill(ui.Rect{X: x + dot.X*cell, Y: y + dot.Y*cell, W: diameter, H: diameter}, ink.Alpha(alpha), radius)
		}
	})
}

// loadingPhase 按主题和窗口的动效偏好启停加载动画。
func loadingPhase(motion Motion, period time.Duration) *ui.Signal[*ui.Animated] {
	// 1. 主题关闭动效时使用静态相位。
	phase := ui.NewSignal[*ui.Animated](nil)
	if motion.Reduced {
		return phase
	}

	// 2. 窗口允许动效时启动循环，关闭时释放循环。
	window := ui.Current()
	ui.Watch(func() bool { return !window.Preferences().ReduceMotion }, func(animate, _ bool) {
		if !animate {
			phase.Set(nil)
			return
		}
		phase.Set(ui.Loop(period, ui.Linear))
	})
	return phase
}

const pullRefreshSpinnerPeriod = time.Second

// pullRefreshSpinner 在刷新框架给定的位置绘制标准加载图标。
func pullRefreshSpinner(t Theme) func(*ui.Painter, ui.Point, float32, bool) {
	return func(p *ui.Painter, center ui.Point, progress float32, refreshing bool) {
		// 1. 轻拉时随进度转入，松开后继续旋转；回弹使用现有进度淡出。
		angle := float32(0)
		if !t.Motion.Reduced && !p.ReduceMotion() {
			angle = (progress - 1) * 180
			if refreshing {
				angle = float32(p.Now().UnixNano()%int64(pullRefreshSpinnerPeriod)) / float32(pullRefreshSpinnerPeriod) * 360
			}
		}
		// 2. 按主题尺寸和次要文字色绘制刷新图标。
		size := t.Metrics.IconNav
		bounds := ui.Rect{X: center.X - size/2, Y: center.Y - size/2, W: size, H: size}
		p.Transform(ui.Rotation(angle).Around(center.X, center.Y), func() {
			p.IconWithPlacement(IconLoader, bounds, t.Colors.TextSecondary.Alpha(progress), ui.IconContinuous)
		})
	}
}
