---
title: Tabs
description: 连续页签条，以及 Dock 和终端里用的可关闭标签 Tab。
---

# Tabs

页签条。选中的页签用正文底色并断开底线，和下面的内容连成一片。

<Preview page="Tabs" :height="240">

<<< @/../cmd/gallery/tabs.go

</Preview>

## 用法

```go
import kit "github.com/VaalaCat/mygo-kit"
```

```go
tab := 0 // 选中页签的序号，由应用持有

kit.Tabs(c, &tab, []string{"常规", "编辑器", "高级"})
switch tab {
case 0:
	// 画“常规”的内容
}
```

`Tabs` 只画页签条，下面的内容由你按 `tab` 的值自己画。方向键切换页签由 MyGo 提供，焦点环只在键盘聚焦时出现，并且始终跟着选中的页签。

## 示例

### 可关闭的标签

`Tab` 画一个 Zed 风格的单个标签，常用于终端、编辑器这类可以多开的面板。它返回本帧是否点了标签、点了关闭按钮。选中、关闭后怎么处理都由调用方决定。

```go
kit.TabStrip(c, func() ([]ui.Element, int) {
	var tabs []ui.Element
	for i, session := range sessions {
		element, clicked, closed := kit.Tab(c.Key(session.ID), kit.TabOpt{
			Icon:       kit.IconTerminal,
			Title:      session.Title,
			Selected:   i == current,
			CloseLabel: "关闭",
		})
		tabs = append(tabs, element)
		if clicked {
			current = i
		}
		if closed {
			// 移除 session
		}
	}
	return tabs, current
}, nil)
```

放在 [Workspace](/zh/components/workspace) 的 `Panel.Header` 里时，标签和 Dock 标题栏同高，放不下会横向滚动。

## API

### Tabs

`func Tabs(c *ui.Context, selected *int, labels []string) ui.Element`

32 高的页签条，相邻页签之间由栏画一根线，右侧空白补一条底线。

- **selected** `*int`：选中页签的序号，由调用方持有。
- **labels** `[]string`：每个页签的文字，同时是可访问名称。

### TabStrip

`func TabStrip(c *ui.Context, tabs func() ([]ui.Element, int), actions func()) (tail ui.Element)`

`tabs` 返回本帧按顺序绘制的标签及选中序号，`actions` 可为空；`tail` 是追加标签的拖放落点。栏负责底线与栏内接缝。

### Tab

`func Tab(c *ui.Context, opt TabOpt) (element ui.Element, clicked, closed bool)`

返回标签命中区及点击/关闭结果。标签仅画背景、图标、标题和关闭按钮。

### TabOpt

- **Icon** `*ui.SVG`：标题前的图标，14。可以为 `nil`。
- **Title** `string`：标题，最宽 192，超出用省略号截断。
- **Selected** `bool`：是否选中。
- **CloseLabel** `string`：关闭按钮的可访问名称。
