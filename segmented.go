package kit

import (
	"github.com/egoist/mygo/ui"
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
func Segmented(c *ui.Context, selected *int, labels []string) ui.Element {
	// 1. 文字转成没有图标和提示的分段，交给 SegmentedWith。
	items := make([]SegmentedItem, len(labels))
	for i, label := range labels {
		items[i] = SegmentedItem{Label: label}
	}
	return SegmentedWith(c, selected, items, SegmentedOpt{})
}

// SegmentedWith 创建一组间隔 4、各自圆角 4 的分段按钮。选中段用强调色浅底，方向键切换。
// 默认贴合内容，FullWidth 时各段等宽。整组是一个 Tab 停靠点，调用方用 Label 给出可访问名称。
func SegmentedWith(c *ui.Context, selected *int, items []SegmentedItem, opt SegmentedOpt) ui.Element {
	// 1. 复用 SegmentedBase 的单选、方向键和无障碍语义；组本身不画外框。
	t := GetTheme(c)
	parts := ui.SegmentedBase(c, selected, len(items))
	parts.Track.Height(t.Metrics.ControlHeight).Gap(t.Space(1)).AlignItems(ui.Stretch)
	if opt.FullWidth {
		parts.Track.WidthPercent(100)
	}
	// 2. 每段是一个单选按钮：图标（12）加文字居中；全宽时各段平分，否则贴合内容。
	parts.Track.Children(func() {
		for i, item := range items {
			active := i == *selected
			segment := parts.Segment(i).Padding(0, t.Space(2)).Gap(t.Space(1)).Radius(t.Metrics.Radius).Justify(ui.Center).AlignItems(ui.Center).Label(item.Label).FocusRing(false)
			if opt.FullWidth {
				segment.Basis(0).Grow(1).Shrink(1).MinWidth(0)
			} else {
				segment.Shrink(0)
			}
			if opt.Toolbar && segment.Clicked() {
				parts.Track.SetChanged()
			}
			// 3. 键盘焦点与悬停共用底色。
			segment.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, controlBackground(&t, controlState{Disabled: segment.IsDisabled(), Pressed: segment.Pressed(), Hovered: segment.Hovered() || segment.FocusVisible()}), t.Metrics.Radius)
				if active {
					bg := t.Colors.AccentSubtle
					if opt.Toolbar {
						bg = t.Colors.Selected
						if segment.Hovered() || segment.FocusVisible() {
							bg = t.Colors.HoverOverlay.Over(bg)
						}
					}
					p.Fill(r, bg, t.Metrics.Radius)
				}
			})
			color := t.Colors.Muted
			if active && !opt.Toolbar {
				color = t.Colors.Accent
			}
			segment.TextColor(color)
			segment.Children(func() {
				if item.Icon != nil {
					iconColor := t.Colors.Muted
					if active && !opt.Toolbar {
						iconColor = t.Colors.Accent
					}
					ui.Icon(c, item.Icon).Size(IconSizeSmall, IconSizeSmall).Shrink(0).TextColor(iconColor)
				}
				t.TextRole(ui.Text(c, item.Label).SingleLine(), TextUI)
			})
			if item.Tooltip != "" {
				Tooltip(c, segment, item.Tooltip)
			}
		}
	})
	return parts.Track
}
