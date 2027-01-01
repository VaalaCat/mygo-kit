package kit

import (
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// MessageColumnInset 是消息正文和输入文字共享的最小水平留白。
const MessageColumnInset = 16

// MessageRowRole 决定相邻消息在阅读流中的留白。
type MessageRowRole uint8

const (
	MessageRowDefault MessageRowRole = iota
	MessageRowUser
	MessageRowTurnStart // 上一轮结束后的新提问。
	MessageRowActivity  // 聚合摘要，按过程标题排版。
	MessageRowAssistant
	MessageRowTurnTail
	MessageRowProcess     // 过程标题，包括带正文的来信。
	MessageRowProcessTail // 按过程标题排版的轮尾：运行中的等待行和补绘的中断标题。
)

// IsProcess 这一行是否显示过程标题？
func (r MessageRowRole) IsProcess() bool {
	return r == MessageRowProcess || r == MessageRowActivity || r == MessageRowProcessTail
}

// isTurnTail 这一行是否占轮尾位置？
func (r MessageRowRole) isTurnTail() bool {
	return r == MessageRowTurnTail || r == MessageRowProcessTail
}

// MessageListRow 提供虚拟行及当前阅读流中紧接它的过程标题。
type MessageListRow struct {
	ui.ListRow
	followedByProcess func() bool
}

// IsFollowedByProcess 当前行后是否紧接同轮的另一个过程标题？
func (r MessageListRow) IsFollowedByProcess() bool {
	return r.followedByProcess != nil && r.followedByProcess()
}

// MessageScrollerOpt 配置消息滚动区的留白、行角色和历史补页。
type MessageScrollerOpt[T any, K comparable] struct {
	// ComposerInset 读取悬浮输入区的实时高度；停靠或没有悬浮输入区时留空。
	ComposerInset func() float32
	// PinnedKey 为指定消息保留滚至视口顶部的空间；使用 ScrollTo(index, s.Start, *t.Motion.Panel) 定位。
	PinnedKey func() (K, bool)
	RowRole   func(T) MessageRowRole // 留白由主题按前后行角色计算。
	RowTurn   func(T) string         // 可选，保留跨轮分隔。
	// HasEarlier 和 LoadingEarlier 提供上一页的可用性和读取进度。
	HasEarlier     func() bool
	LoadingEarlier func() bool
	// OnReachTop 在滑到页首或拉过短页时请求上一页。
	OnReachTop func()
}

// MessageScroller 创建跟随最新消息的虚拟列表；用户上滚后浮出「回到底部」按钮，opt 指定滚到顶部的通知。
func MessageScroller[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, opt MessageScrollerOpt[T, K], row func(T, MessageListRow)) *ui.ListElement[T, K] {
	// 1. 保持列表尾部和消息行的稳定键。
	c := ui.Current()
	t := GetTheme()
	composerInset := opt.ComposerInset
	if composerInset == nil {
		composerInset = func() float32 { return 0 }
	}
	var list *ui.ListElement[T, K]
	root := ui.Column().Style(s.Grow(1), s.MinHeight(0))
	top := func() float32 { return float32(0) }
	if t.Touch {
		slot := root
		var margin func() float32
		margin, top = floatingBarInset(slot)
		slot.Children(func() {
			root = ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MarginTop(margin), s.Overflow(s.Clip), s.Background(t.Colors.Canvas))
		})
	}
	root.Children(func() {
		bottom := t.Space(4)

		// 用旧末行和固定尾栏前的末条消息区分实时追加与向上补页。
		var tail, lastMessage K
		count, hasMessage := 0, false
		arrivals := map[K]time.Time{}
		readRows := func() []T {
			var rows []T
			switch v := any(items).(type) {
			case []T:
				rows = v
			case func() []T:
				rows = v()
			case interface{ Get() []T }:
				rows = v.Get()
			}
			return rows
		}
		gap := t.Space(3)
		if opt.RowRole != nil {
			gap = 0
			readRows = ui.NewMemoFunc(readRows, nil).Get
		}
		source := func() []T {
			rows := readRows()
			if len(rows) == 0 {
				clear(arrivals)
			}
			if count > 0 && len(rows) > count {
				anchor, limit := tail, len(rows)
				if key(rows[limit-1]) == tail {
					limit--
					if opt.RowRole == nil || !opt.RowRole(rows[limit]).isTurnTail() || !hasMessage {
						limit = 0
					}
					anchor = lastMessage
				}
				now := c.Now()
				for k, at := range arrivals {
					if now.Sub(at) >= t.Motion.Fade {
						delete(arrivals, k)
					}
				}
				for i := limit - 2; i >= 0; i-- {
					if key(rows[i]) == anchor {
						for _, item := range rows[i+1 : limit] {
							if anchor == tail || !opt.RowRole(item).isTurnTail() {
								arrivals[key(item)] = now
							}
						}
						break
					}
				}
			}
			count, hasMessage = len(rows), false
			if count > 0 {
				tail = key(rows[count-1])
				for i := count - 1; i >= 0; i-- {
					if opt.RowRole == nil || !opt.RowRole(rows[i]).isTurnTail() {
						lastMessage, hasMessage = key(rows[i]), true
						break
					}
				}
			}
			return rows
		}
		list = ui.List(source, key, func(item T, r ui.ListRow) {
			line := ui.Row().Style(s.Justify(s.Center))
			messageRow := MessageListRow{ListRow: r}
			if opt.RowRole != nil {
				type rowFlow struct {
					prev, next      MessageRowRole
					joined, hasNext bool
				}
				roles := ui.NewMemo(func() rowFlow {
					i := r.Index()
					rows := readRows()
					if i < 0 || i+1 >= len(rows) || key(rows[i]) != key(item) {
						return rowFlow{}
					}
					prev, next := opt.RowRole(rows[i]), opt.RowRole(rows[i+1])
					joined := prev.IsProcess() && next.IsProcess() && (opt.RowTurn == nil || opt.RowTurn(rows[i]) == opt.RowTurn(rows[i+1]))
					return rowFlow{prev, next, joined, true}
				})
				messageRow.followedByProcess = func() bool { return roles.Get().joined }
				// 行首与正文起点重合，前插历史时虚拟列表保留的锚点不随上一行改变。
				line.Style(s.PaddingBottom(func() float32 {
					flow := roles.Get()
					if !flow.hasNext || flow.joined {
						return 0
					}
					prev, next := flow.prev, flow.next
					if prev == MessageRowProcessTail {
						prev = MessageRowTurnTail
					}
					if next == MessageRowProcessTail {
						next = MessageRowTurnTail
					}
					if prev == MessageRowProcess {
						prev = MessageRowActivity
					}
					if next == MessageRowProcess {
						next = MessageRowActivity
					}
					switch {
					case next == MessageRowTurnStart || prev == MessageRowTurnTail && next == MessageRowUser:
						return t.Space(8)
					case (prev == MessageRowUser || prev == MessageRowTurnStart) && (next == MessageRowAssistant || next == MessageRowActivity):
						return t.Space(4)
					case prev == MessageRowAssistant && next == MessageRowTurnTail || prev == MessageRowActivity && next == MessageRowAssistant:
						return t.Space(2)
					}
					return t.Space(3)
				}))
			}
			if at, ok := arrivals[key(item)]; ok {
				delete(arrivals, key(item))
				if c.Now().Sub(at) < t.Motion.Fade && !t.Motion.Reduced && !ui.Untrack(c.Preferences).ReduceMotion {
					entry := ui.NewAnimated(0, t.Motion.micro())
					line.Style(ui.LiveOpacity(entry), ui.LivePose(func() s.Transform {
						return s.Transform{Y: t.Space(1) * (1 - entry.Get())}
					}))
					entry.Set(1)
				}
			}
			line.Children(func() {
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.MaxWidth(t.Metrics.MessageMaxWidth), s.Gap(0)).Children(func() { row(item, messageRow) })
			})
		}).FollowEnd().Style(s.Grow(1), s.Gap(gap), s.Padding(t.Space(4), t.Metrics.MessageInset, bottom), s.PaddingTop(func() float32 { return t.Space(4) + top() }), s.PaddingBottom(func() float32 { return bottom + composerInset() }), s.Radius(0))
		if !t.Motion.Reduced {
			list.FollowAnimation(*t.Motion.Follow)
		}
		if opt.PinnedKey != nil {
			list.PinStart(opt.PinnedKey)
		}
		// 2. 观察原生列表的实际位移，不覆盖其触控滚动和惯性处理。
		scroll := ui.NewScrollState()
		list.TrackScroll(scroll)

		if t.Touch || opt.OnReachTop != nil {
			list.Focusable()
		}
		if t.Touch {
			// 手指开始纵向拖动消息列表时收起键盘。
			list.OnPanStart(func(axis s.Axis) {
				if axis == s.Vertical && c.FocusTakesText() {
					list.Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
		}
		if opt.OnReachTop != nil {
			attachEarlierHistory(root, list, scroll, opt.HasEarlier, opt.LoadingEarlier, opt.OnReachTop, false)
		}
		// 3. 只有离开末尾才提供跳转按钮。
		hidden := func() bool { return scroll.MaxY() <= 0 || list.AtEnd() }
		JumpToLatest(hidden, composerInset, func() { list.ScrollToEnd(*t.Motion.Scroll) })
	})
	return list
}

// TrajectoryListEarlier 将轨迹列表接入历史补页手势，返回下拉指示器是否正在显示。
func TrajectoryListEarlier[T any, K comparable](root ui.Element, list *ui.ListElement[T, K], scroll *ui.ScrollState, hasEarlier, loading func() bool, load func()) func() bool {
	return attachEarlierHistory(root, list, scroll, hasEarlier, loading, load, true)
}

func attachEarlierHistory[T any, K comparable](root ui.Element, list *ui.ListElement[T, K], scroll *ui.ScrollState, hasEarlier, loading func() bool, loadEarlier func(), touchPullOnly bool) func() bool {
	c, t := ui.Current(), GetTheme()
	allowed := func() bool { return hasEarlier == nil || hasEarlier() }
	load := func() {
		if allowed() && (loading == nil || !loading()) {
			loadEarlier()
		}
	}
	nearTop := t.Space(8)
	refreshing := ui.NewSignal(false)
	if t.Touch {
		nearTop = 0
		if loading != nil {
			ui.Watch(func() bool { return loading() && scroll.Y() <= 0 }, func(show, _ bool) {
				if !touchPullOnly || !show {
					refreshing.Set(show)
				}
			})
		}
		list.PullToRefresh(refreshing, func() {
			load()
			if loading == nil || !loading() {
				refreshing.Set(false)
			}
		}, allowed).PullToRefreshIndicator(pullRefreshSpinner(t)).Busy(refreshing)
	}
	if !t.Touch || !touchPullOnly {
		ui.Watch(scroll.Y, func(y, previous float32) {
			if y < previous && y <= nearTop && (previous > nearTop || previous == scroll.MaxY()) {
				load()
			}
		})
		// 短页没有位移，外层只观察向上的滚轮，不消费列表滚动。
		var lastWheel time.Time
		root.OnScroll(func(ev ui.ScrollEvent) bool {
			if ev.Mods == 0 && ev.DY < 0 && scroll.MaxY() == 0 {
				now := c.Now()
				if !ev.Momentum && (lastWheel.IsZero() || now.Sub(lastWheel) > t.Motion.DisclosureClose) {
					load()
				}
				lastWheel = now
			}
			return false
		})
		list.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || scroll.Y() > nearTop || !allowed() {
				return false
			}
			switch ev.Key {
			case ui.KeyUp, ui.KeyPageUp, ui.KeyHome:
				if !ev.Repeat {
					list.ScrollTo(0, s.Start)
					load()
				}
				return true
			}
			return false
		})
	}
	return refreshing.Get
}

