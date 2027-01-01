package kit

import (
	"fmt"
	"math"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// ProgressRing 改用警告色、危险色的比例。
const (
	progressWarning = 0.85
	progressDanger  = 0.95
)

// progressRingMinArc 是环形进度弧的最小可见比例（8°）：很低的非零占比也要画出一段弧，读起来才是仪表而不是转圈。
const progressRingMinArc = 8.0 / 360

// ProgressRing 创建环形进度，value 为 0 到 1 的比例，用于上下文用量；达到 0.85 时改用警告色，达到 0.95 时改用危险色。
// value 大于 0 时弧长至少 8°，value 为 0 时只有底环；可访问名称始终是真实百分比。
func ProgressRing(value float32, size float32) ui.Element {
	// 1. 比例限制在 0 到 1，达到阈值后切换颜色。
	t := GetTheme()
	value = min(max(value, 0), 1)
	fg := t.Colors.Accent
	if value >= progressDanger {
		fg = t.Colors.Danger
	} else if value >= progressWarning {
		fg = t.Colors.Warning
	}
	return progressRing(value, size, fg)
}

// ToolbarProgressRing 用工具栏次要色显示用量，文字和弧线都不与发送按钮争夺强调色。
func ToolbarProgressRing(value, size float32) ui.Element {
	if !(value >= .01) {
		value = 0
	}
	return progressRing(min(value, 1), size, GetTheme().Colors.TextSecondary)
}

func progressRing(value, size float32, fg s.Color) ui.Element {
	t := GetTheme()
	// 底环用边线色，进度弧从顶部顺时针绘制。
	stroke := float32(2)
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Role(ui.RoleProgress).Label(fmt.Sprintf("%d%%", int(math.Round(float64(value)*100)))).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, radius := r.X+r.W/2, r.Y+r.H/2, (min(r.W, r.H)-stroke)/2
		p.StrokePath((&ui.Path{}).Circle(cx, cy, radius), stroke, t.Colors.Border)
		if value <= 0 {
			return
		}
		arc := &ui.Path{}
		sweep := max(float64(value), progressRingMinArc)
		steps := max(int(math.Ceil(sweep*64)), 2)
		for i := 0; i <= steps; i++ {
			angle := -math.Pi/2 + 2*math.Pi*sweep*float64(i)/float64(steps)
			x, y := cx+radius*float32(math.Cos(angle)), cy+radius*float32(math.Sin(angle))
			if i == 0 {
				arc.MoveTo(x, y)
			} else {
				arc.LineTo(x, y)
			}
		}
		p.StrokePath(arc.Cap(ui.RoundCap), stroke, fg)
	})
}

// ProgressBar 创建 4 高的线性进度条，value 为 0 到 1 的比例：悬停色轨道，强调色填充，两端圆角，宽度由所在容器决定。
func ProgressBar(value float32) ui.Element {
	t := GetTheme()
	value = min(max(value, 0), 1)
	return progressBar(func() float32 { return value }, t.Space(1), t.Colors.Hover).Label(fmt.Sprintf("%d%%", int(math.Round(float64(value)*100))))
}

// InlineProgressBar 在紧凑行内显示 2pt 进度，不改变行高。
func InlineProgressBar(label string, value func() float32) ui.Element {
	t := GetTheme()
	normalized := func() float32 { return min(1, max(0, value())) }
	animated := ui.NewAnimated(ui.Untrack(normalized), t.Motion.micro())
	ui.Watch(normalized, func(v, _ float32) { animated.Set(v) })
	return progressBar(animated.Get, 2, t.Colors.BorderVariant).Label(label).Range(0, 1, func() float64 { return float64(normalized()) }).Value(func() string { return fmt.Sprintf("%.0f%%", 100*normalized()) })
}

func progressBar(value func() float32, height float32, background s.Color) ui.Element {
	t := GetTheme()
	radius := height / 2
	bar := ui.Box().Style(s.Height(height), s.NoShrink(true), s.Radius(radius), s.Background(background)).Role(ui.RoleProgress)
	ui.Effect(func() { value(); bar.Repaint() })
	return bar.Draw(func(p *ui.Painter, r ui.Rect) {
		if v := value(); v > 0 {
			r.W *= v
			p.Fill(r, t.Colors.Accent, min(radius, r.W/2))
		}
	})
}

