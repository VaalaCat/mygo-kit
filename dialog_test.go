package kit

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// dialogFixture 是 DialogWith 测试夹具：记录确认次数和正文里的两个输入。
type dialogFixture struct {
	open      *ui.Signal[bool]
	confirmed int
	opt       DialogOpt
	title     *ui.Signal[string]
	notes     *ui.Signal[string]
	withInput bool
	withNotes bool
	tt        *ui.Tester
}

// newDialogFixture 创建已打开对话框的夹具；withInput 加单行输入，withNotes 加多行输入。
func newDialogFixture(opt DialogOpt, withInput, withNotes bool) *dialogFixture {
	f := &dialogFixture{open: ui.NewSignal(true), title: ui.NewSignal(""), notes: ui.NewSignal(""), opt: opt, withInput: withInput, withNotes: withNotes}
	f.opt.FocusInput = withInput || withNotes
	f.opt.OnConfirm = func() { f.confirmed++ }
	f.tt = ui.NewTester(func() {
		ApplyTheme(OneLight())
		DialogWith(f.open, f.opt, func(confirm func()) {
			if f.withInput {
				TextInput(f.title).OnSubmit(confirm).Label("Title").AutoFocus()
			}
			if f.withNotes {
				notes := TextArea(f.notes).Label("Notes")
				if !f.withInput {
					notes.AutoFocus()
				}
			}
		})
	}, 700, 500)
	f.tt.Frame()
	return f
}

// TestDialogWithCompactLayout 验证纯确认只保留标题和按钮，有正文时保留标题分隔线。
func TestDialogWithCompactLayout(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		name, description string
		body              bool
	}{
		{name: "title-only"},
		{name: "description", description: "This cannot be undone."},
		{name: "input", body: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			open, value := ui.NewSignal(true), ui.NewSignal("")
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				var body func(func())
				if tc.body {
					body = func(confirm func()) { TextInput(value).OnSubmit(confirm).Label("Name").AutoFocus() }
				}
				DialogWith(open, DialogOpt{Title: "Confirmation", Description: tc.description, FocusInput: tc.body}, body)
			}, 700, 500)
			panel, _ := tt.Find("Confirmation")
			confirm, _ := tt.Find("Confirm")
			headerBottom := panel.Y + 1 + theme.Metrics.HeaderHeight
			if tc.body || tc.description != "" {
				if !pixelNear(tt, panel.X+20, headerBottom+.5, theme.Colors.Border.Over(theme.Colors.Raised), 1) {
					t.Fatal("missing title divider above the content")
				}
				return
			}
			if !pixelNear(tt, panel.X+20, headerBottom-1, theme.Colors.Raised, 0) || confirm.Y-headerBottom != theme.Space(1) {
				t.Fatalf("title-only dialog should have no divider or body gap: panel=%v, confirm=%v", panel, confirm)
			}
		})
	}
}

