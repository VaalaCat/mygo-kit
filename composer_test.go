package kit

import (
	"bytes"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"slices"
	"testing"
	"time"
)

// TestComposerLayout 验证浮卡外距、正文列和操作栏布局。
func TestComposerLayout(t *testing.T) {
	for _, tc := range []struct {
		style                string
		touch                bool
		width, card, content float32
	}{{"workbench", false, 1194, 1194, 808}, {"floating", false, 1194, 816, 808}, {"workbench", true, 390, 358, 324}, {"workbench", true, 1194, 680, 646}} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme(tc.style, "one", false, ThemeOptions{Touch: tc.touch})
			ApplyTheme(theme)
			Composer(ComposerOpt{Content: func(card, content ui.Element) {
				card.Label("Card")
				content.Label("Body")
				ComposerToolbar(func() { IconButton(IconPlus, "Add") }, func() { ui.Text("Model") }, func() { SendButton(IconArrowUp, "Send", "Send draft", IconButtonPrimary) })
			}})
		}, tc.width, 320)
		card, _ := tt.Find("Card")
		content, _ := tt.Find("Body")
		add, _ := tt.Find("Add")
		model, _ := tt.Find("Model")
		send, _ := tt.Find("Send")
		if card.W != tc.card || content.W != tc.content || (model.X-add.X < send.X-model.X) != tc.touch {
			t.Errorf("%+v card=%v content=%v toolbar=%v %v %v", tc, card, content, add, model, send)
		}
		tt.Close()
	}
}

// TestComposerChoiceButton 验证先将档位换成一个省略号，再截断模型名，扩大后恢复完整文字。
func TestComposerChoiceButton(t *testing.T) {
	ui.TakeTurn(t)
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name         string
		touch, brand bool
	}{{"phone", true, false}, {"desktop split with brand", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			const model = "GPT-6.3 Astra"
			const effort = "xhigh"
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var icon *ui.SVG
			if tc.brand {
				icon = IconBot
			}
			detail := ui.NewSignal(effort)
			clicks := 0
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Row().Children(func() {
					ComposerChoiceButton(func() *ui.SVG { return icon }, "Model", func() string { return model }, detail.Get).OnClick(func() { clicks++ })
				})
			}, 420, 80)
			defer tt.Close()
			// 1. 用当前字体的完整内容建立实际宽度和对齐基准。
			wide, _ := tt.Find("Model")
			fullName, _ := tt.Find(model)
			fullDetail, _ := tt.Find(effort)
			if fullName.W <= 0 || fullDetail.W <= 0 || fullName.Y != fullDetail.Y || fullDetail.X-fullName.X-fullName.W < theme.Space(2) || fullName.X <= wide.X || wide.X+wide.W-fullDetail.X-fullDetail.W < theme.RowIcons().Chevron+theme.ControlInset() {
				t.Fatalf("wide pill=%v model=%v detail=%v", wide, fullName, fullDetail)
			}
			detail.Set("")
			tt.Frame()
			nameOnly, _ := tt.Find("Model")
			if marker, _ := tt.Find("…"); marker.W > 0 || nameOnly.W >= wide.W {
				t.Fatalf("name without effort: pill=%v marker=%v", nameOnly, marker)
			}
			detail.Set(effort)
			tt.Frame()
			fullPaint := bytes.Clone(tt.Image().Pix)
			// 2. 连续缩放经过各临界宽度；首帧绘制应与下一帧一致。
			for range 3 {
				for _, state := range []struct {
					width      float32
					nameElided bool
				}{
					{(nameOnly.W + wide.W) / 2, false},
					{nameOnly.W, true},
					{nameOnly.W - theme.Space(5), true},
				} {
					tt.Resize(state.width, 80)
					pill, _ := tt.Find("Model")
					name, _ := tt.Find(model)
					status, _ := tt.Find(effort)
					marker, _ := tt.Find("…")
					if name.W <= 0 || (name.W < fullName.W) != state.nameElided || status.W > 0 && status.H > 0 && status.Y == name.Y || marker.W <= 0 || marker.X < name.X+name.W || marker.Y != name.Y || pill.X+pill.W-marker.X-marker.W < theme.RowIcons().Chevron+theme.ControlInset() {
						t.Fatalf("width=%v pill=%v model=%v detail=%v marker=%v", state.width, pill, name, status, marker)
					}
					first := bytes.Clone(tt.Image().Pix)
					tt.Frame()
					if !bytes.Equal(first, tt.Image().Pix) {
						t.Fatalf("choice did not settle on the first frame at width %v", state.width)
					}
				}
				tt.Resize(420, 80)
				if !bytes.Equal(fullPaint, tt.Image().Pix) {
					t.Fatal("the full choice did not return on the first frame")
				}
			}
			// 3. 省略状态仍使用原按钮的点击区。
			tt.Resize(nameOnly.W, 80)
			if tc.touch {
				pill, _ := tt.Find("Model")
				tt.FingerDown(pill.Center())
				tt.FingerUp(pill.Center())
			} else if err := tt.Click("Model"); err != nil {
				t.Fatal(err)
			}
			if clicks != 1 {
				t.Fatalf("collapsed pill clicks = %d", clicks)
			}
		})
	}
}

