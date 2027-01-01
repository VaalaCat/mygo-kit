package kit

import (
	"strings"
	"testing"
	"time"

	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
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
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				JSONView(tc.source, JSONOpt{Streaming: tc.streaming, HeightMode: JSONFill})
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
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, source string
		test         func(*testing.T, *ui.Tester)
	}{
		{"nested", `{"data":"{\"z\":-0,\"a\":true}"}`, func(t *testing.T, tt *ui.Tester) {
			{
				action, ok := tt.Find("Show as JSON")
				if !ok {
					t.Fatal(tt.Texts())
				}
				tt.MoveTo(action.Center())
			}
			if err := tt.Click("Show as JSON"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText(`"z": -0,`) || !tt.HasText("Show as string") {
				t.Fatal(tt.Texts())
			}
			{
				action, ok := tt.Find("Show as string")
				if !ok {
					t.Fatal(tt.Texts())
				}
				tt.MoveTo(action.Center())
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
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.ClickAt(ui.Point{X: 482, Y: r.Y + r.H/2})
			if got := tt.Clipboard(); got != `{"z":-0,"a":1e-7}` {
				t.Fatal(got)
			}
		}},
		{"string-node-copy", `{"text":"\u4e2d\n\"quote\""}`, func(t *testing.T, tt *ui.Tester) {
			r, ok := tt.Find(`"text": "中\n\"quote\""`)
			if !ok {
				t.Fatal(tt.Texts())
			}
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.ClickAt(ui.Point{X: 482, Y: r.Y + r.H/2})
			if got := tt.Clipboard(); got != "中\n\"quote\"" {
				t.Fatalf("copy = %q", got)
			}
		}},
		{"partial-selection", `["alpha","beta","gamma"]`, func(t *testing.T, tt *ui.Tester) {
			a, _ := tt.Find(`"alpha",`)
			b, _ := tt.Find(`"gamma"`)
			tt.Press(ui.Point{X: a.X + 7, Y: a.Y + a.H/2}, 0)
			tt.MoveTo(ui.Point{X: b.X + 5*b.W/7, Y: b.Y + b.H/2})
			tt.Release(ui.Point{X: b.X + 5*b.W/7, Y: b.Y + b.H/2})
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != "alpha\",\n\"beta\",\n\"gamm" {
				t.Fatalf("selection=%q, bounds %v %v", got, a, b)
			}
		}},
		{"wrapped-selection", `{"a_very_long_property_name":"` + strings.Repeat("a", 28) + strings.Repeat(" ", 8) + strings.Repeat("b", 64) + `"}`, func(t *testing.T, tt *ui.Tester) {
			const key = `"a_very_long_property_name": "`
			firstText := key + strings.Repeat("a", 28) + strings.Repeat(" ", 8)
			first, ok := tt.Find(firstText)
			if !ok {
				t.Fatal("断点后的空格应留在首行", tt.Texts())
			}
			root, _ := tt.Find("{")
			theme := OneLight()
			var last ui.Rect
			for _, text := range tt.Texts() {
				if !strings.HasPrefix(text, "b") {
					continue
				}
				bounds, _ := tt.Find(text)
				if bounds.X != root.X || bounds.Y < first.Y+theme.Space(5) {
					t.Fatalf("续行应与根节点对齐：根 %v，首行 %v，续行 %v", root, first, bounds)
				}
				if strings.HasSuffix(text, `"`) {
					last = bounds
				}
			}
			if last.W == 0 {
				t.Fatal(tt.Texts())
			}
			tt.Drag(ui.Point{X: first.X, Y: first.Center().Y}, ui.Point{X: last.X + last.W - 1, Y: last.Y + last.H - theme.Space(5)/2})
			tt.Key(ui.Cmd, ui.KeyC)
			if want := firstText + strings.Repeat("b", 64) + `"`; tt.Clipboard() != want {
				t.Fatalf("选区复制=%q，期望 %q", tt.Clipboard(), want)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				JSONView(tc.source, JSONOpt{HeightMode: JSONFill, Wrap: tc.name == "wrapped-selection"})
			}, 500, 300)
			tt.Frame()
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
		{"horizontal", `{"small":1,"long":"` + strings.Repeat("a", 1000) + `","end":true}`, JSONOpt{StringPreviewLimit: 2000, HeightMode: JSONFill}, func(t *testing.T, tt *ui.Tester, rect func() ui.Rect) {
			before, ok := tt.Find(`"small": 1,`)
			if !ok {
				t.Fatal(tt.Texts())
			}
			tt.Scroll(ui.Point{X: before.X + 12, Y: before.Y + 8}, 125, 0)
			after, _ := tt.Find(`"small": 1,`)
			if after.X >= before.X {
				t.Fatalf("horizontal scroll did not move: %v, %v", before, after)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var view ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				view = JSONView(tc.source, tc.opt)
			}, 500, 460)
			tt.Frame()
			tc.test(t, tt, view.Bounds)
		})
	}
}

// TestJSONViewGutter 检查两种高度模式的行首内边距、折叠位和逐级缩进。
func TestJSONViewGutter(t *testing.T) {
	for _, tc := range []struct {
		name            string
		mode            JSONHeightMode
		titleX, gutterX float32
	}{
		{"Fit", JSONFit, 9, 9},
		{"Fill", JSONFill, 12, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				JSONView(`{"leaf":1,"branch":{"nested":2}}`, JSONOpt{Title: "Payload", HeightMode: tc.mode})
			}, 500, 300)
			tt.Frame()
			for _, check := range []struct {
				label    string
				x, width float32
			}{
				{"Payload", tc.titleX, 0},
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

// TestJSONViewEmbedded 验证嵌入态无独立内边距，标题由调用方提供。
func TestJSONViewEmbedded(t *testing.T) {
	for _, tc := range []struct {
		name    string
		opt     JSONOpt
		gutterX float32
	}{
		{"standalone", JSONOpt{Title: "Payload"}, 9},
		{"embedded result", JSONOpt{Title: "Payload", Embedded: true}, 0},
		{"embedded arguments", JSONOpt{Embedded: true}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const source = `{"value":1}`
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				JSONView(source, tc.opt)
			}, 390, 200)
			defer tt.Close()
			gutter, ok := tt.Find("Collapse node")
			if !ok || gutter.X != tc.gutterX || tt.HasText("Payload") != (tc.opt.Title != "") {
				t.Fatalf("gutter=%v, want x=%v; texts=%v", gutter, tc.gutterX, tt.Texts())
			}
			if err := tt.Click("Copy JSON"); err != nil || tt.Clipboard() != source {
				t.Fatalf("copy=%q, err=%v", tt.Clipboard(), err)
			}
		})
	}
}

