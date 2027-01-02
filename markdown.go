package kit

import (
	"fmt"
	"reflect"
	"strings"

	mygostyle "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/VaalaCat/mygo/ui/editor"
	"github.com/VaalaCat/mygo/ui/markdown"
	"github.com/VaalaCat/mygo/ui/markdown/parser"
)

// MarkdownOpt 指定流式显示、共享选区和应用提供的图片及链接行为。
type MarkdownOpt struct {
	// OnView 在创建原生阅读器时交付视图，排版后可用 ExcerptBounds 查询摘录相对阅读器的局部坐标。
	OnView func(*markdown.ViewElement)
	// OnExcerptBounds 交付正文和表格共用的摘录查询，坐标以原生阅读器为原点。
	OnExcerptBounds func(find func(excerpt string) (ui.Rect, bool))
	Embedded        bool // 工具详情已有外框，省略独立阅读器装饰。
	Streaming       bool
	ShareSelection  bool
	// Paragraph 供调用方在可选择正文上观察输入，不接管框架的选区。
	Paragraph func(ui.Element, []ui.Span, bool)
	// Highlight 返回当前摘录与强调色透明度，变化时仅重绘命中矩形。
	Highlight func() (excerpt string, alpha float32)
	OnLink    func(string)
	OnTask    func(line int, checked bool)
	LinkMenu  func(m *ui.Menu, url string)
	Preview   func(dest string) func(tip ui.Element)
	// LocalLink 为 Markdown 链接提供应用内打开动作；nil 表示不是可打开的位置。
	LocalLink func(destination string) func()
	// Image 读取指定地址的资源；读取的信号变化时只更新该图片。
	Image func(string) ImageResource
	// ImageMounted 提供真实的图片控件及其源码位置。
	ImageMounted func(url, alt string, offset int, image ui.Element)
	// OnImage 接收被点击的图片及其源码位置。
	OnImage                  func(url, alt string, offset int, image ui.Element)
	CopyLabel, CodeCopyLabel string
	footnotes                map[int]ui.Element
}

// documentText 读取静态源码或绑定的文档内容。
func documentText[V ui.StringValue](source V) string {
	// 1. 信号和计算值在调用处建立依赖。
	switch v := any(source).(type) {
	case func() string:
		return v()
	case interface{ Get() string }:
		return v.Get()
	}
	return reflect.ValueOf(source).String()
}

// Markdown 显示可选择的流式 Markdown，支持代码块、任务框和图片。
func Markdown[V ui.StringValue](source V, opt MarkdownOpt) ui.Element {
	return markdownView(source, !opt.Streaming, opt)
}

// MarkdownStream 持续显示追加的正文，完成时保留同一视图，让未显示的尾字继续渐显。
func MarkdownStream[V ui.StringValue, D ui.BoolValue](source V, done D, opt MarkdownOpt) ui.Element {
	opt.Streaming = true
	return markdownView(source, done, opt)
}

