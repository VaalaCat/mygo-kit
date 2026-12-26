package kit

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// ToastKind 选择通知的语义图标。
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
	toast := ui.Toast{ID: toastIDPrefix + strconv.FormatUint(toastOrder.Add(1), 10), Title: opt.Title, Description: opt.Description, Type: string(opt.Kind), Action: opt.Action, OnAction: opt.OnAction}
	if opt.Kind == ToastError {
		toast.Timeout = 8 * time.Second
	}
	c.AddToast(toast)
}

// toastWidth 是通知的宽度。
const toastWidth = 360
const toastIDPrefix = "kit-toast-"

// 通知补挂时按原入队序号排序，不按视图重新创建的先后排序。
var toastOrder atomic.Uint64

// ToastNoticeOpt 提供由业务状态控制的常驻通知；不使用普通通知的超时。
type ToastNoticeOpt struct {
	Title   string
	Dismiss func()
	Actions func()
}

// ToastHost 在窗口右上角绘制通知栈，最新通知在最前面。
func ToastHost() { ToastHostWithNotice(nil, nil) }

// ToastHostWithNotice 给同一个通知栈增加常驻项，anchor 返回正文在窗口中的位置。
func ToastHostWithNotice(anchor func() ui.Rect, notice func(func(ToastNoticeOpt))) {
	t := GetTheme()
	c := ui.Current()
	window, safe := c.Size(), c.SafeArea()
	edge := t.Space(4)
	width := func() float32 {
		room := window.Get().Width
		if anchor != nil && !t.Touch {
			if pane := anchor(); pane.W > 0 {
				room = pane.W
			}
		}
		return min(toastWidth, max(0, room-2*edge))
	}
	stack := toastStack{theme: t, width: width, cards: ui.NewSignalFunc([]*toastStackCard(nil), nil), touched: ui.NewSignal(false), hovered: ui.NewSignal[*toastStackCard](nil)}
	ui.ToastViewportBase(func(viewport ui.Element) {
		stack.viewport = viewport
		topInset := func() float32 {
			y := getTitleBarHeight()
			if anchor != nil {
				y = max(y, anchor().Y)
				if t.Touch {
					y = max(y, safe.Get().Top+t.Metrics.HeaderHeight)
				}
			}
			return y + t.Space(2)
		}
		available := func() float32 { return max(0, window.Get().Height-safe.Get().Bottom-topInset()-t.Space(2)) }
		rightInset := func() float32 {
			if anchor != nil && !t.Touch {
				if pane := anchor(); pane.W > 0 {
					return max(edge, window.Get().Width-pane.X-pane.W+edge)
				}
			}
			return edge
		}
		viewport.Style(s.Position(s.Absolute), s.Right(rightInset), s.Top(topInset),
			s.Width(width),
			s.Height(func() float32 { return min(stack.height(), available()) }),
			s.Overflow(func() s.OverflowMode {
				if stack.height() > available() {
					return s.Scroll
				}
				return s.Visible
			})).PassThrough(true)
		viewport.OnPressOutside(func() { stack.touched.Set(false) })
		viewport.Children(func() {
			// 卡片只用位移排布；让滚动视口按栈的实际总高计算滚动范围。
			ui.Box().Style(s.Height(stack.height), s.NoShrink(true)).PassThrough(true)
		})
		if notice != nil {
			viewport.Children(func() {
				notice(func(opt ToastNoticeOpt) {
					root := ui.Column().Role(ui.RoleStatus).Label(opt.Title)
					stack.card(root, toastOrder.Add(1), opt.Title, "", IconTriangleAlert, t.Colors.Warning, opt.Dismiss, opt.Actions, func() ui.Element { return ui.ButtonBase().OnClick(opt.Dismiss) })
				})
			})
		}
	}, func(parts ui.ToastParts) {
		icon, tone := IconInfo, t.Colors.Accent
		switch ToastKind(parts.Type) {
		case ToastSuccess:
			icon, tone = IconCircleCheck, t.Colors.Success
		case ToastError:
			icon, tone = IconCircleX, t.Colors.Danger
		}
		var actions func()
		if parts.Action != "" {
			actions = func() {
				styleToastAction(parts.ActionButton(), parts.Action)
			}
		}
		var order uint64
		if id, ok := strings.CutPrefix(parts.ID, toastIDPrefix); ok {
			order, _ = strconv.ParseUint(id, 10, 64)
		}
		if order == 0 {
			order = toastOrder.Add(1)
		}
		stack.card(parts.Root, order, parts.Title, parts.Description, icon, tone, parts.Dismiss, actions, parts.CloseButton)
	})
}

type toastStack struct {
	theme    Theme
	width    func() float32
	viewport ui.Element
	cards    *ui.Signal[[]*toastStackCard]
	touched  *ui.Signal[bool]
	hovered  *ui.Signal[*toastStackCard]
	leave    func()
}

type toastStackCard struct {
	order  uint64
	height func() float32
}