// TestJSONSourceSignal 检查源码替换后显示和复制的是同一份内容。
func TestJSONSourceSignal(t *testing.T) {
	for _, streaming := range []bool{false, true} {
		source := ui.NewSignal(`{"before":0}`)
		tt := ui.NewTester(func() { ApplyTheme(OneLight()); JSONView(source, JSONOpt{Streaming: streaming}) }, 500, 300)
		source.Set(`{"after":1}`)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("after") || tt.HasText("before") {
			t.Fatal(tt.Texts())
		}
		if err := tt.Click("Copy JSON"); err != nil || tt.Clipboard() != source.Peek() {
			t.Fatalf("copy=%q, err=%v", tt.Clipboard(), err)
		}
		tt.Close()
	}
}

// TestTouchJSONActions 验证触屏完整参数只显示一个标题，长按节点复制，工具栏复制全部。
func TestTouchJSONActions(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	const src = `{"a":1,"b":2}`
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		ActivityCard(ui.NewSignal(true), ActivityCardOpt{Title: "Call", Tool: &ActivityTool{ArgumentsLabel: "Arguments", Arguments: func() { JSONView(src, JSONOpt{Embedded: true}) }}}, nil, nil)
	}, 390, 500)
	defer tt.Close()
	tt.Advance(time.Second)
	tt.Click("Arguments")
	tt.Advance(time.Second)
	a, _ := tt.Find(`"a": 1,`)
	b, _ := tt.Find(`"b": 2`)
	copy, _ := tt.Find("Copy JSON")
	t.Log(a, b, copy, tt.Texts())
	if b.Y-a.Y != 20 || strings.Count(strings.Join(tt.Texts(), "|"), "Arguments") != 1 || copy.H < 44 || copy.Y+copy.H > a.Y-20 || tt.HasText("Copy node") {
		t.Error("layout")
	}
	tt.Click("Copy JSON")
	if tt.Clipboard() != src {
		t.Fatal(tt.Clipboard())
	}
	p := a.Center()
	tt.FingerDown(p)
	tt.Advance(time.Second)
	tt.FingerUp(p)
	tt.Advance(time.Second)
	if err := tt.Click("Copy node"); err != nil || tt.Clipboard() != "1" {
		t.Fatal(err, tt.Clipboard(), tt.Texts())
	}
}

