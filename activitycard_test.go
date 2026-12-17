package kit

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestActivityCard 验证条目标题行的展开、不可展开、操作按钮和状态图标。
func TestActivityCard(t *testing.T) {
	// 1. 每个场景用真实离屏输入驱动公开交互。
	tests := []struct {
		name string
		opt  ActivityCardOpt
		run  func(*testing.T, *ui.Tester, *ui.Signal[bool], *int)
	}{
		{"click toggles detail", ActivityCardOpt{Icon: IconTerminal, Title: "bash", Summary: "ls -la"}, func(t *testing.T, tt *ui.Tester, open *ui.Signal[bool], _ *int) {
			if tt.HasText("detail body") {
				t.Fatal("detail visible while collapsed")
			}
			if err := tt.Click("bash ls -la"); err != nil {
				t.Fatal(err)
			}
			if !open.Peek() || !tt.HasText("detail body") {
				t.Fatal("not expanded", open.Peek(), tt.Texts())
			}
			tt.Click("bash ls -la")
			if open.Peek() || tt.HasText("detail body") {
				t.Fatal("not collapsed")
			}
		}},
		{"actions click does not toggle", ActivityCardOpt{Icon: IconTerminal, Title: "bash", Summary: "ls -la"}, func(t *testing.T, tt *ui.Tester, open *ui.Signal[bool], actions *int) {
			if err := tt.Click("Inspect"); err != nil {
				t.Fatal(err)
			}
			if *actions != 1 || open.Peek() {
				t.Fatalf("actions=%d open=%v", *actions, open.Peek())
			}
		}},
		{"running shows spinner", ActivityCardOpt{Icon: IconTerminal, Title: "bash", Status: ActivityRunning}, func(t *testing.T, tt *ui.Tester, _ *ui.Signal[bool], _ *int) {
			if _, ok := tt.Find("Running"); !ok {
				t.Fatal("spinner missing")
			}
		}},
		{"failed shows icon", ActivityCardOpt{Icon: IconTerminal, Title: "bash", Status: ActivityFailed}, func(t *testing.T, tt *ui.Tester, _ *ui.Signal[bool], _ *int) {
			if _, ok := tt.Find("Failed"); !ok {
				t.Fatal("failed icon missing")
			}
			if _, ok := tt.Find("Running"); ok {
				t.Fatal("spinner shown for failed item")
			}
		}},
		{"plain shows no status", ActivityCardOpt{Icon: IconTerminal, Title: "bash"}, func(t *testing.T, tt *ui.Tester, _ *ui.Signal[bool], _ *int) {
			for _, label := range []string{"Running", "Failed", "Interrupted", "Blocked", "Stopped"} {
				if _, ok := tt.Find(label); ok {
					t.Fatal(label)
				}
			}
		}},
		{"interrupted blocked stopped icons", ActivityCardOpt{Icon: IconTerminal, Title: "bash", Status: ActivityBlocked}, func(t *testing.T, tt *ui.Tester, _ *ui.Signal[bool], _ *int) {
			if _, ok := tt.Find("Blocked"); !ok {
				t.Fatal("blocked icon missing")
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			open, actions := ui.NewSignal(false), 0
			tt := ui.NewTester(func() {
				theme := OneDark()
				theme.Motion.Reduced = true
				ApplyTheme(theme)
				ActivityCard(open, test.opt, func() {

					IconButton(IconBug, "Inspect").OnClick(func() {
						actions++
					})
				}, func() { ui.Text("detail body") })
			}, 400, 200)
			test.run(t, tt, open, &actions)
		})
	}
	// 2. Extra 在展开按钮之外，点击其中的链接不会展开。
	t.Run("extra link does not toggle", func(t *testing.T) {
		open, clicked := ui.NewSignal(false), false
		tt := ui.NewTester(func() {
			theme := OneDark()
			theme.Motion.Reduced = true
			ApplyTheme(theme)
			ActivityCard(open, ActivityCardOpt{Icon: IconMessageSquare, Title: "From", Extra: func() {

				Link("Session root").OnClick(func() {
					clicked = true
				})
			}}, nil, func() { ui.Text("detail body") })
		}, 400, 200)
		if err := tt.Click("Session root"); err != nil {
			t.Fatal(err)
		}
		if !clicked || open.Peek() {
			t.Fatalf("clicked=%v open=%v", clicked, open)
		}
	})
	// 3. 没有详情的条目不可展开，点击标题没有任何效果。
	t.Run("plain row is not expandable", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme := OneDark()
			theme.Motion.Reduced = true
			ApplyTheme(theme)
			ActivityCard(open, ActivityCardOpt{Icon: IconReplace, Title: "model changed"}, nil, nil)
		}, 400, 200)
		tt.Click("model changed")
		if open.Peek() {
			t.Fatal("non-expandable row toggled")
		}
	})
}

