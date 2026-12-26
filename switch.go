package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// switchKnob 是开关滑块的颜色；开和关两种底色上都用同一个浅色，保证对比。
var switchKnob = s.Hex("#fafafa")

// switchTrackWidth 是开关轨道的宽度，高度取紧凑档 20。
const switchTrackWidth = 36

// Switch 创建 36×20 的开关：开时轨道用强调色，滑块随状态滑动；label 显示在轨道右侧并随整行点击切换，
// label 为空时只有轨道，调用方用 Label 给出可访问名称。Space 切换，禁用由框架统一半透明。
func Switch(on *ui.Signal[bool], label string) ui.Element {
	return switchControl(on, label, false)
}

func switchControl(on *ui.Signal[bool], label string, setting bool) ui.Element {
	// 1. 复用 SwitchBase 的点击、Space 和无障碍开关语义；带文字的整行 28 高，只有轨道时与轨道同高，焦点环贴着轨道。
	c := ui.Current()
	t := GetTheme()

	row := ui.SwitchBase(on).Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Radius(t.Metrics.Radius)).FocusRing(false)
	if label == "" {
		// 没有文字时整行与轨道同高。
		row.Style(s.Height(max(t.Metrics.CompactHeight, t.Metrics.MinTargetSize)), s.Radius(RadiusFull))
	} else {
		row.Style(s.Height(t.Metrics.ControlHeight)).Label(label)
	}
	// 2. 滑块位置在 0 到 1 之间过渡；减少动画时直接到位。
	target := func() float32 {
		if on.Get() {
			return 1
		}
		return 0
	}
	position := ui.AnimateTo(target, t.Motion.micro())
	hovered, pressed := ui.NewSignal(false), ui.NewSignal(false)
	row.OnHover(hovered.Set).OnPress(pressed.Set)
	color := func() s.Color {
		off := t.Colors.Border.Mix(t.Colors.Text, .15)
		if setting {
			off = t.settingsCard.Mix(t.Colors.TextSecondary, .22)
		}
		track := off
		if on.Get() {
			track = t.Colors.Accent
		}
		switch {
		case pressed.Get():
			track = track.Mix(t.Colors.Text, .22)
		case hovered.Get():
			track = track.Mix(t.Colors.Text, .12)
		}
		return track
	}
	row.Children(func() {
		knobBox := ui.Box().Style(s.Width(switchTrackWidth), s.Height(t.Metrics.CompactHeight), s.NoShrink(true), s.Radius(RadiusFull), s.Background(color)).Draw(func(p *ui.Painter, r ui.Rect) {
			value := position.Peek()
			if t.Motion.Reduced || c.Preferences().ReduceMotion {
				value = 0
				if on.Peek() {
					value = 1
				}
			}
			inset := t.Space(1) / 2
			diameter := r.H - 2*inset
			knob := ui.Rect{X: r.X + inset + value*(r.W-r.H), Y: r.Y + inset, W: diameter, H: diameter}
			if setting && !on.Peek() {
				p.Border(r, t.Colors.TextSecondary.Alpha(.65), 1, RadiusFull)
			}
			p.Fill(knob, switchKnob, t.NestedRadius(r.H/2, inset))
		}).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if row.FocusVisible() && !p.Disabled() {
				paintFocusRing(p, r, &t, RadiusFull)
			}
		})
		if setting {
			row.Style(s.Height(t.settingControlHeight(t.Space(1))))
		}
		ui.Effect(func() { position.Get(); row.FocusVisible(); knobBox.Repaint() })
		if label != "" {
			t.TextRole(ui.Text(label).Style(s.SingleLine(true), s.Shrink(1)), TextUI)
		}
	})
	return row
}