func markdownView[V ui.StringValue, D ui.BoolValue](source V, done D, opt MarkdownOpt) ui.Element {
	// 1. 选区归本组件或调用方的可选择容器，不建立文档业务副本。
	c := ui.Current()
	if opt.CopyLabel == "" {
		opt.CopyLabel = text("copyMarkdown")
	}
	if opt.CodeCopyLabel == "" {
		opt.CodeCopyLabel = text("copyCode")
	}
	t := GetTheme()
	root := ui.Column().Style(mygostyle.Radius(0))
	if !opt.ShareSelection {
		root.Selectable()
		root.ContextMenu(func(menu *ui.Menu) {
			menu.EditItems()
			menu.Item(opt.CopyLabel).OnClick(func() {
				c.WriteClipboard(documentText(source))
			})
		})
	}
	// 2. 交给原生视图跟踪流式正文和链接。
	opt.footnotes = map[int]ui.Element{}
	customBlockTexts := map[ui.Element][]ui.Element{}
	options := &markdown.Options{ShareSelection: true, LinkMenu: opt.LinkMenu, Preview: opt.Preview, OnTask: opt.OnTask}
	options.OnLink = func(dest string) bool {
		if opt.LocalLink != nil {
			if open := opt.LocalLink(dest); open != nil {
				open()
				return true
			}
		}
		if strings.HasPrefix(dest, "#") {
			return false
		}
		if opt.OnLink != nil {
			opt.OnLink(dest)
			return true
		}
		return false
	}
	options.Reveal = &t.Motion.Reveal
	th := markdown.DefaultTheme(ui.Untrack(c.Theme))
	th.Font = t.Typography.Font
	th.FontSize = t.Typography.BodySize
	th.CodeFont = t.Typography.MonoFont
	th.CodeSize = t.Typography.CodeSize / t.Typography.BodySize
	// 正文与代码的行高换算为字号倍数。
	th.LineHeight = t.Typography.ProseLineHeight / t.Typography.BodySize
	th.CodeLineHeight = t.Typography.CodeLineHeight / t.Typography.CodeSize
	th.BlockSpacing = t.Space(2) / t.Typography.BodySize
	th.ItemSpacing = t.Space(1) / t.Typography.BodySize
	codeInset := t.Metrics.CodeInset
	th.CodeBlockPadding = codeInset / t.Typography.BodySize
	th.Text = t.Colors.Text
	th.Muted = t.Colors.TextSecondary
	th.Link = t.Colors.Accent
	th.Rule = t.Colors.BorderVariant
	th.TableBorder = t.Colors.BorderVariant
	th.TableHeader = mygostyle.Transparent
	th.InlineCodeSize = th.CodeSize
	th.Code = t.Colors.Text
	th.QuoteBar = t.Colors.Border
	th.QuoteBarWidth = 2
	th.QuoteText = t.Colors.TextSecondary
	th.Checkbox = t.Colors.Accent
	if t.Touch {
		for i := range th.Headings {
			h := t.Typography.Headings[min(i, 2)]
			th.Headings[i] = markdown.HeadingStyle{Size: h.Size / th.FontSize, Weight: h.Weight, Color: t.Colors.Text, Top: th.BlockSpacing, Bottom: th.BlockSpacing}
		}
	}
	th.CodeBackground = t.Colors.Hover
	th.CodeBlockBackground = t.Colors.CodeSurface
	th.CodeBlockBorder = t.Colors.BorderVariant
	colors := CodeTheme()
	th.CodeColors = &markdown.CodeColors{Text: colors.Text}
	for i, token := range colors.Tokens {
		th.CodeColors.Tokens[i] = markdown.TokenStyle{Color: token.Color, Bold: token.Bold, Italic: token.Italic}
	}

	options.Theme = th
	options.CodeBlock = func(block *markdown.CodeBlockView) {
		c := ui.Current()
		frame := ui.Column().Style(mygostyle.Radius(t.Metrics.RadiusLarge), mygostyle.Overflow(mygostyle.Clip), mygostyle.Background(th.CodeBlockBackground), mygostyle.BorderWidth(1), mygostyle.BorderColor(th.CodeBlockBorder))
		if opt.Embedded {
			frame.Style(mygostyle.Background(mygostyle.Transparent), mygostyle.BorderWidth(0), mygostyle.Radius(0), mygostyle.MinHeight(t.IconButtonStyle(IconButtonInline).Target))
		} else if t.Touch {
			frame.Style(mygostyle.BorderWidth(0))
		}
		frame.Children(func() {
			copyInset := t.Space(1)
			copyCode := func() { c.WriteClipboard(block.Code()) }
			end := t.IconButtonStyle(IconButtonInline).Target + copyInset
			if t.Touch && !opt.Embedded {
				end = 0
				ui.Row().Style(mygostyle.Height(t.Metrics.FrameHeaderHeight), mygostyle.PaddingStart(t.Space(3)), mygostyle.PaddingEnd(frameHeaderCopyInset(t)), mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true)).Unselectable().Children(func() {
					t.TextRole(ui.Text(block.Language).Style(mygostyle.Grow(1), mygostyle.SingleLine(true), mygostyle.MinWidth(0), mygostyle.Ellipsis("…")), TextCodeLabel).Style(mygostyle.TextColor(t.Colors.TextSecondary))
					frameCopyButton(opt.CodeCopyLabel, block.Open, copyCode)
				})
			}
			ui.Column().Style(mygostyle.PaddingEnd(end)).Children(func() {

				if opt.Paragraph == nil {
					// MyGo 的默认正文按正文字号计算顶部内边距。
					const mygoCodeTopPaddingEm = 0.25
					body := block.Body()
					body.Style(mygostyle.Padding(max(0, t.Metrics.CodeTopInset-th.FontSize*mygoCodeTopPaddingEm), 0, 0, 0), mygostyle.TabSize(4))
				} else {
					top := t.Metrics.CodeTopInset
					ui.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX), mygostyle.Padding(top, codeInset, codeInset)).Children(func() {
						ui.Dynamic(func() {
							code := strings.TrimSuffix(block.Code(), "\n")
							spans := markdownCodeSpans(code, block.Language, colors)
							el := t.TextRole(ui.Spans(spans).Style(mygostyle.NoWrap(true), mygostyle.NoShrink(true), mygostyle.TabSize(4)), TextCode)
							if opt.Paragraph != nil {
								opt.Paragraph(el, spans, true)
							}
						})
					})
				}
			})
			if opt.Embedded {
				frameCopyButton(opt.CodeCopyLabel, block.Open, copyCode).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.InsetEnd(0)).Unselectable()
				return
			}
			if t.Touch {
				return
			}
			copyButton := frameCopyButton(opt.CodeCopyLabel, block.Open, copyCode, t.Metrics.CodeCopyRadius).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(copyInset), mygostyle.InsetEnd(copyInset), mygostyle.Background(t.Colors.CodeSurface)).Unselectable()
			RevealListRowActions(frame, copyButton)
		})
	}
	// 3. 自绘表格和带图段落；连续纯图片段落共用一个块。
	options.BlockGroup = markdownImageGroupLast
	options.Block = func(d *parser.Document, index int) bool {
		block := d.Block(index)
		if block.Parent >= 0 && d.Block(block.Parent).Kind == parser.FootnoteDefinition {
			opt.footnotes[block.Parent] = ui.Box().Style(mygostyle.Height(0))
		}
		if block.Kind == parser.Table {
			table, elements := markdownTable(d, index, opt)
			customBlockTexts[table] = elements
			ui.OnCleanup(func() { delete(customBlockTexts, table) })
			return true
		}
		if block.Kind == parser.Paragraph {
			for _, in := range d.Inlines(index) {
				if in.Kind == parser.Image {
					markdownParagraph(d, index, markdownImageGroupLast(d, index), opt, func(el ui.Element) {
						customBlockTexts[el] = []ui.Element{el}
						ui.OnCleanup(func() { delete(customBlockTexts, el) })
					})
					return true
				}
			}
		}

		return false
	}
	root.Children(func() {
		var view *markdown.ViewElement
		if opt.Streaming {
			view = markdown.Stream(source, done, options)
		} else {
			view = markdown.View(source, options)
		}
		if opt.OnView != nil {
			opt.OnView(view)
		}
		findExcerpt := func(excerpt string) (bounds, clip ui.Rect, found bool) {
			// 1. 合并原生正文和自绘段落、表格按显示顺序找到的摘录。
			bounds, found = view.ExcerptBounds(excerpt)
			origin := view.Bounds()
			clip = origin
			for block, elements := range customBlockTexts {
				if r, ok := ui.TextSequenceBounds(elements, excerpt); ok {
					r.X -= origin.X
					r.Y -= origin.Y
					if !found || r.Y < bounds.Y || r.Y == bounds.Y && r.X < bounds.X {
						bounds, clip, found = r, block.Bounds().Intersect(origin), true
					}
				}
			}
			return bounds, clip, found
		}
		if opt.OnExcerptBounds != nil {
			opt.OnExcerptBounds(func(excerpt string) (ui.Rect, bool) {
				bounds, _, found := findExcerpt(excerpt)
				return bounds, found
			})
		}
		if opt.Highlight == nil {
			return
		}
		ui.Effect(func() { opt.Highlight(); view.Repaint() })
		view.DrawOver(func(p *ui.Painter, b ui.Rect) {
			excerpt, alpha := opt.Highlight()
			if alpha <= 0 || excerpt == "" {
				return
			}
			r, clip, ok := findExcerpt(excerpt)
			if !ok {
				return
			}
			r.X += b.X
			r.Y += b.Y
			if !r.Intersect(clip).Empty() {
				p.Clip(clip, 0, func() { p.Fill(r, t.Colors.Accent.Alpha(alpha), t.Space(1)) })
			}
		})
	})
	return root
}