func (st *toastStack) expanded() bool {
	return st.touched.Get() || st.hovered.Get() != nil || !st.theme.Touch && st.viewport.FocusWithin()
}

func (st *toastStack) height() float32 {
	cards := st.cards.Get()
	if len(cards) == 0 {
		return 0
	}
	if !st.expanded() {
		return cards[0].height() + float32(min(len(cards), 3)-1)*st.theme.Space(2)
	}
	var h float32
	for i, card := range cards {
		if i > 0 {
			h += st.theme.Space(2)
		}
		h += card.height()
	}
	return h
}

func (st *toastStack) card(root ui.Element, order uint64, title, description string, icon *ui.SVG, tone s.Color, dismiss func(), actions func(), closeButton func() ui.Element) {
	t, c := st.theme, ui.Current()
	card := &toastStackCard{order: order, height: func() float32 { return 0 }}
	rank := ui.NewMemo(func() int { return slices.Index(st.cards.Get(), card) })
	behind := func() bool { return !st.expanded() && rank.Get() > 0 }
	invisible := func() bool { return !st.expanded() && rank.Get() >= 3 }
	const border = 1
	sidePad := t.Space(4)
	lineHeight := max(t.Space(6), toastActionTarget(t))
	verticalPad := sidePad - (lineHeight-t.Space(6))/2
	outerRadius := t.Metrics.RadiusLarge
	closeOpt := IconButtonOpt{Tooltip: text("close")}
	closeSize := float32(0)
	endPad := sidePad
	if t.Touch && actions != nil {
		// 以按钮底框而不是点击区计算内距；多行时底框仍与卡片右下角等距。
		endPad = verticalPad + (lineHeight-t.Metrics.ControlHeight)/2
		outerRadius = t.ConcentricRadius(t.Metrics.Radius, endPad+border)
	}
	if !t.Touch {
		closeSpec := t.IconButtonStyle(closeOpt.Size)
		closeSize = closeSpec.Target
		lineHeight = max(lineHeight, closeSize)
		verticalPad = sidePad - (lineHeight-t.Space(6))/2
		// 右上角的关闭底框到卡片顶边和右边等距。
		inset := verticalPad + (lineHeight-closeSize)/2
		outerRadius = t.ConcentricRadius(closeSpec.Radius, inset+border)
		radius := t.NestedRadius(outerRadius, inset+border)
		closeOpt.nestedRadius = &radius
	}
	// 首图标到左边的距离取单行卡片的半高；多行仍用同一列并对齐首行。
	startPad := verticalPad + (lineHeight-IconSizeLarge)/2
	closeInset := verticalPad + (lineHeight-closeSize)/2
	var reservedEnd float32
	if closeSize > 0 {
		reservedEnd = closeSize + closeInset + t.Space(2) - sidePad
	}
	root.Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Gap(0), s.Overflow(s.Clip), s.Radius(outerRadius), s.Background(t.Colors.Raised), s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(3), Color: s.RGB(0, 0, 0).Alpha(.10)}), s.BorderWidth(1), s.BorderColor(t.Colors.Border), s.ZIndex(func() int { return 4 - rank.Get() }))
	root.Style(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Pose: true, Opacity: true, Height: true}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	root.Style(s.Opacity(func() float32 {
		if invisible() {
			return 0
		}
		return 1
	}), s.Height(func() s.Length {
		if behind() {
			return s.Px(st.cards.Get()[0].height())
		}
		return s.Auto
	}), s.Pose(func() s.Transform {
		cards, index := st.cards.Get(), rank.Get()
		if index <= 0 {
			return s.Transform{Scale: 1}
		}
		if !st.expanded() {
			scale := 1 - float32(min(index, 2))*.045
			return s.Transform{Scale: scale, Y: float32(min(index, 2))*t.Space(2) + (1-scale)*cards[0].height()/2}
		}
		var y float32
		for _, prior := range cards[:index] {
			y += prior.height() + t.Space(2)
		}
		return s.Transform{Scale: 1, Y: y}
	}))
	root.IgnoreInput(invisible).AccessHidden(behind)
	if t.Touch {
		root.OnClick(func() {
			if len(st.cards.Peek()) > 1 {
				st.touched.Set(true)
			}
		})
	} else {
		root.OnHover(func(in bool) {
			if st.leave != nil {
				st.leave()
				st.leave = nil
			}
			if in {
				st.hovered.Set(card)
				return
			}
			// 跨过两张卡片之间的间隙时保留展开状态。
			st.leave = c.After(t.Motion.Fade, func() {
				st.leave = nil
				if st.hovered.Peek() == card {
					st.hovered.Set(nil)
				}
			})
		})
	}
	toastSwipe(root, func() bool { return !behind() }, dismiss)
	titleWidth := c.ShapeText(title, s.Of(s.Font(t.Typography.Font), s.FontSize(toastTitleSize(t)), s.FontWeight(s.Medium)), 0).Width
	// 标题按自然宽度与操作栏排一行；不足时让操作另起一行。
	titleMin := func() float32 {
		content := st.width() - startPad - endPad - 2*border - reservedEnd
		return min(titleWidth+IconSizeLarge+t.Space(2), max(0, content))
	}
	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(s.NoShrink(true), s.Padding(verticalPad, startPad), s.PaddingEnd(endPad), s.Gap(0)).IgnoreInput(behind).Children(func() {
			ui.Row().Style(s.Wrap(true), s.MinWidth(0), s.MinHeight(lineHeight), s.PaddingEnd(reservedEnd), s.Gap(t.Space(2)), s.Align(s.Center), s.AlignContent(s.Center)).Children(func() {
				ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(titleMin), s.MaxWidth(s.Percent(100)), s.Align(s.Start), s.Gap(t.Space(2))).Children(func() {
					ui.Row().Style(s.Height(t.Space(6)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
						ui.Icon(icon).Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.TextColor(tone))
					})
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						t.TextRole(ui.Text(title), TextUI).Style(s.FontSize(toastTitleSize(t)), s.FontWeight(s.Medium), s.FixedLineHeight(t.Space(6)))
						if description != "" {
							t.TextRole(ui.Text(description), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
						}
					})
				})
				if actions != nil {
					ui.Row().Style(s.NoShrink(true), s.Wrap(true), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.MarginLeft(s.AutoMargin), s.Justify(s.End), s.Align(s.Center), s.Gap(t.Space(1))).Children(actions)
				}
			})
			if closeSize > 0 {
				close := closeButton().Label(closeOpt.Tooltip).Style(s.Position(s.Absolute), s.Top(closeInset), s.InsetEnd(closeInset))
				styleIconButton(close, IconX, closeOpt)
			}
		})
		body.Style(s.Opacity(func() float32 {
			if behind() {
				return 0
			}
			return 1
		}))
	})
	size := body.Size()
	card.height = func() float32 { return size.Get().Height + 2*border }
	cards := append([]*toastStackCard{card}, st.cards.Peek()...)
	slices.SortFunc(cards, func(a, b *toastStackCard) int { return cmp.Compare(b.order, a.order) })
	st.cards.Set(cards)
	ui.OnCleanup(func() {
		st.cards.Set(slices.DeleteFunc(slices.Clone(st.cards.Peek()), func(x *toastStackCard) bool { return x == card }))
		if st.hovered.Peek() == card {
			st.hovered.Set(nil)
		}
		if len(st.cards.Peek()) == 0 {
			st.touched.Set(false)
		}
	})
}

