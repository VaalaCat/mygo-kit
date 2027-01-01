package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	trajectoryCompactBadgeWidth = 36
	trajectoryBadgeHeight       = 19
	trajectoryBadgeInset        = 5
	trajectoryBadgeColumnWidth  = 96
	trajectoryCompactGutter     = 36
	trajectoryWideGutter        = 80
	trajectoryNumbersWidth      = 48
	trajectoryDurationWidth     = 80
	trajectoryAxisHeight        = 80
	trajectoryAxisLabelWidth    = 56
	trajectoryAxisTipOffset     = 28
	trajectoryExcerptHeight     = 116
	trajectorySearchWidth       = 260
)

// TrajectoryEarlierWidth 是时间轴较早记录入口占用的内容宽度，不跟随缩放。
const TrajectoryEarlierWidth = 28

// IsTrajectoryCompact 是否应该隐藏轨迹列表的数据列？
func IsTrajectoryCompact(width float32) bool { return width < 620 }

// TrajectoryKind 指定轨迹标签、时间轴色块和用量色条的视觉类别。
type TrajectoryKind string

// TrajectoryColors 返回轨迹类型的前景和浅底色。
func (t Theme) TrajectoryColors(kind TrajectoryKind) (fg, bg s.Color) {
	switch kind {
	case "User", "Agent":
		if t.Dark {
			return s.RGB(122, 170, 255), s.RGB(52, 65, 91)
		}
		return s.RGB(65, 118, 230), s.RGB(228, 237, 253)
	case "Context":
		if t.Dark {
			return s.RGB(89, 201, 132), s.RGB(35, 60, 44)
		}
		return s.RGB(43, 136, 79), s.RGB(230, 250, 237)
	case "Assistant", "Reasoning":
		if t.Dark {
			return s.RGB(165, 132, 205), s.RGB(53, 47, 58)
		}
		return s.RGB(125, 94, 162), s.RGB(238, 233, 242)
	case "Tool":
		if t.Dark {
			return s.RGB(231, 155, 66), s.RGB(63, 47, 29)
		}
		return s.RGB(171, 94, 20), s.RGB(254, 245, 231)
	case "Error":
		return t.Colors.Danger, t.Colors.Danger.Alpha(.13)
	default:
		return t.Colors.TextSecondary, t.Colors.Hover
	}
}

func trajectoryIcon(kind TrajectoryKind) *ui.SVG {
	switch kind {
	case "User":
		return IconUser
	case "Assistant":
		return IconMessageSquare
	case "Agent":
		return IconBranch
	case "Context", "Compact":
		return IconFileText
	case "Hook":
		return IconWorkflow
	case "Reasoning":
		return IconBrain
	case "Tool":
		return IconWrench
	case "Error":
		return IconAlert
	case "Change":
		return IconGitCompare
	default:
		return IconActivity
	}
}

// TrajectoryRowHeight 不随对话行密度改变，供等高列表计算可见范围。
func (t Theme) TrajectoryRowHeight() float32 {
	if t.Touch {
		return 36
	}
	return 32
}

func trajectoryRadius(t Theme) float32 {
	return t.NestedRadius(t.ConcentricRadius(t.Space(1), t.Space(1)), t.Space(1))
}

// TrajectoryBadge 绘制轨迹类别的定宽窄标签或完整标签。
func TrajectoryBadge(kind TrajectoryKind, compact, failed bool) {
	t := GetTheme()
	fg, bg := t.TrajectoryColors(kind)
	if failed {
		fg, bg = t.TrajectoryColors("Error")
	}
	label := string(kind)
	badge := ui.Row().Style(s.MinWidth(0), s.NoShrink(true), s.Height(trajectoryBadgeHeight), s.Radius(trajectoryRadius(t)), s.Background(bg), s.Padding(0, trajectoryBadgeInset), s.Gap(t.Space(1)), s.Align(s.Center))
	if compact {
		label = label[:1]
		badge.Style(s.Width(trajectoryCompactBadgeWidth))
	}
	if kind == "" {
		return
	}
	badge.Children(func() {
		ui.Icon(trajectoryIcon(kind)).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.TextColor(fg))
		t.TextRole(ui.Text(label), TextCaption).Style(s.FontSize(10), s.FontWeight(s.Weight(650)), s.TextColor(fg), s.SingleLine(true))
	})
}

// TrajectoryToolbarOpt 由页面提供阅读操作、方块长度和折叠开关。
type TrajectoryToolbarOpt struct {
	Back, Search string
	SearchQuery  *ui.Signal[string]
	SearchCount  func() string
	MeasureLabel string
	Measure      func() string
	SetMeasure   func(string)
	Toggles      [3]string
	Checked      func(int) bool
	OnToggle     func(int)
	OnBack       func()
}