// TestActivityCardAction 验证工具参数流式补全时就地更新标题、参数和可访问名称。
func TestActivityCardAction(t *testing.T) {
	for _, tc := range []struct {
		name    string
		shimmer bool
	}{{"plain", false}, {"shimmer", true}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 挂载只收到半段 JSON 的工具卡。
			args := ui.NewSignal(`{"path":"notes.go"`)
			reads := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ActivityCard(ui.NewSignal(false), ActivityCardOpt{
					Icon: IconFileText, Title: "Static title", Parts: []ActivityPart{{Text: "Static argument"}},
					Status: ActivityRunning, Shimmer: tc.shimmer,
					Action: func() (string, []ActivityPart) {
						reads++
						var values struct{ Path string }
						if json.Unmarshal([]byte(args.Get()), &values) != nil {
							return "Preparing read", nil
						}
						return "Read file", []ActivityPart{{Text: values.Path, Code: true}}
					},
				}, nil, nil)
			}, 390, 100)
			defer tt.Close()
			nodeID := func(label string) uint64 {
				for _, node := range tt.Access().Nodes {
					if node.Label == label {
						return node.ID
					}
				}
				t.Fatalf("missing accessible node %q", label)
				return 0
			}
			spinnerID := nodeID("Running")
			rowID := nodeID("Preparing read")
			if reads != 1 || tt.HasText("notes.go") || tt.HasText("Static title") || tt.HasText("Static argument") {
				t.Fatalf("reads=%d texts=%q", reads, tt.Texts())
			}

			// 2. 只追加结束花括号，当帧显示路径，不重建行或 Spinner。
			args.Set(args.Peek() + "}")
			tt.Frame()
			if reads != 2 || !tt.HasText("Read file") || !tt.HasText("notes.go") || tt.HasText("Preparing read") {
				t.Fatalf("reads=%d texts=%q", reads, tt.Texts())
			}
			if nodeID("Read file notes.go") != rowID || nodeID("Running") != spinnerID {
				t.Fatal("argument update replaced the row or spinner")
			}
		})
	}
}

// TestActivityCardIconSlot 验证类型图标是 14 的图标居中在 16 宽的图标位里，标题文字仍从 24 起。
func TestActivityCardIconSlot(t *testing.T) {
	// 1. 在左上角没有内边距的标题行里，图标位占 0 到 16，间距 8，标题从 24 开始。
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme := OneLight()
		theme.Motion.Reduced = true
		ApplyTheme(theme)
		ui.Column().Children(func() {
			ActivityCard(open, ActivityCardOpt{Icon: IconTerminal, Title: "bash"}, nil, nil)
		})
	}, 300, 100)

	bg := tt.Image().RGBAAt(100, 10)
	inkColumns := func(from, to int) (first, last int) {
		first, last = -1, -1
		for x := from; x < to; x++ {
			for y := 0; y < 28; y++ {
				if tt.Image().RGBAAt(x, y) != bg {
					if first < 0 {
						first = x
					}
					last = x
				}
			}
		}
		return first, last
	}
	if first, _ := inkColumns(16, 60); first < 24 || first > 26 {
		t.Fatalf("title ink starts at x=%d want about 24", first)
	}
	// 2. 图标墨迹落在 16 宽图标位内且左右对称。
	minX, maxX := inkColumns(0, 16)
	if minX < 1 || maxX > 14 || abs(minX+maxX-15) > 1 {
		t.Fatalf("icon ink spans x=%d..%d, want centered in the 16-wide slot", minX, maxX)
	}
}

// TestTextRole 验证文字角色给出的固定行高与字号落在网格上。
func TestTextRole(t *testing.T) {
	// 1. 逐个角色绘制一行文字，量出行高。
	tests := []struct {
		role   TextRole
		height float32
	}{{TextProse, 24}, {TextUI, 20}, {TextCaption, 16}, {TextToken, 20}, {TextCode, 20}, {TextCodeLabel, 16}, {TextTitle, 24}}
	for _, test := range tests {
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			ui.Column().Children(func() { GetTheme().TextRole(ui.Text("Role").Style(s.SingleLine(true)), test.role) })
		}, 200, 100)
		rect, ok := tt.Find("Role")
		if !ok || rect.H != test.height {
			t.Fatalf("role %d: rect=%v ok=%v want height %v", test.role, rect, ok, test.height)
		}
	}
}

// TestActivityTool 验证单块命令和输出共用缩进，参数单独折叠。
func TestActivityTool(t *testing.T) {
	for _, touch := range []bool{true, false} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: touch})
			theme.Motion.Reduced = true
			ApplyTheme(theme)
			ActivityCard(ui.NewSignal(true), ActivityCardOpt{Title: "Run", Summary: "go test", Tool: &ActivityTool{Command: func() { ui.Text("$ go test") }, Output: func() { ui.Text("PASS") }, ArgumentsLabel: "Full arguments", Arguments: func() { ui.Text("args") }}}, nil, nil)
		}, 390, 400)
		command, _ := tt.Find("$ go test")
		output, _ := tt.Find("PASS")
		if command.X != output.X || output.Y <= command.Y+command.H {
			t.Fatalf("%v %v", command, output)
		}
		if err := tt.Click("Full arguments"); err != nil || !tt.HasText("args") {
			t.Fatalf("arguments: %v %v", err, tt.Texts())
		}
		tt.Close()
	}
}

// TestActivityEmbeddedOutput 验证内嵌块省略标题，复制仍使用原文，作用域不影响同级输出。
func TestActivityEmbeddedOutput(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		render       func()
	}{
		{"ansi", "PASS", func() {
			ANSIOutput("\x1b[32mPASS\x1b[0m", ANSIOutputOpt{Embedded: true, Title: "Inner", CopyLabel: "Copy inner"}).Style(s.Height(80))
		}},
		{"patch", "+ok", func() {
			PatchLines([]PatchLine{{Kind: PatchAdded, Text: "ok"}}, PatchOpt{Embedded: true, Title: "Inner", CopyLabel: "Copy inner", Source: "+ok"}).Style(s.Height(80))
		}},
		{"markdown", "ok\n", func() { Markdown("```Inner\nok\n```", MarkdownOpt{Embedded: true, CodeCopyLabel: "Copy inner"}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				ActivityCard(ui.NewSignal(true), ActivityCardOpt{Title: "Task", Tool: &ActivityTool{Output: tc.render}}, nil, nil)
				ANSIOutput("standalone", ANSIOutputOpt{Title: "Outside"}).Style(s.Height(100))
			}, 390, 500)
			defer tt.Close()
			if tt.HasText("Inner") != (tc.name == "patch") || !tt.HasText("Outside") {
				t.Fatal(tt.Texts())
			}
			if err := tt.Click("Copy inner"); err != nil || tt.Clipboard() != tc.source {
				t.Fatalf("copy=%q err=%v", tt.Clipboard(), err)
			}
		})
	}
}

