package kit

import (
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestAdaptivePopover 验证窗口宽度、触控、锚点位置和软键盘变化时的输入状态。
func TestAdaptivePopover(t *testing.T) {
	const title, label = "Link destination", "Destination"
	const offset float32 = 12
	for _, tc := range []struct {
		name                         string
		width, sheetBelow            float32
		touch, sheetOnTouch, useRect bool
		wantSheet                    bool
	}{
		{name: "wide-element", width: 1000},
		{name: "wide-window-rect", width: 1000, useRect: true},
		{name: "narrow", width: 720, wantSheet: true},
		{name: "custom-breakpoint", width: 720, sheetBelow: 700},
		{name: "wide-touch-sheet", width: 1000, touch: true, sheetOnTouch: true, wantSheet: true},
		{name: "wide-touch-popover", width: 1000, touch: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			anchorRect := ui.NewSignal(ui.Rect{X: 275, Y: 115, W: 32, H: 24})
			var anchor, panel ui.Element
			var highlight *ui.Signal[ui.Element]
			var draft *ui.Signal[string]
			var bodyCount int
			var sheet bool
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				ui.Box().Style(s.Padding(60, 100)).Children(func() {
					opt := AdaptivePopoverOpt{Placement: ui.Placement{Side: ui.SideRight, Offset: offset}, Title: title, SheetBelow: tc.sheetBelow, SheetOnTouch: tc.sheetOnTouch}
					if tc.useRect {
						opt.AnchorRect = anchorRect.Get
					} else {
						anchor = ui.Box().Style(s.Width(60), s.Height(30))
						opt.Anchor = anchor
					}
					AdaptivePopover(open, opt, func(isSheet bool, p ui.Element, h *ui.Signal[ui.Element]) {
						bodyCount++
						sheet, panel, highlight = isSheet, p, h
						draft = ui.NewSignal("")
						ui.TextInput(draft).Label(label).Style(s.Width(165))
					})
				})
			}, tc.width, 640)
			defer tt.Close()

			// 1. 打开后检查面板形态、回调参数和实际定位。
			open.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			if bodyCount != 1 || sheet != tc.wantSheet || (panel == (ui.Element{})) != sheet || (highlight == nil) != sheet {
				t.Fatalf("正文构造 %d 次，Sheet = %v，panel = %v，高亮 = %v", bodyCount, sheet, panel.Bounds(), highlight != nil)
			}
			if sheet {
				if _, ok := tt.Find(title); !ok {
					t.Fatal("底部面板未显示标题")
				}
			} else {
				anchorBounds := anchor.Bounds()
				if tc.useRect {
					anchorBounds = anchorRect.Peek()
				}
				if bounds := panel.Bounds(); bounds.X != anchorBounds.X+anchorBounds.W+offset || bounds.Y != anchorBounds.Y {
					t.Fatalf("浮层 %v 未定位在锚点 %v 的右侧", bounds, anchorBounds)
				}
			}

			// 2. 正在编辑时改变软键盘高度，再继续输入。
			if err := tt.Focus(label); err != nil {
				t.Fatal(err)
			}
			tt.Type("before")
			for _, keyboardHeight := range []float32{180, 260, 0} {
				tt.SetInsets(0, 0, keyboardHeight, 0)
				tt.Advance(time.Second)
				if bodyCount != 1 || !tt.Focused(label) {
					t.Fatalf("键盘高度 %v：正文构造 %d 次，聚焦 = %v", keyboardHeight, bodyCount, tt.Focused(label))
				}
			}
			tt.Type(" after")
			if got := draft.Peek(); got != "before after" {
				t.Fatalf("键盘变化后的正文 = %q", got)
			}
		})
	}
}

// TestAdaptivePopoverContentStart 验证文字对齐时边框向左让出 8pt，靠窗时改对齐边框。
func TestAdaptivePopoverContentStart(t *testing.T) {
	for _, tc := range []struct {
		name            string
		anchorX, panelX float32
	}{
		{"text start", 24, 16}, {"near window edge", 10, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var panel, text ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{})
				ApplyTheme(theme)
				AdaptivePopover(open, AdaptivePopoverOpt{
					AnchorRect:        func() ui.Rect { return ui.Rect{X: tc.anchorX, Y: 140, W: 4, H: 24} },
					AlignContentStart: true,
					Placement:         ui.Placement{Side: ui.SideTop, Align: s.Start},
				}, func(_ bool, p ui.Element, _ *ui.Signal[ui.Element]) {
					panel = p
					panel.Children(func() { text = ui.Text("comment") })
				})
			}, 900, 420)
			defer tt.Close()
			tt.Advance(time.Second)
			if bounds := panel.Bounds(); bounds.X != tc.panelX || text.Bounds().X-bounds.X != 8 {
				t.Fatalf("panel=%v, text=%v", bounds, text.Bounds())
			}
		})
	}
}
