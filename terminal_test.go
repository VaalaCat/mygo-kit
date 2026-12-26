package kit

import (
	"image/color"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	mygostyle "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// terminalCell 返回显示行 row、列 col 的格子文字和解析后的样式，供断言使用。
func terminalCell(s *TerminalState, theme Theme, row, col int) (string, terminalStyle) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cell := s.emu.CellAt(col, row)
	if cell == nil {
		return "", terminalStyle{}
	}
	return cell.Content, resolveTerminalStyle(cell.Style, theme)
}

// TestTerminalStateWrite 验证 SGR 颜色、属性、光标移动、回车覆盖、宽字符和滚动历史写入后的格子。
func TestTerminalStateWrite(t *testing.T) {
	// 1. 每项写入一段序列后检查屏幕文字，再检查指定格子的颜色或属性。
	theme := OneDark()
	colors := theme.Colors
	tests := []struct {
		name  string
		write string
		text  string
		row   int
		col   int
		cell  string
		want  terminalStyle
	}{
		{"basic color uses theme ansi", "\x1b[31mred\x1b[0m plain", "red plain", 0, 0, "r", terminalStyle{bg: mygostyle.Transparent, fg: colors.ANSI[1]}},
		{"reset returns default foreground", "\x1b[31mred\x1b[0m plain", "red plain", 0, 4, "p", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text}},
		{"bright color maps to upper palette", "\x1b[92mok", "ok", 0, 0, "o", terminalStyle{bg: mygostyle.Transparent, fg: colors.ANSI[10]}},
		{"256 color uses xterm cube", "\x1b[38;5;196mX", "X", 0, 0, "X", terminalStyle{bg: mygostyle.Transparent, fg: ansiColor(196, theme)}},
		{"256 color below 16 uses theme", "\x1b[38;5;9mX", "X", 0, 0, "X", terminalStyle{bg: mygostyle.Transparent, fg: colors.ANSI[9]}},
		{"truecolor foreground and background", "\x1b[38;2;10;20;30;48;2;200;210;220mX", "X", 0, 0, "X", terminalStyle{fg: mygostyle.RGB(10, 20, 30), bg: mygostyle.RGB(200, 210, 220)}},
		{"bold italic underline", "\x1b[1;3;4mX", "X", 0, 0, "X", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text, bold: true, italic: true, underline: true}},
		{"reverse swaps colors", "\x1b[7mX", "X", 0, 0, "X", terminalStyle{fg: colors.Canvas, bg: colors.Text}},
		{"faint blends toward background", "\x1b[2mX", "X", 0, 0, "X", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text.Mix(colors.Canvas, .5)}},
		{"cursor forward then print", "abc\r\x1b[2Cx", "abx", 0, 2, "x", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text}},
		{"cursor position then print", "\x1b[3;5Hz", "\n\n    z", 2, 4, "z", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text}},
		{"carriage return overwrites progress", "50%\r100%", "100%", 0, 0, "1", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text}},
		{"erase line", "hello\r\x1b[2Kx", "x", 0, 0, "x", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text}},
		{"wide character takes two columns", "中a", "中a", 0, 2, "a", terminalStyle{bg: mygostyle.Transparent, fg: colors.Text}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := NewTerminalState(5, 20)
			defer state.Close()
			state.Write([]byte(tc.write))
			if got := state.Text(); got != tc.text {
				t.Fatalf("text = %q want %q", got, tc.text)
			}
			got, style := terminalCell(state, theme, tc.row, tc.col)
			if got != tc.cell || style != tc.want {
				t.Fatalf("cell(%d,%d) = %q %+v want %q %+v", tc.row, tc.col, got, style, tc.cell, tc.want)
			}
		})
	}
	// 2. 超出屏幕的行进入滚动历史，Text 只返回屏幕。
	state := NewTerminalState(3, 10)
	defer state.Close()
	for i := 0; i < 10; i++ {
		state.Write([]byte("line" + string(rune('0'+i)) + "\r\n"))
	}
	if got := state.Text(); !strings.Contains(got, "line9") || strings.Contains(got, "line0") {
		t.Fatalf("screen = %q", got)
	}
	if state.emu.ScrollbackLen() < 7 {
		t.Fatalf("history = %d", state.emu.ScrollbackLen())
	}
}

// TestTerminalStateUTF8ControlStrings 验证控制串内的 UTF-8 不会提前结束控制串或进入屏幕。
func TestTerminalStateUTF8ControlStrings(t *testing.T) {
	tests := []struct{ name, sequence, title string }{
		{"osc0 spinner", "\x1b]0;⠂ Claude Code\x07", "⠂ Claude Code"},
		{"osc0 bel", "\x1b]0;✳ Claude Code\x07", "✳ Claude Code"},
		{"osc2 st", "\x1b]2;📝 中文 ✳\x1b\\", "📝 中文 ✳"},
		{"osc2 c1 st", "\x1b]2;✳ Claude Code\x9c", "✳ Claude Code"},
		{"cwd", "\x1b]7;file://host/tmp/✳dir\x1b\\", ""},
		{"hyperlink", "\x1b]8;;https://example.test/✳link\x1b\\", ""},
		{"dcs", "\x1bP+q✳payload\x1b\\", ""},
	}
	for _, tc := range tests {
		for _, bytewise := range []bool{false, true} {
			name := tc.name + "/chunk"
			if bytewise {
				name = tc.name + "/bytewise"
			}
			t.Run(name, func(t *testing.T) {
				state := NewTerminalState(5, 40)
				defer state.Close()
				data := []byte(tc.sequence + "prompt")
				if bytewise {
					for i := range data {
						state.Write(data[i : i+1])
					}
				} else {
					state.Write(data)
				}
				if got := state.Title(); got != tc.title {
					t.Errorf("title = %q, want %q", got, tc.title)
				}
				if got := state.Text(); got != "prompt" {
					t.Errorf("screen = %q, want prompt", got)
				}
			})
		}
	}
}

// TestTerminalStateGlyphColumns 验证常见终端字形占用的格数。
func TestTerminalStateGlyphColumns(t *testing.T) {
	for _, tc := range []struct {
		glyph string
		width int
	}{
		{"✳", 1}, {"✶", 1}, {"✻", 1}, {"✽", 1}, {"⏺", 1}, {"⎿", 1}, {"❯", 1}, {"⠂", 1},
		{"╭", 1}, {"╮", 1}, {"╰", 1}, {"╯", 1}, {"│", 1}, {"─", 1},
		{"😀", 2}, {"中", 2}, {"文", 2},
	} {
		t.Run(tc.glyph, func(t *testing.T) {
			state := NewTerminalState(1, 5)
			defer state.Close()
			state.Write([]byte(tc.glyph + "|"))
			if got := state.Text(); got != tc.glyph+"|" {
				t.Errorf("screen = %q", got)
			}
			if cell := state.emu.CellAt(tc.width, 0); cell == nil || cell.Content != "|" {
				t.Errorf("column %d = %v, want |", tc.width, cell)
			}
		})
	}
}

// TestTerminalStateRespondsToQueries 验证程序的光标位置查询由后台 goroutine 转给 OnInput，Write 不会阻塞。
func TestTerminalStateRespondsToQueries(t *testing.T) {
	// 1. 写入设备状态查询，等待应答经 OnInput 返回。
	state := NewTerminalState(5, 20)
	defer state.Close()
	got := make(chan string, 1)
	handler := func(data []byte) { got <- string(data) }
	state.input.Store(&TerminalOpt{OnInput: handler})
	state.Write([]byte("ab\x1b[6n"))
	if reply := <-got; reply != "\x1b[1;3R" {
		t.Fatalf("reply = %q", reply)
	}
}

