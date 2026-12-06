package kit

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"strings"
)

// MarkdownOpt 指定流式显示、共享选区和应用提供的图片及链接行为。
type MarkdownOpt struct {
	Streaming      bool
	ShareSelection bool
	// Paragraph 供调用方在可选择正文上观察输入，不接管框架的选区。
	Paragraph func(ui.Element, []ui.Span, bool)
	// HighlightExcerpt 临时标记首次出现的可见摘录；未命中时标记正文。
	HighlightExcerpt string
	HighlightColor   ui.Color
	highlights       map[int][2]int
	OnLink           func(string)
	// LocalLink 为 Markdown 链接提供应用内打开动作；nil 表示不是可打开的位置。
	LocalLink                func(destination string) func()
	Image                    func(string) ImageResource
	OnImage                  func(url, alt string)
	CopyLabel, CodeCopyLabel string
	footnoteTarget           *int
}

type markdownKey struct{}
type markdownFootnoteKey struct{}

// Markdown 显示可选择的流式 Markdown，支持代码块、任务框和图片。
func Markdown(c *ui.Context, source string, opt MarkdownOpt) ui.Element {
	// 1. 选区归本组件或调用方的可选择容器，不建立文档业务副本。
	if opt.CopyLabel == "" {
		opt.CopyLabel = text(c, "copyMarkdown")
	}
	if opt.CodeCopyLabel == "" {
		opt.CodeCopyLabel = text(c, "copyCode")
	}
	t := GetTheme(c)
	root := ui.Column(c).Radius(0)
	if !opt.ShareSelection {
		root.Selectable()
		root.ContextMenu(func(menu *ui.Menu) {
			menu.EditItems()
			if menu.Item(opt.CopyLabel).Chosen() {
				c.WriteClipboard(source)
			}
		})
	}
	// 2. 缓存框架选项，并按当前主题更新纯样式。
	opt.footnoteTarget = ui.Local(root, markdownFootnoteKey{}, func() int { return -1 })
	options := ui.Local(root, markdownKey{}, func() markdown.Options { return markdown.Options{} })
	options.ShareSelection = true
	options.OnLink = opt.OnLink
	options.Reveal = &markdown.Reveal{Unit: markdown.AtOnce}
	th := markdown.DefaultTheme(c.Theme())
	th.Font = t.Typography.Font
	th.FontSize = t.Typography.BodySize
	th.CodeFont = t.Typography.MonoFont
	th.CodeSize = t.Typography.CodeSize / t.Typography.BodySize
	// 正文用 Prose 14/24、代码用 Code 12/20；块间距 8、紧凑列表项 4、代码块内边距 8，均换算为字号倍数。
	th.LineHeight = t.Space(6) / t.Typography.BodySize
	th.CodeLineHeight = t.Space(5) / t.Typography.CodeSize
	th.BlockSpacing = t.Space(2) / t.Typography.BodySize
	th.ItemSpacing = t.Space(1) / t.Typography.BodySize
	th.CodeBlockPadding = t.Space(2) / t.Typography.BodySize
	th.Text = t.Colors.Text
	th.Muted = t.Colors.Muted
	th.Link = t.Colors.Accent
	th.Rule = t.Colors.BorderVariant
	th.TableBorder = t.Colors.BorderVariant
	th.TableHeader = ui.Transparent
	th.CodeBackground = t.Colors.Hover
	th.CodeBlockBackground = t.Colors.CodeBackground
	th.CodeBlockBorder = t.Colors.BorderVariant
	th.CodeColors = CodeTheme(c)
	options.Theme = th
	options.CodeBlock = func(c *ui.Context, block *markdown.CodeBlockView) {
		frame := ui.Column(c).Radius(t.Metrics.RadiusLarge).Clip().Background(th.CodeBlockBackground).Border(1, th.CodeBlockBorder)
		frame.Children(func() {
			copyInset := t.Space(1)
			ui.Column(c).PaddingEnd(t.Metrics.ControlHeight + copyInset).Children(func() {
				hit, marked := opt.highlights[block.Index]
				if opt.Paragraph == nil && !marked {
					// MyGo 的默认正文按正文字号计算顶部内边距。
					const mygoCodeTopPaddingEm = 0.25
					block.Body(c).Padding(t.Space(2)-th.FontSize*mygoCodeTopPaddingEm, 0, 0, 0)
				} else {
					ui.ScrollHorizontal(c).Padding(t.Space(2)).Children(func() {
						code := strings.TrimSuffix(block.Code(), "\n")
						cache := ui.Local(frame, "code-spans", func() markdownCodeSpans { return markdownCodeSpans{} })
						spans := cache.forBlock(code, block.Language, th.CodeColors)
						if marked {
							spans = highlightSpans(spans, 0, hit, opt.HighlightColor)
						}
						el := t.TextRole(ui.RichText(c, spans...).NoWrap().Shrink(0), TextCode)
						if opt.Paragraph != nil {
							opt.Paragraph(el, spans, true)
						}
					})
				}
			})
			copyButton := frameCopyButton(c, frame, opt.CodeCopyLabel, block.Open, func() { c.WriteClipboard(block.Code()) }).Absolute().Top(copyInset).End(copyInset).Unselectable().Background(t.Colors.CodeBackground)
			if !frame.Hovered() && !copyButton.FocusVisible() {
				copyButton.Opacity(0).PassThrough()
			}
		})
	}
	// 3. 使用原文档节点绘制任务列表、图片和行内代码，不重新解析子片段。
	options.Block = func(c *ui.Context, d *parser.Document, index int) bool {
		if opt.HighlightColor.A != 0 && opt.highlights == nil {
			opt.highlights = markdownMatches(d, opt.HighlightExcerpt)
			if len(opt.highlights) == 0 {
				root.Background(opt.HighlightColor)
			}
		}
		block := d.Block(index)
		if opt.footnoteTarget != nil && block.Parent == *opt.footnoteTarget {
			ui.Box(c).Height(0).ScrollIntoView()
			*opt.footnoteTarget = -1
		}
		if block.Kind == parser.Table || block.Kind == parser.Quote || block.Kind == parser.ThematicBreak {
			markdownBlock(c, d, index, opt)
			return true
		}
		if block.Kind == parser.List {
			for item := range d.Children(index) {
				if d.Block(item).Task != parser.NoTask {
					markdownBlock(c, d, index, opt)
					return true
				}
			}
		}
		if block.Kind == parser.Paragraph || block.Kind == parser.Heading || block.Kind == parser.TableCell {
			if _, ok := opt.highlights[index]; ok || opt.Paragraph != nil {
				markdownBlock(c, d, index, opt)
				return true
			}
			for _, inline := range d.Inlines(index) {
				if inline.Kind == parser.Image || inline.Kind == parser.Code || opt.LocalLink != nil && inline.Kind == parser.Link {
					markdownBlock(c, d, index, opt)
					return true
				}
			}
		}
		return false
	}
	root.Children(func() {
		if opt.Streaming {
			markdown.Stream(c, source, options)
		} else {
			markdown.View(c, source, options)
		}
	})
	return root
}

