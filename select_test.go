package kit

import (
	"fmt"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestSelect 验证选择器的公开交互。
func TestSelect(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"select-local-value", func(t *testing.T) {
			value := "One"
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				local := ui.NewSignal(value)
				Select(local, SelectOpt{Options: []SelectOption{{Value: "One", Label: "One"}, {Value: "Two", Label: "Two"}}}).Label("Choice").OnChange(func() {
					value = local.Peek()
				})
			}, 400, 240)
			tt.Click("Choice")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value != "Two" {
				t.Fatalf("choice=%q", value)
			}
		}},
		{"one-highlight-and-a-checkmark-for-the-current-value", func(t *testing.T) {
			theme := OneLight()
			value := ui.NewSignal("a")
			options := SelectOpt{Label: "Model", TriggerLabel: func(option SelectOption) string { return "Current: " + option.Label }, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}}}
			tt := ui.NewTester(func() { ApplyTheme(theme); Select(value, options) }, 400, 280)
			tt.Click("Model")
			tt.Key(0, ui.KeyDown)
			check := func(highlight string) {
				t.Helper()
				for _, label := range []string{"Alpha", "Beta", "Gamma"} {
					row, ok := tt.Find(label)
					if !ok {
						t.Fatalf("missing %s option", label)
					}
					want := theme.Colors.Raised
					if label == highlight {
						want = theme.Colors.Selected
					}
					if !pixelNear(tt, row.X+5, row.Y+row.H/2, want, 2) {
						t.Fatalf("%s should only have a selection fill if it is highlighted (%s)", label, highlight)
					}
					ink := false
					frame := tt.Image()
					for x := int(row.X + row.W - 24); x < int(row.X+row.W-4); x++ {
						for y := int(row.Y + 5); y < int(row.Y+row.H-5); y++ {
							if pixel := frame.RGBAAt(x, y); int(pixel.R)+24 < int(want.R) && int(pixel.G)+24 < int(want.G) && int(pixel.B)+24 < int(want.B) {
								ink = true
							}
						}
					}
					if ink != (label == "Alpha") {
						t.Fatalf("%s checkmark visible: %v", label, ink)
					}
				}
			}
			check("Beta")
			gamma, _ := tt.Find("Gamma")
			tt.MoveTo(ui.Point{X: gamma.X + gamma.W/2, Y: gamma.Y + gamma.H/2})
			check("Gamma")
			if value.Peek() != "a" {
				t.Fatalf("navigation changed current value to %q", value.Peek())
			}
		}},
		{"select-label-placeholder-disabled", func(t *testing.T) {
			value := ui.NewSignal("")
			options := SelectOpt{Label: "Model", Placeholder: "Choose model", Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "blocked", Label: "Unavailable", Disabled: true}, {Value: "b", Label: "Beta"}}}
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Select(value, options) }, 400, 280)
			if !tt.HasText("Choose model") {
				t.Fatal(tt.Texts())
			}
			tt.Click("Model")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value.Peek() != "a" {
				t.Fatal(value.Peek())
			}
			if !tt.HasText("Alpha") {
				t.Fatal(tt.Texts())
			}
			tt.Click("Model")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value.Peek() != "b" {
				t.Fatalf("disabled value entered navigation: %q", value.Peek())
			}
		}},
		{"header-is-skipped-and-description-and-trigger-label", func(t *testing.T) {
			value := ui.NewSignal("")
			options := SelectOpt{Label: "Model", Options: []SelectOption{
				{Label: "Anthropic", Header: true},
				{Value: "a", Label: "Alpha", Description: "Provider A"},
				{Label: "OpenAI", Header: true},
				{Value: "b", Label: "Beta", Description: "Provider B"},
			}, TriggerLabel: func(selected SelectOption) string { return "Pick: " + selected.Label }}
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Select(value, options) }, 400, 280)
			tt.Click("Model")
			for _, want := range []string{"Anthropic", "OpenAI", "Provider A", "Provider B"} {
				if !tt.HasText(want) {
					t.Fatalf("missing %q in %q", want, tt.Texts())
				}
			}
			// 方向键第一次落在 Alpha（跳过标题），再按一次落在 Beta（跳过中间的标题）。
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value.Peek() != "b" {
				t.Fatalf("value=%q", value.Peek())
			}
			if !tt.HasText("Pick: Beta") || tt.HasText("Provider B") {
				t.Fatalf("trigger texts=%q", tt.Texts())
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestSelectProviderDescription 检查选项只在没有同名组头时显示提供方，搜索仍能匹配提供方。
func TestSelectProviderDescription(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name    string
		grouped bool
	}{
		{"分组", true},
		{"平铺", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("a")
			options := SelectOpt{Label: "Model", Searchable: true, SearchPlaceholder: "Find model"}
			if tc.grouped {
				options.Options = append(options.Options, SelectOption{Label: "Anthropic", Header: true})
			}
			options.Options = append(options.Options, SelectOption{Value: "a", Label: "Sonnet", Description: "Anthropic"})
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Select(value, options) }, 400, 280)
			if err := tt.Click("Model"); err != nil {
				t.Fatal(err)
			}
			tt.Type("anthropic")
			count := 0
			for _, label := range tt.Texts() {
				if label == "Anthropic" {
					count++
				}
			}
			// 1.0 的 Texts 将同名可访问标签和组头文字合为一条。
			if count != 1 || !tt.HasText("Sonnet") {
				t.Fatalf("组头和行尾不能重复显示 Anthropic，且仍应搜到模型：%q", tt.Texts())
			}
		})
	}
}