// TestEncodeTerminalKey 验证按键到 xterm 序列的编码。
func TestEncodeTerminalKey(t *testing.T) {
	tests := []struct {
		name  string
		goos  string
		app   bool
		mods  ui.Modifiers
		key   ui.Key
		want  string
		wantK bool
	}{
		{"enter", "linux", false, 0, ui.KeyEnter, "\r", true},
		{"backspace", "linux", false, 0, ui.KeyBackspace, "\x7f", true},
		{"tab", "linux", false, 0, ui.KeyTab, "\t", true},
		{"shift tab", "linux", false, ui.Shift, ui.KeyTab, "\x1b[Z", true},
		{"escape", "linux", false, 0, ui.KeyEscape, "\x1b", true},
		{"up", "linux", false, 0, ui.KeyUp, "\x1b[A", true},
		{"left", "linux", false, 0, ui.KeyLeft, "\x1b[D", true},
		{"up in application mode", "linux", true, 0, ui.KeyUp, "\x1bOA", true},
		{"ctrl right", "linux", false, ui.Ctrl, ui.KeyRight, "\x1b[1;5C", true},
		{"home", "linux", false, 0, ui.KeyHome, "\x1b[H", true},
		{"end in application mode", "linux", true, 0, ui.KeyEnd, "\x1bOF", true},
		{"page up", "linux", false, 0, ui.KeyPageUp, "\x1b[5~", true},
		{"page down", "linux", false, 0, ui.KeyPageDown, "\x1b[6~", true},
		{"insert", "linux", false, 0, ui.KeyInsert, "\x1b[2~", true},
		{"delete", "linux", false, 0, ui.KeyDelete, "\x1b[3~", true},
		{"shift delete", "linux", false, ui.Shift, ui.KeyDelete, "\x1b[3;2~", true},
		{"f1", "linux", false, 0, ui.KeyF1, "\x1bOP", true},
		{"f4", "linux", false, 0, ui.KeyF4, "\x1bOS", true},
		{"f5", "linux", false, 0, ui.KeyF5, "\x1b[15~", true},
		{"f12", "linux", false, 0, ui.KeyF12, "\x1b[24~", true},
		{"ctrl f1", "linux", false, ui.Ctrl, ui.KeyF1, "\x1b[1;5P", true},
		{"ctrl a", "linux", false, ui.Ctrl, ui.KeyA, "\x01", true},
		{"ctrl c", "linux", false, ui.Ctrl, ui.KeyC, "\x03", true},
		{"ctrl z", "linux", false, ui.Ctrl, ui.KeyZ, "\x1a", true},
		{"ctrl space", "linux", false, ui.Ctrl, ui.KeySpace, "\x00", true},
		{"ctrl left bracket", "linux", false, ui.Ctrl, ui.KeyBracketLeft, "\x1b", true},
		{"alt b", "linux", false, ui.Alt, ui.KeyB, "\x1bb", true},
		{"alt shift b", "linux", false, ui.Alt | ui.Shift, ui.KeyB, "\x1bB", true},
		{"alt ctrl b", "linux", false, ui.Alt | ui.Ctrl, ui.KeyB, "\x1b\x02", true},
		{"alt backspace", "linux", false, ui.Alt, ui.KeyBackspace, "\x1b\x7f", true},
		{"mac delete to start", "darwin", false, ui.Super, ui.KeyBackspace, "\x15", true},
		{"mac line start", "darwin", false, ui.Super, ui.KeyLeft, "\x01", true},
		{"mac line end", "darwin", false, ui.Super, ui.KeyRight, "\x05", true},
		{"mac delete word", "darwin", false, ui.Alt, ui.KeyBackspace, "\x1b\x7f", true},
		{"mac previous word", "darwin", false, ui.Alt, ui.KeyLeft, "\x1bb", true},
		{"mac next word", "darwin", false, ui.Alt, ui.KeyRight, "\x1bf", true},
		{"mac other command left to app", "darwin", false, ui.Super | ui.Shift, ui.KeyLeft, "", false},
		{"linux super left to app", "linux", false, ui.Super, ui.KeyBackspace, "", false},
		{"windows super left to app", "windows", false, ui.Super, ui.KeyRight, "", false},
		{"linux alt left", "linux", false, ui.Alt, ui.KeyLeft, "\x1b[1;3D", true},
		{"mac option types text", "darwin", false, ui.Alt, ui.KeyB, "", false},
		{"windows altgr types text", "windows", false, ui.Ctrl | ui.Alt, ui.KeyQ, "", false},
		{"plain letter waits for text", "linux", false, 0, ui.KeyA, "", false},
		{"shift letter waits for text", "linux", false, ui.Shift, ui.KeyA, "", false},
		{"ctrl digit has no sequence", "linux", false, ui.Ctrl, ui.Key1, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := encodeTerminalKey(tc.goos, tc.app, false, tc.mods, tc.key)
			if got != tc.want || ok != tc.wantK {
				t.Fatalf("got %q,%v want %q,%v", got, ok, tc.want, tc.wantK)
			}
		})
	}
}

// TestAlternateScreenKeys 验证全屏应用仍能收到原本的方向键，不被 shell 快捷键替换。
func TestAlternateScreenKeys(t *testing.T) {
	for _, tc := range []struct {
		mods ui.Modifiers
		key  ui.Key
		want string
		ok   bool
	}{{ui.Alt, ui.KeyRight, "\x1b[1;3C", true}, {ui.Super, ui.KeyBackspace, "", false}} {
		if got, ok := encodeTerminalKey("darwin", true, true, tc.mods, tc.key); got != tc.want || ok != tc.ok {
			t.Errorf("%v + %v = %q, %v", tc.mods, tc.key, got, ok)
		}
	}
}

// TestTerminalClipboardAction 验证复制粘贴快捷键只在各平台约定的修饰键下触发。
func TestTerminalClipboardAction(t *testing.T) {
	tests := []struct {
		name string
		goos string
		mods ui.Modifiers
		key  ui.Key
		want string
	}{
		{"mac cmd c", "darwin", ui.Super, ui.KeyC, "copy"},
		{"mac cmd v", "darwin", ui.Super, ui.KeyV, "paste"},
		{"mac ctrl c is interrupt", "darwin", ui.Ctrl, ui.KeyC, ""},
		{"linux ctrl shift c", "linux", ui.Ctrl | ui.Shift, ui.KeyC, "copy"},
		{"linux ctrl shift v", "linux", ui.Ctrl | ui.Shift, ui.KeyV, "paste"},
		{"linux ctrl c is interrupt", "linux", ui.Ctrl, ui.KeyC, ""},
		{"linux other key", "linux", ui.Ctrl | ui.Shift, ui.KeyX, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := terminalClipboardAction(tc.goos, tc.mods, tc.key); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

// terminalFixture 是挂载终端的离屏窗口，记录输入字节、行列数变化和字符格尺寸。
type terminalFixture struct {
	mu      sync.Mutex
	state   *TerminalState
	inputs  []string
	resizes [][2]int
	metrics terminalMetrics
	tester  *ui.Tester
}

// newTerminalFixture 创建 width×height 的窗口，并点击终端使其获得焦点。
func newTerminalFixture(t *testing.T, width, height int, touch ...bool) *terminalFixture {
	t.Helper()
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	f := &terminalFixture{state: NewTerminalState(24, 80)}
	t.Cleanup(f.state.Close)
	f.tester = ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: len(touch) > 0 && touch[0]})
		ApplyTheme(theme)
		f.metrics = terminalCellMetrics(theme)
		Terminal(f.state, TerminalOpt{
			OnInput:  func(data []byte) { f.mu.Lock(); f.inputs = append(f.inputs, string(data)); f.mu.Unlock() },
			OnResize: func(rows, cols int) { f.resizes = append(f.resizes, [2]int{rows, cols}) },
		})
	}, float32(width), float32(height))
	t.Cleanup(f.tester.Close)
	f.tester.ClickAt(ui.Point{X: float32(width) / 2, Y: float32(height) / 2})
	return f
}

// typed 返回至今收到的全部输入字节。
func (f *terminalFixture) typed() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.inputs, "")
}

// TestTerminalResize 验证元素尺寸换算成行列数后通知应用并调整模拟器，改变窗口大小会再次通知。
func TestTerminalResize(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		resizeTo      [2]int
	}{
		{"initial layout", 640, 400, [2]int{}},
		{"window grows", 640, 400, [2]int{800, 600}},
		{"window shrinks", 640, 400, [2]int{320, 160}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, tc.width, tc.height)
			width, height := tc.width, tc.height
			if tc.resizeTo != [2]int{} {
				width, height = tc.resizeTo[0], tc.resizeTo[1]
				f.tester.Resize(float32(width), float32(height))
			}
			wantRows := int((float32(height) - 2*f.metrics.padY) / f.metrics.cellHeight)
			wantCols := int((float32(width) - 2*f.metrics.padX) / f.metrics.cellWidth)
			if len(f.resizes) == 0 || f.resizes[len(f.resizes)-1] != [2]int{wantRows, wantCols} {
				t.Fatalf("resizes = %v want last %d×%d", f.resizes, wantRows, wantCols)
			}
			if rows, cols := f.state.Size(); rows != wantRows || cols != wantCols {
				t.Fatalf("state size = %d×%d want %d×%d", rows, cols, wantRows, wantCols)
			}
			if f.metrics.cellHeight != 17 {
				t.Fatalf("cell height = %v", f.metrics.cellHeight)
			}
		})
	}
	// 一份初始 24×80 的状态在窗口 640×400 下得到 23 行，行数与字符格高度一致。
	f := newTerminalFixture(t, 640, 400)
	if rows, _ := f.state.Size(); rows != 23 {
		t.Fatalf("rows = %d", rows)
	}
}

