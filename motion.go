package kit

import (
	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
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

// MorphTextOpt 配置富文本切换。Key 返回动作和阶段，相同非空键内更新文字时不触发替换。
type MorphTextOpt struct {
	Key func() string
	// ExitDelay 是文字变空后继续保留上一段文字的时间。
	ExitDelay time.Duration
}

// MorphTextSpans 在单行内显示富文本，保留各段的字体与样式。
func MorphTextSpans(read func() []ui.Span, opt MorphTextOpt) ui.Element {
	// 1. 在固定位置切换富文本；省略由原生文本布局处理。
	t := GetTheme()
	type frame struct {
		spans     []ui.Span
		key, text string
	}
	return ui.Row().Style(style.MinWidth(0), style.Shrink(1), style.Overflow(style.ClipX)).Children(func() {
		morphTextContent(t, opt.ExitDelay, func() frame {
			v := frame{spans: read()}
			if opt.Key != nil {
				v.key = opt.Key()
			}
			var text strings.Builder
			for _, span := range v.spans {
				text.WriteString(span.Text)
			}
			v.text = text.String()
			return v
		}, func(v frame) bool { return v.text == "" }, func(a, b frame) bool {
			return morphTextReplaced(a.key, b.key, a.text, b.text)
		}, func(read func() frame) ui.Element {
			return t.TextRole(ui.Spans(func() []ui.Span { return read().spans }), TextUI).Style(style.SingleLine(true), style.Ellipsis("…"), style.Shrink(1), style.MinWidth(0))
		})
	})
}

// morphTextReplaced 区分动作切换与同一动作内的文字追加。
func morphTextReplaced(oldKey, newKey, oldText, newText string) bool {
	if oldKey != "" || newKey != "" {
		return oldKey != newKey
	}
	return !strings.HasPrefix(newText, oldText)
}

// morphTextContent 让同一段内容在位更新，替换或超时消失时只过渡视觉内容。
func morphTextContent[V any](t Theme, delay time.Duration, read func() V, empty func(V) bool, replace func(V, V) bool, render func(func() V) ui.Element) {
	c := ui.Current()
	v := ui.Untrack(read)
	var initial *ui.Signal[V]
	if !empty(v) {
		initial = ui.NewSignalFunc(v, nil)
	}
	content := ui.NewSignal(initial)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	ui.WatchFunc(read, func(next, _ V) {
		shown := content.Peek()
		if empty(next) {
			if shown == nil || cancel != nil {
				return
			}
			if delay <= 0 {
				content.Set(nil)
				return
			}
			cancel = c.After(delay, func() { cancel = nil; content.Set(nil) })
			return
		}
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if shown == nil || replace(shown.Peek(), next) {
			content.Set(ui.NewSignalFunc(next, nil))
			return
		}
		shown.Set(next)
	}, nil)
	ui.DynamicOn(content.Get, func(shown *ui.Signal[V]) {
		if shown == nil {
			return
		}
		e := render(shown.Get)
		if !t.Motion.Reduced && !ui.Untrack(c.Preferences).ReduceMotion {
			e.Style(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Opacity: true, Pose: true}), style.Enter(style.Opacity(0), style.Y(t.Space(1))), style.Exit(style.Opacity(0), style.Y(-t.Space(1))))
		}
	})
}

// matchMorphGlyphs 返回各新字素对应的旧索引，-1 表示新字素。
func matchMorphGlyphs(old, next []string) (matches []int, bounded bool) {
	matches = make([]int, len(next))
	for i := range matches {
		matches[i] = -1
	}
	// 1. 保留共同前后缀，再对变化中段做有界匹配。
	prefix := 0
	for prefix < len(old) && prefix < len(next) && old[prefix] == next[prefix] {
		matches[prefix] = prefix
		prefix++
	}
	oldEnd, newEnd := len(old), len(next)
	for oldEnd > prefix && newEnd > prefix && old[oldEnd-1] == next[newEnd-1] {
		oldEnd--
		newEnd--
		matches[newEnd] = oldEnd
	}
	n, m := oldEnd-prefix, newEnd-prefix
	if n*m > 16384 || n > 256 || m > 256 {
		return matches, false
	}
	lengths := make([]int, (n+1)*(m+1))
	at := func(i, j int) int { return i*(m+1) + j }
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if old[prefix+i] == next[prefix+j] {
				lengths[at(i, j)] = lengths[at(i+1, j+1)] + 1
			} else {
				lengths[at(i, j)] = max(lengths[at(i+1, j)], lengths[at(i, j+1)])
			}
		}
	}
	for i, j := 0, 0; i < n && j < m; {
		if old[prefix+i] == next[prefix+j] {
			matches[prefix+j] = prefix + i
			i++
			j++
		} else if lengths[at(i+1, j)] >= lengths[at(i, j+1)] {
			i++
		} else {
			j++
		}
	}
	return matches, true
}

