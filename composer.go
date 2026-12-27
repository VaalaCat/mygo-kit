package kit

import (
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// ComposerOpt 由调用方持有草稿、附件、补全和发送状态。
type ComposerOpt struct {
	Recessed         func() bool // 临时输入卡打开时弱化正式输入区。
	Pending          func(inset, radius float32, background s.Color)
	OnFileDrop       func([]string)
	FileDropDisabled func() bool
	Content          func(card, content ui.Element)
}

// Composer 绘制输入区外壳，返回包含待发送队列和输入卡的区域。
func Composer(opt ComposerOpt) ui.Element {
	t := GetTheme()
	m := t.Metrics
	floating := t.Style.ComposerStyle == ComposerStyleFloating
	region := ui.Column().Style(s.NoShrink(true), s.Gap(0))
	width := m.ComposerContentWidth
	cardWidth := width + 2*m.ComposerInset
	bg := t.Colors.Composer
	if m.ComposerStroke > 0 {
		region.PassThrough(true)
	}
	if opt.Recessed != nil {
		// 1. 正式草稿与待发区整体后退，保留原来的布局和输入状态。
		c := ui.Current()
		region.Style(s.Dynamic(func() s.Attr {
			if opt.Recessed() {
				if t.Motion.Reduced || c.Preferences().ReduceMotion {
					return s.Opacity(.55)
				}
				return s.Of(s.Scale(.97), s.Opacity(.55))
			}
			return s.Of(s.Scale(1), s.Opacity(1))
		}))
		if !t.Motion.Reduced {
			region.Style(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Pose: true, Opacity: true}))
		}
	}
	size := region.Size()
	region.Style(s.Padding(func() s.Edges {
		if size.Get().Width >= m.MessageMaxWidth {
			return s.Pad(0, m.ComposerWideEdge, m.ComposerWideFoot)
		}
		return s.Pad(0, m.ComposerEdge, m.ComposerFoot)
	}))
	return region.Children(func() {
		if opt.Pending != nil {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(cardWidth), s.AlignSelf(s.Center), s.Gap(0)).Children(func() { opt.Pending(m.ComposerInset+t.Space(1), m.ComposerRadius, bg) })
		}
		if !floating {
			Divider(DividerHorizontal)
		}
		card := ui.Column().Key("composer").Style(s.NoShrink(true), s.Gap(0), s.Background(bg))
		if floating {

			card.Style(s.Width(s.Fill), s.MaxWidth(cardWidth), s.AlignSelf(s.Center), s.Radius(m.ComposerRadius))
		}
		if m.ComposerStroke > 0 {
			shadow := t.Style.IslandShadow
			card.Style(s.MinHeight(m.ComposerMinHeight), s.BorderWidth(m.ComposerStroke), s.BorderColor(t.Colors.Border), s.Shadow(s.BoxShadow{Y: shadow.Y, Blur: shadow.Blur, Color: shadow.Color}))
		}
		card.Children(func() {
			zone := ui.Column().Style(s.Padding(m.ComposerTop, m.ComposerInset, m.ComposerBottom))
			// 单一正文行从卡底向上布局，变高时先露出光标和工具栏。
			zone.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: t.Motion.DisclosureOpen, Ease: func(x float32) float32 { return x * (2 - x) }}, Height: true}), s.Reverse(true), s.Overflow(s.ClipY))
			if opt.OnFileDrop != nil {
				if opt.FileDropDisabled == nil {
					zone.OnFileDrop(opt.OnFileDrop)
				} else {
					ui.Watch(opt.FileDropDisabled, func(disabled, _ bool) {
						if disabled {
							zone.OnFileDrop(nil)
						} else {
							zone.OnFileDrop(opt.OnFileDrop)
						}
					})
				}
			}
			zone.Children(func() {
				ui.Row().Style(s.NoShrink(true), s.Justify(s.Center)).Children(func() {
					content := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.MaxWidth(width), s.Gap(m.ComposerGap))
					content.Children(func() { opt.Content(card, content) })
				})
			})
		})
	})
}