// TrajectoryToolbar 在窄面板里把搜索折叠到独占行的入口。
func TrajectoryToolbar(opt TrajectoryToolbarOpt) {
	t := GetTheme()
	surface := t.Colors.Conversation
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(t.TrajectoryRowHeight()), s.NoShrink(true), s.Padding(0, t.Space(1)), s.Align(s.Center), s.Gap(t.Space(1)), s.Background(surface))
	size := row.Size()
	searchOpen := ui.NewSignal(false)
	gap := t.Space(1)
	caption := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.CaptionSize))
	buttonWidth := func(label string, icon bool) float32 {
		w := ui.ShapeText(label, caption, 0).Width + 2*gap
		if icon {
			w += IconSizeSmall + gap
		}
		return float32(math.Ceil(float64(w)))
	}
	wideControls, compactControls := buttonWidth(opt.Back, true), t.IconButtonStyle(IconButtonNav).Target
	measureWidth := buttonWidth("Duration", true)
	wideControls, compactControls = wideControls+gap+measureWidth, compactControls+gap+measureWidth
	for _, label := range opt.Toggles {
		wideControls += gap + buttonWidth(label, true)
		compactControls += gap + buttonWidth(label, false)
	}
	// 输入框为放大镜、两边留白和清除按钮预留固定空间。
	body := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize))
	clearTarget := t.IconButtonStyle(IconButtonRow).Target
	searchMin := ui.ShapeText(opt.Search, body, 0).Width + t.ControlInset() + t.Metrics.IconRow + t.Space(2) + max(t.ControlInset(), (t.inputHeight()+clearTarget)/2) + gap
	row.Children(func() {
		wide := ui.NewMemo(func() bool { return !IsTrajectoryCompact(size.Get().Width) })
		inlineWidth := ui.NewMemo(func() float32 {
			controls := compactControls
			if wide.Get() {
				controls = wideControls
			}
			return min(trajectorySearchWidth, size.Get().Width-controls-4*gap)
		})
		inline := ui.NewMemo(func() bool { return inlineWidth.Get() >= searchMin })
		expanded := ui.NewMemo(func() bool { return !inline.Get() && searchOpen.Get() })
		ui.Show(func() bool { return !expanded.Get() }, func() {
			ui.DynamicOn(wide.Get, func(wide bool) {
				if wide {
					trajectoryToolbarButton(IconArrowLeft, opt.Back, func() bool { return false }, opt.OnBack)
				} else {
					IconButtonWith(IconArrowLeft, opt.Back, IconButtonOpt{Size: IconButtonNav}).OnClick(opt.OnBack)
				}
			})
			scroll := ui.NewScrollState()
			strip := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(t.TrajectoryRowHeight()), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(gap)).TrackScroll(scroll).Scrollbars(false)
			strip.OnScroll(func(ev ui.ScrollEvent) bool {
				if ev.DX != 0 || ev.DY == 0 {
					return false
				}
				next := max(0, min(scroll.MaxX(), scroll.X()+ev.DY))
				if next == scroll.X() {
					return false
				}
				scroll.ScrollTo(next, 0)
				return true
			})
			ui.Effect(func() { scroll.X(); scroll.MaxX(); strip.Repaint() })
			strip.DrawOver(func(p *ui.Painter, r ui.Rect) {
				fade := min(t.Space(5), r.W/2)
				for _, edge := range []struct{ x, hidden, angle float32 }{{r.X, scroll.X(), 90}, {r.X + r.W - fade, scroll.MaxX() - scroll.X(), 270}} {
					if fade > 0 && edge.hidden > 0 {
						p.FillGradient(ui.Rect{X: edge.x, Y: r.Y, W: fade, H: r.H}, ui.LinearGradient{From: surface.Alpha(min(1, edge.hidden/fade)), To: surface.Alpha(0), Angle: edge.angle}, 0)
					}
				}
			})
			strip.Children(func() {
				open := ui.NewSignal(false)
				trigger := ui.ButtonBase().Label(opt.MeasureLabel).Style(s.Width(measureWidth), s.NoShrink(true), s.Height(t.Space(6)), s.Padding(0, gap), s.Align(s.Center), s.Justify(s.Center), s.Gap(gap))
				styleSelectableRow(trigger, open.Get, 0, trajectoryRadius(t))
				trigger.Children(func() {
					t.TextRole(ui.Text(opt.Measure), TextCaption).Style(s.SingleLine(true))
					ui.Icon(IconChevronDown).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.NoShrink(true))
				})
				items := make([]MenuItem, 0, 3)
				for _, value := range []string{"Duration", "Token", "Equal"} {
					items = append(items, MenuItem{Title: value, State: func() MenuItemState { return MenuItemState{Checked: opt.Measure() == value} }, OnSelect: func() { opt.SetMeasure(value) }})
				}
				if t.Touch {
					trigger.Expanded(open.Get).OnClick(func() { open.Set(true) })
					MenuSheet(open, opt.MeasureLabel, items)
				} else {
					MenuButtonWith(trigger, open, items)
				}
				ui.DynamicOn(wide.Get, func(wide bool) {
					for i, label := range opt.Toggles {
						var icon *ui.SVG
						if wide {
							icon = IconPanelMinus
						}
						trajectoryToolbarButton(icon, label, func() bool { return opt.Checked(i) }, func() { opt.OnToggle(i) })
					}
				})
			})
		})
		ui.DynamicOn(func() [2]bool { return [2]bool{inline.Get(), expanded.Get()} }, func(state [2]bool) {
			if !state[0] && !state[1] {
				IconButtonWith(IconSearch, opt.Search, IconButtonOpt{Size: IconButtonToolbar}).OnClick(func() { searchOpen.Set(true) })
				return
			}
			searchBar := ui.Row().Style(s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(gap))
			if state[0] {
				searchBar.Style(s.Width(inlineWidth.Get))
			} else {
				searchBar.Style(s.Width(s.Fill))
			}
			searchBar.Children(func() {
				search := SearchField(opt.SearchQuery, SearchFieldOpt{Placeholder: opt.Search, FocusOnOpen: state[1] || searchOpen.Peek()})
				search.OnTextKey(func(key ui.TextKey) bool {
					if key.Key == ui.KeyEscape {
						opt.SearchQuery.Set("")
						searchOpen.Set(false)
						return true
					}
					return false
				})
				if opt.SearchCount != nil {
					count := ui.NewMemo(opt.SearchCount)
					ui.Show(func() bool {
						label := count.Get()
						if label == "" {
							return false
						}
						available := inlineWidth.Get()
						if state[1] {
							available = size.Get().Width - 3*gap - t.IconButtonStyle(IconButtonToolbar).Target
						}
						return available >= searchMin+gap+ui.ShapeText(label, caption, 0).Width
					}, func() {
						t.TextRole(ui.Text(count.Get), TextCaption).Style(s.NoShrink(true), s.SingleLine(true), s.TextColor(t.Colors.TextSecondary))
					})
				}
				if state[1] {
					IconButtonWith(IconX, text("close"), IconButtonOpt{Size: IconButtonToolbar}).OnClick(func() { opt.SearchQuery.Set(""); searchOpen.Set(false) })
				}
			})
		})
	})
}

func trajectoryToolbarButton(icon *ui.SVG, label string, checked func() bool, action func()) {
	t := GetTheme()
	button := ui.ButtonBase().Label(label).Checked(checked).Style(s.NoShrink(true), s.Padding(0, t.Space(1)), s.Height(t.Space(6)), s.Align(s.Center), s.Gap(t.Space(1)), s.Justify(s.Center)).OnClick(action)
	styleSelectableRow(button, checked, 0, trajectoryRadius(t))
	button.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall), s.NoShrink(true))
		}
		t.TextRole(ui.Text(label), TextCaption).Style(s.SingleLine(true), s.NoShrink(true))
	})
}

func trajectoryTokenCell(value func() string, width float32, ink func() s.Color) {
	t := GetTheme()
	t.TextRole(ui.Text(value), TextCaption).Style(s.Width(width), s.NoShrink(true), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(ink))
}

// TrajectoryColumns 对齐轨迹列表右侧的表头与各行读数。
func TrajectoryColumns(width func() float32, labels [4]string) {
	t := GetTheme()
	if t.Touch {
		return
	}
	ui.Row().Style(s.Height(t.Space(5)), s.NoShrink(true), s.Padding(0, t.Space(2)), s.Gap(t.Space(2)), s.Align(s.Center), s.Background(t.Colors.Canvas)).Children(func() {
		ui.Spacer()
		ink := func() s.Color { return t.Colors.TextTertiary }
		ui.Show(func() bool { return width() >= 760 }, func() {
			for i := range 3 {
				trajectoryTokenCell(func() string { return labels[i] }, trajectoryNumbersWidth, ink)
			}
		})
		trajectoryTokenCell(func() string { return labels[3] }, trajectoryDurationWidth, ink)
	})
	ContentDivider(DividerHorizontal)
}

func trajectoryDividerHeight(turnStart bool) float32 {
	if turnStart {
		return 2
	}
	return 1
}

