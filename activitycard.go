package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// ActivityStatus 是条目标题行里紧跟标题的状态；空值表示成功或没有状态，不显示图标。
type ActivityStatus string

// 条目标题行的非成功状态。
const (
	ActivityRunning     ActivityStatus = "running"
	ActivityFailed      ActivityStatus = "failed"
	ActivityInterrupted ActivityStatus = "interrupted"
	ActivityBlocked     ActivityStatus = "blocked"
	ActivityStopped     ActivityStatus = "stopped"
)

// ActivityTone 是标题和类型图标的语义色；普通条目用次要色，悬停时变正文色。
type ActivityTone int

// 条目标题行的语义色。
const (
	ActivityNormal ActivityTone = iota
	ActivityWarning
	ActivityDanger
)

// ActivityPart 是单行摘要中的一段，Code 表示原样展示的参数值。
type ActivityPart struct {
	Text string
	Code bool
}

// ActivityTool 保存单块工具详情；命令与输出回调直接绘制正文，不再嵌套标题或边框。
type ActivityTool struct {
	Command, Output func()
	ArgumentsLabel  string
	Arguments       func()
}

// ActivityCardOpt 指定条目标题行的图标、标题、摘要和状态。
type ActivityCardOpt struct {
	// Tool 将命令、输出合并到单一阅读块，同时传入 detail 时，触控使用 Tool，桌面使用 detail。
	Tool    *ActivityTool
	Icon    *ui.SVG // 类型图标，可展开的条目在悬停、聚焦和展开时换成箭头
	Title   string
	Summary string         // 参数摘要，单行截断，不加悬停提示
	Parts   []ActivityPart // 按序接在 Summary 后面，段间以空格分开。
	// Action 响应式读取工具标题和参数，设置后取代 Title 和 Parts。
	Action      func() (string, []ActivityPart)
	Status      ActivityStatus
	StatusLabel string // 非空时给状态图标设置说明与悬停提示
	Group       bool   // 过程组用紧凑的成员缩进，摘要后绘制异常图标
	Tone        ActivityTone
	Shimmer     bool // 标题闪烁，用于思考、压缩、运行中
	// Extra 是紧跟标题的自定义交互内容，例如 Session 链接；它在展开按钮之外，设置后不再显示 Summary。
	Extra func()
}

type activityAction struct {
	title string
	parts []ActivityPart
}