// ComposerPreviews 将有内容的预览区对齐正文，可换行的附件和材料共用外留白。
func ComposerPreviews(content func()) {
	t := GetTheme()
	m := t.Metrics
	inset := m.ComposerInputPadding
	top := max(0, m.ComposerInset+inset-m.ComposerTop)
	ui.Column().Style(s.Gap(m.ComposerGap), s.MinWidth(0), s.Padding(top, inset, 0)).Children(content)
}

// ComposerInput 设置输入卡焦点描边，返回补全列表的定位元素。
func ComposerInput(card, content ui.Element, input *ui.TextAreaElement, availableHeight func() float32) ui.Element {
	t := GetTheme()
	m := t.Metrics
	if t.Touch {
		// 最底层只接收正文和工具栏没有消费的点击，输入框自己处理光标和选区。
		card.Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.ZIndex(-1), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0)).HitTest(func(x, y float32, r ui.Rect) bool {
				radius := m.ComposerRadius
				dx, dy := max(0, radius-min(x-r.X, r.X+r.W-x)), max(0, radius-min(y-r.Y, r.Y+r.H-y))
				return dx*dx+dy*dy <= radius*radius
			}).KeepFocus().OnClick(func() { input.Focus() })
		})
	}
	input.Lines(m.ComposerMinLines, m.ComposerMaxLines).Style(s.Padding(m.ComposerInputPadding), s.MinHeight(m.ComposerInputHeight))
	if !t.Touch && availableHeight != nil {
		// 先给正在读的消息和输入工具栏留空间，其余高度交给输入框滚动。
		chrome := m.ComposerTop + m.ComposerBottom + 2*m.ComposerStroke + m.ComposerGap + max(m.ControlHeight, m.MinTargetSize) + max(m.ComposerFoot, m.ComposerWideFoot)
		input.Style(s.Dynamic(func() s.Attr {
			if height := availableHeight(); height > 0 {
				oneLine := 2*m.ComposerInputPadding + 1.5*t.Typography.BodySize
				const minimumMessageViewportHeight = 56
				limit := max(oneLine, height-chrome-minimumMessageViewportHeight)
				return s.Of(s.MinHeight(min(m.ComposerInputHeight, limit)), s.MaxHeight(limit))
			}
			return s.MinHeight(m.ComposerInputHeight)
		}))
	}
	if t.Style.ComposerStyle != ComposerStyleFloating {
		return content
	}
	if t.Touch {
		return card
	}
	ui.Effect(func() { input.Focused(); card.Repaint() })
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if input.Focused() {
			p.Border(r, t.Colors.BorderFocused, 1, t.Metrics.ComposerRadius)
		}
	})
	return card
}

// ComposerToolbar 在桌面将选择控件靠右，在触控模式下紧跟附件入口。
func ComposerToolbar(add, controls, actions func()) ui.Element {
	t := GetTheme()
	toolbar := ui.Row()
	gap := t.Space(1)
	if t.Touch {
		toolbar.KeepFocus()
		gap = 0
	}
	return toolbar.Style(s.MarginX(-t.Metrics.ComposerToolbarOutset), s.Gap(gap), s.Align(s.Center)).Children(func() {
		add()
		if t.Touch {
			ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.MarginX(t.Space(1)), s.Gap(t.Space(2)), s.Align(s.Center)).Children(controls)
			ui.Spacer()
		} else {
			ui.Spacer()
			controls()
		}
		actions()
	})
}