// TestTerminalResizeKeepsCursorVisible 验证面板变矮后光标所在行仍在可见区底部：多出的顶部行进入滚动历史，回看中的用户位置不被拉回底部。
func TestTerminalResizeKeepsCursorVisible(t *testing.T) {
	// 1. 每项先写入内容，再把窗口缩到 160 高，检查屏幕最后一行、光标行和滚动偏移。
	lines := func(n int) string {
		var b strings.Builder
		for i := range n {
			b.WriteString("line" + strconv.Itoa(i) + "\r\n")
		}
		return b.String()
	}
	tests := []struct {
		name       string
		write      string
		scrollBack int
		wantLast   string
		wantBottom bool
		wantScroll bool
	}{
		{"prompt below the new screen stays in view", lines(20) + "$ ", 0, "$", true, false},
		{"cursor already inside the new screen is untouched", "top\r\nsecond", 0, "second", false, false},
		{"user reading history keeps the position", lines(60) + "$ ", 5, "", true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 640, 400)
			f.state.Write([]byte(tc.write))
			f.tester.Frame()
			if tc.scrollBack > 0 {
				f.tester.Scroll(ui.Point{X: 100, Y: 100}, 0, -float32(tc.scrollBack)*f.metrics.cellHeight)
			}
			f.tester.Resize(640, 160)
			rows, _ := f.state.Size()
			if rows >= 24 {
				t.Fatalf("rows = %d, terminal did not shrink", rows)
			}
			f.state.mu.Lock()
			cursorRow := f.state.emu.CursorPosition().Y
			offset := f.state.scrollOffset
			f.state.mu.Unlock()
			if tc.wantBottom && cursorRow != rows-1 {
				t.Fatalf("cursor row = %d want %d", cursorRow, rows-1)
			}
			if tc.wantLast != "" {
				screen := strings.Split(f.state.Text(), "\n")
				if got := screen[len(screen)-1]; got != tc.wantLast {
					t.Fatalf("last screen line = %q want %q; screen %q", got, tc.wantLast, screen)
				}
			}
			if !tc.wantScroll && offset != 0 {
				t.Fatalf("scroll offset = %d want 0", offset)
			}
			if tc.wantScroll && offset < tc.scrollBack {
				t.Fatalf("scroll offset = %d want at least %d", offset, tc.scrollBack)
			}
		})
	}
}

// TestTerminalInput 验证文字、输入法上屏、控制键、方向键模式和回看后输入回到底部。
func TestTerminalInput(t *testing.T) {
	tests := []struct {
		name string
		run  func(*terminalFixture)
		want string
	}{
		{"typed text", func(f *terminalFixture) { f.tester.Type("ls -la") }, "ls -la"},
		{"unicode text", func(f *terminalFixture) { f.tester.Type("héllo") }, "héllo"},
		{"ime commit", func(f *terminalFixture) { f.tester.Compose("ni", 2); f.tester.Type("你好") }, "你好"},
		{"multiline commit LF", func(f *terminalFixture) { f.tester.Type("a\nb") }, "a\rb"},
		{"multiline commit CRLF", func(f *terminalFixture) { f.tester.Type("a\r\nb") }, "a\rb"},
		{"multiline commit bracketed", func(f *terminalFixture) { f.state.Write([]byte("\x1b[?2004h")); f.tester.Type("a\t\r\nb\x00") }, "\x1b[200~a\rb\x1b[201~"},
		{"LF commit bracketed", func(f *terminalFixture) { f.state.Write([]byte("\x1b[?2004h")); f.tester.Type("\n") }, "\x1b[200~\r\x1b[201~"},
		{"CRLF commit bracketed", func(f *terminalFixture) { f.state.Write([]byte("\x1b[?2004h")); f.tester.Type("\r\n") }, "\x1b[200~\r\x1b[201~"},
		{"physical enter with bracketed mode", func(f *terminalFixture) { f.state.Write([]byte("\x1b[?2004h")); f.tester.Key(0, ui.KeyEnter) }, "\r"},
		{"enter", func(f *terminalFixture) { f.tester.Key(0, ui.KeyEnter) }, "\r"},
		{"ctrl c", func(f *terminalFixture) { f.tester.Key(ui.Ctrl, ui.KeyC) }, "\x03"},
		{"arrow up", func(f *terminalFixture) { f.tester.Key(0, ui.KeyUp) }, "\x1b[A"},
		{"application cursor mode", func(f *terminalFixture) { f.state.Write([]byte("\x1b[?1h")); f.tester.Key(0, ui.KeyUp) }, "\x1bOA"},
		{"typed key does not double send", func(f *terminalFixture) { f.tester.Key(0, ui.KeyA); f.tester.Type("a") }, "a"},
		{"paste normalizes newlines", func(f *terminalFixture) { f.tester.SetClipboard("a\nb"); f.tester.Key(ui.Ctrl|ui.Shift, ui.KeyV) }, "a\rb"},
		{"bracketed paste", func(f *terminalFixture) {
			f.state.Write([]byte("\x1b[?2004h"))
			f.tester.SetClipboard("x")
			f.tester.Command("paste")
		}, "\x1b[200~x\x1b[201~"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 640, 400)
			tc.run(f)
			if got := f.typed(); got != tc.want {
				t.Fatalf("input = %q want %q", got, tc.want)
			}
		})
	}
}

// TestTerminalKeyHandling 验证文字键交给输入法，控制键直接发送给终端。
func TestTerminalKeyHandling(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mods   ui.Modifiers
		key    ui.Key
		bytes  string
		commit string
	}{
		{"letter", 0, ui.KeyA, "", "a"},
		{"shifted number", ui.Shift, ui.Key1, "", "!"},
		{"space", 0, ui.KeySpace, "", " "},
		{"IME commit", 0, ui.KeyA, "", "中文"},
		{"enter", 0, ui.KeyEnter, "\r", ""},
		{"ctrl-c", ui.Ctrl, ui.KeyC, "\x03", ""},
		{"up", 0, ui.KeyUp, "\x1b[A", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 320, 160)
			var sent string
			opt := TerminalOpt{OnInput: func(data []byte) { sent += string(data) }}
			handled := f.state.handleKeyDown(ui.KeyEvent{Key: tc.key, Mods: tc.mods}, opt)
			if handled != (tc.bytes != "") || sent != tc.bytes {
				t.Fatalf("handled=%v, sent=%q, want %q", handled, sent, tc.bytes)
			}
			if tc.commit != "" {
				f.tester.Type(tc.commit)
				if got := f.typed(); got != tc.commit {
					t.Fatalf("commit = %q, want %q", got, tc.commit)
				}
			}
		})
	}
}

// TestTerminalOutputCaret 验证后台输出推动输入法候选框移动，组字不提前发送。
func TestTerminalOutputCaret(t *testing.T) {
	// 1. 从后台写入宽字符和换行，检查输入法看到的光标位置。
	f := newTerminalFixture(t, 640, 400)
	for _, tc := range []struct {
		output   string
		row, col int
	}{{"中", 0, 2}, {"\r\nabc", 1, 3}} {
		done := make(chan struct{})
		go func() { f.state.Write([]byte(tc.output)); close(done) }()
		<-done
		f.tester.Frame()
		caret, ok := f.tester.TextCaret()
		if !ok || caret.X != f.metrics.padX+float32(tc.col)*f.metrics.cellWidth || caret.Y != f.metrics.padY+float32(tc.row)*f.metrics.cellHeight {
			t.Fatalf("%q: caret=%v active=%v", tc.output, caret, ok)
		}
	}
	// 2. 组字取消不向程序发送文字。
	f.tester.Compose("ni", 2)
	f.tester.Compose("", 0)
	if got := f.typed(); got != "" {
		t.Fatalf("preedit sent %q", got)
	}
}

// TestTerminalSelectionAndScroll 验证拖动选择后复制、回看历史时输入回到底部、取消选择。
func TestTerminalSelectionAndScroll(t *testing.T) {
	f := newTerminalFixture(t, 640, 400)
	m := f.metrics
	f.state.Write([]byte("hello world\r\nsecond line"))
	f.tester.Frame()
	origin := func(row, col int) (float32, float32) {
		return m.padX + (float32(col)+.5)*m.cellWidth, m.padY + (float32(row)+.5)*m.cellHeight
	}
	// 1. 从第一行第 7 列拖到第二行第 5 列，复制得到跨行文字。
	x0, y0 := origin(0, 6)
	x1, y1 := origin(1, 5)
	f.tester.Press(ui.Point{X: x0, Y: y0}, 0)
	f.tester.MoveTo(ui.Point{X: x1, Y: y1})
	f.tester.Release(ui.Point{X: x1, Y: y1})
	f.tester.Key(ui.Ctrl|ui.Shift, ui.KeyC)
	if got := f.tester.Clipboard(); got != "world\nsecond" {
		t.Fatalf("clipboard = %q", got)
	}
	// 2. 单击取消选择，复制不覆盖剪贴板。
	f.tester.SetClipboard("kept")
	f.tester.Advance(time.Second)
	f.tester.ClickAt(ui.Point{X: x0, Y: y0})
	f.tester.Key(ui.Ctrl|ui.Shift, ui.KeyC)
	if got := f.tester.Clipboard(); got != "kept" {
		t.Fatalf("clipboard after click = %q", got)
	}
	// 3. 写满历史后滚轮向上回看，输入后回到底部。
	for i := 0; i < 60; i++ {
		f.state.Write([]byte("history\r\n"))
	}
	f.tester.Frame()
	f.tester.Scroll(ui.Point{X: 100, Y: 100}, 0, -5*m.cellHeight)
	f.state.mu.Lock()
	offset := f.state.scrollOffset
	f.state.mu.Unlock()
	if offset != 5 {
		t.Fatalf("scroll offset = %d", offset)
	}
	f.tester.Type("x")
	f.state.mu.Lock()
	offset = f.state.scrollOffset
	f.state.mu.Unlock()
	if offset != 0 {
		t.Fatalf("offset after input = %d", offset)
	}
}