// TestReadingColumn 验证宽窗口上的消息正文列及窄屏页签隐藏。
func TestReadingColumn(t *testing.T) {
	for _, tc := range []struct {
		touch   bool
		w, body float32
	}{{false, 1194, 800}, {true, 1194, 680}, {true, 390, 358}} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			ApplyTheme(theme)
			if PaneToolbarVisible(true) {
				ui.Text("Toolbar")
			}
			MessageScroller([]int{1}, func(n int) int { return n }, MessageScrollerOpt[int, int]{}, func(int, MessageListRow) { ui.Box().Style(s.Width(s.Fill), s.Height(40)).Label("Body") })
		}, tc.w, 500)
		r, _ := tt.Find("Body")
		if r.W != tc.body || tt.HasText("Toolbar") != !tc.touch {
			t.Errorf("%+v r=%v texts=%v", tc, r, tt.Texts())
		}
		tt.Close()
	}
}

// TestWorkspaceBottomEdge 验证视口延伸到屏幕底边，操作卡保持原位，阴影跨过安全区边界。
func TestWorkspaceBottomEdge(t *testing.T) {
	for _, tc := range []struct {
		name               string
		w, h, bottom, foot float32
	}{{"phone", 390, 844, 34, 10}, {"ipad", 1194, 834, 24, 10}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			state := WorkspaceState{SidebarOpen: true, SidebarWidth: 260}
			grouped := ui.NewSignal(true)
			var last ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Workspace(&state, WorkspaceOpt{Grouped: grouped.Get, Title: "Test", Sidebar: func() {}, Center: func() {
					ui.Show(grouped, func() {
						SettingPage(SettingPageOpt{Title: ""}, func() {
							ui.Box().Style(s.Height(1600), s.NoShrink(true), s.Background(theme.Colors.Panel))
							last = ui.Box().Style(s.Height(48), s.NoShrink(true), s.Background(theme.Colors.Panel))
						})
					}, func() {
						ui.Spacer()
						Composer(ComposerOpt{Content: func(card, content ui.Element) { card.Label("draft"); ui.Text("input") }}).Label("composer")
					})
				}})
			}, tc.w, tc.h)
			defer tt.Close()
			tt.SetInsets(40, 0, tc.bottom, 0)
			tt.Frame()
			viewport, ok := tt.AccessByRole(ui.RoleScroll, "")
			if !ok || viewport.Bounds.Y+viewport.Bounds.H != tc.h {
				t.Errorf("viewport=%v want bottom=%v", viewport.Bounds, tc.h)
			}
			x := tc.w * .65
			if !pixelNear(tt, x, tc.h-1, theme.Colors.Panel, 0) {
				t.Errorf("viewport clipped: bottom pixel=%v", tt.Image().RGBAAt(int(x), int(tc.h)-1))
			}
			tt.Scroll(ui.Point{X: x, Y: tc.h - 2}, 0, 3000)
			tt.Frame()
			end := last.Bounds()
			padding := tc.h - end.Y - end.H
			if padding != tc.bottom+theme.Space(6) {
				t.Errorf("last=%v padding=%v want=%v", end, padding, tc.bottom+theme.Space(6))
			}
			grouped.Set(false)
			tt.Frame()
			card, _ := tt.Find("draft")
			edge := tc.h - tc.bottom
			bottom := card.Y + card.H
			if bottom != edge-tc.foot {
				t.Errorf("card=%v edge=%v", card, edge)
			}
			if pixelNear(tt, card.Center().X, edge, theme.Colors.Canvas, 0) {
				t.Errorf("shadow clipped at y=%v card=%v", edge, card)
			}
		})
	}
}

// TestComposerQueueDrawerInset 验证抽屉接缝、标题高亮、三行滚动视口和操作热区。
func TestComposerQueueDrawerInset(t *testing.T) {
	for _, tc := range []struct {
		width float32
		touch bool
		style string
	}{{390, true, "workbench"}, {1194, true, "floating"}, {800, false, "floating"}, {800, false, "workbench"}} {
		theme, _ := BuildTheme(tc.style, "one", false, ThemeOptions{Touch: tc.touch})
		var first, second, button ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			Composer(ComposerOpt{Pending: func(_, _ float32, _ s.Color) {
				ComposerQueue("Queued", 4, func() {
					first = ComposerQueueRow("First", "", "", func() []ui.Element {
						button = IconButtonWith(IconPencil, "Edit", IconButtonOpt{Size: IconButtonRow})
						return []ui.Element{button}
					})
					second = ComposerQueueRow("Second", "Steer", "", nil)
					ComposerQueueRow("Third", "", "2 pictures", nil)
					ComposerQueueRow("Fourth", "", "", nil)
				}).Label("queue")
			}, Content: func(card, content ui.Element) { card.Label("card"); ui.Text("Draft") }})
		}, tc.width, 460)
		defer tt.Close()
		q, _ := tt.Find("queue")
		card, _ := tt.Find("card")
		header, _ := tt.Find("Queued")
		r := first.Bounds()
		if q.X-card.X < theme.Metrics.ComposerRadius || card.X+card.W-q.X-q.W < theme.Metrics.ComposerRadius || q.Y+q.H > card.Y || card.Y-q.Y-q.H > 1 || r.H < button.Bounds().H || second.Bounds().Y != r.Y+r.H || q.H != header.H+3*r.H+8 {
			t.Fatalf("%+v queue=%v card=%v header=%v row=%v button=%v", tc, q, card, header, r, button.Bounds())
		}
		if tc.touch {
			if r.H != 44 || header.H != 44 || header.X-q.X != 4 {
				t.Fatal(header, r)
			}
			tt.Press(header.Center(), 0)
			radius := theme.NestedRadius(theme.Metrics.ComposerRadius, 4)
			if radius != 22 || !pixelNear(tt, header.X+5, header.Y+4, theme.Colors.Composer, 1) || pixelNear(tt, header.X+radius, header.Y+2, theme.Colors.Composer, 1) {
				t.Fatal("incorrect header highlight corner", radius)
			}
		}
	}
}

