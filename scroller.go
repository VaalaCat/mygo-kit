package kit

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// MessageScrollerOpt 指定消息滚动区的可选通知。
type MessageScrollerOpt struct {
	// OnReachTop 在滚轮、触控板或键盘向上翻到页首附近时通知一次；内容不足一屏也可继续翻页。
	OnReachTop func()
}

type scrollerKey struct{}
type scrollerState struct {
	scroll    ui.ScrollState
	lastWheel time.Time
	requested bool
}

// 同方向的滚轮事件间隔超过此值时，视为下一次手势。
const wheelBurstGap = 150 * time.Millisecond

// MessageScroller 创建跟随最新消息的虚拟列表；用户上滚后右下角浮出「回到底部」按钮，opt 指定滚到顶部的通知。
// state 由调用方持有，建议设置 Key 以便前插历史时保持位置。
func MessageScroller(c *ui.Context, state *ui.ListState, count int, opt MessageScrollerOpt, row func(int)) ui.Element {
	// 1. 列表跟随尾部；允许动画时新增内容从下方滑入。
	t := GetTheme(c)
	state.FollowEnd = true
	if state.FollowAnimation == nil && !t.Motion.Reduced {
		follow := ui.Smooth
		state.FollowAnimation = &follow
	}
	root := ui.Column(c).Grow(1).MinHeight(0)
	root.Children(func() {
		list := ui.List(c, state, count, row).Grow(1).Gap(t.Space(3)).Padding(t.Space(4)).Radius(0)
		// 2. 在滚动发生前检查用户向上的输入；原生列表继续处理滚动和锚点。
		if opt.OnReachTop != nil {
			history := ui.Local(root, scrollerKey{}, func() scrollerState { return scrollerState{} })
			nearTop := t.Space(8)
			list.TrackScroll(&history.scroll)
			root.Focusable().HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputScroll || ev.Mods != 0 || ev.DY == 0 {
					return false
				}
				if ev.DY > 0 || !ev.Momentum && ev.Time.Sub(history.lastWheel) > wheelBurstGap {
					history.requested = false
				}
				history.lastWheel = ev.Time
				if ev.DY < 0 && !history.requested && history.scroll.Y+ev.DY <= nearTop {
					history.requested = true
					opt.OnReachTop()
				}
				return false
			})
			if history.scroll.Y <= nearTop && (root.Shortcut(0, ui.KeyUp) || root.Shortcut(0, ui.KeyPageUp) || root.Shortcut(0, ui.KeyHome)) {
				if history.scroll.Y > 0 {
					state.ScrollTo(0, ui.Start)
				}
				opt.OnReachTop()
			}
		}
		first, last := state.Visible()
		laidOut := last >= first
		// 3. 不在尾部时浮出回到底部按钮，点击回到底部。
		if laidOut && count > 0 && !state.AtEnd() {
			holder := ui.Box(c).Absolute().Right(t.Space(4)).Bottom(t.Space(4)).Size(t.Metrics.ControlHeight, t.Metrics.ControlHeight).Radius(t.Metrics.Radius).Clip().Background(t.Colors.InsetControl).Border(1, t.Colors.Border)
			holder.Center().Children(IconButtonGroup(c, IconButtonCompact, func() {
				if IconButton(c, IconArrowDown, text(c, "jumpToLatest")).Clicked() {
					state.ScrollToEnd()
				}
			}))
		}
	})
	return root
}