// TrajectoryStepOpt 提供等高列表中的一条记录或折叠摘要。
type TrajectoryStepOpt struct {
	Kind                                    TrajectoryKind
	Leading                                 func() string
	Text                                    func() string
	FoldedText                              func() (counts, interrupted, failure string)
	ToolName, ToolResult                    func() string
	Tokens                                  func() [3]string
	Duration                                func() string
	Selected, TurnSelected, Dimmed, Running func() bool
	Loading                                 func() bool
	Failed, TurnStart, RequestStart         bool
	Query                                   func() string
	OnClick                                 func()
	OnHover                                 func(bool)
	Request                                 *TrajectoryRequestMark
}

// TrajectoryStep 统一行高、字列和列表内操作区，宽度以实际列表为准。
func TrajectoryStep(width func() float32, opt TrajectoryStepOpt) {
	t := GetTheme()
	row := ui.Row().Style(s.Width(s.Fill), s.Height(t.TrajectoryRowHeight()), s.NoShrink(true), s.MinWidth(0), s.Gap(0))
	row.Children(func() {
		selected := func() bool { return opt.Selected != nil && opt.Selected() }
		turnSelected := func() bool { return opt.TurnSelected != nil && opt.TurnSelected() }
		row.Style(s.Dynamic(func() s.Attr {
			if selected() {
				return s.Background(t.Colors.Accent.Alpha(.14))
			}
			return s.Background(s.Transparent)
		}))
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			c := t.Colors.Border
			h := trajectoryDividerHeight(opt.TurnStart)
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}, c, 0)
			if opt.Leading != nil {
				label := ui.ShapeText(opt.Leading(), s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.CaptionSize)), 0)
				x, top := r.X+t.Space(1)/2, r.Y
				y := top + h
				if opt.RequestStart {
					top += t.Space(2)
					y = top
					// 编号让出圆点，靠左的短竖边仍与分隔线相接。
					p.Fill(ui.Rect{X: x, Y: r.Y, W: t.Space(1), H: top - r.Y}, t.Colors.Hover, 0)
				}
				radius := trajectoryRadius(t)
				p.FillRadii(ui.Rect{X: x, Y: top, W: label.Width + t.Space(1), H: label.Height + y - top}, [4]float32{0, 0, radius, radius}, t.Colors.Hover)
				ink := t.Colors.TextSecondary
				if turnSelected() {
					ink = t.Colors.Accent
				}
				p.Text(label, x+t.Space(1)/2, y, ink)
			}
			if selected() || turnSelected() {
				c = t.Colors.Accent.Alpha(.35)
				w := float32(2)
				if selected() {
					c = t.Colors.Accent
					w = 3
				}
				if opt.Failed {
					c = t.Colors.Danger
				}
				p.Fill(ui.Rect{X: r.X, Y: r.Y + h, W: w, H: r.H - h}, c, 0)
			}
		})
		left := func() float32 {
			if opt.FoldedText != nil {
				return t.Space(5)
			}
			if IsTrajectoryCompact(width()) {
				return trajectoryCompactGutter
			}
			return trajectoryDurationWidth
		}
		ui.Box().Style(s.Width(left), s.NoShrink(true))
		item := ui.ButtonBase().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(2))).OnClick(opt.OnClick)
		if opt.FoldedText != nil {
			item.Style(s.Justify(s.Start))
		}
		if opt.Dimmed != nil {
			item.Style(ui.LiveOpacity(func() float32 {
				if !selected() && opt.Dimmed() {
					return .24
				}
				return 1
			}))
		}
		if opt.OnHover != nil && !t.Touch {
			item.OnHover(opt.OnHover)
		}
		item.Children(func() {
			if opt.Loading != nil {
				ui.Show(opt.Loading, func() { spinnerWithColor(IconSizeLarge, t.Colors.TextSecondary).AccessHidden(true) })
			}
			if opt.FoldedText != nil {
				ui.Icon(IconChevronRight).AccessHidden(true).Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
			}
			if opt.Kind != "" {
				ui.DynamicOn(func() bool { return IsTrajectoryCompact(width()) }, func(compact bool) {
					if compact {
						TrajectoryBadge(opt.Kind, true, opt.Failed)
						return
					}
					ui.Row().Style(s.Width(trajectoryBadgeColumnWidth), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center)).Children(func() { TrajectoryBadge(opt.Kind, false, opt.Failed) })
				})
			}
			if opt.FoldedText != nil {
				folded := ui.NewMemo(func() [3]string {
					counts, interrupted, failure := opt.FoldedText()
					return [3]string{counts, interrupted, failure}
				})
				t.TextRole(ui.Text(func() string { return folded.Get()[0] }), TextCaption).
					Style(s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(t.Colors.TextSecondary)).
					Hidden(func() bool { return folded.Get()[0] == "" })
				t.TextRole(ui.Spans(func() []ui.Span {
					v := folded.Get()
					interrupted, failure := v[1], v[2]
					if interrupted != "" && failure != "" {
						interrupted += "   "
					}
					return []ui.Span{{Text: interrupted}, {Text: failure, Style: s.TextColor(t.Colors.Danger)}}
				}), TextCaption).Style(s.NoShrink(true), s.SingleLine(true), s.NoWrap(true), s.TextColor(t.Colors.TextSecondary)).
					Hidden(func() bool { v := folded.Get(); return v[1] == "" && v[2] == "" })
				if opt.Running != nil {
					ui.Box().Style(s.Grow(1), s.MinWidth(0))
					trajectoryDurationCell(t, opt)
				}
				return
			}
			match := func(v string, head []ui.Span) []ui.Span {
				if opt.Query != nil {
					q := strings.TrimSpace(strings.ToLower(opt.Query()))
					if q != "" {
						at := strings.Index(strings.ToLower(v), q)
						if at >= 0 && at+len(q) <= len(v) {
							return append(head, ui.Span{Text: v[:at]}, ui.Span{Text: v[at : at+len(q)], Style: s.TextColor(t.Colors.Accent)}, ui.Span{Text: v[at+len(q):]})
						}
					}
				}
				return append(head, ui.Span{Text: v})
			}
			command := func() []ui.Span {
				if opt.ToolName == nil {
					return match(opt.Text(), nil)
				}
				return match(opt.Text(), []ui.Span{{Text: opt.ToolName() + " ", Style: s.Of(s.Font(t.Typography.MonoFont), s.TextColor(t.Colors.Text))}})
			}
			ink := t.Colors.Text
			if opt.Kind == "Reasoning" || opt.Kind == "Tool" {
				ink = t.Colors.TextSecondary
			}
			line := s.Of(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(ink))
			if opt.ToolResult == nil {
				t.TextRole(ui.Spans(command), TextUI).Style(line, s.Grow(1))
			} else {
				content := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(0), s.Align(s.Center))
				size := content.Size()
				content.Children(func() {
					result := ui.NewMemo(func() string {
						if IsTrajectoryCompact(width()) {
							return ""
						}
						if text := opt.ToolResult(); text != "" {
							return "→ " + text
						}
						return ""
					})
					ctx := ui.Current()
					font := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.BodySize))
					need := ui.NewMemo(func() float32 {
						if result.Get() == "" {
							return 0
						}
						return ctx.ShapeRichText(command(), font, 0).Width + ctx.ShapeText(result.Get(), font, 0).Width + t.Space(1)
					})
					t.TextRole(ui.Spans(command), TextUI).Style(line, s.MaxWidth(func() s.Length {
						w := size.Get().Width
						if need.Get() > w {
							return s.Px(.6 * w)
						}
						return s.Px(w)
					}))
					t.TextRole(ui.Spans(func() []ui.Span { return match(result.Get(), nil) }), TextUI).
						Style(line, s.Grow(1), s.PaddingStart(t.Space(1))).Hidden(func() bool { return result.Get() == "" })
				})
			}
			ui.Show(func() bool { return opt.Duration != nil && width() >= 760 }, func() {
				for i := range 3 {
					trajectoryTokenCell(func() string {
						if opt.Tokens == nil {
							return ""
						}
						return opt.Tokens()[i]
					}, trajectoryNumbersWidth, func() s.Color { return t.Colors.TextSecondary })
				}
			})
			if opt.Duration != nil || opt.Running != nil {
				trajectoryDurationCell(t, opt)
			}
		})
		if opt.Request != nil {
			trajectoryRequestMark(t, *opt.Request, opt.TurnStart)
		}
	})
}