// TestActivityDetailChoice 验证双传时只构建当前主题对应的详情。
func TestActivityDetailChoice(t *testing.T) {
	for _, touch := range []bool{false, true} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
			ApplyTheme(theme)
			ActivityCard(ui.NewSignal(true), ActivityCardOpt{Title: "Run", Tool: &ActivityTool{Command: func() { ui.Text("Tool body") }}}, nil, func() { ui.Text("Desktop body") })
		}, 390, 400)
		if tt.HasText("Tool body") != touch || tt.HasText("Desktop body") == touch {
			t.Errorf("touch=%v texts=%v", touch, tt.Texts())
		}
		tt.Close()
	}
}

// TestTurnTail 验证五种状态共用固定高度，慢响应不重播圆点。
func TestTurnTail(t *testing.T) {
	for _, device := range []struct {
		name  string
		touch bool
	}{{"desktop", false}, {"touch", true}} {
		t.Run(device.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: device.touch})
			status := ui.NewSignal(TurnTailIdle)
			retry := 0
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				TurnTail(TurnTailOpt{Status: status.Get, SlowLabel: "Slow", InterruptedLabel: "Stopped", Retry: func() { retry++ }, Actions: func() { Button("Copy") }}).Label("Tail")
			}, 390, 200)
			defer tt.Close()

			// 1. 短于 400ms 的等待结束后不出现圆点。
			status.Set(TurnTailWaiting)
			tt.Frame()
			tt.Advance(350 * time.Millisecond)
			if tt.HasText("Waiting") {
				t.Fatal("waiting dot shown before 400 ms")
			}

			// 2. 顺序切换状态，慢响应保留原来的等待圆点。
			var waitingDotID uint64
			for _, tc := range []struct {
				name   string
				status TurnTailStatus
				wait   time.Duration
				labels []string
			}{
				{"idle", TurnTailIdle, time.Second, nil},
				{"waiting", TurnTailWaiting, 410 * time.Millisecond, []string{"Waiting"}},
				{"slow", TurnTailSlow, 0, []string{"Waiting", "Slow"}},
				{"done", TurnTailDone, time.Second, []string{"Copy"}},
				{"interrupted", TurnTailInterrupted, time.Second, []string{"Stopped", "Retry"}},
			} {
				status.Set(tc.status)
				tt.Frame()
				if tc.wait > 0 {
					tt.Advance(tc.wait)
				}
				if r, ok := tt.Find("Tail"); !ok || r.H != theme.Metrics.ControlHeight {
					t.Fatalf("%s: tail bounds = %v, want height %v", tc.name, r, theme.Metrics.ControlHeight)
				}
				for _, label := range []string{"Waiting", "Slow", "Copy", "Stopped", "Retry"} {
					if visible := tt.HasText(label); visible != slices.Contains(tc.labels, label) {
						t.Fatalf("%s: %q visible = %v; want %v", tc.name, label, visible, tc.labels)
					}
				}
				if tc.status == TurnTailWaiting || tc.status == TurnTailSlow {
					var dotID uint64
					for _, node := range tt.Access().Nodes {
						if node.Label == "Waiting" {
							dotID = node.ID
							break
						}
					}
					if dotID == 0 || tc.status == TurnTailSlow && dotID != waitingDotID {
						t.Fatalf("waiting dot ID = %d, previous = %d", dotID, waitingDotID)
					}
					waitingDotID = dotID
				}
				if tc.status == TurnTailInterrupted {
					if err := tt.Click("Retry"); err != nil || retry != 1 {
						t.Fatalf("%s: retry calls = %d, err = %v", tc.name, retry, err)
					}
				}
			}
		})
	}
}

// TestTurnTailWaitingProse 验证等待提示随正文字号缩放，圆点与提示垂直居中。
func TestTurnTailWaitingProse(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		bodySize    float32
	}{
		{"default/chinese", "仍在等待模型响应", 0},
		{"large/english", "Still waiting for the model", 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true, BodySize: tc.bodySize})
			var prose ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Children(func() {
					ui.Row().Children(func() { prose = theme.TextRole(ui.Text(tc.label), TextProse) })
					TurnTail(TurnTailOpt{Status: func() TurnTailStatus { return TurnTailSlow }, SlowLabel: tc.label}).Label("Tail")
				})
			}, 390, 120)
			defer tt.Close()
			tt.Advance(time.Second)
			dot, ok := tt.Find("Waiting")
			tail, _ := tt.Find("Tail")
			var label ui.Rect
			for _, node := range tt.AccessAll() {
				if node.Name == tc.label && node.Bounds.Y >= tail.Y {
					label = node.Bounds
					break
				}
			}
			if math.Abs(float64(label.H-prose.Bounds().H)) > .5 || math.Abs(float64(label.W-prose.Bounds().W)) > .5 {
				t.Fatalf("wait text=%v prose=%v", label, prose.Bounds())
			}
			if ratio := dot.W / theme.Typography.BodySize; !ok || ratio < .7 || ratio > .8 || math.Abs(float64(dot.W-dot.H)) > .5 || math.Abs(float64(dot.Center().Y-label.Center().Y)) > .5 || math.Abs(float64(dot.Center().Y-tail.Center().Y)) > .5 {
				t.Fatalf("dot=%v wait text=%v tail=%v body size=%g", dot, label, tail, theme.Typography.BodySize)
			}
		})
	}
}

