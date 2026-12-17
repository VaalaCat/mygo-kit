package kit

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/transfer"
	"github.com/VaalaCat/mygo/ui"
)

// JSONHeightMode 决定 JSON 视图高度由正文还是父容器分配。
type JSONHeightMode uint8

const (
	JSONFit JSONHeightMode = iota
	JSONFill
)

// JSONOpt 设置源码阅读方式；默认长行横向滚动，展开根节点和下一层容器。
type JSONOpt struct {
	Title, CopyLabel   string
	Embedded           bool // 嵌入已有正文时不再绘制外框或内边距。
	HeightMode         JSONHeightMode
	MaxHeight          float32
	DefaultExpandDepth int
	StringPreviewLimit int
	Streaming          bool
	Wrap               bool
	OnWrapChange       func(wrap bool)
}

type jsonWrappedRow struct {
	prefix, value []ui.Span
	prefixGap     float32
	height        int
}

type jsonViewer struct {
	inset                                                       float32
	continuations                                               map[uint64]bool
	wrappedRows                                                 map[jsonLine]jsonWrappedRow
	source                                                      string
	sourceSet, streaming                                        bool
	parseError                                                  error
	document                                                    *jsonNode
	rawLines                                                    []string
	revision                                                    *ui.Signal[int]
	wrap                                                        bool
	foldMode                                                    int
	folded, nestedExpanded, stringsExpanded                     map[string]bool
	rows                                                        []jsonLine
	rowsDirty                                                   bool
	expandDepth, previewLimit                                   int
	layoutWidth, rowWidth, contentHeight, wrapExtra, wrapBudget float32
}

type jsonNode struct {
	key, literal, stringValue, source string
	kind                              byte
	nodes                             []*jsonNode
	nested                            *jsonNode
	nestedChecked                     bool
}

type jsonLine struct {
	node                                                                    *jsonNode
	path, value, punctuation                                                string
	depth, count                                                            int
	canFold, open, canExpandNested, nested, canExpandString, stringExpanded bool
}

