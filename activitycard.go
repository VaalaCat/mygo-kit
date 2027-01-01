package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"math"
	"slices"
	"strconv"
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

// ActivityCount 是活动行标题中的矢量图标和对应次数。
type ActivityCount struct {
	Icon  *ui.SVG
	Count int
}

const activityToolInset = 3 // 工具正文的左右内边距档位。

// ActivityTool 保存单块工具详情；命令与输出回调直接绘制正文，不再嵌套标题或边框。
type ActivityTool struct {
	Command, Output func()
	ArgumentsLabel  string
	Arguments       func()
}

// ActivityCardOpt 指定条目标题行的图标、标题、摘要和状态。
type ActivityCardOpt struct {
	// Tool 将命令、输出合并到单一阅读块，同时传入 detail 时，触控使用 Tool，桌面使用 detail。
	OpenDetails   func() // 触控标题点按后打开会话级详情。
	DetailsOnly   bool   // 只绘制详情面板标题与正文。
	Tool          *ActivityTool
	Icon          *ui.SVG // 类型图标，可展开的条目在悬停、聚焦和展开时换成箭头
	Title         string
	Counts        []ActivityCount // 非零次数按标题顺序传入；Title 用于历史文字及无障碍朗读。
	CountsOngoing bool            // 仍在继续的过程组显示图标计数。
	SummaryKey    string          // 活动标题的类别集合，变化时整段滚动替换。
	Summary       string          // 参数摘要，单行截断，不加悬停提示
	Parts         []ActivityPart  // 按序接在 Summary 后面，段间以空格分开。
	// PreviewKey 标识当前动作与阶段；相同非空键的参数增量在原处更新。
	PreviewKey string
	// Action 响应式读取工具标题和参数，设置后取代 Title 和 Parts。
	Action func() (string, []ActivityPart)
	Status ActivityStatus
	// DynamicStatus 取代静态状态，并按运行状态开启或停止标题微光。
	DynamicStatus func() ActivityStatus
	// DeterminateProgress 替代单条过程行的运行转圈，不影响过程组状态。
	DeterminateProgress func() bool
	StatusLabel         string              // 非空时给状态图标设置说明与悬停提示
	InlineBody          *ActivityInlineBody // 正文直接接在活动标题下，而非使用详情的上下留白。
	Group               bool                // 过程组用紧凑的成员缩进，摘要后绘制异常图标
	Tone                ActivityTone
	Shimmer             bool // 标题闪烁，用于思考、压缩、运行中
	// Extra 是紧跟标题的自定义交互内容，例如 Session 链接；它在展开按钮之外，设置后不再显示 Summary。
	Extra func()
	Retry *ActivityRetry // 始终可见；有其他操作时位于其左侧。
}

// ActivityRetry 提供活动行重试按钮的可访问名称、可用性和点击行为。
type ActivityRetry struct {
	Label    string
	Disabled func() bool
	OnClick  func()
}

// ActivityInlineBody 是活动标题下的来信预览及其与后续过程行的关系。
type ActivityInlineBody struct {
	Preview           func() // 无预览时留空，不占高度。
	FollowedByProcess func() bool
}

type activityAction struct {
	title string
	parts []ActivityPart
}