// TestActivityLine 验证进行和完成状态等高，展开后才绘制详情。
func TestActivityLine(t *testing.T) {
	for _, touch := range []bool{true, false} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		running, open := ui.NewSignal(true), ui.NewSignal(false)
		label := ui.NewSignal("Thinking")
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ActivityLine(func() ActivityCardOpt { return ActivityCardOpt{Title: label.Get(), Shimmer: running.Get()} }, open, func() { ui.Text("Details") })
		}, 390, 240)
		defer tt.Close()
		a, _ := tt.Find("Thinking")
		running.Set(false)
		label.Set("Thought for 12s")
		tt.Advance(time.Second)
		b, ok := tt.Find("Thought for 12s")
		if !ok || a.H != b.H || a.H != theme.Metrics.ControlHeight || tt.HasText("Details") {
			t.Fatal(a, b, tt.Texts())
		}
		tt.Click("Thought for 12s")
		tt.Advance(time.Second)
		if !tt.HasText("Details") {
			t.Fatal(tt.Texts())
		}
	}
}

// TestActivityLineSummary 验证过程组同行显示当前动作，内容更新时不重建展开按钮。
func TestActivityLineSummary(t *testing.T) {
	for _, tc := range []struct {
		name, title, summary string
		parts                []ActivityPart
	}{
		{"thinking", "正在思考", "", nil},
		{"process", "执行 3 次工具", "读取文件", []ActivityPart{{Text: strings.Repeat("…/目录/readme.md", 8), Code: true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			icon, open := ui.NewSignal(IconBrain), ui.NewSignal(false)
			summary := ui.NewSignal(tc.summary)
			var titleWidth float32
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				titleWidth = ui.ShapeText(tc.title, s.Of(s.Font(theme.Typography.Font), s.FontSize(theme.Typography.BodySize)), 0).Width
				ui.Column().Style(s.Padding(0, theme.Space(4))).Children(func() {
					ActivityLine(func() ActivityCardOpt {
						return ActivityCardOpt{Icon: icon.Get(), Title: tc.title, Shimmer: true, Summary: summary.Get(), Parts: tc.parts}
					}, open, func() { ui.Text("Details") })
				})
			}, 390, 140)
			defer tt.Close()
			tt.Advance(time.Second)
			buttonName := func() string {
				if tc.summary != "" {
					return tc.title + " " + summary.Peek() + " " + tc.parts[0].Text
				}
				return tc.title
			}
			buttonID := func() uint64 {
				for _, n := range tt.Access().Nodes {
					if n.Role == ui.RoleButton && n.Label == buttonName() {
						return n.ID
					}
				}
				t.Fatalf("missing process trigger %q", buttonName())
				return 0
			}
			id := buttonID()
			line, _ := tt.AccessByRole(ui.RoleButton, buttonName())
			titleX := line.Bounds.X + theme.RowIcons().Slot + theme.Space(2)
			if tc.summary != "" {
				action, ok := tt.Find(tc.summary)
				params, found := tt.Find(tc.parts[0].Text)
				if !ok || !found || action.X+.5 < titleX+titleWidth || params.X < action.X+action.W || params.X+params.W+IconSizeDefault > line.Bounds.X+line.Bounds.W || math.Abs(float64(action.Center().Y-line.Bounds.Center().Y)) > .5 {
					t.Fatalf("title starts at %g and width %g, action=%v params=%v row=%v", titleX, titleWidth, action, params, line.Bounds)
				}
			}

			// 2. 更新图标和动作时保留同一个展开按钮。
			before := tt.Image()
			icon.Set(IconListTree)
			if tc.summary != "" {
				summary.Set("准备执行")
			}
			tt.Frame()
			after := tt.Image()
			changed := false
			for y := int(line.Bounds.Y); y < int(line.Bounds.Y+line.Bounds.H); y++ {
				for x := int(line.Bounds.X); x < int(titleX); x++ {
					changed = changed || before.RGBAAt(x, y) != after.RGBAAt(x, y)
				}
			}
			if !changed || buttonID() != id || tc.summary != "" && !tt.HasText("准备执行") {
				t.Fatal("icon update did not retain its trigger")
			}
			if err := tt.Click(buttonName()); err != nil || !tt.HasText("Details") || tc.summary != "" && (!tt.HasText("准备执行") || !tt.HasText(tc.parts[0].Text)) || buttonID() != id {
				t.Fatalf("expand: %v, texts=%q", err, tt.Texts())
			}
		})
	}
}