// cellCenter 返回显示行 row、列 col 的格子中心，坐标相对终端元素。
func (f *terminalFixture) cellCenter(row, col int) (float32, float32) {
	return f.metrics.padX + (float32(col)+.5)*f.metrics.cellWidth, f.metrics.padY + (float32(row)+.5)*f.metrics.cellHeight
}

// terminalCursorReport 匹配模拟器对光标位置查询的应答。
var terminalCursorReport = regexp.MustCompile(`\x1b\[\d+;\d+R$`)

// drainInput 返回并清空至今收到的输入：模拟器的应答按顺序经过同一条管道，
// 追加一次光标位置查询，等它的应答到达就说明在它之前的字节都已交给 OnInput。
func (f *terminalFixture) drainInput(t *testing.T) string {
	t.Helper()
	f.state.Write([]byte("\x1b[6n"))
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		f.mu.Lock()
		got := strings.Join(f.inputs, "")
		if terminalCursorReport.MatchString(got) {
			f.inputs = nil
			f.mu.Unlock()
			return terminalCursorReport.ReplaceAllString(got, "")
		}
		f.mu.Unlock()
	}
	t.Fatal("cursor report did not arrive")
	return ""
}

// TestTerminalMouse 验证程序开启鼠标上报后，点击、拖动、移动、滚轮和修饰键按 SGR 编码交给 OnInput，未开启时不产生输入。
func TestTerminalMouse(t *testing.T) {
	// 1. 格子 (行 2, 列 3) 在 SGR 里是 1 起算的 X=4、Y=3；(行 2, 列 5) 是 X=6。
	tests := []struct {
		name  string
		modes string
		run   func(f *terminalFixture)
		want  string
	}{
		{"no mouse mode sends nothing", "", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.ClickAt(ui.Point{X: x, Y: y})
			f.tester.Scroll(ui.Point{X: x, Y: y}, 0, -f.metrics.cellHeight)
		}, ""},
		{"click and release", "\x1b[?1000h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.ClickAt(ui.Point{X: x, Y: y})
		}, "\x1b[<0;4;3M\x1b[<0;4;3m"},
		{"secondary button", "\x1b[?1000h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.RightClickAt(ui.Point{X: x, Y: y})
		}, "\x1b[<2;4;3M\x1b[<2;4;3m"},
		{"x10 reports press only", "\x1b[?9h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.ClickAt(ui.Point{X: x, Y: y})
		}, "\x1b[<0;4;3M"},
		{"ctrl modifier", "\x1b[?1000h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.Press(ui.Point{X: x, Y: y}, ui.Ctrl)
			f.tester.Release(ui.Point{X: x, Y: y})
		}, "\x1b[<16;4;3M\x1b[<16;4;3m"},
		{"wheel up and down", "\x1b[?1000h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.Scroll(ui.Point{X: x, Y: y}, 0, -f.metrics.cellHeight)
			f.tester.Scroll(ui.Point{X: x, Y: y}, 0, 2*f.metrics.cellHeight)
		}, "\x1b[<64;4;3M\x1b[<65;4;3M\x1b[<65;4;3M"},
		{"drag reports motion in button event mode", "\x1b[?1002h\x1b[?1006h", func(f *terminalFixture) {
			x0, y0 := f.cellCenter(2, 3)
			x1, y1 := f.cellCenter(2, 5)
			f.tester.Press(ui.Point{X: x0, Y: y0}, 0)
			f.tester.MoveTo(ui.Point{X: x1, Y: y1})
			f.tester.MoveTo(ui.Point{X: x1 + 1, Y: y1})
			f.tester.Release(ui.Point{X: x1, Y: y1})
		}, "\x1b[<0;4;3M\x1b[<32;6;3M\x1b[<0;6;3m"},
		{"drag is not reported in normal mode", "\x1b[?1000h\x1b[?1006h", func(f *terminalFixture) {
			x0, y0 := f.cellCenter(2, 3)
			x1, y1 := f.cellCenter(2, 5)
			f.tester.Press(ui.Point{X: x0, Y: y0}, 0)
			f.tester.MoveTo(ui.Point{X: x1, Y: y1})
			f.tester.Release(ui.Point{X: x1, Y: y1})
		}, "\x1b[<0;4;3M\x1b[<0;6;3m"},
		{"plain motion needs any event mode", "\x1b[?1002h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.MoveTo(ui.Point{X: x, Y: y})
		}, ""},
		{"plain motion in any event mode", "\x1b[?1003h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.MoveTo(ui.Point{X: x, Y: y})
			f.tester.MoveTo(ui.Point{X: x + 1, Y: y})
		}, "\x1b[<35;4;3M"},
		{"mouse mode reset stops reporting", "\x1b[?1000h\x1b[?1006h\x1b[?1000l", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.ClickAt(ui.Point{X: x, Y: y})
		}, ""},
		{"shift click stays local", "\x1b[?1000h\x1b[?1006h", func(f *terminalFixture) {
			x, y := f.cellCenter(2, 3)
			f.tester.Press(ui.Point{X: x, Y: y}, ui.Shift)
			f.tester.Release(ui.Point{X: x, Y: y})
		}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 640, 400)
			f.state.Write([]byte(tc.modes))
			f.tester.Frame()
			f.drainInput(t)
			tc.run(f)
			if got := f.drainInput(t); got != tc.want {
				t.Fatalf("input = %q want %q", got, tc.want)
			}
		})
	}
}

// TestTerminalMouseKeepsLocalActionsWithShift 验证开启鼠标上报时，Shift+拖动仍然本地选择，Shift+滚轮仍然回看历史，且都不发给程序。
func TestTerminalMouseKeepsLocalActionsWithShift(t *testing.T) {
	f := newTerminalFixture(t, 640, 400)
	for i := 0; i < 60; i++ {
		f.state.Write([]byte("history\r\n"))
	}
	f.state.Write([]byte("\x1b[2J\x1b[Hhello world\x1b[?1000h\x1b[?1006h"))
	f.tester.Frame()
	// 1. 按住 Shift 在程序开启鼠标上报时选择并滚动。
	x0, y0 := f.cellCenter(0, 6)
	x1, y1 := f.cellCenter(0, 10)
	f.drainInput(t)
	f.tester.Press(ui.Point{X: x0, Y: y0}, ui.Shift)
	f.tester.MoveTo(ui.Point{X: x1, Y: y1})
	f.tester.Release(ui.Point{X: x1, Y: y1})
	f.tester.Wheel(ui.Point{X: x0, Y: y0}, 0, -3*f.metrics.cellHeight, true, ui.Shift)
	f.tester.Key(ui.Ctrl|ui.Shift, ui.KeyC)
	if got := f.tester.Clipboard(); got != "world" {
		t.Fatalf("clipboard = %q", got)
	}
	f.state.mu.Lock()
	offset := f.state.scrollOffset
	f.state.mu.Unlock()
	if offset != 3 {
		t.Fatalf("scroll offset = %d", offset)
	}
	if got := f.drainInput(t); got != "" {
		t.Fatalf("input = %q", got)
	}
}

// TestTerminalWordAndLineSelection 验证没有鼠标上报时，双击选中单词，三击选中整行。
func TestTerminalWordAndLineSelection(t *testing.T) {
	tests := []struct {
		name   string
		clicks int
		row    int
		col    int
		want   string
	}{
		{"double click selects word", 2, 0, 7, "world"},
		{"double click at word start", 2, 0, 6, "world"},
		{"double click selects path", 2, 1, 5, "/usr/bin/go"},
		{"double click stops at quote", 2, 2, 3, "flag"},
		{"triple click selects line", 3, 1, 5, "/usr/bin/go --flag"},
		{"single click selects nothing", 1, 0, 7, "kept"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 640, 400)
			f.state.Write([]byte("hello world\r\n/usr/bin/go --flag\r\n\"flag\" (x)"))
			f.tester.Frame()
			f.tester.SetClipboard("kept")
			x, y := f.cellCenter(tc.row, tc.col)
			f.tester.ClickCount(ui.Point{X: x, Y: y}, tc.clicks)
			f.tester.Key(ui.Ctrl|ui.Shift, ui.KeyC)
			if got := f.tester.Clipboard(); got != tc.want {
				t.Fatalf("clipboard = %q want %q", got, tc.want)
			}
		})
	}
}

