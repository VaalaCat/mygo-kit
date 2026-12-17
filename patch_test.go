package kit

import (
	"testing"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestPatchLines 验证未知行号不补造，复制保留原始片段。
func TestPatchLines(t *testing.T) {
	// 1. 省略行号与明确行号分别渲染，正文仍可读取。
	original := "*** Begin Patch\n-old\n+new\n*** End Patch\n"
	number := 42
	lines := []PatchLine{{Kind: PatchDeleted, Text: "old"}, {Kind: PatchAdded, Text: "new", NewLine: &number}}

	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		PatchLines(lines, PatchOpt{Source: original, CopyLabel: "Copy patch"}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 500, 300)
	tt.Click("Copy patch")
	if tt.Clipboard() != original {
		t.Fatalf("copy changed: %q", tt.Clipboard())
	}
	if !tt.HasText("42") || !tt.HasText("new") {
		t.Fatal(tt.Texts())
	}
}

// TestPatchSharedSelection 验证可见多行可以拖选，行号和装饰符不混入正文。
func TestPatchSharedSelection(t *testing.T) {
	// 1. 共享选区只复制实际正文，不伪造原始补丁符号。

	lines := []PatchLine{{Kind: PatchDeleted, Text: "alpha"}, {Kind: PatchAdded, Text: "beta"}, {Kind: PatchContext, Text: "gamma"}}
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		PatchLines(lines, PatchOpt{}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 400, 240)
	a, _ := tt.Find("alpha")
	b, _ := tt.Find("gamma")
	tt.Press(ui.Point{X: a.X, Y: a.Y + a.H/2}, 0)
	tt.MoveTo(ui.Point{X: b.X + b.W, Y: b.Y + b.H/2})
	tt.Release(ui.Point{X: b.X + b.W, Y: b.Y + b.H/2})
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "alpha\nbeta\ngamma" {
		t.Fatalf("selection=%q", tt.Clipboard())
	}
}

// TestPatchSourceSignal 检查替换补丁后展示与复制使用同一份原文。
func TestPatchSourceSignal(t *testing.T) {
	source := ui.NewSignal("before")
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		ui.Dynamic(func() {
			value := source.Get()
			PatchLines([]PatchLine{{Kind: PatchAdded, Text: value}}, PatchOpt{Source: "+" + value, CopyLabel: "Copy patch"}).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, 400, 240)
	defer tt.Close()
	source.Set("after")
	tt.Frame()
	if err := tt.Click("Copy patch"); err != nil || tt.Clipboard() != "+after" || !tt.HasText("after") || tt.HasText("before") {
		t.Fatalf("patch=%q, text=%q, err=%v", tt.Clipboard(), tt.Texts(), err)
	}
}

// TestTouchPatchGutter 验证触控补丁未提供行号时不预留空列，增删行左缘带颜色标识。
func TestTouchPatchGutter(t *testing.T) {
	for _, dark := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			PatchLines([]PatchLine{{Kind: PatchDeleted, Text: "old"}, {Kind: PatchAdded, Text: "new"}}, PatchOpt{}).Style(s.Width(s.Fill), s.Height(s.Fill))
		}, 390, 300)
		defer tt.Close()
		for _, tc := range []struct {
			label string
			ink   s.Color
		}{{"old", theme.Colors.Danger}, {"new", theme.Colors.Success}} {
			r, ok := tt.Find(tc.label)
			if !ok || r.X > 36 || !pixelNear(tt, 2, r.Center().Y, tc.ink, 1) {
				t.Fatalf("dark=%v %s: %v", dark, tc.label, r)
			}
		}
	}
}

// TestEmbeddedPatchHeight 验证文件名和一行变更不为隐藏的头尾预留高度。
func TestEmbeddedPatchHeight(t *testing.T) {
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		ActivityCard(ui.NewSignal(true), ActivityCardOpt{Title: "Edit", Tool: &ActivityTool{Output: func() {
			PatchLines([]PatchLine{{Kind: PatchHeader, Text: "header"}, {Kind: PatchAdded, Text: "value"}, {Kind: PatchContext, Text: ""}}, PatchOpt{Embedded: true, Title: "app.go", MaxHeight: 360}).Label("Patch view")
		}}}, nil, nil)
	}, 390, 400)
	defer tt.Close()
	r, _ := tt.Find("Patch view")
	if r.H != 64 || tt.HasText("header") || !tt.HasText("value") {
		t.Fatalf("rect=%v texts=%v", r, tt.Texts())
	}
}
