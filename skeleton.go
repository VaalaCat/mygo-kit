package kit

import (
	"math"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// SkeletonBlock 显示撑满可用宽度的标准区块占位。
func SkeletonBlock() ui.Element {
	// 1. 按主题的标准区块高度绘制骨架。
	t := GetTheme()
	return skeleton(t, t.Metrics.skeletonBlockHeight, t.Metrics.RadiusLarge, loadingPhase(t.Motion, t.Motion.skeletonPeriod))
}

// SkeletonLine 显示撑满可用宽度的紧凑条状占位。
func SkeletonLine() ui.Element {
	// 1. 按主题的紧凑条状高度绘制骨架。
	t := GetTheme()
	return skeleton(t, t.Metrics.skeletonLineHeight, t.Metrics.Radius, loadingPhase(t.Motion, t.Motion.skeletonPeriod))
}

// ConversationSkeleton 在消息列顶部显示两组正文占位。
func ConversationSkeleton() ui.Element {
	// 1. 沿用正文的顶部留白、两侧内距和最大宽度。
	t := GetTheme()
	phase := loadingPhase(t.Motion, t.Motion.skeletonPeriod)
	return ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(4), t.Metrics.MessageInset)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(t.Metrics.MessageMaxWidth), s.Gap(t.Space(6))).Children(func() {
			// 2. 两组消息共用同一呼吸相位；最后一行较短。
			for _, group := range [][3]float32{{100, 86, 48}, {100, 76, 38}} {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
					for _, width := range group {
						skeleton(t, t.Space(3), t.Metrics.Radius, phase).Style(s.Width(s.Percent(width)))
					}
				})
			}
		})
	})
}

// skeleton 绘制圆角占位并按加载相位调节透明度。
func skeleton(t Theme, height, radius float32, phase *ui.Signal[*ui.Animated]) ui.Element {
	// 1. 以主题前景色的低透明度填充占位。
	block := ui.Box().Style(s.Width(s.Fill), s.Height(height), s.NoShrink(true), s.Radius(radius), s.Background(t.Colors.Text.Alpha(.14)))
	if t.Motion.Reduced {
		return block
	}

	// 2. 动效只改变占位透明度，减少动效时保持静态。
	return block.Style(ui.LiveOpacity(func() float32 {
		if loop := phase.Get(); loop != nil {
			return .8 + .2*float32(math.Cos(2*math.Pi*float64(loop.Get())))
		}
		return 1
	}))
}