// update 保留共同字素的身份；纯追加和超大变化直接显示完整文本。
func (s *morphTextState) update(value string, now time.Time) {
	next, old := textGraphemes(value), textGraphemes(s.text)
	matches, bounded := matchMorphGlyphs(old, next)
	born := time.Time{}
	if bounded && len(old) > 0 && !strings.HasPrefix(value, s.text) {
		born = now
	}
	result := make([]morphGlyph, len(next))
	for i, index := range matches {
		if index >= 0 {
			result[i] = s.glyphs[index]
			continue
		}
		s.nextID++
		result[i] = morphGlyph{text: next[i], id: s.nextID, born: born}
	}
	s.text, s.glyphs = value, result
}

const (
	rollLetterTime = 200 * time.Millisecond
	rollLetterGap  = 15 * time.Millisecond
	rollMaxGap     = 120 * time.Millisecond
	rollEllipsis   = "…"
)

var rollEase = ui.CubicBezier(.22, 1, .36, 1)

type rollGlyphPose struct{ x, y, opacity float32 }
type rollInlineIcon struct {
	index int
	image *ui.SVG
	size  float32
}

// activityDigits 保存十个字形和它们共用的数位宽度。
type activityDigits struct {
	layouts [10]*ui.TextLayout
	width   float32
}

type rollGlyph struct {
	icon   rollInlineIcon
	digit  *ui.TextLayout
	index  int
	layout ui.TextLayout
	x      float32
}
type rollTrack struct {
	text        ui.Element
	oldBox      ui.Rect
	old, shaped []rollGlyph
	shapeWidth  float32
	poses       map[int]rollGlyphPose
	enter, exit map[int]time.Duration
	matched     []int
	newCount    int
	oldCount    int
}

type rollingText[V any] struct {
	shown      *ui.Signal[V]
	spans      func(V, int) []ui.Span
	viewport   ui.Element
	tracks     []rollTrack
	c          *ui.Context
	attrs      style.Attr
	lineHeight float32
	started    time.Time
	exiting    bool
	animating  *ui.Signal[bool]
	heldWidth  *ui.Signal[float32]
	prepare    func(time.Time)

	snapChange  func(V, V) bool
	paintStatic func(V) bool
	inlineIcons func(V) []rollInlineIcon
	countDigits *activityDigits
	unison      bool
}

