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

// Callout 显示状态图标、标题、详情和操作；窄栏把操作放在正文下方。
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
	// 2. 按提示条实际宽度排布正文和操作。
	const calloutInlineWidth = 440
	root := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(t.Space(3)), s.Gap(t.Space(2)), s.Radius(t.Metrics.RadiusLarge), s.Background(tone.Alpha(.1)), s.BorderWidth(1), s.BorderColor(t.Colors.Border))
	size := root.Size()
	stacked := ui.NewMemo(func() bool { return actions != nil && size.Get().Width < calloutInlineWidth })
	root.Style(s.Dynamic(func() s.Attr {
		if stacked.Get() {
			return s.Of(s.Direction(s.Vertical), s.Align(s.Stretch))
		}
		if detail == "" {
			return s.Align(s.Center)
		}
		return s.Align(s.Start)
	}))
	return root.Children(func() {
		ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Start), s.Dynamic(func() s.Attr {
			if stacked.Get() {
				return s.NoShrink(true)
			}
			return s.Grow(1)
		})).Children(func() {
			leadingIcon(icon, tone)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				t.TextRole(ui.Text(title), TextUI).Style(s.TextColor(t.Colors.Text))
				if detail != "" {
					t.TextRole(ui.Text(detail), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
				}
			})
		})
		if actions != nil {
			ui.Row().Style(s.Wrap(true), s.NoShrink(true), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center), s.MaxWidth(func() s.Length {
				if stacked.Get() {
					return s.Percent(100)
				}
				return s.Percent(45)
			})).Children(actions)
		}
	}).Label(title)
}

// leadingIcon 绘制通知和提示条行首的状态图标：14 的图标在 20 高的盒子里居中，与 TextUI 的首行垂直对齐。
func leadingIcon(icon *ui.SVG, color s.Color) {
	// 1. 盒子高度取紧凑档，等于一行 TextUI 的行高。
	t := GetTheme()

	ui.Row().Style(s.Height(t.Metrics.CompactHeight), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		ui.Icon(icon).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.TextColor(color))
	})
}