// ContextUsageMeter 绘制分类占比和自动压缩阈值。
func ContextUsageMeter(percent, used string, counts [6]int, window, threshold int, thresholdLabel string) {
	t := GetTheme()
	colors := t.contextUsageColors()
	ui.Column().Style(s.Gap(t.Space(1)), s.MarginBottom(t.Space(2))).Children(func() {
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Baseline)).Children(func() {
			t.TextRole(ui.Text(percent), TextUI)
			t.TextRole(ui.Text(used).Selectable(), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
		})
		ui.Box().Style(s.Height(t.Space(3)), s.NoShrink(true)).Role(ui.RoleProgress).Label(percent).Draw(func(p *ui.Painter, r ui.Rect) {
			bar := ui.Rect{X: r.X, Y: r.Y + 1, W: r.W, H: r.H - 2}
			p.Fill(bar, t.Colors.Hover, 0)
			if window <= 0 {
				return
			}
			x := bar.X
			for i, n := range counts {
				w := min(bar.W*float32(max(0, n))/float32(window), bar.X+bar.W-x)
				if w > 0 {
					p.Fill(ui.Rect{X: x, Y: bar.Y, W: w, H: bar.H}, colors[i], 0)
					x += w
				}
			}
			if threshold > 0 {
				x := min(bar.X+bar.W-1, bar.X+bar.W*float32(threshold)/float32(window))
				p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: r.H}, t.Colors.Text, 0)
			}
		})
		if threshold > 0 {
			t.TextRole(ui.Text(thresholdLabel).Selectable(), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
		}
	})
}

// ContextUsageGroup 显示分类色块，展开箭头单独占最右一列。
func ContextUsageGroup(i int, label, value string, open *ui.Signal[bool], expandable bool, changed func()) {
	t := GetTheme()
	contextUsageRow(label, value, func() {
		ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2)), s.Background(t.contextUsageColors()[i]))
	}, open.Get, expandable, func() {
		if expandable {
			open.Set(!open.Peek())
			changed()
		}
	})
}

// ContextUsageItem 对齐来源条目和最近请求数据的数字列。
func ContextUsageItem(label, value string, indented bool, activate func()) {
	var leading func()
	if indented {
		leading = func() { ui.Box().Style(s.Width(GetTheme().Space(2))) }
	}
	contextUsageRow(label, value, leading, nil, false, activate)
}

func contextUsageRow(label, value string, leading func(), expanded func() bool, arrow bool, activate func()) {
	t := GetTheme()
	var row ui.Element
	if activate == nil {
		row = ui.Row()
	} else {
		row = ui.ButtonBase().Label(label).OnClick(activate)
		styleSelectableRow(row, func() bool { return arrow && expanded() }, 0, t.Metrics.RadiusMin)
	}
	row.Style(s.Width(s.Fill), s.NoShrink(true), s.Height(t.Metrics.ControlHeight), s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
		if leading != nil {
			leading()
		}
		t.TextRole(ui.Text(label), TextUI).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(t.Colors.Text))
		t.TextRole(ui.Text(value), TextToken).Style(s.NoShrink(true))
		ui.Row().Style(s.Width(IconSizeSmall), s.NoShrink(true), s.Align(s.Center)).Children(func() {
			if arrow {
				ui.DynamicOn(expanded, func(open bool) {
					icon := IconChevronRight
					if open {
						icon = IconChevronDown
					}
					ui.Icon(icon).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.TextColor(t.Colors.TextSecondary))
				})
			}
		})
	})
}

// ContextUsageBody 固定分类栏的左右起点和节奏。
func ContextUsageBody(body func()) {
	t := GetTheme()
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(t.Space(3))).Children(func() { ui.Column().Style(s.Width(s.Fill), s.Gap(0), s.NoShrink(true)).Children(body) })
}

// ContextUsageSection 与用量条和分类从同一列起排。
func ContextUsageSection(title string) {
	t := GetTheme()
	t.TextRole(ui.Text(title), TextCaption).Style(s.MarginTop(t.Space(2)), s.MinHeight(t.Metrics.ControlHeight), s.TextColor(t.Colors.TextSecondary))
}

func (t Theme) contextUsageColors() [6]s.Color {
	model, _ := t.TrajectoryColors("Assistant")
	tool, _ := t.TrajectoryColors("Tool")
	user, _ := t.TrajectoryColors("User")
	return [6]s.Color{t.Colors.TextSecondary, model, tool, user, model.Mix(t.Colors.Canvas, .5), t.Colors.Success}
}