// TestDialogWith 验证对话框页脚、Enter 确认、Esc 取消、初始焦点和文案。
func TestDialogWith(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 每个场景用真实离屏输入驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"footer-labels-and-description", func(t *testing.T) {
			f := newDialogFixture(DialogOpt{Title: "Compact", Description: "Older turns are summarized."}, false, false)
			for _, want := range []string{"Compact", "Older turns are summarized.", "Cancel", "Confirm"} {
				if !f.tt.HasText(want) {
					t.Fatalf("missing %q in %q", want, f.tt.Texts())
				}
			}
			cancel, _ := f.tt.Find("Cancel")
			confirm, _ := f.tt.Find("Confirm")
			if confirm.X <= cancel.X {
				t.Fatalf("confirm %v should be right of cancel %v", confirm, cancel)
			}
			f.tt.SetLocale("zh-Hans")
			if !f.tt.HasText("取消") || !f.tt.HasText("确定") {
				t.Fatal(f.tt.Texts())
			}
		}},
		{"click-confirm-and-cancel", func(t *testing.T) {
			f := newDialogFixture(DialogOpt{Title: "Delete", ConfirmLabel: "Delete it", Danger: true}, false, false)
			f.tt.Click("Delete it")
			if f.confirmed != 1 || f.open.Peek() {
				t.Fatalf("confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
			f = newDialogFixture(DialogOpt{Title: "Delete"}, false, false)
			f.tt.Click("Cancel")
			if f.confirmed != 0 || f.open.Peek() {
				t.Fatalf("confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
		}},
		{"enter-confirms-from-single-line-input", func(t *testing.T) {
			f := newDialogFixture(DialogOpt{Title: "Rename", ConfirmLabel: "Save"}, true, false)
			if !f.tt.Focused("Title") {
				t.Fatal("first input did not take the initial focus")
			}
			f.tt.Type("New name")
			f.tt.Key(0, ui.KeyEnter)
			if f.confirmed != 1 || f.open.Peek() || f.title.Peek() != "New name" {
				t.Fatalf("confirmed=%d open=%v title=%q", f.confirmed, f.open.Peek(), f.title.Peek())
			}
		}},
		{"enter-in-text-area-inserts-newline", func(t *testing.T) {
			f := newDialogFixture(DialogOpt{Title: "Notes"}, false, true)
			f.tt.Type("a")
			f.tt.Key(0, ui.KeyEnter)
			f.tt.Type("b")
			if f.confirmed != 0 || !f.open.Peek() || f.notes.Peek() != "a\nb" {
				t.Fatalf("confirmed=%d open=%v notes=%q", f.confirmed, f.open.Peek(), f.notes.Peek())
			}
		}},
		{"escape-cancels", func(t *testing.T) {
			f := newDialogFixture(DialogOpt{Title: "Rename"}, true, false)
			f.tt.Key(0, ui.KeyEscape)
			if f.confirmed != 0 || f.open.Peek() {
				t.Fatalf("confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
		}},
		{"no-input-focuses-confirm-and-enter-confirms", func(t *testing.T) {
			f := newDialogFixture(DialogOpt{Title: "Delete", ConfirmLabel: "Delete it", Danger: true}, false, false)
			if !f.tt.Focused("Delete it") {
				t.Fatal("confirm button did not take the initial focus")
			}
			f.tt.Key(0, ui.KeyEnter)
			if f.confirmed != 1 || f.open.Peek() {
				t.Fatalf("confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
		}},
		{"enter-on-cancel-button-cancels", func(t *testing.T) {
			f := newDialogFixture(DialogOpt{Title: "Delete"}, false, false)
			f.tt.Key(0, ui.KeyTab)
			if !f.tt.Focused("Cancel") {
				t.Fatal("Tab did not reach Cancel")
			}
			f.tt.Key(0, ui.KeyEnter)
			if f.confirmed != 0 || f.open.Peek() {
				t.Fatalf("confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
		}},
		{"confirm-disabled-blocks-click-and-enter", func(t *testing.T) {
			disabled := ui.NewSignal(true)
			f := newDialogFixture(DialogOpt{Title: "Rename", ConfirmDisabled: disabled.Get}, true, false)
			f.tt.Click("Confirm")
			f.tt.Key(0, ui.KeyEnter)
			if f.confirmed != 0 || !f.open.Peek() {
				t.Fatalf("confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
			disabled.Set(false)
			f.tt.Frame()
			f.tt.Key(0, ui.KeyEnter)
			if f.confirmed != 1 || f.open.Peek() {
				t.Fatalf("after enabling: confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
		}},
		{"initial-focus-skips-tabs-and-takes-first-editable-input", func(t *testing.T) {
			f := newDialogTabsFixture(false)
			if f.tt.Focused("General") || f.tt.Focused("Advanced") {
				t.Fatal("initial focus is on a tab")
			}
			if !f.tt.Focused("Title") {
				t.Fatal("initial focus is not on the editable input")
			}
			f.tt.Type("ab")
			if f.title.Peek() != "providerab" {
				t.Fatalf("title=%q", f.title.Peek())
			}
		}},
		{"initial-focus-without-editable-input-is-confirm-without-ring", func(t *testing.T) {
			f := newDialogTabsFixture(true)
			f.tt.Advance(time.Second)
			if f.tt.Focused("General") || f.tt.Focused("Advanced") {
				t.Fatal("initial focus is on a tab")
			}
			if !f.tt.Focused("Confirm") {
				t.Fatal("initial focus is not on the confirm button")
			}
			if n := countColor(f.tt.Image(), OneLight().Colors.BorderFocused); n != 0 {
				t.Fatalf("%d focus ring pixels on open", n)
			}
			// Tab 到取消按钮时用悬停底色，不画额外边线。
			f.tt.Key(0, ui.KeyTab)
			cancel, _ := f.tt.Find("Cancel")
			if !f.tt.Focused("Cancel") || !pixelNear(f.tt, cancel.X+4, cancel.Y+cancel.H/2, OneLight().Colors.Hover, 2) {
				t.Fatal("focus fill missing after Tab")
			}
		}},
		{"enter-confirms-without-editable-input", func(t *testing.T) {
			f := newDialogTabsFixture(true)
			f.tt.Key(0, ui.KeyEnter)
			if f.confirmed != 1 || f.open.Peek() {
				t.Fatalf("confirmed=%d open=%v", f.confirmed, f.open.Peek())
			}
		}},
		{"header-extra-and-footer-stay-pinned-while-body-scrolls", func(t *testing.T) {
			open, tab := ui.NewSignal(true), ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				DialogWith(open, DialogOpt{
					Title: "Workspace",
					HeaderExtra: func() {
						Segmented(tab, []string{"General", "MCP"})
					},
				}, func(_ func()) {
					for i := 0; i < 30; i++ {
						ui.Text("row-item").Style(s.Height(28))
					}
				})
			}, 700, 420)
			tt.Frame()
			segBefore, ok := tt.Find("General")
			if !ok {
				t.Fatal("HeaderExtra missing")
			}
			confirmBefore, ok := tt.Find("Confirm")
			if !ok {
				t.Fatal("Confirm missing")
			}
			tt.Scroll(ui.Point{X: 350, Y: 220}, 0, 300)
			segAfter, _ := tt.Find("General")
			confirmAfter, _ := tt.Find("Confirm")
			if segAfter != segBefore || confirmAfter != confirmBefore {
				t.Fatalf("pinned controls moved: seg %v->%v confirm %v->%v", segBefore, segAfter, confirmBefore, confirmAfter)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestDialogWithSearchableSelect 验证对话框里带搜索的 Select：搜索框按 Enter 只选中并关闭下拉，Esc 只关闭下拉，都不确认或关闭对话框。
func TestDialogWithSearchableSelect(t *testing.T) {
	ui.TakeTurn(t)
	// 1. 每个用例打开对话框、展开下拉、输入过滤词后按给定的键。
	tests := []struct {
		name         string
		key          ui.Key
		wantValue    string
		wantDropdown bool
	}{
		{"enter-selects-match-keeps-dialog", ui.KeyEnter, "b", false},
		{"escape-closes-dropdown-only", ui.KeyEscape, "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			open, confirmed, value := ui.NewSignal(true), 0, ui.NewSignal("")
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				DialogWith(open, DialogOpt{Title: "Agent", OnConfirm: func() { confirmed++ }}, func(_ func()) {
					Select(value, SelectOpt{Label: "Agent", Searchable: true, SearchPlaceholder: "Find agent", Bordered: true, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}})
				})
			}, 700, 500)
			tt.Frame()
			tt.Click("Agent")
			if !tt.HasText("Find agent") {
				t.Fatal("dropdown did not open")
			}
			tt.Type("be")
			tt.Key(0, test.key)
			tt.Frame()
			dropdownOpen := tt.HasText("Find agent")
			if value.Peek() != test.wantValue || dropdownOpen != test.wantDropdown || confirmed != 0 || !open.Peek() {
				t.Fatalf("value=%q dropdown=%v confirmed=%d dialogOpen=%v", value.Peek(), dropdownOpen, confirmed, open.Peek())
			}
		})
	}
}

// dialogTabsFixture 是正文以页签开头的 DialogWith 夹具，在键盘聚焦可见时打开。
type dialogTabsFixture struct {
	open      *ui.Signal[bool]
	confirmed int
	title     *ui.Signal[string]
	tab       *ui.Signal[int]
	tt        *ui.Tester
}

// newDialogTabsFixture 先按一次 Tab 让键盘焦点可见，再打开对话框；readOnly 为真时正文只有只读输入。
func newDialogTabsFixture(readOnly bool) *dialogTabsFixture {
	f := &dialogTabsFixture{title: ui.NewSignal("provider"), tab: ui.NewSignal(0), open: ui.NewSignal(false)}
	f.tt = ui.NewTester(func() {
		ApplyTheme(OneLight())
		ui.Column().Style(s.Padding(16)).Children(func() { Button("Open") })
		DialogWith(f.open, DialogOpt{Title: "Settings", FocusInput: !readOnly, OnConfirm: func() { f.confirmed++ }}, func(confirm func()) {
			Tabs(f.tab, []string{"General", "Advanced"})
			input := TextInputWith(f.title, InputOpt{ReadOnly: readOnly})
			input.Label("Title")
			if !readOnly {
				input.OnSubmit(confirm).AutoFocus()
			}
		})
	}, 700, 500)
	f.tt.Key(0, ui.KeyTab)
	f.open.Set(true)
	f.tt.Frame()
	return f
}

// countColor 返回图像中恰好等于 c 的像素个数。
func countColor(img *image.RGBA, c s.Color) int {
	want, n := color.RGBA{c.R, c.G, c.B, c.A}, 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, y) == want {
				n++
			}
		}
	}
	return n
}

// TestDialogShadow 验证对话框和命令面板绘制各预设的对话框阴影，保留边框。
func TestDialogShadow(t *testing.T) {
	ui.TakeTurn(t)
	for _, tc := range []struct {
		style, palette string
		wantShadow     bool
	}{
		{"workbench", "one", false}, {"sharp", "stone", false}, {"floating", "crimson", true},
	} {
		t.Run(tc.palette, func(t *testing.T) {
			for _, component := range []struct {
				label string
				show  func(*ui.Signal[bool])
			}{
				{"Confirm action", func(open *ui.Signal[bool]) { DialogWith(open, DialogOpt{Title: "Confirm action"}, nil) }},
				{"Type a command…", func(open *ui.Signal[bool]) {
					CommandPalette(open, []Command{{ID: "one", Title: "New conversation"}}, nil)
				}},
			} {
				t.Run(component.label, func(t *testing.T) {
					theme, _ := BuildTheme(tc.style, tc.palette, false)
					theme.Colors.Border = s.Hex("#405060")
					open := ui.NewSignal(true)
					tt := ui.NewTester(func() {
						ApplyTheme(theme)
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")))
						component.show(open)
					}, 800, 520)
					panel, shown := tt.Find(component.label)
					if !shown || panel.W < 300 {
						t.Fatalf("missing panel: %v, labels: %v", panel, tt.Texts())
					}
					x, y := panel.X+panel.W/2, panel.Y+panel.H
					if !pixelNear(tt, x, y-.5, theme.Colors.Border, 1) || !pixelNear(tt, x, y-1.5, theme.Colors.Raised, 1) {
						t.Fatalf("panel bottom missing a 1pt border: %v", panel)
					}
					pixels := tt.Image()
					shaded, background := pixels.RGBAAt(int(x), int(y)+2), pixels.RGBAAt(10, int(y)+2)
					if (shaded != background) != tc.wantShadow {
						t.Fatalf("shadow %v vs backdrop %v, want shadow=%v", shaded, background, tc.wantShadow)
					}
				})
			}
		})
	}
}

// TestDialogDynamicInput 验证动态替换主输入时，焦点和回车仍交给新输入。
func TestDialogDynamicInput(t *testing.T) {
	ui.TakeTurn(t)
	for _, label := range []string{"Search", "Session ID"} {
		t.Run(label, func(t *testing.T) {
			open, manual := ui.NewSignal(true), ui.NewSignal(false)
			value := ui.NewSignal("")
			var submitted string
			tester := ui.NewTester(func() {
				DialogWith(open, DialogOpt{Title: "Import", FocusInput: true, OnConfirm: func() { submitted = value.Peek() }}, func(confirm func()) {
					ui.DynamicOn(manual.Get, func(isManual bool) {
						name := "Search"
						if isManual {
							name = "Session ID"
						}
						TextInput(value).OnSubmit(confirm).Label(name).AutoFocus()
					})
				})
			}, 600, 360)
			manual.Set(label == "Session ID")
			tester.Frame()
			if !tester.Focused(label) {
				t.Fatalf("%s did not receive focus", label)
			}
			tester.Type("target")
			tester.Key(0, ui.KeyEnter)
			if open.Peek() || submitted != "target" {
				t.Fatalf("Enter did not submit current input: %q", submitted)
			}
		})
	}
}

// TestDialogMotion 验证弹窗遮罩进退时连续变化，关闭立即归还输入。
func TestDialogMotion(t *testing.T) {
	for _, id := range []string{"workbench", "sharp"} {
		theme, _ := BuildTheme(id, "one", false)
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() { ApplyTheme(theme); Dialog(open, "Motion", func() { ui.Text("Body") }) }, 700, 460)
		base := tt.Image().RGBAAt(8, 8).R
		open.Set(true)
		tt.Frame()
		enter := tt.Image().RGBAAt(8, 8).R
		tt.Advance(time.Second)
		full := tt.Image().RGBAAt(8, 8).R
		open.Set(false)
		tt.Frame()
		exit := tt.Image().RGBAAt(8, 8).R
		tt.Advance(time.Second)
		end := tt.Image().RGBAAt(8, 8).R
		tt.Close()
		if enter <= full || exit >= base || end != base {
			t.Errorf("%s backdrop %d/%d/%d/%d/%d", id, base, enter, full, exit, end)
		}
	}
}

// TestDynamicOverlays 验证每次打开只求值一次，关闭后视觉快照保持到退场结束。
func TestDynamicOverlays(t *testing.T) {
	for _, kind := range []string{"dialog", "command"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			name := "First"
			builds := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				if kind == "dialog" {
					DialogDynamic(open, func() DialogOpt { builds++; return DialogOpt{Title: name, ConfirmLabel: "Confirm " + name} }, func(func()) { ui.Text("Body " + name) })
				} else {
					CommandPaletteDynamic(open, func() []Command { builds++; return []Command{{ID: name, Title: name}} }, nil)
				}
			}, 700, 500)
			defer tt.Close()
			if builds != 0 {
				t.Fatal(builds)
			}
			for i, label := range []string{"First", "Second"} {
				name = label
				open.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				r, ok := tt.Find(label)
				if !ok || builds != i+1 {
					t.Fatalf("label=%s builds=%d texts=%v", label, builds, tt.Texts())
				}
				name = ""
				open.Set(false)
				tt.Frame()
				im := tt.Image()
				dark := 0
				low := uint8(255)
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						low = min(low, im.RGBAAt(x, y).R)
						if im.RGBAAt(x, y).R < 170 {
							dark++
						}
					}
				}
				if dark == 0 {
					t.Errorf("content disappeared during exit: low=%v rect=%v", low, r)
				}
				tt.Advance(time.Second)
				if tt.HasText(label) {
					t.Error("still open")
				}
			}
		})
	}
}

// TestResponsiveDialog 验证表单和列表共用标题左线，窄屏页脚避开安全区。
func TestResponsiveDialog(t *testing.T) {
	for _, w := range []float32{390, 800} {
		for _, kind := range []DialogBodyKind{DialogBodyForm, DialogBodyList} {
			open := ui.NewSignal(false)
			var body ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				Dialog(open, "Title", func() {
					if kind == DialogBodyList {
						body = ListRow(ListRowOpt{Title: "Server", Dialog: true, Buttons: []IconAction{{Icon: IconEllipsis, Label: "Manage"}}})
					} else {
						body = ui.Text("Server")
					}
				}, DialogOpt{Body: kind, FooterStart: func() { Button("Add") }})
			}, w, 844)
			defer tt.Close()
			tt.SetInsets(40, 0, 34, 0)
			open.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			add, ok := tt.Find("Add")
			offset := float32(28)
			if w < 500 {
				title, _ := tt.Find("Title")
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				if !pixelNear(tt, 8, title.Center().Y, theme.Colors.Raised, 1) {
					t.Error("header fill")
				}
			}
			if w > 500 {
				offset = 12 + (w-dialogWidth)/2 + 1
			}
			x := body.Bounds().X
			if kind == DialogBodyList {
				x += 12
				action, found := tt.Find("Manage")
				want := w - offset - 22
				if w < 500 {
					want = w - 38
				}
				if !found || action.W != 44 || action.Center().X != want {
					t.Errorf("width=%g action=%v", w, action)
				}
			}
			if !ok || x != offset || add.X != offset || w < 500 && abs(int(add.Y+add.H-798)) > 1 || w > 500 && add.Y > 650 {
				t.Errorf("width=%g kind=%v x=%g expected=%g add=%v", w, kind, x, offset, add)
			}
		}
	}
}