// ActivityCard 按过程行密度显示条目标题，detail 非空时可展开；展开状态由调用方持有。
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
	if opt.DetailsOnly {
		root := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(2)))
		root.Children(func() {
			activityDetailsHeading(t, func() string { return readAction().title }, opt.DynamicStatus, opt.Status, opt.StatusLabel)
			if tool := opt.Tool; tool != nil {
				if tool.Command != nil {
					tool.Command()
				}
				if tool.Output != nil {
					tool.Output()
				}
				if tool.Arguments != nil {
					Disclosure(tool.ArgumentsLabel, ui.NewSignal(false), tool.Arguments)
				}
			} else if detail != nil {
				detail()
			}
		})
		return root
	}
	openDetails := t.Touch && opt.OpenDetails != nil && (detail != nil || opt.Tool != nil)
	root := ui.Column().Style(s.Gap(0), s.NoShrink(true))
	root.Children(func() {
		height := t.processRowHeight
		if opt.Group {
			height = t.Space(8)
		}

		row := ui.Row().Style(s.Height(height), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center))
		var lead ui.Element
		row.Children(func() {
			// 3. 左半是展开按钮；没有详情时是不可交互的普通行，没有箭头。
			expandable := detail != nil || opt.Tool != nil

			if openDetails {
				lead = ui.ButtonBase().Style(s.Justify(s.Start)).OnClick(opt.OpenDetails)
			} else if expandable {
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

			lead.Children(func() {
				activityLead(t, opt, readAction, func(fg s.Color) {
					activityLeadIcon(lead, expandable && !openDetails, open, func() *ui.SVG {
						if openDetails {
							return IconArrowUpRight
						}
						return opt.Icon
					}, fg)
				})
			})
			if opt.Extra != nil {
				ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Align(s.Center), s.Margin(0, 0, 0, t.Space(1))).Children(opt.Extra)
			}
			// 4. 实际操作靠右，桌面仅切换调试按钮的可见性。
			if retry := opt.Retry; retry != nil {
				button := IconButtonWith(IconRefresh, retry.Label, IconButtonOpt{Size: IconButtonProcessRow, Tooltip: retry.Label}).OnClick(retry.OnClick)
				if retry.Disabled != nil {
					button.Disabled(retry.Disabled)
				}
			}
			if actions != nil {
				wrap := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center))

				RevealListRowActions(row, wrap)
				wrap.Children(actions)
			}
		})
		// 5. 详情使用工具正文或带引导线的折叠布局。
		if openDetails {
			if body := opt.InlineBody; body != nil && body.Preview != nil {
				ui.Column().Style(s.MinWidth(0), s.PaddingStart(t.ActivityInlineBodyInset()), s.PaddingBottom(func() float32 {
					if body.FollowedByProcess != nil && body.FollowedByProcess() {
						return t.Space(1)
					}
					return 0
				})).Children(body.Preview)
			}
			return
		}
		if tool := opt.Tool; tool != nil {
			DisclosureBody(open, func() {
				ui.Box().Style(s.Background(t.Colors.Inset), s.Radius(t.Metrics.Radius), s.Padding(t.Space(2), t.Space(activityToolInset)), s.Gap(t.Space(2)), s.Overflow(s.Clip)).Children(func() {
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
		} else if body := opt.InlineBody; body != nil {
			// 来信预览和展开内容都从标题底部开始，只有正文实际可见时才留出尾距。
			bodyFlow := func(draw func()) {
				ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(2)), s.PaddingBottom(func() float32 {
					if body.FollowedByProcess != nil && body.FollowedByProcess() {
						return t.Space(1)
					}
					return 0
				})).Children(draw)
			}
			var preview func()
			if body.Preview != nil {
				preview = func() {
					bodyFlow(func() {
						ui.Column().Style(s.MinWidth(0), s.PaddingStart(t.ActivityInlineBodyInset())).Children(body.Preview)
					})
				}
			}
			if detail != nil {
				disclosureBodies(open, [4]float32{}, func() {
					bodyFlow(func() { activityDetailContent(t, t.Space(3), t.ActivityInlineBodyInset(), detail) })
				}, preview)
			} else if preview != nil {
				preview()
			}
		} else if detail != nil {
			activityGuidedDetails(t, open, opt.Group, detail)
		}
	})
	return root
}

// activityDetailsHeading 绘制过程详情的标题及实时状态。
func activityDetailsHeading(t Theme, title func() string, readStatus func() ActivityStatus, status ActivityStatus, label string) {
	// 1. 标题按面板文字角色排版，状态贴右显示。
	ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)), s.MinHeight(t.processRowHeight)).Children(func() {
		t.TextRole(ui.Text(title), TextNavTitle).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis(rollEllipsis))
		if readStatus == nil {
			readStatus = func() ActivityStatus { return status }
		}
		activityStatusSlot(t, readStatus, func() string { return label }, false, 0)
	})
}

// activityGuidedDetails 让详情引导线对齐标题图标槽中线。
func activityGuidedDetails(t Theme, open *ui.Signal[bool], compact bool, detail func()) {
	activityDetailsWithPreview(t, open, compact, detail, nil)
}

func activityDetailsWithPreview(t Theme, open *ui.Signal[bool], compact bool, detail, collapsed func()) {
	// 1. 过程组使用紧凑的成员间距与缩进。
	gap, inset := t.Space(3), t.ActivityInlineBodyInset()
	if compact {
		gap, inset = t.Space(2), t.ActivityGroupMemberInset()
	}
	disclosureBodies(open, [4]float32{gap, 0, gap, 0}, func() {
		activityDetailContent(t, gap, inset, detail)
	}, collapsed)
}

// ActivityGroupMemberInset 是展开的聚合成员相对摘要行的缩进，也用于计算成员可用宽度。
func (t Theme) ActivityGroupMemberInset() float32 { return t.RowIcons().Slot/2 + t.Space(2) }

// ActivityInlineBodyInset 是来信正文到活动行起点的缩进，也用于测量预览宽度。
func (t Theme) ActivityInlineBodyInset() float32 { return t.RowIcons().Slot + t.Space(2) }