// TestActivityLineNarrowInk 检查窄屏组头仍能读到当前动作和部分路径。
func TestActivityLineNarrowInk(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	const chinese = "执行 24 次工具，思考 10 次，7 条 Agent 消息"
	const english = "24 tool calls, 10 reasoning steps, 7 agent messages"
	for _, tc := range []struct {
		name, title, action string
		width               float32
		status              ActivityStatus
	}{
		{"chinese/320", chinese, "执行 Bash", 320, ""},
		{"chinese/360", chinese, "读取", 360, ActivityFailed},
		{"english/390", english, "Reading additional timeline and process information", 390, ActivityInterrupted},
		{"english/320", english, "Read file", 320, ActivityFailed},
		{"wide/760", "执行 2 次工具", "读取", 760, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const statusName = "Earlier exception"
			const path = "…/repo/internal/工作目录/very-long-process-arguments.go"
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			theme.Typography.BodySize, theme.Typography.CodeSize = 13, 11
			theme.Motion.Reduced = true
			preview := ui.NewSignal(false)
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Padding(0, theme.Space(4)), s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityLine(func() ActivityCardOpt {
						opt := ActivityCardOpt{Group: true, Icon: IconListTree, Title: tc.title, Shimmer: true, Status: tc.status, StatusLabel: statusName}
						if preview.Get() {
							opt.Summary, opt.Parts = tc.action, []ActivityPart{{Text: path, Code: true}}
						}
						return opt
					}, open, func() { ui.Text("Details") })
				})
			}, tc.width, 100)
			defer tt.Close()
			tt.SetScale(2)
			tt.Frame()
			preview.Set(true)
			tt.Frame()
			buttonName := tc.title + " " + tc.action + " " + path
			button, ok := tt.AccessByRole(ui.RoleButton, buttonName)
			if !ok || button.Bounds.H != theme.Metrics.ControlHeight {
				t.Fatalf("missing full single-line trigger: %+v", button)
			}
			title, _ := tt.Find(tc.title)
			action, _ := tt.Find(tc.action)
			params, _ := tt.Find(path)
			// 点三次的省略号本身也会留下像素；检查预览框内有足够的实际墨迹。
			im := tt.Image()
			ink := func(r ui.Rect) (n int) {
				canvas := im.RGBAAt(0, 0)
				for y := int(r.Y * 2); y < int((r.Y+r.H)*2); y++ {
					for x := int(r.X * 2); x < int((r.X+r.W)*2); x++ {
						if im.RGBAAt(x, y) != canvas {
							n++
						}
					}
				}
				return n
			}
			if ink(title) < 100 || ink(action) < 100 || ink(params) < 100 {
				t.Fatalf("preview lost text: statistics %v (%d pixels), action %v (%d pixels), path %v (%d pixels)", title, ink(title), action, ink(action), params, ink(params))
			}
			if action.X < title.X+title.W || params.X < action.X+action.W || params.X+params.W+IconSizeDefault > button.Bounds.X+button.Bounds.W {
				t.Fatalf("overlapping row: statistics=%v action=%v path=%v button=%v", title, action, params, button.Bounds)
			}
			if tc.width == 760 && (title.W > 90 || action.X-title.X-title.W > theme.Space(2)+1) {
				t.Fatalf("roomy short title changed width or gap: statistics=%v action=%v", title, action)
			}
			marker, found := tt.AccessByRole(ui.RoleImage, statusName)
			if found != (tc.status != "") || found && (marker.Bounds.X < button.Bounds.X+button.Bounds.W || marker.Bounds.Center().Y != button.Bounds.Center().Y) {
				t.Fatalf("trigger=%v exception=%v", button.Bounds, marker.Bounds)
			}
			if err := tt.Click(buttonName); err != nil || !open.Peek() {
				t.Fatalf("expand via complete accessible name: %v", err)
			}
			preview.Set(false)
			tt.Frame()
			restored, _ := tt.AccessByRole(ui.RoleButton, tc.title)
			if restored.Bounds != button.Bounds {
				t.Fatalf("preview removal changed the button: before=%v after=%v", button.Bounds, restored.Bounds)
			}
		})
	}
}

// TestActivityLineException 验证失败和中断仅在组头占用图标槽，恢复后释放槽位。
func TestActivityLineException(t *testing.T) {
	for _, tc := range []struct {
		name, title, label, summary string
		icon                        *ui.SVG
		exception                   ActivityStatus
	}{
		{"process", "执行 3 次工具", "此组中有失败", "读取文件", IconListTree, ActivityFailed},
		{"thinking", "思考已中断", "Interrupted", "", IconBrain, ActivityInterrupted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := strings.Repeat("very/long/目录/file.go/", 16)
			theme := OneLight()
			status := ui.NewSignal(ActivityStatus(""))
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ActivityLine(func() ActivityCardOpt {
					opt := ActivityCardOpt{Icon: tc.icon, Title: tc.title, Summary: tc.summary, Status: status.Get()}
					if tc.summary != "" {
						opt.Parts = []ActivityPart{{Text: path, Code: true}}
						opt.StatusLabel = tc.label
					}
					return opt
				}, open, func() { ui.Text("Details") })
			}, 390, 200)
			defer tt.Close()
			buttonName := tc.title
			if tc.summary != "" {
				buttonName += " " + tc.summary + " " + path
			}
			before, _ := tt.Find(path)
			for _, next := range []ActivityStatus{ActivityRunning, tc.exception, ""} {
				status.Set(next)
				tt.Frame()
				marker, found := tt.AccessByRole(ui.RoleImage, tc.label)
				if found != (next == tc.exception) || tt.HasText("Running") {
					t.Fatalf("status %q: marker=%+v texts=%q", next, marker, tt.Texts())
				}
				if !found {
					if tc.summary != "" {
						if params, _ := tt.Find(path); params != before {
							t.Fatalf("argument did not recover its space: before=%v after=%v", before, params)
						}
					}
					continue
				}
				row, _ := tt.AccessByRole(ui.RoleButton, buttonName)
				r := marker.Bounds
				if r.W != theme.RowIcons().Slot || r.Center().Y != row.Bounds.Center().Y || r.X < row.Bounds.X+row.Bounds.W || r.X+r.W > 390 {
					t.Fatalf("marker=%v row=%v", r, row.Bounds)
				}
				if tc.summary != "" {
					params, _ := tt.Find(path)
					if params.W >= before.W || params.X+params.W > r.X {
						t.Fatalf("argument before=%v after=%v marker=%v", before, params, r)
					}
				}
				tt.MoveTo(r.Center())
				tt.Advance(time.Second)
				if tip, ok := tt.AccessByRole(ui.RoleText, tc.label); !ok || tip.Bounds == r {
					t.Fatalf("status tooltip missing: %q", tt.Texts())
				}
				tt.ClickAt(r.Center())
				if open.Peek() {
					t.Fatal("status marker toggled the group")
				}
			}
		})
	}
}