// JSONView 绘制格式化 JSON 或流式原文。复制全文返回未经修改的 source。
func JSONView[V ui.StringValue](source V, opt JSONOpt) ui.Element {
	// 1. 源码、展开位置和视口宽度共同决定可见行。
	c := ui.Current()
	t := GetTheme()
	frame := ui.Column().Style(style.Gap(0), style.MinWidth(0))
	inset, pad := t.Space(2), t.Space(1)
	if opt.Embedded {
		inset, pad = 0, 0
	} else {
		contentFrame(frame)
	}
	size := frame.Size()
	s := &jsonViewer{inset: inset, revision: ui.NewSignal(0), continuations: map[uint64]bool{}, wrappedRows: map[jsonLine]jsonWrappedRow{}, folded: map[string]bool{}, nestedExpanded: map[string]bool{}, stringsExpanded: map[string]bool{}, expandDepth: opt.DefaultExpandDepth, previewLimit: opt.StringPreviewLimit}
	if s.expandDepth == 0 {
		s.expandDepth = 2
	}
	if s.previewLimit <= 0 {
		s.previewLimit = 240
	}
	capHeight := opt.MaxHeight
	if capHeight <= 0 {
		capHeight = 320
	}
	rowHeight := t.Space(5)
	header := max(t.Metrics.ControlHeight, t.Metrics.MinTargetSize)
	expanded := ui.NewSignal(false)
	wrap := ui.NewSignal(opt.Wrap)
	rows := ui.NewMemoFunc(func() []jsonLine {
		s.revision.Get()
		s.setSource(documentText(source), opt.Streaming)
		s.buildRows()
		s.layoutWidth = size.Get().Width
		s.wrap = wrap.Get()
		clear(s.wrappedRows)
		s.wrapBudget = 0
		if opt.HeightMode == JSONFit {
			s.contentHeight = 0
			for _, line := range s.rows {
				s.contentHeight += line.height(t)
			}
			s.wrapBudget = capHeight - header - 2*pad - s.contentHeight
			if s.parseError != nil {
				s.wrapBudget -= rowHeight
			}
			if expanded.Get() {
				s.wrapBudget = 1e9
			}
		}
		s.measureRows(t)
		return s.rows
	}, nil)
	natural := ui.NewMemo(func() float32 {
		rows.Get()
		h := header + 2*pad + s.contentHeight + s.wrapExtra
		if s.parseError != nil {
			h += rowHeight
		}
		return h
	})
	if opt.HeightMode == JSONFill {
		frame.Style(style.Grow(1), style.MinHeight(0))
	} else {
		frame.Style(style.NoShrink(true), style.Height(func() style.Length {
			h := natural.Get()
			if !expanded.Get() {
				h = min(h, capHeight)
			}
			return style.Px(h)
		}))
	}
	// 2. 工具栏控制整棵树、折行和高度，复制始终读取最新源码。
	if opt.CopyLabel == "" {
		opt.CopyLabel = text("copyJSON")
	}
	frame.Children(func() {
		ui.Row().Style(style.Height(header), style.NoShrink(true), style.Padding(0, inset), style.Gap(t.Space(1)), style.Align(style.Center)).Unselectable().Children(func() {
			if opt.Title != "" {
				t.TextRole(ui.Text(opt.Title).Style(style.SingleLine(true), style.Grow(1), style.Basis(0), style.MinWidth(0)), TextCodeLabel).Style(style.TextColor(t.Colors.TextSecondary))
			} else {
				ui.Spacer()
			}
			ui.Show(func() bool { rows.Get(); return s.document != nil && len(s.document.nodes) > 0 }, func() {
				allExpanded := ui.NewMemo(func() bool {
					return !slices.ContainsFunc(rows.Get(), func(line jsonLine) bool { return line.canFold && !line.open })
				})
				label := func() string {
					if allExpanded.Get() {
						return text("jsonCollapseAll")
					}
					return text("jsonExpandAll")
				}
				button := IconButtonWith(nil, "", IconButtonOpt{Size: IconButtonInline, IconFunc: func() *ui.SVG {
					if allExpanded.Get() {
						return IconFold
					}
					return IconJSONUnfold
				}}).Label(label).OnClick(func() {
					s.foldMode = 1
					if allExpanded.Get() {
						s.foldMode = -1
					}
					clear(s.folded)
					s.updateRows()
				})
				tooltip(button, button, label, ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: t.Space(1)})
			})
			wrapLabel := text("jsonWrap")
			IconButtonWith(IconJSONWrap, wrapLabel, IconButtonOpt{Size: IconButtonInline, ActiveFunc: wrap.Get, Tooltip: wrapLabel}).Checked(wrap).OnClick(func() {
				enabled := !wrap.Peek()
				wrap.Set(enabled)
				if opt.OnWrapChange != nil {
					opt.OnWrapChange(enabled)
				}
			})
			if opt.HeightMode == JSONFit {
				ui.Show(func() bool { return expanded.Get() || natural.Get() >= capHeight }, func() {
					label := func() string {
						if expanded.Get() {
							return text("jsonCollapseHeight")
						}
						return text("jsonExpandHeight")
					}
					button := IconButtonWith(nil, "", IconButtonOpt{Size: IconButtonInline, ActiveFunc: expanded.Get, IconFunc: func() *ui.SVG {
						if expanded.Get() {
							return IconJSONShorter
						}
						return IconJSONTaller
					}}).Label(label).OnClick(func() { expanded.Set(!expanded.Peek()) })
					tooltip(button, button, label, ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: t.Space(1)})
				})
			}
			frameCopyButton(frame, opt.CopyLabel, false, func() { c.WriteClipboard(documentText(source)) })
		})
		ui.Dynamic(func() {
			rows.Get()
			if s.parseError != nil {
				t.TextRole(ui.Text(text("jsonInvalid")+": "+s.parseError.Error()).Style(style.SingleLine(true), style.MinWidth(0), style.Margin(0, t.Space(2)), style.NoShrink(true)), TextCode).Style(style.TextColor(t.Colors.TextSecondary))
			}
		})
		// 3. 横向滚动区包住纵向虚拟列表，源码追加时保留两个滚动容器。
		viewport := ui.ScrollView().Style(style.Overflow(style.ScrollX), style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Gap(0))
		viewportSize := viewport.Size()
		viewport.Children(func() {
			ui.List(rows, func(line jsonLine) string { return line.path }, func(line jsonLine, _ ui.ListRow) {
				ui.Dynamic(func() {
					if wrap.Get() {
						size.Get()
					}
					rows.Peek()
					s.renderRow(t, line)
				})
			}).RowStyle(style.Of(style.Padding(0), style.Gap(0), style.MinHeight(0))).Style(
				style.Width(func() float32 { rows.Get(); return max(viewportSize.Get().Width, s.rowWidth) }),
				style.AlignSelf(style.Start), style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Radius(0), style.Gap(0), style.Padding(pad, 0),
			).Selectable().CopyData(s.copySelection)
		})
	})
	return frame
}