// markdownMatches 按显示顺序跨段查找，返回各段命中的 UTF-8 字节范围。
func markdownMatches(d *parser.Document, excerpt string) map[int][2]int {
	matches := map[int][2]int{}
	if excerpt == "" {
		return matches
	}
	var text strings.Builder
	type part struct{ index, start, end int }
	var parts []part
	for i := 1; i < d.Len(); i++ {
		var value string
		switch d.Block(i).Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
			value = parser.PlainText(d.Inlines(i))
		case parser.CodeBlock:
			value = strings.TrimSuffix(d.Lines(i), "\n")
		default:
			continue
		}
		if len(parts) > 0 {
			text.WriteString("\n\n")
		}
		start := text.Len()
		text.WriteString(value)
		parts = append(parts, part{i, start, text.Len()})
	}
	start := strings.Index(text.String(), excerpt)
	if start < 0 {
		return matches
	}
	for _, p := range parts {
		lo, hi := max(start, p.start), min(start+len(excerpt), p.end)
		if lo < hi {
			matches[p.index] = [2]int{lo - p.start, hi - p.start}
		}
	}
	return matches
}

// highlightSpans 给与摘录相交的文字加底色，保留每段已有的样式和链接。
func highlightSpans(spans []ui.Span, offset int, hit [2]int, bg ui.Color) []ui.Span {
	var out []ui.Span
	for _, s := range spans {
		v := s.Text
		lo, hi := max(0, hit[0]-offset), min(len(v), hit[1]-offset)
		offset += len(v)
		if lo >= hi {
			out = append(out, s)
			continue
		}
		if lo > 0 {
			s.Text = v[:lo]
			out = append(out, s)
		}
		marked := s
		marked.Text = v[lo:hi]
		marked.Background = bg
		out = append(out, marked)
		if hi < len(v) {
			s.Text = v[hi:]
			out = append(out, s)
		}
	}
	return out
}

