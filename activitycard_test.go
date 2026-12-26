package kit

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// TestActivityGroupMembersKeepsBody 验证追加成员只重排间距，不重建前一条正文。
func TestActivityGroupMembersKeepsBody(t *testing.T) {
	for _, touch := range []bool{false, true} {
		t.Run(fmt.Sprint(touch), func(t *testing.T) {
			members := ui.NewSignalFunc([]string{"Agent message"}, nil)
			mounts := 0
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
				ApplyTheme(theme)
				ActivityGroupMembers(members.Get, func(member string) string { return member },
					func(member string) bool { return member == "Tool" }, func(box ui.Element, read func() string, _ func() bool) {
						box.Children(func() {
							ui.Dynamic(func() {
								title := read()
								if title == "Agent message" {
									mounts++
								}
								ui.Text(title)
							})
						})
					})
			}, 390, 120)
			defer tt.Close()
			members.Set([]string{"Agent message", "Tool"})
			tt.Frame()
			if mounts != 1 || !tt.HasText("Tool") {
				t.Fatalf("appending a tool remounted the existing message: mounts=%d, texts=%q", mounts, tt.Texts())
			}
		})
	}
}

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

// TestActivityCardRightAlignedActions 检查实有操作贴右，真实调试按钮在桌面显隐时不重排。
func TestActivityCardRightAlignedActions(t *testing.T) {
	for _, tc := range []struct {
		name          string
		touch         bool
		width, target float32
	}{{"desktop", false, 360, 20}, {"narrow touch", true, 220, 44}} {
		t.Run(tc.name, func(t *testing.T) {
			var singleClicks, pairedClicks, inspectClicks int
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				ui.Column().Style(s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityCard(nil, ActivityCardOpt{Title: "Interrupted", Icon: IconBan, Retry: &ActivityRetry{Label: "Retry interruption", OnClick: func() { singleClicks++ }}}, nil, nil)
					ActivityCard(nil, ActivityCardOpt{Title: "Failed", Icon: IconBan, Retry: &ActivityRetry{Label: "Retry failure", OnClick: func() { pairedClicks++ }}}, func() {
						IconButtonWith(IconBug, "Inspect", IconButtonOpt{Size: IconButtonProcessRow}).OnClick(func() { inspectClicks++ })
					}, nil)
				})
			}, tc.width, 160)
			defer tt.Close()
			tt.Advance(time.Second)
			bounds := func(name string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(name)
				if !ok {
					t.Fatalf("missing %s: %v", name, tt.Texts())
				}
				return r
			}
			single, paired, debug := bounds("Retry interruption"), bounds("Retry failure"), bounds("Inspect")
			if single.X != debug.X || single.X+single.W != tc.width || single.W != tc.target || paired.X+paired.W+4 != debug.X || paired.W != tc.target || debug.W != tc.target {
				t.Errorf("unexpected action bounds: one=%v two=%v/%v", single, paired, debug)
			}
			if !tc.touch {
				before := activityLinePixels(tt, debug)
				tt.MoveTo(bounds("Failed").Center())
				tt.Advance(time.Second)
				if slices.Equal(before, activityLinePixels(tt, debug)) || bounds("Inspect") != debug || bounds("Retry failure") != paired {
					t.Fatal("Inspect hover did not reveal the icon in its original bounds")
				}
				tt.MoveTo(ui.Point{X: 1, Y: 140})
				tt.Advance(time.Second)
				if err := tt.Focus("Inspect"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if slices.Equal(before, activityLinePixels(tt, debug)) || bounds("Inspect") != debug || bounds("Retry failure") != paired {
					t.Fatal("Inspect keyboard focus did not reveal the icon in its original bounds")
				}
			}
			for _, p := range []ui.Point{single.Center(), paired.Center(), debug.Center()} {
				if tc.touch {
					tt.FingerDown(p)
					tt.FingerUp(p)
				} else {
					tt.MoveTo(p)
					tt.Frame()
					tt.ClickAt(p)
				}
			}
			if singleClicks != 1 || pairedClicks != 1 || inspectClicks != 1 {
				t.Fatalf("clicks: one=%d two=%d/%d", singleClicks, pairedClicks, inspectClicks)
			}
		})
	}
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
				for _, node := range tt.AccessAll() {
					if node.Name == label {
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
			ANSIOutput("\x1b[32mPASS\x1b[0m", ANSIOutputOpt{Embedded: true, CopyLabel: "Copy inner"}).Style(s.Height(80))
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
				if r, ok := tt.Find("Tail"); !ok || r.H != theme.processRowHeight {
					t.Fatalf("%s: tail bounds = %v, want height %v", tc.name, r, theme.processRowHeight)
				}
				for _, label := range []string{"Waiting", "Slow", "Copy", "Stopped", "Retry"} {
					if visible := tt.HasText(label); visible != slices.Contains(tc.labels, label) {
						t.Fatalf("%s: %q visible = %v; want %v", tc.name, label, visible, tc.labels)
					}
				}
				if tc.status == TurnTailWaiting || tc.status == TurnTailSlow {
					var dotID uint64
					for _, node := range tt.AccessAll() {
						if node.Name == "Waiting" {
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
			ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: label.Get(), Shimmer: running.Get()} }, Open: open, Details: func() { ui.Text("Details") }})
		}, 390, 240)
		defer tt.Close()
		a, _ := tt.Find("Thinking")
		running.Set(false)
		label.Set("Thought for 12s")
		tt.Advance(time.Second)
		b, ok := tt.Find("Thought for 12s")
		wantHeight := float32(32)
		if touch {
			wantHeight = 36
		}
		if !ok || a.H != b.H || a.H != wantHeight || tt.HasText("Details") {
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
					ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
						return ActivityCardOpt{Icon: icon.Get(), Title: tc.title, Shimmer: true, Summary: summary.Get(), Parts: tc.parts}
					}, Open: open, Details: func() { ui.Text("Details") }})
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
				for _, n := range tt.AccessAll() {
					if n.Role == ui.RoleButton && n.Name == buttonName() {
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
				if !ok || !found || action.X+.5 < titleX+titleWidth || params.X < action.X+action.W || params.X+params.W > line.Bounds.X+line.Bounds.W || math.Abs(float64(action.Center().Y-line.Bounds.Center().Y)) > .5 {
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
					ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
						opt := ActivityCardOpt{Group: true, Icon: IconListTree, Title: tc.title, Shimmer: true, Status: tc.status, StatusLabel: statusName}
						if preview.Get() {
							opt.Summary, opt.Parts = tc.action, []ActivityPart{{Text: path, Code: true}}
						}
						return opt
					}, Open: open, Details: func() { ui.Text("Details") }})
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
			if action.X < title.X+title.W || params.X < action.X+action.W || params.X+params.W > button.Bounds.X+button.Bounds.W {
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
				ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
					opt := ActivityCardOpt{Icon: tc.icon, Title: tc.title, Summary: tc.summary, Status: status.Get()}
					if tc.summary != "" {
						opt.Parts = []ActivityPart{{Text: path, Code: true}}
						opt.StatusLabel = tc.label
					}
					return opt
				}, Open: open, Details: func() { ui.Text("Details") }})
			}, 390, 200)
			defer tt.Close()
			buttonName := tc.title
			if tc.summary != "" {
				buttonName += " " + tc.summary + " " + path
			}
			before, _ := tt.Find(path)
			for _, next := range []ActivityStatus{ActivityRunning, tc.exception, ""} {
				status.Set(next)
				tt.Advance(theme.Motion.Fade + 32*time.Millisecond)
				label := tc.label
				if next == ActivityRunning {
					label = "Running"
				}
				marker, found := tt.AccessByRole(ui.RoleImage, label)
				if found != (next != "") {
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
				if next == ActivityRunning {
					continue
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

// TestActivityToolStatusCenter 验证运行标记对齐标题、失败标记对齐图标，完成时不占槽。
func TestActivityToolStatusCenter(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{
		{"touch", true},
		{"desktop", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 在同一张工具卡上切换运行中、失败和无状态。
			theme, _ := BuildTheme("floating", "one", true, ThemeOptions{Touch: tc.touch})
			theme.Motion.Reduced = true
			status := ui.NewSignal(ActivityRunning)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityCard(ui.NewSignal(false), ActivityCardOpt{
						Title: "Run", Icon: IconTerminal, Tool: &ActivityTool{}, DynamicStatus: status.Get,
					}, nil, func() {})
				})
			}, 300, 80)
			defer tt.Close()
			const scale = 3
			tt.SetScale(scale)
			// 2. 取首图标和标题右侧状态图标的真实墨迹包围框。
			ink := func(from, to float32) image.Rectangle {
				img := tt.Image()
				var bounds image.Rectangle
				for y := 0; y < img.Bounds().Max.Y; y++ {
					for x := int(from * scale); x < int(to*scale); x++ {
						if img.RGBAAt(x, y) != img.RGBAAt(img.Bounds().Max.X-1, y) {
							bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				return bounds
			}
			rowIcon := ink(0, 20)
			title := ink(24, 60)
			var running image.Rectangle
			for _, next := range []ActivityStatus{ActivityRunning, ActivityFailed, ""} {
				status.Set(next)
				tt.Frame()
				marker := ink(60, 125)
				if next == "" {
					if !marker.Empty() {
						t.Fatalf("completed tool kept status ink: %v", marker)
					}
					continue
				}
				reference := rowIcon
				verticalLimit := 2
				if next == ActivityRunning {
					reference = title
					verticalLimit = 2 * scale // 标记和文字的光学中心相差至多 1pt。
				}
				if reference.Empty() || marker.Empty() || abs(marker.Min.Y+marker.Max.Y-reference.Min.Y-reference.Max.Y) > verticalLimit {
					t.Fatalf("%s marker ink %v is not vertically centered with %v", next, marker, reference)
				}
				if next == ActivityRunning {
					running = marker
				} else if abs(marker.Min.X+marker.Max.X-running.Min.X-running.Max.X) > 2 {
					t.Fatalf("failed ink %v is not centered with running ink %v", marker, running)
				}
			}
		})
	}
}

// TestActivityLineTrailingStatus 验证触控窄屏的状态图标和行尾按钮共列，桌面仍用紧凑槽位。
func TestActivityLineTrailingStatus(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{
		{"touch", true},
		{"desktop", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 用同一内容列绘制过程组状态和模型错误操作。
			theme, _ := BuildTheme("floating", "one", true, ThemeOptions{Touch: tc.touch})
			theme.Motion.Reduced = true
			const scale = 3
			statusRows := []struct {
				status ActivityStatus
				label  string
			}{
				{ActivityFailed, "Failed"},
				{ActivityInterrupted, "Interrupted"},
				{ActivityRunning, "Running"},
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Space(4)), s.Background(theme.Colors.Canvas)).Children(func() {
					for _, row := range statusRows {
						ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
							return ActivityCardOpt{Title: "Process", Group: true, Status: row.status}
						}})
					}
					ActivityCard(nil, ActivityCardOpt{Title: "Model error"}, func() {
						IconButtonTip(IconRefresh, "Retry")
						IconButtonWith(IconBug, "Inspect", IconButtonOpt{Size: IconButtonRow})
					}, nil)
				})
			}, 390, 200)
			defer tt.Close()
			tt.SetScale(scale)
			tt.Frame()
			inspect, found := tt.AccessByRole(ui.RoleButton, "Inspect")
			if !found {
				t.Fatal("missing trailing action")
			}
			image := tt.Image()
			for _, row := range statusRows {
				// 2. 检查实际墨迹完整落在槽内，并以槽的中心为准。
				marker, found := tt.AccessByRole(ui.RoleImage, row.label)
				if !found {
					t.Fatalf("missing marker %s", row.label)
				}
				bounds := marker.Bounds
				right := bounds.X + bounds.W
				if right != inspect.Bounds.X+inspect.Bounds.W {
					t.Errorf("%s right=%g, action right=%g", row.label, right, inspect.Bounds.X+inspect.Bounds.W)
				}
				if !tc.touch {
					if bounds.W != theme.RowIcons().Slot {
						t.Errorf("desktop %s width=%g want %g", row.label, bounds.W, theme.RowIcons().Slot)
					}
					continue
				}
				if bounds.W != inspect.Bounds.W || bounds.Center().X != inspect.Bounds.Center().X {
					t.Errorf("%s bounds=%v, action bounds=%v", row.label, bounds, inspect.Bounds)
				}
				leftInk, rightInk := image.Bounds().Max.X, -1
				for y := int(bounds.Y * scale); y < int((bounds.Y+bounds.H)*scale); y++ {
					for x := int(bounds.X * scale); x < int(right*scale); x++ {
						if image.RGBAAt(x, y) != image.RGBAAt(image.Bounds().Max.X-1, y) {
							leftInk, rightInk = min(leftInk, x), max(rightInk, x)
						}
					}
				}
				if leftInk >= rightInk || rightInk+1 >= int(right*scale) || math.Abs(float64(leftInk+rightInk+1)/2-float64(bounds.Center().X*scale)) > 1 {
					t.Errorf("%s ink x=[%d,%d] not centered inside %v", row.label, leftInk, rightInk, bounds)
				}
			}
		})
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
				if !found || spinner.X+spinner.W > action.X || spinner.Center().Y != bounds.Center().Y+theme.processTitleMarkerOffset {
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
		ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: label.Get(), Shimmer: true} }, Open: ui.NewSignal(false), Details: func() {}})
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
					ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: label.Get(), Shimmer: running.Get()} }, Open: ui.NewSignal(false)})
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
				header, _ := tt.Find(title)
				spin, _ := tt.Find("Running")
				r, _ := tt.Find("command")
				end, _ := tt.Find("result")
				copy, _ := tt.Find("Copy test")
				im := tt.Image()
				lo, hi := 100, 0
				for y := 0; y < int(header.H); y++ {
					for x := 0; x < int(spin.X); x++ {
						if im.RGBAAt(x, y).R > 90 {
							lo = min(lo, y)
							hi = max(hi, y+1)
						}
					}
				}
				center := float32(lo+hi) / 2
				delta := spin.Center().Y - center
				top := r.Y - header.H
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