// TestSelectDisabled 验证已有焦点或展开状态的选择器禁用后不再修改值。
func TestSelectDisabled(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 先建立交互状态，再用下一帧禁用，最后发送输入。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"select-open", func(t *testing.T) {
			value := ui.NewSignal("a")
			disabled := ui.NewSignal(false)
			changes := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Select(value, SelectOpt{Label: "Choice", Disabled: disabled.Get, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}}).OnChange(func() {
					changes++
				})
			}, 400, 280)
			tt.Click("Choice")
			disabled.Set(true)
			tt.Frame()
			before := changes
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value.Peek() != "a" || changes != before {
				t.Fatalf("disabled keyboard change: value=%v changes=%d before=%d", value.Peek(), changes, before)
			}
			tt.Click("Beta")
			if value.Peek() != "a" || changes != before {
				t.Fatalf("disabled popup click changed value=%v", value.Peek())
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestSelectSearch 验证搜索只出现在弹层内，筛选结果保留真实值，Enter、方向键和 Esc 在搜索框里的行为。
func TestSelectSearch(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 每个用例打开弹层、输入过滤词后按给定的键，检查最终选中的值和弹层是否仍然打开。
	options := []SelectOption{{Value: "provider/a", Label: "Alpha"}, {Value: "provider/b", Label: "Beta"}, {Value: "provider/c", Label: "Bravo"}}
	tests := []struct {
		name     string
		typed    string
		keys     []ui.Key
		want     string
		wantOpen bool
		changed  bool
	}{
		{"enter-selects-first-match", "Bet", []ui.Key{ui.KeyEnter}, "provider/b", false, true},
		{"enter-without-filter-selects-first-option", "", []ui.Key{ui.KeyEnter}, "provider/a", false, true},
		{"down-then-enter-selects-second-match", "br", []ui.Key{ui.KeyDown, ui.KeyEnter}, "provider/c", false, true},
		{"down-stops-at-last-match", "b", []ui.Key{ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyEnter}, "provider/c", false, true},
		{"up-moves-back-to-first-match", "b", []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyEnter}, "provider/b", false, true},
		{"enter-without-match-keeps-popup", "zzz", []ui.Key{ui.KeyEnter}, "", true, false},
		{"escape-closes-without-choosing", "Bet", []ui.Key{ui.KeyEscape}, "", false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selected, changed := ui.NewSignal(""), false
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Select(selected, SelectOpt{Label: "Model", Searchable: true, SearchPlaceholder: "Find model", Options: options}).OnChange(func() {
					changed = true
				})
			}, 400, 300)
			if tt.HasText("Find model") {
				t.Fatal("search leaked outside popup")
			}
			tt.Click("Model")
			if test.typed != "" {
				tt.Click("Find model")
				tt.Type(test.typed)
			}
			for _, key := range test.keys {
				tt.Key(0, key)
			}
			tt.Frame()
			if selected.Peek() != test.want || changed != test.changed || tt.HasText("Find model") != test.wantOpen {
				t.Fatalf("selected=%q changed=%v open=%v, want %q %v %v", selected.Peek(), changed, tt.HasText("Find model"), test.want, test.changed, test.wantOpen)
			}
		})
	}
}