// markdownCodeSpans 按语言给可选择的代码着色。
func markdownCodeSpans(source, language string, theme *editor.Theme) []ui.Span {
	// 1. 按行保留分词状态与换行。
	var spans []ui.Span
	lang := editor.LanguageNamed(language)
	if lang == nil || lang.Tokenizer == nil {
		spans = append(spans, ui.Span{Text: source})
		return spans
	}
	var state uint64
	var tokens []editor.Token
	for line := range strings.SplitSeq(source, "\n") {
		if len(spans) > 0 {
			spans = append(spans, ui.Span{Text: "\n"})
		}
		tokens, state = lang.Tokenizer.Tokenize(line, state, tokens[:0])
		start := 0
		for _, token := range tokens {
			span := ui.Span{Text: line[start:token.End], Style: mygostyle.Of(mygostyle.TextColor(theme.TokenColor(token.Kind)), mygostyle.Italic(theme.Tokens[token.Kind].Italic))}
			if theme.Tokens[token.Kind].Bold {
				span.Style = mygostyle.Of(span.Style, mygostyle.FontWeight(600))
			}
			spans = append(spans, span)
			start = token.End
		}
		if start < len(line) || len(tokens) == 0 {
			spans = append(spans, ui.Span{Text: line[start:]})
		}
	}
	return spans
}