// ComposerChoiceButton 在一个工具栏胶囊中显示选中值、补充状态和展开箭头。
func ComposerChoiceButton(icon func() *ui.SVG, label string, value, detail func() string) ui.Element {
	// 1. 应用工具栏的热区和胶囊样式。
	t := GetTheme()
	icons := t.RowIcons()
	b := button("", buttonGhost).Label(label).Role(ui.RolePopUpButton).Style(s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween))
	StylePillButton(b)
	// 2. 文字按完整内容取自然宽，按实际分到的宽度显示档位或省略号。
	return b.Children(func() {
		ui.Show(func() bool { return icon() != nil }, func() {
			ui.Icon(icon).Style(s.Width(icons.Leading), s.Height(icons.Leading), s.NoShrink(true), s.TextColor(icons.Foreground))
		})
		context := ui.Current()
		gap := t.Space(2)
		font := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize), s.FontWeight(400), s.SingleLine(true))
		text := ui.Row().Style(s.Width(func() float32 {
			width := context.ShapeText(value(), font, 0).Width
			if status := detail(); status != "" {
				width += gap + context.ShapeText(status, font, 0).Width
			}
			return width
		}), s.Shrink(1), s.MinWidth(0), s.Overflow(s.Clip))
		layout := &composerChoiceText{gap: gap, detail: detail}
		text.Children(func() {
			layout.name = t.TextRole(ui.Text(value), TextUI).Style(s.SingleLine(true), s.Ellipsis(func() string {
				if detail() != "" {
					// 省略号有独立的灰色文字节点，模型截断只保留完整字形。
					return "\u200B"
				}
				return "…"
			}))
			layout.effort = t.TextRole(ui.Text(detail), TextUI).Style(s.SingleLine(true), s.TextColor(t.Colors.TextTertiary))
			layout.omission = t.TextRole(ui.Text("…"), TextUI).Style(s.SingleLine(true), s.TextColor(t.Colors.TextTertiary)).AccessHidden(true)
		})
		text.Placer(layout)
		ui.Effect(func() {
			value()
			detail()
			text.Relayout()
		})
		ui.Icon(IconChevronDown).Style(s.Width(icons.Chevron), s.Height(icons.Chevron), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
	})
}

// composerChoiceText 在同一布局轮次按优先级排布模型名、档位和省略号。
type composerChoiceText struct {
	name, effort, omission ui.Element
	gap                    float32
	detail                 func() string
}

// ContentSize 读取一行文字的自然大小。
func (text *composerChoiceText) ContentSize() (float32, float32) {
	// 1. 自然宽度由完整模型名与档位决定，不读上一次的布局。
	nameWidth, height := text.name.MeasureWithin(1e30, 1e30)
	if text.detail() == "" {
		return nameWidth, height
	}
	effortWidth, _ := text.effort.MeasureWithin(1e30, height)
	return nameWidth + text.gap + effortWidth, height
}

// Place 按一行内可用宽度放置文字。
func (text *composerChoiceText) Place(width, height float32) {
	// 1. 文字排在同一行，没用到的节点留在裁剪区外。
	nameWidth, _ := text.name.MeasureWithin(1e30, height)
	if text.detail() == "" {
		text.omission.Place(0, height, 0, 0)
		text.effort.Place(0, height, 0, 0)
		text.name.Place(0, 0, min(width, nameWidth), height)
		return
	}
	effortWidth, _ := text.effort.MeasureWithin(1e30, height)
	if nameWidth+text.gap+effortWidth <= width {
		text.omission.Place(0, height, 0, 0)
		text.name.Place(0, 0, nameWidth, height)
		text.effort.Place(nameWidth+text.gap, 0, effortWidth, height)
		return
	}
	// 2. 先给唯一的灰色省略号留空间，再按剩余宽度截模型名。
	text.effort.Place(0, height, 0, 0)
	markerWidth, _ := text.omission.MeasureWithin(1e30, height)
	gap := min(text.gap, max(0, width-nameWidth-markerWidth))
	limit := max(0, width-gap-markerWidth)
	nameWidth, _ = text.name.MeasureWithin(limit, height)
	nameWidth = min(limit, nameWidth)
	text.name.Place(0, 0, nameWidth, height)
	text.omission.Place(nameWidth+gap, 0, min(width, markerWidth), height)
}

// ComposerActionsOpt 指定输入栏右侧的用量、排队和主操作。
type ComposerActionsOpt struct {
	ShowContext           func() bool
	ContextRatio          func() float32
	ContextMenu           func(ui.Element)
	ShowQueue             func() bool
	QueueLabel, QueueHint string
	CanSubmit, CanStop    func() bool
	Primary               func() ComposerPrimaryAction
	OnQueue, OnStop       func()
	OnSend                func() bool // 返回是否将焦点从输入框移到发送按钮。
}

// ComposerPrimaryAction 指定当前主操作的文字与状态。
type ComposerPrimaryAction struct {
	Label, Hint                   string
	Stopping                      bool
	Sending                       bool
	SendStarted, SendAcknowledged time.Time
}