// trajectoryDurationCell 在同一格内切换耗时和加载图标。
func trajectoryDurationCell(t Theme, opt TrajectoryStepOpt) {
	running := ui.NewMemo(func() bool { return opt.Running != nil && opt.Running() })
	ui.Row().Style(s.Width(trajectoryWideGutter), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
		ui.Show(running.Get, func() {
			spinnerWithColor(IconSizeLarge, t.Colors.TextSecondary).AccessHidden(true)
		}, func() {
			if opt.Duration == nil {
				return
			}
			trajectoryTokenCell(opt.Duration, trajectoryWideGutter, func() s.Color {
				if opt.Failed {
					return t.Colors.Danger
				}
				return t.Colors.TextSecondary
			})
		})
	})
}

// TrajectoryFollowMotion 平滑更新轴偏移；拖拽和贴尾可直接更新并停止缓动。
func TrajectoryFollowMotion(offset func() float64, move func(float64)) (to func(float64), stop func()) {
	window, theme := ui.Current(), GetTheme()
	var start, target float64
	var began time.Time
	loop := ui.OnFrame(func(f ui.Frame) bool {
		fraction := min(1, float64(f.Now.Sub(began))/float64(120*time.Millisecond))
		if fraction >= 1 || theme.Motion.Reduced || window.Preferences().ReduceMotion {
			move(target)
			return false
		}
		move(start + (target-start)*(1-math.Pow(1-fraction, 3)))
		return true
	})
	loop.Stop()
	return func(x float64) {
		if x == offset() || theme.Motion.Reduced || window.Preferences().ReduceMotion {
			loop.Stop()
			move(x)
			return
		}
		if loop.Running() && x == target {
			return
		}
		start, target, began = offset(), x, window.Now()
		loop.Start()
	}, loop.Stop
}

// TrajectoryAxisBlock 只包含当前视口附近色块缩放后的内容坐标。
type TrajectoryAxisBlock struct {
	X, Right, Split                   float64
	Lane, Track, Tracks               int
	Duration, StartedAt               int64
	Key                               string
	Kind                              TrajectoryKind
	Failed, Selected, Hovered, Dimmed bool
}

// TrajectoryAxisMark 指定轮次分界或该轮内的时间刻度。
type TrajectoryAxisMark struct {
	X, Right      float64
	Label         string
	Turn          bool
	OverviewScale float64
}

// TrajectoryOverviewLabels 从首轮开始按实际字宽选择全局视图的轮号。
func TrajectoryOverviewLabels(width float64) func(float64, func() string) string {
	t := GetTheme()
	font := s.Of(s.Font(t.Typography.Font), s.FontSize(t.Typography.CaptionSize))
	next := math.Inf(-1)
	return func(x float64, label func() string) string {
		if x < next {
			return ""
		}
		text := label()
		end := x + float64(ui.ShapeText(text, font, 0).Width)
		if end+float64(t.Space(1)) > width {
			return ""
		}
		next = end + float64(t.Space(2))
		return text
	}
}

// TrajectoryTimelineOpt 将时间计算与原生绘制、手势分开。
type TrajectoryTimelineOpt struct {
	Labels        [3]string
	Earlier       string
	HasEarlier    func() bool
	LoadEarlier   func()
	Resize        func(float64)
	Offset        func() float64
	Read          func(func(TrajectoryAxisBlock), func(TrajectoryAxisMark)) (float64, float64, bool)
	Pan           func(float64)
	Zoom          func(float64, float64)
	Pick          func(float64, int, string) bool
	Range         func(x, y float64, begin, done bool)
	ClearRange    func() bool
	OnInteraction func()
	Tip           func(float64, int, string) string
}

// trajectoryTrackBounds 把整行整数像素均分，余数只造成一个像素的高度差。
func trajectoryTrackBounds(track, tracks int, scale float64) (float64, float64) {
	tracks = max(1, tracks)
	gap := math.Round(scale)
	fill := math.Round(10*scale) - gap*float64(tracks-1)
	y := math.Round(fill * float64(track) / float64(tracks))
	end := math.Round(fill * float64(track+1) / float64(tracks))
	return y + gap*float64(track), end - y
}

func trajectoryToolAbove(a, b TrajectoryAxisBlock) bool {
	if a.Selected != b.Selected {
		return a.Selected
	}
	if a.Hovered != b.Hovered {
		return a.Hovered
	}
	if a.Duration != b.Duration {
		return a.Duration < b.Duration
	}
	return a.StartedAt >= b.StartedAt
}

func trajectoryToolAt(blocks []TrajectoryAxisBlock, x, y, scale float64) string {
	var best TrajectoryAxisBlock
	for _, block := range blocks {
		if x < block.X || x > block.Right {
			continue
		}
		track, distance := 0, math.Inf(1)
		for i := range max(1, block.Tracks) {
			top, height := trajectoryTrackBounds(i, block.Tracks, scale)
			d := math.Abs(y*scale - (top + height/2))
			if d < distance {
				track, distance = i, d
			}
		}
		if block.Track == track && (best.Key == "" || trajectoryToolAbove(block, best)) {
			best = block
		}
	}
	return best.Key
}