// TestComposerConcentricCorners 验证发送和添加的圆心与输入卡下方两角重合。
func TestComposerConcentricCorners(t *testing.T) {
	for _, width := range []float32{390, 1194} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			Composer(ComposerOpt{Content: func(card, content ui.Element) {
				card.Label("Card")
				input := TextAreaWith(ui.NewSignal(""), InputOpt{Borderless: true})
				ComposerInput(card, content, input, nil)
				ComposerToolbar(func() { IconButton(IconPlus, "Add") }, func() { ui.Text("Model") }, func() { SendButton(IconArrowUp, "Send", "", IconButtonPrimary) })
			}})
		}, width, 400)
		card, _ := tt.Find("Card")
		add, _ := tt.Find("Add")
		send, _ := tt.Find("Send")
		r := theme.Metrics.SolidButtonSize/2 + 8
		for _, d := range []float32{theme.Metrics.ComposerRadius, add.Center().X - card.X, card.X + card.W - send.Center().X, card.Y + card.H - add.Center().Y, card.Y + card.H - send.Center().Y} {
			if d < r-.5 || d > r+.5 {
				t.Errorf("width=%v distance=%v want=%v card=%v add=%v send=%v", width, d, r, card, add, send)
			}
		}
		tt.Close()
	}
}

// TestDarkComposerShadow 验证暗色投影跨过安全区上沿后逐渐融入画布。
func TestDarkComposerShadow(t *testing.T) {
	theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
	state := WorkspaceState{}
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		Workspace(&state, WorkspaceOpt{Center: func() {
			ui.Spacer()
			Composer(ComposerOpt{Content: func(card, content ui.Element) { card.Label("draft") }})
		}})
	}, 390, 844)
	defer tt.Close()
	tt.SetInsets(40, 0, 34, 0)
	tt.Frame()
	card, _ := tt.Find("draft")
	im := tt.Image()
	x := int(card.Center().X)
	bottom := int(card.Y + card.H)
	prev := im.RGBAAt(x, bottom).B
	for y := bottom + 1; y < 844; y++ {
		v := im.RGBAAt(x, y).B
		if abs(int(v)-int(prev)) > 1 {
			t.Fatalf("shadow jump at %d: %d -> %d", y, prev, v)
		}
		prev = v
	}
	if im.RGBAAt(x, bottom).B != 0 || prev != theme.Colors.Canvas.B {
		t.Fatalf("shadow does not fade: %v -> %v", im.RGBAAt(x, bottom), prev)
	}
}

// TestComposerTouchFocus 验证输入、空白和动作按钮的焦点处理。
func TestComposerTouchFocus(t *testing.T) {
	for _, target := range []string{"margin", "gap", "spacer", "Send", "Queue", "Add"} {
		t.Run(target, func(t *testing.T) {
			calls := 0
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				Composer(ComposerOpt{Content: func(card, content ui.Element) {
					card.Label("Card")
					input := TextAreaWith(ui.NewSignal(""), InputOpt{Borderless: true})
					input.Label("Draft")
					ComposerInput(card, content, input, nil)
					ComposerToolbar(func() { IconButton(IconPlus, "Add").OnClick(func() { open.Set(true) }) }, func() {}, func() {
						IconButton(IconListEnd, "Queue").OnClick(func() { calls++ })
						SendButton(IconArrowUp, "Send", "Send", IconButtonPrimary).OnClick(func() { calls++ })
					})
					BottomSheet(open, "Files", func() { ui.Text("Pick") })
				}})
			}, 390, 400)
			defer tt.Close()
			card, _ := tt.Find("Card")
			input, _ := tt.Find("Draft")
			send, _ := tt.Find("Send")
			p := input.Center()
			tap := func(p ui.Point) { tt.FingerDown(p); tt.FingerUp(p) }
			switch target {
			case "margin":
				p.X = card.X + 5
			case "gap":
				p.Y = input.Y + input.H + 3
			case "spacer":
				p.Y = send.Center().Y
			default:
				tap(p)
				if !tt.Focused("Draft") {
					t.Fatal("first focus")
				}
				r, _ := tt.Find(target)
				p = r.Center()
			}
			tap(p)
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			if tt.Focused("Draft") && pixelNear(tt, card.Center().X, card.Y, theme.Colors.BorderFocused, 2) {
				t.Error("touch focus border")
			}
			if tt.Focused("Draft") != (target != "Add") || target == "Add" && !open.Peek() || (target == "Send" || target == "Queue") && calls != 1 {
				t.Fatalf("focus=%v calls=%d point=%v", tt.Focused("Draft"), calls, p)
			}
		})
	}
}