// ComposerActions 在独立的点击槽中绘制用量环、排队和主操作。
func ComposerActions(opt ComposerActionsOpt) {
	t := GetTheme()
	// 1. 触控组两端的视觉面向组内收拢，排队和各操作的点击槽不动。
	actionFaceGapReduction := t.Space(1) / 2
	// 2. 触控用量环与交互底框共用同一个视觉槽。
	ui.Show(opt.ShowContext, func() {
		slot := t.Metrics.MinTargetSize
		ringSize := t.Space(5)
		ring := func() {
			ui.DynamicOn(opt.ContextRatio, func(ratio float32) { ToolbarProgressRing(ratio, ringSize) })
		}
		geometry := s.Of(s.NoShrink(true), s.Width(slot), s.MinHeight(slot), s.Padding(0), s.Align(s.Center), s.Justify(s.Center))
		if !t.Touch {
			opt.ContextMenu(GhostButton("").Style(geometry).Children(ring))
			return
		}
		spec := t.IconButtonStyle(IconButtonNav)
		centeredRingInset := (slot - ringSize) / 2
		ringInset := func() float32 {
			if opt.ShowQueue() {
				return t.Metrics.ComposerToolGap - (spec.Target-spec.Glyph)/2 - actionFaceGapReduction
			}
			return centeredRingInset
		}
		diameter := func() float32 { return min(spec.Surface, ringSize+2*ringInset()) }
		faceInset := func() float32 {
			return ringInset() - (diameter()-ringSize)/2
		}
		context := ui.ButtonBase().Group().Style(geometry, s.Justify(s.End), s.PaddingEnd(faceInset)).FocusRing(false)
		styleButtonCursor(context)
		var face ui.Element
		context.Children(func() {
			face = ui.Row().PassThrough(true).Style(s.Width(diameter), s.Height(diameter), s.Align(s.Center), s.Justify(s.Center),
				s.Radius(func() float32 { return diameter() / 2 }),
				s.GroupHover(s.Background(spec.Hover)), s.GroupPressed(s.Background(spec.Active)),
			).Children(ring)
		})
		context.DrawOver(func(p *ui.Painter, _ ui.Rect) {
			if !p.Disabled() && context.FocusVisible() {
				paintCircleButtonFocus(p, face.LayoutBounds(), t.Colors.BorderFocused)
			}
		})
		opt.ContextMenu(context)
	})
	// 3. 排队与主按钮独立响应当前操作，主按钮保留原位和焦点。
	action := ui.NewMemo(opt.Primary)
	ui.Show(opt.ShowQueue, func() {
		IconButtonWith(IconListEnd, opt.QueueLabel, IconButtonOpt{Size: IconButtonNav, Tooltip: opt.QueueHint}).Disabled(func() bool { return action.Get().Sending || !opt.CanSubmit() }).OnClick(opt.OnQueue)
	})
	disabled := func() bool {
		switch act := action.Get(); {
		case act.Sending:
			return true
		case act.Stopping:
			return !opt.CanStop()
		default:
			return !opt.CanSubmit()
		}
	}
	button := ui.ButtonBase().DimDisabled(false).Label(func() string { return action.Get().Label }).Disabled(disabled)
	button.OnClick(func() {
		if action.Peek().Stopping {
			opt.OnStop()
		} else if opt.OnSend() {
			button.Focus()
		}
	})
	composerPrimaryFace(t, button, action, disabled, 2*actionFaceGapReduction)
}

