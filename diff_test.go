package kit

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"testing"
)

// TestDiff 验证统一与并排差异使用原生比较结果。
func TestDiff(t *testing.T) {
	// 1. 文本差异保持真实的增删计数和行号布局。
	for _, layout := range []editor.DiffLayout{editor.DiffUnified, editor.DiffSplit} {
		state := editor.DiffState{Old: editor.NewBuffer("one\ntwo\n"), New: editor.NewBuffer("one\nthree\n"), Layout: layout, ExpandUnchanged: true}
		tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, OneLight()); Diff(c, &state).Fill() }, 600, 300)
		added, deleted := state.Stats()
		if added != 1 || deleted != 1 {
			t.Fatalf("stats=%d,%d", added, deleted)
		}
		if tt.Image().Bounds().Dx() != 600 {
			t.Fatal("no frame")
		}
	}
}

// TestEditorSurface 检查编辑器和并排 diff 的行号槽、空白正文与激活标签属于同一表面。
func TestEditorSurface(t *testing.T) {
	for _, theme := range []Theme{OneLight(), OneDark()} {
		for _, diff := range []bool{false, true} {
			s := editor.State{Buffer: editor.NewBuffer("package demo\n")}
			ds := editor.DiffState{Old: s.Buffer, New: editor.NewBuffer("package other\n")}
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, theme)
				if diff {
					Diff(c, &ds).Fill()
				} else {
					s.Theme = CodeTheme(c)
					editor.View(c, &s).Fill()
				}
			}, 320, 160)
			im := tt.Image()
			want := theme.Colors.TabActive
			for _, x := range []int{12, 96, 240} {
				got := im.RGBAAt(x, 128)
				if got.R != want.R || got.G != want.G || got.B != want.B {
					t.Errorf("diff=%t x=%d got %v, want %v", diff, x, got, want)
				}
			}
		}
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
		tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, theme); Diff(c, &state).Fill() }, 420, 100)
		original := tt.Image()
		for _, ids := range [][2]string{{"workbench", "gruvbox"}, {"workbench", "tokyo-night"}} {
			theme, _ = BuildTheme(ids[0], ids[1], dark)
			tt.Frame()
			if !pixelNear(tt, 140, 80, theme.Colors.Editor, 0) || !pixelNear(tt, 330, 80, theme.Colors.Editor, 0) {
				t.Fatalf("%s dark=%v: editor surface not applied", ids[1], dark)
			}
			img := tt.Image()
			deleted, added := img.RGBAAt(140, 9), img.RGBAAt(330, 9)
			if deleted == original.RGBAAt(140, 9) || added == original.RGBAAt(330, 9) || deleted == added || added == img.RGBAAt(330, 80) || deleted == img.RGBAAt(140, 80) {
				t.Errorf("%s dark=%v: missing independent changed tints: deleted=%v added=%v editor=%v", ids[1], dark, deleted, added, img.RGBAAt(330, 80))
			}
		}
	}
}