// TestTerminalPaint 验证颜色、背景和光标真实绘制到像素：红色文字所在格有红色像素，聚焦光标是实心块，失焦为空心框。
func TestTerminalPaint(t *testing.T) {
	theme := OneLight()
	tests := []struct {
		name    string
		write   string
		focused bool
		pixel   func(m terminalMetrics) (int, int)
		want    func(*testing.T, [4]uint8)
	}{
		{"background cell is filled", "\x1b[44m \x1b[0m", false, func(m terminalMetrics) (int, int) { return int(m.padX + m.cellWidth/2), int(m.padY + 3) }, func(t *testing.T, got [4]uint8) {
			want := theme.Colors.ANSI[4]
			if got != [4]uint8{want.R, want.G, want.B, 255} {
				t.Fatalf("background pixel = %v want %v", got, want)
			}
		}},
		{"focused block cursor is solid", "", true, func(m terminalMetrics) (int, int) { return int(m.padX + 1), int(m.padY + 8) }, func(t *testing.T, got [4]uint8) {
			want := theme.Colors.Text
			if got != [4]uint8{want.R, want.G, want.B, 255} {
				t.Fatalf("cursor pixel = %v want %v", got, want)
			}
		}},
		{"unfocused cursor is hollow", "", false, func(m terminalMetrics) (int, int) { return int(m.padX + m.cellWidth/2), int(m.padY + 8) }, func(t *testing.T, got [4]uint8) {
			want := theme.Colors.Canvas
			if got != [4]uint8{want.R, want.G, want.B, 255} {
				t.Fatalf("hollow cursor center = %v want %v", got, want)
			}
		}},
		{"hidden cursor draws nothing", "\x1b[?25l", true, func(m terminalMetrics) (int, int) { return int(m.padX + 1), int(m.padY + 8) }, func(t *testing.T, got [4]uint8) {
			want := theme.Colors.Canvas
			if got != [4]uint8{want.R, want.G, want.B, 255} {
				t.Fatalf("hidden cursor pixel = %v want %v", got, want)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 640, 400)
			if !tc.focused {
				f.tester.SetFocused(false)
			}
			f.state.Write([]byte(tc.write))
			f.tester.Frame()
			x, y := tc.pixel(f.metrics)
			px := f.tester.Image().RGBAAt(x, y)
			tc.want(t, [4]uint8{px.R, px.G, px.B, px.A})
		})
	}
}

// TestTerminalThemeSwitch 检查终端切换预设时用新主题重画已存在的 ANSI 格子。
func TestTerminalThemeSwitch(t *testing.T) {
	state := NewTerminalState(24, 80)
	t.Cleanup(state.Close)
	theme := OneLight()
	selected := ui.NewSignal(theme)
	var metrics terminalMetrics
	tt := ui.NewTester(func() {
		Themed(selected.Get, func() {
			metrics = terminalCellMetrics(GetTheme())
			Terminal(state, TerminalOpt{}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
		})
	}, 240, 100)
	defer tt.Close()
	state.Write([]byte("\x1b[44m \x1b[0m\x1b[?25l"))
	for _, tc := range []struct {
		id, palette string
		dark        bool
	}{{"workbench", "one", false}, {"workbench", "gruvbox", false}, {"workbench", "tokyo-night", true}} {
		theme, _ = BuildTheme(tc.id, tc.palette, tc.dark)
		selected.Set(theme)
		tt.Frame()
		for _, point := range []struct {
			x    float32
			want mygostyle.Color
		}{{metrics.padX + metrics.cellWidth/2, theme.Colors.ANSI[4]}, {metrics.padX + 2*metrics.cellWidth, theme.Colors.Canvas}} {
			if !pixelNear(tt, point.x, metrics.padY+3, point.want, 0) {
				t.Errorf("%s pixel (%v,%v) = %v, want %v", tc.id, point.x, metrics.padY+3, tt.Image().RGBAAt(int(point.x), int(metrics.padY+3)), point.want)
			}
		}
	}
}

// TestKeyboardAccessoryBarLayout 检查窄屏的键位、文本留白与展开时的焦点。
func TestKeyboardAccessoryBarLayout(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, style, paste string
		width              int
		bodySize           float32
	}{{"English", "workbench", "Paste", 320, 0}, {"Chinese", "workbench", "粘贴", 320, 0}, {"Floating", "floating", "Paste", 390, 0}, {"large body", "workbench", "Paste", 320, 24}, {"desktop", "workbench", "Paste", 320, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 挂载主行和第二行。
			theme, _ := BuildTheme(tc.style, "one", false, ThemeOptions{Touch: true, BodySize: tc.bodySize})
			ctrl := ui.NewSignal(false)
			main := []AccessoryKey{
				{Label: "Hide", Icon: IconChevronDown}, {Label: tc.paste, Icon: IconClipboard}, {Label: "Esc"}, {Label: "Tab"},
				{Label: "Ctrl", Selected: ctrl.Get, OnClick: func() { ctrl.Set(!ctrl.Peek()) }}, {Label: "Enter"}, {Label: "Move", OnSwipe: func(ui.Key) {}},
			}
			if tc.name == "desktop" {
				main = []AccessoryKey{{Label: "Hide", Icon: IconChevronDown}, {Label: "Esc"}, {Label: "Tab"}, main[4], main[6], {Label: "Alt"}, {Label: "Super"}}
			}
			more := []AccessoryKey{{Label: "Home"}, {Label: "End"}, {Label: "Ctrl+C"}, {Label: "Ctrl+D"}, {Label: "Ctrl+Z"},
				{Label: ";"}, {Label: "|"}, {Label: "<"}, {Label: ">"}, {Label: "&"}}
			var field ui.Element
			var extraClicks int
			for i := range more {
				more[i].OnClick = func() { extraClicks++ }
			}
			tester := ui.NewTester(func() {
				ApplyTheme(theme)
				theme.TextRole(ui.Current().Root(), TextUI)
				ui.Column().Style(mygostyle.Height(mygostyle.Fill)).Children(func() {
					field = ui.TextInput(ui.NewSignal("")).Element.Style(mygostyle.Grow(1))
					KeyboardAccessoryBar(KeyboardAccessoryBarOpt{Keys: main, MoreKeys: more, MoreLabel: "More"})
				})
			}, float32(tc.width), 180)
			defer tester.Close()
			field.Focus()
			tester.Frame()

			// 2. 每个键使用独立热区，文字两侧保留完整内边距。
			gap := theme.Space(1)
			checkRow := func(keys []AccessoryKey, inset float32) {
				t.Helper()
				var right, rowY float32
				for i, key := range keys {
					button, ok := tester.AccessByRole(ui.RoleButton, key.Label)
					r := button.Bounds
					if !ok || r.X < right || r.X+r.W > float32(tc.width) || r.H >= theme.Metrics.ControlHeight || (i > 0 && r.Y != rowY) {
						t.Fatalf("%q 热区无效：%v（屏宽 %d）", key.Label, r, tc.width)
					}
					if key.Icon == nil && key.OnSwipe == nil {
						ink := ui.ShapeText(key.Label, mygostyle.Of(mygostyle.Font(theme.Typography.Font), mygostyle.FontSize(theme.Typography.terminalKey.Size), mygostyle.FontWeight(400)), 0).Width
						if r.W+1 < ink+2*inset {
							t.Fatalf("%q 截断或未留白：%v（文字宽 %v）", key.Label, r, ink)
						}
					}
					right, rowY = r.X+r.W, r.Y
				}
			}
			checkRow(append(main, AccessoryKey{Label: "More", Icon: IconEllipsis}), gap/4)
			first, _ := tester.AccessByRole(ui.RoleButton, "Hide")
			for _, key := range append(main[1:], AccessoryKey{Label: "More"}) {
				label := key.Label
				button, _ := tester.AccessByRole(ui.RoleButton, label)
				if max(button.Bounds.W-first.Bounds.W, first.Bounds.W-button.Bounds.W) > 1 {
					t.Fatalf("%q 宽度 %v，起始键宽度 %v", label, button.Bounds.W, first.Bounds.W)
				}
			}
			if button, _ := tester.AccessByRole(ui.RoleButton, "More"); button.Expanded {
				t.Fatal("更多按钮初始应为折叠")
			}
			closed, _ := tester.AccessByRole(ui.RoleButton, "More")
			tester.FingerDown(closed.Bounds.Center())
			tester.FingerUp(closed.Bounds.Center())
			if extraClicks != 0 || !field.Focused() {
				t.Fatal("展开时误触或失焦")
			}
			if button, _ := tester.AccessByRole(ui.RoleButton, "More"); !button.Expanded {
				t.Fatal("更多按钮没有公开展开状态")
			}
			checkRow(more[:5], gap)
			esc, _ := tester.AccessByRole(ui.RoleButton, "Esc")
			home, _ := tester.AccessByRole(ui.RoleButton, "Home")
			if esc.Bounds.Y+esc.Bounds.H+gap != home.Bounds.Y || home.Bounds.Y != closed.Bounds.Y {
				t.Fatal("展开行没有出现在主行下方")
			}
			start := ui.Point{X: float32(tc.width) - 60, Y: home.Bounds.Center().Y}
			end := ui.Point{X: start.X - 115, Y: start.Y}
			tester.FingerDown(start)
			tester.FingerMove(end)
			tester.FingerUp(end)
			terminalKey, _ := tester.AccessByRole(ui.RoleButton, "&")
			escAfter, _ := tester.AccessByRole(ui.RoleButton, "Esc")
			if terminalKey.Bounds.W < 32 || escAfter.Bounds != esc.Bounds {
				t.Fatalf("横滑后末键或主行位置不符：末键 %v、主行 %v → %v", terminalKey.Bounds, esc.Bounds, escAfter.Bounds)
			}
			if err := tester.Click("Ctrl"); err != nil || !ctrl.Peek() || !field.Focused() {
				t.Fatalf("Ctrl 锁定 %v、焦点 %v：%v", ctrl.Peek(), field.Focused(), err)
			}
			if err := tester.Click("More"); err != nil {
				t.Fatal(err)
			}
			again, _ := tester.AccessByRole(ui.RoleButton, "More")
			if again.Bounds != closed.Bounds || !field.Focused() || extraClicks != 0 {
				t.Fatal("收起后主行未回位或输入失焦")
			}
		})
	}
}