// markdownImageGroupLast 返回连续纯图片段落的最后一个同级块。
func markdownImageGroupLast(d *parser.Document, index int) int {
	// 1. 从当前段落起检查相邻块，遇到非纯图片段落就结束。
	last := index
	if d.Block(index).Kind != parser.Paragraph {
		return last
	}
	inlines := d.Inlines(index)
	if !isMarkdownImageParagraph(inlines, 0, len(inlines)) {
		return last
	}
	limit := d.Block(d.Block(index).Parent).Next
	for next := d.Block(index).Next; next < limit; next = d.Block(next).Next {
		if d.Block(next).Kind != parser.Paragraph {
			break
		}
		inlines := d.Inlines(next)
		if !isMarkdownImageParagraph(inlines, 0, len(inlines)) {
			break
		}
		last = next
	}
	return last
}

// isMarkdownImageParagraph 是否只有图片、链接包裹的图片和可折叠空白？
func isMarkdownImageParagraph(inlines []parser.Inline, start, end int) bool {
	// 1. 跳过图片的替代文本，链接则检查其显示内容。
	hasImage := false
	for i := start; i < end; {
		in := inlines[i]
		switch in.Kind {
		case parser.Image:
			hasImage = true
			i = in.Next
		case parser.Link:
			if !isMarkdownImageParagraph(inlines, i+1, in.Next) {
				return false
			}
			hasImage = true
			i = in.Next
		default:
			if !isMarkdownImageSeparator(in) {
				return false
			}
			i++
		}
	}
	return hasImage
}

// isMarkdownImageSeparator 是否是在相邻图片间可折叠的空白？
func isMarkdownImageSeparator(in parser.Inline) bool {
	// 1. 只折叠普通空白和软换行，保留显式硬换行。
	return in.Kind == parser.SoftBreak || in.Kind == parser.Text && strings.TrimSpace(in.Text) == ""
}

type markdownPiece struct {
	action         func()
	spans          []ui.Span
	link           string
	image          *parser.Inline
	alt            string
	note           int
	imageSeparator bool
}

