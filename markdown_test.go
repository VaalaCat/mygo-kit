package kit

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/VaalaCat/mygo/ui/markdown"
)

// TestMarkdown 验证流式正文、代码复制、任务列表与选区。
func TestMarkdown(t *testing.T) {
	// 1. 相同元素跨流式与完成状态保留可读内容。
	for _, streaming := range []bool{false, true} {
		t.Run(map[bool]string{false: "complete", true: "streaming"}[streaming], func(t *testing.T) {
			source := "# Title\n\nSome **bold** text.\n\n- [x] **Done**\n- [ ] Pending\n\n```go\nfunc main() {}\n```\n"
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Markdown(source, MarkdownOpt{Streaming: streaming}) }, 600, 700)
			tt.Advance(time.Second)
			for _, want := range []string{"Title", "Some bold text.", "Done", "Pending", "func main() {}"} {
				if !tt.HasText(want) {
					t.Fatalf("missing %q in %q", want, tt.Texts())
				}
			}
			hoverCodeBlock(t, tt)
			if err := tt.Click("Copy code"); err != nil {
				if err = tt.Click("Copy"); err != nil {
					t.Fatal(err)
				}
			}
			if tt.Clipboard() != "func main() {}\n" {
				t.Fatal(tt.Clipboard())
			}
			r, ok := tt.Find("Some bold text.")
			if !ok {
				t.Fatal("paragraph missing")
			}
			tt.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
			tt.Command("selectAll")
			tt.Command("copy")
			if !strings.Contains(tt.Clipboard(), "Done") || !strings.Contains(tt.Clipboard(), "func main() {}") {
				t.Fatal(tt.Clipboard())
			}
		})
	}
}

// TestMarkdownContext 验证图片父级链接和任务项文档级引用不丢失。
func TestMarkdownContext(t *testing.T) {
	// 1. 原 Document 的链接目标可从真实控件激活。
	tests := []struct{ name, source, label, url string }{{"linked-image", "[![alt](demo://image)](https://example.com)", "alt", "https://example.com"}, {"task-reference", "- [x] [Go][docs]\n\n[docs]: https://go.dev", "Go", "https://go.dev"}, {"task-footnote", "- [x] note[^1]\n\n[^1]: Footnote **body**", "", ""}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Markdown(test.source, MarkdownOpt{}) }, 600, 400)
			if test.label != "" {
				if test.name == "task-reference" {
					info, ok := tt.AccessByRole(ui.RoleLink, test.label)
					r := info.Bounds
					if !ok {
						t.Fatal("missing link")
					}
					tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + r.H/2})
				} else if err := tt.Click(test.label); err != nil {
					t.Fatal(err)
				}
				urls := tt.OpenedURLs()
				if len(urls) != 1 || urls[0] != test.url {
					r, _ := tt.Find(test.label)
					t.Fatalf("URLs=%v texts=%v rect=%v", urls, tt.Texts(), r)
				}
			} else if !tt.HasText("Footnote body") {
				t.Fatal(tt.Texts())
			}
			for _, text := range tt.Texts() {
				if strings.Contains(text, "](https:") || strings.Contains(text, "[docs]") {
					t.Fatalf("raw inline leaked: %q", text)
				}
			}
		})
	}
	// 2. 图片前后的强调仍以相同字重排版，不把 Markdown 标记显示为正文。
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		Markdown("**before ![alt](demo://image) after**", MarkdownOpt{})
	}, 600, 400)
	for _, text := range tt.Texts() {
		if strings.Contains(text, "**") {
			t.Fatalf("raw strong marker: %q", text)
		}
	}
	if !tt.HasText("before") || !tt.HasText("after") {
		t.Fatal(tt.Texts())
	}
}

// TestMarkdownImageResourceSignal 验证图片资源变化时只替换图片内容。
func TestMarkdownImageResourceSignal(t *testing.T) {
	for _, tc := range []struct {
		name, imageSyntax string
		streaming         bool
		linked            bool
	}{
		{"complete", "![photo](image)", false, false},
		{"streaming", "![photo](image)", true, false},
		{"complete/linked", "[![photo](image)](https://example.com)", false, true},
		{"streaming/linked", "[![photo](image)](https://example.com)", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 固定 Markdown 源码，显示正在加载的图片。
			const loadingLabel, failureLabel, loadedLabel = "Loading image…", "Image load failed", "Loaded photo"
			resource := ui.NewSignalFunc(ImageResource{Loading: true}, nil)
			source := "Before " + tc.imageSyntax + " after"
			viewMounts := 0
			var openedLink string
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				opt := MarkdownOpt{
					Image:  func(string) ImageResource { return resource.Get() },
					OnView: func(*markdown.ViewElement) { viewMounts++ },
					OnLink: func(url string) { openedLink = url },
				}
				if tc.linked {
					opt.OnImage = func(string, string, int, ui.Element) { t.Error("linked image opened the image preview") }
				}
				if tc.streaming {
					MarkdownStream(source, false, opt)
				} else {
					Markdown(source, opt)
				}
			}, 500, 400)
			defer tt.Close()
			if !tt.HasText(loadingLabel) {
				t.Fatalf("loading image missing: %q", tt.Texts())
			}
			nodeID := func(role ui.AccessRole, name string) uint64 {
				for _, node := range tt.AccessAll() {
					if node.Role == role && strings.TrimSpace(node.Name) == name {
						return node.ID
					}
				}
				t.Fatalf("missing %q (role %v)", name, role)
				return 0
			}
			paragraphID := nodeID(ui.RoleText, "Before")
			var linkID uint64
			if tc.linked {
				linkID = nodeID(ui.RoleLink, "photo")
			}

			// 2. 显示失败与重试入口，点击重试后重新显示加载提示。
			resource.Set(ImageResource{Error: failureLabel, Retry: func() { resource.Set(ImageResource{Loading: true}) }})
			tt.Frame()
			if !tt.HasText(failureLabel) || tt.HasText(loadingLabel) {
				t.Fatalf("failure did not replace loading: %q", tt.Texts())
			}
			if err := tt.Click("Retry image"); err != nil || !tt.HasText(loadingLabel) || tt.HasText(failureLabel) || openedLink != "" {
				t.Fatalf("retry: %v, link=%q, texts=%q", err, openedLink, tt.Texts())
			}

			// 3. 显示加载完成的图片，保留阅读器、正文和链接。
			resource.Set(ImageResource{Source: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 32))), Alt: loadedLabel})
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleImage, loadedLabel); !ok || tt.HasText(loadingLabel) {
				t.Fatalf("image did not replace loading: %q", tt.Texts())
			}
			if viewMounts != 1 || nodeID(ui.RoleText, "Before") != paragraphID {
				t.Fatal("image resource update replaced the reader or paragraph")
			}
			if tc.linked {
				if nodeID(ui.RoleLink, "photo") != linkID {
					t.Fatal("image resource update replaced the link")
				}
				if err := tt.Click(loadedLabel); err != nil || openedLink != "https://example.com" {
					t.Fatalf("linked image click: %v, URL=%q", err, openedLink)
				}
			}
		})
	}
}