// markdownCodeSpans 保留可选择代码段的语法色，原文、语言或配色变化时重新着色。
type markdownCodeSpans struct {
	source, language string
	theme            editor.Theme
	spans            []ui.Span
}

func (s *markdownCodeSpans) forBlock(source, language string, theme *editor.Theme) []ui.Span {
	if s.spans != nil && s.source == source && s.language == language && s.theme == *theme {
		return s.spans
	}
	s.source, s.language, s.theme = source, language, *theme
	s.spans = s.spans[:0]
	lang := editor.LanguageNamed(language)
	if lang == nil || lang.Tokenizer == nil {
		s.spans = append(s.spans, ui.Span{Text: source})
		return s.spans
	}
	var state uint64
	var tokens []editor.Token
	for line := range strings.SplitSeq(source, "\n") {
		if len(s.spans) > 0 {
			s.spans = append(s.spans, ui.Span{Text: "\n"})
		}
		tokens, state = lang.Tokenizer.Tokenize(line, state, tokens[:0])
		start := 0
		for _, token := range tokens {
			span := ui.Span{Text: line[start:token.End], Color: theme.TokenColor(token.Kind), Italic: theme.Tokens[token.Kind].Italic}
			if theme.Tokens[token.Kind].Bold {
				span.Weight = 600
			}
			s.spans = append(s.spans, span)
			start = token.End
		}
		if start < len(line) || len(tokens) == 0 {
			s.spans = append(s.spans, ui.Span{Text: line[start:]})
		}
	}
	return s.spans
}

type markdownPiece struct {
	action func()
	spans  []ui.Span
	link   string
	image  *parser.Inline
	alt    string
	note   int
}