// ActivityCard 显示一行 28 高的条目标题行，detail 非空时可展开；展开状态由调用方持有。
//
//	[图标/箭头 16] 标题  状态  摘要 ········ [操作]
//
// actions 是独立于展开按钮的右侧图标按钮，只在悬停或键盘聚焦本行时可见；
// detail 内容与标题文字左对齐，左侧竖线对齐图标中线，块之间间隔 12。
func ActivityCard(open *ui.Signal[bool], opt ActivityCardOpt, actions func(), detail func()) ui.Element {
	t := GetTheme()
	// 1. 双传时仅挂载一个详情，单传沿用调用方选择。
	if !t.Touch && detail != nil {
		opt.Tool = nil
	}
	// 2. 标题与参数共用一份可选的响应式读取。
	readAction := func() activityAction { return activityAction{title: opt.Title, parts: opt.Parts} }
	if opt.Action != nil {
		readAction = ui.NewMemoFunc(func() activityAction {
			title, parts := opt.Action()
			return activityAction{title: title, parts: parts}
		}, nil).Get
	}
	root := ui.Column().Style(s.Gap(0), s.NoShrink(true))
	root.Children(func() {
		height := t.Metrics.ControlHeight
		if opt.Tool != nil {
			height = t.Metrics.RowHeight
		}
		if opt.Group {
			height = t.Space(8)
		}

		row := ui.Row().Style(s.Height(height), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center))
		var lead ui.Element
		row.Children(func() {
			// 3. 左半是展开按钮；没有详情时是不可交互的普通行，没有箭头。
			expandable := detail != nil || opt.Tool != nil

			if expandable {
				lead = ui.CollapsibleBase(open).Trigger
			} else {
				lead = ui.Row()
			}
			label := func() string {
				action := readAction()
				label := action.title
				if opt.Extra == nil {
					if opt.Summary != "" {
						label += " " + opt.Summary
					}
					for _, part := range action.parts {
						label += " " + part.Text
					}
				}
				return label
			}

			lead.Style(s.Height(height), s.MinWidth(0), s.Shrink(1), s.Overflow(s.ClipX))
			if opt.Extra == nil {
				lead.Style(s.Grow(1))
			}
			styleListRowLead(lead, t).Label(label)
			if expandable {
				StyleControlFocus(lead)
			}

			hover := ui.NewSignal(false)
			lead.OnHover(hover.Set)
			lead.Children(func() {
				activityLead(t, opt, readAction, func(fg s.Color) {
					ui.Dynamic(func() {
						icon := opt.Icon
						if expandable && (hover.Get() || lead.FocusVisible() || open.Get()) {
							icon = IconChevronRight
							if open.Get() {
								icon = IconChevronDown
							}
						}
						if icon != nil {
							iconSlot(icon, fg)
						}
					})
				})
			})
			if opt.Extra != nil {
				ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Align(s.Center), s.Margin(0, 0, 0, t.Space(1))).Children(opt.Extra)
			}
			// 4. 操作是兄弟节点，占位不变，仅在悬停或聚焦本行时显示。
			if actions != nil {
				wrap := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center))

				RevealListRowActions(row, wrap)
				wrap.Children(actions)
			}
		})
		// 5. 详情缩进到标题文字起点，左侧竖线落在 16 宽图标位的中线。
		if tool := opt.Tool; tool != nil {
			DisclosureBody(open, func() {
				ui.Box().Style(s.Background(t.Colors.Inset), s.Radius(t.Metrics.Radius), s.Padding(t.Space(2), t.Space(3)), s.Gap(t.Space(2)), s.Overflow(s.Clip)).Children(func() {
					if tool.Command != nil {
						tool.Command()
					}
					if tool.Output != nil {
						if tool.Command != nil {
							ContentDivider(DividerHorizontal)
						}
						tool.Output()
					}
				})
				if tool.Arguments != nil {
					Disclosure(tool.ArgumentsLabel, ui.NewSignal(false), tool.Arguments)
				}
			})
		} else if detail != nil {
			gap, indent := t.Space(3), t.Space(4)-1
			if opt.Group {
				gap, indent = t.Space(2), t.Space(2)-1
			}
			disclosureBody(open, [4]float32{gap, 0, gap, t.Space(2)}, func() {
				ui.Row().Style(s.Gap(0)).Children(func() {
					ContentDivider(DividerVertical)

					t.TextRole(ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(gap), s.PaddingStart(indent)), TextUI).Children(detail)
				})
			})
		}
	})
	return root
}