// TestSelectPopupScroll 验证长列表裁剪、滚动和选中，搜索框固定在列表上方。
func TestSelectPopupScroll(t *testing.T) {
	ui.TakeTurn(t)
	for _, test := range []struct {
		name       string
		height     int
		searchable bool
		atBottom   bool
		withIcons  bool
	}{
		{"search-above-trigger", 240, true, true, false},
		{"options-below-trigger", 240, false, false, false},
		{"search-at-max-height", 480, true, false, false},
		{"search-and-icons-above-trigger", 240, true, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			// 1. 打开长列表，检查首项与末项在滚动前的可见范围。
			opt := SelectOpt{Label: "Choice", Searchable: test.searchable, SearchPlaceholder: "Find option"}
			for i := range 20 {
				name := fmt.Sprintf("Option %02d", i)
				opt.Options = append(opt.Options, SelectOption{Value: name, Label: name})
			}
			if test.withIcons {
				opt.TriggerIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10"/></svg>`))
				for i := range opt.Options {
					opt.Options[i].Icon = opt.TriggerIcon
				}
			}
			value := ui.NewSignal(opt.Options[0].Value)
			lastLabel := opt.Options[len(opt.Options)-1].Label
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				column := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8))
				if test.atBottom {
					column.Style(s.Justify(s.End))
				}
				column.Children(func() {
					Select(value, opt).Style(s.Width(160))
				})
			}, 400, float32(test.height))
			defer tt.Close()
			if test.withIcons {
				trigger, _ := tt.Find(opt.Label)
				if !pixelNear(tt, trigger.X+theme.ControlInset()+theme.RowIcons().Leading/2, trigger.Center().Y, theme.RowIcons().Foreground, 2) {
					t.Fatalf("trigger icon does not paint in its leading slot: %v", trigger)
				}
			}
			if err := tt.Click(opt.Label); err != nil {
				t.Fatal(err)
			}
			trigger, _ := tt.Find(opt.Label)
			search, hasSearch := tt.Find(opt.SearchPlaceholder)
			first, ok := tt.Find("Option 01")
			if !ok || first.H != 24 || hasSearch != test.searchable || test.atBottom && first.Y+first.H >= trigger.Y || !test.atBottom && first.Y <= trigger.Y+trigger.H {
				t.Fatalf("popup overlaps trigger or first options are missing: first=%+v trigger=%+v search=%+v", first, trigger, search)
			}
			// Find 返回未裁剪的布局位置，视口外的末项应无法点击。
			if last, ok := tt.Find(lastLabel); !ok || last.Y < first.Y+selectMaxHeight || tt.Click(lastLabel) == nil {
				t.Fatalf("last option visible before scrolling: %+v", last)
			}
			// 2. 滚到末尾：末项必须可见，搜索框留在原位，并且还能选中。
			x, y := first.X+first.W/2, first.Y+first.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			for range 10 {
				tt.Scroll(ui.Point{X: x, Y: y}, 0, 120)
			}
			last, ok := tt.Find(lastLabel)
			if !ok || last.H != 24 || last.Y < 0 || last.Y+last.H >= float32(test.height) || test.atBottom && last.Y+last.H >= trigger.Y || !test.atBottom && last.Y <= trigger.Y+trigger.H {
				t.Fatalf("last option not completely visible within popup: last=%+v trigger=%+v", last, trigger)
			}
			if test.searchable {
				if after, ok := tt.Find(opt.SearchPlaceholder); !ok || after != search {
					t.Fatalf("search field moved when scrolling: before=%+v after=%+v", search, after)
				}
				if test.withIcons {
					tt.Type("Option 1")
					tt.Key(0, ui.KeyUp)
					for range 9 {
						tt.Key(0, ui.KeyDown)
					}
					last, _ = tt.Find(lastLabel)
					if !pixelNear(tt, last.X+theme.RowInset()+theme.RowIcons().Slot/2, last.Center().Y, theme.RowIcons().Foreground, 2) {
						t.Fatalf("highlighted option icon is not visible in its leading slot: %v", last)
					}
				} else {
					tt.Type(lastLabel)
				}
				tt.Key(0, ui.KeyEnter)
			} else if err := tt.Click(lastLabel); err != nil {
				t.Fatal(err)
			}
			if value.Peek() != lastLabel {
				t.Fatalf("value=%q, want %q", value.Peek(), lastLabel)
			}
		})
	}
}

