package kit

import (
	"image/color"
	"testing"

	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/VaalaCat/mygo/ui/editor"
)

// TestDiff 验证统一与并排差异使用原生比较结果。
func TestDiff(t *testing.T) {
	// 1. 文本差异保持真实的增删计数和行号布局。
	for _, layout := range []editor.DiffLayout{editor.DiffUnified, editor.DiffSplit} {
		state := editor.DiffState{Old: editor.NewBuffer("one\ntwo\n"), New: editor.NewBuffer("one\nthree\n"), Layout: layout, ExpandUnchanged: true}
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			Diff(&state, DiffOpt{}).Style(style.Width(style.Fill), style.Height(style.Fill))
		}, 600, 300)
		added, deleted := state.Stats()
		if added != 1 || deleted != 1 {
			t.Fatalf("stats=%d,%d", added, deleted)
		}
		if tt.Image().Bounds().Dx() != 600 {
			t.Fatal("no frame")
		}
	}
}

// TestDiffAdaptiveEmbedded 调整面板宽度，检查实际栏位、原有选区和嵌入外观。
func TestDiffAdaptiveEmbedded(t *testing.T) {
	theme := OneLight()
	state := editor.DiffState{
		Old: editor.NewBuffer("previous value\n"),
		New: editor.NewBuffer("updated value\n"),
	}
	width := ui.NewSignal[float32](workspaceNarrowWidth + 40)
	var source ui.Element
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Background(theme.Colors.Panel)).Children(func() {
			ui.Column().Style(style.Width(width.Get), style.Height(120)).Children(func() {
				source = Diff(&state, DiffOpt{Adaptive: true, Embedded: true})
			})
		})
	}, 1100, 200)
	defer tt.Close()

	// 1. 选中右栏正文，随后只调整面板宽度。
	newPane, ok := tt.Find("New text")
	if !ok {
		t.Fatal("missing new pane")
	}
	from := ui.Point{X: newPane.X + 62, Y: newPane.Y + 8}
	to := ui.Point{X: from.X + 30, Y: from.Y}
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Release(to)
	selections, _ := state.ActiveSelections()
	if len(selections) != 1 || selections[0].Empty() {
		t.Fatalf("missing initial selection: %v", selections)
	}
	selection := selections[0]
	originalSource := source

	// 2. 核对断点两侧的栏位、选区和直角边缘。
	for _, tc := range []struct {
		name  string
		width float32
		split bool
	}{
		{"narrow", workspaceNarrowWidth - 1, false},
		{"narrower", workspaceNarrowWidth - 100, false},
		{"split", workspaceNarrowWidth, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			width.Set(tc.width)
			tt.Frame()
			tt.Frame()
			oldPane, hasOld := tt.Find("Old text")
			newPane, hasNew := tt.Find("New text")
			if !hasNew || hasOld != tc.split || tc.split && oldPane.X >= newPane.X || !tc.split && newPane.W != tc.width {
				t.Fatalf("width=%v old=%v (%v) new=%v (%v)", tc.width, oldPane, hasOld, newPane, hasNew)
			}
			bounds := source.Bounds()
			if source != originalSource || bounds != (ui.Rect{X: 16, Y: 16, W: tc.width, H: 120}) {
				t.Fatalf("diff container was replaced or did not fill the pane: %v", bounds)
			}
			selections, side := state.ActiveSelections()
			if len(selections) != 1 || selections[0] != selection || side != editor.DiffNew {
				t.Fatalf("selection changed across layouts: %v on %v", selections, side)
			}
			frame := tt.Image()
			canvas := theme.Colors.Canvas
			want := color.RGBA{R: canvas.R, G: canvas.G, B: canvas.B, A: canvas.A}
			for _, x := range []int{16, 16 + int(tc.width) - 1} {
				if got := frame.RGBAAt(x, 135); got != want {
					t.Errorf("corner at x=%d: got %v, want %v", x, got, want)
				}
			}
		})
	}
}

// TestDiffAdaptiveFocus 检查单双栏切换时键盘焦点留在新文本或外部输入框。
func TestDiffAdaptiveFocus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to float32
		focused  string
	}{
		{"unified-to-split", workspaceNarrowWidth - 1, workspaceNarrowWidth, "New text"},
		{"split-to-unified", workspaceNarrowWidth, workspaceNarrowWidth - 1, "New text"},
		{"external-input", workspaceNarrowWidth - 1, workspaceNarrowWidth, "Search"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := editor.DiffState{Old: editor.NewBuffer("previous\n"), New: editor.NewBuffer("updated\n")}
			width := ui.NewSignal(tc.from)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.TextInput(ui.NewSignal("")).Label("Search")
				ui.Column().Style(style.Width(width.Get), style.Height(120)).Children(func() {
					Diff(&state, DiffOpt{Adaptive: true, Embedded: true})
				})
			}, 1100, 200)
			defer tt.Close()
			tt.Frame()

			// 1. 聚焦原视图，然后只调整 Diff 面板的宽度。
			if err := tt.Click(tc.focused); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused(tc.focused) {
				t.Fatalf("before resize: %q is not focused", tc.focused)
			}
			width.Set(tc.to)
			tt.Frame()
			tt.Frame()

			// 2. 验证栏位已经切换，键盘仍归原来的控件。
			if _, hasOld := tt.Find("Old text"); hasOld != (tc.to >= workspaceNarrowWidth) {
				t.Fatal("layout did not switch")
			}
			if !tt.Focused(tc.focused) {
				t.Fatalf("after resize: %q is not focused (old text focused: %v)", tc.focused, tt.Focused("Old text"))
			}
		})
	}
}

