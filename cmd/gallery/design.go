package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

// exportKit 用真实离屏窗口渲染三种尺寸下的明暗组件和浮层。
func exportKit(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for _, screen := range []struct {
		name  string
		w, h  float32
		touch bool
	}{{"phone", 390, 844, true}, {"ipad", 1194, 834, true}, {"desktop", 1280, 900, false}} {
		for _, mode := range []string{"light", "dark"} {
			theme, _ := kit.BuildTheme("workbench", "one", mode == "dark", kit.ThemeOptions{Touch: screen.touch})
			for _, scene := range []string{"overview", "left", "right", "select", "menu", "navbar-center", "activity"} {
				tt := ui.NewTester(func() {
					if scene == "navbar-center" || scene == "activity" {
						designTools(theme, scene, screen.name == "ipad")
						return
					}
					designPreview(theme)
				}, screen.w, screen.h)
				if screen.touch {
					tt.SetInsets(24, 0, 20, 0)
				}
				if scene != "overview" && scene != "navbar-center" && scene != "activity" {
					target := scene
					if scene == "select" {
						target = "界面模式"
					}
					if err := tt.Click(target); err != nil {
						tt.Close()
						return err
					}
					tt.Frame()
					tt.Advance(time.Second)
					tt.Frame()
				}
				f, err := os.Create(filepath.Join(dir, "kit-"+screen.name+"-"+mode+"-"+scene+".png"))
				if err != nil {
					tt.Close()
					return err
				}
				err = png.Encode(f, tt.Image())
				f.Close()
				tt.Close()
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// designPreview 复用工作台组件展示同一份列表、表单和文档。
func designPreview(t kit.Theme) {
	kit.ApplyTheme(t)
	left, right := ui.NewSignal(false), ui.NewSignal(false)
	menu := []kit.MenuItem{{Icon: kit.IconSearch, Title: "搜索对话"}, {Icon: kit.IconFolder, Title: "打开工作区"}, {Separator: true}, {Icon: kit.IconSettings, Title: "偏好设置"}}
	rows := func() {
		kit.ListRow(kit.ListRowOpt{Title: "OpenVaala", Group: true, Expanded: true, Buttons: []kit.IconAction{{Icon: kit.IconPlus, Label: "New"}, {Icon: kit.IconEllipsis, Label: "Project menu", Menu: menu}}})
		kit.ListRow(kit.ListRowOpt{Title: "移动端设计系统", Selected: true, Leading: func() { kit.StatusDot(t.Colors.Accent) }, Buttons: []kit.IconAction{{Icon: kit.IconEllipsis, Label: "Actions", Menu: menu}}})
		kit.ListRow(kit.ListRowOpt{Title: "Cache policy", Description: "缓存策略与失效机制", Meta: "↑12 ↓8"})
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Colors.Canvas), s.Gap(0)).Children(func() {
		kit.TitleBar(func() {
			kit.NavBar(kit.NavBarOpt{Leading: &kit.IconAction{Icon: kit.IconMenu, Label: "left", OnClick: func() { left.Set(true) }}, Title: "工作区", OnTitleClick: func() { left.Set(true) }, Trailing: []kit.IconAction{{Icon: kit.IconPanelRight, Label: "right", OnClick: func() { right.Set(true) }}, {Icon: kit.IconEllipsis, Label: "menu", Menu: menu}}})
		})
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(660), s.AlignSelf(s.Center), s.Grow(1), s.Gap(t.Space(2)), s.Padding(0, t.Space(4))).Children(func() {
			ui.Column().Style(s.Background(t.Colors.Panel), s.Gap(0)).Children(rows)
			ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
				for _, size := range []kit.IconButtonSize{kit.IconButtonNav, kit.IconButtonToolbar, kit.IconButtonRow, kit.IconButtonInline} {
					kit.IconButtonWith(kit.IconTerminal, "Console", kit.IconButtonOpt{Size: size})
				}
				kit.PrimaryButton("应用")
				kit.PrimaryButton("提交").Disabled(true)
			})
			kit.SettingSection("连接设置", func() {
				kit.FormRow(kit.FormRowOpt{Title: "服务地址", Kind: kit.FormKindText, Control: func() { kit.TextInput(ui.NewSignal("https://api.example.com/v1")).Label("Endpoint") }})
				kit.FormRow(kit.FormRowOpt{Title: "显示方式", Kind: kit.FormKindValue, Control: func() {
					kit.Select(ui.NewSignal("native"), kit.SelectOpt{Label: "界面模式", Options: []kit.SelectOption{{Value: "native", Label: "原生"}, {Value: "web", Label: "浏览器"}, {Value: "auto", Label: "跟随系统"}}})
				}})
			})
			kit.Markdown("# 阅读与排版\n\n## Cache policy 缓存策略\n\n### 配置示例\n\n> 缓存命中时直接返回结果。\n\n```go\nreturn cache.Get(key)\n```", kit.MarkdownOpt{})
		})
	})
	for _, side := range []kit.SheetSide{kit.SheetLeft, kit.SheetRight} {
		open := left
		if side == kit.SheetRight {
			open = right
		}
		kit.Sheet(open, side, 320, func() {
			kit.NavBar(kit.NavBarOpt{Title: "对话", OnTitleClick: func() {}, OnClose: func() { open.Set(false) }})
			rows()
		})
	}
}

// designTools 展示分栏浏览器地址和单块工具详情。
func designTools(t kit.Theme, scene string, split bool) {
	kit.ApplyTheme(t)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Colors.Canvas), s.Padding(0, t.Space(4))).Children(func() {
		if scene == "navbar-center" {
			ui.Row().Style(s.Align(s.Start), s.Gap(t.Space(4))).Children(func() {
				if split {
					ui.Column().Style(s.Width(320), s.Height(s.Fill), s.Background(t.Colors.Panel)).Children(func() {
						kit.NavBar(kit.NavBarOpt{Title: "对话", Leading: &kit.IconAction{Icon: kit.IconMenu, Label: "Menu"}, Trailing: []kit.IconAction{{Icon: kit.IconSquarePen, Label: "New"}}})
						kit.ListRow(kit.ListRowOpt{Title: "浏览器工作区", Icon: kit.IconMonitor, Selected: true})
					})
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					kit.NavBar(kit.NavBarOpt{Leading: &kit.IconAction{Icon: kit.IconMenu, Label: "Menu"}, Center: func() {
						kit.TextInputWith(ui.NewSignal("docs.example.com"), kit.InputOpt{Borderless: true}).Style(s.Background(t.Colors.Inset), s.Radius(t.Metrics.Radius), s.Padding(0, t.Space(3)))
					}, Trailing: []kit.IconAction{{Label: "Tabs", Count: func() int { return 3 }}, {Label: "More", Icon: kit.IconEllipsis}}})
				})
			})
			return
		}
		kit.NavBar(kit.NavBarOpt{Title: "工具调用", Leading: &kit.IconAction{Icon: kit.IconChevronLeft, Label: "Back"}})
		kit.ActivityCard(ui.NewSignal(true), kit.ActivityCardOpt{Icon: kit.IconTerminal, Title: "运行命令", Summary: "go test ./...", Tool: &kit.ActivityTool{Command: func() { t.TextRole(ui.Text("$ go test ./..."), kit.TextCode) }, Output: func() {
			t.TextRole(ui.Text("ok    example.com/app    0.041s\nok    example.com/ui     0.019s"), kit.TextCode)
		}, ArgumentsLabel: "完整参数", Arguments: func() { t.TextRole(ui.Text(`{"command":"go test ./..."}`), kit.TextCode) }}}, nil, nil)
	})
}