// TestMarkdownImageClickOffset 验证重复图片地址按源码中的出现位置分别回调。
func TestMarkdownImageClickOffset(t *testing.T) {
	for _, tc := range []struct {
		name      string
		streaming bool
	}{{"complete", false}, {"streaming", true}} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 同一 URL 出现两次，保留不同的图片控件。
			const source, url = "插图 ![First](image) then ![Second](image)", "image"
			resource := ui.NewSignalFunc(ImageResource{Loading: true}, nil)
			var clickedURL, clickedAlt string
			var clickedOffset, clicks int
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				opt := MarkdownOpt{Image: func(string) ImageResource { return resource.Get() }, OnImage: func(url, alt string, offset int, image ui.Element) {
					if image.Bounds().Empty() {
						t.Error("image callback must identify the rendered image")
					}
					clickedURL, clickedAlt, clickedOffset = url, alt, offset
					clicks++
				}}
				if tc.streaming {
					MarkdownStream(source, false, opt)
				} else {
					Markdown(source, opt)
				}
			}, 500, 400)
			defer tt.Close()
			const loadedAlt = "Loaded photo"
			resource.Set(ImageResource{Source: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 32))), Alt: loadedAlt})
			tt.Frame()

			// 2. 点击每一张图片，回调最新替代文字和该图片的字节位置。
			for i, alt := range []string{"First", "Second"} {
				if err := tt.Click(alt); err != nil {
					t.Fatal(err)
				}
				if want := strings.Index(source, "!["+alt+"]"); clicks != i+1 || clickedURL != url || clickedAlt != loadedAlt || clickedOffset != want {
					t.Errorf("%s: click %d = (%q, %q, %d), want (%q, %q, %d)", alt, clicks, clickedURL, clickedAlt, clickedOffset, url, loadedAlt, want)
				}
			}
		})
	}
}

// TestNestedCodeFences 验证任务项代码块中的 fence 作为原文保留。
func TestNestedCodeFences(t *testing.T) {
	// 1. 重新承载代码时 fence 长度必须超过内容中的任何反引号串。
	for _, code := range []string{"before\n```\nafter\n", "a\n``````\nb\n", "literal `tick`\n"} {
		t.Run(code, func(t *testing.T) {
			fence := strings.Repeat("`", 8)
			source := "- [x] Example\n\n  " + fence + "text\n  " + strings.ReplaceAll(strings.TrimSuffix(code, "\n"), "\n", "\n  ") + "\n  " + fence + "\n"
			tt := ui.NewTester(func() { ApplyTheme(OneLight()); Markdown(source, MarkdownOpt{}) }, 600, 500)
			hoverCodeBlock(t, tt)
			if err := tt.Click("Copy code"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != code {
				t.Fatalf("copied %q want %q", tt.Clipboard(), code)
			}
		})
	}
}

// TestMarkdownSharedSelection 验证正文、任务列表和代码共享一个可见选区。
func TestMarkdownSharedSelection(t *testing.T) {
	// 1. 工具栏不是正文，跨块拖选只复制实际内容。
	source := "alpha\n\n- [x] bravo\n\n```text\ncharlie\n```\n"
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		Markdown(source, MarkdownOpt{}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 500, 400)
	a, _ := tt.Find("alpha")
	b, _ := tt.Find("charlie")
	tt.Press(ui.Point{X: a.X + 1, Y: a.Y + a.H/2}, 0)
	tt.MoveTo(ui.Point{X: b.X + b.W - 1, Y: b.Y + b.H/2})
	tt.Release(ui.Point{X: b.X + b.W - 1, Y: b.Y + b.H/2})
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "alpha\nbravo\ncharlie" {
		t.Fatalf("selection=%q", tt.Clipboard())
	}
}

// TestMarkdownProseRhythm 验证正文使用 Prose 行高 24 和段间距 8。
func TestMarkdownProseRhythm(t *testing.T) {
	// 1. 两个相邻段落的高度和间隔都落在网格上。
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		ui.Column().Style(s.Width(300)).Children(func() { Markdown("First\n\nSecond", MarkdownOpt{}) })
	}, 400, 300)
	first, _ := tt.Find("First")
	second, _ := tt.Find("Second")
	if first.H != 24 || second.Y-first.Y-first.H != 8 {
		t.Fatalf("first=%v second=%v", first, second)
	}
}

