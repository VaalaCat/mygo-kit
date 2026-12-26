package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMotion 验证减少动画、纯追加和字素变化。
func TestMotion(t *testing.T) {
	// 1. 不拆开中文组合文字和 emoji。
	for _, test := range []struct {
		input string
		want  []string
	}{{"a👨‍👩‍👧x", []string{"a", "👨‍👩‍👧", "x"}}, {"e\u0301x", []string{"e\u0301", "x"}}, {"中文", []string{"中", "文"}}} {
		if got := textGraphemes(test.input); !slices.Equal(got, test.want) {
			t.Fatalf("graphemes=%q want=%q", got, test.want)
		}
	}
	// 2. 纯追加立即显示，替换渐显在规定时间结束。
	text := ui.NewSignal("hello")
	theme := OneLight()
	mode := ui.NewSignal(theme)
	tt := ui.NewTester(func() { Themed(mode.Get, func() { MorphText(text) }) }, 400, 100)
	text.Set("hello world")
	tt.Frame()
	if !tt.HasText("hello world") {
		t.Fatal(tt.Texts())
	}
	text.Set("changed")
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("animation never stopped")
	}
	theme.Motion.Reduced = true
	mode.Set(theme)
	text.Set("静态文字")
	tt.Frame()
	if !tt.HasText(text.Peek()) || tt.FrameRequested() {
		t.Fatal("reduced motion still animates")
	}
}

// TestMorphStableGlyphs 验证共同后缀在变化首帧仍保持可见，不随变化字符一起淡入。
func TestMorphStableGlyphs(t *testing.T) {
	// 1. 读取 a.ts 改成 b.ts 时，扩展名保持原有像素。
	value := ui.NewSignal("读取a.ts")
	prefixWidth := float32(0)
	changedStart, changedWidth := float32(0), float32(0)
	tt := ui.NewTester(func() {

		theme := OneLight()
		theme.Typography.Font = "monospace"
		ApplyTheme(theme)

		prefixWidth = ui.ShapeText("读取a.", s.Of(s.Font("monospace"), s.FontSize(14)), 0).Width
		changedStart = ui.ShapeText("读取", s.Of(s.Font("monospace"), s.FontSize(14)), 0).Width
		changedWidth = ui.ShapeText("b", s.Of(s.Font("monospace"), s.FontSize(14)), 0).Width
		MorphText(value)
	}, 400, 100)
	before := tt.Image()
	r, ok := tt.Find(value.Peek())
	if !ok {
		t.Fatal(tt.Texts())
	}
	value.Set("读取b.ts")
	tt.Frame()
	after := tt.Image()
	ink := 0
	for y := 0; y < int(r.H); y++ {
		for x := int(prefixWidth); x < int(r.W); x++ {

			a := before.RGBAAt(int(r.X)+x, int(r.Y)+y)
			b := after.RGBAAt(int(r.X)+x, int(r.Y)+y)
			if a != b {
				t.Fatal("stable suffix animated")
			}
			if a.R < 100 {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Fatal("suffix invisible")
	}
	// 2. 只有新字素从透明到可见，稳定文本无需等动画结束。
	initialInk := 0
	for y := 0; y < int(r.H); y++ {
		for x := int(changedStart); x < int(changedStart+changedWidth); x++ {
			if after.RGBAAt(x, y).R < 100 {
				initialInk++
			}
		}
	}
	tt.Advance(time.Second)
	finished := tt.Image()
	finalInk := 0
	for y := 0; y < int(r.H); y++ {
		for x := int(changedStart); x < int(changedStart+changedWidth); x++ {
			if finished.RGBAAt(x, y).R < 100 {
				finalInk++
			}
		}
	}
	if initialInk != 0 {
		t.Fatalf("changed glyph was not fully transparent at progress zero: %d pixels", initialInk)
	}
	if finalInk <= initialInk {
		t.Fatalf("changed glyph did not fade: %d -> %d", initialInk, finalInk)
	}
	// 3. 超长变化不做二次复杂度匹配或动画，但保留全文。
	value.Set(strings.Repeat("a", 300))
	tt.Frame()
	tt.Advance(time.Second)
	value.Set(strings.Repeat("b", 300))
	tt.Frame()
	if !tt.HasText(value.Peek()) || tt.FrameRequested() {
		t.Fatal("long text did not fall back to static display")
	}
}

// TestMotionPresets 验证两套微过渡时长与面板弹簧、滚动曲线互不干扰。
func TestMotionPresets(t *testing.T) {
	for _, tc := range []struct {
		id string
		ms int
	}{{"workbench", 120}, {"floating", 120}, {"sharp", 60}} {
		theme, _ := BuildTheme(tc.id, "one", false)
		m := theme.Motion
		if m.micro().Duration != time.Duration(tc.ms)*time.Millisecond || m.TooltipDelay != 600*time.Millisecond || m.Panel.Spring != ui.Snappy.Spring || m.Scroll.Spring != ui.Smooth.Spring || theme.Colors.Scrim != s.RGBA(0, 0, 0, .4) {
			t.Fatal(tc, m)
		}
	}
}

// TestDisclosureProgress 验证自定义正文读取同一套展开、收起进度。
func TestDisclosureProgress(t *testing.T) {
	for _, instant := range []bool{false, true} {
		open := ui.NewSignal(false)
		var progress *ui.Animated
		tt := ui.NewTester(func() { ApplyTheme(OneLight()); progress = DisclosureProgress(open, instant); Banner("Running") }, 390, 200)
		open.Set(true)
		tt.Frame()
		if (progress.Peek() == 1) != instant {
			t.Errorf("instant=%v progress=%v", instant, progress.Peek())
		}
		tt.Advance(time.Second)
		if progress.Peek() != 1 || !tt.HasText("Running") {
			t.Fatal(tt.Texts())
		}
		open.Set(false)
		tt.Advance(time.Second)
		if progress.Peek() != 0 {
			t.Fatal(progress.Peek())
		}
		tt.Close()
	}
}

// TestMorphTextSpans 验证跨阶段替换、同阶段增量和延时退出。
func TestMorphTextSpans(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		key, value := ui.NewSignal("call:plan"), ui.NewSignal("file")
		theme := OneLight()
		theme.Motion.Reduced = reduced
		const delay = 800 * time.Millisecond
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			MorphTextSpans(func() []ui.Span { return []ui.Span{{Text: value.Get(), Style: s.Font("monospace")}} }, MorphTextOpt{Key: key.Get, ExitDelay: delay})
		}, 160, 80)
		value.Set("file.go")
		tt.Frame()
		if !tt.HasText("file.go") || tt.FrameRequested() {
			t.Fatal("append animated", tt.Texts())
		}
		key.Set("call:run")
		value.Set("script.go")
		tt.Frame()
		if !tt.HasText("script.go") || tt.FrameRequested() == reduced {
			t.Fatal("phase did not transition", tt.Texts())
		}
		tt.Advance(time.Second)
		value.Set("")
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		if !tt.HasText("script.go") {
			t.Fatal("preview left before deadline", tt.Texts())
		}
		value.Set("script.go")
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText("script.go") {
			t.Fatal("returning content did not cancel exit")
		}
		value.Set("")
		tt.Frame()
		tt.Advance(time.Second)
		if tt.HasText("script.go") || tt.FrameRequested() {
			t.Fatal("preview did not settle", tt.Texts())
		}
		tt.Close()
	}
}