// TestSelectVisibleOptions 验证搜索后分组标题只在组内有匹配项时保留，说明也参与匹配。
func TestSelectVisibleOptions(t *testing.T) {
	ui.TakeTurn(t)
	options := []SelectOption{
		{Label: "G1", Header: true}, {Value: "a", Label: "Alpha", Description: "red"}, {Value: "b", Label: "Beta"},
		{Label: "G2", Header: true}, {Value: "c", Label: "Gamma", Description: "blue"},
		{Label: "G3", Header: true},
	}
	tests := []struct {
		name       string
		query      string
		searchable bool
		want       []string
	}{
		{"no-search-keeps-everything", "", true, []string{"G1", "Alpha", "Beta", "G2", "Gamma", "G3"}},
		{"not-searchable-ignores-query", "zzz", false, []string{"G1", "Alpha", "Beta", "G2", "Gamma", "G3"}},
		{"label-match-drops-empty-groups", "beta", true, []string{"G1", "Beta"}},
		{"description-matches", "blue", true, []string{"G2", "Gamma"}},
		{"both-groups", "a", true, []string{"G1", "Alpha", "Beta", "G2", "Gamma"}},
		{"nothing-matches", "zzz", true, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, option := range selectVisibleOptions(options, test.query, test.searchable) {
				got = append(got, option.Label)
			}
			if len(got) != len(test.want) {
				t.Fatalf("got %v want %v", got, test.want)
			}
			for i := range got {
				if got[i] != test.want[i] {
					t.Fatalf("got %v want %v", got, test.want)
				}
			}
		})
	}
}

// TestSelectTriggerInk 检查触发器的选中值不随悬停换色，表单和工具栏使用不同的前景色。
func TestSelectTriggerInk(t *testing.T) {
	ui.TakeTurn(t)
	for _, theme := range []Theme{OneLight(), OneDark()} {
		for _, tc := range []struct {
			bordered bool
			want     s.Color
		}{{false, theme.Colors.TextSecondary}, {true, theme.Colors.Text}} {
			v := ui.NewSignal("bold")
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Select(v, SelectOpt{Label: "choice", Bordered: tc.bordered, Options: []SelectOption{{Value: v.Peek(), Label: "MMMM"}}})
			}, 260, 100)
			tt.Frame()
			r, ok := tt.Find("MMMM")
			if !ok {
				t.Fatal("missing value")
			}
			for _, hover := range []bool{false, true} {
				if hover {
					tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + 2})
				}
				found := false
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						if pixelNear(tt, float32(x), float32(y), tc.want, 2) {
							found = true
							break
						}
					}
					if found {
						break
					}
				}
				if !found {
					t.Fatalf("bordered=%v hover=%v: missing value ink %v", tc.bordered, hover, tc.want)
				}
			}
		}
	}
}

// TestSelectSearchGap 验证搜索框与首行隔开 4pt，不可搜索时首行紧贴视口顶部。
func TestSelectSearchGap(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name       string
		searchable bool
	}{
		{"plain", false}, {"searchable", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Start)).Children(func() {
					Select(value, SelectOpt{Label: "Pick", Searchable: tc.searchable, SearchPlaceholder: "Find option", Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}}).Style(s.Width(168))
				})
			}, 400, 260)
			if err := tt.Click("Pick"); err != nil {
				t.Fatal(err)
			}
			trigger, _ := tt.Find("Pick")
			first, shown := tt.Find("Alpha")
			second, _ := tt.Find("Beta")
			search, hasSearch := tt.Find("Find option")
			if !shown || first.Y+first.H != second.Y || hasSearch != tc.searchable {
				t.Fatalf("unexpected rows or search: first=%v second=%v search=%v", first, second, search)
			}
			if tc.searchable {
				if gap := first.Y - search.Y - search.H; gap != 4 {
					t.Fatalf("search gap=%v want 4", gap)
				}
			} else if offset := first.Y - trigger.Y - trigger.H; offset != 8 {
				t.Fatalf("trigger to first row=%v want 4pt anchor gap plus 4pt panel inset", offset)
			}
		})
	}
}