// TestSheetFilterResults 检查底部面板和窄屏弹窗筛选后的搜索间距和页脚位置。
func TestSheetFilterResults(t *testing.T) {
	ui.TakeTurn(t)
	for _, name := range []string{"sheet", "dialog"} {
		t.Run(name, func(t *testing.T) {
			// 1. 搜索框分别放在滚动正文和固定标题区。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			query, open := ui.NewSignal(""), ui.NewSignal(true)
			options := []SelectOption{{Label: "Keep", Value: "keep"}}
			for range 18 {
				options = append(options, SelectOption{Label: "Other", Value: "other"})
			}
			search := func() { SheetSearch(query, SearchFieldOpt{Placeholder: "Filter"}) }
			list := func() { SelectOptions(SelectOptionsOpt{Options: options, Query: query.Get}) }
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				if name == "dialog" {
					Dialog(open, "Servers", list, DialogOpt{Body: DialogBodyList, HeaderExtra: search, FooterStart: func() { Button("Add") }})
					return
				}
				BottomSheet(open, "Servers", func() { search(); list() })
			}, 390, 844)
			defer tt.Close()
			tt.Advance(time.Second)
			input, _ := tt.Find("Filter")
			first, _ := tt.Find("Keep")
			footer, _ := tt.Find("Add")
			// 2. 只剩一个选项时，搜索框和结果一起移动，页脚留在底部。
			query.Set("keep")
			for frame := range 4 {
				tt.Frame()
				field, hasField := tt.Find("Filter")
				result, hasResult := tt.Find("Keep")
				delta := (result.Y - field.Y) - (first.Y - input.Y)
				if !hasField || !hasResult || tt.HasExactText("Other") || delta < -1 || delta > 1 || frame > 1 && field.Y <= input.Y {
					t.Fatalf("frame=%d filter=%v result=%v initial=%v %v", frame, field, result, input, first)
				}
				if name == "dialog" && frame > 1 {
					if add, ok := tt.Find("Add"); !ok || add.Y < footer.Y-1 || add.Y > footer.Y+1 {
						t.Fatalf("frame=%d footer=%v want=%v", frame, add, footer)
					}
				}
			}
		})
	}
}