// TestJSONTouchScroll 验证长行默认不折行，手指能横滑，追加后保留视口位置。
func TestJSONTouchScroll(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("abcdefghijklmnopqrstuvwxyz", 7)
	for _, tc := range []struct {
		name, source, first, lineStart, lineEnd, appendText, appendedLastRow string
		streaming                                                            bool
	}{
		{"document", `{"top":1,"long":"` + long + `","end":true}`, `"top": 1,`, `"long": "` + long + `",`, `"end": true`, "", "", false},
		{"streaming", "first line\n" + long + "\nthird line", "first line", long, "third line", " appended\nfourth line", "third line appended", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := ui.NewSignal(tc.source)
			var wrapChanges []bool
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				JSONView(source, JSONOpt{
					Title: "Tool parameters and metadata", Streaming: tc.streaming,
					OnWrapChange: func(wrap bool) { wrapChanges = append(wrapChanges, wrap) },
				})
			}, 390, 500)
			defer tt.Close()
			tt.Frame()
			top, _ := tt.Find(tc.first)
			line, ok := tt.Find(tc.lineStart)
			end, _ := tt.Find(tc.lineEnd)
			if !ok || line.Y <= top.Y || end.Y-line.Y != 20 || line.W <= 390 {
				t.Fatalf("long line is not single-line: top=%v, line=%v, end=%v", top, line, end)
			}
			wrapButton, _ := tt.Find("Wrap lines")
			copyButton, _ := tt.Find("Copy JSON")
			title, _ := tt.Find("Tool parameters and metadata")
			if title.W < 100 || title.X+title.W > wrapButton.X || wrapButton.W != 44 || wrapButton.H != 44 || copyButton.W != 44 || copyButton.H != 44 || copyButton.Y != wrapButton.Y {
				t.Fatalf("toolbar layout: title=%v, wrap=%v, copy=%v", title, wrapButton, copyButton)
			}
			start := ui.Point{X: 250, Y: line.Center().Y}
			finish := ui.Point{X: 130, Y: start.Y}
			tt.FingerDown(start)
			tt.FingerMove(ui.Point{X: 225, Y: start.Y})
			tt.FingerMove(finish)
			tt.Advance(200 * time.Millisecond)
			tt.FingerUp(finish)
			tt.Advance(time.Second)
			shifted, _ := tt.Find(tc.lineStart)
			if shifted.X >= line.X || shifted.Y != line.Y || tt.HasText("Copy node") {
				t.Fatalf("finger did not pan along the source line: before=%v, after=%v", line, shifted)
			}
			if tc.streaming {
				source.Set(tc.source + tc.appendText)
				tt.Frame()
				after, _ := tt.Find(tc.lineStart)
				if after != shifted {
					t.Fatalf("stream append moved the viewport: before=%v, after=%v", shifted, after)
				}
				if tt.HasExactText(tc.lineEnd) || !tt.HasExactText(tc.appendedLastRow) || !tt.HasExactText("fourth line") {
					t.Fatalf("stream append did not update the existing row and add the new row: %v", tt.Texts())
				}
				tc.lineEnd = tc.appendedLastRow
			}
			tt.FingerDown(wrapButton.Center())
			tt.FingerUp(wrapButton.Center())
			wrappedEnd, ok := tt.Find(tc.lineEnd)
			if !ok || wrappedEnd.Y <= end.Y || len(wrapChanges) != 1 || !wrapChanges[0] || !tt.Checked("Wrap lines") {
				t.Fatalf("wrap did not reflow the line: before=%v, after=%v, changes=%v", end, wrappedEnd, wrapChanges)
			}
			tt.FingerDown(copyButton.Center())
			tt.FingerUp(copyButton.Center())
			if tt.Clipboard() != source.Peek() || !tt.HasText("Copied") {
				t.Fatalf("clipboard=%q; visible=%v", tt.Clipboard(), tt.Texts())
			}
		})
	}
}

