package kit

import (
	"math"
	"runtime"

	"github.com/VaalaCat/mygo"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

const (
	workspaceTitleBarHeight = 36
	macOSTrafficLightHeight = 14
	macOSTrafficLightLeft   = 8
)

// ConfigureWorkspaceTitleBar 设置工作台使用的原生窗口标题栏和按钮位置。
func ConfigureWorkspaceTitleBar(opt *mygo.WindowOptions) {
	// 1. 使用 36pt 自绘顶栏；macOS 按 AppKit 标准按钮框计算上边距。
	opt.TitleBarStyle = mygo.TitleBarHidden
	opt.TitleBarHeight = workspaceTitleBarHeight
	if runtime.GOOS == "darwin" {
		opt.TrafficLightPosition = &mygo.Point{X: macOSTrafficLightLeft, Y: (workspaceTitleBarHeight - macOSTrafficLightHeight) / 2}
	}
}

var titleBars = make(map[ui.Element]func() float32)

// TitleBar 创建窗口顶栏，可拖动窗口，并避开系统窗口按钮占用的位置。
func TitleBar(content func()) ui.Element {
	// 1. 按系统窗口按钮的占位留出左右边距，高度不低于标题栏高度，并记录下来供 Sheet 和 ToastHost 避让。
	c := ui.Current()
	t := GetTheme()

	root, system := c.Root(), c.TitleBar()
	height := func() float32 { return max(system.Get().Height, t.Metrics.HeaderHeight) }
	titleBars[root] = height
	ui.OnCleanup(func() { delete(titleBars, root) })
	// 2. 给系统窗口按钮和顶栏操作留出水平间距。
	inset := t.Metrics.NavInset
	insets := func() s.Edges {
		bar := system.Get()
		left := inset
		if bar.Left > 0 {
			grid := t.Space(1)
			left = float32(math.Ceil(float64((bar.Left+left)/grid))) * grid
		}
		return s.Pad(0, max(bar.Right, inset), 0, left)
	}
	// 3. 背景与状态栏同色，整条可拖动窗口。
	return ui.Row().Style(s.Dynamic(func() s.Attr { return s.Height(height()) }), s.NoShrink(true), s.Padding(insets), s.Gap(t.Space(2)), s.Align(s.Center), s.Background(t.Colors.Window)).DragWindow().Children(content)
}

// getTitleBarHeight 返回本窗口里 TitleBar 的高度；窗口没有使用 TitleBar 时为 0。
func getTitleBarHeight() float32 {
	// 1. 没有自绘标题栏的窗口不需要避让。
	if height := titleBars[ui.Current().Root()]; height != nil {
		return height()
	}
	return 0
}

// IconAction 描述槽位操作，尺寸和颜色由所在行或导航栏决定。
type IconAction struct {
	Icon       *ui.SVG
	Size       IconButtonSize // 省略时沿用所在槽位的档位。
	Label      string
	OnClick    func()
	Menu       []MenuItem
	MenuOpen   *ui.Signal[bool] // 非空时由调用方持有菜单开关。
	Disabled   func() bool
	Count      func() int
	BadgeCount func() int
	Active     func() bool
}

// render 在指定档位挂载操作，计数和菜单沿用统一图标按钮。
func (a IconAction) render(size IconButtonSize) ui.Element {
	if a.Size != iconButtonRegular {
		size = a.Size
	}
	opt := IconButtonOpt{Size: size, ActiveFunc: a.Active, BadgeCount: a.BadgeCount, Tooltip: a.Label}
	var b ui.Element
	if a.Count != nil {
		b = CountIconButton(a.Count, a.Label, opt)
	} else {
		b = IconButtonWith(a.Icon, a.Label, opt)
	}
	if a.Disabled != nil {
		b.Disabled(a.Disabled)
	}
	if a.Menu != nil && a.MenuOpen != nil {
		MenuButtonWith(b, a.MenuOpen, a.Menu)
	} else if a.Menu != nil {
		MenuButton(b, a.Menu)
	} else if a.OnClick != nil {
		b.OnClick(a.OnClick)
	}
	return b
}

// NavAction 是没有底框的文字操作。
type NavAction struct {
	Label    string
	OnClick  func()
	Disabled func() bool
}

// NavBarOpt 描述导航栏标题和操作。抽屉关闭按钮占用最后一个槽位。
type NavBarOpt struct {
	Center             func() // 替代标题，占满两侧操作之间的宽度。
	Leading            *IconAction
	Title, Subtitle    string
	SubtitleIcon       *ui.SVG // 副标题徽标文字前的图标。
	SubtitleBadge      string  // 副标题右侧的简短标识，如服务器名称。
	OnTitleClick       func()
	Trailing           []IconAction
	Primary, Secondary *NavAction
	OnClose            func()
}

// NavBar 将导航、标题和操作排在同一行，安全区由窗口根或抽屉提供。
func NavBar(opt NavBarOpt) ui.Element { return navBar(opt, nil) }

// navBar 在关闭按钮前放置 Dock 面板已有的操作。
func navBar(opt NavBarOpt, panelActions func()) ui.Element {
	t := GetTheme()
	bar := ui.Row().Style(s.Height(t.Metrics.HeaderHeight), s.NoShrink(true), s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)))
	bar.Style(s.PaddingStart(t.Metrics.navStartInset), s.PaddingEnd(t.Metrics.NavEndInset))
	if opt.OnClose != nil {
		bar.Style(s.PaddingStart(t.Metrics.NavInset), s.PaddingEnd(t.Metrics.DrawerEndInset), s.Background(t.Colors.Panel))
	}
	return bar.Children(func() {
		if opt.Leading != nil {
			opt.Leading.render(IconButtonNav)
		}
		title := func() {
			ui.Column().Style(s.Shrink(1), s.MinWidth(0), s.Gap(0)).Children(func() {
				t.TextRole(ui.Text(opt.Title).Style(s.SingleLine(true), s.Ellipsis("…")), TextNavTitle).Style(s.TextColor(t.Colors.Text))
				if opt.SubtitleBadge == "" {
					if opt.Subtitle != "" {
						RowDescription(opt.Subtitle).Style(s.SingleLine(true), s.Ellipsis("…"))
					}
					return
				}
				ui.Row().Style(s.MinWidth(0), s.Align(s.Center)).Children(func() {
					// 1. 项目组先收缩，徽标组最多占满副标题行。
					if opt.Subtitle != "" {
						ui.Row().Style(s.MinWidth(0), s.Overflow(s.ClipX), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							RowDescription(opt.Subtitle).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
							RowDescription("·").Style(s.NoShrink(true), s.MarginEnd(t.Space(1)))
						})
					}
					ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						if opt.SubtitleIcon != nil {
							ui.Icon(opt.SubtitleIcon).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
						}
						RowDescription(opt.SubtitleBadge).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
					})
				})
			})
			if opt.OnTitleClick != nil {
				ui.Icon(IconChevronDown).Style(s.Width(t.Metrics.IconInline), s.Height(t.Metrics.IconInline), s.TextColor(t.Colors.TextSecondary), s.NoShrink(true))
			}
		}
		if opt.Center != nil {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Shrink(1), s.MinWidth(0), s.Justify(s.Center), s.Align(s.Stretch)).Children(opt.Center)
		} else {
			if opt.OnTitleClick != nil {
				ui.ButtonBase().Label(opt.Title).Style(s.Height(s.Fill), s.Gap(t.Space(1)), s.MinWidth(0), s.Shrink(1), s.Align(s.Center)).OnClick(opt.OnTitleClick).Children(title)
			} else {
				title()
			}
			ui.Spacer()
		}
		if opt.OnClose != nil {
			closeActions := func() {
				if panelActions != nil {
					panelActions()
				} else if len(opt.Trailing) > 0 {
					opt.Trailing[0].render(iconButtonRegular)
				}
				IconButtonWith(IconX, text("close"), IconButtonOpt{Tone: iconButtonDrawerClose}).OnClick(opt.OnClose)
			}
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Metrics.ActionGap), s.Align(s.Center)).Children(closeActions)
			return
		}
		// 1. 先绘制次要和主要文本操作。
		if opt.Primary != nil || opt.Secondary != nil {
			for _, a := range []*NavAction{opt.Secondary, opt.Primary} {
				if a == nil {
					continue
				}
				NavTextButton(*a, a == opt.Primary)
			}
		}
		// 2. 在文本操作之后绘制末端图标。
		trailing := func() {
			for _, a := range opt.Trailing[:min(3, len(opt.Trailing))] {
				a.render(iconButtonRegular)
			}
		}
		if len(opt.Trailing) > 0 {
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Metrics.ActionGap), s.Align(s.Center)).Children(trailing)
		}
	})
}

// NavTextButton 绘制无常态底框的导航栏文字操作。
func NavTextButton(action NavAction, primary bool) ui.Element {
	t := GetTheme()
	ink, weight := t.Colors.TextSecondary, s.Weight(400)
	if primary {
		ink, weight = t.Colors.Accent, s.Semibold
	}
	button := ui.ButtonBase().Label(action.Label).Style(s.Height(s.Fill), s.Padding(0, t.ControlInset()), s.NoShrink(true)).OnClick(action.OnClick)
	if action.Disabled != nil {
		button.Disabled(action.Disabled)
	}
	return button.Children(func() {
		t.TextRole(ui.Text(action.Label), TextUI).Style(s.TextColor(ink), s.FontWeight(weight), s.SingleLine(true))
	})
}
