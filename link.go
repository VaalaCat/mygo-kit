package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Link 创建强调色链接按钮；文字始终靠左；在纵向容器里要贴合文字宽度（只有文字可点）时，调用方自己加 AlignSelf(ui.Start)。
func Link(label string) ui.Element {
	return LinkWithRole(label, TextUI)
}

// LinkWithRole 保留调用方指定的文字角色，链接只改变颜色、下划线和交互。
func LinkWithRole(label string, role TextRole) ui.Element {
	return LinkWithSuffix(label, "", role)
}

// LinkWithSuffix 在链接末尾附上次要色来源，整段仍为一个点击目标。
func LinkWithSuffix(label, suffix string, role TextRole) ui.Element {
	t := GetTheme()

	b := ui.ButtonBase().Style(s.Padding(0), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Justify(s.Start), s.TextColor(t.Colors.Accent)).Label(label + suffix)
	StyleControlFocus(b)
	b.Children(func() {
		text := t.TextRole(TextWithMutedSuffix(label, suffix).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), role)

		hover := ui.NewSignal(false)
		b.OnHover(hover.Set)
		text.Style(s.Underline(hover))
	})
	return b
}