// TestMarkdownCodeBlockCopyInsets 验证悬停复制按钮与代码块边框的距离。
func TestMarkdownCodeBlockCopyInsets(t *testing.T) {
	// 1. 离屏渲染两种代码正文，分别测量单行和双行代码块。
	for _, test := range []struct {
		name       string
		code       string
		paragraph  bool
		wantH      float32
		wantBottom float32
	}{
		{"default/single-line", "first", false, 38, 14},
		{"default/multi-line", "first\nsecond", false, 58, 34},
		{"paragraph/single-line", "first", true, 38, 14},
		{"paragraph/multi-line", "first\nsecond", true, 58, 34},
	} {
		t.Run(test.name, func(t *testing.T) {
			var markdown ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				opt := MarkdownOpt{CodeCopyLabel: "Copy code"}
				if test.paragraph {
					opt.Paragraph = func(ui.Element, []ui.Span, bool) {}
				}
				ui.Column().Style(s.Width(300)).Children(func() {
					markdown = Markdown("```text\n"+test.code+"\n```\n", opt)
				})
			}, 400, 300)
			hoverCodeBlock(t, tt)
			button, ok := tt.Find("Copy code")
			if !ok || button.W != 18 || button.H != 18 {
				t.Fatalf("copy button=%v, found=%v; want 18×18", button, ok)
			}
			frame := markdown.Bounds()
			const border = 1
			top := button.Y - frame.Y - border
			right := frame.X + frame.W - border - button.X - button.W
			bottom := frame.Y + frame.H - border - button.Y - button.H
			t.Logf("frame height=%g, button clearance (top/right/bottom)=%g/%g/%g", frame.H, top, right, bottom)
			if frame.H != test.wantH || top != 4 || right != 4 || bottom != test.wantBottom {
				t.Fatalf("frame height=%g, button clearance=%g/%g/%g; want height=%g, clearance=4/4/%g", frame.H, top, right, bottom, test.wantH, test.wantBottom)
			}
		})
	}
}

// TestMarkdownCodeBlockCopyGutter 验证长代码横向滚动时仍和复制按钮分开。
func TestMarkdownCodeBlockCopyGutter(t *testing.T) {
	// 1. 将长代码滚到行尾，测量代码与悬停复制按钮的位置。
	for _, test := range []struct {
		name      string
		paragraph func(ui.Element, []ui.Span, bool)
	}{
		{"default", nil},
		{"paragraph", func(ui.Element, []ui.Span, bool) {}},
	} {
		t.Run(test.name, func(t *testing.T) {
			code := strings.Repeat("M", 60)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ui.Column().Style(s.Width(300)).Children(func() {
					Markdown("```text\n"+code+"\n```\n", MarkdownOpt{Paragraph: test.paragraph, CodeCopyLabel: "Copy code"})
				})
			}, 400, 300)
			before, ok := tt.Find(code)
			if !ok {
				t.Fatal("code not found")
			}
			tt.Scroll(ui.Point{X: before.X + 4, Y: before.Y + before.H/2}, 1000, 0)
			after, ok := tt.Find(code)
			button, foundButton := tt.Find("Copy code")
			t.Logf("before=%v after=%v button=%v", before, after, button)
			if !ok || !foundButton || after.X >= before.X || after.X+after.W > button.X {
				t.Fatalf("code before=%v, after=%v (found=%v), copy button=%v (found=%v)", before, after, ok, button, foundButton)
			}
		})
	}
}

// TestMarkdownOpenCodeBlockCopyDisabled 验证围栏还没闭合的代码块不能复制，闭合后可以。
func TestMarkdownOpenCodeBlockCopyDisabled(t *testing.T) {
	// 1. 围栏未闭合（MyGo 报告该块仍在书写）时复制被禁用，和换成自绘标题行之前一致；围栏闭合后可复制并显示「已复制」。
	tests := []struct {
		name      string
		source    string
		streaming bool
		want      string
	}{
		{"open-fence-streaming", "```go\nfunc main() {}", true, ""},
		{"closed-fence-streaming", "```go\nfunc main() {}\n```\n", true, "func main() {}\n"},
		{"open-fence-not-streaming", "```go\nfunc main() {}", false, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Markdown(test.source, MarkdownOpt{Streaming: test.streaming, CodeCopyLabel: "Copy code"})
			}, 600, 300)
			tt.Advance(time.Second)
			hoverCodeBlock(t, tt)
			tt.Click("Copy code")
			if tt.Clipboard() != test.want {
				t.Fatalf("clipboard=%q want %q", tt.Clipboard(), test.want)
			}
			if copied := tt.HasText("Copied"); copied != (test.want != "") {
				t.Fatalf("copied feedback=%v texts=%v", copied, tt.Texts())
			}
		})
	}
}

// hoverCodeBlock 将光标移入代码块，显示复制按钮。
func hoverCodeBlock(t *testing.T, tt *ui.Tester) {
	t.Helper()
	r, ok := tt.Find("Copy code")
	if !ok {
		t.Fatal("copy button missing")
	}
	tt.MoveTo(ui.Point{X: r.X - 4, Y: r.Y + r.H/2})
	tt.Frame()
}

// TestMarkdownLocalLinks 只把 Markdown 的文件链接交给应用，不扫描正文或代码。
func TestMarkdownLocalLinks(t *testing.T) {
	for _, tc := range []struct{ source, label, dest string }{
		{"go to [a](src/a.go#L12)", "a", "src/a.go#L12"},
		{"see <file:///abs/a.go>", "file:///abs/a.go", "file:///abs/a.go"},
		{"use `src/a.go`", "", ""},
		{"see file:///x now", "", ""},
		{"```go\nsrc/main.go\n```", "", ""},
	} {
		t.Run(tc.source, func(t *testing.T) {
			var received, clicked string
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Markdown(tc.source, MarkdownOpt{LocalLink: func(dest string) func() {
					received = dest
					return func() { clicked = dest }
				}})
			}, 520, 240)
			tt.Frame()
			if received != "" {
				t.Fatalf("received %q", received)
			}
			if tc.label != "" {
				info, ok := tt.AccessByRole(ui.RoleLink, tc.label)
				if !ok {
					t.Fatal(tt.AccessAll())
				}
				tt.ClickAt(info.Bounds.Center())
				if clicked != tc.dest || received != tc.dest {
					t.Fatalf("clicked %q", clicked)
				}
			}
		})
	}
}