// TestComposerStageCanvas 验证悬浮卡中线下方不再透出消息。
func TestComposerStageCanvas(t *testing.T) {
	for _, dark := range []bool{true, false} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ConversationStage(func(func() float32) { ui.Box().Style(s.Grow(1), s.Background(theme.Colors.Accent)) }, func(func() float32) { ui.Box().Style(s.Height(100)) })
		}, 390, 500)
		defer tt.Close()
		if !pixelNear(tt, 5, 455, theme.Colors.Canvas, 1) || !pixelNear(tt, 5, 499, theme.Colors.Canvas, 1) || !pixelNear(tt, 5, 399, theme.Colors.Accent, 1) || pixelNear(tt, 5, 413, theme.Colors.Canvas, 1) || pixelNear(tt, 5, 413, theme.Colors.Accent, 1) || !pixelNear(tt, 5, 426, theme.Colors.Canvas, 1) {
			t.Error("stage fade")
		}
	}
}

// TestComposerSendFocus 验证发送可主动释放输入焦点，其他操作保留焦点。
func TestComposerSendFocus(t *testing.T) {
	for _, action := range []string{"Send", "Queue", "Add"} {
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			ui.Column().Children(func() {
				TextInput(ui.NewSignal("")).Label("Draft")
				ComposerToolbar(func() { IconButton(IconPlus, "Add") }, func() {
					StylePillButton(ToolButton(nil, "Model", true))
					StylePillButton(ToolButton(nil, "Folder", true))
				}, func() {
					IconButton(IconListEnd, "Queue")
					send := SendButton(IconArrowUp, "Send", "", IconButtonPrimary)
					send.OnClick(func() { send.Focus() })
				})
			})
		}, 390, 200)
		defer tt.Close()
		add, _ := tt.Find("Add")
		model, _ := tt.Find("Model")
		folder, _ := tt.Find("Folder")
		queue, _ := tt.Find("Queue")
		send, _ := tt.Find("Send")
		if model.X-add.X-add.W != 4 || folder.X-model.X-model.W != 8 || queue.X-folder.X-folder.W < 4 || send.X != queue.X+queue.W {
			t.Fatal(add, model, folder, queue, send)
		}
		tt.Click("Draft")
		tt.Click(action)
		if tt.Focused("Draft") != (action != "Send") {
			t.Fatal(action)
		}
	}
}