// ToastAction 创建使用主题按钮外观与触控热区的通知操作。
func ToastAction(label string) ui.Element {
	button := ui.ButtonBase().Label(label)
	styleToastAction(button, label)
	return button
}

func toastTitleSize(t Theme) float32 { return min(14, t.Typography.BodySize) }

func toastActionTarget(t Theme) float32 {
	if t.Touch {
		return max(t.Metrics.ControlHeight, t.Metrics.MinTargetSize)
	}
	return t.Metrics.ControlHeight
}

func styleToastAction(button ui.Element, label string) {
	t := GetTheme()
	variant := buttonGhost
	if t.Style.ButtonChrome == ButtonChromeSurface {
		variant = buttonSurface
	}
	styleTextButton(button, label, variant, nil, toastActionTarget(t))
	button.Style(s.MinWidth(t.Metrics.MinTargetSize), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
}

// toastSwipe 在触控布局中跟随横拖，松手后按实际位移决定滑出还是归位。
func toastSwipe(card ui.Element, enabled func() bool, dismiss func()) {
	t := GetTheme()
	if !t.Touch {
		return
	}
	c := ui.Current()
	shown := ui.NewSignal(ui.Point{})
	size := c.Size()
	var exitX float32
	var canDismiss bool
	offset := ui.NewSignal(ui.Point{})
	card.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			canDismiss = enabled()
		case ui.PointerCancel:
			exitX = 0
		}
	}).Draggable(offset, ui.DraggableOptions{
		Axis: s.Horizontal, Animation: t.Motion.micro(), Shown: shown,
		Snap: func(ui.Point) ui.Point {
			// 短滑不受松手速度影响，滑出方向由实际位移决定。
			x := shown.Peek().X
			if !canDismiss || math.Abs(float64(x)) < float64(min(card.LayoutBounds().W/4, 88)) {
				exitX = 0
			} else {
				exitX = float32(math.Copysign(float64(size.Get().Width), float64(x)))
			}
			return ui.Point{X: exitX}
		},
		OnSettle: func(at ui.Point) {
			if !card.Valid() {
				return
			}
			if exitX != 0 && at.X == exitX {
				dismiss()
			} else if at.X != 0 {
				// 中途接住回弹再取消时，MyGo 先返回接住的位置。
				offset.Set(ui.Point{})
			}
		},
	})
}