// TrajectoryTimeline 只画可见块；触控横向平移和捏合由此区域独占。
func TrajectoryTimeline(opt TrajectoryTimelineOpt) ui.Element {
	t, c := GetTheme(), ui.Current()
	axis := ui.Box().Role(ui.RoleGroup).Style(s.Width(s.Fill), s.Height(trajectoryAxisHeight), s.NoShrink(true), s.Background(t.Colors.Canvas)).DragAxis(s.Horizontal)
	var width float32
	offset := func() float64 {
		if opt.Offset == nil {
			return 0
		}
		return opt.Offset()
	}
	laneTop := func(lane int) float32 { return t.Space(3) + float32(lane)*t.Space(4) }
	modelCenter := laneTop(1) + 5
	earlierVisible := func() bool { return opt.HasEarlier != nil && opt.HasEarlier() && offset() < TrajectoryEarlierWidth }
	lead := float32(trajectoryAxisLabelWidth)
	ui.Watch(func() float32 { return axis.Size().Get().Width }, func(w, _ float32) { width = max(0, w-lead); opt.Resize(float64(width)); axis.Repaint() })
	var hover, press, drag, pointerHighlight, closePress bool
	var x, y, from float32
	var closeHit ui.Rect
	closeTarget := max(t.Space(6), t.Metrics.MinTargetSize)
	var canceled func()
	var tooltip string
	laneAt := func(y float32) int {
		for i := range 3 {
			top := laneTop(i)
			if y >= top-2 && y <= top+12 {
				return i
			}
		}
		return -1
	}
	var toolBlocks []TrajectoryAxisBlock
	var paintScale float64 = 1
	toolKey := func(x, y float32) string {
		return trajectoryToolAt(toolBlocks, offset()+float64(x-lead), float64(y-laneTop(2)), paintScale)
	}
	labelFont := ui.Font{Family: t.Typography.Font, Size: t.Typography.CaptionSize}
	capHeight := float64(labelFont.Metrics().CapHeight)
	font := s.Of(s.Font(labelFont.Family), s.FontSize(labelFont.Size))
	labels := [3]*ui.TextLayout{}
	for i, label := range opt.Labels {
		labels[i] = ui.ShapeText(label, font, 0)
	}
	axis.Draw(func(p *ui.Painter, r ui.Rect) {
		start := r.X + lead
		p.Line(r.X, r.Y, r.X+r.W, r.Y, 1, t.Colors.Border)
		p.Line(r.X, r.Y+r.H-1, r.X+r.W, r.Y+r.H-1, 1, t.Colors.Border)
		scale := float64(p.Scale())
		laneTopPixel := func(lane int) float64 { return math.Round(float64(r.Y+laneTop(lane)) * scale) }
		for lane, label := range labels {
			if len(label.Lines) != 0 {
				// 对齐大写字母的中线，而不是字体行高的中线。
				baseline := (laneTopPixel(lane) + math.Round(10*scale)/2 + capHeight*scale/2) / scale
				p.Text(label, start-t.Space(2)-label.Width, float32(baseline)-label.Lines[0].Baseline, t.Colors.TextSecondary)
			}
		}
		paintScale = scale
		pixel := float32(1 / scale)
		offset := offset()
		origin := math.Round(float64(start)*scale) - math.Round(offset*scale)
		xPixel := func(x float64) float64 { return origin + math.Round(x*scale) }
		dip := func(px float64) float32 { return float32(px / scale) }
		at := func(x float64) float32 { return dip(xPixel(x)) }
		lineWidth := dip(max(1, math.Round(scale)))
		selectionWidth := dip(max(1, math.Round(2*scale)))
		fillRing := func(span ui.Rect, gap, width float32, ink s.Color) {
			left, top := span.X-gap-width, span.Y-gap-width
			right, bottom := span.X+span.W+gap, span.Y+span.H+gap
			p.Fill(ui.Rect{X: left, Y: top, W: right - left + width, H: width}, ink, 0)
			p.Fill(ui.Rect{X: left, Y: bottom, W: right - left + width, H: width}, ink, 0)
			p.Fill(ui.Rect{X: left, Y: top + width, W: width, H: bottom - top - width}, ink, 0)
			p.Fill(ui.Rect{X: right, Y: top + width, W: width, H: bottom - top - width}, ink, 0)
		}
		closeHit = ui.Rect{}
		var closeBox ui.Rect
		p.Clip(ui.Rect{X: start, Y: r.Y, W: max(0, r.W-lead), H: r.H}, 0, func() {
			labelRight := float32(math.Inf(-1))
			var hovered, selected ui.Rect
			var hoveredColor, selectedColor s.Color
			var hoveredSplit, selectedSplit float32
			fillBlock := func(span ui.Rect, ink s.Color, split float32) {
				p.Fill(span, ink, 0)
				if split > 0 {
					span.W = split
					p.Fill(span, ink.Mix(t.Colors.Canvas, .4), 0)
				}
			}
			toolBlocks = toolBlocks[:0]
			paintBlock := func(block TrajectoryAxisBlock, pointerTool string, overlapping bool) {
				fg, _ := t.TrajectoryColors(block.Kind)
				if block.Failed {
					fg = t.Colors.Danger
				}
				if block.Dimmed && !block.Selected {
					fg = fg.Alpha(.22)
				}
				pixels := max(1, math.Round((block.Right-block.X)*scale))
				trackY, trackHeight := trajectoryTrackBounds(block.Track, block.Tracks, scale)
				span := ui.Rect{X: at(block.X), Y: dip(laneTopPixel(block.Lane) + trackY), W: dip(pixels), H: dip(trackHeight)}
				if overlapping {
					p.Fill(ui.Rect{X: span.X - lineWidth, Y: span.Y, W: span.W + 2*lineWidth, H: span.H}, t.Colors.Canvas, 0)
				}
				split := dip(min(pixels, math.Round((block.Split-block.X)*scale)))
				fillBlock(span, fg, split)
				pointer := offset + float64(x-lead)
				if block.Selected {
					selected, selectedColor, selectedSplit = span, fg, split
				} else if block.Hovered || pointerHighlight && hover && laneAt(y) == block.Lane &&
					(block.Lane == 2 && pointerTool != "" && pointerTool == block.Key || block.Lane != 2 && pointer >= block.X && pointer <= block.Right) {
					hovered, hoveredColor, hoveredSplit = span, fg, split
				}
			}
			a, b, active := opt.Read(func(block TrajectoryAxisBlock) {
				if block.Lane == 2 {
					toolBlocks = append(toolBlocks, block)
				} else {
					paintBlock(block, "", false)
				}
			}, func(mark TrajectoryAxisMark) {
				x := at(mark.X)
				if mark.Turn {
					stroke, ink := lineWidth, t.Colors.Border
					if mark.OverviewScale > 0 && mark.Label == "" {
						stroke = max(pixel, lineWidth*float32(mark.OverviewScale))
						ink = ink.Alpha(lineWidth * float32(mark.OverviewScale) / stroke)
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + t.Space(1), W: stroke, H: r.H - 2*t.Space(1)}, ink, 0)
					x += t.Space(1)
					if mark.OverviewScale == 0 {
						labelRight = float32(math.Inf(-1))
					}
				}
				if mark.Label == "" {
					return
				}
				if !mark.Turn && (x+t.Space(1) > r.X+r.W || x < labelRight+t.Space(2)) {
					return
				}
				label := ui.ShapeText(mark.Label, font, 0)
				if end := x + label.Width; mark.OverviewScale > 0 || end <= at(mark.Right)-t.Space(1)+pixel/2 {
					p.Text(label, x, r.Y+trajectoryAxisLabelWidth, t.Colors.TextSecondary)
					if mark.Turn {
						labelRight = end
					}
				}
			})
			var pointerTool string
			if pointerHighlight && hover && laneAt(y) == 2 {
				pointerTool = toolKey(x, y)
			}
			// 同条相交时，先画长的；等长按开始与记录顺序，后来的盖在上面。
			sort.SliceStable(toolBlocks, func(i, j int) bool {
				a, b := toolBlocks[i], toolBlocks[j]
				if a.Duration != b.Duration {
					return a.Duration > b.Duration
				}
				return a.StartedAt < b.StartedAt
			})
			for i, block := range toolBlocks {
				overlap := false
				if block.Tracks > 1 {
					for _, lower := range toolBlocks[:i] {
						if lower.Track == block.Track && lower.X < block.Right && lower.Right > block.X {
							overlap = true
							break
						}
					}
				}
				paintBlock(block, pointerTool, overlap)
			}

			if active {
				left, right := at(a), at(b)
				p.Fill(ui.Rect{X: left, Y: r.Y + 1, W: right - left, H: r.H - 2}, t.Colors.Accent.Alpha(.12), 0)
				edgeWidth := dip(max(1, math.Round(2*scale)))
				for _, x := range [2]float32{left, right} {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: edgeWidth, H: r.H}, t.Colors.Accent, 0)
				}
				if (!press || closePress) && right >= start && left <= r.X+r.W {
					g, gap := t.Space(5), t.Space(1)
					edge := r.X + r.W
					x := right + gap
					if x+closeTarget > edge {
						x = left - closeTarget - gap
					}
					if x < start || x+closeTarget > edge {
						x = start - closeTarget - gap
					}
					// 关闭按钮放在选区外；两侧都不够时放在轴标签列。
					closeHit = ui.Rect{X: x - r.X, W: closeTarget, H: closeTarget}
					closeBox = ui.Rect{X: x + (closeTarget-g)/2, Y: r.Y + gap, W: g, H: g}
				}
			}
			if hover && !press && x >= lead && (!earlierVisible() || float64(x-lead)+offset >= TrajectoryEarlierWidth) {
				p.Line(r.X+x, r.Y, r.X+x, r.Y+r.H, 2, t.Colors.Accent.Alpha(.55))
			}
			// 描边在所有方块和分隔线上方，选中又在悬停上方。
			if hovered.W > 0 {
				fillBlock(hovered, hoveredColor, hoveredSplit)
				fillRing(hovered, 0, lineWidth, t.Colors.Canvas)
				fillRing(hovered, lineWidth, lineWidth, t.Colors.Accent.Alpha(.75))
			}
			if selected.W > 0 {
				fillBlock(selected, selectedColor, selectedSplit)
				fillRing(selected, 0, lineWidth, t.Colors.Canvas)
				fillRing(selected, lineWidth, selectionWidth, t.Colors.Accent)
			}
		})
		if closeBox.W > 0 {
			bg := t.Colors.Accent
			if closeHit.Contains(ui.Point{X: x, Y: y}) {
				if press && closePress {
					bg = c.Theme().AccentPressed
				} else if hover && !press {
					bg = c.Theme().AccentHover
				}
			}
			p.Fill(closeBox, bg, trajectoryRadius(t))
			c, glyph := closeBox.Center(), IconSizeDefault
			p.Icon(IconX, ui.Rect{X: c.X - glyph/2, Y: c.Y - glyph/2, W: glyph, H: glyph}, t.Colors.AccentText)
		}
		if tooltip != "" && hover && !press {
			summary, facts, _ := strings.Cut(tooltip, "\n")
			heading := p.ShapeText(summary, s.Of(font, s.SingleLine(true), s.Ellipsis("…")), max(trajectoryWideGutter, r.W/2))
			pad := t.Space(2)
			w, h := heading.Width+2*pad, heading.Height+pad
			var details *ui.TextLayout
			if facts != "" {
				details = p.ShapeText(facts, font, 0)
				w, h = max(w, details.Width+2*pad), h+details.Height
			}
			tip := ui.Rect{X: r.X + max(lead, min(x, r.W-w)), Y: r.Y + min(trajectoryAxisTipOffset, r.H-h), W: w, H: h}
			p.Fill(tip, t.Colors.Raised, t.Metrics.RadiusMin)
			p.Border(tip, t.Colors.Border, 1, t.Metrics.RadiusMin)
			p.Text(heading, tip.X+pad, tip.Y+pad/2, t.Colors.Text)
			if details != nil {
				p.Text(details, tip.X+pad, tip.Y+pad/2+heading.Height, t.Colors.Text)
			}
		}
	})
	if opt.HasEarlier != nil {
		axis.Children(func() {
			ui.Show(earlierVisible, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(lead), s.Right(0), s.Top(0), s.Bottom(0), s.Overflow(s.Clip)).PassThrough(true).Children(func() {
					buttonOpt := IconButtonOpt{Size: IconButtonInline}
					height := float32(TrajectoryEarlierWidth)
					if t.Touch {
						height = max(height, t.Metrics.MinTargetSize)
						radius := t.IconButtonStyle(IconButtonInline).Radius
						buttonOpt.nestedFace, buttonOpt.nestedRadius = func() bool { return true }, &radius
					}
					IconButtonWith(IconEllipsis, opt.Earlier, buttonOpt).Style(
						s.Position(s.Absolute), s.Left(func() float32 { return -float32(offset()) }),
						s.Top(modelCenter-height/2), s.Width(TrajectoryEarlierWidth), s.Height(height),
					).OnClick(opt.LoadEarlier)
				})
			})
		})
	}
	const (
		scrollIdle = iota
		scrollZoom
		scrollPanX
		scrollPanY
		scrollIgnored
	)
	var direction int
	var lastScroll time.Time
	axis.OnScroll(func(e ui.ScrollEvent) bool {
		modified := e.Mods&(ui.Ctrl|ui.Super) != 0
		gesture := e.Precise || e.Momentum
		now := c.Now()
		switch e.Phase {
		case ui.ScrollCanceled:
			direction = scrollIdle
			return true
		case ui.ScrollBegan:
			direction = scrollIdle
			if modified {
				direction = scrollZoom
			}
		case ui.ScrollNoPhase:
			if !e.Momentum && now.Sub(lastScroll) > 150*time.Millisecond {
				direction = scrollIdle
			}
		}
		if gesture {
			lastScroll = now
			if e.Phase == ui.ScrollEnded {
				lastScroll = time.Time{}
			}
			if direction == scrollZoom && !modified {
				direction = scrollIgnored
			}
		}
		if e.Phase == ui.ScrollEnded || e.DX == 0 && e.DY == 0 {
			return true
		}
		mode := direction
		if !gesture || mode == scrollIdle {
			switch {
			case modified:
				mode = scrollZoom
			case math.Abs(float64(e.DX)) > math.Abs(float64(e.DY)):
				mode = scrollPanX
			default:
				mode = scrollPanY
			}
		}
		if gesture {
			direction = mode
		} else {
			direction = scrollIdle
		}
		if mode == scrollIgnored {
			return true
		}
		delta := e.DY
		if mode == scrollPanX {
			delta = e.DX
		}
		if delta == 0 {
			return true
		}
		if pointerHighlight {
			pointerHighlight = false
			axis.Repaint()
		}
		if mode == scrollZoom {
			factor := math.Exp(-float64(delta) * .005)
			if !gesture {
				factor = 1.12
				if delta > 0 {
					factor = 1 / factor
				}
			}
			opt.Zoom(float64(max(0, e.X-lead)), factor)
		} else {
			opt.Pan(float64(delta))
		}
		return true
	})
	axis.OnPinch(func(e ui.Pinch) {
		press, drag = false, false
		if pointerHighlight {
			pointerHighlight = false
			axis.Repaint()
		}
		opt.Zoom(float64(max(0, e.X-lead)), float64(e.Scale))
	})
	edge := ui.OnFrame(func(f ui.Frame) bool {
		if !press || !drag || t.Touch {
			return false
		}
		left, right := lead+t.Space(4), lead+width-t.Space(4)
		dx := x - max(left, min(right, x))
		if dx != 0 {
			opt.Pan(float64(dx) * f.Delta.Seconds() * 18)
			opt.Range(0, float64(x-lead), false, false)
		}
		return true
	})
	axis.OnPointer(func(e ui.PointerEvent) {
		prev := x
		x, y = e.X, e.Y
		switch e.Kind {
		case ui.PointerPress:
			if e.Button != 0 {
				return
			}
			if opt.OnInteraction != nil {
				opt.OnInteraction()
			}
			press, drag = true, false
			closePress = closeHit.Contains(ui.Point{X: e.X, Y: e.Y})
			from = e.X
			tooltip = ""
			axis.Repaint()
		case ui.PointerMove:
			if !press {
				return
			}
			if closePress {
				axis.Repaint()
				return
			}
			begin := !drag && math.Abs(float64(e.X-from)) > 3
			if begin {
				drag = true
				if !t.Touch {
					edge.Start()
				}
			}
			if drag {
				if t.Touch || e.Pointer == ui.PointerTouch {
					opt.Pan(float64(prev - e.X))
				} else {
					opt.Range(float64(from-lead), float64(e.X-lead), begin, false)
				}
			}
		case ui.PointerRelease:
			if press {
				if !drag {
					if closePress {
						if closeHit.Contains(ui.Point{X: e.X, Y: e.Y}) {
							opt.ClearRange()
						}
					} else {
						axisX := float64(e.X - lead)
						lane := laneAt(e.Y)
						var key string
						if lane == 2 {
							key = toolKey(e.X, e.Y)
						}
						if !opt.Pick(axisX, lane, key) {
							target := t.Metrics.MinTargetSize
							// 触控目标右侧超出留白的部分只响应空白，不覆盖色块。
							if e.Pointer == ui.PointerTouch && earlierVisible() && axisX >= 0 &&
								axisX+offset() >= TrajectoryEarlierWidth && axisX+offset() < float64(target) &&
								math.Abs(float64(e.Y-modelCenter)) < float64(target/2) {
								opt.LoadEarlier()
							} else if opt.ClearRange != nil {
								opt.ClearRange()
							}
						}
					}
				} else if !t.Touch && e.Pointer != ui.PointerTouch {
					opt.Range(float64(from-lead), float64(e.X-lead), false, true)
				}
			}
			press, drag = false, false
			edge.Stop()
			axis.Repaint()
		case ui.PointerCancel:
			press, drag = false, false
			edge.Stop()
			axis.Repaint()
		}
	})
	if !t.Touch {
		axis.OnHover(func(in bool) {
			hover = in
			if !in {
				tooltip = ""
				if canceled != nil {
					canceled()
					canceled = nil
				}
				axis.Repaint()
			}
		}).OnPointerMove(func(px, py float32) {
			if press {
				return
			}
			x, y = px, py
			pointerHighlight = true
			tooltip = ""
			if canceled != nil {
				canceled()
			}
			canceled = c.After(500*time.Millisecond, func() {
				if hover && !press {
					lane := laneAt(y)
					var key string
					if lane == 2 {
						key = toolKey(x, y)
					}
					tooltip = opt.Tip(float64(x-lead), lane, key)
					axis.Repaint()
				}
			})
			axis.Repaint()
		})
	}
	ui.OnCleanup(func() {
		if canceled != nil {
			canceled()
		}
	})
	return axis
}