// activityDetailContent 对齐标题图标中线和正文起点。
func activityDetailContent(t Theme, gap, inset float32, detail func()) {
	guideInset := (t.RowIcons().Slot - 1) / 2
	indent := inset - guideInset - 1
	ui.Row().Style(s.Gap(0), s.PaddingStart(guideInset)).Children(func() {
		ContentDivider(DividerVertical)
		t.TextRole(ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(gap), s.PaddingStart(indent)), TextUI).Children(detail)
	})
}

// ActivityGroupMembers 排列聚合成员；连续过程行之间不加留白。
func ActivityGroupMembers[T, K comparable](read func() []T, key func(T) K, isProcess func(T) bool, draw func(ui.Element, func() T, func() bool)) {
	t := GetTheme()
	type member struct {
		item              T
		after             float32
		followedByProcess bool
	}
	ui.Column().Style(s.MinWidth(0), s.Gap(0)).Children(func() {
		ui.ForStore(func() []member {
			items := read()
			members := make([]member, len(items))
			for i, item := range items {
				members[i].item = item
				if i+1 < len(items) {
					members[i].followedByProcess = isProcess(items[i+1])
					if !isProcess(item) || !members[i].followedByProcess {
						members[i].after = t.Space(2)
					}
				}
			}
			return members
		}, func(row member) K { return key(row.item) }, func(row *ui.Store[member]) {
			item := row.Select(func(v *member) T { return v.item })
			after := row.Select(func(v *member) float32 { return v.after })
			box := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(2)), s.MarginBottom(after.Get))
			followedByProcess := row.Select(func(v *member) bool { return v.followedByProcess })
			draw(box, item.Get, followedByProcess.Get)
		})
	})
}