// rollText 持有可见文本，直到延迟和最后一个退场字素都结束。
// appendOnly 判断同键尾部追加；match 返回一次替换保留的字素位置。
func rollText[V any](t Theme, fontAttrs style.Attr, trackCount int, delay time.Duration, read func() V, empty func(V) bool, equal, appendOnly func(V, V) bool, match func(V, V, []string, []string) []int, spans func(V, int) []ui.Span) *rollingText[V] {
	c := ui.Current()
	var zero V
	lineHeight := t.Typography.UILineHeight
	if lineHeight == 0 {
		lineHeight = t.Space(5)
	}
	r := &rollingText[V]{shown: ui.NewSignalFunc(zero, nil), spans: spans, tracks: make([]rollTrack, trackCount), c: c, animating: ui.NewSignal(false), heldWidth: ui.NewSignal(float32(0)),
		attrs: fontAttrs, lineHeight: lineHeight}
	var cancelHold, cancelMotion func()
	cancel := func(timer *func()) {
		if *timer != nil {
			(*timer)()
			*timer = nil
		}
	}
	ui.OnCleanup(func() { cancel(&cancelHold); cancel(&cancelMotion) })
	finish := func() {
		r.animating.Set(false)
		r.heldWidth.Set(0)
		r.prepare = nil
		r.exiting = false
		for i := range r.tracks {
			track := &r.tracks[i]
			*track = rollTrack{text: track.text}
		}
		r.viewport.Repaint()
	}
	show := func(v V) {
		r.shown.Set(v)
		for i := range r.tracks {
			r.tracks[i].shapeWidth = 0
		}
		r.viewport.Repaint()
	}
	input := ui.NewMemoFunc(read, equal)
	first := true
	var pendingAppend *V
	var schedule func(next V, exit, appendOnly bool)
	schedule = func(next V, exit, appendOnly bool) {
		cancel(&cancelMotion)
		old := r.shown.Peek()
		var oldIcons []rollInlineIcon
		if r.inlineIcons != nil {
			oldIcons = r.inlineIcons(old)
		}
		now := c.Now()
		viewport := r.viewport.LayoutBounds()
		if !appendOnly {
			r.heldWidth.Set(viewport.W)
		}
		for i := range r.tracks {
			track := &r.tracks[i]
			oldSpans := spans(old, i)
			before := rollGraphemes(oldSpans)
			if appendOnly {
				*track = rollTrack{text: track.text, oldCount: len(before), newCount: len(rollGraphemes(spans(next, i)))}
				continue
			}
			box := r.trackBox(track)
			oldGlyphs := r.shape(oldSpans, before, box.W, oldIcons)
			poses := make(map[int]rollGlyphPose, len(oldGlyphs))
			for _, glyph := range oldGlyphs {
				pose := rollGlyphPose{x: box.X + glyph.x, opacity: 1}
				if r.animating.Peek() {
					if r.exiting {
						pose = r.exitPose(track, glyph, box.H, now)
					} else {
						pose = r.enterPose(track, glyph, box, now)
					}
				}
				poses[glyph.index] = pose
			}
			*track = rollTrack{text: track.text, oldBox: box, old: oldGlyphs, poses: poses, oldCount: len(before)}
			if !exit {
				after := rollGraphemes(spans(next, i))
				track.newCount = len(after)
				if match != nil {
					track.matched = match(old, next, before, after)
				}
			}
		}
		r.unison = r.paintStatic != nil && (r.paintStatic(old) || r.paintStatic(next)) && r.tracks[0].matched == nil
		r.started, r.exiting = now, exit
		if !exit {
			show(next)
		}
		r.animating.Set(true)
		r.viewport.Repaint()
		settleAfter := func(d time.Duration) {
			cancel(&cancelMotion)
			cancelMotion = c.After(max(0, now.Add(d).Sub(c.Now())), func() {
				cancelMotion = nil
				finish()
				if exit {
					show(next)
				}
				if r.unison {
					if latest := input.Peek(); !equal(next, latest) {
						schedule(latest, empty(latest), false)
					}
				}
				if pendingAppend != nil {
					appended := *pendingAppend
					pendingAppend = nil
					schedule(appended, false, true)
				}
			})
		}
		// 1. 退场名单来自旧布局；入场等新布局排好后再计算错开。
		if exit {
			r.prepare = nil
			settleAfter(r.timeGlyphs(appendOnly))
		} else {
			settleAfter(rollLetterTime + rollMaxGap)
			r.prepare = func(time.Time) { settleAfter(r.timeGlyphs(appendOnly)) }
		}
	}
	reduced := func() bool { return t.Motion.Reduced || c.Preferences().ReduceMotion }
	ui.Watch(reduced, func(reduced, _ bool) {
		if !reduced {
			return
		}
		cancel(&cancelHold)
		cancel(&cancelMotion)
		pendingAppend = nil
		finish()
		show(input.Peek())
	})
	ui.WatchFunc(input.Get, func(next, previous V) {
		initial := first
		first = false
		// 版式变化直接显示最新值，不再播放上一个版式的进退场。
		if !initial && r.snapChange != nil && r.snapChange(previous, next) {
			cancel(&cancelHold)
			cancel(&cancelMotion)
			pendingAppend = nil
			finish()
			show(next)
			return
		}
		if reduced() || initial && appendOnly == nil {
			show(next)
			return
		}
		// 整组滚动完成后再使用最新标题；同一时刻只保留一组退场图标。
		if r.unison && r.animating.Peek() {
			return
		}
		old := r.shown.Peek()
		if empty(next) {
			if empty(old) || r.exiting || cancelHold != nil {
				return
			}
			if delay == 0 {
				pendingAppend = nil
				schedule(next, true, false)
				return
			}
			cancelHold = c.After(delay, func() {
				cancelHold = nil
				pendingAppend = nil
				schedule(next, true, false)
			})
			return
		}
		cancel(&cancelHold)
		// 2. 同键追加从新字素开始；上一批结束后读取最新的追加结果。
		if !r.exiting && !empty(old) && appendOnly != nil && appendOnly(old, next) {
			if r.animating.Peek() {
				pendingAppend = &next
			} else {
				schedule(next, false, true)
			}
			return
		}
		pendingAppend = nil
		schedule(next, false, false)
	}, equal)
	return r
}