// markdownParagraph 从同一 Document 的 Inline 树读取样式、链接和图片父级。
func markdownParagraph(d *parser.Document, index, last int, opt MarkdownOpt, onText func(ui.Element)) {
	// 1. 扁平化显示片段时保留父级样式与链接目标。
	t := GetTheme()
	pieces := []markdownPiece{}
	resolve := func(dest string) (string, func()) {
		if opt.LocalLink == nil || dest == "" {
			return dest, nil
		}
		action := opt.LocalLink(dest)
		if action == nil && opt.OnLink == nil && !ui.SafeToOpen(dest) {
			return "", nil
		}
		return dest, action
	}
	var visit func([]parser.Inline, int, int, ui.Span, string)
	visit = func(inlines []parser.Inline, start, end int, style ui.Span, link string) {
		for i := start; i < end; {
			in := inlines[i]
			next := in.Next
			if next <= i || next > end {
				next = i + 1
			}
			switch in.Kind {
			case parser.Strong:
				child := style
				child.Style = mygostyle.Of(child.Style, mygostyle.FontWeight(600))
				visit(inlines, i+1, next, child, link)
			case parser.Emphasis:
				child := style
				child.Style = mygostyle.Of(child.Style, mygostyle.Italic(true))
				visit(inlines, i+1, next, child, link)
			case parser.Strikethrough:
				child := style
				child.Style = mygostyle.Of(child.Style, mygostyle.Strikethrough(true))
				visit(inlines, i+1, next, child, link)
			case parser.Link:
				visit(inlines, i+1, next, style, in.Dest)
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
					span.Style = mygostyle.Of(span.Style, mygostyle.Font(t.Typography.MonoFont))
					span.Style = mygostyle.Of(span.Style, mygostyle.FontSize(t.Typography.CodeSize))
					span.Style = mygostyle.Of(span.Style, mygostyle.Background(t.Colors.Hover))
					span.Style = mygostyle.Of(span.Style, mygostyle.Radius(t.Metrics.Radius))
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
					span.Style = mygostyle.Of(span.Style, mygostyle.TextColor(t.Colors.Accent))
					span.Style = mygostyle.Of(span.Style, mygostyle.FontSize(t.Typography.CaptionSize))
					span.Style = mygostyle.Of(span.Style, mygostyle.BaselineShift(3))
				}
				dest, action := resolve(link)
				if dest != "" {
					span.Style = mygostyle.Of(span.Style, mygostyle.TextColor(t.Colors.Accent))
				}
				separator := isMarkdownImageSeparator(in)
				if note == 0 && len(pieces) > 0 && pieces[len(pieces)-1].note == 0 && pieces[len(pieces)-1].image == nil && pieces[len(pieces)-1].link == dest {
					pieces[len(pieces)-1].spans = append(pieces[len(pieces)-1].spans, span)
					pieces[len(pieces)-1].imageSeparator = pieces[len(pieces)-1].imageSeparator && separator
				} else {
					pieces = append(pieces, markdownPiece{spans: []ui.Span{span}, link: dest, note: note, action: action, imageSeparator: separator})
				}
			}
			i = next
		}
	}
	style := ui.Span{Style: mygostyle.TextColor(t.Colors.Text)}
	if d.Block(index).Kind == parser.Heading {
		spec := t.Typography.Headings[min(2, d.Block(index).Level-1)]
		if !t.Touch {
			h := markdown.DefaultTheme(ui.Current().Theme()).Headings[d.Block(index).Level-1]
			spec.Size, spec.Weight = t.Typography.BodySize*h.Size, h.Weight
		}
		style.Style = mygostyle.Of(style.Style, mygostyle.FontSize(spec.Size), mygostyle.FontWeight(spec.Weight))
	}
	for j := index; j <= last; j = d.Block(j).Next {
		inlines := d.Inlines(j)
		visit(inlines, 0, len(inlines), style, "")
	}
	// 2. 只折叠两张图之间的空白，把其余文字按原顺序交给富文本。
	for i := 0; i < len(pieces); {
		if pieces[i].image != nil {
			end := i + 1
			for j := end; j < len(pieces); j++ {
				if pieces[j].image != nil {
					end = j + 1
				} else if !pieces[j].imageSeparator {
					break
				}
			}
			if end == i+1 {
				markdownImage(pieces[i], opt)
			} else {
				ui.Row().Style(mygostyle.Wrap(true), mygostyle.Align(mygostyle.Start), mygostyle.Gap(t.Space(2))).Children(func() {
					for _, piece := range pieces[i:end] {
						if piece.image != nil {
							markdownImage(piece, opt)
						}
					}
				})
			}
			i = end
			continue
		}
		end := i
		for end < len(pieces) && pieces[end].image == nil {
			end++
		}
		paragraph := ui.RichText(func() {
			for _, part := range pieces[i:end] {
				run := ui.Spans(part.spans)
				if part.note > 0 {
					run.Role(ui.RoleLink).Focusable().OnClick(func() { opt.footnotes[part.note].ScrollIntoView(ui.ScrollIntoViewOptions{}) })
					continue
				}
				if part.link != "" {
					var label strings.Builder
					for _, span := range part.spans {
						label.WriteString(span.Text)
					}
					run.Role(ui.RoleLink).Focusable().Label(label.String()).Style(mygostyle.Cursor(mygostyle.CursorPointer)).OnClick(func() {
						if part.action != nil {
							part.action()
						} else {
							openMarkdownLink(part.link, opt)
						}
					})
					markdownLinkDetails(run, part.link, opt)
				}
			}
		})
		if onText != nil {
			onText(paragraph)
		}
		if block := d.Block(index); block.Kind == parser.Heading {
			paragraph.Role(ui.RoleHeading).Level(block.Level)
			if t.Touch {
				t.TextRole(paragraph, TextHeading1+TextRole(min(2, block.Level-1)))
			} else {
				h := markdown.DefaultTheme(ui.Current().Theme()).Headings[block.Level-1]
				paragraph.Style(mygostyle.FontSize(t.Typography.BodySize*h.Size), mygostyle.FontWeight(h.Weight))
			}
		}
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

		i = end
	}
}