// TestJSONTouchStringActions 验证长字符串的显示操作可在行首直接点按。
func TestJSONTouchStringActions(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, source, open, close, expandedText string
	}{
		{"string", `{"text":"` + strings.Repeat("hello world ", 23) + `"}`, "Expand string", "Collapse string", `"text": "` + strings.Repeat("hello world ", 23) + `"`},
		{"nested", `{"data":"{\"payload\":\"` + strings.Repeat("hello world ", 20) + `\"}"}`, "Show as JSON", "Show as string", `"payload": "` + strings.Repeat("hello world ", 20) + `"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				JSONView(tc.source, JSONOpt{Title: "Full tool parameters"})
			}, 390, 500)
			defer tt.Close()
			tt.Frame()
			for _, label := range []string{tc.open, tc.close} {
				button, ok := tt.Find(label)
				if !ok || button.W != 44 || button.H != 44 || button.X < 0 || button.X+button.W > 390 {
					t.Fatalf("%q not reachable before panning: %v", label, button)
				}
				tt.FingerDown(button.Center())
				tt.FingerUp(button.Center())
				tt.Frame()
				if tt.HasExactText(tc.expandedText) != (label == tc.open) {
					t.Fatalf("%q did not toggle the string: %v", label, tt.Texts())
				}
			}
		})
	}
	for _, touch := range []bool{true, false} {
		name := "desktop"
		if touch {
			name = "phone"
		}
		t.Run("wrapped/"+name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: touch})
				ApplyTheme(theme)
				JSONView(`{"text":"`+strings.Repeat("abcdefghij", 60)+`"}`, JSONOpt{HeightMode: JSONFill, Wrap: true})
			}, 390, 500)
			defer tt.Close()
			tt.Frame()
			if err := tt.Click("Expand string"); err != nil {
				t.Fatal(err)
			}
			button, ok := tt.Find("Collapse string")
			var first, next ui.Rect
			for _, node := range tt.AccessAll() {
				if strings.HasPrefix(node.Name, `"text":`) {
					first = node.Bounds
				}
			}
			for _, node := range tt.AccessAll() {
				r := node.Bounds
				if node.Role == ui.RoleText && r.W > 100 && r.Y > first.Y && (next.W == 0 || r.Y < next.Y) {
					next = r
				}
			}
			if delta := first.Center().Y - button.Center().Y; !ok || first.W == 0 || delta < -1 || delta > 1 {
				t.Fatalf("first wrapped line %v should center with string action %v", first, button)
			}
			if next.W == 0 || next.Y != button.Y+max(button.H, first.H) && next.Y != first.Y+first.H {
				t.Fatalf("continuation %v should follow the first line %v and its action %v", next, first, button)
			}
		})
	}

}

// TestJSONViewPanelSurface 检查满高阅读器沿用面板底色与标题对齐，正文卡片保留自己的底色。
func TestJSONViewPanelSurface(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode JSONHeightMode
	}{
		{"panel", JSONFill},
		{"card", JSONFit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(style.Height(style.Fill), style.Gap(0), style.Background(theme.Colors.Panel)).Children(func() {
					PanelTopBar(func() ui.Element { return HeaderWith("Debug", HeaderOpt{}, nil) })
					JSONView(`{"value":1}`, JSONOpt{HeightMode: tc.mode, Title: "Item"})
				})
			}, 350, 320)
			defer tt.Close()
			header, _ := tt.Find("Debug")
			title, _ := tt.Find("Item")
			if tc.mode == JSONFill && title.X != header.X {
				t.Fatalf("调试标题 x=%g、JSON 标题 x=%g", header.X, title.X)
			}
			img := tt.Image()
			if same := img.At(5, int(title.Center().Y)) == img.At(5, 315); same != (tc.mode == JSONFill) {
				t.Fatalf("JSON 标题区域是否与面板底色相同：%t", same)
			}
		})
	}
}