// trackBox 用布局坐标求文字相对于视口的位置；绘制原点可能在离屏层内。
func (r *rollingText[V]) trackBox(track *rollTrack) ui.Rect {
	viewport := r.viewport.LayoutBounds()
	box := track.text.LayoutBounds()
	box.X -= viewport.X
	box.Y -= viewport.Y
	return box
}

// timeGlyphs 仅为实际显示的字素排入场与退场顺序。
func (r *rollingText[V]) timeGlyphs(appendOnly bool) time.Duration {
	enterCount, exitCount := 0, 0
	for i := range r.tracks {
		track := &r.tracks[i]
		track.enter, track.exit = map[int]time.Duration{}, map[int]time.Duration{}
		retained := map[int]bool{}
		// 1. 从逻辑开头滚动，双向文字也不依赖字形的视觉排列。
		indexes := func(glyphs []rollGlyph) []int {
			out := make([]int, 0, len(glyphs))
			for _, g := range glyphs {
				out = append(out, g.index)
			}
			sort.Ints(out)
			return out
		}
		for _, j := range indexes(track.shaped) {
			if appendOnly && (j < track.oldCount || j == track.newCount) {
				continue
			}
			if j < len(track.matched) && track.matched[j] >= 0 {
				if _, ok := track.poses[track.matched[j]]; ok {
					retained[track.matched[j]] = true
					continue
				}
			}
			track.enter[j] = time.Duration(enterCount)
			enterCount++
		}
		for _, j := range indexes(track.old) {
			if !retained[j] && track.poses[j].opacity > 0 {
				track.exit[j] = time.Duration(exitCount)
				exitCount++
			}
		}
	}
	steps := max(0, enterCount-1, exitCount-1)
	gap := min(rollLetterGap, rollMaxGap/time.Duration(max(1, steps)))
	if r.unison {
		gap = 0
	}
	for i := range r.tracks {
		for _, delays := range []map[int]time.Duration{r.tracks[i].enter, r.tracks[i].exit} {
			for j, n := range delays {
				delays[j] = n * gap
			}
		}
	}
	if (r.exiting || appendOnly) && enterCount == 0 && exitCount == 0 {
		return 0
	}
	return rollLetterTime + time.Duration(steps)*gap
}

func rollGraphemes(spans []ui.Span) []string {
	var text strings.Builder
	for _, span := range spans {
		text.WriteString(span.Text)
	}
	return textGraphemes(text.String())
}

