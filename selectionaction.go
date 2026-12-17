package kit

import (
	"slices"

	"github.com/VaalaCat/mygo/ui"
)

// SelectionActionOpt 指定选区、操作按钮和触发操作时的回调。
type SelectionActionOpt[K comparable] struct {
	Selection  func() ([]K, ui.SelectionGeometry, ui.Rect) // 选区标识、选区几何和窗口坐标下的视口。
	Icon       *ui.SVG
	Label      string
	OnActivate func(origin ui.Point, button ui.Rect)
}

// SelectionAction 在选区释放后显示操作按钮，返回供右键菜单直接调用的入口。
func SelectionAction[K comparable](source ui.Element, opt SelectionActionOpt[K]) func() {
	// 1. 挂载一个长期存在的锚点和浮层开关。
	open := ui.NewSignal(false)
	anchorRect := ui.NewSignal(ui.Rect{})
	anchor := windowRectAnchor(anchorRect.Get)
	var origin ui.Point
	var canShow, dismissed bool
	activate := func(button ui.Rect) {
		dismissed = true
		open.Set(false)
		opt.OnActivate(origin, button)
	}
	Popover(anchor, open, func(panel ui.Element, _ *ui.Signal[ui.Element]) {
		panel.Children(func() {
			button := ToolButton(opt.Icon, opt.Label, false)
			button.OnClick(func() { activate(button.Bounds()) })
		})
	})
	ui.Watch(open.Get, func(show, wasOpen bool) {
		if !show && wasOpen && canShow {
			dismissed = true
		}
	})

	// 2. 比较选区、释放位置和视口；拖动或无可见位置时收起浮层。
	type selectionView struct {
		keys             []K
		geometry         ui.SelectionGeometry
		viewport, source ui.Rect
		windowWidth      float32
	}
	sourceSize, windowSize := source.Size(), ui.Current().Size()
	anchorSize := GetTheme().Space(1)
	ui.WatchFunc(func() selectionView {
		sourceSize.Get()
		keys, geometry, viewport := opt.Selection()
		return selectionView{slices.Clone(keys), geometry, viewport, source.Bounds(), windowSize.Get().Width}
	}, func(selection, previous selectionView) {
		if !slices.Equal(selection.keys, previous.keys) {
			dismissed = false
		}
		geometry, viewport, sourceBounds := selection.geometry, selection.viewport, selection.source
		canShow = false
		if len(selection.keys) == 0 || sourceBounds.Empty() || geometry.Dragging {
			open.Set(false)
			return
		}
		switch {
		case geometry.Released:
			origin = geometry.Release
		case geometry.Caret.H > 0:
			origin = ui.Point{X: geometry.Caret.X, Y: geometry.Caret.Y + geometry.Caret.H}
		default:
			open.Set(false)
			return
		}
		left := max(sourceBounds.X, viewport.X)
		right := min(sourceBounds.X+sourceBounds.W, viewport.X+viewport.W, selection.windowWidth)
		if right <= left {
			open.Set(false)
			return
		}
		canShow = true
		if !dismissed {
			anchorRect.Set(ui.Rect{
				X: max(left, min(origin.X, right)),
				Y: max(viewport.Y, min(origin.Y, viewport.Y+viewport.H)),
				W: anchorSize, H: anchorSize,
			})
			open.Set(true)
		}
	}, func(a, b selectionView) bool {
		return slices.Equal(a.keys, b.keys) && a.geometry == b.geometry && a.viewport == b.viewport && a.source == b.source && a.windowWidth == b.windowWidth
	})

	// 3. 右键菜单触发时不提供按钮矩形。
	return func() { activate(ui.Rect{}) }
}