// TestLongRowContent 验证长路径不挤出操作按钮，也不会画进按钮或行外。
func TestLongRowContent(t *testing.T) {
	const path = "../../.gemini/antigravity-cli/mcp/openvaala/list_agents.json/abcdefghijklmnopqrstuvwxyz/0123456789/long-unbroken-filename.json"
	for _, width := range []float32{320, 390, 820} {
		for _, size := range []float32{0, 24} {
			for _, kind := range []string{"tool", "running", "link", "tail", "queue", "list", "sheet"} {
				t.Run(fmt.Sprintf("%s/%g/%g", kind, width, size), func(t *testing.T) {
					theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true, BodySize: size, CodeSize: size})
					var row ui.Element
					action := "Debug"
					clicked := false
					tt := ui.NewTester(func() {
						ApplyTheme(theme)
						ui.Column().Style(s.Width(width+32), s.Height(s.Fill), s.Background(theme.Colors.Canvas)).Children(func() {
							ui.Column().Style(s.Width(width), s.Padding(12, 0)).Children(func() {
								debug := func() ui.Element { return IconButtonWith(IconBug, action, IconButtonOpt{Size: IconButtonRow}) }
								switch kind {
								case "tool", "running", "link":
									opt := ActivityCardOpt{Title: path, Icon: IconFileText, Tool: &ActivityTool{}, Shimmer: kind == "running"}
									if kind == "link" {
										opt.Title = "File"
										opt.Extra = func() { LinkWithRole(path, TextCode).OnClick(func() { clicked = true }) }
									}
									row = ActivityCard(ui.NewSignal(false), opt, func() { debug() }, nil)
								case "tail":
									action = "Retry"
									row = TurnTail(TurnTailOpt{Status: func() TurnTailStatus { return TurnTailInterrupted }, InterruptedLabel: path, Retry: func() {}})
								case "queue":
									row = ComposerQueueRow(path, "Steer", "2 images", func() []ui.Element { return []ui.Element{debug()} })
								default:
									opt := ListRowOpt{Title: "File", Description: path, Meta: "meta", Buttons: []IconAction{{Icon: IconBug, Label: action}}}
									if kind == "list" {
										row = ListRow(opt)
									} else {
										row = SheetItem(opt)
									}
								}
							})
						})
					}, width+32, 120)
					defer tt.Close()
					tt.Advance(time.Second)
					tt.Frame()
					text, found := tt.Find(path)
					button, ok := tt.Find(action)
					bounds := row.Bounds()
					if !found || !ok || text.W <= 0 || text.X+text.W > button.X+.5 || button.X+button.W > bounds.X+bounds.W+.5 {
						t.Errorf("text=%v button=%v row=%v", text, button, bounds)
					}
					im := tt.Image()
					for y := int(button.Y); y < int(button.Y+button.H); y++ {
						for x := int(button.X); x < int(width)+30; x++ {
							if x >= int(button.Center().X)-11 && x <= int(button.Center().X)+11 && y >= int(button.Center().Y)-11 && y <= int(button.Center().Y)+11 {
								continue
							}
							if im.RGBAAt(x, y).R < 240 {
								t.Fatalf("ink outside text column at %d,%d", x, y)
							}
						}
					}
					if kind == "link" {
						tt.ClickAt(text.Center())
						if !clicked {
							t.Error("link not clickable")
						}
					}
				})
			}
		}
	}
}

// TestActivityCardTitlePriority 验证窄屏优先完整显示标题，路径只能用剩余宽度。
func TestActivityCardTitlePriority(t *testing.T) {
	for _, tc := range []struct {
		name, title string
		touch       bool
		running     bool
		linked      bool
		longTitle   bool
	}{
		{"completed/parts/english", "Read file", true, false, false, false},
		{"running/parts/chinese", "读取文件", true, true, false, false},
		{"completed/link/chinese", "读取文件", true, false, true, false},
		{"running/link/english", "Read file", true, true, true, false},
		{"desktop/running/parts", "Read file", false, true, false, false},
		{"completed/long-title", strings.Repeat("External工具", 12), true, false, false, true},
		{"running/long-title", strings.Repeat("External工具", 12), true, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const path = "…/工作区/very-long-directory/readme-abcdefghijklmnopqrstuvwxyz-0123456789.md"
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var naturalTitleWidth, naturalPathWidth float32
			theme.Motion.Reduced = true
			var card ui.Element
			var clicked bool
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ty := theme.Typography
				naturalTitleWidth = ui.ShapeText(tc.title, s.Of(s.Font(ty.Font), s.FontSize(ty.BodySize)), 0).Width
				naturalPathWidth = ui.ShapeText(path, s.Of(s.Font(ty.MonoFont), s.FontSize(ty.CodeSize)), 0).Width
				opt := ActivityCardOpt{Title: tc.title, Icon: IconFileText, Tool: &ActivityTool{}}
				if tc.running {
					opt.Status, opt.Shimmer = ActivityRunning, true
				}
				if tc.linked {
					opt.Extra = func() { LinkWithSuffix(path, " remote", TextCode).OnClick(func() {}) }
				} else {
					opt.Parts = []ActivityPart{{Text: path, Code: true}}
				}
				ui.Column().Style(s.Padding(0, theme.Space(4)), s.Gap(0), s.Background(theme.Colors.Canvas)).Children(func() {
					card = ActivityCard(ui.NewSignal(false), opt, func() {
						IconButtonWith(IconBug, "Inspect", IconButtonOpt{Size: IconButtonRow}).OnClick(func() { clicked = true })
					}, func() {})
				})
			}, 390, 110)
			defer tt.Close()
			pathBox, foundPath := tt.Find(path)
			action, foundAction := tt.Find("Inspect")
			bounds := card.Bounds()
			if !foundAction || action.X+action.W > bounds.X+bounds.W {
				t.Fatalf("action=%v card=%v", action, bounds)
			}
			titleX := bounds.X + theme.RowIcons().Slot + theme.Space(2)
			if tc.longTitle {
				if titleX+naturalTitleWidth <= action.X || pathBox.W > 1 {
					t.Fatalf("overlong title has natural width %g, path=%v action=%v", naturalTitleWidth, pathBox, action)
				}
			} else {
				if !foundPath || pathBox.W <= 0 || pathBox.W >= naturalPathWidth || pathBox.X+pathBox.W > action.X+.5 {
					t.Fatalf("argument=%v natural=%g action=%v", pathBox, naturalPathWidth, action)
				}
				// 2. 普通参数读取文字边界，独立链接根据它与标题之间的间距检查。
				if !tc.linked {
					title, found := tt.Find(tc.title)
					if !found || title.W+.5 < naturalTitleWidth {
						t.Fatalf("title=%v natural width=%g", title, naturalTitleWidth)
					}
				} else {
					wantPathX := titleX + naturalTitleWidth + 2*theme.Space(1)
					if tc.running {
						wantPathX += IconSizeLarge + theme.Space(2)
					}
					if pathBox.X+.5 < wantPathX {
						t.Fatalf("linked path starts at %g, want at least %g after full title", pathBox.X, wantPathX)
					}
				}
			}
			if tc.running {
				spinner, found := tt.Find("Running")
				if !found || spinner.X+spinner.W > action.X || math.Abs(float64(spinner.Center().Y-bounds.Center().Y)) > .5 {
					t.Fatalf("spinner=%v row=%v action=%v", spinner, bounds, action)
				}
			}
			if err := tt.Click("Inspect"); err != nil || !clicked {
				t.Fatalf("inspect not clickable: %v", err)
			}
		})
	}
}