// TestCodeEditorAndDiffSurface 检查代码字体、编辑区和差异区的共享配色。
func TestCodeEditorAndDiffSurface(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme Theme
	}{{"light", OneLight()}, {"dark", OneDark()}} {
		t.Run(tc.name, func(t *testing.T) {
			state := editor.State{Buffer: editor.NewBuffer("package demo\n")}
			diffState := editor.DiffState{Old: state.Buffer, New: editor.NewBuffer("package other\n")}
			var editorView, diffView ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(tc.theme)
				ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					ui.Column().Style(style.Width(320), style.Height(style.Fill)).Children(func() { editorView = CodeEditor(&state) })
					diffView = Diff(&diffState, DiffOpt{}).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
			}, 640, 160)
			defer tt.Close()
			wantFont := editor.Font{Family: tc.theme.Typography.MonoFont, Size: tc.theme.Typography.CodeSize}
			if state.Font != wantFont || diffState.Font != wantFont {
				t.Fatalf("editor font=%v diff font=%v, want %v", state.Font, diffState.Font, wantFont)
			}
			if bounds := editorView.Bounds(); bounds.W != 320 || bounds.H != 160 {
				t.Fatalf("editor does not fill its pane: %v", bounds)
			}
			im := tt.Image()
			want := tc.theme.Colors.TabActive
			for _, view := range []ui.Element{editorView, diffView} {
				for _, x := range []int{12, 96, 240} {
					got := im.RGBAAt(int(view.Bounds().X)+x, 128)
					if got.R != want.R || got.G != want.G || got.B != want.B {
						t.Errorf("view at %v x=%d got %v, want %v", view.Bounds(), x, got, want)
					}
				}
			}
		})
	}
}

// TestDiffThemeSwitch 检查同一 Diff 在切换预设后重画正文和增删底色。
func TestDiffThemeSwitch(t *testing.T) {
	for _, dark := range []bool{false, true} {
		state := editor.DiffState{Old: editor.NewBuffer("before\n"), New: editor.NewBuffer("after\n"), Layout: editor.DiffSplit, ExpandUnchanged: true}
		theme := OneLight()
		if dark {
			theme = OneDark()
		}
		preset := ui.NewSignal(theme)
		tt := ui.NewTester(func() {
			Themed(preset.Get, func() { Diff(&state, DiffOpt{}).Style(style.Width(style.Fill), style.Height(style.Fill)) })
		}, 420, 100)
		original := tt.Image()
		for _, ids := range [][2]string{{"workbench", "gruvbox"}, {"workbench", "tokyo-night"}} {
			theme, _ = BuildTheme(ids[0], ids[1], dark)
			preset.Set(theme)
			tt.Frame()
			img := tt.Image()
			editorColor := theme.Colors.Canvas
			want := color.RGBA{R: editorColor.R, G: editorColor.G, B: editorColor.B, A: editorColor.A}
			if img.At(140, 80) != want || img.At(330, 80) != want {
				t.Fatalf("%s dark=%v: editor surface not applied", ids[1], dark)
			}
			deleted, added := img.At(140, 9), img.At(330, 9)
			if deleted == original.At(140, 9) || added == original.At(330, 9) || deleted == added || added == img.At(330, 80) || deleted == img.At(140, 80) {
				t.Errorf("%s dark=%v: missing independent changed tints: deleted=%v added=%v editor=%v", ids[1], dark, deleted, added, img.At(330, 80))
			}
		}
	}
}

// TestDiffCommentSelection 检查评论使用的两侧选区、释放位置和焦点恢复。
func TestDiffCommentSelection(t *testing.T) {
	for _, side := range []editor.DiffSide{editor.DiffOld, editor.DiffNew} {
		state := editor.DiffState{Old: editor.NewBuffer("abcdefghijklmnopqrstuvwxyz\n"), New: editor.NewBuffer("ABCDEFGHIJKLMNOPQRSTUVWXYZ\n"), Layout: editor.DiffSplit, LineSelection: true, ExpandUnchanged: true}
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			Diff(&state, DiffOpt{}).Style(style.Width(style.Fill), style.Height(style.Fill))
		}, 800, 240)
		start := ui.Point{X: float32(side)*400 + 90, Y: 9}
		end := ui.Point{X: start.X + 32, Y: start.Y}
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.Release(end)
		selected, gotSide := state.ActiveSelections()
		geometry := state.SelectionGeometry()
		if gotSide != side || len(selected) != 1 || selected[0].Empty() || !geometry.Released || geometry.Release != end || geometry.Caret.H <= 0 {
			t.Fatalf("side=%v selected=%v geometry=%+v", gotSide, selected, geometry)
		}
		state.Focus()
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyC)
		if tt.Clipboard() == "" {
			t.Fatal("selection lost on focus")
		}
		tt.Close()
	}
}