// TestMarkdownQuoteListAlignment 检查引用块中换行列表的标记与首行对齐。
func TestMarkdownQuoteListAlignment(t *testing.T) {
	// 1. 让同一句正文在窄窗口换行，比较标记与第一行的中心。
	const body = "This list item wraps onto several lines in a narrow window."
	for _, tc := range []struct{ name, prefix, marker string }{
		{"ordered", "2. ", "2."}, {"bullet", "- ", "•"}, {"task", "- [x] ", "Task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				Markdown("> "+tc.prefix+body, MarkdownOpt{})
			}, 210, 240)
			marker, hasMarker := tt.Find(tc.marker)
			paragraph, hasBody := tt.Find(body)
			if tc.name == "task" {
				m, ok := tt.AccessByRole(ui.RoleCheckBox, body)
				marker, hasMarker = m.Bounds, ok
				p, ok := tt.AccessByRole(ui.RoleText, body)
				paragraph, hasBody = p.Bounds, ok
			}
			if !hasMarker || !hasBody || paragraph.H < 48 || abs(int(marker.Y+marker.H/2-paragraph.Y-12)) > 1 {
				t.Fatalf("marker=%v paragraph=%v labels=%q", marker, paragraph, tt.Texts())
			}
		})
	}
}

// TestMarkdownAnchorWithAppLinkCallback 检查页内跳转和应用外链各由一方处理。
func TestMarkdownAnchorWithAppLinkCallback(t *testing.T) {
	const external = "https://example.com/guide"
	src := "[Jump](#target)\n\n[Guide](" + external + ")\n\n" + strings.Repeat("Before.\n\n", 30) + "# Target\n\nDestination."
	scroll := ui.NewScrollState()
	var opened []string
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Markdown(src, MarkdownOpt{OnLink: func(url string) { opened = append(opened, url) }})
		})
	}, 400, 160)
	defer tt.Close()
	for _, label := range []string{"Guide", "Jump"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatal(tt.Texts())
		}
		tt.ClickAt(ui.Point{X: r.X + 5, Y: r.Center().Y})
	}
	tt.Advance(time.Second)
	if scroll.Y() <= 0 || !slices.Equal(opened, []string{external}) || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("anchor scroll=%g, application links=%v, system links=%v", scroll.Y(), opened, tt.OpenedURLs())
	}
}

// TestMarkdownLinkSignal 检查原生段落和自绘段落在链接更新后使用同一目标。
func TestMarkdownLinkSignal(t *testing.T) {
	for _, custom := range []bool{false, true} {
		source := ui.NewSignal("[Docs](a.md)")
		var clicked, menu, preview string
		opt := MarkdownOpt{
			Streaming: true,
			OnLink:    func(url string) { clicked = url },
			LinkMenu:  func(m *ui.Menu, url string) { m.Item("Copy path").OnClick(func() { menu = url }) },
			Preview:   func(url string) func(ui.Element) { preview = url; return func(ui.Element) { ui.Text("Link preview") } },
		}
		if custom {
			opt.Paragraph = func(ui.Element, []ui.Span, bool) {}
		}
		tt := ui.NewTester(func() { ApplyTheme(OneLight()); Markdown(source, opt) }, 500, 300)
		source.Set("[Guide](b.md)")
		tt.Frame()
		r, ok := tt.Find("Guide")
		if !ok {
			t.Fatal(tt.Texts())
		}
		point := ui.Point{X: r.X + 5, Y: r.Y + r.H/2}
		tt.MoveTo(point)
		tt.Advance(time.Second)
		if !tt.HasText("Link preview") {
			t.Fatalf("custom=%v preview=%q texts=%v", custom, preview, tt.Texts())
		}
		tt.ClickAt(point)
		tt.RightClickAt(point)
		if err := tt.ChooseMenuItem("Copy path"); err != nil {
			t.Fatal(err)
		}
		if clicked != "b.md" || menu != clicked || preview != clicked {
			t.Fatalf("custom=%v click=%q menu=%q preview=%q", custom, clicked, menu, preview)
		}
		tt.Close()
	}
}

// TestMarkdownStreamingFence 检查同一代码块从书写到闭合时的显示和复制。
func TestMarkdownStreamingFence(t *testing.T) {
	for _, custom := range []bool{false, true} {
		source := ui.NewSignal("```go\npackage")
		opt := MarkdownOpt{Streaming: true}
		if custom {
			opt.Paragraph = func(ui.Element, []ui.Span, bool) {}
		}
		tt := ui.NewTester(func() { ApplyTheme(OneLight()); Markdown(source, opt) }, 500, 300)
		hoverCodeBlock(t, tt)
		tt.Click("Copy code")
		if tt.Clipboard() != "" {
			t.Fatal("open code block copied")
		}
		source.Set("```go\npackage main\n```\n")
		tt.Frame()
		hoverCodeBlock(t, tt)
		if err := tt.Click("Copy code"); err != nil || tt.Clipboard() != "package main\n" || !tt.HasText("package main") {
			t.Fatalf("custom=%v, copy=%q, text=%q, err=%v", custom, tt.Clipboard(), tt.Texts(), err)
		}
		tt.Close()
	}
}

// TestTouchMarkdownHeader 验证触控代码块不需要先悬停就能识别语言并复制全文。
func TestTouchMarkdownHeader(t *testing.T) {
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		Markdown("```go\nvar answer = 42\n```\n", MarkdownOpt{CodeCopyLabel: "Copy snippet"})
	}, 390, 400)
	defer tt.Close()
	lang, ok := tt.Find("go")
	copyButton, found := tt.Find("Copy snippet")
	if !ok || !found || copyButton.H < 44 || lang.X >= copyButton.X {
		t.Fatalf("language=%v copy=%v", lang, copyButton)
	}
	if err := tt.Click("Copy snippet"); err != nil || tt.Clipboard() != "var answer = 42\n" {
		t.Fatalf("copy=%q err=%v", tt.Clipboard(), err)
	}
}