func TestToolStatusInkAlignment(t *testing.T) {
	for _, dynamic := range []bool{false, true} {
		t.Run(fmt.Sprintf("dynamic=%t", dynamic), func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			opt := ActivityCardOpt{Title: "Execute", Status: ActivityRunning, Tool: &ActivityTool{Output: func() { ui.Text("output") }}}
			if dynamic {
				opt.DynamicStatus = ui.NewSignal(ActivityRunning).Get
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Background(theme.Colors.Canvas), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ActivityCard(ui.NewSignal(true), opt, nil, nil)
				})
			}, 390, 120)
			defer tt.Close()
			tt.SetReduceMotion(true)
			tt.Advance(time.Second)
			marker, ok := tt.Find("Running")
			if !ok {
				t.Fatal("运行标记未显示")
			}
			im := tt.Image()
			center := func(left, right int, threshold uint8) float32 {
				lo, hi := 100, 0
				for y := 0; y < int(theme.processRowHeight); y++ {
					for x := left; x < right; x++ {
						if im.RGBAAt(x, y).R > threshold {
							lo, hi = min(lo, y), max(hi, y+1)
						}
					}
				}
				if lo >= hi {
					t.Fatalf("区间 %d..%d 没有墨迹", left, right)
				}
				return float32(lo+hi) / 2
			}
			title := center(int(theme.RowIcons().Slot+theme.Space(2)), int(marker.X)-2, 90)
			spinner := center(int(marker.X), int(marker.X+marker.W+1), theme.Colors.Canvas.R)
			t.Logf("标题墨迹中心 %g，转圈墨迹中心 %g", title, spinner)
			if math.Abs(float64(title-spinner)) > 1 {
				t.Fatalf("标题墨迹中心 %g，转圈墨迹中心 %g", title, spinner)
			}
		})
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

// TestActivityLineDetails 验证展开操作只改变首图标，文尾不再绘制箭头。
func TestActivityLineDetails(t *testing.T) {
	for _, tc := range []struct {
		name       string
		expandable bool
		interact   func(*ui.Tester, ui.Rect)
		icon       *ui.SVG
		open       bool
	}{
		{"closed", true, nil, IconListTree, false},
		{"hover", true, func(tt *ui.Tester, r ui.Rect) { tt.MoveTo(r.Center()) }, IconChevronRight, false},
		{"focus", true, func(tt *ui.Tester, _ ui.Rect) { tt.Key(0, ui.KeyTab) }, IconChevronRight, false},
		{"expanded", true, func(tt *ui.Tester, r ui.Rect) { tt.ClickAt(r.Center()); tt.MoveTo(ui.Point{Y: 120}) }, IconChevronDown, true},
		{"read-only", false, func(tt *ui.Tester, r ui.Rect) { tt.ClickAt(r.Center()) }, IconListTree, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			makeLine := func(icon *ui.SVG, details func()) *ui.Tester {
				return ui.NewTester(func() {
					ApplyTheme(OneLight())
					ui.Column().Style(s.Background(s.RGB(255, 255, 255)), s.Width(s.Fill)).Children(func() {
						ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
							return ActivityCardOpt{Title: "I", Icon: icon, CountsOngoing: true, Counts: []ActivityCount{{Icon: IconWrench, Count: 1}, {Icon: IconBrain, Count: 2}, {Icon: IconBot, Count: 3}}}
						}, Open: open, Details: details})
					})
				}, 320, 140)
			}
			var details func()
			if tc.expandable {
				details = func() { ui.Text("Body") }
			}
			reference := makeLine(tc.icon, nil)
			want := reference.Image()
			reference.Close()
			tt := makeLine(IconListTree, details)
			defer tt.Close()
			r, ok := tt.Find("I")
			if !ok {
				t.Fatal(tt.Texts())
			}
			if tc.interact != nil {
				tc.interact(tt, r)
			}
			tt.Advance(time.Second)
			if open.Peek() != tc.open || tt.HasText("Body") != tc.open {
				t.Fatal(open.Peek(), tt.Texts())
			}
			got := tt.Image()
			for y := 6; y < int(r.H)-6; y++ {
				for _, span := range [][2]int{{2, 20}, {50, 300}} {
					for x := span[0]; x < span[1]; x++ {
						if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
							t.Fatalf("unexpected icon pixel at (%v,%v), left slot or row tail", x, y)
						}
					}
				}
			}
		})
	}
}