// shape 沿用单行富文本的整形、等宽参数和省略号，只拆分绘制时的字素。
func (r *rollingText[V]) shape(spans []ui.Span, graphemes []string, width float32, icons []rollInlineIcon) []rollGlyph {
	if width <= 0 || len(spans) == 0 {
		return nil
	}
	// ShapeRichText 负责富文本字体段；它不会把单行和省略配置传给排版器。
	p := r.c.ShapeRichText(spans, r.attrs, 0).Params
	p.Width, p.MaxLines, p.Ellipsis, p.KeepSpaces = width, 1, rollEllipsis, false
	p.Style.LineHeight = r.lineHeight / p.Style.Size
	p.Style.ExactLineHeight = true
	layout := r.c.TextSystem().Layout(p)
	if len(layout.Lines) == 0 {
		return nil
	}
	line := layout.Lines[0]
	glyphs := line.Glyphs
	indexes := make([]int, len(layout.Runes)+1)
	offset := 0
	for i, g := range graphemes {
		for range utf8.RuneCountInString(g) {
			if offset >= len(indexes) {
				break
			}
			indexes[offset] = i
			offset++
		}
	}
	var out []rollGlyph
	for i := 0; i < len(glyphs); {
		glyphIndex := func(i int) int {
			if glyphs[i].Runes == 0 {
				return len(graphemes)
			}
			return indexes[min(glyphs[i].Cluster, len(indexes)-1)]
		}
		index := glyphIndex(i)
		j := i + 1
		for j < len(glyphs) && glyphIndex(j) == index {
			j++
		}
		part := *layout
		line.Glyphs = glyphs[i:j]
		part.Lines = append(layout.Lines[:0:0], line)
		glyph := rollGlyph{index: index, layout: part, x: glyphs[i].X}
		if glyphs[i].Object {
			for _, icon := range icons {
				if icon.index == index {
					glyph.icon = icon
					break
				}
			}
			if r.countDigits != nil && index < len(graphemes) {
				if digit := graphemes[index]; len(digit) == 1 && digit[0] >= '0' && digit[0] <= '9' {
					glyph.digit = r.countDigits.layouts[digit[0]-'0']
				}
			}
		}
		out = append(out, glyph)
		i = j
	}
	return out
}

func rollProgress(now, start time.Time, delay time.Duration) float32 {
	return rollEase(min(1, max(0, float32(now.Sub(start)-delay)/float32(rollLetterTime))))
}

func (r *rollingText[V]) enterPose(track *rollTrack, g rollGlyph, box ui.Rect, now time.Time) rollGlyphPose {
	x := box.X + g.x
	if g.index < len(track.matched) && track.matched[g.index] >= 0 {
		if old, ok := track.poses[track.matched[g.index]]; ok {
			p := rollProgress(now, r.started, 0)
			return rollGlyphPose{x: x + (old.x-x)*(1-p), y: (track.oldBox.Y + old.y - box.Y) * (1 - p), opacity: old.opacity + (1-old.opacity)*p}
		}
	}
	if delay, ok := track.enter[g.index]; ok {
		p := rollProgress(now, r.started, delay)
		return rollGlyphPose{x: x, y: box.H * (1 - p), opacity: p}
	}
	return rollGlyphPose{x: x, opacity: 1}
}

func (r *rollingText[V]) exitPose(track *rollTrack, g rollGlyph, height float32, now time.Time) rollGlyphPose {
	old := track.poses[g.index]
	p := rollProgress(now, r.started, track.exit[g.index])
	return rollGlyphPose{x: old.x, y: old.y + (-height-old.y)*p, opacity: old.opacity * (1 - p)}
}

// trackText 保留原生文本的宽度、基线、无障碍标签和省略号。
func (r *rollingText[V]) trackText(i int, text ui.Element) {
	r.tracks[i].text = text
	text.Style(ui.LiveOpacity(func() float32 {
		if r.animating.Get() {
			return 0
		}
		return 1
	}))
}