// TestTouchMarkdownReading 验证窄屏正文换行以及宽表格和长代码的独立横向滚动。
func TestTouchMarkdownReading(t *testing.T) {
	url := "https://example.com/" + strings.Repeat("abcdef", 30)
	line := "const token = " + strings.Repeat("q", 120)
	mixed := strings.TrimSpace(strings.Repeat("移动端 Markdown 适配与排版，检查 narrow screen. ", 3))
	source := "# Overview\n\n## Configuration\n\n### Performance\n\n" + mixed + "\n\n1. First\n   - Nested bullet\n   - Second bullet\n2. Finish\n\n> Quoted text with a `command`\n\n<" + url + ">\n\n|Service|Availability|Throughput|Environment|Owner|\n|---|---|---|---|---|\n|API gateway|99.999%|1234 RPS|Production|Platform|\n\n```go\n" + line + "\n```\n"
	for _, custom := range []bool{false, true} {
		opt := MarkdownOpt{CodeCopyLabel: "Copy code"}
		if custom {
			opt.Paragraph = func(ui.Element, []ui.Span, bool) {}
		}
		var root ui.Element
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", true, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			ui.Column().Style(s.Padding(0, 16), s.Background(theme.Colors.Canvas)).Children(func() { root = Markdown(source, opt) })
		}, 390, 1200)
		defer tt.Close()
		// 1. 各级标题、混排正文、嵌套列表和长链接保留阅读区边界。
		find := func(label string) ui.Rect {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %q", label)
			}
			return r
		}
		for _, label := range []string{"Overview", "Configuration", "Performance", mixed, "First", "Nested bullet", "Finish", url} {
			r := find(label)
			if r.X < 16 || r.X+r.W > 374 {
				t.Fatalf("%q outside reading area: %v", label, r)
			}
		}
		if find("Overview").H <= find("Performance").H || find(mixed).H <= 26 || find(url).H <= 26 || find("Nested bullet").X <= find("First").X || !tt.HasText("command") {
			t.Fatalf("unexpected reading layout: %v", tt.Texts())
		}
		// 2. 表格保留可读列宽，横滑显示末列；代码独立滚动，不移动语言栏。
		service, owner := find("Service"), find("Owner")
		if service.H > 26 || owner.X < 374 {
			t.Fatalf("table cells %v %v", service, owner)
		}
		tt.Scroll(service.Center(), 800, 0)
		if after := find("Owner"); after.X+after.W > 374 || after.X < 16 {
			t.Fatalf("last column after scroll: %v", after)
		}
		code, header := find(line), find("Copy code")
		bottom := root.Bounds().Y + root.Bounds().H - code.Y - code.H
		if code.H != 20 || code.W <= 358 || code.Y-header.Y-header.H > 4.1 || bottom < 12 || bottom > 14 {
			t.Fatalf("custom=%v header=%v code=%v bottom=%v", custom, header, code, bottom)
		}
		tt.Scroll(ui.Point{X: 100, Y: code.Center().Y}, 300, 0)
		if find(line).X >= code.X || find("Copy code") != header {
			t.Fatal("code did not scroll independently")
		}

	}
}

// TestTouchMarkdownImages 验证横图、竖图和超宽图适应带边距的阅读区。
func TestTouchMarkdownImages(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h int
	}{{"landscape", 800, 450}, {"portrait", 480, 960}, {"banner", 1800, 180}} {
		t.Run(tc.name, func(t *testing.T) {
			bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, tc.w, tc.h)))
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				ui.Column().Style(s.Padding(0, 16)).Children(func() {
					Markdown("![photo](source)", MarkdownOpt{Image: func(string) ImageResource { return ImageResource{Source: bitmap, Alt: "bitmap"} }, OnImage: func(string, string, int, ui.Element) {}})
				})
			}, 390, 1000)
			defer tt.Close()
			r, ok := tt.Find("bitmap")
			if !ok || r.W > 358 || r.W <= 0 || abs(int(r.H-r.W*float32(tc.h)/float32(tc.w))) > 1 {
				t.Errorf("%s=%v", tc.name, r)
			}
		})
	}
}

// TestTouchMarkdownInk 验证二级标题笔画与横向表格末端的渐隐提示。
func TestTouchMarkdownInk(t *testing.T) {
	for _, custom := range []bool{false, true} {
		opt := MarkdownOpt{}
		if custom {
			opt.Paragraph = func(ui.Element, []ui.Span, bool) {}
		}
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			theme.Colors.Canvas = s.Hex("#ffffff")
			theme.Colors.Text = s.Hex("#000000")
			ApplyTheme(theme)
			ui.Column().Style(s.Background(theme.Colors.Canvas), s.Padding(0, 16)).Children(func() {
				Markdown("## Mobile 标题\n\n| A | B | C | D |\n|---|---|---|---|\n|"+strings.Repeat("█", 40)+"|B|C|D|", opt)
				ui.Text("Mobile 标题").Label("Regular").Style(s.FontSize(20.25), s.FontWeight(400))
			})
		}, 390, 500)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		img := tt.Image()
		heading, _ := tt.Find("Mobile 标题")
		regular, _ := tt.Find("Regular")
		ink := func(r ui.Rect) int {
			sum := 0
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				for x := 16; x < 200; x++ {
					sum += 255 - int(img.RGBAAt(x, y).R)
				}
			}
			return sum
		}
		if ink(heading) <= ink(regular) {
			t.Fatalf("custom=%v header=%v regular=%v ink=%d/%d", custom, heading, regular, ink(heading), ink(regular))
		}
		cell, _ := tt.Find(strings.Repeat("█", 40))
		y := int(cell.Y + 12)
		t.Logf("heading=%v regular=%v ink=%d/%d fade=%v %v %v cell=%v", heading, regular, ink(heading), ink(regular), img.RGBAAt(345, y), img.RGBAAt(360, y), img.RGBAAt(371, y), cell)
		if int(img.RGBAAt(371, y).R)-int(img.RGBAAt(345, y).R) < 120 {
			t.Fatal("no visible table fade")
		}
	}
}