// composerPrimaryFace 在固定操作槽内切换箭头、停止与等待指示器。
func composerPrimaryFace(t Theme, button ui.Element, action *ui.Memo[ComposerPrimaryAction], disabled func() bool, endPad float32) {
	buttonOpt := sendButtonOpt(t, IconButtonPrimary)
	spec := t.IconButtonStyle(buttonOpt.Size)
	w, radius := spec.Target, spec.Radius
	if t.Touch || buttonOpt.Tone == iconButtonCirclePrimary {
		w, radius = min(spec.Target, spec.Surface), min(spec.Target, spec.Surface)/2
	}
	if t.Touch {
		spec.Glyph = t.Metrics.SolidIconSize
		w, radius = min(w, t.Metrics.SolidButtonSize), min(w, t.Metrics.SolidButtonSize)/2
	} else {
		endPad = 0
		TooltipWith(button, TooltipOpt{DynamicText: func() string { return action.Get().Hint }})
	}
	styleButtonCursor(button)
	button.Group().FocusRing(false).Style(s.Width(spec.Target), s.Height(spec.Target), s.Padding(0), s.PaddingEnd(endPad), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	showDots := composerWaitingDots(t, action)
	waitingBG, waitingFG := s.Transparent, t.Colors.TextSecondary
	if t.Touch {
		waitingBG, waitingFG = t.Colors.Active, t.Colors.Text
	}
	colors := func(hovered, pressed bool) (s.Color, s.Color) {
		act := action.Get()
		if showDots.Get() || act.Sending {
			return waitingBG, waitingFG
		}
		tone := buttonOpt.Tone
		if tone == IconButtonPrimary && act.Stopping {
			tone = IconButtonDanger
		}
		off := disabled()
		bg, fg := iconButtonColors(t, spec, tone, off, !off && hovered, !off && pressed, !off && button.FocusVisible(), pressed)
		if off {
			return bg.Alpha(.5), fg.Alpha(.5)
		}
		return bg, fg
	}
	ink := func() s.Color { _, fg := colors(false, false); return fg }
	button.Children(func() {
		face := ui.Box().PassThrough(true).AccessHidden(true).Style(s.Width(w), s.Height(w), s.Radius(radius), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				idle, _ := colors(false, false)
				hover, _ := colors(true, false)
				press, _ := colors(true, true)
				return s.Of(s.Background(idle), s.GroupHover(s.Background(hover)), s.GroupPressed(s.Background(press)))
			}), ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Colors: true}))
		face.Children(func() {
			mounted := false
			transition := func(el ui.Element) {
				if !t.Motion.Reduced {
					el.Style(iconSwapTransition(t, mounted))
				}
				mounted = true
			}
			ui.Show(showDots.Get, func() {
				transition(spinnerWithColor(min(IconSizeLarge, spec.Glyph), waitingFG).PassThrough(true))
			}, func() {
				glyph := ui.Icon(func() *ui.SVG {
					if action.Get().Stopping {
						return IconStop
					}
					return IconArrowUp
				}).PassThrough(true).Style(s.Width(spec.Glyph), s.Height(spec.Glyph), s.TextColor(ink))
				if !t.Motion.Reduced {
					glyph.ContentTransition(ContentFade(t))
				}
				transition(glyph)
			})
		})
		button.DrawOver(func(p *ui.Painter, _ ui.Rect) {
			if p.Disabled() || !button.FocusVisible() {
				return
			}
			if w != spec.Target {
				paintCircleButtonFocus(p, face.LayoutBounds(), t.Colors.BorderFocused)
			} else if t.Style.FocusOutside || !t.isOne && t.Style.ButtonChrome != "" {
				if !t.Style.FocusOutside {
					p.Border(face.LayoutBounds(), t.Colors.AccentText, 1, radius)
				} else {
					paintFocusRing(p, face.LayoutBounds(), &t, radius)
				}
			}
		})
	})
}

// composerWaitingDots 只调度九点的显示时间，回执立即更新主操作。
func composerWaitingDots(t Theme, action *ui.Memo[ComposerPrimaryAction]) *ui.Signal[bool] {
	const delay, hold = 120 * time.Millisecond, 400 * time.Millisecond
	c := ui.Current()
	show := ui.NewSignal(false)
	ui.Watch(func() ComposerPrimaryAction { return action.Get() }, func(act, _ ComposerPrimaryAction) {
		appear := act.SendStarted.Add(delay)
		now := c.Now()
		switch {
		case act.SendStarted.IsZero(), !act.Sending && act.SendAcknowledged.Before(appear):
			show.Set(false)
		case now.Before(appear):
			show.Set(false)
			ui.OnCleanup(c.After(appear.Sub(now), func() { show.Set(true) }))
		case act.Sending:
			show.Set(true)
		default:
			leave := appear.Add(t.Motion.micro().Duration + hold)
			show.Set(now.Before(leave))
			if now.Before(leave) {
				ui.OnCleanup(c.After(leave.Sub(now), func() { show.Set(false) }))
			}
		}
	})
	return show
}