// paintOn 绘制滚动中的字素，以及包含矢量图标的内联标题。
func (r *rollingText[V]) paintOn(viewport ui.Element, color func(int, int) style.Color) {
	r.viewport = viewport.DrawOver(func(p *ui.Painter, bounds ui.Rect) {
		animating := r.animating.Peek()
		shown := r.shown.Peek()
		var icons []rollInlineIcon
		if r.inlineIcons != nil {
			icons = r.inlineIcons(shown)
		}
		if !animating && (r.paintStatic == nil || !r.paintStatic(shown)) {
			return
		}
		now := p.Now()
		if !r.exiting {
			for i := range r.tracks {
				track := &r.tracks[i]
				box := r.trackBox(track)
				if track.shapeWidth != box.W || track.shaped == nil {
					spans := r.spans(shown, i)
					graphemes := rollGraphemes(spans)
					track.shaped = r.shape(spans, graphemes, box.W, icons)
					track.newCount = len(graphemes)
					track.shapeWidth = box.W
				}
			}
		}
		if r.prepare != nil {
			r.prepare(now)
			r.prepare = nil
		}
		if animating {
			p.AnimationFrame()
		}
		for i := range r.tracks {
			track := &r.tracks[i]
			box := r.trackBox(track)
			paint := func(g rollGlyph, pose rollGlyphPose, y float32, count int) {
				if pose.opacity <= 0 {
					return
				}
				ink := color(g.index, count).Alpha(pose.opacity)
				y += bounds.Y + pose.y
				if g.icon.image != nil {
					p.Icon(g.icon.image, ui.Rect{X: bounds.X + pose.x, Y: y + (g.layout.Lines[0].Height-g.icon.size)/2, W: g.icon.size, H: g.icon.size}, ink)
				} else if g.digit != nil {
					x := bounds.X + pose.x + (r.countDigits.width-g.digit.Width)/2
					p.Text(g.digit, x, y+g.layout.Lines[0].Baseline-g.digit.Lines[0].Baseline, ink)
				} else {
					p.Text(&g.layout, bounds.X+pose.x-g.x, y, ink)
				}
			}
			clip := func(box ui.Rect, glyphs []rollGlyph, f func()) {
				box.X += bounds.X
				box.Y += bounds.Y
				area := box.Intersect(bounds)
				if area.Empty() {
					return
				}
				// 小字号的计数图标可以超出文字行高；只扩剪裁框，不移动文字基线。
				if r.inlineIcons != nil {
					for _, glyph := range glyphs {
						if glyph.icon.size > area.H {
							area.Y = box.Center().Y - glyph.icon.size/2
							area.H = glyph.icon.size
						}
					}
				}
				p.Clip(area, 0, f)
			}
			clip(track.oldBox, track.old, func() {
				for _, g := range track.old {
					if _, ok := track.exit[g.index]; ok {
						paint(g, r.exitPose(track, g, track.oldBox.H, now), track.oldBox.Y, track.oldCount)
					}
				}
			})
			if r.exiting {
				continue
			}
			clip(box, track.shaped, func() {
				for _, g := range track.shaped {
					paint(g, r.enterPose(track, g, box, now), box.Y, track.newCount)
				}
			})
		}
	})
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

// activityCountFlip 是过程组从图标计数翻到历史文字的时长和曲线。
func (m Motion) activityCountFlip() ui.Animation {
	return ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.Linear}
}

// activityPreviewHold 返回动作预览消失后保留上一段的时长。
func (m Motion) activityPreviewHold() time.Duration { return 800 * time.Millisecond }

// ComposerTransition 让输入区操作槽在出现与收起时只过渡宽度与透明度。
func ComposerTransition(t Theme) style.Attr {
	return style.Of(ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Width: true, Opacity: true}), style.Enter(style.Collapse(true), style.Opacity(0)), style.Exit(style.Collapse(true), style.Opacity(0)))
}

// microTransition 由 MyGo 持有离场快照，关闭时立即交还焦点和输入，不延长模态层生命周期。
func microTransition(t Theme, scale bool) style.Attr {
	startScale := float32(1)
	if scale {
		startScale = .97
	}
	return microPresence(t, startScale, true)
}

// iconSwapTransition 让非 SVG 的图标元素沿用 ContentFade 的缩放和淡化。
func iconSwapTransition(t Theme, enter bool) style.Attr { return microPresence(t, .5, enter) }

// microPresence 由框架按同一微动效预设切换透明度和缩放。
func microPresence(t Theme, startScale float32, enter bool) style.Attr {
	from := style.Of(style.Opacity(0), style.Scale(startScale))
	motion := ui.Animate(&ui.Transition{Animation: t.Motion.micro(), Opacity: true, Pose: startScale != 1})
	if enter {
		return style.Of(motion, style.Enter(from), style.Exit(from))
	}
	return style.Of(motion, style.Exit(from))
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
