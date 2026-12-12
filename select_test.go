package kit

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSelect 验证选择器的公开交互。
func TestSelect(t *testing.T) {
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"select-local-value", func(t *testing.T) {
			value := "One"
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				local := value
				if Select(c, &local, SelectOpt{Options: []SelectOption{{Value: "One", Label: "One"}, {Value: "Two", Label: "Two"}}}).Label("Choice").Changed() {
					value = local
				}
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
			value := "a"
			options := SelectOpt{Label: "Model", TriggerLabel: func(option SelectOption) string { return "Current: " + option.Label }, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}}}
			tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, theme); Select(c, &value, options) }, 400, 280)
			tt.Click("Model")
			tt.Key(0, ui.KeyDown)
			check := func(highlight string) {
				t.Helper()
				for _, label := range []string{"Alpha", "Beta", "Gamma"} {
					row, ok := tt.Find(label)
					if !ok {
						t.Fatalf("missing %s option", label)
					}
					want := theme.Colors.Elevated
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
							if pixel := frame.RGBAAt(x, y); pixel.R == theme.Colors.Muted.R && pixel.G == theme.Colors.Muted.G && pixel.B == theme.Colors.Muted.B {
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
			tt.Move(gamma.X+gamma.W/2, gamma.Y+gamma.H/2)
			check("Gamma")
			if value != "a" {
				t.Fatalf("navigation changed current value to %q", value)
			}
		}},
		{"select-label-placeholder-disabled", func(t *testing.T) {
			value := ""
			options := SelectOpt{Label: "Model", Placeholder: "Choose model", Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "blocked", Label: "Unavailable", Disabled: true}, {Value: "b", Label: "Beta"}}}
			tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, OneLight()); Select(c, &value, options) }, 400, 280)
			if !tt.HasText("Choose model") {
				t.Fatal(tt.Texts())
			}
			tt.Click("Model")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value != "a" {
				t.Fatal(value)
			}
			if !tt.HasText("Alpha") {
				t.Fatal(tt.Texts())
			}
			tt.Click("Model")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value != "b" {
				t.Fatalf("disabled value entered navigation: %q", value)
			}
		}},
		{"header-is-skipped-and-description-and-trigger-label", func(t *testing.T) {
			value := ""
			options := SelectOpt{Label: "Model", Options: []SelectOption{
				{Label: "Anthropic", Header: true},
				{Value: "a", Label: "Alpha", Description: "Provider A"},
				{Label: "OpenAI", Header: true},
				{Value: "b", Label: "Beta", Description: "Provider B"},
			}, TriggerLabel: func(selected SelectOption) string { return "Pick: " + selected.Label }}
			tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, OneLight()); Select(c, &value, options) }, 400, 280)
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
			if value != "b" {
				t.Fatalf("value=%q", value)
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
	for _, tc := range []struct {
		name    string
		grouped bool
	}{
		{"分组", true},
		{"平铺", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := "a"
			options := SelectOpt{Label: "Model", Searchable: true, SearchPlaceholder: "Find model"}
			if tc.grouped {
				options.Options = append(options.Options, SelectOption{Label: "Anthropic", Header: true})
			}
			options.Options = append(options.Options, SelectOption{Value: "a", Label: "Sonnet", Description: "Anthropic"})
			tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, OneLight()); Select(c, &value, options) }, 400, 280)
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
			want := 1
			if tc.grouped {
				// Tester 同时列出组头容器的可访问标签和组头文字。
				want = 2
			}
			if count != want || !tt.HasText("Sonnet") {
				t.Fatalf("组头和行尾不能重复显示 Anthropic，且仍应搜到模型：%q", tt.Texts())
			}
		})
	}
}

// TestSelectDisabled 验证已有焦点或展开状态的选择器禁用后不再修改值。
func TestSelectDisabled(t *testing.T) {
	// 1. 先建立交互状态，再用下一帧禁用，最后发送输入。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"select-open", func(t *testing.T) {
			value := "a"
			disabled := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				if Select(c, &value, SelectOpt{Label: "Choice", Disabled: disabled, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}}).Changed() {
					changes++
				}
			}, 400, 280)
			tt.Click("Choice")
			disabled = true
			tt.Frame()
			before := changes
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if value != "a" || changes != before {
				t.Fatalf("disabled keyboard change: value=%v changes=%d before=%d", value, changes, before)
			}
			tt.Click("Beta")
			if value != "a" || changes != before {
				t.Fatalf("disabled popup click changed value=%v", value)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestSelectSearch 验证搜索只出现在弹层内，筛选结果保留真实值，Enter、方向键和 Esc 在搜索框里的行为。
func TestSelectSearch(t *testing.T) {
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
			selected, changed := "", false
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				if Select(c, &selected, SelectOpt{Label: "Model", Searchable: true, SearchPlaceholder: "Find model", Options: options}).Changed() {
					changed = true
				}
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
			if selected != test.want || changed != test.changed || tt.HasText("Find model") != test.wantOpen {
				t.Fatalf("selected=%q changed=%v open=%v, want %q %v %v", selected, changed, tt.HasText("Find model"), test.want, test.changed, test.wantOpen)
			}
		})
	}
}