// activityLead 绘制展开按钮内的图标位、标题、状态和摘要。
func activityLead(t Theme, opt ActivityCardOpt, readAction func() activityAction, drawIcon func(s.Color)) {
	// 1. 标题色：语义色优先，其余次要色，悬停、聚焦、展开时变正文色。
	fg := t.Colors.TextSecondary
	switch {
	case opt.Tone == ActivityWarning:
		fg = t.Colors.Warning
	case opt.Tone == ActivityDanger:
		fg = t.Colors.Danger
	}
	// 2. 业务图标、展开箭头和运行进度都使用同一图标列，随后绘制标题。
	drawIcon(fg)
	titleAndSummary := func() {
		title := func() string { return readAction().title }
		if opt.Shimmer {
			shimmerLabel(title, func() bool { return true }).Style(s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Overflow(s.ClipX))
		} else {
			t.TextRole(ui.Text(title).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), TextUI).Style(s.TextColor(fg))
		}
		if !opt.Group {
			StatusIcon(opt.Status)
		}
		if opt.Extra != nil {
			return
		}
		renderSummary := func() {
			role := TextUI
			if opt.Tool != nil {
				role = TextCode
			}
			spans := func() []ui.Span { return activitySummarySpans(opt.Summary, readAction().parts, t.Typography) }
			t.TextRole(ui.Spans(spans).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.Ellipsis("…"), s.Overflow(s.ClipX)), role).Style(s.TextColor(t.Colors.TextSecondary))
		}
		if opt.Summary != "" {
			renderSummary()
		} else if opt.Action != nil {
			ui.Show(func() bool { return len(readAction().parts) > 0 }, renderSummary)
		} else if len(opt.Parts) > 0 {
			renderSummary()
		}
	}
	if opt.Tool != nil {
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Baseline), s.MinWidth(0), s.Shrink(1), s.Overflow(s.ClipX)).Children(titleAndSummary)
		return
	}
	if !opt.Group {
		titleAndSummary()
		return
	}
	// 3. 组标题与动作共用可截断区域，右侧异常标记始终可见。
	ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.MinWidth(0), s.Shrink(1), s.Overflow(s.Clip)).Children(titleAndSummary)
	if opt.StatusLabel != "" {
		status := ui.Row().Style(s.NoShrink(true)).Focusable().Label(opt.StatusLabel)
		status.Children(func() { StatusIcon(opt.Status) })
		Tooltip(status, opt.StatusLabel)
	}
}

// activitySummarySpans 将摘要和参数排成一行，代码参数使用等宽字体。
func activitySummarySpans(summary string, parts []ActivityPart, ty Typography) []ui.Span {
	// 1. 用空格分隔动作和各个参数。
	spans := make([]ui.Span, 0, len(parts)+1)
	if summary != "" {
		spans = append(spans, ui.Span{Text: summary})
	}
	for _, part := range parts {
		span := ui.Span{Text: part.Text}
		if len(spans) > 0 {
			span.Text = " " + span.Text
		}
		if part.Code {
			span.Style = s.Of(s.Font(ty.MonoFont), s.FontSize(ty.CodeSize))
		}
		spans = append(spans, span)
	}
	return spans
}

// StatusIcon 绘制活动状态图标；成功不显示任何内容。
func StatusIcon(status ActivityStatus) {
	t := GetTheme()
	switch status {
	case ActivityRunning:
		ui.Row().Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Style(s.AlignSelf(s.Center)).Label(text("statusRunning")).Children(func() { Spinner(IconSizeLarge) })
	case ActivityFailed:
		iconSlot(IconAlert, t.Colors.Danger).Style(s.AlignSelf(s.Center)).Label(text("statusFailed"))
	case ActivityInterrupted:
		iconSlot(IconCirclePause, t.Colors.Warning).Style(s.AlignSelf(s.Center)).Label(text("statusInterrupted"))
	case ActivityBlocked:
		iconSlot(IconBan, t.Colors.Warning).Style(s.AlignSelf(s.Center)).Label(text("statusBlocked"))
	case ActivityStopped:
		iconSlot(IconCircleStop, t.Colors.Warning).Label(text("statusStopped"))
	}
}

// TurnTailStatus 指定回复底栏当前显示的内容。
type TurnTailStatus string

const (
	TurnTailIdle        TurnTailStatus = ""
	TurnTailWaiting     TurnTailStatus = "waiting"
	TurnTailSlow        TurnTailStatus = "slow"
	TurnTailDone        TurnTailStatus = "done"
	TurnTailInterrupted TurnTailStatus = "interrupted"
)

// TurnTailOpt 提供底栏状态、提示文字与可用操作。
type TurnTailOpt struct {
	Status                      func() TurnTailStatus
	SlowLabel, InterruptedLabel string
	Retry, Actions              func()
}