// JumpToLatest 在脱离末尾时显示共享的回底按钮。
func JumpToLatest(hidden func() bool, composerInset func() float32, onClick func()) {
	t := GetTheme()
	if composerInset == nil {
		composerInset = func() float32 { return 0 }
	}
	progress, _ := motionProgress(func() bool { return !hidden() }, t.Motion.micro())
	holder := ui.Box().Style(s.Position(s.Absolute), s.Bottom(func() float32 { return t.Metrics.JumpInset + composerInset() }), ui.LiveOpacity(progress), ui.LivePose(func() s.Transform { return s.Transform{Y: t.Space(1) * (1 - progress.Get())} })).PassThrough(hidden).IgnoreInput(hidden).AccessHidden(hidden)
	if t.Touch {
		holder.KeepFocus()
	}
	const diameter = 40
	hit := max(float32(diameter), t.Metrics.MinTargetSize)
	holder.Style(s.Width(hit), s.Height(hit), s.Left(s.Percent(50)), s.TranslatePercent(-50, 0)).Children(func() {
		ui.ButtonBase().Label(text("jumpToLatest")).Style(s.Width(hit), s.Height(hit), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Box().Style(s.Width(diameter), s.Height(diameter), s.Radius(diameter/2), s.Background(t.Colors.Hover.Alpha(.9)), s.BorderWidth(1), s.BorderColor(t.Colors.Border), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(IconArrowDown).Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.TextColor(t.Colors.Text))
			})
		}).OnClick(func() {
			onClick()
		})
	})
}

