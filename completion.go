package kit

import (
	"slices"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// completionMaxRows 是补全浮层同时显示的最多行数，超出后滚动。
const completionMaxRows = 8

// CompletionItem 是补全浮层的一行候选。
type CompletionItem struct {
	Icon  *ui.SVG
	Title string
	// Description 显示在标题右侧，次要色，放不下时截断。
	Description string
}

// CompletionOpt 是补全浮层的数据和状态。
type CompletionOpt struct {
	// Open 为真时才显示浮层；调用方按输入内容决定，例如光标所在的词以 / 开头。
	Open  bool
	Items []CompletionItem
	// Loading 在候选后面（没有候选时单独）显示加载行。
	Loading bool
	// Error 非空时显示可换行的错误。
	Error string
	// Empty 是没有候选、没有加载也没有错误时的提示；为空用库内置的「没有匹配项」。
	Empty string
}

// CompletionInput 是补全层需要的原生输入接口，单行与多行输入均可传入。
type CompletionInput interface {
	OnKey(fn func(ui.KeyEvent) bool) ui.Element
	Composing() bool
}

// CompletionMenu 在锚点上方显示候选，输入框保持焦点。选中时报告序号，Esc 关闭到 Open 变回 false。
func CompletionMenu(anchor ui.Element, input CompletionInput, options func() CompletionOpt, onSelect func(int)) {
	// 补全随输入瞬切，不保留旧候选。
	// 1. 仅在候选或状态行变化时更新浮层，关闭后重置高亮和取消状态。
	t := GetTheme()
	opt := ui.NewMemoFunc(options, func(a, b CompletionOpt) bool {
		return a.Open == b.Open && a.Loading == b.Loading && a.Error == b.Error && a.Empty == b.Empty && slices.Equal(a.Items, b.Items)
	})
	dismissed := ui.NewSignal(false)
	highlighted := ui.NewSignal(0)
	var rows []ui.Element
	ui.WatchFunc(opt.Get, func(next, prev CompletionOpt) {
		if !next.Open {
			dismissed.Set(false)
		}
		if !next.Open || !slices.EqualFunc(next.Items, prev.Items, func(a, b CompletionItem) bool { return a.Title == b.Title }) {
			highlighted.Set(0)
		}
	}, nil)
	choose := func(i int) {
		dismissed.Set(true)
		if onSelect != nil {
			onSelect(i)
		}
	}
	// 2. 组字和没有候选时让编辑器处理按键；方向键循环移动并滚到对应行。
	field := input.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || input.Composing() || !opt.Peek().Open || dismissed.Peek() {
			return false
		}
		if ev.Key == ui.KeyEscape {
			dismissed.Set(true)
			return true
		}
		count := len(rows)
		if count == 0 {
			return false
		}
		index := highlighted.Peek()
		switch ev.Key {
		case ui.KeyDown:
			index = (index + 1) % count
		case ui.KeyUp:
			index = (index + count - 1) % count
		case ui.KeyEnter, ui.KeyTab:
			choose(index)
			return true
		default:
			return false
		}
		highlighted.Set(index)
		rows[index].ScrollIntoView(ui.ScrollIntoViewOptions{})
		return true
	})
	// 3. 浮层与锚点等宽，候选的文字起点对齐到输入框。
	ui.Show(func() bool { return opt.Get().Open && !dismissed.Get() }, func() {
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Offset: t.Space(1), MatchWidth: true}, func(panel ui.Element) {
			panel.Role(ui.RoleList).Style(s.Gap(0), s.Padding(t.Space(1)), s.Radius(t.Metrics.RadiusLarge), s.Overflow(s.Clip), s.Background(t.Colors.Raised), s.BorderWidth(1), s.BorderColor(t.Colors.Border)).KeepFocus()
			start := func() float32 {
				if t.Metrics.CompletionInset > 0 {
					return t.Metrics.CompletionInset
				}
				field.Size().Get()
				anchor.Size().Get()
				return max(field.Bounds().X+inputInsets[field]-anchor.Bounds().X-t.Space(1)-1, 0)
			}
			ui.ScrollView().KeepFocus().Style(s.MaxHeight(float32(completionMaxRows) * t.Metrics.ControlHeight)).Children(func() {
				ui.Column().Style(s.Gap(0)).Children(func() {
					ui.Dynamic(func() { rows = completionRows(opt.Get(), start, highlighted, choose) })
				})
			})
		})
	})
}

// completionRows 绘制候选和状态行，返回可供键盘导航的候选。
func completionRows(opt CompletionOpt, start func() float32, highlighted *ui.Signal[int], choose func(int)) []ui.Element {
	// 1. 候选行共用图标列，指针移入和按键更新同一高亮序号。
	t := GetTheme()
	rows := make([]ui.Element, len(opt.Items))
	hasIcon := false
	for _, item := range opt.Items {
		hasIcon = hasIcon || item.Icon != nil
	}
	for i, item := range opt.Items {
		row := ui.Row().KeepFocus().Style(s.Height(t.Metrics.ControlHeight), s.NoShrink(true), s.Padding(0, t.Space(3), 0, 0), s.PaddingStart(start), s.Gap(t.Space(2)), s.Align(s.Center), s.Radius(t.Metrics.CompletionRadius)).Role(ui.RoleListItem).Label(item.Title)
		rows[i] = row
		row.OnHover(func(in bool) {
			if in {
				highlighted.Set(i)
			}
		}).OnClick(func() { choose(i) })
		active := func() bool { return highlighted.Get() == i }
		row.AccessSelected(active).Style(s.TextColor(t.Colors.Text), s.Background(func() s.Color { return controlBackground(&t, controlState{Hovered: active()}) }), s.Pressed(s.Background(controlBackground(&t, controlState{Pressed: true}))))
		// 标题和说明按基线对齐，图标位在行内垂直居中。
		row.Children(func() {
			switch {
			case item.Icon != nil:
				iconSlot(item.Icon, t.Colors.TextSecondary)
			case hasIcon:
				ui.Box().Style(s.Width(IconSizeLarge), s.Height(IconSizeLarge), s.NoShrink(true))
			}
			ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Baseline)).Children(func() {
				t.TextRole(ui.Text(item.Title).Style(s.SingleLine(true), s.NoShrink(true)), TextUI)
				if item.Description != "" {
					t.TextRole(ui.Text(item.Description).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0)), TextCaption).Style(s.TextColor(t.Colors.TextSecondary))
				}
			})
		})
	}
	// 2. 绘制加载、错误和空提示。
	if opt.Loading {
		InlineHint("", true).Style(s.PaddingStart(start))
	}
	if opt.Error != "" {
		ui.Row().Style(s.MinHeight(t.Metrics.ControlHeight), s.NoShrink(true), s.Padding(0, t.Space(3), 0, 0), s.PaddingStart(start), s.Align(s.Center)).Children(func() {
			FieldMessage(MessageError, opt.Error).Style(s.Shrink(1), s.MinWidth(0))
		})
	}
	if len(opt.Items) == 0 && !opt.Loading && opt.Error == "" {
		empty := opt.Empty
		if empty == "" {
			empty = text("noResults")
		}
		InlineHint(empty, false).Style(s.PaddingStart(start))
	}
	return rows
}
