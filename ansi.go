package kit

import (
	"fmt"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"strconv"
	"strings"
)

// ansiText 将终端 SGR 颜色转为文本片段，丢弃 OSC、光标和其他控制指令。
func ansiText(source string, theme Theme) []ui.Span {
	// 1. 顺序解码颜色状态，控制指令从不执行。
	var spans []ui.Span
	style := terminalStyle{fg: theme.Colors.Text, bg: s.Transparent}
	start := 0
	flush := func(end int) {
		if end > start {
			weight := s.Regular
			if style.bold {
				weight = s.Bold
			}
			spans = append(spans, ui.Span{Text: source[start:end], Style: s.Of(s.TextColor(style.fg), s.Background(style.bg), s.FontWeight(weight), s.Italic(style.italic), s.Underline(style.underline), s.Strikethrough(style.strike))})
		}
	}
	for i := 0; i < len(source); {
		if source[i] != '\x1b' {
			i++
			continue
		}
		flush(i)
		i++
		if i == len(source) {
			start = i
			break
		}
		switch source[i] {
		case '[':
			i++
			begin := i
			for i < len(source) && (source[i] < 0x40 || source[i] > 0x7e) {
				i++
			}
			if i < len(source) {
				if source[i] == 'm' {
					applySGR(&style, source[begin:i], theme)
				}
				i++
			}
		case ']', 'P', '^', '_':
			i++
			for i < len(source) {
				if source[i] == '\a' {
					i++
					break
				}
				if source[i] == '\x1b' && i+1 < len(source) && source[i+1] == '\\' {
					i += 2
					break
				}
				i++
			}
		default:
			i++
		}
		start = i
	}
	flush(len(source))
	return spans
}

// applySGR 更新字重、装饰和前景背景颜色。
func applySGR(style *terminalStyle, sequence string, t Theme) {
	// 1. 空参数视为复位，支持基础色、256 色和真彩色。
	parts := strings.Split(sequence, ";")
	codes := make([]int, len(parts))
	for i, p := range parts {
		codes[i], _ = strconv.Atoi(p)
	}
	for i := 0; i < len(codes); i++ {
		code := codes[i]
		switch {
		case code == 0:
			*style = terminalStyle{fg: t.Colors.Text, bg: s.Transparent}
		case code == 1:
			style.bold = true
		case code == 22:
			style.bold = false
		case code == 3:
			style.italic = true
		case code == 23:
			style.italic = false
		case code == 4:
			style.underline = true
		case code == 24:
			style.underline = false
		case code == 9:
			style.strike = true
		case code == 29:
			style.strike = false
		case code >= 30 && code <= 37:
			style.fg = t.Colors.ANSI[code-30]
		case code >= 90 && code <= 97:
			style.fg = t.Colors.ANSI[code-90+8]
		case code >= 40 && code <= 47:
			style.bg = t.Colors.ANSI[code-40]
		case code >= 100 && code <= 107:
			style.bg = t.Colors.ANSI[code-100+8]
		case code == 39:
			style.fg = t.Colors.Text
		case code == 49:
			style.bg = s.Transparent
		case code == 38 || code == 48:
			var color s.Color
			valid := false
			if i+2 < len(codes) && codes[i+1] == 5 {
				color = ansiColor(codes[i+2], t)
				i += 2
				valid = true
			} else if i+4 < len(codes) && codes[i+1] == 2 {
				color = s.RGB(uint8(clampByte(codes[i+2])), uint8(clampByte(codes[i+3])), uint8(clampByte(codes[i+4])))
				i += 4
				valid = true
			}
			if valid {
				if code == 38 {
					style.fg = color
				} else {
					style.bg = color
				}
			}
		}
	}
}

