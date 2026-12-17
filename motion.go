package kit

import (
	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"strings"
	"time"
)

// Fade 更新元素可见透明度；系统或主题请求减少动画时立即到达目标。
func Fade(element ui.Element, visible *ui.Signal[bool]) ui.Element {
	// 1. 隐藏时立即停止交互，透明度跟随动画。
	t := GetTheme()
	c := ui.Current()
	element.Disabled(func() bool { return !visible.Get() })
	target := func() float32 {
		if visible.Get() {
			return 1
		}
		return 0
	}
	if t.Motion.Reduced || c.Preferences().ReduceMotion {
		return element.Style(ui.LiveOpacity(target))
	}
	return element.Style(ui.LiveOpacity(ui.AnimateTo(target, t.Motion.micro())))
}

type morphGlyph struct {
	text string
	id   uint64
	born time.Time
}
type morphTextState struct {
	text   string
	glyphs []morphGlyph
	nextID uint64
}

// MorphText 显示单行状态文字，只对变化字素短上推并渐显；共同前后缀及中段匹配保持身份，纯追加不动画。
func MorphText[V ui.StringValue](value V) ui.Element {
	// 1. 按字素更新有限匹配结果，不拆分组合字符。
	c := ui.Current()
	theme := GetTheme()
	root := ui.Row().Style(style.Gap(0), style.Align(style.Center))

	state := &morphTextState{}
	root.Children(func() {
		ui.Dynamic(func() {
			state.update(documentText(value), c.Now())
			reduced := theme.Motion.Reduced || c.Preferences().ReduceMotion
			for start := 0; start < len(state.glyphs); {
				glyph := state.glyphs[start]
				end := start + 1
				for end < len(state.glyphs) && state.glyphs[end].born.Equal(glyph.born) {
					end++
				}
				var content strings.Builder
				for _, part := range state.glyphs[start:end] {
					content.WriteString(part.text)
				}
				element := theme.TextRole(ui.Text(content.String()).Key(glyph.id).Style(style.NoWrap(true), style.NoShrink(true)), TextUI)
				if !reduced && !glyph.born.IsZero() {
					elapsed := c.Now().Sub(glyph.born)
					duration := theme.Motion.Fade
					if duration > 0 && elapsed < duration {
						element.Style(style.Enter(style.Opacity(0), style.Y(3)), ui.Animate(&ui.Transition{Animation: theme.Motion.morph(duration - elapsed), Opacity: true, Pose: true}))
					}
				}
				start = end
			}
		})
	})

	return root.Label(value)
}

// update 对短变化段做有界匹配，超大变化直接显示完整文本。
func (s *morphTextState) update(value string, now time.Time) {
	// 1. 先保留共同前缀和后缀，纯追加的新字符不入场。
	next := textGraphemes(value)
	old := s.glyphs
	prefix := 0
	for prefix < len(old) && prefix < len(next) && old[prefix].text == next[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(old)-prefix && suffix < len(next)-prefix && old[len(old)-suffix-1].text == next[len(next)-suffix-1] {
		suffix++
	}
	result := make([]morphGlyph, len(next))
	copy(result[:prefix], old[:prefix])
	if suffix > 0 {
		copy(result[len(next)-suffix:], old[len(old)-suffix:])
	}
	oldEnd, newEnd := len(old)-suffix, len(next)-suffix
	animate := len(old) > 0 && prefix != len(old)
	create := func(index int) {
		s.nextID++
		born := time.Time{}
		if animate {
			born = now
		}
		result[index] = morphGlyph{text: next[index], id: s.nextID, born: born}
	}
	// 2. 变化中段最多比较 16384 对字素，保留其中未变化字符的身份。
	n, m := oldEnd-prefix, newEnd-prefix
	if n*m > 16384 || n > 256 || m > 256 {
		animate = false
		for i := prefix; i < newEnd; i++ {
			create(i)
		}
	} else {
		lengths := make([]int, (n+1)*(m+1))
		at := func(i, j int) int { return i*(m+1) + j }
		for i := n - 1; i >= 0; i-- {
			for j := m - 1; j >= 0; j-- {
				if old[prefix+i].text == next[prefix+j] {
					lengths[at(i, j)] = lengths[at(i+1, j+1)] + 1
				} else {
					lengths[at(i, j)] = max(lengths[at(i+1, j)], lengths[at(i, j+1)])
				}
			}
		}
		i, j := 0, 0
		for j < m {
			if i < n && old[prefix+i].text == next[prefix+j] {
				result[prefix+j] = old[prefix+i]
				i++
				j++
			} else if i < n && lengths[at(i+1, j)] >= lengths[at(i, j+1)] {
				i++
			} else {
				create(prefix + j)
				j++
			}
		}
	}
	s.text = value
	s.glyphs = result
}

// textGraphemes 按 Unicode 字素分割文本。
func textGraphemes(value string) []string {
	// 1. 完整 emoji、组合重音和文字簇作为动画单位。
	var segments segmenter.Segmenter
	segments.Init([]rune(value))
	iterator := segments.GraphemeIterator()
	var result []string
	for iterator.Next() {
		result = append(result, string(iterator.Grapheme().Text))
	}
	return result
}

// ComposerTransition 让输入区操作槽在出现与收起时只过渡宽度与透明度。
func ComposerTransition(t Theme) style.Attr {
	return style.Of(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Width: true, Opacity: true}), style.Enter(style.Collapse(true), style.Opacity(0)), style.Exit(style.Collapse(true), style.Opacity(0)))
}

// microTransition 由 MyGo 持有离场快照，关闭时立即交还焦点和输入，不延长模态层生命周期。
func microTransition(t Theme, scale bool) style.Attr {
	from := style.Opacity(0)
	if scale {
		from = style.Of(from, style.Scale(.97))
	}
	return style.Of(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Opacity: true, Pose: scale}), style.Enter(from), style.Exit(from))
}

// motionProgress 让可反向的面板和按钮共用进度，弹簧完全停止后才卸载。
func motionProgress(open func() bool, animation ui.Animation) (*ui.Animated, func() bool) {
	progress := ui.NewAnimated(0, animation)
	ui.Effect(func() {
		if open() {
			progress.Set(1)
		} else {
			progress.Set(0)
		}
	})
	return progress, func() bool { return open() || !progress.Settled() || progress.Get() > 0 }
}

// ContentFade 让同一位置的图标或文字内容切换时交叉淡化。
func ContentFade(t Theme) ui.ContentTransition {
	return ui.ContentTransition{Animation: t.Motion.micro()}
}

// FadeTransition 为动态页面或浮动提示设置成对的进退场淡化。
func FadeTransition(t Theme) style.Attr { return microTransition(t, false) }

// Banner 在所在区域右上角显示不拦截输入的轻量状态提示。
func Banner(message string) ui.Element {
	t := GetTheme()
	gap := t.Space(2)
	return ui.Box().Style(FadeTransition(t), style.Position(style.Absolute), style.Right(gap), style.Top(gap), style.Padding(t.Space(1), gap), style.Background(t.Colors.Raised), style.BorderWidth(1), style.BorderColor(t.Colors.Border)).PassThrough(true).Children(func() { t.TextRole(ui.Text(message), TextCaption).PassThrough(true) })
}