// TestActivityLineContentMotion 验证追加参数、切换动作或更新标题会触发过渡。
func TestActivityLineContentMotion(t *testing.T) {
	for _, tc := range []struct {
		name     string
		update   func(*ActivityCardOpt)
		animated bool
	}{
		{"append", func(o *ActivityCardOpt) { o.Parts = []ActivityPart{{Text: "path.go", Code: true}} }, true},
		{"phase", func(o *ActivityCardOpt) { o.PreviewKey = "call:executing"; o.Summary = "Executing" }, true},
		{"title", func(o *ActivityCardOpt) { o.Title = "Completed" }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			base := ActivityCardOpt{Title: "Tools", Summary: "Preparing", Parts: []ActivityPart{{Text: "path", Code: true}}, PreviewKey: "call:planning"}
			opt := ui.NewSignalFunc(base, nil)
			tt := ui.NewTester(func() { ApplyTheme(theme); ActivityLine(ActivityLineOpt{Summary: opt.Get, Open: ui.NewSignal(false)}) }, 400, 100)
			defer tt.Close()
			tt.Advance(350 * time.Millisecond)
			next := base
			tc.update(&next)
			opt.Set(next)
			tt.Frame()
			if got := tt.FrameRequested(); got != tc.animated {
				t.Fatalf("animation %v, want %v", got, tc.animated)
			}
		})
	}
}

// TestActivityStatusContinuity 验证工具卡和聚合行的状态槽保留原来的转圈相位。
func TestActivityStatusContinuity(t *testing.T) {
	for _, card := range []bool{false, true} {
		t.Run(fmt.Sprintf("card=%t", card), func(t *testing.T) {
			const title = "Tools"
			status := ui.NewSignal(ActivityRunning)
			makeRow := func(part *ui.Signal[string]) *ui.Tester {
				return ui.NewTester(func() {
					ApplyTheme(OneLight())
					if card {
						ActivityCard(ui.NewSignal(false), ActivityCardOpt{Status: ActivityFailed, DynamicStatus: status.Get, Action: func() (string, []ActivityPart) { return title, []ActivityPart{{Text: part.Get(), Code: true}} }}, nil, nil)
					} else {
						ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
							return ActivityCardOpt{Title: title, Status: status.Get(), Parts: []ActivityPart{{Text: part.Get(), Code: true}}}
						}, Open: ui.NewSignal(false)})
					}
				}, 400, 160)
			}
			part := ui.NewSignal("abc")
			ref, tt := makeRow(ui.NewSignal("abc")), makeRow(part)
			defer ref.Close()
			defer tt.Close()
			for range 11 {
				ref.Frame()
				tt.Frame()
			}
			part.Set("abcd")
			ref.Frame()
			tt.Frame()
			a, okA := ref.AccessByRole(ui.RoleImage, "Running")
			b, okB := tt.AccessByRole(ui.RoleImage, "Running")
			if !okA || !okB || a.Bounds.W != b.Bounds.W || a.Bounds.H != b.Bounds.H {
				t.Fatal(a, b)
			}
			imA, imB := ref.Image(), tt.Image()
			for y := range int(a.Bounds.H) {
				for x := range int(a.Bounds.W) {
					if imA.RGBAAt(int(a.Bounds.X)+x, int(a.Bounds.Y)+y) != imB.RGBAAt(int(b.Bounds.X)+x, int(b.Bounds.Y)+y) {
						t.Fatalf("spinner changed phase at %d,%d", x, y)
					}
				}
			}
			status.Set("")
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleImage, "Running"); ok || !tt.FrameRequested() {
				t.Fatalf("status did not start leaving: %v", tt.Texts())
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatal("status continued to animate")
			}
		})
	}
}

// TestActivityLineIconMotion 验证从业务图标切换到展开箭头时有中间帧，行不重建。
func TestActivityLineIconMotion(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: "Details", Icon: IconFileText} }, Open: open, Details: func() { ui.Text("Body") }})
	}, 250, 150)
	defer tt.Close()
	id := func() uint64 {
		for _, n := range tt.AccessAll() {
			if n.Name == "Details" && n.Role == ui.RoleButton {
				return n.ID
			}
		}
		return 0
	}
	slot := func() []byte {
		im := tt.Image()
		var rgb []byte
		for y := range 28 {
			for x := range 16 {
				p := im.RGBAAt(x, y)
				rgb = append(rgb, p.R, p.G, p.B)
			}
		}
		return rgb
	}
	beforeID, before := id(), slot()
	r, _ := tt.Find("Details")
	tt.MoveTo(r.Center())
	tt.Advance(32 * time.Millisecond)
	mid := slot()
	tt.Advance(time.Second)
	if beforeID == 0 || beforeID != id() || slices.Equal(mid, before) || slices.Equal(mid, slot()) {
		t.Fatal("leading icon did not transition in its row")
	}
}

// TestTurnTailWaitingAlignment 验证慢响应文字和活动行正文共用同一列。
func TestTurnTailWaitingAlignment(t *testing.T) {
	for _, touch := range []bool{false, true} {
		t.Run(fmt.Sprintf("touch=%t", touch), func(t *testing.T) {
			const title, waiting = "Tools", "Waiting for model response"
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
				ApplyTheme(theme)
				ui.Column().Children(func() {
					ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: title, Icon: IconFileText} }, Open: ui.NewSignal(false)})
					TurnTail(TurnTailOpt{Status: func() TurnTailStatus { return TurnTailSlow }, SlowLabel: waiting})
				})
			}, 370, 100)
			defer tt.Close()
			tt.Advance(time.Second)
			line, ok := tt.AccessByRole(ui.RoleText, title)
			slow, shown := tt.AccessByRole(ui.RoleText, waiting)
			if !ok || !shown || line.Bounds.X != slow.Bounds.X {
				t.Fatalf("activity=%v waiting=%v", line.Bounds, slow.Bounds)
			}
		})
	}
}

// TestActivityCardStatusSharesTrigger 验证动态状态图标不分割展开热区或焦点顺序。
func TestActivityCardStatusSharesTrigger(t *testing.T) {
	for _, status := range []ActivityStatus{ActivityRunning, ActivityFailed} {
		t.Run(string(status), func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ActivityCard(open, ActivityCardOpt{Title: "Tool", DynamicStatus: func() ActivityStatus { return status }, StatusLabel: "Tool failed"}, nil, func() { ui.Text("Body") })
				Button("Next")
			}, 360, 180)
			defer tt.Close()
			tt.Advance(time.Second)
			label := "Tool failed"
			if status == ActivityRunning {
				label = "Running"
			}
			marker, ok := tt.Find(label)
			if !ok || marker.Empty() {
				t.Fatalf("status marker missing: %v", tt.Texts())
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Tool") {
				t.Fatal("card did not take focus")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Next") {
				t.Fatal("status marker intercepted Tab")
			}
			tt.ClickAt(marker.Center())
			if !open.Peek() || !tt.HasText("Body") {
				t.Fatal("click on status marker did not expand the card")
			}
		})
	}
}

// TestActivityLineDetailGuide 验证过程组引导线与图标槽对齐，单独思考行不缩进。
func TestActivityLineDetailGuide(t *testing.T) {
	for _, tc := range []struct {
		name          string
		touch, group  bool
		guide, detail int
	}{
		{"desktop group", false, true, 8, 16},
		{"touch group", true, true, 8, 16},
		{"desktop reasoning", false, false, 8, 0},
		{"touch reasoning", true, false, 8, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const left = 16
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			theme.Colors.BorderVariant = s.Hex("#678ca0")
			open := ui.NewSignal(false)
			var detail ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(s.Fill), s.Padding(12, left), s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
						return ActivityCardOpt{Title: "Activity", Icon: IconFileText, Group: tc.group}
					}, Open: open, Details: func() {
						detail = ui.Box().Style(s.Height(48))
					}})
				})
			}, 320, 140)
			defer tt.Close()
			tt.SetScale(2)
			tt.Click("Activity")
			tt.Advance(time.Second)
			r := detail.Bounds()
			if !detail.Valid() || r.Empty() {
				t.Fatal("detail did not open")
			}
			y := int(r.Center().Y * 2)
			x := 2 * (left + tc.guide)
			pixels := tt.Image()
			for _, dx := range []int{-2, -1, 0, 1} {
				want := pixels.RGBAAt(0, 0)
				if tc.group && (dx == -1 || dx == 0) {
					c := theme.Colors.BorderVariant
					want.R, want.G, want.B, want.A = c.R, c.G, c.B, c.A
				}
				if got := pixels.RGBAAt(x+dx, y); got != want {
					t.Errorf("guide pixel at (%d, %d) = %v, want %v", x+dx, y, got, want)
				}
			}
			if r.X != float32(left+tc.detail) {
				t.Errorf("detail X=%g, want %d", r.X, left+tc.detail)
			}
			open.Set(false)
			tt.Advance(time.Second)
			if detail.Valid() || tt.Image().RGBAAt(x, y) != pixels.RGBAAt(0, 0) {
				t.Fatal("guide or detail remained after closing")
			}
		})
	}
}

// TestActivityLineGroupSpacing 验证父容器的消息间距不进入过程组。
func TestActivityLineGroupSpacing(t *testing.T) {
	for _, tc := range []struct {
		name       string
		outerUnits int
	}{
		{"without message gap", 0},
		{"with message gap", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Gap(theme.Space(tc.outerUnits))).Children(func() {
					ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
						return ActivityCardOpt{Title: "Process group", Group: true}
					}, Open: open, Details: func() {
						ui.Box().Label("First step").Style(s.Height(20))
						ui.Box().Label("Second step").Style(s.Height(20))
					}})
					ui.Box().Label("Next message").Style(s.Height(20))
				})
			}, 320, 180)
			defer tt.Close()
			if err := tt.Click("Process group"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			header, headerOK := tt.Find("Process group")
			first, firstOK := tt.Find("First step")
			second, secondOK := tt.Find("Second step")
			next, nextOK := tt.Find("Next message")
			if !headerOK || !firstOK || !secondOK || !nextOK {
				t.Fatal("group did not expand", tt.Texts())
			}
			if a, b := first.Y-header.Y-header.H, second.Y-first.Y-first.H; a != 8 || b != 8 {
				t.Errorf("header to first = %gpt, first to second = %gpt; want 8pt each", a, b)
			}
			if got, want := next.Y-second.Y-second.H, 8+theme.Space(tc.outerUnits); got != want {
				t.Errorf("last step to next message = %gpt, want %gpt including group padding", got, want)
			}
		})
	}
}