// TurnTail 在固定高度的回复底栏中显示等待提示或轮次结束操作。
func TurnTail(opt TurnTailOpt) ui.Element {
	t := GetTheme()
	c := ui.Current()
	if opt.InterruptedLabel == "" {
		opt.InterruptedLabel = text("statusInterrupted")
	}
	// 1. 普通等待和慢响应共用一行，其余状态独立显示。
	status := ui.NewMemo(opt.Status)
	return ui.Box().Style(s.Height(t.Metrics.ControlHeight), s.NoShrink(true)).Children(func() {
		ui.DynamicOn(func() TurnTailStatus {
			state := status.Get()
			if state == TurnTailSlow {
				return TurnTailWaiting
			}
			return state
		}, func(state TurnTailStatus) {
			if state == TurnTailIdle {
				return
			}
			row := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Gap(t.Space(2)), FadeTransition(t))
			row.Children(func() {
				switch state {
				case TurnTailWaiting:
					// 2. 等待圆点延迟出现，慢响应时只切换旁边的提示文字。
					dot := ui.NewSignal(false)
					ui.OnCleanup(c.After(400*time.Millisecond, func() { dot.Set(true) }))
					ui.Show(dot, func() {
						diameter := t.Typography.BodySize * .75
						ui.Box().Style(s.Width(diameter), s.Height(diameter), FadeTransition(t)).Label(text("waiting")).Children(func() {
							phase := ui.Loop(1600*time.Millisecond, ui.Linear)
							ui.Box().Style(s.Width(diameter), s.Height(diameter), s.Radius(diameter/2), s.Background(t.Colors.TextSecondary), ui.LiveOpacity(func() float32 { return .675 - .225*float32(math.Cos(float64(phase.Get())*2*math.Pi)) }))
						})
					})
					ui.Show(func() bool { return status.Get() == TurnTailSlow }, func() {
						t.TextRole(ui.Text(opt.SlowLabel).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX)), TextProse).Style(s.TextColor(t.Colors.TextMetadata), FadeTransition(t))
					})
				case TurnTailDone:
					// 3. 轮次完成后显示操作；中断时显示提示与重试按钮。
					if opt.Actions != nil {
						opt.Actions()
					}
				case TurnTailInterrupted:
					t.TextRole(ui.Text(opt.InterruptedLabel).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX)), TextCaption).Style(s.TextColor(t.Colors.TextMetadata))
					if opt.Retry != nil {
						IconButtonTip(IconRefresh, text("retry")).OnClick(opt.Retry)
					}
				}
			})
		})
	})
}

// activityPreviewMeasureBytes 只限制测量保留宽度时送入整形的前缀。
const activityPreviewMeasureBytes = 96

// activityPreviewPrefix 取不切断 UTF-8 字符的测量前缀。
func activityPreviewPrefix(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}