// TestActivityLabelChange 保持同一段微光的相位，不让末尾文字变更触发淡出淡入。
func TestActivityLabelChange(t *testing.T) {
	label := ui.NewSignal("████████1")
	tt := ui.NewTester(func() {
		ApplyTheme(OneDark())
		ActivityLine(func() ActivityCardOpt { return ActivityCardOpt{Title: label.Get(), Shimmer: true} }, ui.NewSignal(false), func() {})
	}, 300, 60)
	defer tt.Close()
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	before := tt.Image()
	label.Set("████████2")
	tt.Frame()
	after := tt.Image()
	var ink int
	for y := 4; y < 24; y++ {
		for x := 2; x < 60; x++ {
			a, b := before.RGBAAt(x, y), after.RGBAAt(x, y)
			if a.R > 160 {
				ink++
			}
			if abs(int(a.R)-int(b.R)) > 4 {
				t.Fatalf("glyph flash at %d,%d: %v→%v", x, y, a, b)
			}
		}
	}
	if ink == 0 {
		t.Fatal("no running label")
	}
}

// TestActivityLineInk 比较同一字号的整段正文和活动摘要，检查末字墨迹及结束前后几何。
func TestActivityLineInk(t *testing.T) {
	for _, tc := range []struct{ name, initial, final string }{{"chinese", "执行工具并接收消息", ""}, {"mixed", "执行 1 次工具，1 条 Agent 消息", ""}, {"grow", "执行", "执行 1 次工具，1 条 Agent 消息"}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			label := ui.NewSignal(tc.initial)
			running := ui.NewSignal(true)
			var ref ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Gap(0), s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityLine(func() ActivityCardOpt { return ActivityCardOpt{Title: label.Get(), Shimmer: running.Get()} }, ui.NewSignal(false), nil)
					ui.Row().Style(s.Height(theme.Metrics.ControlHeight), s.Align(s.Center)).Children(func() { ref = theme.TextRole(ui.Text(label), TextUI).Style(s.TextColor(theme.Colors.TextSecondary)) })
				})
			}, 390, 100)
			defer tt.Close()
			tt.Advance(time.Second)
			if tc.final != "" {
				label.Set(tc.final)
				tt.Advance(time.Second)
			}
			check := func() ui.Rect {
				t.Helper()
				im := tt.Image()
				r := ref.Bounds()
				end := int(r.X + r.W)
				ink := 0
				for y := 0; y < 36; y++ {
					for x := end - 15; x < end; x++ {
						want := im.RGBAAt(x, y+36).R
						got := im.RGBAAt(x, y).R
						if want > 40 {
							ink++
							if got+2 < want {
								t.Fatalf("last glyph at %d,%d: %d want >=%d", x, y, got, want)
							}
						}
					}
				}
				if ink == 0 {
					t.Fatal("empty reference")
				}
				left, top, right, bottom := end, 36, 0, 0
				for y := 0; y < 36; y++ {
					for x := 0; x < end; x++ {
						if im.RGBAAt(x, y).R > 0 {
							left = min(left, x)
							top = min(top, y)
							right = max(right, x+1)
							bottom = max(bottom, y+1)
						}
					}
				}
				v := ui.Rect{X: float32(left), Y: float32(top), W: float32(right - left), H: float32(bottom - top)}
				t.Logf("running=%v ink=%v layout width=%g last glyph pixels=%d", running.Peek(), v, r.W, ink)
				return v
			}
			a := check()
			running.Set(false)
			tt.Frame()
			b := check()
			if a != b || a.W <= 0 || a.X+a.W > ref.Bounds().W {
				t.Fatal(a, b, ref.Bounds())
			}
		})
	}
}