// TestMarkdownCopyConcentricRadius 验证桌面复制按钮外缘与代码卡边框的真实间距。
func TestMarkdownCopyConcentricRadius(t *testing.T) {
	for _, tc := range []struct {
		style string
		want  float32
	}{{"workbench", 3}, {"floating", 7}} {
		theme, _ := BuildTheme(tc.style, "one", false)
		var frame ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			frame = Markdown("```text\nfirst\n```", MarkdownOpt{CodeCopyLabel: "Copy code"})
		}, 300, 200)
		hoverCodeBlock(t, tt)
		button, _ := tt.Find("Copy code")
		box := frame.Bounds()
		r := theme.Metrics.CodeCopyRadius
		if r != tc.want || r < theme.Metrics.RadiusMin || button.Y-box.Y+r != theme.Metrics.RadiusLarge || box.X+box.W-button.X-button.W+r != theme.Metrics.RadiusLarge {
			t.Errorf("%v frame=%v button=%v r=%g", tc, box, button, r)
		}
		tt.Close()
	}
}

// TestMarkdownReveal 验证流式文本按主题逐步显示，完整文档立即可读。
func TestMarkdownReveal(t *testing.T) {
	for _, stream := range []bool{true, false} {
		theme := OneLight()
		source := "first second third fourth fifth last"
		src := ui.NewSignal("first")
		tt := ui.NewTester(func() { ApplyTheme(theme); Markdown(src, MarkdownOpt{Streaming: stream}) }, 500, 200)
		if !tt.HasText("first") {
			t.Fatal("existing text missing")
		}
		src.Set(source)
		tt.Frame()
		if tt.HasText(source) == stream {
			t.Errorf("stream=%v first=%q", stream, tt.Texts())
		}
		tt.Advance(theme.Motion.Reveal.CatchUp + theme.Motion.Reveal.Fade)
		if !tt.HasText(source) {
			t.Fatal(tt.Texts())
		}
		tt.Close()
	}
}

// TestMarkdownStreamDone 验证完成通知不抢先展开未播完的尾字。
func TestMarkdownStreamDone(t *testing.T) {
	for _, signal := range []bool{true, false} {
		src := ui.NewSignal("first")
		done := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			if signal {
				MarkdownStream(src, done, MarkdownOpt{})
			} else {
				MarkdownStream(src, done.Get, MarkdownOpt{})
			}
		}, 500, 300)
		defer tt.Close()
		tt.Advance(time.Second)
		src.Set("first second third fourth fifth last")
		tt.Frame()
		done.Set(true)
		tt.Frame()
		if tt.HasText(src.Peek()) {
			t.Error("tail appeared all at once")
		}
		tt.Advance(time.Second)
		if !tt.HasText(src.Peek()) {
			t.Fatal(tt.Texts())
		}
	}
}

// TestMarkdownStreamParagraphIdentity 验证反引号和链接闭合后仍在同一可访问段落上追加。
func TestMarkdownStreamParagraphIdentity(t *testing.T) {
	src := ui.NewSignal("正文开头 ")
	done := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		MarkdownStream(src, done, MarkdownOpt{LocalLink: func(string) func() { return nil }})
	}, 390, 844)
	defer tt.Close()
	id := func() uint64 {
		tt.Frame()
		for _, n := range tt.AccessAll() {
			if strings.HasPrefix(n.Name, "正文开头") {
				return n.ID
			}
		}
		t.Fatal(tt.Texts())
		return 0
	}
	first := id()
	for _, r := range "`行内代码` 和 [链接](src/a.go)\n\n- 列表\n\n```go\nvar a int\n```" {
		src.Set(src.Peek() + string(r))
		tt.Advance(40 * time.Millisecond)
		if got := id(); got != first {
			t.Fatalf("%q paragraph %d → %d", src.Peek(), first, got)
		}
	}
	done.Set(true)
	tt.Advance(time.Second)
	if id() != first {
		t.Fatal("replaced on completion")
	}
}

// TestMarkdownExcerptView 验证原生视图能定位长文末尾的段落和代码，追加时不重建。
func TestMarkdownExcerptView(t *testing.T) {
	for _, stream := range []bool{false, true} {
		var view *markdown.ViewElement
		calls := 0
		src := ui.NewSignal(strings.Repeat("Earlier paragraph\n\n", 35) + "Find **target** here\n\n```go\nvar lateCode = 1\n```\n")
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			opt := MarkdownOpt{OnView: func(v *markdown.ViewElement) { view = v; calls++ }}
			ui.List([]int{0}, func(i int) int { return i }, func(int, ui.ListRow) {
				if stream {
					MarkdownStream(src, false, opt)
				} else {
					Markdown(src, opt)
				}
			}).Style(s.Height(s.Fill))
		}, 390, 500)
		defer tt.Close()
		tt.Frame()
		src.Set(src.Peek() + "\nMore")
		tt.Advance(time.Second)
		if view == nil || calls != 1 {
			t.Fatal(stream, calls)
		}
		for _, tc := range []struct{ excerpt, line string }{{"target", "Find target here"}, {"lateCode", "var lateCode = 1"}} {
			r, ok := view.ExcerptBounds(tc.excerpt)
			line, found := tt.Find(tc.line)
			line.Y -= view.Bounds().Y
			if !ok || !found || r.Y < 500 || r.Y < line.Y-1 || r.Y+r.H > line.Y+line.H+1 || r.W <= 0 || r.W >= line.W {
				t.Error(stream, tc, r, ok, line, found)
			}
		}
	}
}