// markdownParagraph 从同一 Document 的 Inline 树读取样式、链接和图片父级。
func markdownParagraph(c *ui.Context, d *parser.Document, index int, opt MarkdownOpt) {
	// 1. 扁平化显示片段时保留父级样式与链接目标。
	t := GetTheme(c)
	inlines := d.Inlines(index)
	pieces := []markdownPiece{}
	resolve := func(dest string) (string, func()) {
		if opt.LocalLink == nil || dest == "" {
			return dest, nil
		}
		action := opt.LocalLink(dest)
		if action == nil && !ui.SafeToOpen(dest) {
			return "", nil
		}
		return dest, action
	}
	var visit func(int, int, ui.Span, string)
	visit = func(start, end int, style ui.Span, link string) {
		for i := start; i < end; {
			in := inlines[i]
			next := in.Next
			if next <= i || next > end {
				next = i + 1
			}
			switch in.Kind {
			case parser.Strong:
				child := style
				child.Weight = 600
				visit(i+1, next, child, link)
			case parser.Emphasis:
				child := style
				child.Italic = true
				visit(i+1, next, child, link)
			case parser.Strikethrough:
				child := style
				child.Strikethrough = true
				visit(i+1, next, child, link)
			case parser.Link:
				visit(i+1, next, style, in.Dest)
			case parser.Image:
				dest, action := resolve(link)
				pieces = append(pieces, markdownPiece{link: dest, action: action, image: &in, alt: parser.PlainText(inlines[i+1 : next])})
			default:
				span := style
				span.Text = in.Text
				note := 0
				switch in.Kind {
				case parser.SoftBreak:
					span.Text = " "
				case parser.LineBreak:
					span.Text = "\n"
				case parser.Code:
					span.Font = t.Typography.MonoFont
					span.Size = t.Typography.CodeSize
					span.Background = t.Colors.Hover
					span.Radius = t.Metrics.Radius
				case parser.FootnoteRef:
					if target, ok := d.Footnote(in.Text); ok {
						note = target
					}
					number := 0
					for j := 1; j <= note; j++ {
						if d.Block(j).Kind == parser.FootnoteDefinition {
							number++
						}
					}
					span.Text = fmt.Sprintf("[%d]", number)
					span.Color = t.Colors.Accent
					span.Size = t.Typography.CaptionSize
					span.BaselineShift = 3
				}
				dest, action := resolve(link)
				if dest != "" {
					span.Color = t.Colors.Accent
				}
				if note == 0 && len(pieces) > 0 && pieces[len(pieces)-1].note == 0 && pieces[len(pieces)-1].image == nil && pieces[len(pieces)-1].link == dest {
					pieces[len(pieces)-1].spans = append(pieces[len(pieces)-1].spans, span)
				} else {
					pieces = append(pieces, markdownPiece{spans: []ui.Span{span}, link: dest, note: note, action: action})
				}
			}
			i = next
		}
	}
	style := ui.Span{Color: t.Colors.Text}
	if d.Block(index).Kind == parser.Heading {
		style.Size = t.Typography.HeadingSize
		style.Weight = 600
	}
	visit(0, len(inlines), style, "")
	if hit, ok := opt.highlights[index]; ok {
		offset := 0
		for i := range pieces {
			spans := pieces[i].spans
			pieces[i].spans = highlightSpans(spans, offset, hit, opt.HighlightColor)
			for _, s := range spans {
				offset += len(s.Text)
			}
		}
	}
	// 2. 同一段的文字保留行内布局；图片另占行且保留外层链接操作。
	for i := 0; i < len(pieces); {
		piece := pieces[i]
		if piece.image != nil {
			resource := ImageResource{Alt: piece.alt}
			if opt.Image != nil {
				resource = opt.Image(piece.image.Dest)
				if resource.Alt == "" {
					resource.Alt = piece.alt
				}
			}
			if piece.link != "" || opt.OnImage != nil {
				button := ui.ButtonBase(c).Label(piece.alt)
				StyleControlFocus(c, button)
				if piece.link != "" {
					button.Role(ui.RoleLink)
				}
				button.Children(func() { Image(c, resource) })
				if button.Clicked() {
					if piece.action != nil {
						piece.action()
					} else if piece.link != "" {
						openMarkdownLink(c, piece.link, opt)
					} else {
						opt.OnImage(piece.image.Dest, resource.Alt)
					}
				}
			} else {
				Image(c, resource)
			}
			i++
			continue
		}
		end := i
		for end < len(pieces) && pieces[end].image == nil {
			end++
		}
		paragraph := ui.RichText(c)
		if opt.Paragraph != nil {
			spans := pieces[i].spans
			if end-i > 1 {
				spans = nil
				for _, piece := range pieces[i:end] {
					spans = append(spans, piece.spans...)
				}
			}
			opt.Paragraph(paragraph, spans, false)
		}
		paragraph.Children(func() {
			for _, part := range pieces[i:end] {
				if part.note > 0 {
					link := ui.Link(c, "", "")
					link.Children(func() { ui.RichText(c, part.spans...) })
					if link.Clicked() && opt.footnoteTarget != nil {
						*opt.footnoteTarget = part.note
					}
				} else if part.link == "" {
					ui.RichText(c, part.spans...)
				} else {
					url := part.link
					if part.action != nil || opt.OnLink != nil || !ui.SafeToOpen(url) {
						url = ""
					}
					var label strings.Builder
					for _, span := range part.spans {
						label.WriteString(span.Text)
					}
					link := ui.Link(c, "", url).Label(label.String()).Cursor(ui.CursorPointer).TextColor(t.Colors.Accent)
					link.Children(func() { ui.RichText(c, part.spans...) })
					if link.Clicked() {
						if part.action != nil {
							part.action()
						} else if opt.OnLink != nil {
							opt.OnLink(part.link)
						}
					}
				}
			}
		})
		i = end
	}
}

// openMarkdownLink 将链接交给调用方或系统安全外链入口。
func openMarkdownLink(c *ui.Context, url string, opt MarkdownOpt) {
	// 1. 只处理明确允许的外链，不执行任意协议。
	if opt.OnLink != nil {
		opt.OnLink(url)
	} else if ui.SafeToOpen(url) {
		c.Services().OpenURL(url)
	}
}