// markdownImage 显示单张缩略图，并绑定外层链接或图片预览。
func markdownImage(piece markdownPiece, opt MarkdownOpt) {
	// 1. 独立读取图片资源和更新当前缩略图。
	displayedImageAlt := piece.alt
	var displayedImage ui.Element
	resource := ui.NewMemoFunc(func() ImageResource {
		img := ImageResource{}
		if opt.Image != nil {
			img = opt.Image(piece.image.Dest)
		}
		if img.Alt == "" {
			img.Alt = piece.alt
		}
		return img
	}, nil)
	renderImage := func() {
		ui.Dynamic(func() {
			resource := resource.Get()
			displayedImage = renderImageResource(resource, true)
			displayedImageAlt = resource.Alt
			if opt.ImageMounted != nil && resource.Source != nil && piece.link == "" {
				opt.ImageMounted(piece.image.Dest, displayedImageAlt, piece.image.Start, displayedImage)
			}
		})
	}
	// 2. 有外层链接时先打开链接，否则打开图片预览。
	if piece.link != "" || opt.OnImage != nil {
		button := ui.ButtonBase().Label(piece.alt)
		// 已加载图片的按钮贴合缩略图，加载和失败时沿用原来的占位布局。
		button.Style(mygostyle.When(func() bool { return resource.Get().Source != nil }, mygostyle.AlignSelf(mygostyle.Start), mygostyle.MaxWidth(mygostyle.Percent(100)), mygostyle.Padding(0)))
		StyleControlFocus(button)
		if piece.link != "" {
			button.Role(ui.RoleLink)
			markdownLinkDetails(button, piece.link, opt)
		}
		button.Children(renderImage)
		button.OnClick(func() {
			if piece.action != nil {
				piece.action()
			} else if piece.link != "" {
				openMarkdownLink(piece.link, opt)
			} else {
				opt.OnImage(piece.image.Dest, displayedImageAlt, piece.image.Start, displayedImage)
			}
		})
	} else {
		renderImage()
	}
}

// markdownLinkDetails 为自绘段落和图片绑定链接菜单与预览。
func markdownLinkDetails(el ui.Element, url string, opt MarkdownOpt) {
	// 1. 菜单和预览都在触发时读取链接目标。
	if opt.LinkMenu != nil && !strings.HasPrefix(url, "#") {
		el.ContextMenu(func(m *ui.Menu) { opt.LinkMenu(m, url) })
	}
	if opt.Preview != nil {
		ui.TooltipBase(el, url, func(tip ui.Element) {
			if fill := opt.Preview(url); fill != nil {
				fill(tip)
			}
		})
	}
}