// activityLeadIcon 在首图标槽显示业务图标或展开箭头。
func activityLeadIcon(trigger ui.Element, expandable bool, open *ui.Signal[bool], icon func() *ui.SVG, color s.Color) {
	// 1. 展开箭头优先，收起时悬停或键盘聚焦显示向右箭头。
	var hover *ui.Signal[bool]
	if expandable {
		hover = ui.NewSignal(false)
		trigger.OnHover(hover.Set)
	}
	image := ui.NewMemo(func() *ui.SVG {
		if expandable {
			if open.Get() {
				return IconChevronDown
			}
			if hover.Get() || trigger.FocusVisible() {
				return IconChevronRight
			}
		}
		return icon()
	})
	t := GetTheme()
	icons := t.RowIcons()
	ListRowIconSlot().Hidden(func() bool { return image.Get() == nil }).Children(func() {
		glyph := ui.Icon(image.Get).Style(s.Width(icons.Leading), s.Height(icons.Leading), s.NoShrink(true), s.TextColor(color))
		if !t.Motion.Reduced {
			glyph.ContentTransition(ContentFade(t))
		}
	})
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
		if opt.DynamicStatus != nil {
			shimmerLabel(title, func() bool { return opt.DynamicStatus() == ActivityRunning }).Style(s.NoWrap(false), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Overflow(s.ClipX))
		} else if opt.Shimmer {
			shimmerLabel(title, func() bool { return true }).Style(s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Overflow(s.ClipX))
		} else {
			t.TextRole(ui.Text(title).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), TextUI).Style(s.TextColor(fg))
		}
		if !opt.Group {
			var spinnerOffset float32
			if opt.Tool != nil {
				spinnerOffset = t.processTitleMarkerOffset
			}
			if opt.DynamicStatus != nil {
				activityStatusSlot(t, func() ActivityStatus {
					status := opt.DynamicStatus()
					if status == ActivityRunning && opt.DeterminateProgress != nil && opt.DeterminateProgress() {
						return ""
					}
					return status
				}, func() string { return opt.StatusLabel }, false, spinnerOffset)
			} else {
				activityStatusIcon(opt.Status, spinnerOffset)
			}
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
	if opt.DynamicStatus != nil {
		activityStatusSlot(t, opt.DynamicStatus, func() string { return opt.StatusLabel }, false, 0)
	} else if opt.StatusLabel != "" {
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
	activityStatusIcon(status, 0)
}

// activityStatusIcon 绘制状态标记；工具标题可微调转圈的光学中心。
func activityStatusIcon(status ActivityStatus, spinnerOffset float32) {
	t := GetTheme()
	// 1. 运行中单独绘制转圈；其余状态图标按主题颜色和尺寸绘制。
	var icon *ui.SVG
	color := t.Colors.Warning
	var label string
	switch status {
	case ActivityRunning:
		ui.Row().Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.AlignSelf(s.Center), s.Y(spinnerOffset)).Label(text("statusRunning")).Children(func() { Spinner(IconSizeLarge) })
		return
	case ActivityFailed:
		icon, color, label = IconAlert, t.Colors.Danger, text("statusFailed")
	case ActivityInterrupted:
		icon, label = IconCirclePause, text("statusInterrupted")
	case ActivityBlocked:
		icon, label = IconBan, text("statusBlocked")
	case ActivityStopped:
		icon, label = IconCircleStop, text("statusStopped")
	default:
		return
	}
	marker := ListRowIconSlot().Label(label).Children(func() {
		ui.Icon(icon).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.NoShrink(true), s.TextColor(color))
	})
	if status != ActivityStopped {
		marker.Style(s.AlignSelf(s.Center))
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
	return ui.Box().Style(s.Height(t.processRowHeight), s.NoShrink(true)).Children(func() {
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
			row := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Gap(t.Space(2)))
			if state != TurnTailWaiting {
				row.Style(FadeTransition(t))
			}
			row.Children(func() {
				switch state {
				case TurnTailWaiting:
					// 2. 等待圆点延迟出现，慢响应时只切换旁边的提示文字。
					appear := s.Of(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Opacity: true}), s.Enter(s.Opacity(0)))
					dot := ui.NewSignal(false)
					ui.OnCleanup(c.After(400*time.Millisecond, func() { dot.Set(true) }))
					ListRowIconSlot().Children(func() {
						ui.Show(dot, func() {
							diameter := t.Typography.BodySize * .75
							ui.Box().Style(s.Width(diameter), s.Height(diameter), appear).Label(text("waiting")).Children(func() {
								phase := ui.Loop(1600*time.Millisecond, ui.Linear)
								ui.Box().Style(s.Width(diameter), s.Height(diameter), s.Radius(diameter/2), s.Background(t.Colors.TextSecondary), ui.LiveOpacity(func() float32 { return .675 - .225*float32(math.Cos(float64(phase.Get())*2*math.Pi)) }))
							})
						})
					})
					ui.Show(func() bool { return status.Get() == TurnTailSlow }, func() {
						t.TextRole(ui.Text(opt.SlowLabel).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX)), TextProse).Style(s.TextColor(t.Colors.TextMetadata), appear)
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

// ActivityLineOpt 提供活动行的标题、展开状态以及可选的两种正文。
type ActivityLineOpt struct {
	Summary     func() ActivityCardOpt
	Open        *ui.Signal[bool]
	Details     func()
	OpenDetails func()
	DetailsOnly bool
	Collapsed   func()
	// InitialWidth 是实测的可用整行宽度，仅在标题未完成布局时使用。
	InitialWidth float32
}

// activityLineTextMinWidth 是标题整行（含首图标和状态槽）使用文字计数的最小宽度。
const activityLineTextMinWidth = 560

// ActivityLine 显示活动标题并在展开正文与折叠预览之间过渡。
func ActivityLine(options ActivityLineOpt) ui.Element {
	t := GetTheme()
	open, details := options.Open, options.Details
	opt := ui.NewMemoFunc(options.Summary, nil)
	if options.DetailsOnly {
		root := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(2)))
		root.Children(func() {
			activityDetailsHeading(t, func() string { return opt.Get().Title }, func() ActivityStatus { return opt.Get().Status }, "", "")
			if details != nil {
				details()
			}
		})
		return root
	}
	openDetails := t.Touch && options.OpenDetails != nil && details != nil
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
	root := ui.Column().Style(s.Gap(0), s.NoShrink(true), s.MinWidth(0))
	root.Children(func() {
		height := t.processRowHeight
		row := ui.Row().Style(s.Height(height), s.NoShrink(true), s.Align(s.Center), s.Gap(t.Space(2)))
		rowSize := row.Size()
		compact := ui.NewMemo(func() bool {
			width := rowSize.Get().Width
			if width == 0 {
				width = options.InitialWidth
			}
			return width < activityLineTextMinWidth
		})
		// 1. 首图标和异常标记各占一槽，标题、动作和参数在剩余空间排版。
		row.Children(func() {
			var trigger ui.Element
			if openDetails {
				trigger = ui.ButtonBase().OnClick(options.OpenDetails)
			} else if details == nil {
				trigger = ui.Row()
			} else {
				trigger = ui.ButtonBase().Expanded(open).OnClick(func() { open.Set(!open.Peek()) })
			}
			trigger.Label(label).Style(s.Height(height), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start), s.Gap(t.Space(2)), s.TextColor(t.Colors.TextSecondary))
			trigger.Children(func() {
				activityLeadIcon(trigger, details != nil && !openDetails, open, func() *ui.SVG {
					if openDetails {
						return IconArrowUpRight
					}
					return opt.Get().Icon
				}, t.Colors.TextSecondary)
				ui.Row().Style(s.Align(s.Baseline), s.Gap(t.Space(2)), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX)).Children(func() {
					singleLine := s.Of(s.SingleLine(true), s.MinWidth(0), s.Ellipsis(rollEllipsis), s.Overflow(s.ClipX))
					activityLineHeading(t, singleLine, opt.Get, compact.Get)
					activityLinePreview(t, singleLine, func() activityPreview {
						line := opt.Get()
						return activityPreview{key: line.PreviewKey, summary: line.Summary, parts: line.Parts}
					})
				})
			})
			activityStatusSlot(t, func() ActivityStatus {
				line := opt.Get()
				if line.DynamicStatus != nil {
					return line.DynamicStatus()
				}
				return line.Status
			}, func() string { return opt.Get().StatusLabel }, true, 0)
		})
		// 2. 展开后在标题下挂载详情。
		if details != nil && !openDetails {
			ui.DynamicOn(func() bool { return opt.Get().Group }, func(group bool) {
				if group {
					activityDetailsWithPreview(t, open, true, details, options.Collapsed)
				} else {
					disclosureBodies(open, [4]float32{}, details, options.Collapsed)
				}
			})
		}
	})
	return root
}