// ActivityLine 显示思考或过程组的标题、当前动作、参数和异常图标。
func ActivityLine(read func() ActivityCardOpt, open *ui.Signal[bool], details func()) ui.Element {
	t := GetTheme()
	opt := ui.NewMemoFunc(read, nil)
	title := func() string { return opt.Get().Title }
	icon := func() *ui.SVG { return opt.Get().Icon }
	label := func() string {
		line := opt.Get()
		var label strings.Builder
		label.WriteString(line.Title)
		if line.Summary != "" {
			label.WriteString(" " + line.Summary)
		}
		for _, part := range line.Parts {
			label.WriteString(" " + part.Text)
		}
		return label.String()
	}
	row := ui.Row().Style(s.Height(t.Metrics.ControlHeight), s.NoShrink(true), s.Align(s.Center), s.Gap(t.Space(2)))
	// 1. 类型、异常图标和展开箭头独占槽位，标题、动作和参数在剩余空间排版。
	row.Children(func() {
		var trigger ui.Element
		if details == nil {
			trigger = ui.Row()
		} else {
			trigger = ui.ButtonBase().Expanded(open).OnClick(func() { open.Set(!open.Peek()) })
		}
		trigger.Label(label).Style(s.Height(t.Metrics.ControlHeight), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start), s.Gap(t.Space(2)), s.TextColor(t.Colors.TextSecondary))
		trigger.Children(func() {
			ui.Show(func() bool { return icon() != nil }, func() {
				icons := t.RowIcons()
				ListRowIconSlot().Children(func() {
					ui.Icon(icon).Style(s.Width(icons.Leading), s.Height(icons.Leading), s.NoShrink(true))
				})
			})
			ui.Row().Style(s.Align(s.Baseline), s.Gap(t.Space(2)), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX)).Children(func() {
				singleLine := s.Of(s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"), s.Overflow(s.ClipX))
				shimmerLabel(title, func() bool { return opt.Get().Shimmer }).Style(singleLine, s.NoWrap(false), s.Shrink(1))
				ui.Show(func() bool { line := opt.Get(); return line.Summary != "" || len(line.Parts) > 0 }, func() {
					// 先给动作和参数各留一段可读宽度；空间充足时仍按内容紧凑排列。
					ctx := ui.Current()
					textStyle := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize))
					summary := func() string { return opt.Get().Summary }
					spans := ui.NewMemoFunc(func() []ui.Span { return activitySummarySpans("", opt.Get().Parts, t.Typography) }, nil)
					partWidth := ui.NewMemo(func() float32 {
						parts := spans.Get()
						remaining := activityPreviewMeasureBytes
						for i, part := range parts {
							if len(part.Text) > remaining {
								parts = parts[:i]
								if prefix := activityPreviewPrefix(part.Text, remaining); prefix != "" {
									part.Text = prefix
									parts = append(parts[:i:i], part)
								}
								break
							}
							remaining -= len(part.Text)
						}
						return min(4*t.Typography.BodySize, ctx.ShapeRichText(parts, textStyle, 0).Width)
					})
					actionWidth := ui.NewMemo(func() float32 {
						prefix := activityPreviewPrefix(summary(), activityPreviewMeasureBytes)
						if prefix == "" {
							return 0
						}
						return min(6*t.Typography.BodySize, ctx.ShapeText(prefix, textStyle, 0).Width)
					})
					previewWidth := func() float32 {
						w, action := partWidth.Get(), actionWidth.Get()
						if w > 0 && action > 0 {
							w += t.Space(2)
						}
						return w + action
					}
					ui.Row().Style(s.Align(s.Baseline), s.Gap(t.Space(2)), s.Basis(0), s.Grow(1), s.MinWidth(previewWidth), s.Overflow(s.ClipX)).Children(func() {
						ui.Show(func() bool { return summary() != "" }, func() {
							t.TextRole(ui.Text(summary), TextUI).Style(singleLine, s.Shrink(1))
						})
						ui.Show(func() bool { return len(opt.Get().Parts) > 0 }, func() {
							t.TextRole(ui.Spans(spans.Get), TextUI).Style(singleLine, s.Basis(0), s.Grow(1), s.MinWidth(partWidth.Get))
						})
					})
				})
			})
			if details == nil {
				return
			}
			ui.Icon(func() *ui.SVG {
				if open.Get() {
					return IconChevronDown
				}
				return IconChevronRight
			}).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.NoShrink(true))
		})
		ui.DynamicOn(func() ActivityStatus { return opt.Get().Status }, func(status ActivityStatus) {
			var fallbackLabel string
			switch status {
			case ActivityFailed:
				fallbackLabel = text("statusFailed")
			case ActivityInterrupted:
				fallbackLabel = text("statusInterrupted")
			default:
				return
			}
			label := func() string {
				if label := opt.Get().StatusLabel; label != "" {
					return label
				}
				return fallbackLabel
			}
			marker := ui.Row().Style(s.NoShrink(true)).Role(ui.RoleImage).Focusable().Label(label)
			marker.Children(func() { StatusIcon(status) })
			tooltip(marker, marker, label, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: t.Space(1)})
		})
	})
	// 2. 展开后在标题下挂载详情。
	if details != nil {
		DisclosureBody(open, details)
	}
	return row
}
