package kit

import (
	"github.com/egoist/mygo/ui"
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

// ActivityCardOpt 指定条目标题行的图标、标题、摘要和状态。
type ActivityCardOpt struct {
	Icon        *ui.SVG // 类型图标，可展开的条目在悬停、聚焦和展开时换成箭头
	Title       string
	Summary     string         // 参数摘要，单行截断，不加悬停提示
	Parts       []ActivityPart // 按序接在 Summary 后面，段间以空格分开。
	Status      ActivityStatus
	StatusLabel string // 非空时给状态图标设置说明与悬停提示
	Group       bool   // 过程组用紧凑的成员缩进，摘要后绘制异常图标
	Tone        ActivityTone
	Shimmer     bool // 标题闪烁，用于思考、压缩、运行中
	// Extra 是紧跟标题的自定义交互内容，例如 Session 链接；它在展开按钮之外，设置后不再显示 Summary。
	Extra func()
}

// ActivityCard 显示一行 28 高的条目标题行，detail 非空时可展开；展开状态由调用方持有。
//
//	[图标/箭头 16] 标题  状态  摘要 ········ [操作]
//
// actions 是独立于展开按钮的右侧图标按钮，只在悬停或键盘聚焦本行时可见；
// detail 内容与标题文字左对齐，左侧竖线对齐图标中线，块之间间隔 12。
func ActivityCard(c *ui.Context, open *bool, opt ActivityCardOpt, actions func(), detail func()) ui.Element {
	t := GetTheme(c)
	// 1. 外层纵向容纳标题行和详情，二者共用展开动画。
	root := ui.Column(c).Gap(0).Shrink(0)
	root.Children(func() {
		height := t.Metrics.ControlHeight
		if opt.Group {
			height = t.Space(8)
		}
		row := ui.Row(c).Height(height).Shrink(0).Gap(t.Space(1)).AlignItems(ui.Center)
		var lead ui.Element
		row.Children(func() {
			// 2. 左半是展开按钮；没有详情时是不可交互的普通行，没有箭头。
			expandable := detail != nil
			if expandable {
				lead = ui.CollapsibleBase(c, open).Trigger
			} else {
				lead = ui.Row(c)
			}
			label := opt.Title
			if opt.Extra == nil {
				if opt.Summary != "" {
					label += " " + opt.Summary
				}
				for _, part := range opt.Parts {
					label += " " + part.Text
				}
			}
			lead.Height(height)
			if opt.Extra == nil {
				lead.Grow(1).Shrink(1).MinWidth(0)
			}
			styleListRowLead(lead, t).Label(label)
			if expandable {
				StyleControlFocus(c, lead)
			}
			active := expandable && (lead.Hovered() || lead.FocusVisible() || *open)
			lead.Children(func() {
				icon := opt.Icon
				if active {
					icon = IconChevronRight
					if *open {
						icon = IconChevronDown
					}
				}
				activityLead(c, t, opt, func(fg ui.Color) {
					if icon != nil {
						iconSlot(c, icon, fg)
					}
				})
			})
			if opt.Extra != nil {
				ui.Row(c).Shrink(1).MinWidth(0).AlignItems(ui.Center).Margin(0, 0, 0, t.Space(1)).Children(opt.Extra)
				ui.Spacer(c)
			}
			// 3. 操作是兄弟节点，占位不变，仅在悬停或聚焦本行时显示。
			if actions != nil {
				wrap := ui.Row(c).Shrink(0).Gap(t.Space(1)).AlignItems(ui.Center)
				if !row.Hovered() && !row.FocusWithin() {
					wrap.Opacity(0)
				}
				wrap.Children(IconButtonGroup(c, IconButtonRegular, actions))
			}
		})
		// 4. 详情缩进到标题文字起点，左侧竖线落在 16 宽图标位的中线。
		if detail != nil {
			gap, indent := t.Space(3), t.Space(4)-1
			if opt.Group {
				gap, indent = t.Space(2), t.Space(2)-1
			}
			disclosureBody(c, lead, open, [4]float32{gap, 0, gap, t.Space(2)}, func() {
				ui.Row(c).Gap(0).Children(func() {
					ContentDivider(c, DividerVertical)
					t.TextRole(ui.Column(c).Grow(1).MinWidth(0).Gap(gap).PaddingStart(indent), TextUI).Children(detail)
				})
			})
		}
	})
	return root
}

// ActivityRunningRow 绘制与活动标题共用图标列和文字列的只读运行状态行。
func ActivityRunningRow(c *ui.Context, label string) ui.Element {
	t := GetTheme(c)
	return styleListRowLead(ui.Row(c).Role(ui.RoleStatus).Unselectable().Height(t.Metrics.ControlHeight), t).Children(func() {
		activityLead(c, t, ActivityCardOpt{Title: label}, func(ui.Color) { ListRowIconSlot(c).Children(func() { Spinner(c, IconSizeDefault) }) })
	})
}

// activityLead 绘制展开按钮内的图标位、标题、状态和摘要。
func activityLead(c *ui.Context, t Theme, opt ActivityCardOpt, drawIcon func(ui.Color)) {
	// 1. 标题色：语义色优先，其余次要色，悬停、聚焦、展开时变正文色。
	fg := t.Colors.Muted
	switch {
	case opt.Tone == ActivityWarning:
		fg = t.Colors.Warning
	case opt.Tone == ActivityDanger:
		fg = t.Colors.Danger
	}
	// 2. 业务图标、展开箭头和运行进度都使用同一图标列，随后绘制标题。
	drawIcon(fg)
	titleAndSummary := func() {
		if opt.Shimmer {
			Shimmer(c, opt.Title)
		} else {
			t.TextRole(ui.Text(c, opt.Title).SingleLine().Shrink(0), TextUI).TextColor(fg)
		}
		if !opt.Group {
			StatusIcon(c, opt.Status)
		}
		if opt.Extra == nil && (opt.Summary != "" || len(opt.Parts) > 0) {
			var spans []ui.Span
			if opt.Summary != "" {
				spans = append(spans, ui.Span{Text: opt.Summary})
			}
			for _, part := range opt.Parts {
				span := ui.Span{Text: part.Text}
				if len(spans) > 0 {
					span.Text = " " + span.Text
				}
				if part.Code {
					span.Font = t.Typography.MonoFont
					span.Size = t.Typography.CodeSize
				}
				spans = append(spans, span)
			}
			t.TextRole(ui.RichText(c, spans...).SingleLine().Shrink(1).MinWidth(0).Ellipsis("…"), TextUI).TextColor(t.Colors.Muted)
		}
	}
	if !opt.Group {
		titleAndSummary()
		return
	}
	// 3. 组标题与动作共用可截断区域，右侧异常标记始终可见。
	ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).MinWidth(0).Shrink(1).Clip().Children(titleAndSummary)
	if opt.StatusLabel != "" {
		status := ui.Row(c).Shrink(0).Focusable().Label(opt.StatusLabel)
		status.Children(func() { StatusIcon(c, opt.Status) })
		Tooltip(c, status, opt.StatusLabel)
	}
}

// StatusIcon 绘制活动状态图标；成功不显示任何内容。
func StatusIcon(c *ui.Context, status ActivityStatus) {
	t := GetTheme(c)
	switch status {
	case ActivityRunning:
		ui.Row(c).Size(IconSizeLarge, IconSizeLarge).Shrink(0).Center().Label(text(c, "statusRunning")).Children(func() { Spinner(c, IconSizeLarge) })
	case ActivityFailed:
		iconSlot(c, IconAlert, t.Colors.Danger).Label(text(c, "statusFailed"))
	case ActivityInterrupted:
		iconSlot(c, IconCirclePause, t.Colors.Warning).Label(text(c, "statusInterrupted"))
	case ActivityBlocked:
		iconSlot(c, IconBan, t.Colors.Warning).Label(text(c, "statusBlocked"))
	case ActivityStopped:
		iconSlot(c, IconCircleStop, t.Colors.Warning).Label(text(c, "statusStopped"))
	}
}