// TestActivityLinePreviewRoll 验证预览滚动时的墨迹、顺序和占位。
func TestActivityLinePreviewRoll(t *testing.T) {
	const action = "读取"
	for _, tc := range []struct {
		name             string
		initial, reduced bool
	}{{"mount", true, false}, {"appear", false, false}, {"reduced", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			theme := OneLight()
			theme.Motion.Reduced = tc.reduced
			base := ActivityCardOpt{Title: "Tools", Summary: action, Parts: []ActivityPart{{Text: "aa.go", Code: true}}, PreviewKey: "read:a"}
			opt := ui.NewSignalFunc(ActivityCardOpt{Title: base.Title}, nil)
			if tc.initial {
				opt.Set(base)
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Background(s.RGB(255, 255, 255))).Children(func() { ActivityLine(ActivityLineOpt{Summary: opt.Get, Open: ui.NewSignal(false)}) })
			}, 360, 60)
			defer tt.Close()
			set := func(v ActivityCardOpt) { opt.Set(v); tt.Frame() }
			if !tc.initial {
				set(base)
			}
			actionBox, ok := tt.Find(action)
			if !ok {
				t.Fatal("no action layout", tt.Texts())
			}
			paramBox, ok := tt.Find("aa.go")
			if !ok {
				t.Fatal("no parameter layout", tt.Texts())
			}
			var fullAction, firstParam, lastParam []byte
			firstBox, lastBox := paramBox, paramBox
			firstBox.W /= 5
			lastBox.X += firstBox.W * 4
			lastBox.W = firstBox.W
			initial := activityLinePixels(tt, actionBox)
			tt.Advance(47 * time.Millisecond)
			middle := activityLinePixels(tt, actionBox)
			earlyFirst, earlyLast := activityLinePixels(tt, firstBox), activityLinePixels(tt, lastBox)
			tt.Advance(340 * time.Millisecond)
			fullAction = activityLinePixels(tt, actionBox)
			firstParam, lastParam = activityLinePixels(tt, firstBox), activityLinePixels(tt, lastBox)
			if tc.reduced {
				if !slices.Equal(initial, fullAction) || !slices.Equal(middle, fullAction) {
					t.Fatal("reduced motion animated")
				}
				set(ActivityCardOpt{Title: base.Title})
				if tt.HasText(action) || tt.FrameRequested() {
					t.Fatal("reduced motion delayed removal")
				}
				return
			}
			if activityLineInk(initial) >= activityLineInk(middle) || activityLineInk(middle) == 0 || slices.Equal(middle, fullAction) {
				t.Fatalf("no visible rolling entry: initial %d middle %d full %d equal=%t", activityLineInk(initial), activityLineInk(middle), activityLineInk(fullAction), slices.Equal(middle, fullAction))
			}
			if activityLineInk(firstParam) == 0 || activityLineInk(lastParam) == 0 || activityLineInk(earlyFirst) == 0 || activityLineInk(earlyLast) != 0 {
				t.Fatalf("parameters did not stagger: early=(%d,%d) full=(%d,%d)", activityLineInk(earlyFirst), activityLineInk(earlyLast), activityLineInk(firstParam), activityLineInk(lastParam))
			}

			// 替换动作时，共同前缀也滚动；同键改写与跨键同文都不复用。
			for _, next := range []ActivityCardOpt{
				{Title: base.Title, Summary: action, Parts: []ActivityPart{{Text: "bb.go", Code: true}}, PreviewKey: base.PreviewKey},
				{Title: base.Title, Summary: action, Parts: []ActivityPart{{Text: "bb.go", Code: true}}, PreviewKey: "read:b"},
			} {
				set(next)
				tt.Advance(52 * time.Millisecond)
				if mid := activityLinePixels(tt, actionBox); activityLineInk(mid) == 0 || slices.Equal(mid, fullAction) {
					t.Fatal("replacement did not roll the common prefix")
				}
				tt.Advance(330 * time.Millisecond)
				base = next
			}
			base.Parts = []ActivityPart{{Text: "bb.go streaming", Code: true}}
			set(base)
			if !slices.Equal(activityLinePixels(tt, actionBox), fullAction) {
				t.Fatal("tail append replayed the action")
			}
			appended, ok := tt.Find("bb.go streaming")
			if !ok {
				t.Fatal("no appended layout")
			}
			suffix := ui.Rect{X: paramBox.X + paramBox.W + 8, Y: appended.Y, W: appended.W - paramBox.W - 8, H: appended.H}
			if ink := activityLineInk(activityLinePixels(tt, suffix)); ink != 0 {
				t.Fatalf("append skipped its entry: ink %d", ink)
			}
			tt.Advance(60 * time.Millisecond)
			middleAppend := activityLinePixels(tt, suffix)
			tt.Advance(300 * time.Millisecond)
			if activityLineInk(middleAppend) == 0 || slices.Equal(middleAppend, activityLinePixels(tt, suffix)) {
				t.Fatal("no visible rolling append")
			}
			fullAppend := activityLinePixels(tt, appended)
			blank := ActivityCardOpt{Title: base.Title}
			set(blank)
			tt.Advance(760 * time.Millisecond)
			if !slices.Equal(activityLinePixels(tt, actionBox), fullAction) {
				t.Fatal("preview moved before hold expired")
			}
			tt.Advance(100 * time.Millisecond)
			if now, ok := tt.Find("bb.go streaming"); !ok || now != appended {
				t.Fatalf("exit lost width: before %v during %v", appended, now)
			}
			if mid := activityLinePixels(tt, appended); activityLineInk(mid) == 0 || slices.Equal(mid, fullAppend) {
				t.Fatalf("no visible rolling exit: ink %d of %d", activityLineInk(mid), activityLineInk(fullAppend))
			}
			tt.Advance(300 * time.Millisecond)
			if tt.HasText(action) || tt.FrameRequested() || activityLineInk(activityLinePixels(tt, actionBox)) != 0 {
				t.Fatal("exit did not release preview")
			}

			for _, reappear := range []time.Duration{400 * time.Millisecond, 860 * time.Millisecond} {
				set(base)
				tt.Advance(350 * time.Millisecond)
				set(blank)
				tt.Advance(reappear)
				next := base
				next.Summary = "执行"
				next.PreviewKey = "run:b"
				set(next)
				tt.Advance(time.Second)
				if box, ok := tt.Find(next.Summary); !ok || activityLineInk(activityLinePixels(tt, box)) == 0 || tt.HasText(action) {
					t.Fatalf("new preview lost after %v", reappear)
				}
			}
		})
	}
}

// TestActivityLinePreviewAppend 验证同一条思考的尾部追加只让新字入场。
func TestActivityLinePreviewAppend(t *testing.T) {
	const before, after = "Review", "Review logs"
	for _, tc := range []struct {
		name    string
		arrival time.Duration
	}{
		{"during first entry", 55 * time.Millisecond},
		{"after first entry", 400 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 用真实字体和离屏绘制测量同一行的前缀与追加字素。
			old := ActivityCardOpt{Title: "Thinking", Summary: before, PreviewKey: "reasoning"}
			next := old
			next.Summary = after
			state := ui.NewSignalFunc(old, nil)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Background(s.RGB(255, 255, 255))).Children(func() {
					ActivityLine(ActivityLineOpt{Summary: state.Get})
				})
			}, 480, 60)
			defer tt.Close()
			prefix, ok := tt.Find(before)
			if !ok {
				t.Fatal("missing preview layout")
			}
			suffix := ui.Rect{X: prefix.X + prefix.W + 3, Y: prefix.Y, W: 24, H: prefix.H}
			tt.Advance(tc.arrival)
			prefixBefore := activityLinePixels(tt, prefix)
			state.Set(next)
			tt.Frame()
			if tc.arrival >= rollLetterTime && !slices.Equal(activityLinePixels(tt, prefix), prefixBefore) {
				t.Fatal("tail arrival replayed the settled prefix")
			}
			if activityLineInk(activityLinePixels(tt, suffix)) != 0 {
				t.Fatal("tail arrival skipped its entry")
			}
			// 2. 前批还在滚时先完成前缀，再逐帧读取后缀的墨迹与位置。
			if tc.arrival < rollLetterTime {
				tt.Advance(60 * time.Millisecond)
				if activityLineInk(activityLinePixels(tt, suffix)) != 0 {
					t.Fatal("tail entered before previous batch finished")
				}
				tt.Advance(160 * time.Millisecond)
			}
			stablePrefix := activityLinePixels(tt, prefix)
			var middle []byte
			for i := 0; i < 8; i++ {
				tt.Advance(20 * time.Millisecond)
				if !slices.Equal(activityLinePixels(tt, prefix), stablePrefix) {
					t.Fatal("tail entry moved the prefix")
				}
				pixels := activityLinePixels(tt, suffix)
				if activityLineInk(pixels) != 0 {
					middle = pixels
					break
				}
			}
			tt.Advance(400 * time.Millisecond)
			settled := activityLinePixels(tt, suffix)
			if activityLineInk(middle) == 0 || slices.Equal(middle, settled) || activityLineInk(settled) == 0 {
				t.Fatal("tail did not enter gradually")
			}
			inkPose := func(pixels []byte) (darkest byte, firstInkY int) {
				darkest, firstInkY = 255, -1
				for i, red := range pixels {
					darkest = min(darkest, red)
					if red < 248 && firstInkY < 0 {
						firstInkY = i / int(suffix.W)
					}
				}
				return
			}
			middleRed, middleY := inkPose(middle)
			settledRed, settledY := inkPose(settled)
			t.Logf("suffix blank → first ink y=%d, darkest red=%d → settled y=%d, darkest red=%d", middleY, middleRed, settledY, settledRed)
			if middleY <= settledY || middleRed <= settledRed {
				t.Fatal("tail did not move up and fade in")
			}
		})
	}
}