// TestMarkdownTableExcerptBounds 验证表格摘录覆盖单格、同行和跨行。
func TestMarkdownTableExcerptBounds(t *testing.T) {
	for _, thumb := range []bool{false, true} {
		var view *markdown.ViewElement
		var find func(string) (ui.Rect, bool)
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: thumb})
			ApplyTheme(theme)
			ui.Column().Style(s.Padding(24, 16)).Children(func() {
				const source = `Ordinary paragraph

| Key | Value |
| --- | --- |
| **alpha** | beta |
| gamma | delta |`
				Markdown(source, MarkdownOpt{
					OnView:          func(v *markdown.ViewElement) { view = v },
					OnExcerptBounds: func(f func(string) (ui.Rect, bool)) { find = f },
				})
			})
		}, 390, 250)
		if find == nil || view == nil {
			t.Fatal("excerpt lookup missing")
		}
		for _, tc := range []struct{ excerpt, first, last string }{
			{"alpha", "alpha", "alpha"},
			{"alpha beta", "alpha", "beta"},
			{"beta\ngamma", "beta", "gamma"},
			{"Ordinary paragraph", "Ordinary paragraph", "Ordinary paragraph"},
			{"gamma beta", "", ""},
		} {
			t.Run(tc.excerpt, func(t *testing.T) {
				r, ok := find(tc.excerpt)
				if tc.first == "" {
					if ok {
						t.Fatalf("found out-of-order cells at %v", r)
					}
					return
				}
				if !ok || r.Empty() {
					t.Fatalf("excerpt = %v, found = %v", r, ok)
				}
				origin := view.Bounds()
				r.X += origin.X
				r.Y += origin.Y
				for _, name := range []string{tc.first, tc.last} {
					cell, ok := tt.Find(name)
					if !ok || r.X >= cell.X+cell.W || r.X+r.W <= cell.X || r.Y >= cell.Y+cell.H || r.Y+r.H <= cell.Y {
						t.Fatalf("excerpt %v does not overlap %q at %v", r, name, cell)
					}
				}
			})
		}
		tt.Close()
	}
}

// TestMarkdownTableHighlightClip 验证横滚表格只在可视区内高亮。
func TestMarkdownTableHighlightClip(t *testing.T) {
	for _, tc := range []struct {
		excerpt string
		visible bool
	}{{"Visible", true}, {"Hidden target", false}} {
		t.Run(tc.excerpt, func(t *testing.T) {
			alpha := ui.NewSignal(float32(0))
			var reader ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				reader = ui.Column().Style(s.Width(140))
				reader.Children(func() {
					Markdown("| Visible | Hidden target |\n| --- | --- |\n| First column wide enough to fill the reader | Other |", MarkdownOpt{
						Highlight: func() (string, float32) { return tc.excerpt, alpha.Get() },
					})
				})
			}, 420, 180)
			defer tt.Close()
			before := tt.Image()
			alpha.Set(.5)
			tt.Frame()
			after := tt.Image()
			bounds := reader.Bounds()
			changed := false
			for y := range after.Bounds().Dy() {
				for x := range after.Bounds().Dx() {
					if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
						changed = true
						if !bounds.Contains(ui.Point{X: float32(x) + .5, Y: float32(y) + .5}) {
							t.Fatalf("highlight outside reader %v at %d,%d", bounds, x, y)
						}
					}
				}
			}
			if changed != tc.visible {
				t.Fatalf("highlight changed pixels = %v, want %v", changed, tc.visible)
			}
		})
	}
}

// TestMarkdownHighlightOverlay 验证高亮只改变摘录矩形，不替换阅读器和其他段落。
func TestMarkdownHighlightOverlay(t *testing.T) {
	for _, stream := range []bool{false, true} {
		alpha := ui.NewSignal(float32(0))
		var view *markdown.ViewElement
		mounts := 0
		tt := ui.NewTester(func() {
			ApplyTheme(OneLight())
			ui.Column().Style(s.Padding(24, 16)).Children(func() {
				const src = "Unrelated paragraph\n\nFind **target** here\n\nLast paragraph"
				opt := MarkdownOpt{Highlight: func() (string, float32) { return "target", alpha.Get() }, OnView: func(v *markdown.ViewElement) { mounts++; view = v }}
				if stream {
					MarkdownStream(src, true, opt)
				} else {
					Markdown(src, opt)
				}
			})
		}, 390, 250)
		defer tt.Close()
		tt.Advance(time.Second)
		before := tt.Image()
		id := view.ID()
		r, ok := view.ExcerptBounds("target")
		if !ok {
			t.Fatal("target missing")
		}
		r.X += view.Bounds().X
		r.Y += view.Bounds().Y
		for _, v := range []float32{.1, .25, .15, 0} {
			alpha.Set(v)
			tt.Frame()
			im := tt.Image()
			changed := 0
			for y := 0; y < 250; y++ {
				for x := 0; x < 390; x++ {
					if before.RGBAAt(x, y) == im.RGBAAt(x, y) {
						continue
					}
					if !r.Contains(ui.Point{X: float32(x) + .5, Y: float32(y) + .5}) {
						t.Fatalf("outside %v at %d,%d", r, x, y)
					}
					changed++
				}
			}
			if view.ID() != id || mounts != 1 || (changed > 0) != (v > 0) {
				t.Fatal(stream, v, mounts, changed)
			}
		}
	}
}

