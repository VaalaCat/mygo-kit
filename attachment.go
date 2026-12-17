package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"math"
)

// AttachmentChip 显示一个待发送附件：20×20 缩略图、截断的文件名和 28 见方的移除按钮，整体高 36。
// thumb 为 nil 时显示文件图标；onRemove 为 nil 时不显示移除按钮。
func AttachmentChip(name string, thumb ui.ImageSource, onRemove func()) ui.Element {
	t := GetTheme()
	// 1. 内边距 4 加 28 的移除按钮正好 36 高。

	chip := ui.Row().Style(s.Height(t.Metrics.HeaderHeight), s.NoShrink(true), s.MaxWidth(attachmentMaxWidth), s.Padding(t.Space(1)), s.Gap(t.Space(2)), s.Align(s.Center), s.Radius(t.Metrics.Radius), s.Background(t.Colors.Inset), s.BorderWidth(1), s.BorderColor(t.Colors.Border)).Label(name)
	chip.Children(func() {
		// 2. 缩略图或文件图标放在 4 内边距内，边角不再重复倒圆。
		if thumb != nil {

			ui.Image(func() ui.ImageSource { return thumb }).Fit(ui.Cover).Style(s.Width(t.Metrics.CompactHeight), s.Height(t.Metrics.CompactHeight), s.NoShrink(true), s.Radius(0), s.Overflow(s.Clip)).Label(name)
		} else {

			ui.Row().Style(s.Width(t.Metrics.CompactHeight), s.Height(t.Metrics.CompactHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {

				ui.Icon(IconFileText).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.TextColor(t.Colors.TextSecondary))
			})
		}
		t.TextRole(ui.Text(name).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0)), TextUI)
		// 3. 移除按钮使用标准图标尺寸。

		if onRemove != nil {
			IconButtonTip(IconX, text("removeAttachment")).OnClick(onRemove)
		}
	})
	return chip
}

// attachmentMaxWidth 是附件 chip 的最大宽度。
const attachmentMaxWidth = 240

// ThumbnailOpt 指定附件的内容和操作；Content 可替换默认图片或文件卡。
type ThumbnailOpt struct {
	InBubble         bool
	Image            func() ui.ImageSource
	Label            string
	Content          func()
	OnOpen, OnRemove func()
}

// AttachmentThumbnailSize 是图片缩略图边长和文件附件卡高度。
const AttachmentThumbnailSize = 64

// AttachmentThumbnail 把打开附件和移除附件分成独立的点击区。
func AttachmentThumbnail(opt ThumbnailOpt) ui.Element {
	return attachmentCard(ComposerChipOpt{Label: opt.Label, InBubble: opt.InBubble, OnOpen: opt.OnOpen, OnRemove: opt.OnRemove, Content: opt.Content}, opt.Image, AttachmentThumbnailSize)
}

// ComposerChipOpt 描述引用或文件，Content 可替换默认的图标与标题。
type ComposerChipOpt struct {
	Concealed          func() bool // 动画落点保留布局，暂不显示和响应操作。
	Label, RemoveLabel string
	Icon               *ui.SVG
	InBubble           bool
	Content            func()
	OnOpen, OnRemove   func()
}

// ComposerChip 绘制输入卡或消息气泡里的紧凑引用与文件卡。
func ComposerChip(opt ComposerChipOpt) ui.Element {
	const chipHeight = 40
	return attachmentCard(opt, nil, chipHeight)
}

// attachmentCard 按所在容器计算圆角，移除角标与附件本身分别响应点击。
func attachmentCard(opt ComposerChipOpt, image func() ui.ImageSource, height float32) ui.Element {
	t := GetTheme()
	m := t.Metrics
	const hit = 44
	const badge = 20
	radius := t.NestedRadius(m.ComposerRadius, m.ComposerInset)
	if opt.InBubble {
		radius = t.NestedRadius(m.RadiusLarge, m.BubbleInset)
	}
	root := ui.Box().Style(s.AlignSelf(s.Start), s.NoShrink(true), s.MaxWidth(s.Percent(100)), s.MinWidth(0))
	if opt.Concealed != nil {
		root.IgnoreInput(opt.Concealed).AccessHidden(opt.Concealed).Style(s.Opacity(func() float32 {
			if opt.Concealed() {
				return 0
			}
			return 1
		}))
	}
	return root.Children(func() {
		surface := t.Colors.ComposerControl
		if opt.InBubble {
			surface = t.Colors.Inset
		}
		card := ui.Row().Style(s.Height(height), s.MaxWidth(attachmentMaxWidth), s.MinWidth(0), s.Align(s.Center), s.Overflow(s.Clip), s.Radius(radius), s.Background(surface)).Label(opt.Label)
		if opt.OnOpen != nil {
			card.Focusable().Role(ui.RoleButton).OnClick(opt.OnOpen)
			if !opt.InBubble {
				card.Style(s.Hover(s.Background(t.Colors.ComposerControlHover)), s.FocusVisible(s.Background(t.Colors.ComposerControlHover)), s.Pressed(s.Background(t.Colors.ComposerControlActive)))
			}
		}
		card.Children(func() {
			if height != AttachmentThumbnailSize || opt.Content == nil && image == nil {
				card.Style(s.Padding(0, t.RowInset()), s.Gap(t.Space(2)))
			}
			switch {
			case opt.Content != nil:
				opt.Content()
			case image != nil:
				ui.Image(image).Fit(ui.Cover).Style(s.Width(height), s.Height(height))
			default:
				icon := opt.Icon
				if icon == nil {
					icon = IconFileText
				}
				ui.Icon(icon).Style(s.Width(m.IconRow), s.Height(m.IconRow), s.NoShrink(true))
				t.TextRole(ui.Text(opt.Label).Style(s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"), s.Shrink(1)), TextUI)
			}
		})
		if opt.OnRemove == nil {
			return
		}
		removeLabel := opt.RemoveLabel
		if removeLabel == "" {
			removeLabel = text("removeAttachment")
		}
		offset := radius*(1-1/float32(math.Sqrt2)) - hit/2
		remove := ui.ButtonBase().Label(removeLabel).Style(s.Position(s.Absolute), s.Width(hit), s.Height(hit), s.Top(offset), s.InsetEnd(offset), s.Align(s.Center), s.Justify(s.Center)).KeepFocus().OnClick(opt.OnRemove)
		remove.Children(func() {
			ui.Box().Style(s.Width(badge), s.Height(badge), s.Radius(badge/2), s.Background(s.RGBA(0, 0, 0, .75)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(IconX).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.TextColor(s.RGB(255, 255, 255)))
			})
		})
		if !t.Touch {
			RevealListRowActions(root, remove)
		}
	})
}