// SendButton 按输入卡形态绘制操作按钮。
func SendButton(icon *ui.SVG, label, hint string, tone IconButtonTone) ui.Element {
	// 1. 读取主操作槽规格，并为桌面挂载提示。
	t := GetTheme()
	opt := sendButtonOpt(t, tone)
	if !t.Touch {
		opt.Tooltip = hint
	}
	return IconButtonWith(icon, label, opt)
}

// sendButtonOpt 返回当前输入卡主操作的尺寸和底框。
func sendButtonOpt(t Theme, tone IconButtonTone) IconButtonOpt {
	// 1. 触控与悬浮输入卡沿用各自的主按钮样式。
	switch {
	case t.Touch:
		return IconButtonOpt{Tone: IconButtonSolid}
	case t.Style.ComposerStyle == ComposerStyleFloating:
		return IconButtonOpt{Size: IconButtonNav, Tone: iconButtonCirclePrimary}
	default:
		return IconButtonOpt{Size: IconButtonNav, Tone: tone}
	}
}

// ConversationStage 排布消息正文与输入区，并把悬浮输入区的高度读取函数交给正文。
func ConversationStage(body func(composerInset func() float32), composer func(availableHeight func() float32)) {
	// 1. 输入区和正文共享同一块可用空间；输入框按这块区域的实测高度限高。
	if composer == nil {
		body(nil)
		return
	}
	t := GetTheme()
	stage := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(0))
	size := stage.Size()
	availableHeight := func() float32 { return size.Get().Height }
	stage.Children(func() {
		if t.Metrics.ComposerStroke <= 0 {
			body(nil)
			composer(availableHeight)
			return
		}
		// 2. 悬浮输入区叠在正文上，正文读取其实际布局高度。
		content := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Background(s.Transparent))
		dock := ui.Column().Style(s.Position(s.Absolute), s.Bottom(0), s.Left(0), s.Right(0)).PassThrough(true)
		size := dock.Size()
		composerInset := func() float32 { return size.Get().Height }
		content.Children(func() { body(composerInset) })
		dock.Children(func() {
			start, fade := -t.Space(6), t.Space(6)
			if t.Touch {
				start, fade = 0, t.Metrics.ComposerRadius
			}
			ui.Box().Style(s.Position(s.Absolute), s.Top(start), s.Bottom(0), s.Left(0), s.Right(0)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
				mid := min(fade, r.H)
				p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: mid}, ui.LinearGradient{From: t.Colors.Canvas.Alpha(0), To: t.Colors.Canvas, Angle: 180}, 0)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + mid, W: r.W, H: r.H - mid}, t.Colors.Canvas, 0)
			})
			composer(availableHeight)
		})
	})
}

// ComposerQueueOpt 让排队区在内容变化时保留同一个标题、展开状态和滚动视口。
type ComposerQueueOpt struct {
	Expanded *ui.Signal[bool]
	Title    func() string
	Count    func() int
	Preview  func() (text, detail string) // 折叠标题上的下一条输入及其类型标记。
}

