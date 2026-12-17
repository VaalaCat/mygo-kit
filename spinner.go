package kit

import (
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

const spinnerPeriod = time.Second

// Spinner 创建旋转的加载图标，颜色跟随文字；减少动画时保持静止。
func Spinner(size float32) ui.Element {
	// 1. 图标使用次要色，调用方可继续覆盖 TextColor。

	t := GetTheme()

	icon := ui.Icon(IconLoader).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
	// 2. 仅在允许动画时按每秒一圈旋转。
	if !t.Motion.Reduced {
		phase := ui.Loop(spinnerPeriod, ui.Linear)
		icon.Style(s.Dynamic(func() s.Attr { return s.Rotate(phase.Get() * 360) }))
	}
	return icon
}

// pullRefreshSpinner 在刷新框架给定的位置绘制标准加载图标。
func pullRefreshSpinner(t Theme) func(*ui.Painter, ui.Point, float32, bool) {
	return func(p *ui.Painter, center ui.Point, progress float32, refreshing bool) {
		// 1. 轻拉时随进度转入，松开后继续旋转；回弹使用现有进度淡出。
		angle := float32(0)
		if !t.Motion.Reduced && !p.ReduceMotion() {
			angle = (progress - 1) * 180
			if refreshing {
				angle = float32(p.Now().UnixNano()%int64(spinnerPeriod)) / float32(spinnerPeriod) * 360
			}
		}
		// 2. 与 Spinner 共用图标、文字色和转速。
		size := t.Metrics.IconNav
		bounds := ui.Rect{X: center.X - size/2, Y: center.Y - size/2, W: size, H: size}
		p.Transform(ui.Rotation(angle).Around(center.X, center.Y), func() {
			p.Icon(IconLoader, bounds, t.Colors.TextSecondary.Alpha(progress))
		})
	}
}