// ansiColor 解码 256 色索引。
func ansiColor(index int, t Theme) s.Color {
	// 1. 前十六色使用当前主题，其余使用终端标准色立方体。
	index = clampByte(index)
	if index < 16 {
		return t.Colors.ANSI[index]
	}
	if index >= 232 {
		v := uint8(8 + (index-232)*10)
		return s.RGB(v, v, v)
	}
	index -= 16
	levels := [6]uint8{0, 95, 135, 175, 215, 255}
	return s.RGB(levels[index/36], levels[index/6%6], levels[index%6])
}

// clampByte 限定颜色分量范围。
func clampByte(v int) int { return min(255, max(0, v)) }

// ansiLineMetrics 估算等宽代码行的视觉列宽和字节数，用来挑出最宽候选行再做真实排版测量。
func ansiLineMetrics(line []ui.Span) (cols, bytes int) {
	for _, span := range line {
		bytes += len(span.Text)
		for i := 0; i < len(span.Text); i++ {
			b := span.Text[i]
			switch {
			case b == '\t':
				cols += 8
			case b < 0x80:
				cols++
			case b >= 0xc0:
				cols += 2
			}
		}
	}
	return cols, bytes
}

type ansiLine struct {
	index int
	spans []ui.Span
}

type ansiOutput struct {
	lines []ansiLine
	width float32
}

// ANSIOutputOpt 设置输出工具栏标题及复制操作名称。
type ANSIOutputOpt struct {
	Embedded         bool    // 工具详情已有外框，省略独立阅读器装饰。
	Fill             bool    // 填满可用高度；内嵌时保留面板正文内距。
	MaxHeight        float32 // 非零时自动定高；内嵌输出只限制正文。
	Title, CopyLabel string
	TitleView        func() // 非空时绘制内嵌标题，可放文件链接。
	TitleUI          bool   // 标题采用界面字体，正文仍使用代码字体。
	Plain            bool
	FollowEnd        bool
	TabSize          float32
}