// ComposerQueue 在输入卡平直顶边上绘制可折叠队列，超过三行时仅滚动正文。
func ComposerQueue(title string, count int, rows func(), options ...ComposerQueueOpt) ui.Element {
	opt := ComposerQueueOpt{}
	if len(options) > 0 {
		opt = options[0]
	}
	if opt.Title == nil {
		opt.Title = func() string { return title }
	}
	if opt.Count == nil {
		opt.Count = func() int { return count }
	}
	t := GetTheme()
	m := t.Metrics
	const maxRows = 3
	inset := t.MenuPadding()
	radius := m.ComposerRadius
	margin := max(radius, m.ComposerInset+inset)
	stroke := max(1, m.ComposerStroke)
	pad := inset - stroke
	height := max(m.ControlHeight, m.RowHeight)
	transition := ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: t.Motion.DisclosureOpen, Ease: ui.EaseOut}, ExitDuration: t.Motion.DisclosureClose, Opacity: true})
	queue := ui.Column().Style(transition, s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)), s.MarginX(margin), s.Padding(pad, pad, inset), s.Gap(0), s.Background(t.Colors.Composer), s.BorderColor(t.Colors.Border), s.BorderWidth(stroke, stroke, 0, stroke), s.Radius(radius, radius, 0, 0))
	expanded := opt.Expanded
	if expanded == nil {
		expanded = ui.NewSignal(true)
	}
	queue.Children(func() {
		ui.Column().Style(FadeTransition(t), s.Gap(0)).Children(func() {
			toggle := ui.ButtonBase().Label(opt.Title).Expanded(expanded).OnClick(func() { expanded.Set(!expanded.Peek()) })
			styleSelectableRow(toggle, false, 0, t.NestedRadius(radius, inset))
			styleListRowLead(toggle, t).Style(s.Height(height), s.Justify(s.Start), s.Padding(0, t.RowInset()), s.NoShrink(true)).Children(func() {
				ListRowIconSlot().Children(func() {
					ui.Icon(func() *ui.SVG {
						if expanded.Get() {
							return IconChevronDown
						}
						return IconChevronRight
					}).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.TextColor(t.Colors.TextSecondary))
				})
				t.TextRole(ui.Text(opt.Title), TextUI).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.TextColor(t.Colors.TextSecondary))
				if opt.Preview != nil {
					ui.Show(func() bool { return !expanded.Get() }, func() {
						type summary struct{ text, detail string }
						preview := ui.NewMemo(func() summary {
							text, detail := opt.Preview()
							return summary{text, detail}
						})
						ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Overflow(s.ClipX), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Show(func() bool { return preview.Get().detail != "" }, func() {
								t.TextRole(ui.Text(func() string { return preview.Get().detail }), TextCaption).Style(s.SingleLine(true), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
							})
							t.TextRole(ui.Text(func() string { return preview.Get().text }), TextUI).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0), s.TextColor(t.Colors.TextSecondary))
						})
					})
				}
			})
			initial := float32(0)
			if expanded.Peek() {
				initial = 1
			}
			progress := ui.NewAnimated(initial, *t.Motion.Panel)
			ui.Watch(expanded.Get, func(open, _ bool) {
				to, duration := float32(0), t.Motion.DisclosureClose
				if open {
					to, duration = 1, t.Motion.DisclosureOpen
				}
				progress.Animate(to, ui.Animation{Duration: duration, Ease: ui.EaseOut})
			})
			ui.Show(func() bool { return expanded.Get() || progress.Get() > 0 }, func() {
				ui.ScrollView().Disabled(func() bool { return !expanded.Get() }).Style(s.Height(func() float32 { return float32(min(opt.Count(), maxRows)) * height * progress.Get() }), s.NoShrink(true), s.Gap(0)).Children(rows)
			})
		})
	})
	return queue
}

// ComposerQueueRow 对齐预览、补充说明和图片计数，操作按钮在触控端常显。
func ComposerQueueRow(preview, detail, images string, actions func() []ui.Element) ui.Element {
	t := GetTheme()
	height := max(t.Metrics.RowHeight, t.Metrics.ControlHeight)
	row := StyleInlineListRow(ui.Row()).Style(ComposerTransition(t), s.Height(height))
	layout := t.RowActionLayout(height, 0, t.Metrics.Radius)
	return row.Children(func() {
		ListRowIconSlot()
		ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			if preview != "" {
				label := RowTitle(preview).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0))
				TooltipWith(label, TooltipOpt{Truncated: true})
			}
			if detail != "" {
				RowDescription(detail).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
			}
			if images != "" {
				ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					ui.Icon(IconImage).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.TextColor(t.Colors.TextSecondary))
					RowDescription(images).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
				})
			}
		})
		if actions != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Metrics.ActionGap), s.Align(s.Center)).Children(func() {
				buttons := actions()
				if len(buttons) > 0 {
					row.Style(s.PaddingEnd(layout.EndInset))
					for _, button := range buttons {
						layout.StyleButton(button)
					}
				}
				RevealListRowActions(row, buttons...)
			})
		}
	})
}
