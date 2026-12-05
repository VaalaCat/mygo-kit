package kit

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// JSONHeightMode 决定 JSON 视图高度由正文还是父容器分配。
type JSONHeightMode uint8

const (
	JSONFit JSONHeightMode = iota
	JSONFill
)

// JSONOpt 设置源码阅读方式；默认自动换行，展开根节点和下一层容器。
type JSONOpt struct {
	Title, CopyLabel   string
	HeightMode         JSONHeightMode
	MaxHeight          float32
	DefaultExpandDepth int
	StringPreviewLimit int
	Streaming          bool
	NoWrap             bool
	OnWrapChange       func(wrap bool)
}

type jsonViewerKey struct{}

type jsonWrappedRow struct {
	prefix, value []ui.Span
	prefixGap     float32
	height        int
}
type jsonWidthKey struct{}

type jsonViewer struct {
	continuations                                map[uint64]bool
	wrappedRows                                  map[string]jsonWrappedRow
	source                                       string
	sourceSet, streaming                         bool
	parseError                                   error
	document                                     *jsonNode
	rawLines                                     []string
	list                                         ui.ListState
	heightExpanded, noWrap                       bool
	foldMode                                     int
	folded, nestedExpanded, stringsExpanded      map[string]bool
	rows                                         []jsonLine
	rowsDirty                                    bool
	expandDepth, previewLimit                    int
	layoutWidth, rowWidth, wrapExtra, wrapBudget float32
	themeTypography                              Typography
	themeSyntax                                  SyntaxColors
	themeText                                    ui.Color
	locale                                       string
	layoutDirty                                  bool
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
func JSONView(c *ui.Context, source string, opt JSONOpt) ui.Element {
	// 1. 按源码更新解析树；折叠、字符串显示和高度由各个视图独立保存。
	t := GetTheme(c)
	frame := contentFrame(c, ui.Column(c).Gap(0).MinWidth(0))
	layoutWidth := ui.Local(frame, jsonWidthKey{}, func() float32 { return 0 })
	frame.Draw(func(p *ui.Painter, _ ui.Rect) {
		if frame.Bounds().W > 0 && frame.Bounds().W != *layoutWidth {
			p.AnimationFrame()
		}
	})
	copiedAt := ui.Local(frame, frameCopiedKey{}, func() time.Time { return time.Time{} })
	s := ui.Local(frame, jsonViewerKey{}, func() jsonViewer {
		return jsonViewer{continuations: map[uint64]bool{}, wrappedRows: map[string]jsonWrappedRow{}, noWrap: opt.NoWrap, folded: map[string]bool{}, nestedExpanded: map[string]bool{}, stringsExpanded: map[string]bool{}}
	})
	s.setSource(source, opt.Streaming)
	depth := opt.DefaultExpandDepth
	if depth == 0 {
		depth = 2
	}
	limit := opt.StringPreviewLimit
	if limit <= 0 {
		limit = 240
	}
	if s.expandDepth != depth || s.previewLimit != limit {
		s.expandDepth, s.previewLimit = depth, limit
		s.rowsDirty = true
	}
	s.buildRows()
	noWrap := s.noWrap
	if opt.OnWrapChange != nil {
		noWrap = opt.NoWrap
	}
	rowHeight := t.Space(5)
	width := frame.Bounds().W
	*layoutWidth = width
	rowBudget := float32(0)
	if opt.HeightMode == JSONFit {
		rowBudget = opt.MaxHeight
		if rowBudget <= 0 {
			rowBudget = 320
		}
		rowBudget -= t.Metrics.ControlHeight + 2*t.Space(1) + float32(len(s.rows))*rowHeight
		if s.parseError != nil {
			rowBudget -= rowHeight
		}
		if s.heightExpanded {
			rowBudget = 1e9
		}
		rowBudget = max(0, rowBudget)
	}
	if s.layoutDirty || s.wrapBudget != rowBudget || s.layoutWidth != width || s.noWrap != noWrap || s.themeTypography != t.Typography || s.themeSyntax != t.Syntax || s.themeText != t.Colors.Text || s.locale != c.Locale() {
		s.layoutWidth, s.noWrap = width, noWrap
		s.themeTypography, s.themeSyntax, s.themeText, s.locale = t.Typography, t.Syntax, t.Colors.Text, c.Locale()
		clear(s.wrappedRows)
		s.wrapBudget = rowBudget
		clear(s.continuations)
		s.measureRows(c, t)
	}
	header := t.Metrics.ControlHeight
	natural := header + 2*t.Space(1) + float32(len(s.rows))*rowHeight + s.wrapExtra
	if s.parseError != nil {
		natural += rowHeight
	}
	capHeight := opt.MaxHeight
	if capHeight <= 0 {
		capHeight = 320
	}
	if opt.HeightMode == JSONFill {
		frame.Grow(1).MinHeight(0)
	} else {
		if !s.heightExpanded {
			natural = min(capHeight, natural)
		}
		frame.Height(natural).Shrink(0)
	}

	// 2. 标题、整棵树的操作及复制按钮始终留在滚动区外。
	if opt.CopyLabel == "" {
		opt.CopyLabel = text(c, "copyJSON")
	}
	frame.Children(func() {
		ui.Row(c.Key("toolbar")).Height(header).Shrink(0).Padding(0, t.Space(2)).Gap(t.Space(1)).AlignItems(ui.Center).Unselectable().Children(func() {
			if opt.Title != "" {
				t.TextRole(ui.Text(c, opt.Title).SingleLine().MinWidth(0).Shrink(1), TextCodeLabel).TextColor(t.Colors.Muted)
			}
			ui.Spacer(c)
			button := func(key string, icon *ui.SVG, label string, on bool) bool {
				return IconButtonWith(c.Key(key), icon, label, IconButtonOpt{Size: IconButtonCompact, Active: on, Tooltip: label}).Clicked()
			}
			if s.document != nil && len(s.document.nodes) > 0 {
				if button("expand", IconJSONUnfold, text(c, "jsonExpandAll"), false) {
					s.foldMode = 1
					clear(s.folded)
					s.rowsDirty = true
					c.Invalidate()
				}
				if button("collapse", IconFold, text(c, "jsonCollapseAll"), false) {
					s.foldMode = -1
					clear(s.folded)
					s.rowsDirty = true
					c.Invalidate()
				}
			}
			if button("wrap", IconJSONWrap, text(c, "jsonWrap"), !noWrap) {
				if opt.OnWrapChange != nil {
					opt.OnWrapChange(noWrap)
				} else {
					s.noWrap = !noWrap
					s.layoutDirty = true
				}
				c.Invalidate()
			}
			if opt.HeightMode == JSONFit && (natural >= capHeight || s.heightExpanded) {
				label, icon := text(c, "jsonExpandHeight"), IconJSONTaller
				if s.heightExpanded {
					label, icon = text(c, "jsonCollapseHeight"), IconJSONShorter
				}
				if button("height", icon, label, s.heightExpanded) {
					s.heightExpanded = !s.heightExpanded
					c.Invalidate()
				}
			}
			copyIcon, copyLabel := IconCopy, opt.CopyLabel
			if remaining := copiedFeedbackDuration - c.Now().Sub(*copiedAt); !copiedAt.IsZero() && remaining > 0 {
				copyIcon, copyLabel = IconCheck, text(c, "copied")
				c.After(remaining)
			}
			if button("copy", copyIcon, copyLabel, false) {
				c.WriteClipboard(source)
				*copiedAt = c.Now()
				c.After(copiedFeedbackDuration)
			}
		})
		if s.parseError != nil {
			t.TextRole(ui.Text(c, text(c, "jsonInvalid")+": "+s.parseError.Error()).SingleLine().MinWidth(0).Margin(0, t.Space(2)).Shrink(0), TextCode).TextColor(t.Colors.Muted)
		}
		// 3. 只构建可见行，由 MyGo 处理滚动、文字选区和快捷键复制。
		list := ui.List(c.Key("rows"), &s.list, len(s.rows)).Grow(1).MinHeight(0).MinWidth(0).Radius(0).Gap(0).Padding(t.Space(1), 0).RowWidth(s.rowWidth).Selectable().CopyData(s.copySelection).ItemKey(func(i int) any { return s.rows[i].path })
		list.Rows(func(row ui.ListRow) { s.renderRow(row.Context, t, s.rows[row.Index]) })
	})
	return frame
}

// copySelection 连接同一 JSON 行的键和值，只在原来的行间换行。
func (s *jsonViewer) copySelection(parts []ui.SelectedText) transfer.Data {
	var out strings.Builder
	for index, part := range parts {
		if index > 0 && !s.continuations[part.ID] {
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
	clear(s.rows)
	s.rows = s.rows[:0]
	s.rowsDirty = false
	s.layoutDirty = true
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
	span := func(v string, color ui.Color) ui.Span {
		return ui.Span{Text: v, Color: color, Font: t.Typography.MonoFont, Size: t.Typography.CodeSize}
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

// actionWidth 统计节点操作实际使用的宽度。
func (line jsonLine) actionWidth(c *ui.Context, t Theme) float32 {
	w := float32(0)
	if line.node != nil {
		w = t.Space(6)
	}
	labelWidth := func(key string) float32 {
		x, _ := c.MeasureText(0, ui.Span{Text: key, Font: t.Typography.Font, Size: t.Typography.CaptionSize})
		return x + 2*t.Space(1)
	}
	if line.canExpandString {
		label := "jsonExpandString"
		if line.stringExpanded {
			label = "jsonCollapseString"
		}
		w += labelWidth(text(c, label))
	}
	if line.canExpandNested {
		label := "jsonShowNested"
		if line.nested {
			label = "jsonShowString"
		}
		w += labelWidth(text(c, label))
	}
	if line.count > 0 {
		w += labelWidth(fmt.Sprintf(text(c, "jsonItemCount"), line.count))
	}
	return w
}

// measureRows 统计横向滚动范围，或计算 Fit 视图上限内需要的折行高度。
func (s *jsonViewer) measureRows(c *ui.Context, t Theme) {
	s.layoutDirty = false
	s.rowWidth, s.wrapExtra = 0, 0
	for _, line := range s.rows {
		if !s.noWrap && (s.wrapExtra >= s.wrapBudget || s.layoutWidth <= 0) {
			break
		}
		actions := line.actionWidth(c, t)
		if s.noWrap {
			prefix, value := line.spans(t)
			w, _ := c.MeasureText(0, append(prefix, value...)...)
			s.rowWidth = max(s.rowWidth, w+jsonRowChrome(t)+float32(line.depth)*t.Space(4)+actions)
		} else {
			depth := s.getVisibleDepth(t, line.depth, actions)
			available := s.layoutWidth - actions - float32(depth)*t.Space(4) - jsonRowChrome(t)
			layout := s.wrapRow(c, t, line, available)
			s.wrapExtra += float32(layout.height-1) * t.Space(5)
		}
	}
}

// wrapRow 按实测字素宽度换行，值的续行起点对齐到首行值；视觉换行不进入剪贴板。
func (s *jsonViewer) wrapRow(c *ui.Context, t Theme, line jsonLine, available float32) jsonWrappedRow {
	if layout, ok := s.wrappedRows[line.path]; ok {
		return layout
	}
	prefix, value := line.spans(t)
	full := append(prefix, value...)
	result := jsonWrappedRow{value: full, height: 1}
	width, _ := c.MeasureText(0, full...)
	if !s.noWrap && s.layoutWidth > 0 && width > available {
		available = max(t.Space(2), available)
		if len(prefix) > 0 {
			font := ui.Span{Text: "x x", Font: t.Typography.MonoFont, Size: t.Typography.CodeSize}
			spaced, _ := c.MeasureText(0, font)
			font.Text = "xx"
			packed, _ := c.MeasureText(0, font)
			result.prefixGap = max(0, spaced-packed)
			limit := max(t.Space(2), available/2-result.prefixGap)
			prefixWidth, _ := c.MeasureText(0, prefix...)
			result.prefix, _ = breakJSONSpans(c, prefix, limit)
			available = max(t.Space(2), available-min(prefixWidth, limit)-result.prefixGap)
		}
		result.value, result.height = breakJSONSpans(c, value, available)
		if len(result.prefix) > 0 {
			n := 1
			for _, span := range result.prefix {
				n += strings.Count(span.Text, "\n")
			}
			result.height = max(n, result.height)
		}
	}
	s.wrappedRows[line.path] = result
	return result
}

// breakJSONSpans 显式切行，不调用文本引擎的段落断行，不插入任何可见字符。
func breakJSONSpans(c *ui.Context, spans []ui.Span, width float32) ([]ui.Span, int) {
	if w, _ := c.MeasureText(0, spans...); w <= width {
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
			w, _ := c.MeasureText(0, slice(offsets[from], offsets[from+n], measureBuf[:0])...)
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

// jsonRowChrome 返回两侧内边距和固定折叠位的总宽度。
func jsonRowChrome(t Theme) float32 {
	return 2*t.Space(2) + IconSizeLarge
}

// getVisibleDepth 保留窄窗口中至少一个可读的值列。
func (s *jsonViewer) getVisibleDepth(t Theme, depth int, actions float32) int {
	if s.layoutWidth <= 0 {
		return depth
	}
	return min(depth, max(0, int((s.layoutWidth-actions-jsonRowChrome(t)-t.Space(8))/t.Space(4))))
}

// renderRow 绘制折叠槽、可选择的源码和悬停节点复制。
func (s *jsonViewer) renderRow(c *ui.Context, t Theme, line jsonLine) {
	rowHeight := t.Space(5)
	actions := line.actionWidth(c, t)
	depth := line.depth
	if !s.noWrap {
		depth = s.getVisibleDepth(t, depth, actions)
	}
	row := ui.Row(c).FillWidth().MinHeight(rowHeight).MinWidth(0).Gap(0).Padding(0, t.Space(2), 0, t.Space(2)+float32(depth)*t.Space(4)).AlignItems(ui.Start)
	row.Children(func() {
		gutter := IconSizeLarge
		if line.canFold {
			label, icon := text(c, "jsonExpandNode"), IconChevronRight
			if line.open {
				label, icon = text(c, "jsonCollapseNode"), IconChevronDown
			}
			fold := ui.ButtonBase(c.Key("fold")).Label(label).Size(gutter, rowHeight).Shrink(0).Center().Unselectable()
			StyleControlFocus(c, fold)
			fold.Children(func() { ui.Icon(c, icon).Size(IconSizeDefault, IconSizeDefault).TextColor(t.Colors.Muted) })
			if fold.Clicked() {
				s.folded[line.path] = !s.folded[line.path]
				s.rowsDirty = true
				c.Invalidate()
			}
		} else {
			ui.Box(c).Size(gutter, rowHeight).Shrink(0)
		}
		available := s.layoutWidth - actions - float32(depth)*t.Space(4) - jsonRowChrome(t)
		layout := s.wrapRow(c, t, line, available)
		if len(layout.prefix) > 0 {
			t.TextRole(ui.RichText(c.Key("prefix"), layout.prefix...), TextCode).NoWrap().MinHeight(rowHeight).Shrink(0).Margin(0, layout.prefixGap, 0, 0)
		}
		valueText := t.TextRole(ui.RichText(c.Key("value"), layout.value...), TextCode).NoWrap().MinHeight(rowHeight).Shrink(0)
		if len(layout.prefix) > 0 {
			s.continuations[valueText.ID()] = true
		}
		if line.count > 0 {
			t.TextRole(ui.Text(c, fmt.Sprintf(text(c, "jsonItemCount"), line.count)).SingleLine(), TextCaption).TextColor(t.Colors.Muted).Margin(0, t.Space(1)).Shrink(0).Unselectable()
		}
		ui.Spacer(c).Basis(0).MinWidth(0)
		if line.node == nil {
			return
		}
		toggle := func(key, label string, show bool) bool {
			button := ui.ButtonBase(c.Key(key)).Unselectable().Label(label).Shrink(0).Height(rowHeight).Margin(0, t.Space(1)).Center().FocusRing(false)
			button.Children(func() {
				fg := t.Colors.Muted
				if button.Hovered() || button.FocusVisible() {
					fg = t.Colors.Text
				}
				t.TextRole(ui.Text(c, label).SingleLine(), TextCaption).TextColor(fg)
			})
			if !show {
				RevealListRowActions(row, button)
			}
			return button.Clicked()
		}
		if line.canExpandNested {
			label := text(c, "jsonShowNested")
			if line.nested {
				label = text(c, "jsonShowString")
			}
			if toggle("nested", label, false) {
				s.nestedExpanded[line.path] = !line.nested
				s.rowsDirty = true
				c.Invalidate()
			}
		}
		if line.canExpandString {
			label := text(c, "jsonExpandString")
			if line.stringExpanded {
				label = text(c, "jsonCollapseString")
			}
			if toggle("string", label, line.stringExpanded) {
				s.stringsExpanded[line.path] = !line.stringExpanded
				s.rowsDirty = true
				c.Invalidate()
			}
		}
		label := text(c, "jsonCopyNode")
		copyButton := IconButtonWith(c.Key("copy-node"), IconCopy, label, IconButtonOpt{Size: IconButtonCompact, Tooltip: label}).Unselectable().Margin(0, 0, 0, t.Space(1))
		RevealListRowActions(row, copyButton)
		if copyButton.Clicked() {
			value := line.node.source
			if line.node.kind == 's' {
				value = line.node.stringValue
			}
			c.WriteClipboard(value)
		}
	})
}