// TrajectoryRequestMark 是画在列表分隔线中央、可独立操作的请求入口。
type TrajectoryRequestMark struct {
	Label    string
	Failed   bool
	Selected func() bool
	Select   func()
}

// trajectoryRequestMark 随所属行滚动和回弹，热区跨过分隔线。
func trajectoryRequestMark(t Theme, mark TrajectoryRequestMark, turnStart bool) {
	target := t.Space(6)
	btn := ui.ButtonBase().Label(mark.Label).Style(s.Position(s.Absolute), s.Left(t.Space(1)), s.Top((trajectoryDividerHeight(turnStart)-target)/2), s.Width(target), s.Height(target)).OnClick(mark.Select)
	if mark.Selected != nil {
		ui.Watch(mark.Selected, func(_, _ bool) { btn.Repaint() })
	}
	btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
		selected := mark.Selected != nil && mark.Selected()
		ink := t.Colors.TextTertiary.Mix(t.Colors.Canvas, .42)
		if mark.Failed {
			ink = t.Colors.Danger
		} else if selected || p.Hovered() {
			ink = t.Colors.Accent
		}
		dot := r.Center()
		scale := float64(p.Scale())
		half := float64(trajectoryDividerHeight(turnStart)) / 2
		// 使用同一条分隔线的两个已取整边缘；奇数像素宽时中心落在半像素。
		center := (math.Floor((float64(dot.Y)-half)*scale+.501) + math.Floor((float64(dot.Y)+half)*scale+.501)) / 2
		paint := func(size float32, color s.Color) {
			span := float32((center - math.Floor(center-float64(size)*scale/2+.5)) * 2 / scale)
			p.Fill(ui.Rect{X: dot.X - size/2, Y: float32(center/scale) - span/2, W: size, H: span}, color, size/2)
		}
		if selected {
			paint(11, ink.Alpha(.35))
		}
		paint(9, t.Colors.Canvas)
		paint(5, ink)
	})
	if !t.Touch {
		Tooltip(btn, mark.Label)
	}
}