// TestTerminalDirectionRepeat 检查触控方向键的节拍、转向以及手势中断。
func TestTerminalDirectionRepeat(t *testing.T) {
	for _, tc := range []string{"timing", "turn and recenter", "cancel", "other finger", "window inactive", "window hidden", "unavailable", "unmount", "lift only"} {
		t.Run(tc, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			visible, available := ui.NewSignal(true), ui.NewSignal(true)
			type press struct {
				key ui.Key
				at  time.Time
			}
			var keys []press
			tt := ui.NewTester(func() {
				c := ui.Current()
				ApplyTheme(theme)
				ui.Show(visible.Get, func() {
					KeyboardAccessoryBar(KeyboardAccessoryBarOpt{CanSwipe: available.Get, Keys: []AccessoryKey{{Label: "Hide", Icon: IconChevronDown}, {Label: "Esc"}, {Label: "Tab"}, {Label: "Ctrl"}, {Label: "Move", OnSwipe: func(key ui.Key) {
						keys = append(keys, press{key, c.Now()})
					}}, {Label: "Alt"}, {Label: "Super"}}, MoreKeys: []AccessoryKey{{Label: "Enter"}}, MoreLabel: "More"})
				})
			}, 390, 320)
			defer tt.Close()
			button, found := tt.AccessByRole(ui.RoleButton, "Move")
			if !found {
				t.Fatal("方向键没有显示")
			}
			origin := button.Bounds.Center()
			point := func(x, y float32) ui.Point { return ui.Point{X: origin.X + x, Y: origin.Y + y} }
			move := func(x, y float32) { tt.Touch(1, ui.TouchMoved, point(x, y)) }
			check := func(want ...ui.Key) {
				t.Helper()
				var got []ui.Key
				for _, p := range keys {
					got = append(got, p.key)
				}
				if !slices.Equal(got, want) {
					t.Fatalf("方向键 = %v，期望 %v", got, want)
				}
				keys = nil
			}
			tt.Touch(1, ui.TouchBegan, origin)
			if tc == "lift only" {
				move(11, 0)
				tt.Touch(1, ui.TouchEnded, point(60, 0))
				tt.Advance(time.Second)
				check()
				return
			}
			move(100, 0)
			if tc == "timing" {
				tt.Advance(300 * time.Millisecond)
				if len(keys) != 1 || keys[0].key != ui.KeyRight {
					t.Fatalf("350ms 前应只有一次按键，实际 %v", keys)
				}
				tt.Advance(850 * time.Millisecond)
				// 从首发起的毫秒数，末四次间隔达到 50ms。
				want := []int{0, 350, 510, 623, 710, 782, 844, 900, 953, 1004, 1054, 1104, 1154}
				var got []int
				for _, p := range keys {
					if p.key != ui.KeyRight {
						t.Fatalf("静止按住时连发了错误方向：%v", p.key)
					}
					got = append(got, int(p.at.Sub(keys[0].at)/time.Millisecond))
				}
				if !slices.Equal(got, want) {
					t.Fatalf("连发节拍 = %vms，期望 %vms", got, want)
				}
				keys = nil
			}
			if tc != "timing" {
				check(ui.KeyRight)
			}
			switch tc {
			case "turn and recenter":
				move(11, 13) // 不到 1.5 倍，保持向右。
				move(9, 0)   // 贴近中心但同侧，继续向右。
				tt.Advance(300 * time.Millisecond)
				check(ui.KeyRight)
				move(-9, 0) // 跨过中心但不足 12pt，不能再向右。
				tt.Advance(time.Second)
				check()
				move(-12, 0)
				check(ui.KeyLeft)
				move(12, 0)
				check(ui.KeyRight)
				move(8, 12) // 恰好 1.5 倍，转为向下并重新等 350ms。
				check(ui.KeyDown)
				tt.Advance(315 * time.Millisecond)
				check()
				tt.Advance(20 * time.Millisecond)
				check(ui.KeyDown)
				move(8, 8)
				tt.Advance(time.Second)
				check()
				move(0, 12)
				check(ui.KeyDown)
			case "cancel":
				tt.Touch(1, ui.TouchCanceled, point(-100, 0))
			case "other finger":
				tt.Touch(2, ui.TouchBegan, origin)
				tt.Touch(2, ui.TouchMoved, point(-100, 0))
				tt.Touch(2, ui.TouchEnded, point(-100, 0))
				tt.Advance(300 * time.Millisecond)
				check(ui.KeyRight)
			case "window inactive":
				tt.SetWindowActive(false)
				tt.SetWindowActive(true)
				move(100, 0)
			case "window hidden":
				tt.SetWindowHidden(true)
				tt.SetWindowHidden(false)
				move(100, 0)
			case "unavailable":
				available.Set(false)
				tt.Frame()
				available.Set(true)
				tt.Frame()
				move(100, 0)
			case "unmount":
				visible.Set(false)
				tt.Frame()
			}
			switch tc {
			case "timing", "turn and recenter", "other finger":
				tt.Touch(1, ui.TouchEnded, point(-100, 0))
			}
			tt.Advance(time.Second)
			check()
		})
	}
}

// TestTerminalSmallFontGrid 检查小字号增加行数及触控横向留白。
func TestTerminalSmallFontGrid(t *testing.T) {
	standardTouchRows := 11
	if runtime.GOOS == "linux" {
		// Pango 下 10pt 字形需要 14pt 字符格，160pt 扣去上下留白后容纳 10 行。
		standardTouchRows = 10
	}
	for _, tc := range []struct {
		name            string
		touch           bool
		size            float32
		wantRowsAtLeast int
		wantInset       float32
	}{{"desktop", false, 13, 8, 12}, {"touch standard", true, 10, standardTouchRows, 4}, {"touch minimum", true, 4, 19, 4}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 用 320×160 的真实终端检查行列布局和首格背景起点。
			state := NewTerminalState(24, 80)
			defer state.Close()
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch, TerminalSize: tc.size})
			tester := ui.NewTester(func() {
				ApplyTheme(theme)
				Terminal(state, TerminalOpt{}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
			}, 320, 160)
			defer tester.Close()
			state.Write([]byte("\x1b[44m \x1b[0m\x1b[?25l"))
			tester.Frame()
			if rows, _ := state.Size(); rows < tc.wantRowsAtLeast {
				t.Errorf("rows=%d, expected at least %d", rows, tc.wantRowsAtLeast)
			}
			if !pixelNear(tester, tc.wantInset, 4, theme.Colors.ANSI[4], 0) || !pixelNear(tester, tc.wantInset-1, 4, theme.Colors.Canvas, 0) {
				t.Errorf("首格背景未从 %gpt 开始", tc.wantInset)
			}
		})
	}
}

// TestTerminalTouchLineHeight 比较 10pt 原始与紧凑行高下真实渲染的字形。
func TestTerminalTouchLineHeight(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true, TerminalSize: 10})
	naturalTheme := theme
	naturalTheme.Metrics.terminalLineTightening = 0
	for _, tc := range []struct {
		name, text string
	}{{"descending", "pgyqÁÅ"}, {"CJK", "上中文下"}, {"bold mixed", "\x1b[1mÅgpy上下\x1b[0m"}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 以两种行高绘制完全相同的四行，隐藏光标后逐行对比字形像素。
			type lineRender struct {
				metrics terminalMetrics
				pixels  [][]color.RGBA
			}
			render := func(theme Theme) lineRender {
				state := NewTerminalState(24, 80)
				defer state.Close()
				var metrics terminalMetrics
				tester := ui.NewTester(func() {
					ApplyTheme(theme)
					metrics = terminalCellMetrics(theme)
					Terminal(state, TerminalOpt{}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
				}, 160, 100)
				defer tester.Close()
				state.Write([]byte("\x1b[?25l" + strings.Repeat(tc.text+"\r\n", 4)))
				tester.Frame()
				img := tester.Image()
				pixels := make([][]color.RGBA, 4)
				for row := range pixels {
					top := int(metrics.padY + float32(row)*metrics.cellHeight + metrics.textOffset)
					for y := top; y < top+int(metrics.cellHeight); y++ {
						for x := int(metrics.padX); x < 120; x++ {
							pixels[row] = append(pixels[row], img.RGBAAt(x, y))
						}
					}
				}
				return lineRender{metrics, pixels}
			}
			natural, compact := render(naturalTheme), render(theme)
			t.Logf("10pt: natural %gpt, compact %gpt, text %q", natural.metrics.cellHeight, compact.metrics.cellHeight, tc.text)
			// 若字形已占满原始行高，紧凑模式不再挤掉一行像素。
			if saved := natural.metrics.cellHeight - compact.metrics.cellHeight; saved != 1 && !(runtime.GOOS == "linux" && saved == 0) || compact.metrics.cellWidth != natural.metrics.cellWidth {
				t.Fatalf("字符格过大或字形缩放：原始 %+v，紧凑 %+v", natural.metrics, compact.metrics)
			}
			background := compact.pixels[0][len(compact.pixels[0])-1]
			for row := range compact.pixels {
				visible := compact.pixels[row]
				if !slices.Equal(natural.pixels[row][:len(visible)], visible) || slices.ContainsFunc(natural.pixels[row][len(visible):], func(c color.RGBA) bool { return c != background }) {
					t.Fatalf("第 %d 行字形像素变化或裁切", row+1)
				}
			}
		})
	}
}

