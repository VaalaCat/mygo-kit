package kit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestJSONViewPreservesSource 检查源码顺序、标量表示及原文复制。
func TestJSONViewPreservesSource(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		rows         []string
		streaming    bool
	}{
		{"ordered", ` { "z":9007199254740993,"a":1e-7,"n":-0 } `, []string{`{`, `"z": 9007199254740993,`, `"a": 1e-7,`, `"n": -0`, `}`}, false},
		{"empty", `{"obj":{},"arr":[],"value":null}`, []string{`{`, `"obj": {},`, `"arr": [],`, `"value": null`, `}`}, false},
		{"escapes", `"line\n\"\u4e2d\u6587 \ud83d\ude00\"\\ <tag>"`, []string{`"line\n\"中文 😀\"\\ <tag>"`}, false},
		{"partial", `{"x":`, []string{`{"x":`}, true},
		{"invalid", `{"x":`, []string{`{"x":`}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				JSONView(c, tc.source, JSONOpt{Streaming: tc.streaming, HeightMode: JSONFill})
			}, 500, 320)
			var last float32 = -1
			for _, s := range tc.rows {
				r, ok := tt.Find(s)
				if !ok || r.Y <= last {
					t.Fatalf("out of order or missing %q in %v", s, tt.Texts())
				}
				last = r.Y
			}
			if err := tt.Click("Copy JSON"); err != nil {
				t.Fatal(err)
			}
			if got := tt.Clipboard(); got != tc.source {
				t.Fatalf("copy %q, want %q", got, tc.source)
			}
		})
	}
}

// TestJSONViewActions 用真实点击和选区检查折叠、复制和原文转结构。
func TestJSONViewActions(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		test         func(*testing.T, *ui.Tester)
	}{
		{"nested", `{"data":"{\"z\":-0,\"a\":true}"}`, func(t *testing.T, tt *ui.Tester) {
			if err := tt.Click("Show as JSON"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText(`"z": -0,`) || !tt.HasText("Show as string") {
				t.Fatal(tt.Texts())
			}
			if err := tt.Click("Show as string"); err != nil {
				t.Fatal(err)
			}
			if tt.HasText(`"z": -0,`) {
				t.Fatal(tt.Texts())
			}
		}},
		{"node-copy", `{"data":{"z":-0,"a":1e-7}}`, func(t *testing.T, tt *ui.Tester) {
			r, ok := tt.Find(`"data": {`)
			if !ok {
				t.Fatal(tt.Texts())
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.ClickAt(482, r.Y+r.H/2)
			if got := tt.Clipboard(); got != `{"z":-0,"a":1e-7}` {
				t.Fatal(got)
			}
		}},
		{"string-node-copy", `{"text":"\u4e2d\n\"quote\""}`, func(t *testing.T, tt *ui.Tester) {
			r, ok := tt.Find(`"text": "中\n\"quote\""`)
			if !ok {
				t.Fatal(tt.Texts())
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.ClickAt(482, r.Y+r.H/2)
			if got := tt.Clipboard(); got != "中\n\"quote\"" {
				t.Fatalf("copy = %q", got)
			}
		}},
		{"partial-selection", `["alpha","beta","gamma"]`, func(t *testing.T, tt *ui.Tester) {
			a, _ := tt.Find(`"alpha",`)
			b, _ := tt.Find(`"gamma"`)
			tt.Press(a.X+7, a.Y+a.H/2)
			tt.Move(b.X+34, b.Y+b.H/2)
			tt.Release(b.X+34, b.Y+b.H/2)
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != "alpha\",\n\"beta\",\n\"gamm" {
				t.Fatalf("selection=%q, bounds %v %v", got, a, b)
			}
		}},
		{"wrapped-selection", `{"prefix":"` + strings.Repeat("a", 95) + `"}`, func(t *testing.T, tt *ui.Tester) {
			a, _ := tt.Find(`"prefix": `)
			var b ui.Rect
			for _, text := range tt.Texts() {
				if strings.HasPrefix(text, `"aaaa`) {
					b, _ = tt.Find(text)
					break
				}
			}
			if b.W == 0 {
				t.Fatal(tt.Texts())
			}
			tt.Press(a.X, a.Y+9)
			tt.Move(b.X+29, b.Y+9)
			tt.Release(b.X+29, b.Y+9)
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != `"prefix": "aaa` {
				t.Fatalf("selection=%q; rects %v %v", got, a, b)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) { ApplyTheme(c, OneLight()); JSONView(c, tc.source, JSONOpt{HeightMode: JSONFill}) }, 500, 300)
			tc.test(t, tt)
		})
	}
}

// TestJSONViewHeightAndScroll 检查收起即时缩短视图、固定上限可解除，及不换行时能横滚。
func TestJSONViewHeightAndScroll(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		opt    JSONOpt
		test   func(*testing.T, *ui.Tester, func() ui.Rect)
	}{
		{"height", `[0,1,2,3,4,5,6,7,8,9,10,11]`, JSONOpt{MaxHeight: 140}, func(t *testing.T, tt *ui.Tester, rect func() ui.Rect) {
			if got := rect().H; got != 140 {
				t.Fatal(got)
			}
			if err := tt.Click("Expand height"); err != nil {
				t.Fatal(err)
			}
			if got := rect().H; got <= 140 {
				t.Fatal(got)
			}
			if err := tt.Click("Collapse all"); err != nil {
				t.Fatal(err)
			}
			if got := rect().H; got >= 100 {
				t.Fatal(got, tt.Texts())
			}
		}},
		{"horizontal", `{"small":1,"long":"` + strings.Repeat("a", 1000) + `","end":true}`, JSONOpt{NoWrap: true, StringPreviewLimit: 2000, HeightMode: JSONFill}, func(t *testing.T, tt *ui.Tester, rect func() ui.Rect) {
			before, ok := tt.Find(`"small": 1,`)
			if !ok {
				t.Fatal(tt.Texts())
			}
			tt.Scroll(before.X+12, before.Y+8, 125, 0)
			after, _ := tt.Find(`"small": 1,`)
			if after.X >= before.X {
				t.Fatalf("horizontal scroll did not move: %v, %v", before, after)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				v := JSONView(c, tc.source, tc.opt)
				bounds = v.Bounds()
			}, 500, 460)
			tt.Frame()
			tc.test(t, tt, func() ui.Rect { return bounds })
		})
	}
}

// TestJSONViewGutter 检查两种高度模式的行首内边距、折叠位和逐级缩进。
func TestJSONViewGutter(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mode    JSONHeightMode
		gutterX float32
	}{
		{"Fit", JSONFit, 9},
		{"Fill", JSONFill, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ApplyTheme(c, OneLight())
				JSONView(c, `{"leaf":1,"branch":{"nested":2}}`, JSONOpt{Title: "Payload", HeightMode: tc.mode})
			}, 500, 300)
			for _, check := range []struct {
				label    string
				x, width float32
			}{
				{"Payload", tc.gutterX, 0},
				{"Collapse node", tc.gutterX, 16},
				{"{", tc.gutterX + 16, 0},
				{`"leaf": 1,`, tc.gutterX + 32, 0},
				{`"branch": {`, tc.gutterX + 32, 0},
				{`"nested": 2`, tc.gutterX + 48, 0},
			} {
				r, ok := tt.Find(check.label)
				if !ok || r.X != check.x || check.width != 0 && r.W != check.width {
					t.Errorf("%q: bounds=%v, want x=%v, width=%v (0=any)", check.label, r, check.x, check.width)
				}
			}
		})
	}
}