// ANSIOutput 显示可选择、横向滚动的虚拟输出行，信号变化时更新内容。
func ANSIOutput[V ui.StringValue](source V, opt ANSIOutputOpt) ui.Element {
	// 1. 标题与复制名称为空时采用本地化默认值；缓存文本解析结果，主题变化时刷新颜色。
	c := ui.Current()
	if opt.Title == "" && !opt.Embedded {
		opt.Title = text("output")
	}
	if opt.CopyLabel == "" {
		opt.CopyLabel = text("copyOutput")
	}
	if opt.TabSize <= 0 {
		opt.TabSize = 4
	}
	t := GetTheme()
	root := ui.Column()
	if opt.Fill {
		root.Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0))
	}
	filled := opt.Embedded && opt.Fill
	titledTool := opt.Embedded && !filled && (opt.Title != "" || opt.TitleView != nil)
	var bodyInset, headerEnd float32
	if filled {
		bodyInset, headerEnd = readerFrameInsets(t)
	}
	if !opt.Embedded {
		contentFrame(root)
	}
	output := ui.NewMemo(func() *ansiOutput {
		var value string
		switch v := any(source).(type) {
		case func() string:
			value = v()
		case ui.Reader[string]:
			value = v.Get()
		default:
			value = fmt.Sprint(v)
		}
		cache := &ansiOutput{lines: []ansiLine{{}}}
		var spans []ui.Span
		if opt.Plain {
			spans = []ui.Span{{Text: value, Style: s.TextColor(t.Colors.Text)}}
		} else {
			spans = ansiText(value, t)
		}
		font := s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.CodeSize), s.TabSize(opt.TabSize))
		for _, span := range spans {
			parts := strings.Split(span.Text, "\n")
			for i, part := range parts {
				if i > 0 {
					cache.lines = append(cache.lines, ansiLine{index: len(cache.lines)})
				}
				v := span
				v.Text = part
				line := &cache.lines[len(cache.lines)-1]
				line.spans = append(line.spans, v)
			}
		}
		// 等宽代码输出只测量视觉列数最大和字节数最大的候选行，避免万行输出打开时同步测量上万次。
		maxCols, maxColsIndex := -1, -1
		maxBytes, maxBytesIndex := -1, -1
		for index, line := range cache.lines {
			cols, bytes := ansiLineMetrics(line.spans)
			if cols > maxCols {
				maxCols, maxColsIndex = cols, index
			}
			if bytes > maxBytes {
				maxBytes, maxBytesIndex = bytes, index
			}
		}
		cache.width = ui.ShapeRichText(cache.lines[maxColsIndex].spans, font, 0).Width
		if maxBytesIndex != maxColsIndex {
			cache.width = max(cache.width, ui.ShapeRichText(cache.lines[maxBytesIndex].spans, font, 0).Width)
		}
		return cache
	})
	if opt.MaxHeight > 0 {

		root.Style(s.Height(func() float32 {
			lines := len(output.Get().lines)
			if opt.Embedded {
				height := min(opt.MaxHeight, float32(lines)*t.Typography.CodeLineHeight)
				if titledTool {
					height += t.Metrics.FrameHeaderHeight
				}
				return height
			}
			return t.OutputHeight(lines, opt.MaxHeight)
		}))
	}
	// 2. 复制当前全文，列表只挂载可见行。
	root.Children(func() {
		copyOutput := func() {
			var text strings.Builder
			for i, line := range output.Peek().lines {
				if i > 0 {
					text.WriteByte('\n')
				}
				for _, span := range line.spans {
					text.WriteString(span.Text)
				}
			}
			c.WriteClipboard(text.String())
		}
		if filled {
			ui.Row().Style(s.Height(max(t.Metrics.ControlHeight, t.Metrics.MinTargetSize)), s.NoShrink(true), s.Padding(0, headerEnd, 0, bodyInset), s.Align(s.Center)).Unselectable().Children(func() {
				if opt.TitleView != nil {
					opt.TitleView()
				} else if opt.Title != "" {
					t.TextRole(ui.Text(opt.Title).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), TextCodeLabel)
				}
				ui.Spacer()
				frameCopyButton(opt.CopyLabel, false, copyOutput)
			})
		} else if titledTool {
			// 3. 标题占一行，尾部操作延伸到和工具 Inspect 相同的列。
			ui.Row().Style(s.Height(t.Metrics.FrameHeaderHeight), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.MarginEnd(-t.Space(activityToolInset))).Children(func() {
				ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Overflow(s.ClipX)).Children(func() {
					if opt.TitleView != nil {
						opt.TitleView()
					} else {
						role := TextCodeLabel
						if opt.TitleUI {
							role = TextUI
						}
						t.TextRole(ui.Text(opt.Title).Style(s.SingleLine(true), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…")), role).Style(s.TextColor(t.Colors.TextSecondary))
					}
				})
				frameCopyButton(opt.CopyLabel, false, copyOutput).Unselectable()
			})
		} else {
			frameHeader(root, opt.Embedded, opt.Title, opt.CopyLabel, false, copyOutput)
		}
		list := ui.List(func() []ansiLine { return output.Get().lines }, func(line ansiLine) int { return line.index }, func(line ansiLine, _ ui.ListRow) {
			t.TextRole(ui.Spans(line.spans), TextCode).Style(s.NoWrap(true), s.MinHeight(t.Space(5)), s.TabSize(opt.TabSize))
		}).Style(s.Grow(1), s.MinHeight(0), s.Padding(t.Space(1), t.Space(2))).RowWidth(func() float64 { return float64(output.Get().width) })
		if opt.Embedded {
			list.Style(s.Padding(0), s.Margin(0, bodyInset))
			if titledTool {
				// 4. 指示条用卡片已有的右内边距，正文裁剪在透明边框内。
				gutter := t.Space(2)
				list.Style(s.MarginEnd(-gutter), s.BorderWidth(0, gutter, 0, 0), s.BorderColor(s.Transparent))
			}
		}
		if opt.FollowEnd {
			list.FollowEnd()
		}
		list.Selectable()
	})
	return root
}