// TestActivityLineTitleRoll 验证更新计数时只有变化的字素滚动，扫光不重置。
func TestActivityLineTitleRoll(t *testing.T) {
	for _, tc := range []struct {
		name, before, after string
		shimmer, replace    bool
	}{
		{"unkeyed", "", "", false, false}, {"unkeyed shimmer", "", "", true, false}, {"same categories", "tools", "tools", false, false}, {"new categories", "tools", "tools+thinking", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const old, next = "执行 1 次工具", "执行 2 次工具"
			value := ui.NewSignalFunc(ActivityCardOpt{Title: old, Shimmer: tc.shimmer, SummaryKey: tc.before}, nil)
			var prefix, number float32
			tt := ui.NewTester(func() {
				theme := OneLight()
				ApplyTheme(theme)
				attrs := s.Of(s.Font(theme.Typography.Font), s.FontSize(theme.Typography.BodySize))
				prefix = ui.ShapeText("执行 ", attrs, 0).Width
				number = ui.ShapeText("1", attrs, 0).Width
				ui.Column().Style(s.Background(s.RGB(255, 255, 255))).Children(func() {
					ActivityLine(ActivityLineOpt{Summary: value.Get, Open: ui.NewSignal(false)})
				})
			}, 360, 60)
			defer tt.Close()
			tt.Advance(350 * time.Millisecond)
			r, ok := tt.Find(old)
			if !ok {
				t.Fatal("no title")
			}
			first := ui.Rect{X: r.X, Y: r.Y, W: prefix - 1, H: r.H}
			num := ui.Rect{X: r.X + prefix, Y: r.Y, W: number, H: r.H}
			beforeFirst, beforeNum := activityLinePixels(tt, first), activityLinePixels(tt, num)
			value.Set(ActivityCardOpt{Title: next, Shimmer: tc.shimmer, SummaryKey: tc.after})
			tt.Frame()
			tt.Advance(55 * time.Millisecond)
			middleFirst, middleNum := activityLinePixels(tt, first), activityLinePixels(tt, num)
			tt.Advance(350 * time.Millisecond)
			afterNum := activityLinePixels(tt, num)
			retained := activityLineInk(middleFirst) == activityLineInk(beforeFirst) && (tc.shimmer || slices.Equal(beforeFirst, middleFirst))
			if activityLineInk(beforeFirst) == 0 || retained == tc.replace {
				t.Fatalf("prefix retained=%t, want %t", retained, !tc.replace)
			}
			if activityLineInk(middleNum) == 0 || slices.Equal(middleNum, beforeNum) || slices.Equal(middleNum, afterNum) {
				t.Fatal("count did not roll")
			}
		})
	}
}

func activityLinePixels(tt *ui.Tester, r ui.Rect) []byte {
	im := tt.Image()
	var pixels []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			pixels = append(pixels, im.RGBAAt(x, y).R)
		}
	}
	return pixels
}

func activityLineInk(pixels []byte) int {
	n := 0
	for _, p := range pixels {
		if p < 248 {
			n++
		}
	}
	return n
}

// TestActivityLinePreviewGeometry 验证旧预览在变窄及滚动时仍随行退场。
func TestActivityLinePreviewGeometry(t *testing.T) {
	for _, tc := range []struct {
		name         string
		scroll, exit bool
	}{
		{"long to short", false, false}, {"interrupted exit", false, true}, {"scroll while exiting", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := strings.Repeat("m", 32)
			opt := ui.NewSignalFunc(ActivityCardOpt{Title: "工具", Summary: "读取", PreviewKey: "read", Parts: []ActivityPart{{Text: path, Code: true}}}, nil)
			var view ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				view = ui.ScrollView().Style(s.Height(s.Fill), s.Width(s.Fill), s.Background(s.RGB(255, 255, 255))).Children(func() {
					ui.Box().Style(s.Height(52), s.NoShrink(true))
					ActivityLine(ActivityLineOpt{Summary: opt.Get, Open: ui.NewSignal(false)})
					ui.Box().Style(s.Height(160), s.NoShrink(true))
				})
			}, 390, 120)
			defer tt.Close()
			tt.Advance(350 * time.Millisecond)
			r, ok := tt.Find(path)
			if !ok || r.W < 140 {
				t.Fatal("missing long preview", r, ok)
			}
			r.X += r.W * .67
			r.W *= .32
			ink := func() int { return activityLineInk(activityLinePixels(tt, r)) }
			if n := ink(); n < 30 {
				t.Fatal("no old parameter ink", n)
			}
			if tc.exit {
				opt.Set(ActivityCardOpt{Title: "工具"})
				tt.Frame()
				tt.Advance(830 * time.Millisecond)
			}
			if tc.scroll {
				view.ScrollTo(0, 28)
				r.Y -= 28
			} else {
				opt.Set(ActivityCardOpt{Title: "工具", Summary: "思考中", PreviewKey: "think"})
			}
			tt.Frame()
			if n := ink(); n < 30 {
				t.Fatalf("old parameter ink clipped in first frame: %d", n)
			}
			tt.Advance(45 * time.Millisecond)
			if n := ink(); n < 10 {
				t.Fatalf("old parameter ink clipped during roll: %d", n)
			}
			tt.Advance(350 * time.Millisecond)
			if n := ink(); n != 0 {
				t.Fatalf("old parameter ink left after roll: %d", n)
			}
		})
	}
}

// TestActivityLinePreviewEllipsis 比较末帧与静止帧末尾 15pt 的实际像素。
func TestActivityLinePreviewEllipsis(t *testing.T) {
	for _, n := range []int{72, 6000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			path := strings.Repeat("M", n)
			opt := ui.NewSignalFunc(ActivityCardOpt{Title: "工具", Summary: "读取", Parts: []ActivityPart{{Text: path, Code: true}}}, nil)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Background(s.RGB(255, 255, 255))).Children(func() { ActivityLine(ActivityLineOpt{Summary: opt.Get, Open: ui.NewSignal(false)}) })
			}, 320, 80)
			defer tt.Close()
			r, ok := tt.Find(path)
			if !ok || r.W < 15 {
				t.Fatal("missing capped preview", r, ok)
			}
			last := ui.Rect{X: min(r.X+r.W, 320) - 15, Y: r.Y, W: 15, H: r.H}
			tt.Advance(275 * time.Millisecond)
			animated := activityLinePixels(tt, last)
			if !tt.FrameRequested() {
				t.Fatal("expected to sample before the last letter settles")
			}
			tt.Advance(100 * time.Millisecond)
			static := activityLinePixels(tt, last)
			diff := 0
			for i, a := range animated {
				if abs(int(a)-int(static[i])) > 35 {
					diff++
				}
			}
			if activityLineInk(static) < 3 || diff > 8 {
				t.Fatalf("last 15pt jump on settle: %d→%d ink pixels, %d changed", activityLineInk(animated), activityLineInk(static), diff)
			}
			opt.Set(ActivityCardOpt{Title: "工具"})
			tt.Frame()
			tt.Advance(900 * time.Millisecond)
			if n := activityLineInk(activityLinePixels(tt, last)); n < 3 {
				t.Fatalf("last visible letter no longer participates in stagger: %d", n)
			}
			tt.Advance(245 * time.Millisecond)
			if tt.FrameRequested() || tt.HasExactText(path) {
				t.Fatal("invisible suffix prolonged exit")
			}
		})
	}
}

// TestActivityLineCollapsedPreview 验证收起与展开正文共用一个高度过渡。
func TestActivityLineCollapsedPreview(t *testing.T) {
	for _, tc := range []struct {
		preview float32
		reduced bool
	}{{64, false}, {160, false}, {64, true}} {
		t.Run(fmt.Sprintf("preview=%g/reduced=%t", tc.preview, tc.reduced), func(t *testing.T) {
			theme := OneLight()
			theme.Motion.Reduced = tc.reduced
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Gap(theme.Space(3))).Children(func() {
					ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: "Process group", Group: true} }, Open: open, Details: func() { ui.Box().Label("Expanded body").Style(s.Height(64)) }, Collapsed: func() { ui.Box().Label("Collapsed preview").Style(s.Height(tc.preview)) }})
					ui.Box().Label("Next message").Style(s.Height(20))
				})
			}, 320, 300)
			defer tt.Close()
			headerEnd := theme.processRowHeight + 12
			height := func() float32 { r, _ := tt.Find("Next message"); return r.Y - headerEnd }
			if got := height(); got != tc.preview || !tt.HasText("Collapsed preview") || tt.HasText("Expanded body") {
				t.Fatalf("initial height=%g, texts=%v", got, tt.Texts())
			}
			const expanded = 80
			for _, phase := range []struct {
				opening  bool
				from, to float32
				gone     string
			}{
				{true, tc.preview, expanded, "Collapsed preview"}, {false, expanded, tc.preview, "Expanded body"},
			} {
				open.Set(phase.opening)
				previous, seenMiddle := phase.from, false
				for frame := range 18 {
					tt.Frame()
					got := height()
					if tc.reduced {
						if got != phase.to {
							t.Fatalf("reduced motion height=%g; want %g", got, phase.to)
						}
						break
					}
					direction := (phase.to - phase.from) / float32(math.Abs(float64(phase.to-phase.from)))
					if direction*(got-previous) < -.01 || direction*(phase.to-got) < -.01 || math.Abs(float64(got-previous)) > .4*math.Abs(float64(phase.to-phase.from)) {
						t.Fatalf("opening=%t frame=%d: height=%g after %g, range %g to %g", phase.opening, frame, got, previous, phase.from, phase.to)
					}
					seenMiddle = seenMiddle || got != phase.from && got != phase.to
					previous = got
				}
				if got := height(); got != phase.to || !tc.reduced && !seenMiddle || tt.HasText(phase.gone) {
					t.Fatalf("opening=%t: settled height=%g middle=%t texts=%v", phase.opening, got, seenMiddle, tt.Texts())
				}
			}
		})
	}
}

