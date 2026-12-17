package kit

import (
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestSelectionAction 验证选区按钮的显示、定位、关闭和触发参数。
func TestSelectionAction(t *testing.T) {
	const label = "Quote selection"
	release := ui.Point{X: 170, Y: 130}
	for _, tc := range []struct {
		name string
		run  func(*testing.T, *ui.Tester, *ui.Signal[int], *ui.Signal[ui.SelectionGeometry], *ui.Signal[ui.Rect], func()) (ui.Point, ui.Rect)
	}{
		{"drag-release-click", func(t *testing.T, tt *ui.Tester, _ *ui.Signal[int], geometry *ui.Signal[ui.SelectionGeometry], _ *ui.Signal[ui.Rect], _ func()) (ui.Point, ui.Rect) {
			geometry.Set(ui.SelectionGeometry{Dragging: true, Caret: ui.Rect{X: 170, Y: 110, H: 20}})
			selectionActionButton(t, tt, label, false)
			geometry.Set(ui.SelectionGeometry{Released: true, Release: release})
			button := selectionActionButton(t, tt, label, true)
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			selectionActionButton(t, tt, label, false)
			return release, button
		}},
		{"escape-until-new-selection", func(t *testing.T, tt *ui.Tester, key *ui.Signal[int], geometry *ui.Signal[ui.SelectionGeometry], _ *ui.Signal[ui.Rect], activate func()) (ui.Point, ui.Rect) {
			selectionActionButton(t, tt, label, true)
			tt.Key(0, ui.KeyEscape)
			selectionActionButton(t, tt, label, false)
			point := ui.Point{X: 210, Y: 144}
			geometry.Set(ui.SelectionGeometry{Released: true, Release: point})
			selectionActionButton(t, tt, label, false)
			key.Set(2)
			selectionActionButton(t, tt, label, true)
			activate()
			return point, ui.Rect{}
		}},
		{"context-menu", func(t *testing.T, tt *ui.Tester, _ *ui.Signal[int], _ *ui.Signal[ui.SelectionGeometry], _ *ui.Signal[ui.Rect], activate func()) (ui.Point, ui.Rect) {
			selectionActionButton(t, tt, label, true)
			activate()
			selectionActionButton(t, tt, label, false)
			return release, ui.Rect{}
		}},
		{"viewport-clipping-and-caret", func(t *testing.T, tt *ui.Tester, _ *ui.Signal[int], geometry *ui.Signal[ui.SelectionGeometry], viewport *ui.Signal[ui.Rect], _ func()) (ui.Point, ui.Rect) {
			viewport.Set(ui.Rect{X: 140, Y: 100, W: 160, H: 120})
			geometry.Set(ui.SelectionGeometry{Released: true, Release: ui.Point{X: 140, Y: 220}})
			clippedButton := selectionActionButton(t, tt, label, true)
			if err := tt.Focus(label); err != nil {
				t.Fatal(err)
			}
			geometry.Set(ui.SelectionGeometry{Released: true, Release: ui.Point{X: 90, Y: 260}})
			if button := selectionActionButton(t, tt, label, true); button != clippedButton || !tt.Focused(label) {
				t.Fatalf("裁剪后按钮 = %v, 聚焦 = %v；应保留已聚焦按钮 %v", button, tt.Focused(label), clippedButton)
			}
			viewport.Set(ui.Rect{X: 500, Y: 100, W: 160, H: 120})
			selectionActionButton(t, tt, label, false)
			viewport.Set(ui.Rect{X: 140, Y: 100, W: 160, H: 120})
			geometry.Set(ui.SelectionGeometry{Caret: ui.Rect{X: 165, Y: 130, H: 20}})
			button := selectionActionButton(t, tt, label, true)
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			return ui.Point{X: 165, Y: 150}, button
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := ui.NewSignal(1)
			geometry := ui.NewSignal(ui.SelectionGeometry{Released: true, Release: release})
			viewport := ui.NewSignal(ui.Rect{X: 120, Y: 70, W: 360, H: 280})
			var activate func()
			var origin ui.Point
			var button ui.Rect
			calls := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Box().Style(s.Padding(60, 100)).Children(func() {
					source := ui.Box().Style(s.Width(380), s.Height(320))
					activate = SelectionAction(source, SelectionActionOpt[int]{
						Selection: func() ([]int, ui.SelectionGeometry, ui.Rect) {
							return []int{key.Get()}, geometry.Get(), viewport.Get()
						},
						Icon:  IconQuote,
						Label: label,
						OnActivate: func(at ui.Point, bounds ui.Rect) {
							origin, button = at, bounds
							calls++
						},
					})
				})
			}, 1000, 620)
			defer tt.Close()
			wantOrigin, wantButton := tc.run(t, tt, key, geometry, viewport, activate)
			if calls != 1 || origin != wantOrigin || button != wantButton {
				t.Fatalf("操作回调 %d 次，参数 (%v, %v)；期望一次，参数 (%v, %v)", calls, origin, button, wantOrigin, wantButton)
			}
		})
	}
}

// selectionActionButton 在浮层动画结束后检查选区按钮。
func selectionActionButton(t *testing.T, tt *ui.Tester, label string, visible bool) ui.Rect {
	// 1. 刷新布局并等待进出场完成。
	t.Helper()
	tt.Frame()
	tt.Advance(time.Second)
	button, shown := tt.Find(label)
	if shown != visible || visible && button.Empty() {
		t.Fatalf("选区按钮 = %v, 可见 = %v；期望可见 = %v", button, shown, visible)
	}
	return button
}
