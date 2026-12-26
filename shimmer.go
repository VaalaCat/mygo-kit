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
	return shimmerLabelWithInk(value, shimmerInk(GetTheme(), running))
}

func shimmerLabelWithInk(value func() string, ink func(int, int) s.Color) ui.Element {
	t := GetTheme()
	glyphs := ui.NewMemoFunc(func() []string { return textGraphemes(value()) }, nil)
	return t.TextRole(ui.Spans(func() []ui.Span {
		parts := glyphs.Get()
		spans := make([]ui.Span, len(parts))
		for i, glyph := range parts {
			spans[i] = ui.Span{Text: glyph, Style: s.TextColor(ink(i, len(parts)))}
		}
		return spans
	}).Style(s.NoWrap(true)), TextUI)
}

// shimmerInk 保持独立于正文的扫光相位。
func shimmerInk(t Theme, running func() bool) func(int, int) s.Color {
	c := ui.Current()
	phase := ui.NewSignal[*ui.Animated](nil)
	ui.Watch(func() bool { return running() && !t.Motion.Reduced && !c.Preferences().ReduceMotion }, func(active, _ bool) {
		if active {
			phase.Set(ui.Loop(2*time.Second, ui.Linear))
		} else {
			phase.Set(nil)
		}
	})
	return func(i, count int) s.Color {
		center := float32(-shimmerWidth)
		if loop := phase.Get(); loop != nil {
			center += loop.Get() * float32(count+2*shimmerWidth)
		}
		distance := float32(i) - center
		if distance < 0 {
			distance = -distance
		}
		return t.Colors.TextSecondary.Mix(t.Colors.Text, max(0, 1-distance/shimmerWidth))
	}
}