type activityHeading struct {
	title, key string
	compact    bool
	counts     []ActivityCount
	spans      []ui.Span
	icons      []rollInlineIcon
}

// activityLineHeading 绘制文字或图标计数，两种版式共用滚动与扫光。
func activityLineHeading(t Theme, singleLine s.Attr, read func() ActivityCardOpt, narrow func() bool) {
	// 1. 两种计数都使用等宽数位；普通标题沿用原生文字。
	size := t.RowIcons().Leading
	font := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize), s.FontWeight(400))
	ctx := ui.Current()
	// 2. 同一组结束时只翻计数层；历史首次挂载直接显示文字。
	type countFace struct{ ongoing, narrow bool }
	readFace := func() countFace { return countFace{read().CountsOngoing, narrow()} }
	face := ui.NewSignal(ui.Untrack(readFace))
	flip := ui.NewAnimated(1, t.Motion.activityCountFlip())
	ui.Watch(readFace, func(next, previous countFace) {
		if previous.ongoing && !next.ongoing && previous.narrow && next.narrow && len(read().Counts) != 0 && !t.Motion.Reduced && !ctx.Preferences().ReduceMotion {
			flip.Jump(0)
			flip.Set(1)
		} else {
			flip.Jump(1)
		}
		face.Set(next)
	})
	iconsVisible := ui.NewMemo(func() bool {
		v := face.Get()
		return v.narrow && (v.ongoing || flip.Get() < .5)
	})
	var digits activityDigits
	getHeading := func() activityHeading {
		line := read()
		heading := activityHeading{title: line.Title, key: line.SummaryKey, counts: line.Counts,
			compact: len(line.Counts) != 0 && iconsVisible.Get()}
		if len(line.Counts) == 0 {
			if line.Title != "" {
				heading.spans = []ui.Span{{Text: line.Title}}
			}
			return heading
		}
		if digits.width == 0 {
			// 每个计数数位占同样的宽度，绘制时仍用原标题字体。
			for i := range digits.layouts {
				digit := ctx.ShapeText(strconv.Itoa(i), font, 0)
				digits.layouts[i] = digit
				digits.width = max(digits.width, digit.Width)
			}
		}
		if !heading.compact {
			for start := 0; start < len(line.Title); {
				isDigit := activityDigitByte(line.Title[start])
				end := start + 1
				for end < len(line.Title) && activityDigitByte(line.Title[end]) == isDigit {
					end++
				}
				span := ui.Span{Text: line.Title[start:end]}
				if isDigit {
					span.ObjectWidth = digits.width
				}
				heading.spans = append(heading.spans, span)
				start = end
			}
			return heading
		}
		index := 0
		for _, count := range line.Counts {
			if index > 0 {
				// 组间空白与图标都是行内占位，不改变文字基线。
				heading.spans = append(heading.spans, ui.Span{Text: "\uFFFC", ObjectWidth: t.Space(2)})
				index++
			}
			heading.icons = append(heading.icons, rollInlineIcon{index: index, image: count.Icon, size: size})
			heading.spans = append(heading.spans, ui.Span{Text: "\uFFFC", ObjectWidth: size + t.Space(1)})
			number := strconv.Itoa(count.Count)
			heading.spans = append(heading.spans, ui.Span{Text: "×"}, ui.Span{Text: number, ObjectWidth: digits.width})
			index += 2 + len(number)
		}
		return heading
	}
	// 3. 类别集合不变时匹配共有字素；集合变动时图标与数字一起替换。
	heading := rollText(t, font, 1, 0, getHeading,
		func(h activityHeading) bool { return len(h.spans) == 0 },
		func(a, b activityHeading) bool {
			return a.title == b.title && a.key == b.key && a.compact == b.compact && slices.Equal(a.counts, b.counts)
		}, nil,
		matchActivityHeading, func(h activityHeading, _ int) []ui.Span { return h.spans })
	heading.snapChange = func(a, b activityHeading) bool { return a.compact != b.compact }
	heading.paintStatic = func(h activityHeading) bool { return len(h.counts) != 0 }
	heading.inlineIcons = func(h activityHeading) []rollInlineIcon { return h.icons }
	heading.countDigits = &digits
	shown := heading.shown.Get
	ink := shimmerInk(t, func() bool { return read().Shimmer })
	letters := ui.NewMemoFunc(func() []string { return textGraphemes(shown().title) }, nil)
	getSpans := func() []ui.Span {
		h := shown()
		if heading.paintStatic(h) {
			return h.spans
		}
		letters := letters.Get()
		spans := make([]ui.Span, len(letters))
		for i, letter := range letters {
			spans[i] = ui.Span{Text: letter, Style: s.TextColor(ink(i, len(letters)))}
		}
		return spans
	}
	// 4. 保留旧片段的宽度，退场结束后才把剩余空间交还动作预览。
	titleWidth := func() s.Attr {
		if held := heading.heldWidth.Get(); held > 0 {
			return s.Width(max(held, heading.c.ShapeRichText(shown().spans, font, 0).Width))
		}
		return s.Width(s.Auto)
	}
	row := ui.Row().Style(s.Align(s.Baseline), s.Shrink(1), s.MinWidth(0), s.Dynamic(titleWidth)).Hidden(func() bool { return len(shown().spans) == 0 })
	row.Style(ui.LivePose(func() s.Transform {
		progress := flip.Get()
		if progress == 1 {
			return s.Transform{}
		}
		angle := progress * 180
		if progress >= .5 {
			angle -= 180
		}
		return s.Transform{RotateX: angle, Perspective: 320, Y: -angle / 90 * t.Space(1)}
	}), ui.LiveOpacity(func() float32 { return float32(math.Abs(float64(2*flip.Get() - 1))) }))
	heading.paintOn(row, ink)
	row.Children(func() {
		text := t.TextRole(ui.Spans(getSpans), TextUI).Style(font, singleLine, s.NoWrap(false), s.Shrink(1))
		heading.tracks[0].text = text
		text.AccessHidden(func() bool { return len(shown().icons) != 0 }).Style(ui.LiveOpacity(func() float32 {
			if heading.paintStatic(shown()) || heading.animating.Get() {
				return 0
			}
			return 1
		}))
		ui.Effect(func() {
			if heading.paintStatic(shown()) {
				// 自绘计数的颜色随扫光变化，不走文字节点的样式绑定。
				ink(0, 1)
				row.Repaint()
			}
		})
	})
}

