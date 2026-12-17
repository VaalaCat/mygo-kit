package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// StatusBar 创建窗口底部的状态栏，与标题栏同色。
func StatusBar(content func()) ui.Element {
	// 1. 状态文字使用说明字号和次要色。
	t := GetTheme()

	return t.TextRole(ui.Row(), TextCaption).Style(s.Height(t.Metrics.StatusHeight), s.NoShrink(true), s.Padding(0, t.Space(1)), s.Gap(t.Space(1)), s.Align(s.Center), s.Background(t.Colors.Window), s.TextColor(t.Colors.TextSecondary)).Children(content)
}

// StatusButton 绘制状态栏里的图标开关；没有图标时显示文字。
func StatusButton(icon *ui.SVG, label string, active bool) ui.Element {
	// 1. 图标开关固定使用紧凑尺寸；没有图标的面板使用文字按钮。
	if icon != nil {
		return IconButtonWith(icon, label, IconButtonOpt{Size: IconButtonRow, Active: active})
	}
	t := GetTheme()
	b := Button(label).Checked(active)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, controlBackground(&t, controlState{Disabled: p.Disabled(), Selected: active || p.Pressed(), Hovered: p.Hovered() || b.FocusVisible()}), t.Metrics.Radius)
	})
	return b
}
