package main

import (
	"flag"
	"log"
	"os"
	"sort"
	"strconv"

	"github.com/VaalaCat/mygo"
	kit "github.com/VaalaCat/mygo-kit"
	_ "github.com/VaalaCat/mygo/locales/zh-Hans"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// page 是画廊里的一页，每个组件在自己的文件里注册一页。
type page struct {
	name  string
	order int
	// full 为真时页面占据整个窗口，自己负责顶栏和返回按钮。
	full bool
	view func()
}

type gallery struct {
	dark    *ui.Signal[bool]
	current *ui.Signal[string]
	nav     *ui.Signal[float32]
	// embed 为真时只画当前页，不画画廊外壳，配色跟随系统或嵌入页面的暗色设置；文档站的预览用这个模式。
	embed bool
}

var (
	pages []page
	app   = &gallery{nav: ui.NewSignal(float32(188)), dark: ui.NewSignal(false), current: ui.NewSignal("Overview")}
)

// register 在包初始化时登记一页；order 决定侧栏顺序。
func register(p page) { pages = append(pages, p) }

// showPage 切换到指定页面。
func showPage(name string) { app.current.Set(name) }

// main 创建无业务依赖的原生组件画廊。
//
//	go run ./cmd/gallery                       # 完整画廊
//	go run ./cmd/gallery -page Button -embed   # 只显示 Button 页，文档站预览的样子
//	go run ./cmd/gallery -lang zh-Hans         # 中文界面
func main() {
	// 1. 页面按 order 排序；起始页和嵌入模式来自命令行参数，浏览器里由页面的 go.argv 传入。
	sort.SliceStable(pages, func(i, j int) bool { return pages[i].order < pages[j].order })
	pageName := flag.String("page", os.Getenv("KIT_PAGE"), "起始页名称，例如 Button")
	flag.BoolVar(&app.embed, "embed", false, "只显示起始页，不显示画廊外壳")
	language := flag.String("lang", "", "界面语言：en 或 zh-Hans；不填时跟随系统")
	export := flag.String("export-kit", "", "导出设计系统的跨端图库到指定目录")
	flag.Parse()
	if err := kit.RegisterFonts(); err != nil {
		panic(err)
	}
	if *export != "" {
		if err := exportKit(*export); err != nil {
			log.Fatal(err)
		}
		return
	}
	app.dark.Set(os.Getenv("KIT_DARK") == "1")
	app.current.Set(pages[0].name)
	if *pageName != "" {
		app.current.Set(*pageName)
	}
	// 2. 原生循环和系统窗口仍由应用自己持有。
	mygo.App.SetName("mygo-kit-gallery")
	mygo.App.SetLanguages("en", "zh-Hans")
	if *language != "" {
		mygo.App.SetLocale(*language)
	}
	mygo.App.WhenReady(func() {
		width := 1180
		if value, err := strconv.Atoi(os.Getenv("KIT_WIDTH")); err == nil && value > 0 {
			width = value
		}
		mygo.NewWindow(mygo.WindowOptions{Title: "MyGo Kit — Native workspace", Width: width, Height: 760, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// view 应用主题并绘制当前页面；全窗口页面不带画廊外壳。
func view() {
	// 1. 主题变化时重建页面外观，嵌入模式跟随系统。
	c := ui.Current()
	kit.Themed(func() kit.Theme {
		dark := app.dark.Get()
		if app.embed {
			dark = c.Theme().Dark
		}
		if dark {
			return kit.OneDark()
		}
		return kit.OneLight()
	}, func() {
		// 2. 普通页面共用外壳，切页只替换内容和选中行。
		theme := kit.GetTheme()
		current := ui.NewMemo(func() *page {
			name := app.current.Get()
			for i := range pages {
				if pages[i].name == name {
					return &pages[i]
				}
			}
			return &pages[0]
		})
		ui.Show(func() bool { return current.Get().full || app.embed }, func() {
			ui.DynamicOn(current.Get, func(p *page) {
				if p.full {
					p.view()
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0), s.Background(theme.Colors.Canvas)).Children(p.view)
			})
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0)).Children(func() {
				kit.Header(t("mygo-kit  /  Native workspace"), func() {
					kit.Button(t("◐ Theme")).OnClick(func() {
						app.dark.Set(!app.dark.Peek())
					})
					kit.Button("EN / 中文").OnClick(func() {
						if c.Locale() == "zh-Hans" {
							mygo.App.SetLocale("en")
						} else {
							mygo.App.SetLocale("zh-Hans")
						}
					})
					kit.Button(t("Close")).OnClick(func() {
						mygo.App.Quit()
					})
				})
				kit.Split(app.nav, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Colors.Panel)).Children(func() {
						kit.Header(t("COMPONENTS"), nil)
						ui.ScrollView().Style(s.Grow(1)).Children(func() {
							for _, p := range pages {
								ui.DynamicOn(func() bool { return current.Get().name == p.name }, func(selected bool) {
									kit.ListRow(kit.ListRowOpt{Title: p.name, Selected: selected}).OnClick(func() { showPage(p.name) })
								})
							}
						})
						theme.TextRole(ui.Text("Go  MyGo 1.0"), kit.TextCaption).Style(s.Padding(12), s.TextColor(theme.Colors.TextSecondary))
					})
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.DynamicOn(current.Get, func(p *page) { kit.Header(p.name, nil); p.view() })
					})
				}).Style(s.Grow(1))
				kit.StatusBar(func() {
					ui.Text(t("● Ready")).Style(s.TextColor(theme.Colors.Success))
					ui.Spacer()
					prefix := t("Native UI  ·  ")
					ui.Text(func() string { return prefix + current.Get().name })
				})
			})
		})
		kit.ToastHost()
	})
}

// pageBody 绘制页面常用的可滚动内容区。
func pageBody(content func()) {
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Padding(24), s.Gap(16)).Children(content)
	})
}

// sectionTitle 绘制页面里的小节标题。
func sectionTitle(title string) {
	kit.GetTheme().TextRole(ui.Text(title), kit.TextUI)
}