// TestToolTypography 验证工具卡正文间距、复制热区和运行标记相对实际墨迹的位置。
func TestToolTypography(t *testing.T) {
	for _, touch := range []bool{false, true} {
		for _, title := range []string{"执行工具", "Execute"} {
			t.Run(fmt.Sprintf("%t/%s", touch, title), func(t *testing.T) {
				theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: touch})
				var card ui.Element
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Column().Style(s.Background(theme.Colors.Canvas), s.Width(s.Fill)).Children(func() {
						card = ActivityCard(ui.NewSignal(true), ActivityCardOpt{Title: title, Status: ActivityRunning, Tool: &ActivityTool{Output: func() {
							ANSIOutput("command\nresult", ANSIOutputOpt{Embedded: true, CopyLabel: "Copy test", MaxHeight: 320})
						}}}, nil, nil)
					})
				}, 390, 220)
				defer tt.Close()
				tt.Advance(time.Second)
				spin, _ := tt.Find("Running")
				r, _ := tt.Find("command")
				end, _ := tt.Find("result")
				copy, _ := tt.Find("Copy test")
				im := tt.Image()
				lo, hi := 100, 0
				for y := 0; y < int(theme.Metrics.RowHeight); y++ {
					for x := 0; x < int(spin.X); x++ {
						if im.RGBAAt(x, y).R > 90 {
							lo = min(lo, y)
							hi = max(hi, y+1)
						}
					}
				}
				center := float32(lo+hi) / 2
				delta := spin.Center().Y - center
				top := r.Y - theme.Metrics.RowHeight
				bottom := card.Bounds().H - end.Y - end.H
				t.Log(theme.Typography.MonoFont, r, top, bottom, copy, spin, center, delta)
				if delta < -1 || delta > 1 || lo >= hi {
					t.Error("spinner offset", delta)
				}
				if theme.Typography.MonoFont != FontMono || r.H != 20 || r.X != 12 || top != 8 || bottom != 8 || touch && (copy.W < 44 || copy.H < 44) {
					t.Error("tool layout")
				}
			})
		}
	}
}

// TestActivityToolJSONInsets 验证嵌入阅读器共用工具外框，折叠图标和标题不重复缩进。
func TestActivityToolJSONInsets(t *testing.T) {
	for _, touch := range []bool{false, true} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: touch})
			ApplyTheme(theme)
			ActivityCard(ui.NewSignal(true), ActivityCardOpt{Title: "Call", Tool: &ActivityTool{Output: func() { JSONView(`{"key":1}`, JSONOpt{Title: "Parameters", Embedded: true}) }}}, nil, nil)
		}, 390, 400)
		defer tt.Close()
		tt.Advance(time.Second)
		header, _ := tt.Find("Parameters")
		gutter, _ := tt.Find("Collapse node")
		copy, _ := tt.Find("Copy JSON")
		if header.X != 12 || gutter.X != 12 || touch && (copy.W < 44 || copy.H < 44) {
			t.Fatal(header, gutter, copy)
		}
	}
}

// TestActivityToolBaseline 验证混排工具标题共享基线，状态图标按文字墨迹居中。
func TestActivityToolBaseline(t *testing.T) {
	for _, touch := range []bool{false, true} {
		for _, title := range []string{"读取文件", "Read file"} {
			t.Run(fmt.Sprintf("%t/%s", touch, title), func(t *testing.T) {
				theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: touch})
				const code = "hello.go"
				var a, b float32
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ty := theme.Typography
					baseline := func(v, font string, size, height float32) float32 {
						return ui.ShapeText(v, s.Of(s.Font(font), s.FontSize(size), s.FixedLineHeight(height)), 0).Lines[0].Baseline
					}
					a = baseline(title, ty.Font, ty.BodySize, ty.UILineHeight)
					b = baseline(code, ty.MonoFont, ty.CodeSize, ty.CodeLineHeight)
					ui.Column().Style(s.Width(s.Fill), s.Background(theme.Colors.Canvas)).Children(func() {
						ActivityCard(ui.NewSignal(false), ActivityCardOpt{Title: title, Parts: []ActivityPart{{Text: code, Code: true}}, Tool: &ActivityTool{}, Status: ActivityRunning}, nil, nil)
					})
				}, 390, 100)
				defer tt.Close()
				tt.Frame()
				titleBox, ok := tt.Find(title)
				codeBox, found := tt.Find(code)
				spin, _ := tt.Find("Running")
				a += titleBox.Y
				b += codeBox.Y
				im := tt.Image()
				lo, hi := 100, 0
				for y := 0; y < int(theme.Metrics.RowHeight); y++ {
					for _, r := range []ui.Rect{titleBox, codeBox} {
						for x := int(r.X); x < int(r.X+r.W); x++ {
							if im.RGBAAt(x, y).R > 90 {
								lo = min(lo, y)
								hi = max(hi, y+1)
							}
						}
					}
				}
				delta := spin.Center().Y - float32(lo+hi)/2
				t.Log("baseline", a, b, "spinner", spin.Center().Y, "ink", lo, hi, "delta", delta)
				if !ok || !found || a-b > .5 || b-a > .5 || delta < -1 || delta > 1 || lo >= hi {
					t.Fatal(titleBox, codeBox, spin)
				}
			})
		}
	}
}

// TestActivityLineDetails 验证没有详情的行既不接受点击也不显示箭头。
func TestActivityLineDetails(t *testing.T) {
	for _, hasDetails := range []bool{false, true} {
		t.Run(fmt.Sprint(hasDetails), func(t *testing.T) {
			open := ui.NewSignal(false)
			var details func()
			if hasDetails {
				details = func() { ui.Text("Body") }
			}
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Background(s.RGB(255, 255, 255)), s.Width(s.Fill)).Children(func() {
					ActivityLine(func() ActivityCardOpt { return ActivityCardOpt{Title: "I"} }, open, details)
				})
			}, 320, 140)
			defer tt.Close()
			// 1. 标题之外只有可展开行绘制箭头。
			r, ok := tt.Find("I")
			if !ok {
				t.Fatal(tt.Texts())
			}
			im := tt.Image()
			arrow := false
			for y := 0; y < int(r.H); y++ {
				for x := 10; x < 320; x++ {
					if im.RGBAAt(x, y).R < 210 {
						arrow = true
					}
				}
			}
			if arrow != hasDetails {
				t.Fatalf("arrow=%v row=%v", arrow, r)
			}
			// 2. 点标题只有在存在详情时才会展开。
			tt.ClickAt(r.Center())
			tt.Advance(time.Second)
			if open.Peek() != hasDetails || tt.HasText("Body") != hasDetails {
				t.Fatal(open.Peek(), tt.Texts())
			}
		})
	}
}