// TestMarkdownImageFlow 验证图片组的范围、换行、预览、重试、选区和摘录。
func TestMarkdownImageFlow(t *testing.T) {
	const link = "https://example.com"
	const first, second, before, after = "![First](first)", "![Second](second)", "Before this image group", "After this image group"
	for _, test := range []struct {
		name, separator string
		width           int
		sameRow         bool
		stream          bool
		interact        bool
	}{
		{"same line", " ", 420, true, false, false},
		{"soft break", "\n", 420, true, false, false},
		{"separate paragraphs", "\n\n", 420, true, false, true},
		{"separate paragraphs linked", "\n\n", 420, true, false, false},
		{"link with image and text", "\n\n", 420, false, false, false},
		{"link with two images", "\n\n", 450, true, false, false},
		{"wrap", "\n\n", 210, false, false, false},
		{"stream", "\n\n", 420, true, true, false},
		{"text between images", " text in the middle ", 420, false, false, false},
		{"hard break", "  \n", 420, false, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			// 1. 建立带前后正文的图片组，第二张可独立加载和重试。
			prefix := before + "\n\n" + first + test.separator
			suffix := second + "\n\n" + after
			switch test.name {
			case "separate paragraphs linked":
				suffix = "[" + second + "](" + link + ")\n\n" + after
			case "link with image and text":
				suffix = "[" + second + "说明](" + link + ")\n\n" + after
			case "link with two images":
				suffix = "[" + second + " ![Third](third)](" + link + ")\n\n" + after
			}
			text := prefix + suffix
			if test.stream {
				text = prefix
			}
			source := ui.NewSignal(text)
			bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 125, 80)))
			loaded := ui.NewSignal(true)
			clickedOffset, retries := -1, 0
			var find func(string) (ui.Rect, bool)
			var view *markdown.ViewElement
			images := map[string]ui.Element{}
			var gap float32
			tt := ui.NewTester(func() {
				theme := OneLight()
				ApplyTheme(theme)
				gap = theme.Space(2)
				opt := MarkdownOpt{
					Image: func(url string) ImageResource {
						if url == "second" && !loaded.Get() {
							return ImageResource{Error: "Second image failed", Retry: func() { retries++; loaded.Set(true) }}
						}
						return ImageResource{Source: bitmap}
					},
					ImageMounted:    func(_ string, alt string, _ int, image ui.Element) { images[alt] = image },
					OnImage:         func(_ string, _ string, offset int, _ ui.Element) { clickedOffset = offset },
					OnView:          func(v *markdown.ViewElement) { view = v },
					OnExcerptBounds: func(f func(string) (ui.Rect, bool)) { find = f },
				}
				if test.stream {
					MarkdownStream(source, false, opt)
				} else {
					Markdown(source, opt)
				}
			}, float32(test.width), 450)
			defer tt.Close()
			if test.stream {
				for i := range len(suffix) {
					source.Set(prefix + suffix[:i+1])
					tt.Advance(30 * time.Millisecond)
				}
				tt.Advance(time.Second)
			}

			// 2. 验证图片坐标与正文分段。
			var a, b ui.Rect
			if img, ok := images["First"]; ok {
				a = img.Bounds()
			}
			if img, ok := images["Second"]; ok {
				b = img.Bounds()
			} else if info, ok := tt.AccessByRole(ui.RoleImage, "Second"); ok {
				b = info.Bounds
			}
			if a.W != 125 || b.W != 125 {
				t.Fatalf("thumbnails: first=%+v second=%+v", a, b)
			}
			if test.sameRow {
				if a.Y != b.Y || b.X != a.X+a.W+gap {
					t.Fatalf("want adjacent thumbnails; first=%+v second=%+v", a, b)
				}
			} else if a.X != b.X || b.Y < a.Y+a.H {
				t.Fatalf("want separate rows; first=%+v second=%+v", a, b)
			}
			switch test.name {
			case "wrap":
				if got := b.Y - a.Y - a.H; got != gap {
					t.Fatalf("wrapped row gap = %v, want %v", got, gap)
				}
			case "separate paragraphs linked":
				if err := tt.Click("Second"); err != nil || !slices.Equal(tt.OpenedURLs(), []string{link}) || clickedOffset != -1 {
					t.Fatalf("linked image click: %v; opened %v, preview offset %d", err, tt.OpenedURLs(), clickedOffset)
				}
			case "link with image and text":
				if !tt.HasText("说明") {
					t.Fatal(tt.Texts())
				}
			case "link with two images":
				third, ok := tt.AccessByRole(ui.RoleImage, "Third")
				if !ok || third.Bounds.Y != b.Y || third.Bounds.X != b.X+b.W+gap {
					t.Fatalf("want third thumbnail beside the second; second=%+v third=%+v", b, third.Bounds)
				}
			case "text between images":
				middle, ok := tt.Find(test.separator)
				if !ok || middle.Y < a.Y+a.H || middle.Y+middle.H > b.Y {
					t.Fatalf("text between images: %+v (%v), texts=%q", middle, ok, tt.Texts())
				}
			}
			if !test.interact {
				return
			}

			// 3. 点击第二张图打开对应预览；失败后可以独立重试。
			if err := tt.Click("Second"); err != nil || clickedOffset != len(prefix) {
				t.Fatalf("second thumbnail click: %v; offset %d, want %d", err, clickedOffset, len(prefix))
			}
			loaded.Set(false)
			tt.Frame()
			if !tt.HasText("Second image failed") {
				t.Fatal(tt.Texts())
			}
			if err := tt.Click("Retry image"); err != nil || retries != 1 || tt.HasText("Second image failed") {
				t.Fatalf("retry: %v, retries=%d, texts=%q", err, retries, tt.Texts())
			}

			// 4. 横跨图片组选中文字，并定位组前和组后的摘录。
			start, okStart := find(before)
			end, okEnd := find(after)
			origin := view.Bounds()
			if !okStart || !okEnd || start.Y+origin.Y >= a.Y || end.Y+origin.Y < b.Y+b.H {
				t.Fatalf("excerpt positions: %+v (%v), %+v (%v)", start, okStart, end, okEnd)
			}
			pos, _ := tt.Find(before)
			tt.ClickAt(ui.Point{X: pos.X + 2, Y: pos.Y + pos.H/2})
			tt.Command("selectAll")
			tt.Command("copy")
			if copied := tt.Clipboard(); !strings.Contains(copied, before) || !strings.Contains(copied, after) {
				t.Fatalf("copy across images: %q", copied)
			}
		})
	}
}
