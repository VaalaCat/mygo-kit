package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"github.com/VaalaCat/mygo/ui/editor"
)

// DiffOpt 设置差异视图的布局和外观。
type DiffOpt struct {
	Adaptive bool // 按容器宽度在单栏和双栏之间切换。
	Embedded bool // 撑满容器，不加外圆角。
}

// Diff 显示原生差异视图，按需切换布局并复用调用方持有的 DiffState。
func Diff(state *editor.DiffState, opt DiffOpt) ui.Element {
	// 1. 应用工作台的代码字体、配色和外框。
	t := GetTheme()
	colors := CodeTheme()
	colors.Added = t.Colors.Success
	colors.Deleted = t.Colors.Danger
	colors.Modified = t.Colors.Warning
	state.Theme = colors
	state.Font = editor.Font{Family: t.Typography.MonoFont, Size: t.Typography.CodeSize}
	state.LineHeight = 1.5
	attrs := []s.Attr{s.Overflow(s.Clip), s.Background(colors.Background)}
	if opt.Embedded {
		attrs = append(attrs, s.Width(s.Fill), s.Height(s.Fill))
	} else {
		attrs = append(attrs, s.Radius(t.Metrics.RadiusLarge))
	}

	// 2. 固定布局直接挂载；自适应布局只在容器跨过断点时重建正文。
	if !opt.Adaptive {
		return editor.DiffView(state).Style(attrs...)
	}
	container := ui.Column().Style(attrs...)
	size := container.Size()
	return container.Children(func() {
		ui.DynamicOn(func() editor.DiffLayout {
			width := size.Get().Width
			if width == 0 {
				return state.Layout
			}
			if width < workspaceNarrowWidth {
				return editor.DiffUnified
			}
			return editor.DiffSplit
		}, func(layout editor.DiffLayout) {
			// 1. 记录焦点归属，挂载新布局后恢复 Diff 内的焦点。
			hadFocus := ui.Untrack(container.FocusWithin)
			state.Layout = layout
			editor.DiffView(state).Style(s.Width(s.Fill), s.Height(s.Fill))
			if hadFocus {
				state.Focus()
			}
		})
	})
}

// CodeEditor 显示撑满容器的原生编辑器，使用工作台的代码字体和配色。
func CodeEditor(state *editor.State) ui.Element {
	// 1. 为调用方持有的编辑状态应用外观并挂载编辑器。
	t := GetTheme()
	state.Font = editor.Font{Family: t.Typography.MonoFont, Size: t.Typography.CodeSize}
	state.Theme = CodeTheme()
	return editor.View(state).Style(s.Width(s.Fill), s.Height(s.Fill))
}

// CodeTheme 将语义代码颜色映射到 MyGo 编辑器。
func CodeTheme() *editor.Theme {
	// 1. 只替换已有语法颜色，不维护另一份文本或高亮状态。
	c := ui.Current()
	t := GetTheme()
	colors := editor.DefaultTheme(ui.Untrack(c.Theme))
	colors.Background = t.Colors.Canvas
	colors.LineNumber = t.Colors.TextTertiary
	colors.Text = t.Colors.Text
	for _, entry := range []struct {
		kind  editor.TokenKind
		color s.Color
	}{{editor.TokenKeyword, t.Syntax.Keyword}, {editor.TokenString, t.Syntax.String}, {editor.TokenFunction, t.Syntax.Function}, {editor.TokenType, t.Syntax.Type}, {editor.TokenNumber, t.Syntax.Number}, {editor.TokenComment, t.Syntax.Comment}, {editor.TokenProperty, t.Syntax.Property}, {editor.TokenOperator, t.Syntax.Operator}} {
		colors.Tokens[entry.kind].Color = entry.color
	}
	return colors
}
