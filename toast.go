package kit

import (
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// ToastKind 选择通知的语义图标和颜色。
type ToastKind string

// 通知语义：信息、成功和错误。
const (
	ToastInfo    ToastKind = "info"
	ToastSuccess ToastKind = "success"
	ToastError   ToastKind = "error"
)

// ToastOpt 描述一条通知；Action 非空时显示按钮，点击后执行 OnAction 并关闭通知。
type ToastOpt struct {
	Title       string
	Description string
	Kind        ToastKind
	Action      string
	OnAction    func()
}

// ShowToast 在窗口右上角显示一条通知；需要窗口里已有 ToastHost。空闲窗口也会立即出现，调用方不用自己请求重绘。
func ShowToast(opt ToastOpt) {
	// 1. 语义类型交给 ToastHost 取外观，错误保持更久。
	c := ui.Current()
	toast := ui.Toast{Title: opt.Title, Description: opt.Description, Type: string(opt.Kind), Action: opt.Action, OnAction: opt.OnAction}
	if opt.Kind == ToastError {
		toast.Timeout = 8 * time.Second
	}
	c.AddToast(toast)
}

// toastWidth 是通知的宽度。
const toastWidth = 360

// ToastHost 在窗口右上角、顶栏下方绘制通知，最新的在最上面；每个窗口的视图里调用一次。
func ToastHost() {
	// 1. 视口覆盖窗口并让指针穿过；通知从 TitleBar 下缘（没有 TitleBar 时从窗口顶部）留 Space(2) 起向下排，右缘同样留 Space(2)。
	t := GetTheme()
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.PassThrough(true).Style(s.Padding(func() s.Edges { return s.Pad(getTitleBarHeight()+t.Space(2), t.Space(2), 0, t.Space(2)) }), s.Reverse(true), s.Justify(s.End), s.Align(s.End), s.Gap(t.Space(2)))
	}, func(parts ui.ToastParts) {
		toast := parts.Toast
		parts.Root.Style(microTransition(t, false), s.Direction(s.Horizontal), s.Width(toastWidth), s.MaxWidth(s.Percent(100)), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Align(s.Start), s.Radius(t.Metrics.RadiusLarge), s.Background(t.Colors.Raised), s.BorderWidth(1), s.BorderColor(t.Colors.Border), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, .2)}))
		parts.Root.Children(func() {
			icon, color := IconInfo, t.Colors.Accent
			switch ToastKind(toast.Type) {
			case ToastSuccess:
				icon, color = IconCircleCheck, t.Colors.Success
			case ToastError:
				icon, color = IconCircleX, t.Colors.Danger
			}
			leadingIcon(icon, color)

			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(t.Space(1))).Children(func() {
				t.TextRole(ui.Text(toast.Title), TextUI)
				if toast.Description != "" {
					t.TextRole(ui.Text(toast.Description), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
				}
				if toast.Action != "" {
					action := parts.ActionButton().Style(s.AlignSelf(s.Start), s.Padding(0), s.Margin(t.Space(1), 0, 0, 0), s.TextColor(t.Colors.Accent))
					StyleControlFocus(action)
					action.Children(func() {
						text := t.TextRole(ui.Text(toast.Action).Style(s.SingleLine(true)), TextUI)
						hover := ui.NewSignal(false)
						action.OnHover(hover.Set)
						text.Style(s.Underline(hover))
					})
				}
			})
			closeLabel := text("close")
			styleIconButton(parts.CloseButton().Label(closeLabel), IconX, IconButtonOpt{Tooltip: closeLabel})
		})
	})
}