// ClampedTextOpt 设置消息预览行数、渐隐底色、展开状态和超长消息的替代正文。
type ClampedTextOpt struct {
	Lines    int
	Surface  s.Color
	Open     *ui.Signal[bool]
	Expanded func() ui.Element
}

// ClampedText 只在末行右端覆盖渐隐按钮，正文仍可选择。
func ClampedText(content string, opt ClampedTextOpt) ui.Element {
	t := GetTheme()
	line := t.Typography.ProseLineHeight
	if opt.Lines <= 0 {
		opt.Lines = 4
	}
	if opt.Open == nil {
		opt.Open = ui.NewSignal(false)
	}
	if !opt.Surface.IsSet() {
		opt.Surface = t.Colors.Panel
	}
	const diameter = 28
	hit := max(float32(diameter), t.Metrics.MinTargetSize)
	limit := float32(opt.Lines) * line
	root := ui.Column().Style(s.MinWidth(0), s.NoShrink(true), s.Gap(0))
	size := root.Size()
	width := ui.NewMemo(func() float32 { return size.Get().Width })
	progress := DisclosureProgress(opt.Open, false)
	turn := ui.AnimateTo(func() float32 {
		if opt.Open.Get() {
			return 1
		}
		return 0
	}, t.Motion.micro())
	// 1. 按字符边界截取预览，折叠时测量和渲染共用同一前缀。
	const previewRunes = 2000
	prefix := content
	n := 0
	for i := range content {
		if n == previewRunes {
			prefix = content[:i]
			break
		}
		n++
	}
	displayed := ui.NewMemo(func() string {
		if opt.Expanded == nil && (opt.Open.Get() || progress.Get() > 0) {
			return content
		}
		return prefix
	})
	attrs := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize), s.FixedLineHeight(line))
	if opt.Expanded != nil {
		attrs = s.Of(attrs, s.MaxLines(opt.Lines+1))
	}
	c := ui.Current()
	isLong := func(l *ui.TextLayout) bool {
		return l != nil && (len(prefix) < len(content) || len(l.Lines) > opt.Lines)
	}
	long := func() bool {
		w := width.Get()
		return w > 0 && isLong(c.ShapeText(displayed.Get(), attrs, w))
	}
	customHeight := ui.NewSignal(float32(0))
	// 2. 列表测量时直接按传入的正文宽度折行，首帧不等 Size 回报。
	root.Measure(func(w, _ float32) (float32, float32) {
		l := c.ShapeText(displayed.Get(), attrs, w)
		if !isLong(l) {
			return l.Width, l.Height
		}
		full := l.Height
		if opt.Expanded != nil {
			full = max(limit, customHeight.Get()+line)
		} else if w-l.Lines[len(l.Lines)-1].Width < diameter+t.Space(2) {
			full += line
		}
		return l.Width, limit + (full-limit)*progress.Get()
	})
	ui.Effect(func() {
		displayed.Get()
		progress.Get()
		customHeight.Get()
		root.Relayout()
	})
	return root.Children(func() {
		clip := ui.Column().Style(s.Height(s.Fill), s.Overflow(s.Clip), s.MinWidth(0)).Selectable()
		clip.Children(func() {
			preview := func() { t.TextRole(ui.Text(displayed).Style(s.NoShrink(true), s.MinWidth(0)), TextProse).Style(attrs) }
			if opt.Expanded == nil {
				preview()
				return
			}
			ui.Show(func() bool { return opt.Open.Get() || progress.Get() > 0 }, func() {
				v := opt.Expanded()
				measured := v.Size()
				ui.Watch(measured.Get, func(z, _ ui.Size) { customHeight.Set(z.Height) })
			}, preview)
		})
		// 3. 圆形底框和图标各自绘制，额外热区不参与布局。
		ui.Show(long, func() {
			const fadeSteps = 12
			fade := t.Space(fadeSteps)
			ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Right(0), s.Width(fade+diameter), s.Height(line), ui.LiveOpacity(func() float32 { return 1 - turn.Get() })).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: fade, H: r.H}, ui.LinearGradient{From: opt.Surface.Alpha(0), To: opt.Surface, Angle: 90}, 0)
				p.Fill(ui.Rect{X: r.X + fade, Y: r.Y, W: diameter, H: r.H}, opt.Surface, 0)
			})
			button := ui.ButtonBase().Expanded(opt.Open).Label(func() string {
				if opt.Open.Get() {
					return text("collapse")
				}
				return text("expand")
			}).Style(s.Position(s.Absolute), s.Right((diameter-hit)/2), s.Bottom((line-hit)/2), s.Width(hit), s.Height(hit), s.Align(s.Center), s.Justify(s.Center)).OnClick(func() { opt.Open.Set(!opt.Open.Peek()) })
			// 折叠按钮失焦后，通知虚拟列表释放此前因焦点保留的离屏行。
			button.OnFocus(func(focused bool) {
				if !focused {
					root.Relayout()
				}
			})
			button.Children(func() {
				ui.Box().Style(s.Width(diameter), s.Height(diameter), s.Radius(diameter/2), s.Background(t.Colors.Hover), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(IconChevronDown).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.TextColor(t.Colors.Text), ui.LivePose(func() s.Transform { return s.Transform{Rotate: 180 * turn.Get()} }))
				})
			})
		})
	})
}