// TestDialogTouchFocus 普通筛选等待点按，显式搜索直接进入编辑。
func TestDialogTouchFocus(t *testing.T) {
	ui.TakeTurn(t)
	for _, width := range []float32{390, 1024} {
		for _, search := range []bool{false, true} {
			// 1. 手机底部面板和平板居中弹窗使用相同的初始焦点规则。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Dialog(ui.NewSignal(true), "Options", func() { SearchField(ui.NewSignal(""), SearchFieldOpt{Placeholder: "Filter", FocusOnOpen: search}) })
			}, width, 844)
			tt.Advance(time.Second)
			if active, _ := tt.TextInputActive(); active != search || tt.Focused("Filter") != search {
				t.Errorf("width=%g search=%t active=%t", width, search, active)
			}
			tt.Close()
		}
	}
}

func TestNarrowDesktopDialogRestoresInputFocus(t *testing.T) {
	for _, closeKey := range []bool{false, true} {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			ui.TextInput(ui.NewSignal("draft")).Label("Draft")
			Dialog(open, "Options", func() { Button("Done").OnClick(func() { open.Set(false) }) })
		}, 390, 600)
		defer tt.Close()
		if err := tt.Click("Draft"); err != nil || !tt.Focused("Draft") {
			t.Fatalf("draft focus before open: %v", err)
		}
		open.Set(true)
		tt.Advance(time.Second)
		if closeKey {
			tt.Key(0, ui.KeyEscape)
		} else if err := tt.Click("Done"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if open.Peek() || !tt.Focused("Draft") {
			t.Errorf("closeKey=%t: dialog open=%t, draft focused=%t", closeKey, open.Peek(), tt.Focused("Draft"))
		}
	}
}