// TestTouchSelectHighlightInset 验证短值与长值在展开前后的文字和高亮底框间距。
func TestTouchSelectHighlightInset(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, label := range []string{"原生", "A long value that must be truncated on a phone"} {
			t.Run(fmt.Sprintf("%v/%s", dark, label), func(t *testing.T) {
				theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
				value := ui.NewSignal(label)
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Column().Style(s.Padding(16), s.Background(theme.Colors.Canvas)).Children(func() {
						Select(value, SelectOpt{Label: "Mode", TriggerLabel: func(SelectOption) string { return label }, Options: []SelectOption{{Value: label, Label: "Selected option"}, {Value: "other", Label: "Other"}}}).Style(s.MaxWidth(165))
					})
				}, 390, 480)
				defer tt.Close()
				trigger, _ := tt.Find("Mode")
				point := trigger.Center()
				for _, state := range []string{"idle", "hover", "press", "open"} {
					switch state {
					case "hover":
						tt.MoveTo(point)
					case "press":
						tt.Press(point, 0)
					case "open":
						tt.ReleaseButton(point, 0)
						tt.Advance(time.Second)
						tt.Frame()
					}
					r, ok := tt.Find(label)
					if !ok || r.X-trigger.X != 10 || trigger.X+trigger.W-r.X-r.W < 28 {
						t.Fatalf("%s: trigger=%v text=%v", state, trigger, r)
					}
					if state == "open" && !pixelNear(tt, trigger.X+5, point.Y, s.RGBA(0, 0, 0, .4).Over(theme.Colors.Canvas), 3) {
						t.Fatal("open trigger should remain unfilled")
					}
				}
			})
		}
	}
}

// TestTouchSelectSheet 验证单选面板从底部展开，选中后关闭并通知一次。
func TestTouchSelectSheet(t *testing.T) {
	value := ui.NewSignal("a")
	changes := 0
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		Select(value, SelectOpt{Label: "Mode", Options: []SelectOption{{Value: "a", Label: "Native"}, {Value: "b", Label: "Web"}}}).OnChange(func() { changes++ })
	}, 390, 844)
	defer tt.Close()
	tt.Click("Mode")
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	row, ok := tt.Find("Web")
	if !ok || row.Y < 600 || row.H < 44 {
		t.Fatalf("sheet row=%v", row)
	}
	tt.Click("Web")
	tt.Advance(time.Second)
	tt.Frame()
	if value.Peek() != "b" || changes != 1 || tt.HasText("Native") {
		t.Fatalf("value=%q changes=%d texts=%v", value.Peek(), changes, tt.Texts())
	}
}