// TestComposerActions 验证触控用量环、排队图形的可见间距和完整热区。
func TestComposerActions(t *testing.T) {
	ui.TakeTurn(t)
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		width float32
		model string
	}{{"364pt", 364, "GPT-6.3 Astra Extended Multi-Stage Research Model"}, {"390pt", 390, "GPT-6.3 Astra"}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "one", true, ThemeOptions{Touch: true})
			running := ui.NewSignal(false)
			var calls []string
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Background(theme.Colors.Canvas)).Children(func() {
					Composer(ComposerOpt{Content: func(_, _ ui.Element) {
						ComposerToolbar(func() { IconButton(IconPlus, "Add") }, func() {
							ComposerChoiceButton(func() *ui.SVG { return nil }, "Model", func() string { return tc.model }, func() string { return "" })
						}, func() {
							ComposerActions(ComposerActionsOpt{
								ShowContext: func() bool { return true }, ContextRatio: func() float32 { return .5 },
								ContextMenu: func(button ui.Element) { button.Label("Context").OnClick(func() { calls = append(calls, "context") }) },
								ShowQueue:   running.Get, QueueLabel: "Queue",
								CanSubmit: func() bool { return true }, CanStop: func() bool { return true },
								Primary: func() ComposerPrimaryAction {
									if running.Get() {
										return ComposerPrimaryAction{Label: "Stop", Stopping: true}
									}
									return ComposerPrimaryAction{Label: "Send"}
								},
								OnQueue: func() { calls = append(calls, "queue") }, OnStop: func() { calls = append(calls, "stop") },
								OnSend: func() bool { calls = append(calls, "send"); return false },
							})
						})
					}})
				})
			}, tc.width, 128)
			defer tt.Close()
			buttonBounds := func(label string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok || r.H != 44 || r.W < 44 {
					t.Fatalf("%s: button=%v", label, r)
				}
				return r
			}
			ink := func(r ui.Rect, y, radius int) (left, right int) {
				t.Helper()
				im := tt.Image()
				left, right = int(r.X+r.W), int(r.X)
				for yy := y - radius; yy <= y+radius; yy++ {
					bg := im.RGBAAt(int(r.X)+1, yy)
					if radius == 0 && r.W > 44 {
						bg = im.RGBAAt(int(r.X)-1, yy)
					}
					for x := int(r.X); x < int(r.X+r.W); x++ {
						if im.RGBAAt(x, yy) != bg {
							left, right = min(left, x), max(right, x+1)
						}
					}
				}
				if left >= right {
					t.Fatal("按钮图形不可见", r)
				}
				return left, right
			}
			// 1. 空闲时对齐模型胶囊与实心主按钮的可见边缘。
			model, ring, send := buttonBounds("Model"), buttonBounds("Context"), buttonBounds("Send")
			y := int(ring.Center().Y)
			_, modelEnd := ink(model, y, 0)
			ringStart, ringEnd := ink(ring, y, 0)
			sendStart, sendEnd := ink(send, y, 0)
			if trailing := int(send.X+send.W) - sendEnd; trailing != 6 {
				t.Errorf("primary face trailing inset: %dpt", trailing)
			}
			if left, right := ringStart-modelEnd, sendStart-ringEnd; left < 16 || right != 14 {
				t.Errorf("idle context ring gaps: %d/%dpt", left, right)
			}
			// 2. 排队出现后按可见图形收紧，主按钮位置不动。
			running.Set(true)
			tt.Frame()
			ring, queue, stop := buttonBounds("Context"), buttonBounds("Queue"), buttonBounds("Stop")
			if ring.W != 44 || queue.W != 44 || stop != send || queue.X != ring.X+ring.W || stop.X != queue.X+queue.W {
				t.Fatalf("ring=%v queue=%v send=%v stop=%v", ring, queue, send, stop)
			}
			stopStart, stopEnd := ink(stop, y, 0)
			if stopStart != sendStart || stopEnd != sendEnd {
				t.Errorf("primary face moved between send and stop: %d..%d -> %d..%d", sendStart, sendEnd, stopStart, stopEnd)
			}
			_, ringEnd = ink(ring, y, 0)
			queueStart, queueEnd := ink(queue, y, 10)
			if left, right := queueStart-ringEnd, sendStart-queueEnd; left < 17 || left > 18 || right < 15 || right > 16 || left <= right {
				t.Fatalf("queue gaps: %d/%dpt", left, right)
			}
			// 3. 按下与鼠标悬停时，灰底和圆环共享中心，松开不移动。
			glyph, _ := tt.Find("50%")
			pt := ui.Point{X: ring.X + 2, Y: ring.Center().Y}
			for _, interact := range []struct {
				name       string
				start, end func()
			}{
				{"press", func() { tt.FingerDown(pt) }, tt.FingerCancel},
				{"hover", func() { tt.MoveTo(pt) }, func() { tt.MoveTo(ui.Point{}) }},
			} {
				y := int(glyph.Center().Y + 5)
				base := tt.Image().RGBAAt(int(ring.X)-1, y)
				interact.start()
				im := tt.Image()
				left, right := int(ring.X+ring.W), int(ring.X)
				for x := int(ring.X); x < int(ring.X+ring.W); x++ {
					if im.RGBAAt(x, y) != base {
						left, right = min(left, x), max(right, x+1)
					}
				}
				if center := float32(left+right) / 2; right <= left || center != glyph.Center().X {
					t.Errorf("%s: visible face %d..%d, glyph center %v", interact.name, left, right, glyph.Center())
				}
				interact.end()
				if after, _ := tt.Find("50%"); after != glyph {
					t.Fatalf("%s: glyph moved %v -> %v", interact.name, glyph, after)
				}
			}
			// 4. 相邻两格靠边的位置仍各自命中原按钮。
			for _, r := range []ui.Rect{ring, queue, stop} {
				for _, x := range []float32{r.X + 2, r.X + r.W - 2} {
					point := ui.Point{X: x, Y: r.Center().Y}
					tt.FingerDown(point)
					tt.FingerUp(point)
				}
			}
			if !slices.Equal(calls, []string{"context", "context", "queue", "queue", "stop", "stop"}) {
				t.Fatal(calls)
			}
			// 5. Tab 的圆形焦点圈与可见底框同心，不能盖住排队图形。
			rest := tt.Image()
			for step := 0; step < 6 && !tt.Focused("Context"); step++ {
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("Context") {
				t.Fatal("Tab did not focus the context button")
			}
			focused := tt.Image()
			left, right := int(queue.Center().X), int(ring.X)
			for x := int(ring.X) - 4; x < int(queue.Center().X); x++ {
				if focused.RGBAAt(x, y) != rest.RGBAAt(x, y) {
					left, right = min(left, x), max(right, x+1)
				}
			}
			if right <= left || float32(left+right)/2 != glyph.Center().X || right > queueStart {
				t.Fatalf("focus ring=%d..%d, glyph center=%v, queue ink starts at %d", left, right, glyph.Center(), queueStart)
			}
		})
	}
}

