package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// SegmentedItem 是分段控件的一段：Icon 可为空，Label 同时是可访问名称，Tooltip 可为空。
type SegmentedItem struct {
	Icon    *ui.SVG
	Label   string
	Tooltip string
}

// SegmentedOpt 指定分段控件的宽度方式。
type SegmentedOpt struct {
	// FullWidth 让整条控件占满所在容器宽度、各段等宽；默认各段贴合自己的内容。
	FullWidth bool
	// Toolbar 使用次要前景和选中底色，重复激活当前段也通知调用方。
	Toolbar bool
}

// Segmented 创建只有文字的分段控件，宽度贴合内容；见 SegmentedWith。
func Segmented(selected *ui.Signal[int], labels []string) ui.Element {
	// 1. 文字转成没有图标和提示的分段，交给 SegmentedWith。
	items := make([]SegmentedItem, len(labels))
	for i, label := range labels {
		items[i] = SegmentedItem{Label: label}
	}
	return SegmentedWith(selected, items, SegmentedOpt{})
}

// SegmentedWith 创建一组间隔 4、各自圆角 4 的分段按钮。选中段用强调色浅底，方向键切换。
// 默认贴合内容，FullWidth 时各段等宽。整组是一个 Tab 停靠点，调用方用 Label 给出可访问名称。
func SegmentedWith(selected *ui.Signal[int], items []SegmentedItem, opt SegmentedOpt) ui.Element {
	// 1. 复用 SegmentedBase 的单选、方向键和无障碍语义；组本身不画外框。
	t := GetTheme()
	parts := ui.SegmentedBase(selected)

	parts.Group.Style(s.Height(t.Metrics.ControlHeight), s.Gap(t.Space(1)), s.Align(s.Stretch))
	if opt.FullWidth {
		parts.Group.Style(s.Width(s.Percent(100)))
	}
	radius := t.Metrics.Radius
	var inset float32
	if t.Touch && opt.FullWidth {
		inset = t.Space(1)
		parts.Group.Style(s.Height(t.Metrics.MinTargetSize), s.NoShrink(true), s.Gap(0), s.Background(t.Colors.Inset), s.Radius(radius))
		radius = t.NestedRadius(radius, inset)
	}
	// 2. 每段是一个单选按钮：图标（12）加文字居中；全宽时各段平分，否则贴合内容。
	parts.Group.Children(func() {
		for i, item := range items {
			segment := parts.Segment().Style(s.Padding(0, t.ControlInset()), s.Gap(t.Space(1)), s.Radius(radius), s.Justify(s.Center), s.Align(s.Center)).Label(item.Label).FocusRing(false)
			if t.Touch && opt.FullWidth {
				segment.Style(s.Height(t.Metrics.MinTargetSize))
			}
			if opt.FullWidth {
				segment.Style(s.Basis(0), s.Grow(1), s.Shrink(1), s.MinWidth(0))
			} else {
				segment.Style(s.NoShrink(true))
			}
			if opt.Toolbar {
				segment.OnClick(func() { selected.Set(i); parts.Group.SetChanged() })
			}
			ui.Effect(func() { selected.Get(); segment.Repaint() })
			segment.Draw(func(p *ui.Painter, r ui.Rect) {
				r.X += inset
				r.Y += inset
				r.W -= 2 * inset
				r.H -= 2 * inset
				p.Fill(r, controlBackground(&t, controlState{Disabled: p.Disabled(), Pressed: p.Pressed(), Hovered: p.Hovered() || segment.FocusVisible()}), radius)
				if i == selected.Peek() {
					bg := t.Colors.AccentSubtle
					if opt.Toolbar {
						bg = t.Colors.Selected
						if p.Hovered() || segment.FocusVisible() {
							bg = t.Colors.HoverOverlay.Over(bg)
						}
					}
					p.Fill(r, bg, radius)
				}
			})
			color := func() s.Color {
				if i == selected.Get() && !opt.Toolbar {
					return t.Colors.Accent
				}
				return t.Colors.TextSecondary
			}
			segment.Style(s.TextColor(color))
			segment.Children(func() {
				if item.Icon != nil {
					size := t.RowIcons().Segment
					ui.Icon(item.Icon).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(color))
				}
				t.TextRole(ui.Text(item.Label).Style(s.SingleLine(true)), TextUI)
			})
			if item.Tooltip != "" {
				Tooltip(segment, item.Tooltip)
			}
		}
	})
	return parts.Group
}