// TestSelectOptions 验证嵌入面板里的分组选项、空状态与选中回调。
func TestSelectOptions(t *testing.T) {
	ui.TakeTurn(t)
	icon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10"/></svg>`))
	options := []SelectOption{
		{Header: true, Label: "Alpha Group"}, {Value: "native/a", Label: "Atlas", Description: "native"},
		{Header: true, Label: "Beta Group"}, {Value: "external/b", Label: "Beta", Description: "remote", Icon: icon},
		{Value: "external/c", Label: "Gamma", Description: "remote", Disabled: true},
	}
	for _, tc := range []struct {
		name, query, choice, wantValue string
		disabled                       bool
	}{
		{name: "filter by description and choose", query: "  ReMoTe ", choice: "Beta", wantValue: "external/b"},
		{name: "disable all after opening", query: "remote", choice: "Beta", disabled: true},
		{name: "disable one option", query: "remote", choice: "Gamma"},
		{name: "no matching group", query: "no matches"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 筛选已渲染的面板，检查没有命中的分组标题和选项被移除。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			query, selected, disabled := ui.NewSignal(""), ui.NewSignal("native/a"), ui.NewSignal(false)
			var picked SelectOption
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Metrics.SheetInset), s.Align(s.Stretch)).Children(func() {
					SelectOptions(SelectOptionsOpt{Options: options, Query: query.Get, Selected: selected.Get, Disabled: disabled.Get, EmptyText: "No matching models", OnSelect: func(option SelectOption) {
						picked = option
						selected.Set(option.Value)
					}})
				})
			}, 390, 320)
			defer tt.Close()
			query.Set(tc.query)
			disabled.Set(tc.disabled)
			tt.Frame()
			if tt.HasExactText("Alpha Group") || tt.HasExactText("Atlas") {
				t.Fatalf("unmatched group is still visible: %v", tt.Texts())
			}
			if tc.choice == "" {
				if !tt.HasExactText("No matching models") || tt.HasExactText("Beta Group") {
					t.Fatalf("missing empty state: %v", tt.Texts())
				}
				return
			}
			if !tt.HasExactText("Beta Group") || tt.HasExactText("No matching models") {
				t.Fatalf("matching group missing: %v", tt.Texts())
			}

			// 2. 按触控行中心点击，检查禁用状态和回调传回的选项。
			choice, ok := tt.AccessByRole(ui.RoleListItem, tc.choice)
			row, _ := tt.Find(tc.choice)
			if !ok || choice.Disabled != (tc.wantValue == "") || row.H != 44 {
				t.Fatalf("option=%+v row=%v", choice, row)
			}
			tt.FingerDown(row.Center())
			tt.FingerUp(row.Center())
			if picked.Value != tc.wantValue || tc.wantValue != "" && picked.Icon != icon {
				t.Fatalf("picked=%+v, want %q", picked, tc.wantValue)
			}
			if tc.wantValue != "" {
				choice, _ = tt.AccessByRole(ui.RoleListItem, tc.choice)
				if !choice.Selected {
					t.Fatalf("chosen option is not checked: %+v", choice)
				}
				image := tt.Image()
				left, right := 390, 0
				for y := int(row.Center().Y) - 10; y < int(row.Center().Y)+10; y++ {
					for x := 320; x < 374; x++ {
						if pixel := image.RGBAAt(x, y); pixel.R < 180 {
							left, right = min(left, x), max(right, x+1)
						}
					}
				}
				if center := float32(left+right) / 2; center < 351.5 || center > 352.5 {
					t.Fatalf("checkmark center=%g, want 38pt from panel right edge", center)
				}
			}
		})
	}
}

// TestBorderedSelectMatchesField 验证带框选择器与单行输入使用相同的尺寸和像素。
func TestBorderedSelectMatchesField(t *testing.T) {
	testInputThemes(t, func(t *testing.T, theme Theme) {
		var field, choice ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(s.Padding(16), s.Gap(10), s.Align(s.Start)).Children(func() {
				field = TextInput(ui.NewSignal("")).Style(s.Width(240))
				choice = Select(ui.NewSignal(""), SelectOpt{Label: "Choice", Bordered: true}).Style(s.Width(240), s.AlignSelf(s.Start))
			})
		}, 320, 180)
		defer tt.Close()
		a, b := field.Bounds(), choice.Bounds()
		if theme.Touch && b.H != 44 || a.H != b.H || a.W != b.W {
			t.Fatal(a, b)
		}
		pixels := tt.Image()
		for _, x := range []int{0, 2, int(a.W / 2)} {
			for _, y := range []int{0, 2, int(a.H / 2)} {
				if pixels.RGBAAt(int(a.X)+x, int(a.Y)+y) != pixels.RGBAAt(int(b.X)+x, int(b.Y)+y) {
					t.Fatal("pixel mismatch", x, y, a, b)
				}
			}
		}
	})
}

// TestBorderedSelectStretchesInField 验证短选项不影响窄屏字段宽度。
func TestBorderedSelectStretchesInField(t *testing.T) {
	for _, width := range []float32{320, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var field, choice ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					Field(FieldOpt{Label: "Name"}, func() ui.Element {
						field = TextInput(ui.NewSignal("")).Element
						return field
					})
					Field(FieldOpt{Label: "Choice"}, func() ui.Element {
						choice = Select(ui.NewSignal("a"), SelectOpt{Bordered: true, Options: []SelectOption{{Value: "a", Label: "A"}}})
						return choice
					})
				})
			}, width, 180)
			defer tt.Close()
			a, b := field.Bounds(), choice.Bounds()
			if a.W != width-32 || b.W != a.W || b.X != a.X || a.H != 44 || b.H != a.H {
				t.Fatalf("input=%v select=%v", a, b)
			}
		})
	}
}
