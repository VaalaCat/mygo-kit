package kit

import (
	"strconv"
	"strings"

	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// PatchKind 描述片段行的展示类型，不代表完整文件差异。
type PatchKind string

const (
	PatchContext PatchKind = "context"
	PatchAdded   PatchKind = "added"
	PatchDeleted PatchKind = "deleted"
	PatchHeader  PatchKind = "header"
)

// PatchLine 是调用方已解析的一行片段；缺失行号保持空白，不推测真实位置。
type PatchLine struct {
	Kind             PatchKind
	Text             string
	OldLine, NewLine *int
}

// PatchOpt 保存工具栏名称及完整原文，复制时不从行片段重建补丁。
type PatchOpt struct {
	Embedded                 bool // 工具详情已有外框，省略独立阅读器装饰。
	Title, CopyLabel, Source string
	MaxHeight                float32 // 非零时按可见行自动定高。
}

// 补丁行的尺寸：行号列宽 40，两列行号加符号列的最小行宽 120。
const (
	patchLineNumberWidth float32 = 40
	patchGutterWidth     float32 = 120
)

// PatchLines 显示通用补丁片段的颜色、可选行号和全文复制。
func PatchLines(lines []PatchLine, opt PatchOpt) ui.Element {
	// 1. 复制只使用调用方提供的原文，行号仅作展示。
	c := ui.Current()
	t := GetTheme()
	if opt.Embedded {
		// 文件名由复制栏承载；只裁掉首尾装饰，保留正文中的分块定位和空白增删行。
		blank := func(line PatchLine) bool {
			return line.Kind == PatchContext && line.OldLine == nil && line.NewLine == nil && strings.TrimSpace(line.Text) == ""
		}
		for len(lines) > 0 && (lines[0].Kind == PatchHeader || blank(lines[0])) {
			lines = lines[1:]
		}
		for len(lines) > 0 && blank(lines[len(lines)-1]) {
			lines = lines[:len(lines)-1]
		}
	}
	if opt.Title == "" && !opt.Embedded {
		opt.Title = "Patch"
	}
	if opt.CopyLabel == "" {
		opt.CopyLabel = text("copyOutput")
	}
	root := ui.Column().Style(s.Overflow(s.Clip))
	if !opt.Embedded {
		contentFrame(root)
	}
	if opt.MaxHeight > 0 {
		height := PatchHeight(len(lines), opt.MaxHeight)
		if opt.Embedded {
			height = min(opt.MaxHeight, float32(len(lines))*t.Typography.CodeLineHeight+t.Metrics.FrameHeaderHeight)
		}
		if opt.Embedded && opt.Title == "" {
			height = min(opt.MaxHeight, max(t.IconButtonStyle(IconButtonInline).Target, float32(len(lines))*t.Typography.CodeLineHeight))
		}
		root.Style(s.Height(height))
	}
	root.Children(func() {
		frameHeader(root, opt.Embedded, opt.Title, opt.CopyLabel, false, func() { c.WriteClipboard(opt.Source) })
		gutter, oldWidth, newWidth := patchGutterWidth, patchLineNumberWidth, patchLineNumberWidth
		font := s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.CodeSize))
		if t.Touch {
			oldWidth, newWidth = 0, 0
			for _, line := range lines {
				if line.OldLine != nil {
					oldWidth = max(oldWidth, ui.ShapeText(strconv.Itoa(*line.OldLine), font, 0).Width)
				}
				if line.NewLine != nil {
					newWidth = max(newWidth, ui.ShapeText(strconv.Itoa(*line.NewLine), font, 0).Width)
				}
			}
			gutter = t.Space(8)
			for _, w := range []float32{oldWidth, newWidth} {
				if w > 0 {
					gutter += w + t.Space(2)
				}
			}
		}
		width := gutter
		indices := make([]int, len(lines))
		for i, line := range lines {
			indices[i] = i
			w := ui.ShapeText(line.Text, font, 0).Width
			width = max(width, w+gutter)
		}
		ui.List(indices, func(i int) int { return i }, func(i int, _ ui.ListRow) {
			line := lines[i]
			bg := s.Transparent
			sign := " "
			fg := t.Colors.Text
			switch line.Kind {
			case PatchAdded:
				bg = t.Colors.Added
				sign = "+"
			case PatchDeleted:
				bg = t.Colors.Deleted
				sign = "−"
			case PatchHeader:
				bg = t.Colors.Panel
				fg = t.Colors.Accent
			}
			row := ui.Row().Style(s.MinHeight(t.Metrics.CompactHeight), s.Gap(t.Space(2)), s.Background(bg))
			signColor := fg
			if t.Touch {
				row.Style(s.PaddingStart(t.Space(3)))
				if line.Kind == PatchAdded || line.Kind == PatchDeleted {
					signColor = t.Colors.Success
					if line.Kind == PatchDeleted {
						signColor = t.Colors.Danger
					}
					row.Draw(func(p *ui.Painter, r ui.Rect) { r.W = 2; p.Fill(r, signColor, 0) })
				}
			}
			row.Children(func() {
				for j, number := range []*int{line.OldLine, line.NewLine} {
					column := []float32{oldWidth, newWidth}[j]
					if column == 0 {
						continue
					}
					label := ""
					if number != nil {
						label = strconv.Itoa(*number)
					}
					t.TextRole(ui.Text(label).Unselectable().Style(s.Width(column), s.TextAlign(s.End)), TextCode).Style(s.TextColor(t.Colors.TextTertiary))
				}
				t.TextRole(ui.Text(sign).Unselectable().Style(s.Width(t.Space(3))), TextCode).Style(s.TextColor(signColor))
				t.TextRole(ui.Text(line.Text).Style(s.NoWrap(true)), TextCode).Style(s.TextColor(fg))
			})
		}).RowWidth(width).RowStyle(s.Padding(0)).Style(s.Grow(1), s.MinHeight(0), s.Padding(0), s.Gap(0)).Selectable()
	})
	return root
}