// TestComposerQueueMotion 验证队列出现、折叠、展开和清空时的中间高度。
func TestComposerQueueMotion(t *testing.T) {
	for _, touch := range []bool{false, true} {
		show := ui.NewSignal(false)
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			Composer(ComposerOpt{Pending: func(_, _ float32, _ s.Color) {
				ui.Dynamic(func() {
					if show.Get() {
						ComposerQueue("Queue", 2, func() { ComposerQueueRow("Draft", "", "", nil); ComposerQueueRow("Second", "", "", nil) })
					}
				})
			}, Content: func(card, _ ui.Element) { card.Label("Input") }})
		}, 390, 500)
		defer tt.Close()
		y := func() float32 { r, _ := tt.Find("Input"); return r.Y }
		for _, step := range []string{"enter", "fold", "unfold", "exit"} {
			before := y()
			switch step {
			case "enter":
				show.Set(true)
			case "exit":
				show.Set(false)
			default:
				tt.Click("Queue")
			}
			if step == "enter" || step == "exit" {
				tt.Frame()
			}
			first := y()
			tt.Advance(33 * time.Millisecond)
			mid := y()
			tt.Advance(time.Second)
			after := y()
			t.Logf("%t %s: %.2f %.2f %.2f %.2f", touch, step, before, first, mid, after)
			if (step == "fold" || step == "unfold") && (first == before || (mid-before)/(after-before) < .4) {
				t.Errorf("slow %s: %v %v %v %v", step, before, first, mid, after)
			}
			if mid <= min(before, after) || mid >= max(before, after) {
				t.Errorf("%v %s %v/%v/%v", touch, step, before, mid, after)
			}
		}
	}
}

// TestComposerQueuePreviewFit 验证长预览不挤标题、不增加行高，点击预览仍可展开。
func TestComposerQueuePreviewFit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width float32
		touch bool
	}{{"触屏", 390, true}, {"桌面窄列", 280, false}, {"桌面宽列", 900, false}} {
		t.Run(tc.name, func(t *testing.T) {
			preview := ui.NewSignal("Short preview")
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ComposerQueue("Queue 1", 1, func() { ComposerQueueRow("Queued row", "", "", nil) }, ComposerQueueOpt{
					Expanded: ui.NewSignal(false),
					Preview:  func() (string, string) { return preview.Get(), "Follow-up" },
				})
			}, tc.width, 500)
			defer tt.Close()
			tt.Advance(time.Second)
			header, _ := tt.Find("Queue 1")
			badge, _ := tt.Find("Follow-up")
			preview.Set("Explain how the last run produced its output and check which test first changed its result. Then write a short note with the matching file references.")
			tt.Frame()
			long, ok := tt.Find(preview.Peek())
			if after, _ := tt.Find("Queue 1"); !ok || after != header || long.X <= badge.X+badge.W || long.X+long.W >= header.X+header.W || long.Y < header.Y || long.Y+long.H > header.Y+header.H {
				t.Fatalf("长预览溢出标题行：标题=%v → %v，标记=%v，预览=%v", header, after, badge, long)
			}
			if tc.touch {
				tt.FingerDown(long.Center())
				tt.FingerUp(long.Center())
			} else if err := tt.Click(preview.Peek()); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !tt.HasText("Queued row") || tt.HasText(preview.Peek()) || tt.HasText("Follow-up") {
				t.Fatalf("点击预览应展开且移除标题预览：%v", tt.Texts())
			}
		})
	}
}

// TestComposerQueueStable 验证标题、顺序、数量改变不重放开场且折叠状态由调用方保留。
func TestComposerQueueStable(t *testing.T) {
	count := ui.NewSignal(2)
	expanded := ui.NewSignal(true)
	swap := ui.NewSignal(false)
	mounts := 0
	var queue ui.Element
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		ui.Show(func() bool { return count.Get() > 0 }, func() {
			mounts++
			queue = ComposerQueue("", 0, func() {
				ui.DynamicOn(swap.Get, func(reverse bool) {
					if reverse {
						ComposerQueueRow("Beta", "", "", nil)
						ComposerQueueRow("Alpha", "", "", nil)
					} else {
						ComposerQueueRow("Alpha", "", "", nil)
						ComposerQueueRow("Beta", "", "", nil)
					}
				})
			}, ComposerQueueOpt{Expanded: expanded, Count: count.Get, Title: func() string {
				if count.Get() == 2 {
					return "Queue 2"
				}
				return "Queue 3"
			}})
		})
	}, 390, 500)
	defer tt.Close()
	tt.Advance(time.Second)
	h := queue.Bounds().H
	swap.Set(true)
	tt.Frame()
	if queue.Bounds().H != h {
		t.Fatal("replayed on reorder")
	}
	count.Set(3)
	tt.Advance(40 * time.Millisecond)
	if !tt.HasText("Queue 3") || queue.Bounds().H < h || mounts != 1 {
		t.Fatal(queue.Bounds(), tt.Texts(), mounts)
	}
	tt.Click("Queue 3")
	tt.Advance(time.Second)
	count.Set(2)
	tt.Advance(time.Second)
	if expanded.Peek() || tt.HasText("Alpha") || mounts != 1 {
		t.Fatal("lost collapse")
	}
	count.Set(0)
	tt.Advance(time.Second)
	count.Set(2)
	tt.Advance(time.Second)
	if mounts != 2 || expanded.Peek() || tt.HasText("Alpha") {
		t.Fatal("external state lost on remount")
	}
}