// TrajectoryDetailsLayout 在宽栏并排放详情，窄桌面在轨迹列表上覆盖。
func TrajectoryDetailsLayout(open func() bool, width *ui.Signal[float32], inset func() float32, list, details func(), onResizeDone func(float32)) {
	t := GetTheme()
	root := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0))
	size := root.Size()
	wide := ui.NewMemo(func() bool { return size.Get().Width >= 760 })
	fill := func() s.Attr {
		return s.PaddingBottom(func() float32 {
			if inset != nil {
				return inset()
			}
			return 0
		})
	}
	root.Children(func() {
		SplitRight(width, 320, 720, func() bool { return open() && wide.Get() }, list, func() {
			ui.Show(func() bool { return open() && wide.Get() }, func() {
				ui.Column().Style(s.Height(s.Fill), s.Width(s.Fill), s.Gap(0), s.Background(t.Colors.Canvas), fill()).Children(details)
			})
		}, onResizeDone)
		if !t.Touch {
			ui.Show(func() bool { return open() && !wide.Get() }, func() {
				ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Gap(0), s.Background(t.Colors.Canvas), fill()).Children(details)
			})
		}
	})
}

// TrajectoryDetailsDrawer 在窄触控窗挂载详情抽屉，切换阅读模式不打断退场。
func TrajectoryDetailsDrawer(open *ui.Signal[bool], width func() float32, title string, content func()) {
	t := GetTheme()
	if !t.Touch {
		return
	}
	small := ui.NewSignal(false)
	ui.Watch(func() bool { return open.Get() && width() > 0 && width() < 760 }, func(shown, _ bool) { small.Set(shown) })
	ui.Watch(small.Get, func(shown, old bool) {
		if !shown && old && width() < 760 {
			open.Set(false)
		}
	})
	c := ui.Current()
	bottomSheetPanel(small, bottomSheetOpt{label: title, background: t.Colors.Raised, detents: func() []float32 {
		h := c.Size().Get().Height
		if h <= 0 {
			return []float32{.6, .9}
		}
		top := 1 - (c.SafeArea().Get().Top+getTitleBarHeight())/h
		return []float32{min(.6, top), top}
	}}, func() {
		// 抽屉正文中的渐隐和嵌入阅读区沿用当前表面。
		t.Colors.Canvas = t.Colors.Raised
		nativeTheme := *ui.Untrack(c.Theme)
		ui.Themed(&nativeTheme).Style(s.Background(s.Transparent), s.Grow(1), s.MinHeight(0)).Children(func() {
			localThemes[&nativeTheme] = &t
			ui.OnCleanup(func() { delete(localThemes, &nativeTheme) })
			content()
		})
	})
}