// TestSelectPopupScroll 验证长列表裁剪、滚动和选中，搜索框固定在列表上方。
func TestSelectPopupScroll(t *testing.T) {
	for _, test := range []struct {
		name       string
		height     int
		searchable bool
		atBottom   bool
	}{
		{"search-above-trigger", 240, true, true},
		{"options-below-trigger", 240, false, false},
		{"search-at-max-height", 480, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			// 1. 打开长列表，检查首项与末项在滚动前的可见范围。
			opt := SelectOpt{Label: "Choice", Searchable: test.searchable, SearchPlaceholder: "Find option"}
			for i := range 20 {
				name := fmt.Sprintf("Option %02d", i)
				opt.Options = append(opt.Options, SelectOption{Value: name, Label: name})
			}
			value := opt.Options[0].Value
			lastLabel := opt.Options[len(opt.Options)-1].Label
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				column := ui.Column(c).Fill().Padding(8)
				if test.atBottom {
					column.Justify(ui.End)
				}
				column.Children(func() {
					Select(c, &value, opt).Width(160)
				})
			}, 400, test.height)
			if err := tt.Click(opt.Label); err != nil {
				t.Fatal(err)
			}
			trigger, _ := tt.Find(opt.Label)
			search, hasSearch := tt.Find(opt.SearchPlaceholder)
			first, ok := tt.Find("Option 01")
			if !ok || first.H != 24 || hasSearch != test.searchable || test.atBottom && first.Y+first.H >= trigger.Y || !test.atBottom && first.Y <= trigger.Y+trigger.H {
				t.Fatalf("popup overlaps trigger or first options are missing: first=%+v trigger=%+v search=%+v", first, trigger, search)
			}
			if last, _ := tt.Find(lastLabel); last.H != 0 {
				t.Fatalf("last option visible before scrolling: %+v", last)
			}

			// 2. 滚到末尾：末项必须可见，搜索框留在原位，并且还能选中。
			x, y := first.X+first.W/2, first.Y+first.H/2
			tt.Move(x, y)
			for range 10 {
				tt.Scroll(x, y, 0, 120)
			}
			last, ok := tt.Find(lastLabel)
			if !ok || last.H != 24 || last.Y < 0 || last.Y+last.H >= float32(test.height) || test.atBottom && last.Y+last.H >= trigger.Y || !test.atBottom && last.Y <= trigger.Y+trigger.H {
				t.Fatalf("last option not completely visible within popup: last=%+v trigger=%+v", last, trigger)
			}
			if test.searchable {
				if after, ok := tt.Find(opt.SearchPlaceholder); !ok || after != search {
					t.Fatalf("search field moved when scrolling: before=%+v after=%+v", search, after)
				}
				tt.Type(lastLabel)
				tt.Key(0, ui.KeyEnter)
			} else if err := tt.Click(lastLabel); err != nil {
				t.Fatal(err)
			}
			if value != lastLabel {
				t.Fatalf("value=%q, want %q", value, lastLabel)
			}
		})
	}
}

// TestSelectVisibleOptions 验证搜索后分组标题只在组内有匹配项时保留，说明也参与匹配。
func TestSelectVisibleOptions(t *testing.T) {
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
			for _, option := range selectVisibleOptions(options, &test.query, test.searchable) {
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
	for _, theme := range []Theme{OneLight(), OneDark()} {
		for _, tc := range []struct {
			bordered bool
			want     ui.Color
		}{{false, theme.Colors.Muted}, {true, theme.Colors.Text}} {
			v := "bold"
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				Select(c, &v, SelectOpt{Label: "choice", Bordered: tc.bordered, Options: []SelectOption{{Value: v, Label: "MMMM"}}})
			}, 260, 100)
			tt.Frame()
			r, ok := tt.Find("MMMM")
			if !ok {
				t.Fatal("missing value")
			}
			for _, hover := range []bool{false, true} {
				if hover {
					tt.Move(r.X+2, r.Y+2)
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
	for _, tc := range []struct {
		name       string
		searchable bool
	}{
		{"plain", false}, {"searchable", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ""
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				ui.Column(c).Fill().Padding(24).AlignItems(ui.Start).Children(func() {
					Select(c, &value, SelectOpt{Label: "Pick", Searchable: tc.searchable, SearchPlaceholder: "Find option", Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}}).Width(168)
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