// TestComposerHeightMotion 检查输入、预编辑、删除和超长粘贴过程中光标、工具栏和末行的相对位置。
func TestComposerHeightMotion(t *testing.T) {
	theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
	draft := ui.NewSignal("")
	var input *ui.TextAreaElement
	var card, send, last ui.Element
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ConversationStage(func(composerInset func() float32) {
			MessageScroller([]int{1, 2, 3, 4, 5}, func(i int) int { return i }, MessageScrollerOpt[int, int]{ComposerInset: composerInset}, func(i int, _ MessageListRow) {
				e := ui.Box().Style(s.Height(220))
				if i == 5 {
					last = e
				}
			})
		}, func(func() float32) {
			Composer(ComposerOpt{Content: func(c, body ui.Element) {
				card = c
				input = TextAreaWith(draft, InputOpt{Borderless: true})
				ComposerInput(c, body, input, nil)
				ComposerToolbar(func() { IconButton(IconPlus, "Add") }, func() {}, func() { send = SendButton(IconArrowUp, "Send", "", IconButtonPrimary) })
			}})
		})
	}, 390, 844)
	defer tt.Close()
	input.Focus()
	tt.Advance(time.Second)
	button := send.Bounds()
	for _, step := range []string{"type", "compose", "delete", "paste"} {
		start := card.Bounds().H
		switch step {
		case "type":
			tt.Type("First\nSecond\nThird")
		case "compose":
			tt.Compose("\npinyin", 7)
		case "delete":
			tt.Compose("", 0)
			tt.Command("selectAll")
			tt.Key(0, ui.KeyBackspace)
		case "paste":
			tt.SetClipboard("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight")
			tt.Command("paste")
		}
		var hs []float32
		for range 16 {
			tt.Frame()
			b := card.Bounds()
			hs = append(hs, b.H)
			caret := tt.TextInputState().Caret
			tail := last.Bounds()
			im := tt.Image()
			bar := false
			for y := int(b.Y) + 22; y < int(button.Y)-8; y++ {
				for x := 351; x < 357; x++ {
					if im.RGBAAt(x, y).R != theme.Colors.Composer.R {
						bar = true
					}
				}
			}
			// 超过最大行数后原生输入框持续显示滚动条；其余状态不得短暂闪现。
			if bar != (step == "paste") {
				t.Fatalf("%s frame=%d scrollbar=%v", step, len(hs), bar)
			}
			if send.Bounds().X != button.X || abs(int((send.Bounds().Y-button.Y)*100)) > 0 || tail.Y+tail.H > b.Y+.1 || float32(caret.Y) < b.Y || float32(caret.Y+caret.H) > button.Y+1 {
				t.Errorf("%s at %d card=%v send=%v expected=%v last=%v caret=%v", step, len(hs), b, send.Bounds(), button, tail, caret)
				break
			}
		}
		t.Log(step, start, hs)
		if len(hs) < 2 {
			continue
		}
		end := hs[len(hs)-1]
		if end == start || hs[0] == end {
			t.Errorf("%s jumped", step)
		}
		prev := start
		for _, v := range hs {
			if (v-prev)*(end-start) < -.01 {
				t.Error("reversed", step)
			}
			prev = v
		}
	}
}

// TestComposerStageQueueFade 验证排队区和输入卡上沿始终共用同一条渐变起点。
func TestComposerStageQueueFade(t *testing.T) {
	for _, queued := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		var edge ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ConversationStage(func(func() float32) { ui.Box().Style(s.Grow(1), s.Background(s.Hex("#000000"))) }, func(func() float32) {
				Composer(ComposerOpt{Pending: func(_, _ float32, _ s.Color) {
					if queued {
						edge = ComposerQueue("Queue", 1, func() { ComposerQueueRow("Next", "", "", nil) })
					}
				}, Content: func(card, body ui.Element) {
					if !queued {
						edge = card
					}
					ui.Text("Draft")
				}})
			})
		}, 390, 844)
		defer tt.Close()
		tt.Advance(time.Second)
		y := int(edge.Bounds().Y)
		im := tt.Image()
		a, b, c := im.RGBAAt(4, y-1).R, im.RGBAAt(4, y+13).R, im.RGBAAt(4, y+27).R
		t.Log(queued, y, a, b, c)
		if a != 0 || b < 110 || b > 145 || c < 245 {
			t.Fatal("dock gradient", queued, y, a, b, c)
		}
	}
}

// TestComposerRecessed 验证弱化不挤占正文、移除输入控件或清空原草稿。
func TestComposerRecessed(t *testing.T) {
	for _, width := range []float32{390, 1024} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		recessed := ui.NewSignal(false)
		draft := ui.NewSignal("unchanged")
		var region ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			region = Composer(ComposerOpt{Recessed: recessed.Get, Content: func(card, content ui.Element) {
				input := TextAreaWith(draft, InputOpt{Borderless: true})
				input.Label("Message")
				ComposerInput(card, content, input, nil)
			}})
		}, width, 400)
		tt.Advance(time.Second)
		before := region.LayoutBounds()
		recessed.Set(true)
		tt.Advance(time.Second)
		if region.LayoutBounds() != before || region.Bounds().W >= before.W {
			t.Fatal("后退时改变布局", before, region.Bounds(), region.LayoutBounds())
		}
		recessed.Set(false)
		tt.Advance(time.Second)
		if region.Bounds() != before || draft.Peek() != "unchanged" {
			t.Fatal("未恢复", region.Bounds(), before)
		}
		if err := tt.Click("Message"); err != nil || !tt.Focused("Message") {
			t.Fatal(err)
		}
		tt.Close()
	}
}

