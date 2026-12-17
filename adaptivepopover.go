package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// AdaptivePopoverOpt 指定锚点、浮层位置和切换到底部面板的条件。
type AdaptivePopoverOpt struct {
	Anchor       ui.Element
	AnchorRect   func() ui.Rect // 与 Anchor 二选一；矩形使用窗口坐标。
	Placement    ui.Placement
	Title        string
	SheetBelow   float32 // 零值使用工作台的窄屏断点。
	SheetOnTouch bool
}

// AdaptivePopover 按窗口宽度和触控选项切换底部面板与锚点浮层。
func AdaptivePopover(open *ui.Signal[bool], opt AdaptivePopoverOpt, content func(sheet bool, panel ui.Element, highlight *ui.Signal[ui.Element])) {
	// 1. 只在窗口跨过断点、浮层形态变化时替换正文。
	size := ui.Current().Size()
	cutoff := opt.SheetBelow
	if cutoff == 0 {
		cutoff = workspaceNarrowWidth
	}
	forceSheet := opt.SheetOnTouch && GetTheme().Touch
	ui.DynamicOn(func() bool { return forceSheet || size.Get().Width < cutoff }, func(sheet bool) {
		if sheet {
			BottomSheet(open, opt.Title, func() { content(true, ui.Element{}, nil) })
			return
		}
		anchor := opt.Anchor
		if opt.AnchorRect != nil {
			anchor = windowRectAnchor(opt.AnchorRect)
		}
		PopoverWith(anchor, open, opt.Placement, func(panel ui.Element, highlight *ui.Signal[ui.Element]) {
			content(false, panel, highlight)
		})
	})
}

// windowRectAnchor 用窗口坐标设置一个不接收输入的浮层锚点。
func windowRectAnchor(rect func() ui.Rect) ui.Element {
	// 1. 锚点放在与窗口同尺寸的浮层中，直接使用窗口坐标。
	var anchor ui.Element
	ui.Overlay(func() {
		anchor = ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
			r := rect()
			return s.Of(s.Left(r.X), s.Top(r.Y), s.Width(r.W), s.Height(r.H))
		}))
	})
	return anchor
}