// TestActivityLineLiveCollapsedPreview 验证折叠组收到图片时先长高淡入，再平滑切换正文。
func TestActivityLineLiveCollapsedPreview(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			theme := OneLight()
			theme.Motion.Reduced = reduced
			open, hasImage := ui.NewSignal(false), ui.NewSignal(false)
			ink := s.Hex("#105070")
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Gap(theme.Space(3)), s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityLine(ActivityLineOpt{
						Summary:   func() ActivityCardOpt { return ActivityCardOpt{Title: "Process group", Group: true} },
						Open:      open,
						Details:   func() { ui.Box().Style(s.Height(108)) },
						Collapsed: func() { ui.Show(hasImage.Get, func() { ui.Box().Style(s.Height(64), s.Background(ink)) }) },
					})
					ui.Box().Label("Next").Style(s.Height(20))
				})
			}, 320, 300)
			defer tt.Close()
			height := func() float32 { r, _ := tt.Find("Next"); return r.Y - theme.processRowHeight - 12 }
			if h := height(); h != 0 {
				t.Fatalf("without images: height=%g", h)
			}
			for _, phase := range []struct {
				name     string
				from, to float32
				change   func()
			}{
				{"image arrival", 0, 64, func() { hasImage.Set(true) }},
				{"expand", 64, 124, func() { open.Set(true) }},
				{"collapse", 124, 64, func() { open.Set(false) }},
				{"image removal", 64, 0, func() { hasImage.Set(false) }},
			} {
				phase.change()
				previous, middle, faint := phase.from, false, false
				for frame := range 18 {
					tt.Frame()
					h := height()
					if h < min(phase.from, phase.to)-.01 || h > max(phase.from, phase.to)+.01 || (h-previous)*(phase.to-phase.from) < -.1 {
						t.Fatalf("%s frame %d: height=%g after %g", phase.name, frame, h, previous)
					}
					if h > min(phase.from, phase.to) && h < max(phase.from, phase.to) {
						middle = true
					}
					if phase.name == "image arrival" && h > 2 && h < 60 {
						pixel := tt.Image().RGBAAt(8, int(theme.processRowHeight)+1)
						faint = faint || pixel.R > ink.R && pixel.R < theme.Colors.Canvas.R
					}
					previous = h
				}
				if previous != phase.to || middle == reduced || phase.name == "image arrival" && !reduced && !faint {
					t.Fatalf("%s: height=%g intermediate=%v fade=%v", phase.name, previous, middle, faint)
				}
			}
		})
	}
}

// TestActivityLineOpenDuringPreviewArrival 验证展开时取图片当前可见高度，而非图片的最终高度。
func TestActivityLineOpenDuringPreviewArrival(t *testing.T) {
	for _, tc := range []struct {
		image, details float32
		frames         int
	}{{64, 28, 6}, {160, 64, 3}} {
		t.Run(fmt.Sprint(tc.image), func(t *testing.T) {
			open, image := ui.NewSignal(false), ui.NewSignal(false)
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: "Process group", Group: true} }, Open: open,
					Collapsed: func() { ui.Show(image.Get, func() { ui.Box().Style(s.Height(tc.image)) }) },
					Details:   func() { ui.Box().Style(s.Height(tc.details)) }})
				ui.Box().Label("Next").Style(s.Height(16))
			}, 320, 280)
			defer tt.Close()
			y := func() float32 { r, _ := tt.Find("Next"); return r.Y }
			base := y()
			image.Set(true)
			for range tc.frames {
				tt.Frame()
			}
			start, goal := y()-base, tc.details+16
			if start <= 0 || start >= tc.image {
				t.Fatalf("not in preview entry: %g", start)
			}
			if err := tt.Click("Process group"); err != nil {
				t.Fatal(err)
			}
			previous := start
			for i := range 16 {
				h := y() - base
				if h < min(start, goal)-.02 || h > max(start, goal)+.02 || (h-previous)*(goal-start) < -.05 {
					t.Fatalf("frame %d: %g after %g, want monotonic %g→%g", i, h, previous, start, goal)
				}
				previous = h
				tt.Frame()
			}
			if got := y() - base; got != goal {
				t.Fatalf("height=%g, want %g", got, goal)
			}
		})
	}
}

// TestTurnTailDropsWaitingInk 在首段内容推后尾栏时，等待像素不能跟着下移。
func TestTurnTailDropsWaitingInk(t *testing.T) {
	for _, state := range []TurnTailStatus{TurnTailWaiting, TurnTailSlow} {
		t.Run(string(state), func(t *testing.T) {
			status := ui.NewSignal(state)
			var tail ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Gap(0), s.Background(s.RGB(255, 255, 255))).Children(func() {
					ui.Show(func() bool { return status.Get() == TurnTailIdle }, func() { ui.Text("Real content").Style(s.Height(52)) })
					tail = TurnTail(TurnTailOpt{Status: status.Get, SlowLabel: "Still waiting"})
				})
			}, 320, 160)
			defer tt.Close()
			tt.Advance(750 * time.Millisecond)
			if activityLineInk(activityLinePixels(tt, tail.Bounds())) == 0 {
				t.Fatal("no waiting mark")
			}
			status.Set(TurnTailIdle)
			for frame := range 5 {
				tt.Frame()
				if r := tail.Bounds(); r.Y < 52 || activityLineInk(activityLinePixels(tt, r)) != 0 {
					t.Fatalf("frame %d: residual paint at %v", frame, r)
				}
			}
		})
	}
}

// TestActivityLineReverseDuringPreviewArrival 验证中途收起直接回到完整图片高度。
func TestActivityLineReverseDuringPreviewArrival(t *testing.T) {
	for _, imageHeight := range []int{64, 160} {
		t.Run(fmt.Sprint(imageHeight), func(t *testing.T) {
			open, show := ui.NewSignal(false), ui.NewSignal(false)
			bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, imageHeight)))
			theme := OneLight()
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ActivityLine(ActivityLineOpt{
					Summary: func() ActivityCardOpt { return ActivityCardOpt{Title: "Process group", Group: true} }, Open: open,
					Collapsed: func() {
						ui.Show(show.Get, func() {
							strip := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
							strip.Children(func() { MessageImage(ImageResource{Source: bitmap, Alt: "Tool image"}, strip) })
						})
					},
					Details: func() {
						for _, title := range []string{"Read file", "List files"} {
							ActivityCard(ui.NewSignal(false), ActivityCardOpt{Title: title}, nil, nil)
						}
					},
				})
				ui.Box().Label("Next").Style(s.Height(16))
			}, 390, 300)
			defer tt.Close()
			height := func() float32 { r, _ := tt.Find("Next"); return r.Y - theme.processRowHeight }
			show.Set(true)
			for range 3 {
				tt.Frame()
			}
			if h := height(); h <= 0 || h >= float32(imageHeight) {
				t.Fatalf("not in image entry: %g", h)
			}
			if err := tt.Click("Process group"); err != nil {
				t.Fatal(err)
			}
			for range 4 {
				tt.Frame()
			}
			start, target := height(), float32(imageHeight)
			if start <= 0 || start >= target {
				t.Fatalf("not in opening transition: %g", start)
			}
			if err := tt.Click("Process group"); err != nil {
				t.Fatal(err)
			}
			previous := start
			for frame := range 16 {
				if h := height(); h < previous-.02 || h > target+.02 {
					t.Fatalf("closing frame %d: %g after %g, want monotonic %g→%g", frame, h, previous, start, target)
				} else {
					previous = h
				}
				tt.Frame()
			}
			if got := height(); got != target {
				t.Fatalf("height %g want %g", got, target)
			}
		})
	}
}

// TestActivityLineShorterTitleRoll 验证较短标题不会截掉旧后缀，结束后释放宽度。
func TestActivityLineShorterTitleRoll(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			const long, short = "执行 1 次工具，思考 1 次", "执行 1 次工具"
			state := ui.NewSignalFunc(ActivityCardOpt{Title: long, SummaryKey: "tool+think", Summary: "读取"}, nil)
			tt := ui.NewTester(func() {
				theme := OneLight()
				theme.Motion.Reduced = reduced
				ApplyTheme(theme)
				ui.Column().Style(s.Background(s.RGB(255, 255, 255))).Children(func() { ActivityLine(ActivityLineOpt{Summary: state.Get}) })
			}, 390, 80)
			defer tt.Close()
			tt.Advance(time.Second)
			afterTitle := func() float32 { r, _ := tt.Find("读取"); return r.X }
			before := afterTitle()
			full, _ := tt.Find(long)
			suffix := ui.Rect{X: full.X + full.W*.65, Y: full.Y, W: full.W * .35, H: full.H}
			ink := func() int { return activityLineInk(activityLinePixels(tt, suffix)) }
			if ink() == 0 {
				t.Fatal("missing original title suffix")
			}
			state.Set(ActivityCardOpt{Title: short, SummaryKey: "tool", Summary: "读取"})
			tt.Frame()
			if !reduced && (ink() == 0 || afterTitle() != before) {
				t.Fatalf("old suffix clipped or preview moved: ink=%d preview=%g→%g", ink(), before, afterTitle())
			}
			if reduced && afterTitle() >= before {
				t.Fatal("reduced motion held the title width")
			}
			tt.Advance(400 * time.Millisecond)
			settled := afterTitle()
			r, _ := tt.Find(short)
			if settled >= before || settled != r.X+r.W+8 {
				t.Fatalf("not settled at natural width: before=%g after=%g title=%v", before, settled, r)
			}
		})
	}
}