// matchActivityHeading 匹配普通标题字素，或保留同一类别、同一数位的相同数字。
func matchActivityHeading(a, b activityHeading, before, after []string) []int {
	// 1. 类别变动时整组替换；纯文字仍按共同字素匹配。
	if a.key != b.key || !slices.EqualFunc(a.counts, b.counts, func(a, b ActivityCount) bool { return a.Icon == b.Icon }) ||
		!slices.EqualFunc(a.icons, b.icons, func(a, b rollInlineIcon) bool { return a.image == b.image }) {
		return nil
	}
	if len(b.icons) == 0 {
		if len(b.counts) != 0 {
			return matchActivityCountText(before, after)
		}
		matches, _ := matchMorphGlyphs(before, after)
		return matches
	}
	// 2. 保留图标和乘号，再从个位起匹配各自的数字。
	matches := make([]int, len(after))
	for i := range matches {
		matches[i] = -1
	}
	for i, icon := range b.icons {
		oldIndex := a.icons[i].index
		matches[icon.index], matches[icon.index+1] = oldIndex, oldIndex+1
		oldEnd, newEnd := len(before), len(after)
		if i+1 < len(b.icons) {
			oldEnd, newEnd = a.icons[i+1].index-1, b.icons[i+1].index-1
			matches[newEnd] = oldEnd
		}
		for oldDigit, newDigit := oldEnd-1, newEnd-1; oldDigit > oldIndex+1 && newDigit > icon.index+1; oldDigit, newDigit = oldDigit-1, newDigit-1 {
			if before[oldDigit] == after[newDigit] {
				matches[newDigit] = oldDigit
			}
		}
	}
	return matches
}

