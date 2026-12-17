package kit

import (
	"strings"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// Command 是命令面板里的一条命令；Keys 只用于显示，不注册快捷键。
type Command struct {
	ID, Title, Group string
	Keys             string
	Icon             *ui.SVG
	Disabled         bool
}

// 命令面板的宽度和结果列表的最大高度。
const (
	commandPaletteWidth      = 560
	commandPaletteListHeight = 360
)

// commandGroup 是搜索结果里同一分组的命令，保持命令首次出现的顺序。
type commandGroup struct {
	name     string
	commands []Command
}

// commandPaletteTop 是命令面板距窗口顶部的距离。
const commandPaletteTop float32 = 96

// CommandPalette 显示可搜索的命令列表，选中时关闭面板并报告命令 ID。
func CommandPalette(open *ui.Signal[bool], commands []Command, onSelect func(string)) {
	CommandPaletteDynamic(open, func() []Command { return commands }, onSelect)
}

// CommandPaletteDynamic 在每次打开时读取命令，当前面板的搜索和选择共用同一份列表。
func CommandPaletteDynamic(open *ui.Signal[bool], build func() []Command, onSelect func(string)) {
	t := GetTheme()
	ui.DialogBase(open, func(back, panel ui.Element) {
		commands := ui.Untrack(build)
		panel.Style(microTransition(t, true))
		back.Style(s.Background(t.Colors.Scrim), s.Justify(s.Start), s.Padding(commandPaletteTop, 0, 0, 0))
		panel.Style(s.Width(commandPaletteWidth), s.MaxWidth(s.Percent(90)), s.Radius(t.Metrics.RadiusLarge), s.Overflow(s.Clip), s.Background(t.Colors.Raised), s.BorderWidth(1), s.BorderColor(t.Colors.Border), s.Gap(0)).Label(text("commandSearch"))
		applyPanelShadow(panel, t.Style.DialogShadow)
		query := ui.NewSignal("")
		highlighted := ui.NewSignal(0)
		var selectable []Command
		var rows []ui.Element
		choose := func(id string) {
			open.Set(false)
			if onSelect != nil {
				onSelect(id)
			}
		}
		hasIcons := false
		for _, cmd := range commands {
			hasIcons = hasIcons || cmd.Icon != nil
		}
		// 2. 在搜索框内导航，只让可选命令参与键盘选择。
		ui.Row().Style(s.NoShrink(true), s.Padding(t.Space(2), t.Space(3)), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// 命令面板以搜索为主，打开时直接聚焦搜索框。
			input := SearchField(query, SearchFieldOpt{Placeholder: text("commandSearch"), FocusOnOpen: true})
			input.OnTextKey(func(key ui.TextKey) bool {
				if key.Mods != 0 || len(selectable) == 0 {
					return false
				}
				i := highlighted.Peek()
				switch key.Key {
				case ui.KeyDown:
					i = min(i+1, len(selectable)-1)
				case ui.KeyUp:
					i = max(i-1, 0)
				case ui.KeyEnter:
					choose(selectable[i].ID)
					return true
				default:
					return false
				}
				highlighted.Set(i)
				rows[i].ScrollIntoView(ui.ScrollIntoViewOptions{})
				return true
			})
		})
		// 3. 只在搜索词变化时重建分组列表。
		ContentDivider(DividerHorizontal)
		ui.ScrollView().Style(s.MaxHeight(commandPaletteListHeight), s.Shrink(1), s.Margin(t.Space(1)), s.Gap(0)).Children(func() {
			ui.DynamicOn(query.Get, func(q string) {
				groups, filtered := filterCommands(commands, q)
				selectable = filtered
				rows = nil
				if len(groups) == 0 {
					t.TextRole(ui.Text(text("noResults")), TextUI).Style(s.Padding(t.Space(2)), s.TextColor(t.Colors.TextSecondary))
				}
				for _, group := range groups {
					if group.name != "" {
						t.TextRole(ui.Text(group.name), TextCaption).Style(s.TextColor(t.Colors.TextSecondary), s.Padding(t.Space(2), t.Space(2), t.Space(1), t.Space(2)))
					}
					for _, cmd := range group.commands {
						row := commandRow(cmd, len(rows), highlighted, hasIcons, choose)
						if !cmd.Disabled {
							rows = append(rows, row)
						}
					}
				}
			})
		})
		ui.Watch(query.Get, func(_, _ string) { highlighted.Set(0) })
	})
}

// commandRow 绘制命令行，指针移入时移动高亮，点击时选中。
func commandRow(command Command, index int, highlighted *ui.Signal[int], reserveIcon bool, choose func(string)) ui.Element {
	// 1. 高亮变化只重绘对应命令行。
	t := GetTheme()
	row := ui.ButtonBase().Style(s.Height(t.Metrics.ControlHeight), s.NoShrink(true), s.Padding(0, t.Space(2)), s.Gap(t.Space(2)), s.Justify(s.Start), s.Align(s.Center), s.Radius(t.Metrics.Radius), s.TextColor(t.Colors.Text)).Label(command.Title).Disabled(command.Disabled)
	if !command.Disabled {
		row.OnHover(func(in bool) {
			if in {
				highlighted.Set(index)
			}
		}).OnClick(func() { choose(command.ID) })
		ui.Watch(func() bool { return highlighted.Get() == index }, func(_, _ bool) { row.Repaint() })
	}
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		active := !command.Disabled && index == highlighted.Peek()
		if t.isOne {
			p.Fill(r, controlBackground(&t, controlState{Disabled: p.Disabled(), Pressed: p.Pressed(), Hovered: active}), t.Metrics.Radius)
		} else {
			paintPopupChoice(p, r, &t, row, active)
		}
	})
	row.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if row.FocusVisible() && !p.Disabled() {
			paintFocusRing(p, r, &t, t.Metrics.Radius)
		}
	})
	// 2. 图标和标题在左，快捷键在右。
	row.Children(func() {
		if command.Icon != nil {
			ui.Icon(command.Icon).Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.NoShrink(true), s.TextColor(t.Colors.TextSecondary))
		} else if reserveIcon {
			ui.Box().Style(s.Width(IconSizeDefault), s.Height(IconSizeDefault), s.NoShrink(true))
		}
		t.TextRole(ui.Text(command.Title).Style(s.SingleLine(true), s.Shrink(1)), TextUI)
		ui.Spacer()
		if command.Keys != "" {
			Kbd(command.Keys)
		}
	})
	return row
}

// filterCommands 返回匹配搜索词的分组结果，以及按显示顺序排列的可选命令。
func filterCommands(commands []Command, query string) ([]commandGroup, []Command) {
	// 1. 搜索词不区分大小写，只匹配命令标题。
	query = strings.ToLower(strings.TrimSpace(query))
	var groups []commandGroup
	var selectable []Command
	for _, command := range commands {
		if query != "" && !strings.Contains(strings.ToLower(command.Title), query) {
			continue
		}
		// 2. 分组按首次出现的顺序排列。
		position := -1
		for i := range groups {
			if groups[i].name == command.Group {
				position = i
				break
			}
		}
		if position < 0 {
			groups = append(groups, commandGroup{name: command.Group})
			position = len(groups) - 1
		}
		groups[position].commands = append(groups[position].commands, command)
	}
	// 3. 可选命令的顺序必须与屏幕上的行一致。
	for _, group := range groups {
		for _, command := range group.commands {
			if !command.Disabled {
				selectable = append(selectable, command)
			}
		}
	}
	return groups, selectable
}
