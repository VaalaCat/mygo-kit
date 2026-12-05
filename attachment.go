package kit

import (
	"github.com/egoist/mygo/ui"
)

// AttachmentChip 显示一个待发送附件：20×20 缩略图、截断的文件名和 28 见方的移除按钮，整体高 36。
// thumb 为 nil 时显示文件图标；onRemove 为 nil 时不显示移除按钮。
func AttachmentChip(c *ui.Context, name string, thumb ui.ImageSource, onRemove func()) ui.Element {
	t := GetTheme(c)
	// 1. 内边距 4 加 28 的移除按钮正好 36 高。
	chip := ui.Row(c).Height(t.Metrics.HeaderHeight).Shrink(0).MaxWidth(attachmentMaxWidth).Padding(t.Space(1)).Gap(t.Space(2)).AlignItems(ui.Center).
		Radius(t.Metrics.Radius).Background(t.Colors.InsetControl).Border(1, t.Colors.Border).Label(name)
	chip.Children(func() {
		// 2. 缩略图或文件图标放在 4 内边距内，边角不再重复倒圆。
		if thumb != nil {
			ui.Image(c, thumb).Size(t.Metrics.CompactHeight, t.Metrics.CompactHeight).Shrink(0).Fit(ui.Cover).Radius(0).Clip().Label(name)
		} else {
			ui.Row(c).Size(t.Metrics.CompactHeight, t.Metrics.CompactHeight).Shrink(0).Center().Children(func() {
				ui.Icon(c, IconFileText).Size(IconSizeSmall, IconSizeSmall).TextColor(t.Colors.Muted)
			})
		}
		t.TextRole(ui.Text(c, name).SingleLine().Shrink(1).MinWidth(0), TextUI)
		// 3. 移除按钮使用标准图标尺寸。
		if onRemove != nil && IconButtonTip(c, IconX, text(c, "removeAttachment")).Clicked() {
			onRemove()
		}
	})
	return chip
}

// attachmentMaxWidth 是附件 chip 的最大宽度。
const attachmentMaxWidth = 240
