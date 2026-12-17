package kit

import (
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// shimmerWidth 是高亮带两侧各覆盖的字素数。
const shimmerWidth = 4

// Shimmer 显示次要色单行文字，并让高亮从左向右扫过；减少动画时保持静态。
func Shimmer(value string) ui.Element {
	return shimmerLabel(func() string { return value }, func() bool { return true }).Style(s.NoShrink(true))
}

// shimmerLabel 用同一个文字节点排版整段内容，微光只改变字素颜色。
func shimmerLabel(value func() string, running func() bool) ui.Element {
	c := ui.Current()
	t := GetTheme()
	phase := ui.NewSignal[*ui.Animated](nil)
	ui.Watch(func() bool { return running() && !t.Motion.Reduced && !c.Preferences().ReduceMotion }, func(active, _ bool) {
		if active {
			phase.Set(ui.Loop(2*time.Second, ui.Linear))
		} else {
			phase.Set(nil)
		}
	})
	glyphs := ui.NewMemoFunc(func() []string { return textGraphemes(value()) }, nil)
	return t.TextRole(ui.Spans(func() []ui.Span {
		parts := glyphs.Get()
		center := float32(-shimmerWidth)
		if loop := phase.Get(); loop != nil {
			center += loop.Get() * float32(len(parts)+2*shimmerWidth)
		}
		spans := make([]ui.Span, len(parts))
		for i, glyph := range parts {
			distance := float32(i) - center
			if distance < 0 {
				distance = -distance
			}
			strength := max(0, 1-distance/shimmerWidth)
			spans[i] = ui.Span{Text: glyph, Style: s.TextColor(t.Colors.TextSecondary.Mix(t.Colors.Text, strength))}
		}
		return spans
	}).Style(s.NoWrap(true)), TextUI)
}