// TestNarrowDialogLongText 验证长标题换行，说明可滚动，页脚固定且可点击。
func TestNarrowDialogLongText(t *testing.T) {
	const title = "Confirm removal of all previously saved connections to the selected workspace"
	for _, width := range []float32{320, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			const height = 844
			confirmed := false
			description := strings.Repeat("The change will remove this connection and settings from all devices. ", 48)
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				DialogWith(ui.NewSignal(true), DialogOpt{Title: title, Description: description, ConfirmLabel: "Remove", OnConfirm: func() { confirmed = true }}, func(func()) { ui.Text("End of description") })
			}, width, height)
			defer tt.Close()
			tt.SetInsets(0, 0, 34, 0)
			tt.Advance(time.Second)
			caption, ok := tt.Find(title)
			message, hasDescription := tt.Find(description)
			button, found := tt.AccessByRole(ui.RoleButton, "Remove")
			if !ok || !hasDescription || !found || caption.H <= theme.Typography.UILineHeight || caption.X+caption.W > width || button.Bounds.Y+button.Bounds.H > height-34 {
				t.Fatalf("title=%v description=%v confirm=%v", caption, message, button.Bounds)
			}
			tt.Scroll(ui.Point{X: width / 2, Y: (caption.Y + caption.H + button.Bounds.Y) / 2}, 0, 5000)
			after, ok := tt.AccessByRole(ui.RoleButton, "Remove")
			scrolled, _ := tt.Find(description)
			if !ok || math.Abs(float64(after.Bounds.Y-button.Bounds.Y)) > 1 || scrolled.Y >= message.Y {
				t.Fatalf("confirmation moved after scrolling %v -> %v; description moved %v -> %v", button.Bounds, after.Bounds, message, scrolled)
			}
			tt.ClickAt(button.Bounds.Center())
			if !confirmed {
				t.Fatal("confirmation button not clickable")
			}
		})
	}
}