// TestTerminalFingerScroll 验证单指下拉回看历史，不拖选终端文字。
func TestTerminalFingerScroll(t *testing.T) {
	for _, width := range []int{390, 640} {
		f := newTerminalFixture(t, width, 400)
		f.state.Write([]byte(strings.Repeat("terminal history\r\n", 80)))
		f.tester.Frame()
		p := ui.Point{X: 60, Y: 70}
		f.tester.FingerDown(p)
		p.Y += 20
		f.tester.FingerMove(p)
		p.Y += 100
		f.tester.FingerMove(p)
		f.tester.FingerUp(p)
		f.state.mu.Lock()
		offset, selected := f.state.scrollOffset, f.state.hasSelection
		f.state.mu.Unlock()
		if offset <= 0 || selected {
			t.Errorf("width=%d offset=%d selected=%v", width, offset, selected)
		}
	}
}

// TestTerminalKeyboardOnly 验证终端只请求软键盘。
func TestTerminalKeyboardOnly(t *testing.T) {
	if !(&terminalClient{}).KeyboardOnly() {
		t.Fatal("terminal exposes document controls")
	}
}

// TestRegisteredMono 验证实际注册的字体按等宽字格排版。
func TestRegisteredMono(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, touch := range []bool{false, true} {
		for _, weight := range []mygostyle.Weight{400, 700} {
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
				ApplyTheme(theme)
				for _, str := range []string{"iiii", "MMMM"} {
					theme.TextRole(ui.Text(str).Style(mygostyle.AlignSelf(mygostyle.Start)), TextCode).Style(mygostyle.FontWeight(weight))
				}
			}, 390, 200)
			tt.Frame()
			a, _ := tt.Find("iiii")
			b, _ := tt.Find("MMMM")
			t.Log(touch, weight, FontMono, a, b)
			if a.W == 0 || a.W != b.W || a.H != 20 {
				t.Fatal("not fixed pitch")
			}
			tt.Close()
		}
	}
	f := newTerminalFixture(t, 640, 400)
	f.state.Write([]byte("=== RUN   TestParse\r\n--- PASS: TestParse\r\n~ $"))
	f.tester.Frame()
	im := f.tester.Image()
	m := f.metrics
	firstInk := func(row int) int {
		for x := int(m.padX + 9*m.cellWidth); x < 220; x++ {
			for y := int(m.padY) + row*int(m.cellHeight); y < int(m.padY)+(row+1)*int(m.cellHeight); y++ {
				if im.RGBAAt(x, y).R < 128 {
					return x
				}
			}
		}
		return -1
	}
	a, b := firstInk(0), firstInk(1)
	if a < 0 || a != b {
		t.Fatal("TestParse misaligned", a, b)
	}
	y := int(m.padY + 2*m.cellHeight)
	cursor := -1
	for x := int(m.padX); x < 120; x++ {
		if im.RGBAAt(x, y+1).R < 128 && im.RGBAAt(x, y+int(m.cellHeight)-2).R < 128 {
			cursor = x
			break
		}
	}
	t.Log("TestParse", a, b, "cursor", cursor, "cell", m.cellWidth)
	if abs(cursor-int(m.padX+3*m.cellWidth)) > 1 {
		t.Fatal("cursor not after prompt")
	}
}

func TestTerminalContextMenu(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mouse, shift bool
	}{{"local", false, false}, {"report", true, false}, {"shift override", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 640, 400)
			tt := f.tester
			f.state.Write([]byte("hello world\x1b[?2004h"))
			if tc.mouse {
				f.state.Write([]byte("\x1b[?1000h\x1b[?1006h"))
			}
			tt.Frame()
			x, y := f.cellCenter(0, 1)
			p := ui.Point{X: x, Y: y}
			right := func() {
				if tc.shift {
					tt.HoldModifiers(ui.Shift)
				}
				tt.PressButton(p, 1, 1)
				tt.ReleaseButton(p, 1)
				tt.HoldModifiers(0)
				tt.Frame()
			}
			right()
			if tc.mouse && !tc.shift {
				if tt.HasText("Copy") || f.drainInput(t) != "\x1b[<2;2;1M\x1b[<2;2;1m" {
					t.Fatal("right click not routed to PTY", tt.Texts())
				}
				return
			}
			row, ok := tt.AccessByRole(ui.RoleMenuItem, "Copy")
			if !ok || !row.Disabled {
				t.Fatal("expected disabled Copy for empty selection", tt.Texts())
			}
			tt.Click("Select all")
			right()
			row, ok = tt.AccessByRole(ui.RoleMenuItem, "Copy")
			if !ok || row.Disabled {
				t.Fatal("Copy not enabled after select all")
			}
			tt.Click("Copy")
			if !strings.HasPrefix(tt.Clipboard(), "hello world") {
				t.Fatal(tt.Clipboard())
			}
			right()
			tt.SetClipboard("a\nb")
			tt.Click("Paste")
			if got := f.drainInput(t); got != "\x1b[200~a\rb\x1b[201~" {
				t.Fatalf("paste=%q", got)
			}
		})
	}
}

