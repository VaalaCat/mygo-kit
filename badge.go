package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// BadgeKind 选择徽标表达的语义颜色。
type BadgeKind int

// 徽标语义：中性、强调、成功、警告和危险。
const (
	BadgeNeutral BadgeKind = iota
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

// Badge 创建一枚紧凑的状态徽标，文字颜色和浅底色由 kind 决定。
func Badge(text string, kind BadgeKind) ui.Element {
	// 1. 按语义取前景色，背景为同色的低透明度。
	t := GetTheme()
	fg := t.Colors.TextSecondary
	switch kind {
	case BadgeAccent:
		fg = t.Colors.Accent
	case BadgeSuccess:
		fg = t.Colors.Success
	case BadgeWarning:
		fg = t.Colors.Warning
	case BadgeDanger:
		fg = t.Colors.Danger
	}
	bg := fg.Alpha(.16)
	// 2. 单行文字居中，不被父级拉伸。
	return ui.Row().Style(s.Height(t.Metrics.CompactHeight), s.NoShrink(true), s.Padding(0, t.Space(2)), s.Justify(s.Center), s.Align(s.Center), s.Radius(t.Metrics.Radius), s.Background(bg)).Children(func() {
		t.TextRole(ui.Text(text).Style(s.SingleLine(true)), TextCaption).Style(s.TextColor(fg))
	})
}

// StatusDot 创建 8 见方的圆点，用于连接状态和未读标记，颜色由调用方决定；调用方用 Label 给出可访问名称。
func StatusDot(color s.Color) ui.Element {
	// 1. 固定尺寸，不被所在行拉伸或压缩。
	t := GetTheme()
	return ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2)), s.NoShrink(true), s.Radius(RadiusFull), s.Background(color))
}
