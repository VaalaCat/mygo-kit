package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// AttachmentChip 显示带可选小图和移除按钮的草稿文件卡。
func AttachmentChip(name string, thumb ui.ImageSource, onRemove func()) ui.Element {
	opt := ComposerChipOpt{Label: name, OnRemove: onRemove}
	if thumb != nil {
		t := GetTheme()
		opt.Content = func() {
			size := t.Metrics.CompactHeight
			ui.Image(func() ui.ImageSource { return thumb }).Fit(ui.Cover).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Overflow(s.Clip))
			t.TextRole(ui.Text(name).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), TextUI)
		}
	}
	return ComposerChip(opt)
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

// AttachmentThumbnailSize 是历史消息中图片缩略图的边长。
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

// attachmentCard 绘制附件外框，移除角标与附件本身分别响应点击。
func attachmentCard(opt ComposerChipOpt, image func() ui.ImageSource, height float32) ui.Element {
	t := GetTheme()
	m := t.Metrics
	const badge = 20
	// 1. 草稿卡片共用主题高度与圆角；消息气泡保留原有尺寸。
	radius := m.Radius
	if !opt.InBubble {
		height = m.ThumbnailSize
		if t.Style.ComposerStyle == ComposerStyleFloating {
			inset := m.ComposerStroke + m.ComposerInset + m.ComposerInputPadding
			if inset < m.ComposerRadius {
				radius = t.NestedRadius(m.ComposerRadius, inset)
			}
		}
	}
	photo := image != nil
	removeLabel := opt.RemoveLabel
	if opt.OnRemove != nil && removeLabel == "" {
		removeLabel = text("removeAttachment")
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
		card := ui.Row().Style(s.Height(height), s.MaxWidth(attachmentMaxWidth), s.MinWidth(0), s.Align(s.Center), s.Overflow(s.Clip), s.Radius(radius), s.Background(surface))
		preview := card
		card.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Border(r, t.Colors.Border, 1, radius) })
		if photo && !opt.InBubble {
			card.Style(s.Width(height))
		}
		// 2. 草稿文件的移除按钮和预览是同行的独立控件。
		drawPreview := func() {
			preview.Label(opt.Label)
			if opt.OnOpen != nil {
				preview.Focusable().Role(ui.RoleButton).OnClick(opt.OnOpen)
				if !opt.InBubble {
					card.Style(s.Hover(s.Background(t.Colors.ComposerControlHover)), s.FocusVisible(s.Background(t.Colors.ComposerControlHover)), s.Pressed(s.Background(t.Colors.ComposerControlActive)))
				}
			}
			preview.Children(func() {
				switch {
				case opt.Content != nil:
					opt.Content()
				case photo:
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
		}
		if !opt.InBubble && !photo && opt.OnRemove != nil {
			card.Style(s.PaddingEnd(t.RowInset()), s.Gap(t.Space(2))).Children(func() {
				preview = ui.Row().Style(s.Height(s.Fill), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.PaddingStart(t.RowInset()), s.Gap(t.Space(2)), s.Align(s.Center), s.Overflow(s.Clip))
				drawPreview()
				remove := IconButtonWith(IconX, removeLabel, IconButtonOpt{Size: IconButtonRow}).KeepFocus().OnClick(opt.OnRemove)
				RevealListRowActions(root, remove)
			})
		} else {
			if opt.InBubble && (height != AttachmentThumbnailSize || opt.Content == nil && !photo) || !opt.InBubble && !photo {
				card.Style(s.Padding(0, t.RowInset()), s.Gap(t.Space(2)))
			}
			drawPreview()
		}
		if opt.OnRemove == nil || opt.InBubble || !photo {
			return
		}
		// 3. 草稿图片的移除角标留在卡片内。
		inset := t.Space(1) / 2
		const maxCornerTarget = 22
		target := min(maxCornerTarget, height/2-2*inset)
		badgeSize := min(badge, target)
		remove := ui.ButtonBase().Label(removeLabel).Style(s.Position(s.Absolute), s.Width(target), s.Height(target), s.Top(inset), s.InsetEnd(inset), s.Align(s.Center), s.Justify(s.Center)).KeepFocus().OnClick(opt.OnRemove)
		remove.Children(func() {
			ui.Box().Style(s.Width(badgeSize), s.Height(badgeSize), s.Radius(badgeSize/2), s.Background(s.RGBA(0, 0, 0, .75)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(IconX).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.TextColor(s.RGB(255, 255, 255)))
			})
		})
		if !t.Touch {
			RevealListRowActions(root, remove)
		}
	})
}
