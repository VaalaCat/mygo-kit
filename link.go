package kit

import (
	"github.com/egoist/mygo/ui"
)

// Link 创建强调色链接按钮；文字始终靠左；在纵向容器里要贴合文字宽度（只有文字可点）时，调用方自己加 AlignSelf(ui.Start)。
func Link(c *ui.Context, label string) ui.Element {
	return LinkWithRole(c, label, TextUI)
}

// LinkWithRole 保留调用方指定的文字角色，链接只改变颜色、下划线和交互。
func LinkWithRole(c *ui.Context, label string, role TextRole) ui.Element {
	return LinkWithSuffix(c, label, "", role)
}

// LinkWithSuffix 在链接末尾附上次要色来源，整段仍为一个点击目标。
func LinkWithSuffix(c *ui.Context, label, suffix string, role TextRole) ui.Element {
	t := GetTheme(c)
	b := ui.ButtonBase(c).Padding(0).Justify(ui.Start).Label(label + suffix).TextColor(t.Colors.Accent)
	StyleControlFocus(c, b)
	b.Children(func() {
		text := t.TextRole(TextWithMutedSuffix(c, label, suffix).SingleLine().Shrink(1), role)
		if b.Hovered() {
			text.Underline()
		}
	})
	return b
}