// TestComposerQueueRowActionSpacing 验证待发操作沿实际高亮留等距，触控保留原槽位。
func TestComposerQueueRowActionSpacing(t *testing.T) {
	for _, id := range []string{"workbench", "floating", "sharp"} {
		for _, tc := range []struct {
			name          string
			touch         bool
			vertical, end int
		}{{"desktop", false, 4, 4}, {"touch", true, 7, 19}} {
			t.Run(id+"/"+tc.name, func(t *testing.T) {
				theme := actionSpacingTheme(id, tc.touch)
				var row ui.Element
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Column().Style(s.Padding(16), s.Background(theme.Colors.Canvas)).Children(func() {
						row = ComposerQueueRow("Pending", "", "", func() []ui.Element {
							return []ui.Element{IconButtonWith(IconEllipsis, "Actions", IconButtonOpt{Size: IconButtonRow})}
						})
					})
				}, 360, 100)
				defer tt.Close()
				tt.Advance(time.Second)
				checkRowActionSpacing(t, tt, theme, row, tc.vertical, tc.end, false)
			})
		}
	}
}

// TestComposerSending 验证确认前禁用提交、快速确认不切换图标及慢确认恢复。
func TestComposerSending(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
	}{{"desktop", false}, {"touch", true}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 在同一输入区响应发送、等待和停止。
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			action := ui.NewSignal(ComposerPrimaryAction{Label: "Send"})
			send, stop, queue := 0, 0, 0
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Row().Children(func() {
					ComposerActions(ComposerActionsOpt{
						ShowContext: func() bool { return false }, ShowQueue: func() bool { return true }, QueueLabel: "Queue",
						CanSubmit: func() bool { return true }, CanStop: func() bool { return true }, Primary: action.Get,
						OnSend: func() bool {
							send++
							action.Set(ComposerPrimaryAction{Label: "Sending", Sending: true, SendStarted: ui.Current().Now()})
							return false
						},
						OnStop: func() { stop++ }, OnQueue: func() { queue++ },
					})
				})
			}, 360, 100)
			defer tt.Close()
			before, ok := tt.AccessByRole(ui.RoleButton, "Send")
			if !ok {
				t.Fatal("找不到发送按钮")
			}
			// 2. 短等待仅禁用按钮，长等待使图标区域持续重绘。
			for _, delay := range []time.Duration{64 * time.Millisecond, 160 * time.Millisecond} {
				tt.ClickAt(before.Bounds.Center())
				tt.MoveTo(ui.Point{X: 200, Y: 90})
				pending, ok := tt.AccessByRole(ui.RoleButton, "Sending")
				queued, queueOK := tt.AccessByRole(ui.RoleButton, "Queue")
				if !ok || !queueOK || !pending.Disabled || !queued.Disabled || pending.Bounds != before.Bounds {
					t.Fatalf("等待和排队按钮: %v / %v", pending, queued)
				}
				started := action.Peek().SendStarted
				if delay > 120*time.Millisecond {
					tt.ClickAt(pending.Bounds.Center())
					tt.ClickAt(queued.Bounds.Center())
					tt.MoveTo(ui.Point{X: 200, Y: 90})
				}
				tt.Advance(delay - tt.Now().Sub(started) - 16*time.Millisecond)
				action.Set(ComposerPrimaryAction{Label: "Stop", Stopping: true, SendStarted: started, SendAcknowledged: tt.Now()})
				tt.Advance(300 * time.Millisecond)
				first := tt.Image()
				tt.Advance(48 * time.Millisecond)
				if moving := !bytes.Equal(first.Pix, tt.Image().Pix); moving != (delay > 120*time.Millisecond) {
					t.Fatalf("确认耗时 %v，停留阶段仍旋转=%v", delay, moving)
				}
				if button, ok := tt.AccessByRole(ui.RoleButton, "Stop"); !ok || button.Disabled || button.Bounds != before.Bounds {
					t.Fatalf("确认后停止应即时生效：%v", button)
				}
				if delay > 120*time.Millisecond {
					tt.ClickAt(before.Bounds.Center())
				}
				tt.Advance(400 * time.Millisecond)
				action.Set(ComposerPrimaryAction{Label: "Send"})
				tt.Frame()
			}
			// 3. 停止与发送占同一点击槽、执行各自操作。
			action.Set(ComposerPrimaryAction{Label: "Stop", Stopping: true})
			tt.Frame()
			stopping, ok := tt.AccessByRole(ui.RoleButton, "Stop")
			tt.ClickAt(before.Bounds.Center())
			if !ok || stopping.Bounds != before.Bounds || send != 2 || stop != 2 || queue != 0 {
				t.Fatalf("停止按钮 %v，发送/停止/排队次数 %d/%d/%d", stopping, send, stop, queue)
			}
		})
	}
}