// updateRows 在折叠或切换节点显示方式后重新展平文档。
func (s *jsonViewer) updateRows() {
	// 1. 通知列表重算可见行。
	s.rowsDirty = true
	s.revision.Set(s.revision.Peek() + 1)
}

// copySelection 连接同一 JSON 行的键和值，只在原来的行间换行。
func (s *jsonViewer) copySelection(parts []ui.SelectedText) transfer.Data {
	var out strings.Builder
	for index, part := range parts {
		if index > 0 && !s.continuations[part.Element.ID()] {
			out.WriteByte('\n')
		}
		out.WriteString(strings.ReplaceAll(string([]rune(part.Text)[part.Start:part.End]), "\n", ""))
	}
	return transfer.TextData(out.String())
}

// setSource 只在源码或流式状态变化时读取 JSON。
func (s *jsonViewer) setSource(source string, streaming bool) {
	if s.sourceSet && s.source == source && s.streaming == streaming {
		return
	}
	s.source, s.streaming, s.sourceSet, s.rowsDirty = source, streaming, true, true
	s.document, s.parseError, s.rawLines = nil, nil, nil
	if !streaming {
		s.document, s.parseError = readJSONDocument(source)
	}
	if s.document == nil {
		s.rawLines = strings.Split(source, "\n")
	}
}

// readJSONDocument 按 token 顺序读取对象成员，同时保留源码范围和原始字面量。
func readJSONDocument(source string) (*jsonNode, error) {
	decoder := json.NewDecoder(strings.NewReader(source))
	decoder.UseNumber()
	var read func(string, int) (*jsonNode, error)
	read = func(key string, depth int) (*jsonNode, error) {
		if depth > 10000 {
			return nil, fmt.Errorf("maximum nesting depth exceeded")
		}
		start := jsonTokenStart(source, int(decoder.InputOffset()))
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		end := int(decoder.InputOffset())
		n := &jsonNode{key: key, literal: source[start:end]}
		switch v := token.(type) {
		case json.Delim:
			n.kind = byte(v)
			for decoder.More() {
				memberKey := ""
				if v == '{' {
					token, err := decoder.Token()
					if err != nil {
						return nil, err
					}
					memberKey = quoteJSONString(token.(string))
				}
				value, err := read(memberKey, depth+1)
				if err != nil {
					return nil, err
				}
				n.nodes = append(n.nodes, value)
			}
			if _, err = decoder.Token(); err != nil {
				return nil, err
			}
		case string:
			n.kind = 's'
			n.stringValue = v
			if strings.ContainsRune(n.literal, '\\') {
				n.literal = quoteJSONString(v)
			}
		case json.Number:
			n.kind = 'n'
		case bool, nil:
			n.kind = 'l'
		}
		n.source = source[start:decoder.InputOffset()]
		return n, nil
	}
	doc, err := read("", 0)
	if err != nil {
		return nil, err
	}
	if _, err = decoder.Token(); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("multiple JSON values")
		}
		return nil, err
	}
	return doc, nil
}