// TestActivityLineCountRoll 验证图标和计数一起进退场，同类更新只滚动数字。
func TestActivityLineCountRoll(t *testing.T) {
	tools, brain, messages := IconWrench, IconBrain, IconMessageSquare
	one := []ActivityCount{{tools, 1}}
	three := []ActivityCount{{tools, 1}, {brain, 2}, {messages, 3}}
	for _, tc := range []struct {
		name          string
		before, after []ActivityCount
		width         float32
		rollIcon      bool
		queuedCount   int
	}{
		{"add categories on narrow row", one, three, 196, true, 0},
		{"remove categories on narrow row", three, one, 196, true, 0},
		{"update while categories roll", one, three, 196, true, 8},
		{"update only a digit", three, []ActivityCount{{tools, 8}, {brain, 2}, {messages, 3}}, 290, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const label, summary, params = "Process counts", "Read", "example.go"
			opt := ui.NewSignalFunc(ActivityCardOpt{Title: label, Icon: IconListTree, CountsOngoing: true, Counts: tc.before, Group: true, Summary: summary, Parts: []ActivityPart{{Text: params, Code: true}}}, nil)
			var iconInset, iconSize float32
			tt := ui.NewTester(func() {
				theme := OneLight()
				ApplyTheme(theme)
				iconInset, iconSize = theme.RowIcons().Slot+theme.Space(2), theme.RowIcons().Leading
				ui.Column().Style(s.Background(s.RGB(255, 255, 255))).Children(func() {
					ActivityLine(ActivityLineOpt{Summary: opt.Get, Open: ui.NewSignal(false), Details: func() { ui.Text("Expanded details") }})
				})
			}, tc.width, 80)
			defer tt.Close()
			tt.Advance(time.Second)
			button, ok := tt.AccessByRole(ui.RoleButton, label+" "+summary+" "+params)
			if !ok || button.Expanded {
				t.Fatalf("missing collapsed button with full name: %+v", button)
			}
			icon := ui.Rect{X: button.Bounds.X + iconInset, Y: button.Bounds.Y, W: iconSize, H: button.Bounds.H}
			digits := icon
			digits.X += iconSize + 4
			digits.W = 18
			beforeIcon, beforeDigits := activityLinePixels(tt, icon), activityLinePixels(tt, digits)
			beforePreview, _ := tt.Find(summary)
			if activityLineInk(beforeIcon) == 0 || activityLineInk(beforeDigits) == 0 {
				t.Fatal("missing icon or ×number before update")
			}
			value := opt.Peek()
			value.Counts = tc.after
			opt.Set(value)
			tt.Frame()
			tt.Advance(35 * time.Millisecond)
			middleIcon, middleDigits := activityLinePixels(tt, icon), activityLinePixels(tt, digits)
			middlePreview, _ := tt.Find(summary)
			if tc.queuedCount != 0 {
				value.Counts = slices.Clone(tc.after)
				value.Counts[0].Count = tc.queuedCount
				opt.Set(value)
				tt.Frame()
			}
			tt.Advance(500 * time.Millisecond)
			if tc.queuedCount != 0 && !tt.HasText(fmt.Sprintf("×%d", tc.queuedCount)) {
				t.Fatalf("latest update lost during category roll: %v", tt.Texts())
			}
			afterIcon, afterDigits := activityLinePixels(tt, icon), activityLinePixels(tt, digits)
			afterPreview, _ := tt.Find(summary)
			if slices.Equal(beforeIcon, middleIcon) == tc.rollIcon || !slices.Equal(beforeIcon, afterIcon) || activityLineInk(middleIcon) == 0 {
				t.Fatalf("icon frames: before %d mid %d after %d, want rolling=%v", activityLineInk(beforeIcon), activityLineInk(middleIcon), activityLineInk(afterIcon), tc.rollIcon)
			}
			if slices.Equal(beforeDigits, middleDigits) || slices.Equal(middleDigits, afterDigits) || activityLineInk(middleDigits) == 0 {
				t.Fatal("counter did not roll")
			}
			if middlePreview.X < max(beforePreview.X, afterPreview.X)-1 || afterPreview.W <= 0 || afterPreview.X+afterPreview.W > tc.width {
				t.Fatalf("preview clipped or took old counter space: before=%v mid=%v after=%v", beforePreview, middlePreview, afterPreview)
			}
			if err := tt.Click(label + " " + summary + " " + params); err != nil {
				t.Fatal(err)
			}
			tt.Advance(350 * time.Millisecond)
			if !tt.HasText("Expanded details") {
				t.Fatal("count heading did not expand")
			}
		})
	}
}

// TestActivityLineCountWidth 检查宽窄切换是否保留同一个展开按钮和最新次数。
func TestActivityLineCountWidth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
		body  float32
	}{
		{"desktop", false, 0},
		{"touch large text", true, 22},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const oldTitle = "12 tool calls, 3 reasoning steps, 2 messages"
			const newTitle = "18 tool calls, 3 reasoning steps, 2 messages"
			const action = "Read"
			counts := ui.NewSignal(12)
			ongoing := ui.NewSignal(true)
			accessName := func() string {
				if counts.Peek() == 12 {
					return oldTitle + " " + action
				}
				return newTitle + " " + action
			}
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch, BodySize: tc.body})
			width := ui.NewSignal(float32(559))
			open := ui.NewSignal(false)
			mounts := 0
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Align(s.Start), s.Background(theme.Colors.Canvas)).Children(func() {
					ui.Column().Style(s.Width(width.Get)).Children(func() {
						ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
							count := counts.Get()
							title := oldTitle
							if count != 12 {
								title = newTitle
							}
							return ActivityCardOpt{Title: title, Icon: IconListTree, Group: true, CountsOngoing: ongoing.Get(), Counts: []ActivityCount{{IconWrench, count}, {IconBrain, 3}, {IconBot, 2}}, Summary: action}
						}, Open: open, Details: func() { mounts++; ui.Text("Activity details") }})
					})
				})
			}, 900, 120)
			defer tt.Close()
			if err := tt.Click(accessName()); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			button, ok := tt.AccessByRole(ui.RoleButton, accessName())
			if !ok || !button.Expanded {
				t.Fatalf("missing expanded group: %+v", button)
			}
			for _, size := range []float32{240, 390, 559, 560, 720, 559} {
				width.Set(size)
				tt.Frame()
				if got := tt.HasText("×12"); got != (size < 560) {
					t.Errorf("row width %.0f: compact=%v, texts=%v", size, got, tt.Texts())
				}
				node, ok := tt.AccessByRole(ui.RoleButton, accessName())
				if !ok || !node.Expanded || !tt.HasText("Activity details") || mounts != 1 {
					t.Fatalf("row width %.0f: lost expanded group (mounts=%d): %+v", size, mounts, node)
				}
			}
			// 2. 宽屏也只滚动变动的数位。
			width.Set(560)
			tt.Frame()
			tt.Frame()
			headingBox := func() (ui.Rect, float32) {
				t.Helper()
				button, ok := tt.AccessByRole(ui.RoleButton, accessName())
				preview, found := tt.Find(action)
				if !ok || !found || preview.W <= 0 || !button.Bounds.Contains(preview.Center()) {
					t.Fatalf("action missing: %v", tt.Texts())
				}
				box := button.Bounds
				box.X += theme.RowIcons().Slot + theme.Space(2)
				box.W = preview.X - box.X
				return box, preview.X
			}
			sample := func() []byte { box, _ := headingBox(); return activityLinePixels(tt, box) }
			before, x := headingBox()
			pixelsBefore := activityLinePixels(tt, before)
			counts.Set(18)
			tt.Frame()
			tt.Advance(35 * time.Millisecond)
			pixelsMid := sample()
			tt.Advance(time.Second)
			pixelsEnd := sample()
			_, afterX := headingBox()
			if x != afterX || slices.Equal(pixelsBefore, pixelsMid) || slices.Equal(pixelsMid, pixelsEnd) || activityLineInk(pixelsMid) == 0 {
				t.Fatalf("wide numbers did not roll in equal-width slots: action x=%g → %g", x, afterX)
			}
			// 3. 宽行收尾不翻；改窄的历史行仍显示文字。
			ongoing.Set(false)
			tt.Frame()
			tt.Advance(90 * time.Millisecond)
			if !slices.Equal(pixelsEnd, sample()) {
				t.Fatal("wide finish animated")
			}
			width.Set(559)
			tt.Frame()
			tt.Frame()
			if tt.HasText("×18") {
				t.Fatal("narrow history regained icons")
			}
			ongoing.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			pixelsEnd = sample()
			// 4. 同一已展开标题翻转后不重建详情，也不改变下方位置。
			detail, _ := tt.Find("Activity details")
			ongoing.Set(false)
			tt.Frame()
			tt.Advance(40 * time.Millisecond)
			mid := sample()
			if slices.Equal(pixelsEnd, mid) || activityLineInk(mid) == 0 || !tt.HasText("×18") {
				t.Fatalf("missing outgoing flip frame: same=%v ink=%d icons=%v", slices.Equal(pixelsEnd, mid), activityLineInk(mid), tt.HasText("×18"))
			}
			tt.Advance(110 * time.Millisecond)
			if tt.HasText("×18") || !tt.HasExactText(newTitle) {
				t.Fatal("missing incoming text face")
			}
			tt.Advance(time.Second)
			if next, ok := tt.Find("Activity details"); !ok || next != detail || mounts != 1 {
				t.Fatalf("flip changed expanded details: %v → %v (mounts=%d)", detail, next, mounts)
			}
			for _, size := range []float32{240, 390, 720} {
				width.Set(size)
				tt.Frame()
				if tt.HasText("×18") || !tt.HasExactText(newTitle) {
					t.Fatalf("historical title changed format on resize to %g", size)
				}
			}
		})
	}
}

