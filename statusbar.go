package kit

import "github.com/egoist/mygo/ui"

// StatusBar 创建窗口底部的状态栏，与标题栏同色。
func StatusBar(c *ui.Context, content func()) ui.Element {
	// 1. 状态文字使用说明字号和次要色。
	t := GetTheme(c)
	return t.TextRole(ui.Row(c), TextCaption).Height(t.Metrics.StatusHeight).Shrink(0).Padding(0, t.Space(1)).Gap(t.Space(1)).AlignItems(ui.Center).Background(t.Colors.Background).TextColor(t.Colors.Muted).Children(IconButtonGroup(c, IconButtonCompact, content))
}

// StatusButton 绘制状态栏里的图标开关；没有图标时显示文字。
func StatusButton(c *ui.Context, icon *ui.SVG, label string, active bool) ui.Element {
	// 1. 图标开关和其他区域共用样式；保留无图标面板的文字入口。
	if icon != nil {
		return IconButtonWith(c, icon, label, IconButtonOpt{Active: active})
	}
	t := GetTheme(c)
	b := Button(c, label).Checked(active)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, controlBackground(&t, controlState{Disabled: b.IsDisabled(), Selected: active || b.Pressed(), Hovered: b.Hovered() || b.FocusVisible()}), t.Metrics.Radius)
	})
	return b
}