// openMarkdownLink 将链接交给调用方或系统安全外链入口。
func openMarkdownLink(url string, opt MarkdownOpt) {
	// 1. 只处理明确允许的外链，不执行任意协议。
	c := ui.Current()
	if opt.OnLink != nil {
		opt.OnLink(url)
	} else if ui.SafeToOpen(url) {
		c.OpenURL(url)
	}
}

// markdownTable 绘制横向滚动表格并按行收集单元格文字。
func markdownTable(d *parser.Document, index int, opt MarkdownOpt) (ui.Element, []ui.Element) {
	// 1. 测量各列宽度。
	t := GetTheme()
	block := d.Block(index)
	widths := make([]float32, len(block.Align))
	for row := range d.Children(index) {
		col := 0
		for cell := range d.Children(row) {
			if col < len(widths) {
				weight := 400
				if d.Block(row).Header {
					weight = 600
				}
				w := ui.ShapeText(parser.PlainText(d.Inlines(cell)), mygostyle.Of(mygostyle.FontSize(t.Typography.BodySize), mygostyle.FontWeight(mygostyle.Weight(weight))), 0).Width
				widths[col] = max(widths[col], min(360, w)+24)
			}
			col++
		}
	}
	// 2. 绘制带横向滚动的表格。
	scroll := ui.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX))
	border := mygostyle.Of(mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Colors.BorderVariant))
	if t.Touch {
		scroll.Style(border, mygostyle.Background(t.Colors.Inset), mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Radius(t.Metrics.Radius), mygostyle.Margin(0, 0, t.Space(1), 0))
		// 右侧仍有列时提示可横滑，滚至末列后不遮挡单元格。
		offset := ui.NewScrollState()
		scroll.TrackScroll(offset)
		more := ui.NewMemo(func() bool { return offset.X() < offset.MaxX() })
		ui.Effect(func() { more.Get(); scroll.Repaint() })
		fade := ui.LinearGradient{From: t.Colors.Inset.Alpha(0), To: t.Colors.Inset, Angle: 90}
		scroll.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !more.Peek() {
				return
			}
			width := min(t.Space(6), r.W)
			inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
			p.Clip(inner, t.Metrics.Radius-1, func() {
				p.FillGradient(ui.Rect{X: inner.X + inner.W - width, Y: inner.Y, W: width, H: inner.H}, fade, 0)
			})
		})
	}
	// 3. 按行绘制各单元格并收集文字。
	var elements []ui.Element
	scroll.Children(func() {
		table := ui.Column().Style(mygostyle.Gap(0), mygostyle.NoShrink(true), mygostyle.Overflow(mygostyle.Clip)).Role(ui.RoleTable)
		if !t.Touch {
			table.Style(border)
		}
		WithListSeparators(table).Children(func() {
			for row := range d.Children(index) {
				line := WithListSeparators(ui.Row().Style(mygostyle.Gap(0)).Role(ui.RoleRow))
				if d.Block(row).Header {
					line.Style(mygostyle.FontWeight(600))
				}
				line.Children(func() {
					col := 0
					for cell := range d.Children(row) {
						role := ui.RoleCell
						if d.Block(row).Header {
							role = ui.RoleColumnHeader
						}
						box := ui.Column().Style(mygostyle.Width(widths[col]), mygostyle.Padding(t.Space(1), t.Space(2))).Role(role)
						box.Children(func() {
							markdownParagraph(d, cell, cell, opt, func(el ui.Element) { elements = append(elements, el) })
						})
						col++
					}
				})
			}
		})
	})
	return scroll, elements
}

// MarkdownQuote 用 Markdown 引用的竖线和缩进排布正文，也用于原文摘录。
func MarkdownQuote(body func()) {
	const quoteRuleWidth = 2
	t := GetTheme()
	quote := ui.Row().Style(mygostyle.Gap(0))

	quote.Children(func() {
		Divider(DividerVertical).Style(mygostyle.Width(quoteRuleWidth))
		ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.PaddingStart(t.Space(3))).Children(body)
	})
}