// markdownBlock 在原文档中递归构建任务项的后代，保留引用和脚注解析结果。
func markdownBlock(c *ui.Context, d *parser.Document, index int, opt MarkdownOpt) {
	// 1. 容器保留原节点关系，叶子直接使用已解析内容。
	t := GetTheme(c)
	block := d.Block(index)
	switch block.Kind {
	case parser.Paragraph, parser.Heading, parser.TableCell:
		markdownParagraph(c, d, index, opt)
	case parser.List:
		ui.Column(c).Role(ui.RoleList).Gap(t.Space(1)).Children(func() {
			number := block.Number
			for item := range d.Children(index) {
				task := d.Block(item).Task
				ui.Row(c).Role(ui.RoleListItem).Gap(t.Space(2)).Children(func() {
					if task != parser.NoTask {
						box := ui.Box(c).Size(checkBoxSize, checkBoxSize).Margin(t.Space(1), 0, 0, 0).Radius(t.Metrics.Radius).Role(ui.RoleCheckBox).Checked(task == parser.Checked).Label(text(c, "task")).Border(1, t.Colors.Muted)
						if task == parser.Checked {
							box.Background(t.Colors.Accent).Draw(func(p *ui.Painter, r ui.Rect) { checkMark(p, r, t.Colors.AccentText) })
						}
					} else {
						marker := "•"
						if block.Ordered {
							marker = fmt.Sprintf("%d.", number)
						}
						ui.Text(c, marker).TextColor(t.Colors.Muted)
					}
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						for child := range d.Children(item) {
							markdownBlock(c, d, child, opt)
						}
					})
				})
				number++
			}
		})
	case parser.CodeBlock:
		// 2. 代码文字不含文档引用，交给框架保留高亮和复制。
		code := d.Lines(index)
		longest, run := 0, 0
		for _, r := range code {
			if r == '`' {
				run++
				longest = max(longest, run)
			} else {
				run = 0
			}
		}
		fence := strings.Repeat("`", max(3, longest+1))
		text := fence + block.Language() + "\n" + code
		if !opt.Streaming || !block.Open {
			text += fence
		}
		nested := opt
		if hit, ok := opt.highlights[index]; ok {
			nested.HighlightExcerpt = code[hit[0]:hit[1]]
			nested.highlights = nil
		} else {
			nested.HighlightColor = ui.Transparent
			nested.highlights = nil
		}
		nested.ShareSelection = true
		nested.Streaming = opt.Streaming && block.Open
		Markdown(c, text, nested)
	case parser.Quote:
		MarkdownQuote(c, func() {
			for child := range d.Children(index) {
				markdownBlock(c, d, child, opt)
			}
		})
	case parser.ThematicBreak:
		ContentDivider(c, DividerHorizontal)
	case parser.HTMLBlock, parser.MathBlock:
		t.TextRole(ui.Text(c, d.Lines(index)), TextCode)
	case parser.Table:
		widths := make([]float32, len(block.Align))
		for row := range d.Children(index) {
			col := 0
			for cell := range d.Children(row) {
				if col < len(widths) {
					weight := 400
					if d.Block(row).Header {
						weight = 600
					}
					w, _ := c.MeasureText(0, ui.Span{Text: parser.PlainText(d.Inlines(cell)), Size: t.Typography.BodySize, Weight: weight})
					widths[col] = max(widths[col], min(360, w)+24)
				}
				col++
			}
		}
		ui.ScrollHorizontal(c).Children(func() {
			WithListSeparators(c, ui.Column(c).Gap(0).Shrink(0).Border(1, t.Colors.BorderVariant).Clip().Role(ui.RoleTable)).Children(func() {
				for row := range d.Children(index) {
					line := WithListSeparators(c, ui.Row(c).Gap(0).Role(ui.RoleRow))
					if d.Block(row).Header {
						line.FontWeight(600)
					}
					line.Children(func() {
						col := 0
						for cell := range d.Children(row) {
							role := ui.RoleCell
							if d.Block(row).Header {
								role = ui.RoleColumnHeader
							}
							box := ui.Column(c).Width(widths[col]).Padding(t.Space(1), t.Space(2)).Role(role)
							box.Children(func() { markdownParagraph(c, d, cell, opt) })
							col++
						}
					})
				}
			})
		})
	default:
		for child := range d.Children(index) {
			markdownBlock(c, d, child, opt)
		}
	}
}

// MarkdownQuote 用 Markdown 引用的竖线和缩进排布正文，也用于原文摘录。
func MarkdownQuote(c *ui.Context, body func()) {
	const quoteRuleWidth = 2
	t := GetTheme(c)
	ui.Row(c).Gap(0).Children(func() {
		Divider(c, DividerVertical).Width(quoteRuleWidth)
		ui.Column(c).Grow(1).MinWidth(0).PaddingStart(t.Space(3)).Children(body)
	})
}