// quoteJSONString 转义 JSON 必须转义的字符，其余 Unicode 按文字显示。
func quoteJSONString(value string) string {
	const hex = "0123456789abcdef"
	var out strings.Builder
	out.Grow(len(value) + 2)
	out.WriteByte('"')
	for _, r := range value {
		switch r {
		case '"':
			out.WriteString(`\"`)
		case '\\':
			out.WriteString(`\\`)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if r < 0x20 {
				out.WriteString(`\u00`)
				out.WriteByte(hex[r>>4])
				out.WriteByte(hex[r&15])
			} else {
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
	return out.String()
}

func jsonTokenStart(source string, i int) int {
	for i < len(source) {
		switch source[i] {
		case ' ', '\t', '\r', '\n', ',', ':':
			i++
		default:
			return i
		}
	}
	return i
}

// buildRows 展平可见节点，收起的容器只占一行。
func (s *jsonViewer) buildRows() {
	if !s.rowsDirty {
		return
	}
	s.rows = nil
	s.rowsDirty = false

	if s.document == nil {
		for i, line := range s.rawLines {
			s.rows = append(s.rows, jsonLine{path: strconv.Itoa(i), value: strings.TrimSuffix(line, "\r")})
		}
		return
	}
	var walk func(*jsonNode, string, int, string)
	walk = func(node *jsonNode, path string, depth int, comma string) {
		row := jsonLine{node: node, path: path, value: node.literal, depth: depth, punctuation: comma}
		visible := node
		if node.kind == 's' {
			if !node.nestedChecked {
				node.nestedChecked = true
				trimmed := strings.TrimSpace(node.stringValue)
				if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
					node.nested, _ = readJSONDocument(trimmed)
				}
			}
			row.canExpandNested = node.nested != nil
			row.nested = row.canExpandNested && s.nestedExpanded[path]
			if row.nested {
				visible = node.nested
				row.value = visible.literal
			} else {
				row.stringExpanded = s.stringsExpanded[path]
				if len(node.stringValue) > s.previewLimit {
					end := 0
					count := 0
					for end < len(node.stringValue) && count < s.previewLimit {
						_, size := utf8.DecodeRuneInString(node.stringValue[end:])
						end += size
						count++
					}
					if end < len(node.stringValue) {
						row.canExpandString = true
						if !row.stringExpanded {
							row.value = quoteJSONString(node.stringValue[:end] + "…")
						}
					}
				}
			}
		}
		if visible.kind == '{' || visible.kind == '[' {
			close := "]"
			if visible.kind == '{' {
				close = "}"
			}
			switch {
			case len(visible.nodes) == 0:
				row.value += close
			default:
				row.canFold = true
				row.open = s.foldMode == 1 || (s.foldMode == 0 && (row.nested || depth < s.expandDepth))
				if s.folded[path] {
					row.open = !row.open
				}
				if !row.open {
					row.value += " … " + close
					row.count = len(visible.nodes)
					break
				}
				row.punctuation = ""
				s.rows = append(s.rows, row)
				for i, child := range visible.nodes {
					suffix := ""
					if i < len(visible.nodes)-1 {
						suffix = ","
					}
					walk(child, path+"/"+strconv.Itoa(i), depth+1, suffix)
				}
				s.rows = append(s.rows, jsonLine{path: path + "!", value: close, depth: depth, punctuation: comma})
				return
			}
		}
		s.rows = append(s.rows, row)
	}
	walk(s.document, "/", 0, "")
}

// spans 为一行分别设置键、值和标点的主题颜色。
func (line jsonLine) spans(t Theme) (prefix, value []ui.Span) {
	span := func(v string, color style.Color) ui.Span {
		return ui.Span{Text: v, Style: style.Of(style.TextColor(color), style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.CodeSize))}
	}
	punctuation := t.Colors.Text
	color := punctuation
	if line.node != nil {
		if line.node.key != "" {
			prefix = []ui.Span{span(line.node.key, t.Syntax.Property), span(": ", punctuation)}
		}
		if !line.nested {
			switch line.node.kind {
			case 's':
				color = t.Syntax.String
			case 'n':
				color = t.Syntax.Number
			case 'l':
				color = t.Syntax.Keyword
			}
		}
	}
	value = append(value, span(line.value, color))
	if line.punctuation != "" {
		value = append(value, span(line.punctuation, punctuation))
	}
	return prefix, value
}

// actionWidth 统计节点操作和子项计数的宽度。
func (line jsonLine) actionWidth(t Theme) float32 {
	// 1. 行尾操作占用图标按钮的点击槽，计数按显示文字计宽。
	var width float32
	if line.node != nil && !t.Touch {
		width = t.IconButtonStyle(IconButtonRow).Target + t.Space(1)
	}
	if line.canExpandNested {
		width += t.IconButtonStyle(IconButtonInline).Target
	}
	if line.canExpandString {
		width += t.IconButtonStyle(IconButtonInline).Target
	}
	if line.count > 0 {
		width += ui.ShapeText(fmt.Sprintf(text("jsonItemCount"), line.count), style.Of(style.Font(t.Typography.Font), style.FontSize(t.Typography.CaptionSize)), 0).Width + 2*t.Space(1)
	}
	return width
}

// height 返回一行的源码或行内操作所需的最小高度。
func (line jsonLine) height(t Theme) float32 {
	// 1. 可切换的字符串行保留完整的图标按钮点击区。
	if line.canExpandNested || line.canExpandString {
		return max(t.Space(5), t.IconButtonStyle(IconButtonInline).Target)
	}
	return t.Space(5)
}

// measureRows 统计横向滚动范围，或计算 Fit 视图上限内需要的折行高度。
func (s *jsonViewer) measureRows(t Theme) {
	// 1. 统计不换行的视口宽度，或累计换行增加的行高。
	s.rowWidth, s.wrapExtra = 0, 0
	for _, line := range s.rows {
		if s.wrap && (s.wrapExtra >= s.wrapBudget || s.layoutWidth <= 0) {
			break
		}
		actions := line.actionWidth(t)
		if !s.wrap {
			prefix, value := line.spans(t)
			w := ui.ShapeRichText(append(prefix, value...), style.Attr{}, 0).Width
			s.rowWidth = max(s.rowWidth, w+s.rowChrome()+float32(line.depth)*t.Space(4)+actions)
		} else {
			depth := s.getVisibleDepth(t, line.depth, actions)
			available := s.layoutWidth - actions - float32(depth)*t.Space(4) - s.rowChrome()
			layout := s.wrapRow(t, line, available)
			s.wrapExtra += max(0, float32(layout.height)*t.Space(5)-line.height(t))
		}
	}
}

// wrapRow 按实测字素宽度换行，值的续行起点对齐到首行值；视觉换行不进入剪贴板。
func (s *jsonViewer) wrapRow(t Theme, line jsonLine, available float32) jsonWrappedRow {
	if layout, ok := s.wrappedRows[line]; ok {
		return layout
	}
	prefix, value := line.spans(t)
	full := append(prefix, value...)
	result := jsonWrappedRow{value: full, height: 1}
	width := ui.ShapeRichText(full, style.Attr{}, 0).Width
	if s.wrap && s.layoutWidth > 0 && width > available {
		available = max(t.Space(2), available)
		if len(prefix) > 0 {
			font := ui.Span{Text: "x x", Style: style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.CodeSize))}
			spaced := ui.ShapeText(font.Text, font.Style, 0).Width
			font.Text = "xx"
			packed := ui.ShapeText(font.Text, font.Style, 0).Width
			result.prefixGap = max(0, spaced-packed)
			limit := max(t.Space(2), available/2-result.prefixGap)
			prefixWidth := ui.ShapeRichText(prefix, style.Attr{}, 0).Width
			result.prefix, _ = breakJSONSpans(prefix, limit)
			available = max(t.Space(2), available-min(prefixWidth, limit)-result.prefixGap)
		}
		result.value, result.height = breakJSONSpans(value, available)
		if len(result.prefix) > 0 {
			n := 1
			for _, span := range result.prefix {
				n += strings.Count(span.Text, "\n")
			}
			result.height = max(n, result.height)
		}
	}
	s.wrappedRows[line] = result
	return result
}

