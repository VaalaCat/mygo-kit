package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Kbd 创建显示快捷键的小标签，例如 "⌘N"；只负责外观，不注册快捷键。
func Kbd(keys string) ui.Element {
	// 1. 使用比所在面板略深的底色和细边线，文字取说明字号。
	t := GetTheme()
	return ui.Row().Style(s.Height(t.Metrics.CompactHeight), s.NoShrink(true), s.Padding(0, t.Space(1)), s.Justify(s.Center), s.Align(s.Center), s.Radius(t.Metrics.Radius), s.Background(t.Colors.Window), s.BorderWidth(1), s.BorderColor(t.Colors.BorderVariant)).Children(func() {
		t.TextRole(ui.Text(keys).Style(s.SingleLine(true)), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
	})
}