// TestTerminalTouchSelection 使用真实手指事件验证终端选区和操作条。
func TestTerminalTouchSelection(t *testing.T) {
	for _, action := range []string{"Copy", "Paste", "Select all", "cross", "blank tap", "type", "scroll", "remote mouse", "bottom handle", "scrolled away"} {
		t.Run(action, func(t *testing.T) {
			f := newTerminalFixture(t, 360, 280, true)
			tt := f.tester
			content := "hello world\r\nsecond line"
			row := 0
			if action == "scroll" {
				rows, _ := f.state.Size()
				content = strings.Repeat("history\r\n", rows+35) + content
				row = rows - 2
			}
			if action == "remote mouse" {
				content += "\x1b[?1000h\x1b[?1006h"
			}
			f.state.Write([]byte(content))
			tt.Frame()
			tap := func(p ui.Point) { tt.FingerDown(p); tt.FingerUp(p) }
			point := func(row, col int) ui.Point { x, y := f.cellCenter(row, col); return ui.Point{X: x, Y: y} }
			p := point(row, 1)
			tt.FingerDown(p)
			tt.Advance(650 * time.Millisecond)
			tt.FingerUp(p)
			start, startOK := tt.Find("Selection start")
			end, endOK := tt.Find("Selection end")
			if !startOK || !endOK || !tt.HasText("Copy") {
				t.Fatal("long press did not show selection", tt.Texts())
			}
			if start.W < 44 || start.H < 44 || end.W < 44 || end.H < 44 {
				t.Fatalf("selection targets smaller than 44pt: %v, %v", start, end)
			}
			show := tt.TextInputState().ShowKeyboard
			switch action {
			case "Copy", "cross":
				a := end.Center()
				b := a
				if action == "Copy" {
					b.X += 6 * f.metrics.cellWidth
				} else {
					// 从第二个词的选区开始，使拖动能够越过起点。
					tap(point(5, 8))
					p = point(row, 7)
					tt.FingerDown(p)
					tt.Advance(650 * time.Millisecond)
					tt.FingerUp(p)
					end, _ = tt.Find("Selection end")
					show = tt.TextInputState().ShowKeyboard // 上面的正文轻点合法唤键盘。
					a = end.Center()
					b = a
					b.X -= 9 * f.metrics.cellWidth
				}
				tt.FingerDown(a)
				tt.FingerMove(b)
				if action == "cross" {
					// 跨过起点后，同一根手指还可以继续扩选。
					b.X -= f.metrics.cellWidth
					tt.FingerMove(b)
				}
				tt.FingerUp(b)
				if r, ok := tt.Find("Copy"); ok {
					tap(r.Center())
				}
				want := "hello world"
				if action == "cross" {
					want = "hello w"
				}
				if got := tt.Clipboard(); got != want {
					t.Fatalf("copied %q; want %q", got, want)
				}
			case "Paste":
				tt.SetClipboard("a\nb")
				r, _ := tt.Find("Paste")
				tap(r.Center())
				if f.typed() != "a\rb" {
					t.Fatalf("paste sent %q", f.typed())
				}
			case "Select all":
				r, _ := tt.Find("Select all")
				tap(r.Center())
				r, ok := tt.Find("Copy")
				if !ok {
					t.Fatal("select all hid the actions")
				}
				tap(r.Center())
				if !strings.HasPrefix(tt.Clipboard(), "hello world\nsecond line") {
					t.Fatal(tt.Clipboard())
				}
			case "blank tap":
				tap(point(5, 8))
				if tt.TextInputState().ShowKeyboard != show+1 {
					t.Error("tap on terminal did not ask for keyboard")
				}
			case "remote mouse":
				r, _ := tt.Find("Copy")
				tap(r.Center())
				if got := tt.Clipboard(); got != "hello" {
					t.Errorf("copied %q", got)
				}
				if got := f.drainInput(t); got != "" {
					t.Errorf("touch sent %q to remote mouse", got)
				}
			case "bottom handle":
				a := end.Center()
				b := ui.Point{X: a.X + 6*f.metrics.cellWidth, Y: a.Y + 13*f.metrics.cellHeight}
				tt.FingerDown(a)
				tt.FingerMove(b)
				if tt.HasText("Copy") {
					t.Error("toolbar visible during handle drag")
				}
				tt.FingerUp(b)
				for _, label := range []string{"Selection start", "Selection end"} {
					handle, found := tt.Find(label)
					if !found {
						t.Fatal("missing", label)
					}
					for _, name := range []string{"Copy", "Paste", "Select all"} {
						button, ok := tt.Find(name)
						if !ok || !handle.Intersect(button).Empty() {
							t.Errorf("%s at %v overlaps %s at %v (visible=%v)", name, button, label, handle, ok)
						}
					}
				}
				tt.SetClipboard("must not paste")
				end, _ = tt.Find("Selection end")
				tap(end.Center())
				if tt.TextInputState().ShowKeyboard != show {
					t.Error("handle gesture asked for keyboard")
				}
				if got := f.typed(); got != "" {
					t.Errorf("handle tap sent %q", got)
				}
				return
			case "scrolled away":
				f.state.Write([]byte(strings.Repeat("\r\nmore", 30)))
				tt.Frame()
				for _, label := range []string{"Selection start", "Selection end", "Copy", "Paste", "Select all"} {
					if tt.HasText(label) {
						t.Errorf("offscreen selection shows %s", label)
					}
				}
				return
			case "type":
				tt.Type("x")
			case "scroll":
				a, b := point(4, 35), point(8, 35)
				tt.FingerDown(a)
				tt.FingerMove(b)
				tt.FingerUp(b)
				f.state.mu.Lock()
				offset := f.state.scrollOffset
				f.state.mu.Unlock()
				if offset == 0 {
					t.Fatal("ordinary drag did not scroll history")
				}
			}
			if action != "blank tap" && tt.TextInputState().ShowKeyboard != show {
				t.Error("selection gesture asked for keyboard")
			}
			if tt.HasText("Copy") || f.state.canCopy() {
				t.Fatal("selection did not dismiss", tt.Texts())
			}
		})
	}
}

// TestTerminalSelectionOnEviction 验证满历史缓冲区后的复制仍对应原来的文字。
func TestTerminalSelectionOnEviction(t *testing.T) {
	for _, tc := range []struct {
		name        string
		offset, row int
		tail, want  string
	}{
		{"retained", 0, 2, "\r\nnew\r\nmore", "10002"},
		{"evicted", 10000, 0, "\r\nnew", "unchanged"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 640, 150)
			rows, _ := f.state.Size()
			var output strings.Builder
			for line := range 10000 + rows {
				if line > 0 {
					output.WriteString("\r\n")
				}
				output.WriteString(strconv.Itoa(line))
			}
			f.state.Write([]byte(output.String()))
			f.tester.Frame()
			x, y := f.cellCenter(tc.row, 0)
			at := ui.Point{X: x, Y: y}
			if tc.offset > 0 {
				f.tester.Scroll(at, 0, -float32(tc.offset)*f.metrics.cellHeight)
			}
			f.tester.ClickCount(at, 2)
			f.tester.SetClipboard("unchanged")
			f.state.Write([]byte(tc.tail))
			f.tester.Frame()
			f.tester.Command("copy")
			if got := f.tester.Clipboard(); got != tc.want {
				t.Errorf("copied %q, want %q", got, tc.want)
			}
		})
	}
}

// TestTerminalTouchMouse 验证轻触上报一次鼠标点击，滚动、长按和取消仍留在本地。
func TestTerminalTouchMouse(t *testing.T) {
	for _, tc := range []struct {
		name, modes, want string
		gesture           string
	}{
		{"shell tap", "", "", "tap"},
		{"SGR tap", "\x1b[?1000h\x1b[?1006h", "\x1b[<0;4;3M\x1b[<0;4;3m", "tap"},
		{"X10 tap", "\x1b[?9h\x1b[?1006h", "\x1b[<0;4;3M", "tap"},
		{"consecutive taps", "\x1b[?1000h\x1b[?1006h", "\x1b[<0;4;3M\x1b[<0;4;3m\x1b[<0;4;3M\x1b[<0;4;3m", "twice"},
		{"jitter across a cell", "\x1b[?1003h\x1b[?1006h", "\x1b[<0;4;3M\x1b[<0;4;3m", "jitter"},
		{"tap while keyboard resizes", "\x1b[?1000h\x1b[?1006h", "\x1b[<0;4;3M\x1b[<0;4;3m", "resize"},
		{"horizontal swipe", "\x1b[?1003h\x1b[?1006h", "", "swipe"},
		{"swipe without a move event", "\x1b[?1000h\x1b[?1006h", "", "lift far away"},
		{"canceled before press delay", "\x1b[?1000h\x1b[?1006h", "", "cancel"},
		{"canceled after press delay", "\x1b[?1000h\x1b[?1006h", "", "delayed cancel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTerminalFixture(t, 390, 400, true)
			f.state.Write([]byte(tc.modes))
			f.tester.Frame()
			tt := f.tester
			x, y := f.cellCenter(2, 3)
			point, end := ui.Point{X: x, Y: y}, ui.Point{X: x, Y: y}
			tt.FingerDown(point)
			switch tc.gesture {
			case "jitter":
				tt.Advance(130 * time.Millisecond)
				end.X += f.metrics.cellWidth/2 + 0.5
				tt.FingerMove(end)
			case "resize":
				tt.Advance(130 * time.Millisecond)
				tt.SetInsets(16, 0, 160, 0)
			case "lift far away":
				end.Y += 70
			case "swipe":
				tt.Advance(130 * time.Millisecond)
				end.X += 100
				tt.FingerMove(end)
			case "delayed cancel":
				tt.Advance(130 * time.Millisecond)
			}
			if got := f.drainInput(t); got != "" {
				t.Fatalf("input before lift = %q, want none", got)
			}
			if tc.gesture == "cancel" || tc.gesture == "delayed cancel" {
				tt.FingerCancel()
				tt.Advance(650 * time.Millisecond)
			} else {
				tt.FingerUp(end)
				if tc.gesture == "twice" {
					tt.FingerDown(point)
					tt.FingerUp(point)
				}
			}
			if got := f.drainInput(t); got != tc.want {
				t.Fatalf("input on lift = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestTerminalUserInput 区分用户发送的字节和终端模拟器自动应答。
func TestTerminalUserInput(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		user       bool
	}{
		{"键盘", "\r", true}, {"粘贴", "中文", true}, {"软键", "\x1b[A", true}, {"自动应答", "\x1b[1;1R", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 挂载终端，记录用户通知和随后送给应用的字节。
			state := NewTerminalState(24, 80)
			defer state.Close()
			events := make(chan string, 4)
			tester := ui.NewTester(func() {
				Terminal(state, TerminalOpt{OnUserInput: func() { events <- "user" }, OnInput: func(data []byte) { events <- string(data) }})
			}, 640, 400)
			defer tester.Close()
			tester.ClickAt(ui.Point{X: 20, Y: 20})
			switch tc.name {
			case "键盘":
				tester.Key(0, ui.KeyEnter)
			case "粘贴":
				tester.SetClipboard("中文")
				tester.Key(ui.Ctrl|ui.Shift, ui.KeyV)
			case "软键":
				state.SendKey(ui.KeyUp)
			case "自动应答":
				state.Write([]byte("\x1b[6n"))
			}
			want := []string{tc.want}
			if tc.user {
				want = append([]string{"user"}, want...)
			}
			for _, expected := range want {
				select {
				case got := <-events:
					if got != expected {
						t.Fatalf("event = %q; want %q", got, expected)
					}
				case <-time.After(time.Second):
					t.Fatalf("missing event %q", expected)
				}
			}
			select {
			case event := <-events:
				t.Fatalf("unexpected event %q", event)
			default:
			}
		})
	}
}