// activityDigitByte 判断是否为计数使用的 ASCII 数字。
func activityDigitByte(b byte) bool { return b >= '0' && b <= '9' }

// matchActivityCountText 保留文案的共有字素以及各组同位相同的数字。
func matchActivityCountText(before, after []string) []int {
	// 1. 文案单独匹配，数字不能与其他数位或类别配对。
	type digitRun struct{ start, end int }
	split := func(glyphs []string) (text []string, indexes []int, numbers []digitRun) {
		for i, g := range glyphs {
			if len(g) == 1 && activityDigitByte(g[0]) {
				if len(numbers) == 0 || numbers[len(numbers)-1].end != i {
					numbers = append(numbers, digitRun{start: i})
				}
				numbers[len(numbers)-1].end = i + 1
			} else {
				text = append(text, g)
				indexes = append(indexes, i)
			}
		}
		return
	}
	oldText, oldIndexes, oldNumbers := split(before)
	newText, newIndexes, newNumbers := split(after)
	match := make([]int, len(after))
	for i := range match {
		match[i] = -1
	}
	parts, _ := matchMorphGlyphs(oldText, newText)
	for i, old := range parts {
		if old >= 0 {
			match[newIndexes[i]] = oldIndexes[old]
		}
	}
	// 2. 各组从个位起匹配。
	if len(oldNumbers) == len(newNumbers) {
		for i, number := range newNumbers {
			old := oldNumbers[i]
			for a, b := old.end-1, number.end-1; a >= old.start && b >= number.start; a, b = a-1, b-1 {
				if before[a] == after[b] {
					match[b] = a
				}
			}
		}
	}
	return match
}

type activityPreview struct {
	key, summary string
	parts        []ActivityPart
}

// activityPartsAppend 区分源参数更换和尾部增量。
func activityPartsAppend(old, next []ActivityPart) bool {
	if len(old) > len(next) {
		return false
	}
	for i, part := range old {
		if part.Code != next[i].Code || (part.Text != next[i].Text && (i != len(old)-1 || !strings.HasPrefix(next[i].Text, part.Text))) {
			return false
		}
	}
	return true
}

// activityLinePreview 给动作和等宽参数各留一段可读宽度。
func activityLinePreview(t Theme, singleLine s.Attr, read func() activityPreview) ui.Element {
	ctx := ui.Current()
	textStyle := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize), s.FontWeight(400))
	trackSpans := func(p activityPreview, track int) []ui.Span {
		if track == 0 {
			if p.summary == "" {
				return nil
			}
			return []ui.Span{{Text: p.summary}}
		}
		return activitySummarySpans("", p.parts, t.Typography)
	}
	motion := rollText(t, textStyle, 2, t.Motion.activityPreviewHold(), read,
		func(p activityPreview) bool { return p.summary == "" && len(p.parts) == 0 },
		func(a, b activityPreview) bool {
			return a.key == b.key && a.summary == b.summary && slices.Equal(a.parts, b.parts)
		},
		func(a, b activityPreview) bool {
			if a.key != b.key {
				return false
			}
			if len(a.parts) == 0 {
				return strings.HasPrefix(b.summary, a.summary)
			}
			return a.summary == b.summary && activityPartsAppend(a.parts, b.parts)
		}, nil, trackSpans)
	shown := motion.shown.Get
	summary := func() string { return shown().summary }
	spans := ui.NewMemoFunc(func() []ui.Span { return trackSpans(shown(), 1) }, nil)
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
		return min(6*t.Typography.BodySize, ctx.ShapeText(activityPreviewPrefix(summary(), activityPreviewMeasureBytes), textStyle, 0).Width)
	})
	previewWidth := func() float32 {
		w, action := partWidth.Get(), actionWidth.Get()
		if w > 0 && action > 0 {
			w += t.Space(2)
		}
		return max(w+action, motion.heldWidth.Get())
	}
	preview := ui.Row().Style(s.Align(s.Baseline), s.Gap(t.Space(2)), s.Basis(0), s.Grow(1), s.MinWidth(previewWidth), s.MaxWidth(s.Percent(100)), s.Overflow(s.ClipX)).Hidden(func() bool { return summary() == "" && len(shown().parts) == 0 })
	motion.paintOn(preview, func(int, int) s.Color { return t.Colors.TextSecondary })
	return preview.Children(func() {
		motion.trackText(0, t.TextRole(ui.Text(summary), TextUI).Style(singleLine, s.Shrink(1)).Hidden(func() bool { return summary() == "" }))
		motion.trackText(1, t.TextRole(ui.Spans(spans.Get), TextUI).Style(singleLine, s.Basis(0), s.Grow(1), s.MinWidth(partWidth.Get)).Hidden(func() bool { return len(shown().parts) == 0 }))
	})
}

