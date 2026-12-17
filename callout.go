package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// CalloutKind 是提示条的严重程度。
type CalloutKind string

// 提示条的种类。
const (
	CalloutError   CalloutKind = "error"
	CalloutWarning CalloutKind = "warning"
	CalloutInfo    CalloutKind = "info"
)

// Callout 显示带色调的提示条：图标、标题、次要色详情，右侧是 actions 画出的操作。
// detail 为空时只显示标题，actions 为 nil 时不留操作区。
func Callout(kind CalloutKind, title, detail string, actions func()) ui.Element {
	// 1. 按种类选择图标和色调。
	t := GetTheme()
	tone, icon := t.Colors.Accent, IconInfo
	switch kind {
	case CalloutError:
		tone, icon = t.Colors.Danger, IconAlert
	case CalloutWarning:
		tone, icon = t.Colors.Warning, IconTriangleAlert
	}
	// 2. 状态色浅底包住整条提示。

	root := ui.Row().Style(s.Padding(t.Space(3)), s.Gap(t.Space(2)), s.Align(s.Start), s.Radius(t.Metrics.RadiusLarge), s.Background(tone.Alpha(.1)), s.BorderWidth(1), s.BorderColor(t.Colors.Border)).Label(title)
	if detail == "" {

		root.Style(s.Align(s.Center))
	}
	root.Children(func() {
		leadingIcon(icon, tone)

		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {

			t.TextRole(ui.Text(title), TextUI).Style(s.TextColor(t.Colors.Text))
			if detail != "" {

				t.TextRole(ui.Text(detail), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
			}
		})

		if actions != nil {

			ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center)).Children(actions)
		}
	})
	return root
}

// leadingIcon 绘制通知和提示条行首的状态图标：14 的图标在 20 高的盒子里居中，与 TextUI 的首行垂直对齐。
func leadingIcon(icon *ui.SVG, color s.Color) {
	// 1. 盒子高度取紧凑档，等于一行 TextUI 的行高。
	t := GetTheme()

	ui.Row().Style(s.Height(t.Metrics.CompactHeight), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		ui.Icon(icon).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.TextColor(color))
	})
}