// TestActivityLineCountInitialWidth 检查测过宽度的消息列首次绘制就使用正确版式。
func TestActivityLineCountInitialWidth(t *testing.T) {
	for _, width := range []float32{559, 560} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme := OneLight()
				ApplyTheme(theme)
				ui.Column().Style(s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityLine(ActivityLineOpt{InitialWidth: width, Summary: func() ActivityCardOpt {
						return ActivityCardOpt{Title: "12 tool calls, 3 reasoning steps, 2 messages", Icon: IconListTree, Group: true, CountsOngoing: true,
							Counts: []ActivityCount{{IconWrench, 12}, {IconBrain, 3}, {IconBot, 2}}}
					}})
				})
			}, width, 70)
			defer tt.Close()
			first := tt.Image()
			tt.Frame()
			if next := tt.Image(); !slices.Equal(first.Pix, next.Pix) {
				t.Fatal("new row changed count format after its first painted frame")
			}
		})
	}
}

// TestActivityLineCountShimmer 固定次数与预览，检查两档扫光自行移动，结束后不再请求帧。
func TestActivityLineCountShimmer(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width float32
		touch bool
	}{{"icons", 390, true}, {"text", 560, false}} {
		t.Run(tc.name, func(t *testing.T) {
			const title = "12 tool calls, 3 reasoning steps, 2 messages"
			const action = "Read"
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			running := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Background(theme.Colors.Canvas)).Children(func() {
					ActivityLine(ActivityLineOpt{Open: ui.NewSignal(false), Details: func() { ui.Text("Details") }, Summary: func() ActivityCardOpt {
						return ActivityCardOpt{Title: title, Icon: IconListTree, Group: true, CountsOngoing: tc.name == "icons", Shimmer: running.Get(),
							Counts: []ActivityCount{{IconWrench, 12}, {IconBrain, 3}, {IconBot, 2}}, Summary: action}
					}})
				})
			}, tc.width, 75)
			defer tt.Close()
			tt.Advance(time.Second)
			button, ok := tt.AccessByRole(ui.RoleButton, title+" "+action)
			if !ok {
				t.Fatal("missing accessible disclosure name")
			}
			names := 0
			for _, node := range tt.AccessAll() {
				if strings.Contains(node.Name, title) {
					names++
				}
				if strings.Contains(node.Name, "×12") || strings.Contains(node.Name, "\uFFFC") {
					t.Errorf("compact marks in access tree: %q", node.Name)
				}
			}
			if names != 1 {
				t.Errorf("count title is read %d times", names)
			}
			box := button.Bounds
			box.X += theme.RowIcons().Slot + theme.Space(2)
			box.W -= theme.RowIcons().Slot + theme.Space(2)
			baseline := activityLinePixels(tt, box)
			running.Set(true)
			tt.Advance(450 * time.Millisecond)
			first := activityLinePixels(tt, box)
			tt.Advance(600 * time.Millisecond)
			second := activityLinePixels(tt, box)
			if slices.Equal(baseline, first) || slices.Equal(first, second) || !tt.FrameRequested() {
				t.Errorf("stationary counts did not shimmer: baseline==first %v, first==second %v, frame requested %v", slices.Equal(baseline, first), slices.Equal(first, second), tt.FrameRequested())
			}
			running.Set(false)
			tt.Advance(350 * time.Millisecond)
			if !slices.Equal(baseline, activityLinePixels(tt, box)) || tt.FrameRequested() {
				t.Error("stopping activity left a highlight or ongoing frame requests")
			}
		})
	}
}

// TestActivityLineCountPlaces 验证同一类别内只有同一数位上的相同数字能原样保留。
func TestActivityLineCountPlaces(t *testing.T) {
	for _, tc := range []struct {
		name, before, after string
		oldIcon, newIcon    int
		want                []int
	}{
		{"carry", "\uFFFC×89\uFFFC\uFFFC×9", "\uFFFC×90\uFFFC\uFFFC×9", 5, 5, []int{0, 1, -1, -1, 4, 5, 6, 7}},
		{"grow", "\uFFFC×9\uFFFC\uFFFC×9", "\uFFFC×19\uFFFC\uFFFC×9", 4, 5, []int{0, 1, -1, 2, 3, 4, 5, 6}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := activityHeading{icons: []rollInlineIcon{{image: IconWrench}, {index: tc.oldIcon, image: IconBrain}}}
			new := activityHeading{icons: []rollInlineIcon{{image: IconWrench}, {index: tc.newIcon, image: IconBrain}}}
			if got := matchActivityHeading(old, new, textGraphemes(tc.before), textGraphemes(tc.after)); !slices.Equal(got, tc.want) {
				t.Fatalf("%q → %q: preserved %v, want %v", tc.before, tc.after, got, tc.want)
			}
		})
	}
}

// TestActivityIconGeometry 检查聚合图标的视框、居中与间距。
func TestActivityIconGeometry(t *testing.T) {
	const label = "Aggregate tools"
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M0 0H24V24H0Z"/></svg>`))
	for _, tc := range []struct {
		name   string
		touch  bool
		body   float32
		cached bool
	}{{"desktop", false, 0, false}, {"touch", true, 0, false}, {"desktop 10pt", false, 10, false}, {"touch 10pt", true, 10, false}, {"touch in offscreen cache", true, 10, true}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch, BodySize: tc.body})
			var numberWidth float32
			count := ui.NewSignal(1)
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				font := s.Of(s.Font(theme.Typography.Font), s.FontSize(theme.Typography.BodySize), s.FontWeight(400))
				var digitWidth float32
				for digit := range 10 {
					digitWidth = max(digitWidth, ui.ShapeText(fmt.Sprint(digit), font, 0).Width)
				}
				numberWidth = ui.ShapeText("×", font, 0).Width + digitWidth
				root := ui.Column().Style(s.Background(theme.Colors.Canvas))
				if tc.cached {
					root.Style(s.Padding(32, 16))
				}
				root.Children(func() {
					layer := ui.Column()
					if tc.cached {
						layer.Cache()
					}
					layer.Children(func() {
						ActivityLine(ActivityLineOpt{Summary: func() ActivityCardOpt {
							return ActivityCardOpt{Title: label, Icon: glyph, CountsOngoing: true, Counts: []ActivityCount{{glyph, count.Get()}, {glyph, 4}}, Group: true}
						}, Open: ui.NewSignal(false), Details: func() { ui.Text("Details") }})
					})
				})
			}, 320, 100)
			defer tt.Close()
			tt.SetScale(4)
			if tc.cached && tt.Stats().Layers == 0 {
				t.Fatal("missing offscreen layer")
			}
			bounds, _ := tt.Find(label)
			// 1. 拾取完整实色图形，不把数字的抗锯齿像素算进视框。
			spanAt := func(x float32) (left, top, right, bottom int) {
				image := tt.Image()
				px, py := int(x*4), int(bounds.Center().Y*4)
				fg := image.RGBAAt(px, py)
				if fg == image.RGBAAt(318*4, py) {
					t.Fatalf("missing icon ink near %g", x)
				}
				left, top, right, bottom = px, py, px+1, py+1
				for left > 0 && image.RGBAAt(left-1, py) == fg {
					left--
				}
				for image.RGBAAt(right, py) == fg {
					right++
				}
				for top > 0 && image.RGBAAt(px, top-1) == fg {
					top--
				}
				for image.RGBAAt(px, bottom) == fg {
					bottom++
				}
				return
			}
			left, top, right, bottom := spanAt(bounds.X + 8)
			if right-left != 16*4 || bottom-top != 16*4 || top+bottom != int(bounds.Center().Y*8) {
				t.Fatalf("leading icon: %d,%d–%d,%d (4×), row %v", left, top, right, bottom, bounds)
			}
			first := float32(right)/4 + 8
			check := func() {
				t.Helper()
				for _, x := range []float32{first, first + 16 + 4 + numberWidth + 8} {
					l, y, r, b := spanAt(x + 8)
					if math.Abs(float64(l)-float64(x*4)) > 1 || r-l != 16*4 || y != top || b != bottom {
						t.Fatalf("counter icon: %d,%d–%d,%d (4×), want x=%g and y=%d–%d", l, y, r, b, x*4, top, bottom)
					}
				}
			}
			check()
			count.Set(8)
			tt.Frame()
			tt.Advance(35 * time.Millisecond)
			check()
			tt.Advance(time.Second)
			check()
			if after, _ := tt.Find(label); bounds != after {
				t.Fatalf("count rolled outside original row: %v → %v", bounds, after)
			}
		})
	}
}