// ActivityProgress 提供实时进度、可见文字和数字列的最大宽度样本。
type ActivityProgress struct {
	Label, Text, Widest string
	Fraction            float32
}

// ActivityPathPreview 显示路径和紧随其后的状态，空间不足时先省略路径。
func ActivityPathPreview(path, status func() string, progress func() ActivityProgress) {
	t := GetTheme()
	ty := t.Typography
	height := ty.UILineHeight
	baseline := func(font string, size float32) float32 {
		layout := ui.ShapeText("H", s.Of(s.Font(font), s.FontSize(size), s.FontWeight(s.Weight(400)), s.FixedLineHeight(height)), 0)
		return layout.Lines[0].Baseline
	}
	shift := baseline(ty.Font, ty.BodySize) - baseline(ty.MonoFont, ty.CodeSize)
	ui.Row().Style(s.MinWidth(0), s.Shrink(1), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		t.TextRole(ui.Text(path), TextCode).Style(s.FixedLineHeight(height), s.Translate(0, shift), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(t.Colors.TextSecondary))
		ui.Show(func() bool { return progress().Widest != "" }, func() {
			tnum := s.FontFeatures("tnum")
			width := func() float32 {
				return ui.ShapeText(progress().Widest, s.Of(s.Font(ty.Font), s.FontSize(ty.BodySize), tnum), 0).Width
			}
			box := ui.Column().Style(s.Width(width), s.Height(height), s.NoShrink(true))
			box.Children(func() {
				t.TextRole(ui.Text(func() string { return progress().Text }), TextUI).Style(s.Width(s.Fill), s.TextAlign(s.End), s.SingleLine(true), s.TextColor(t.Colors.TextSecondary), tnum)
				InlineProgressBar(ui.Untrack(progress).Label, func() float32 { return progress().Fraction }).Style(s.Position(s.Absolute), s.Top(height), s.Left(0), s.Right(0))
			})
		}, func() {
			t.TextRole(ui.Text(status), TextUI).Style(s.NoShrink(true), s.SingleLine(true), s.TextColor(t.Colors.TextSecondary)).Hidden(func() bool { return status() == "" })
		})
	})
}

// activityStatusSlot 保留运行中的转圈节点，状态消失后再释放槽位。
func activityStatusSlot(t Theme, readStatus func() ActivityStatus, readLabel func() string, interactive bool, spinnerOffset float32) {
	statusLabel := func(status ActivityStatus) string {
		switch status {
		case ActivityRunning:
			return text("statusRunning")
		case ActivityFailed:
			return text("statusFailed")
		case ActivityInterrupted:
			return text("statusInterrupted")
		case ActivityBlocked:
			return text("statusBlocked")
		case ActivityStopped:
			return text("statusStopped")
		default:
			return ""
		}
	}
	status := ui.NewMemo(readStatus)
	// 只在槽位可见时更新图标；出场使用最后一帧的内容。
	shown := ui.NewSignal(ui.Untrack(status.Get))
	ui.Watch(status.Get, func(next, _ ActivityStatus) {
		if statusLabel(next) != "" {
			shown.Set(next)
		}
	})
	ui.Show(func() bool { return statusLabel(status.Get()) != "" }, func() {
		label := func() string {
			if label := readLabel(); shown.Get() != ActivityRunning && label != "" {
				return label
			}
			return statusLabel(shown.Get())
		}
		// 1. 触控行尾状态与操作按钮共用横向槽宽；标题内状态只占图标宽度。
		slot := t.RowIcons().Slot
		if t.Touch {
			action := t.IconButtonStyle(IconButtonRow)
			slot = action.Glyph
			if interactive {
				slot = action.Target
			}
		}
		// 2. 状态槽按行高居中，不参与工具标题的基线对齐。
		marker := ui.Row().Style(s.Width(slot), s.NoShrink(true), s.Align(s.Center), s.AlignSelf(s.Center), s.Justify(s.Center), s.Overflow(s.ClipX)).Role(ui.RoleImage).Label(label)
		if !t.Motion.Reduced && !ui.Untrack(ui.Current().Preferences).ReduceMotion {
			marker.Style(ComposerTransition(t))
		}
		marker.Children(func() {
			ui.DynamicOn(shown.Get, func(status ActivityStatus) { activityStatusIcon(status, spinnerOffset) })
		})
		if interactive {
			TooltipWith(marker.Focusable(), TooltipOpt{DynamicText: label})
		} else {
			marker.IgnoreInput(true)
		}
	})
}