// TrajectoryDetailSection 标题与详情字段使用同一列起点。
func TrajectoryDetailSection(title string) {
	t := GetTheme()
	t.TextRole(ui.Text(title), TextUI).Style(s.NoShrink(true), s.FontWeight(s.Weight(550)))
}

// TrajectoryDetailHeading 显示条目身份、定位和关闭操作。
func TrajectoryDetailHeading(kind TrajectoryKind, title, meta, jump, close string, onJump, onClose func()) {
	t := GetTheme()
	role, inset := TextUI, t.Metrics.SheetInset
	if t.Touch {
		role = TextNavTitle
	}
	// 关闭图标的笔画到面板边缘和左侧标题共用一条内距。
	button := t.IconButtonStyle(IconButtonToolbar)
	closeInset := inset - (button.Target-button.Glyph)/2 - button.Glyph*5.25/24
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(t.Metrics.FrameHeaderHeight), s.Align(s.Center), s.Padding(0, closeInset, 0, inset), s.Gap(t.Space(2))).Children(func() {
		if kind != "" {
			TrajectoryBadge(kind, false, false)
		}
		if title != "" {
			t.TextRole(ui.Text(title), role).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
		}
		ui.Spacer()
		if meta != "" {
			t.TextRole(ui.Text(meta), TextCaption).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(t.Colors.TextSecondary))
		}
		IconButtonWith(IconCrosshair, jump, IconButtonOpt{Size: IconButtonToolbar, Tooltip: jump}).OnClick(onJump)
		IconButtonWith(IconX, close, IconButtonOpt{Size: IconButtonToolbar, Tooltip: close}).OnClick(onClose)
	})
}

// TrajectoryDetailTabs 将页签底框对齐详情正文。
func TrajectoryDetailTabs(choice *ui.Signal[int], labels []string) ui.Element {
	t := GetTheme()
	return Segmented(choice, labels).Style(s.Margin(t.Space(1), t.Metrics.SheetInset), s.NoShrink(true))
}

// TrajectoryDetailScroll 在固定标题下放置正文的滚动视口。
func TrajectoryDetailScroll(content func()) {
	t := GetTheme()
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(t.Space(2), t.Metrics.SheetInset), s.Gap(t.Space(2))).Children(content)
	})
}

// TrajectoryFlash highlights the resolved conversation row without affecting its layout.
func TrajectoryFlash(row ui.Element, active func() bool) {
	t := GetTheme()
	fade := ui.NewAnimated(0, t.Motion.micro())
	ui.Watch(active, func(on, _ bool) {
		if on {
			fade.Jump(1)
			fade.Animate(0, ui.Animation{Duration: 8 * t.Motion.Fade, Ease: ui.EaseOut})
		}
	})
	ui.Effect(func() { fade.Get(); row.Repaint() })
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if n := fade.Peek(); n > 0 {
			p.Fill(r, t.Colors.Accent.Alpha(.32*n), t.Metrics.RadiusMin)
		}
	})
}

// TrajectoryDetailExcerpt shows the beginning of a detail page and links to it.
func TrajectoryDetailExcerpt(label string, value func() string, code bool, onClick func()) {
	t := GetTheme()
	ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
		ui.ButtonBase().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center), s.MinHeight(t.Metrics.ControlHeight)).OnClick(onClick).Children(func() {
			TrajectoryDetailSection(label)
			ui.Icon(IconChevronRight).Style(s.Width(IconSizeSmall), s.Height(IconSizeSmall))
		})
		pane := ui.Column().Style(s.MaxHeight(trajectoryExcerptHeight), s.Overflow(s.Clip), s.Gap(0))
		pane.Children(func() {
			role := TextUI
			if code {
				role = TextCode
			}
			t.TextRole(ui.Text(func() string {
				// 概述只展示开头的几行；长段落也只交给排版器一屏前缀。
				text := value()
				lines := 8
				for i := range text {
					if i >= 1024 || lines == 0 {
						return text[:i]
					}
					if text[i] == '\n' {
						lines--
					}
				}
				return text
			}), role).Style(s.TabSize(4), s.MinWidth(0))
		})
		pane.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.H >= trajectoryExcerptHeight {
				h := t.Space(6)
				p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ui.LinearGradient{From: t.Colors.Canvas.Alpha(0), To: t.Colors.Canvas, Angle: 180}, 0)
			}
		})
	})
}

// TrajectoryDetailAction places a jump link on the existing panel grid.
func TrajectoryDetailAction(label string, activate func()) {
	t := GetTheme()
	ui.Row().Style(s.Padding(t.Space(1), t.Metrics.NavInset), s.Justify(s.End), s.NoShrink(true)).Children(func() { ToolButton(IconActivity, label, false).OnClick(activate) })
}