// breakJSONSpans 显式切行，不调用文本引擎的段落断行，不插入任何可见字符。
func breakJSONSpans(spans []ui.Span, width float32) ([]ui.Span, int) {
	if w := ui.ShapeRichText(spans, style.Attr{}, 0).Width; w <= width {
		return spans, 1
	}
	var source strings.Builder
	ends := make([]int, len(spans))
	for i, span := range spans {
		source.WriteString(span.Text)
		ends[i] = source.Len()
	}
	full := source.String()
	offsets := []int{0}
	ascii := true
	for i := range len(full) {
		if full[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		for i := 1; i <= len(full); i++ {
			offsets = append(offsets, i)
		}
	} else {
		for _, cluster := range textGraphemes(full) {
			offsets = append(offsets, offsets[len(offsets)-1]+len(cluster))
		}
	}
	slice := func(start, end int, buf []ui.Span) []ui.Span {
		for i, span := range spans {
			lo := 0
			if i > 0 {
				lo = ends[i-1]
			}
			if a, b := max(start, lo), min(end, ends[i]); a < b {
				span.Text = full[a:b]
				buf = append(buf, span)
			}
		}
		return buf
	}
	var wrapped []ui.Span
	count, guess := 0, 16
	var measureBuf [4]ui.Span
	for from, last := 0, len(offsets)-1; from < last; {
		fits := func(n int) bool {
			w := ui.ShapeRichText(slice(offsets[from], offsets[from+n], measureBuf[:0]), style.Attr{}, 0).Width
			return w <= width
		}
		remaining := last - from
		upper := min(remaining, guess)
		for upper < remaining && fits(upper) {
			upper = min(remaining, upper*2)
		}
		n := max(1, sort.Search(upper, func(i int) bool { return !fits(i + 1) }))
		if count > 0 {
			sty := spans[0]
			sty.Text = "\n"
			wrapped = append(wrapped, sty)
		}
		wrapped = slice(offsets[from], offsets[from+n], wrapped)
		count++
		from += n
		guess = min(remaining, n+1)
	}
	return wrapped, count
}

// rowChrome 返回两侧内边距和固定折叠位的总宽度。
func (s *jsonViewer) rowChrome() float32 {
	return 2*s.inset + IconSizeLarge
}

// getVisibleDepth 保留窄窗口中至少一个可读的值列。
func (s *jsonViewer) getVisibleDepth(t Theme, depth int, actions float32) int {
	if s.layoutWidth <= 0 {
		return depth
	}
	return min(depth, max(0, int((s.layoutWidth-actions-s.rowChrome()-t.Space(8))/t.Space(4))))
}

// renderRow 绘制折叠槽、可选择的源码和悬停节点复制。
func (s *jsonViewer) renderRow(t Theme, line jsonLine) {
	c := ui.Current()
	rowHeight := t.Space(5)
	actions := line.actionWidth(t)
	depth := line.depth
	if s.wrap {
		depth = s.getVisibleDepth(t, depth, actions)
	}
	// 1. 计算行布局和折叠槽。
	available := s.layoutWidth - actions - float32(depth)*t.Space(4) - s.rowChrome()
	layout := s.wrapRow(t, line, available)
	align := style.Start
	if layout.height == 1 {
		align = style.Center
	}
	row := ui.Row().Style(style.Width(style.Fill), style.MinHeight(line.height(t)), style.MinWidth(0), style.Gap(0), style.Padding(0, s.inset, 0, s.inset+float32(depth)*t.Space(4)), style.Align(align))
	row.Children(func() {
		gutter := IconSizeLarge
		if line.canFold {
			label, icon := text("jsonExpandNode"), IconChevronRight
			if line.open {
				label, icon = text("jsonCollapseNode"), IconChevronDown
			}
			fold := ui.ButtonBase().Key("fold").Label(label).Style(style.Width(gutter), style.Height(rowHeight), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Unselectable()
			StyleControlFocus(fold)
			fold.Children(func() {
				ui.Icon(icon).Style(style.Width(IconSizeDefault), style.Height(IconSizeDefault), style.TextColor(t.Colors.TextSecondary))
			})
			fold.OnClick(func() {
				s.folded[line.path] = !s.folded[line.path]
				s.updateRows()
			})
		} else {
			ui.Box().Style(style.Width(gutter), style.Height(rowHeight), style.NoShrink(true))
		}
		// 2. 在源码前保留可直接点击的字符串显示图标。
		if line.canExpandNested {
			label, icon := text("jsonShowNested"), IconBraces
			if line.nested {
				label, icon = text("jsonShowString"), IconQuote
			}
			IconButtonWith(icon, label, IconButtonOpt{Size: IconButtonInline, Tooltip: label}).Key("nested").Unselectable().OnClick(func() {
				s.nestedExpanded[line.path] = !line.nested
				s.updateRows()
			})
		}
		if line.canExpandString {
			label := text("jsonExpandString")
			if line.stringExpanded {
				label = text("jsonCollapseString")
			}
			IconButtonWith(IconEllipsis, label, IconButtonOpt{Size: IconButtonInline, Active: line.stringExpanded, Tooltip: label}).Key("string").Unselectable().OnClick(func() {
				s.stringsExpanded[line.path] = !line.stringExpanded
				s.updateRows()
			})
		}
		// 3. 显示可选择的源码和计数，再设置行尾复制或触控菜单。
		if len(layout.prefix) > 0 {
			t.TextRole(ui.Spans(layout.prefix).Key("prefix"), TextCode).Style(style.NoWrap(true), style.MinHeight(rowHeight), style.NoShrink(true), style.Margin(0, layout.prefixGap, 0, 0))
		}
		valueText := t.TextRole(ui.Spans(layout.value).Key("value"), TextCode).Style(style.NoWrap(true), style.MinHeight(rowHeight), style.NoShrink(true))
		if len(layout.prefix) > 0 {
			id := valueText.ID()
			s.continuations[id] = true
			ui.OnCleanup(func() { delete(s.continuations, id) })
		}
		if line.count > 0 {
			t.TextRole(ui.Textf(text("jsonItemCount"), line.count).Style(style.SingleLine(true)), TextCaption).Style(style.TextColor(t.Colors.TextSecondary), style.Margin(0, t.Space(1)), style.NoShrink(true)).Unselectable()
		}
		if line.node == nil {
			return
		}
		label := text("jsonCopyNode")
		copyNode := func() {
			value := line.node.source
			if line.node.kind == 's' {
				value = line.node.stringValue
			}
			c.WriteClipboard(value)
		}
		if t.Touch {
			ContextMenu(row.Unselectable(), []MenuItem{{Title: label, Icon: IconCopy, OnSelect: copyNode}})
			return
		}
		ui.Spacer().Style(style.Basis(0), style.MinWidth(0))
		copyButton := IconButtonWith(IconCopy, label, IconButtonOpt{Size: IconButtonRow, Tooltip: label}).Unselectable().Style(style.Margin(0, 0, 0, t.Space(1)))
		RevealListRowActions(row, copyButton)
		copyButton.OnClick(copyNode)
	})
}
