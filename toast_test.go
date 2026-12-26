package kit

import (
	"image"
	"testing"
	"time"

	"github.com/VaalaCat/mygo/ui"
)

// TestToast 验证通知的关闭按钮是 20 见方的紧凑按钮，点击后通知消失。
func TestToast(t *testing.T) {
	// 1. 每种语义各弹出一条通知。
	tests := []struct {
		name string
		kind ToastKind
	}{
		{"info", ToastInfo},
		{"success", ToastSuccess},
		{"error", ToastError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			shown := false
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				if !shown {
					shown = true
					ShowToast(ToastOpt{Title: "Saved", Description: "detail", Kind: test.kind})
				}
				ToastHost()
			}, 600, 400)
			tt.Frame()
			tt.Frame()
			closeButton, ok := tt.Find("Close")
			if !ok || closeButton.W != 28 || closeButton.H != 28 {
				t.Fatalf("close=%v ok=%v texts=%v", closeButton, ok, tt.Texts())
			}
			if err := tt.Click("Close"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if tt.HasText("Saved") {
				t.Fatal("toast still shown")
			}
		})
	}
}

// TestToastPlacement 验证通知在右上角、顶栏下方留 8，最新的在最上面；没有顶栏时从窗口顶部留 8。
func TestToastPlacement(t *testing.T) {
	// 1. 顶栏高度取 36 与系统顶栏的较大值；位置含 1 的边线和 12 的内边距；系统顶栏更高时跟随系统；没有 TitleBar 时不让出顶栏位置。
	tests := []struct {
		name     string
		titleBar bool
		bar      float32
		titles   []string
		wantY    float32
	}{
		{"no-title-bar", false, 0, []string{"only"}, 8 + 1 + 14},
		{"default-title-bar", true, 0, []string{"only"}, 36 + 8 + 1 + 14},
		{"taller-system-title-bar", true, 52, []string{"only"}, 52 + 8 + 1 + 14},
		{"newest-on-top", true, 0, []string{"older", "newer"}, 36 + 8 + 1 + 14},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			shown := false
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				if test.titleBar {
					TitleBar(func() {})
				}
				if !shown {
					shown = true
					for _, title := range test.titles {
						ShowToast(ToastOpt{Title: title, Kind: ToastInfo})
					}
				}
				ToastHost()
			}, 600, 400)
			tt.SetTitleBar(ui.TitleBar{Height: test.bar})
			tt.Frame()
			first, ok := tt.Find(test.titles[len(test.titles)-1])
			if !ok {
				t.Fatalf("toast missing: %v", tt.Texts())
			}
			closeInfo, ok := tt.AccessByRole(ui.RoleButton, "Close")
			if !ok {
				t.Fatal("未找到最前面的关闭按钮")
			}
			closeButton := closeInfo.Bounds
			if closeButton.X+closeButton.W != 600-16-1-14 {
				t.Fatalf("right edge %v", closeButton.X+closeButton.W)
			}
			if len(test.titles) == 1 && closeButton.Y != test.wantY {
				t.Fatalf("top %v want %v", closeButton.Y, test.wantY)
			}
			if len(test.titles) == 2 {
				older, _ := tt.Find(test.titles[0])
				if !(first.Y < older.Y) {
					t.Fatalf("newer %v is not above older %v", first.Y, older.Y)
				}
			}
		})
	}
}

// TestToastNeedsNoManualRedraw 验证空闲窗口里添加的通知立即出现，到期后自己消失。
func TestToastNeedsNoManualRedraw(t *testing.T) {
	// 1. ToastHost 先绘制，通知是在它之后添加的，只有请求下一帧才能显示。
	tests := []struct {
		name    string
		kind    ToastKind
		advance time.Duration
	}{
		{"info-expires-after-4s", ToastInfo, 5 * time.Second},
		{"error-stays-longer-and-expires-after-8s", ToastError, 9 * time.Second},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			add := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ToastHost()
				ui.Watch(add.Get, func(show, _ bool) {
					if show {
						ShowToast(ToastOpt{Title: "Saved", Kind: test.kind})
					}
				})
			}, 600, 400)
			add.Set(true)
			tt.Frame()
			if !tt.HasText("Saved") {
				t.Fatalf("toast not shown without another frame: %v", tt.Texts())
			}
			if test.kind == ToastError {
				tt.Advance(5 * time.Second)
				if !tt.HasText("Saved") {
					t.Fatal("error toast expired too early")
				}
			}
			tt.Advance(test.advance)
			if tt.HasText("Saved") {
				t.Fatal("toast did not expire in an idle window")
			}
		})
	}
}

// TestToastPointerRouting 验证空白区域的点击穿过通知层，卡片操作仍可点击。
func TestToastPointerRouting(t *testing.T) {
	clicks, actions := 0, 0
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		TitleBar(func() {
			Button("Title action").OnClick(func() { clicks++ })
			Button("Notify").OnClick(func() { ShowToast(ToastOpt{Title: "Saved", Action: "Undo", OnAction: func() { actions++ }}) })
		})
		ToastHost()
	}, 700, 400)
	defer tt.Close()
	for _, step := range []struct {
		target          string
		clicks, actions int
	}{{"Title action", 1, 0}, {"Notify", 1, 0}, {"Title action", 2, 0}, {"Undo", 2, 1}, {"Title action", 3, 1}} {
		if err := tt.Click(step.target); err != nil || clicks != step.clicks || actions != step.actions {
			t.Fatalf("after %s: clicks=%d actions=%d err=%v", step.target, clicks, actions, err)
		}
	}
}

// TestToastTouchDismiss 检查横拖只关闭当前卡片，不把拖动当成操作点击。
func TestToastTouchDismiss(t *testing.T) {
	for _, tc := range []struct {
		name            string
		dx, dy          float32
		cancel, dismiss bool
	}{
		{"left", -128, 0, false, true},
		{"right from action", 128, 0, false, true},
		{"short fast", 34, 0, false, false},
		{"cancel long", -128, 0, true, false},
		{"diagonal vertical", 18, 96, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actions := 0
			theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ToastHost()
				ShowToast(ToastOpt{Title: "Other notification"})
				ShowToast(ToastOpt{Title: "Target notification", Action: "Undo", OnAction: func() { actions++ }})
			}, 390, 844)
			defer tt.Close()
			tt.Advance(300 * time.Millisecond)
			before, exists := tt.Find("Target notification")
			action, ok := tt.Find("Undo")
			if !exists || !ok {
				t.Fatal(tt.Texts())
			}
			p := action.Center()
			tt.FingerDown(p)
			p.X += tc.dx
			p.Y += tc.dy
			tt.FingerMove(p)
			dragged, ok := tt.Find("Target notification")
			wantX := before.X + tc.dx
			if tc.dy != 0 {
				wantX = before.X
			}
			if !ok || dragged.X != wantX || dragged.Y != before.Y {
				t.Fatalf("before=%v dragged=%v want X=%v", before, dragged, wantX)
			}
			if tc.cancel {
				tt.FingerCancel()
			} else {
				tt.FingerUp(p)
			}
			tt.Advance(300 * time.Millisecond)
			after, visible := tt.Find("Target notification")
			if visible == tc.dismiss || visible && after != before || actions != 0 || !tt.HasText("Other notification") {
				t.Fatalf("after=%v visible=%t actions=%d %v", after, visible, actions, tt.Texts())
			}
			if visible {
				action, _ = tt.Find("Undo")
				tt.FingerDown(action.Center())
				tt.FingerUp(action.Center())
				if actions != 1 || tt.HasText("Target notification") {
					t.Fatalf("after Undo actions=%d %v", actions, tt.Texts())
				}
			}
		})
	}
}

// TestToastTimeoutDuringTouch 拖动中超时后，抬手不会关闭新通知或误触其操作。
func TestToastTimeoutDuringTouch(t *testing.T) {
	theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: true})
	add := ui.NewSignal(false)
	var actions int
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ToastHost()
		ShowToast(ToastOpt{Title: "Expiring"})
		ui.Watch(add.Get, func(show, _ bool) {
			if show {
				ShowToast(ToastOpt{Title: "Next", Action: "Undo", OnAction: func() { actions++ }})
			}
		})
	}, 390, 844)
	defer tt.Close()
	tt.Advance(2 * time.Second)
	box, ok := tt.Find("Expiring")
	if !ok {
		t.Fatal(tt.Texts())
	}
	p := box.Center()
	tt.FingerDown(p)
	p.X -= 120
	tt.FingerMove(p)
	tt.Advance(3 * time.Second)
	if tt.HasText("Expiring") {
		t.Fatal("触控拖动中到期的提示仍未卸载")
	}
	add.Set(true)
	tt.Frame()
	tt.FingerUp(p)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Next") || actions != 0 {
		t.Fatalf("旧提示的抬手影响了新提示：actions=%d，%v", actions, tt.Texts())
	}
}

// TestToastStack 检查同栈中卡片的层次、悬停或轻点展开与独立操作。
func TestToastStack(t *testing.T) {
	for _, touch := range []bool{false, true} {
		name := "desktop"
		if touch {
			name = "touch"
		}
		t.Run(name, func(t *testing.T) {
			var counts [4]int
			warning := ui.NewSignal(true)
			add := ui.NewSignal(false)
			theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: touch})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				Button("Outside").OnClick(func() { counts[3]++ })
				ToastHostWithNotice(func() ui.Rect { return ui.Rect{Y: 80} }, func(draw func(ToastNoticeOpt)) {
					ui.Show(warning, func() {
						draw(ToastNoticeOpt{Title: "Reconnecting to the remote machine in the workshop", Dismiss: func() { warning.Set(false) }, Actions: func() { Button("Retry").OnClick(func() { counts[2]++ }) }})
					})
				})
				ui.Watch(add.Get, func(show, _ bool) {
					if show {
						ShowToast(ToastOpt{Title: "Older", Description: "One extra line", Action: "Open", OnAction: func() { counts[0]++ }})
						ShowToast(ToastOpt{Title: "Newest", Action: "Undo", OnAction: func() { counts[1]++ }})
					}
				})
			}, 390, 844)
			defer tt.Close()
			add.Set(true)
			tt.Advance(300 * time.Millisecond)
			const reconnect = "Reconnecting to the remote machine in the workshop"
			front, _ := tt.Find("Newest")
			middle, _ := tt.Find("Older")
			back, _ := tt.Find(reconnect)
			if front.Empty() || middle.Empty() || back.Empty() || !(front.W > middle.W && middle.W > back.W && front.Y < middle.Y && middle.Y < back.Y) {
				t.Fatalf("叠卡顺序错误：%v %v %v", front, middle, back)
			}
			for _, label := range []string{"Open", "Retry"} {
				if _, ok := tt.AccessByRole(ui.RoleButton, label); ok {
					t.Fatalf("收起时 %q 仍可访问", label)
				}
			}
			tap := func(p ui.Point) { tt.FingerDown(p); tt.FingerUp(p) }
			if touch {
				tap(ui.Point{X: front.X + 40, Y: front.Y + 12})
			} else {
				tt.MoveTo(front.Center())
			}
			tt.Advance(300 * time.Millisecond)
			middle, _ = tt.Find("Older")
			back, _ = tt.Find(reconnect)
			front, _ = tt.Find("Newest")
			if front.Y+front.H >= middle.Y || middle.Y+middle.H >= back.Y || front.W != middle.W || front.W != back.W {
				t.Fatalf("展开后卡片没用真实高度排开：%v %v %v", front, middle, back)
			}
			retry, ok := tt.AccessByRole(ui.RoleButton, "Retry")
			if !ok || !back.Contains(retry.Bounds.Center()) {
				t.Fatalf("展开后重试不可达：%v", retry)
			}
			if touch {
				tap(retry.Bounds.Center())
			} else if err := tt.Click("Retry"); err != nil {
				t.Fatal(err)
			}
			if counts[2] != 1 || !warning.Peek() {
				t.Fatalf("重试误关了常驻通知：%v", counts)
			}
			undo, ok := tt.AccessByRole(ui.RoleButton, "Undo")
			if !ok {
				t.Fatal(tt.Texts())
			}
			if touch {
				tap(undo.Bounds.Center())
			} else if err := tt.Click("Undo"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if counts[1] != 1 || tt.HasText("Newest") {
				t.Fatalf("普通通知操作错误：%v %v", counts, tt.Texts())
			}
			outside, _ := tt.Find("Outside")
			if touch {
				tap(outside.Center())
			} else if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if counts[3] != 1 {
				t.Fatalf("外部按钮未收到点击：%v", counts)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Retry"); ok {
				t.Fatal("外部点击后仍展开")
			}
		})
	}
}

// TestToastSwipeInterrupted 检查回弹中再拖并取消，以及滑出途中旋转窗口。
func TestToastSwipeInterrupted(t *testing.T) {
	for _, test := range []struct {
		name   string
		rotate bool
	}{{"catch bounce then cancel", false}, {"resize during exit", true}} {
		t.Run(test.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() { ApplyTheme(theme); ToastHost(); ShowToast(ToastOpt{Title: "通知"}) }, 390, 844)
			defer tt.Close()
			tt.Advance(300 * time.Millisecond)
			before, _ := tt.Find("通知")
			p := before.Center()
			tt.FingerDown(p)
			if test.rotate {
				p.X -= 135
			} else {
				p.X -= 48
			}
			tt.FingerMove(p)
			tt.FingerUp(p)
			if test.rotate {
				tt.Resize(844, 390)
				tt.Advance(400 * time.Millisecond)
				if tt.HasText("通知") {
					t.Fatal("旋转后横滑退出没有卸载通知")
				}
				return
			}
			mid, ok := tt.Find("通知")
			if !ok || mid.X >= before.X {
				t.Fatalf("未在回弹中：%v → %v", before, mid)
			}
			p = mid.Center()
			tt.FingerDown(p)
			p.X -= 60
			tt.FingerMove(p)
			tt.FingerCancel()
			tt.Advance(450 * time.Millisecond)
			if after, ok := tt.Find("通知"); !ok || after != before {
				t.Fatalf("再次拖动取消未回到原位：%v → %v", before, after)
			}
		})
	}
}

// TestToastSingleRowAlignment 检查通知中线、手机边距，以及桌面关闭按钮的同心内距。
func TestToastSingleRowAlignment(t *testing.T) {
	for _, test := range []struct {
		name                     string
		touch, reconnect, action bool
	}{
		{"touch action", true, false, true}, {"touch no action", true, false, false}, {"touch reconnect", true, true, true},
		{"desktop action", false, false, true}, {"desktop reconnect", false, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: test.touch})
			const title = "Connecting…"
			var action string
			if test.action {
				action = "Retry"
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				if test.reconnect {
					ToastHostWithNotice(nil, func(draw func(ToastNoticeOpt)) {
						draw(ToastNoticeOpt{Title: title, Dismiss: func() {}, Actions: func() { ToastAction(action) }})
					})
				} else {
					ToastHost()
					ShowToast(ToastOpt{Title: title, Action: action})
				}
			}, 390, 844)
			defer tt.Close()
			tt.Advance(300 * time.Millisecond)
			card, cardOK := tt.AccessByRole(ui.RoleStatus, title)
			label, labelOK := tt.AccessByRole(ui.RoleText, title)
			if !cardOK || !labelOK || label.Bounds.Center().Y != card.Bounds.Center().Y {
				t.Fatalf("正文未在卡片中线：%v %v", card.Bounds, label.Bounds)
			}
			close, closeOK := tt.AccessByRole(ui.RoleButton, "Close")
			if test.touch {
				if closeOK || card.Bounds.X != 16 || card.Bounds.W != 358 {
					t.Fatalf("手机关闭位或边距错误：卡片 %v，关闭 %v", card.Bounds, closeOK)
				}
			} else {
				p := close.Bounds.Center()
				if !closeOK || p.Y != card.Bounds.Center().Y || card.Bounds.X+card.Bounds.W-p.X != p.Y-card.Bounds.Y {
					t.Fatalf("桌面关闭位未与卡片等距：%v %v", card.Bounds, close.Bounds)
				}
			}
			if test.action {
				action, ok := tt.AccessByRole(ui.RoleButton, action)
				if !ok || action.Bounds.Center().Y != card.Bounds.Center().Y || test.touch && (action.Bounds.H < 44 || card.Bounds.X+card.Bounds.W-action.Bounds.X-action.Bounds.W > 17) {
					t.Fatalf("操作中线或热区错误：%v %v", card.Bounds, action.Bounds)
				}
			}
		})
	}
}

// TestToastRestoredStackOrder 检查补挂旧通知和移除悬停卡都不改变剩余层次。
func TestToastRestoredStackOrder(t *testing.T) {
	for _, hover := range []bool{false, true} {
		t.Run(map[bool]string{false: "ordered after refill", true: "hovered card removed"}[hover], func(t *testing.T) {
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				ToastHost()
				for _, title := range []string{"A", "B", "C", "D"} {
					ShowToast(ToastOpt{Title: title, Action: "Action " + title})
				}
			}, 600, 400)
			defer tt.Close()
			tt.Advance(300 * time.Millisecond)
			if hover {
				r, _ := tt.Find("D")
				tt.MoveTo(r.Center())
				tt.Advance(250 * time.Millisecond)
			}
			front, ok := tt.Find("D")
			if !ok {
				t.Fatal(tt.Texts())
			}
			tt.ClickAt(ui.Point{X: front.X + front.W - 30, Y: front.Center().Y})
			tt.MoveTo(ui.Point{X: 10, Y: 300})
			tt.Advance(300 * time.Millisecond)
			if _, ok := tt.AccessByRole(ui.RoleStatus, "C"); !ok {
				t.Fatalf("关闭 D 后 C 不在最前：%v", tt.Texts())
			}
			for _, label := range []string{"A", "B", "D"} {
				if _, ok := tt.AccessByRole(ui.RoleStatus, label); ok {
					t.Fatalf("不应还有可访问的 %s：%v", label, tt.Texts())
				}
			}
		})
	}
}

// TestToastSwipeWithNewNotice 检查滑出已提交后插入的新卡不阻止旧卡卸载。
func TestToastSwipeWithNewNotice(t *testing.T) {
	theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: true})
	add := ui.NewSignal(false)
	warning := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ApplyTheme(theme)
		ToastHostWithNotice(nil, func(draw func(ToastNoticeOpt)) {
			ui.Show(warning, func() { draw(ToastNoticeOpt{Title: "Reconnecting", Dismiss: func() { warning.Set(false) }}) })
		})
		ui.Watch(add.Get, func(v, _ bool) {
			if v {
				ShowToast(ToastOpt{Title: "New"})
			}
		})
	}, 390, 844)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)
	r, _ := tt.Find("Reconnecting")
	p := r.Center()
	tt.FingerDown(p)
	p.X -= 120
	tt.FingerMove(p)
	tt.FingerUp(p)
	add.Set(true)
	tt.Advance(300 * time.Millisecond)
	if warning.Peek() || tt.HasText("Reconnecting") || !tt.HasText("New") {
		t.Fatalf("新通知干扰了旧提示的退出：%v", tt.Texts())
	}
}

// TestToastStackScroll 检查矮窗口展开后能滚到最老通知的操作，栈外仍交给页面。
func TestToastStackScroll(t *testing.T) {
	for _, touch := range []bool{false, true} {
		t.Run(map[bool]string{false: "desktop", true: "touch"}[touch], func(t *testing.T) {
			theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: touch})
			undo := 0
			width := float32(1024)
			if touch {
				width = 390
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ToastHostWithNotice(func() ui.Rect { return ui.Rect{Y: 80} }, nil)
				for _, title := range []string{"Oldest", "Middle", "Newest"} {
					ShowToast(ToastOpt{Title: title, Description: "Longer description which wraps to two lines in the capped notification width.", Action: "Undo " + title, OnAction: func() { undo++ }})
				}
			}, width, 240)
			defer tt.Close()
			tt.Advance(300 * time.Millisecond)
			front, _ := tt.Find("Newest")
			p := ui.Point{X: front.X + 60, Y: front.Y + 30}
			if touch {
				tt.FingerDown(p)
				tt.FingerUp(p)
			} else {
				tt.MoveTo(p)
			}
			tt.Advance(300 * time.Millisecond)
			before, ok := tt.Find("Undo Oldest")
			if !ok || before.Center().Y < 240 {
				t.Fatalf("探针未产生溢出：%v", before)
			}
			if touch {
				for range 2 {
					p.Y = 210
					tt.FingerDown(p)
					p.Y = 110
					tt.FingerMove(p)
					tt.Advance(160 * time.Millisecond)
					tt.FingerUp(p)
				}
			} else {
				tt.Scroll(p, 0, 320)
			}
			tt.Advance(300 * time.Millisecond)
			after, ok := tt.Find("Undo Oldest")
			if !ok || after.Center().Y >= 240 || after.Center().Y <= 80 {
				t.Fatalf("没滚到最老通知：%v → %v", before, after)
			}
			if touch {
				tt.FingerDown(after.Center())
				tt.FingerUp(after.Center())
			} else if err := tt.Click("Undo Oldest"); err != nil {
				t.Fatal(err)
			}
			if undo != 1 {
				t.Fatalf("最老通知操作未执行：%d", undo)
			}
		})
	}
}

// TestToastTouchActionFace 检查实际按压底框的直边等距，以及右下角确有圆弧。
func TestToastTouchActionFace(t *testing.T) {
	for _, test := range []struct {
		name, title       string
		notice, multiline bool
	}{
		{"regular", "Saved", false, false},
		{"reconnect", "Reconnecting…", true, false},
		{"wrapped actions", "正在重连「覆盖北区开发环境、历史验证及对话回放的远程服务器」…", true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: true})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				if test.notice {
					ToastHostWithNotice(nil, func(draw func(ToastNoticeOpt)) {
						draw(ToastNoticeOpt{Title: test.title, Dismiss: func() {}, Actions: func() {
							if test.multiline {
								ToastAction("切回本机")
							}
							ToastAction("Retry")
						}})
					})
				} else {
					ToastHost()
					ShowToast(ToastOpt{Title: test.title, Action: "Retry"})
				}
			}, 390, 400)
			defer tt.Close()
			tt.Advance(300 * time.Millisecond)
			card, cardOK := tt.AccessByRole(ui.RoleStatus, test.title)
			action, actionOK := tt.AccessByRole(ui.RoleButton, "Retry")
			if !cardOK || !actionOK {
				t.Fatal(tt.Texts())
			}
			before := tt.Image()
			tt.FingerDown(action.Bounds.Center())
			after := tt.Image()
			tt.FingerCancel()
			var face image.Rectangle
			for x := int(action.Bounds.X); x < int(action.Bounds.X+action.Bounds.W); x++ {
				for y := int(action.Bounds.Y); y < int(action.Bounds.Y+action.Bounds.H); y++ {
					if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
						face = face.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			right := int(card.Bounds.X+card.Bounds.W) - face.Max.X
			below := int(card.Bounds.Y+card.Bounds.H) - face.Max.Y
			if face.Empty() || right != below || !test.multiline && right != face.Min.Y-int(card.Bounds.Y) {
				t.Fatalf("可见底框与卡边不等距：face=%v card=%v right=%d below=%d", face, card.Bounds, right, below)
			}
			if before.RGBAAt(face.Max.X-1, face.Max.Y-1) != after.RGBAAt(face.Max.X-1, face.Max.Y-1) {
				t.Fatalf("底框右下角没有圆弧：%v", face)
			}
		})
	}
}

// TestToastLeadingAlignment 检查首图标墨迹的边距与多行标题的起点。
func TestToastLeadingAlignment(t *testing.T) {
	for _, test := range []struct {
		name, title, description string
		touch, reconnect, single bool
	}{
		{"touch regular", "Saved", "", true, false, true},
		{"touch reconnect", "Reconnecting…", "", true, true, true},
		{"touch description", "Saved", "Changes kept on this device.", true, false, false},
		{"touch long title", "Reconnecting to the remote machine in the workshop with the long server name…", "", true, true, false},
		{"desktop regular", "Saved", "", false, false, true},
		{"desktop reconnect", "Reconnecting…", "", false, true, true},
		{"desktop description", "Saved", "Changes kept on this device.", false, false, false},
		{"desktop long title", "Reconnecting to the remote machine in the workshop with the long server name…", "", false, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			theme, _ := BuildTheme("floating", "neutral", false, ThemeOptions{Touch: test.touch})
			tone := theme.Colors.Accent
			if test.reconnect {
				tone = theme.Colors.Warning
			}
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				if test.reconnect {
					ToastHostWithNotice(nil, func(draw func(ToastNoticeOpt)) {
						draw(ToastNoticeOpt{Title: test.title, Dismiss: func() {}, Actions: func() { ToastAction("Retry") }})
					})
				} else {
					ToastHost()
					ShowToast(ToastOpt{Title: test.title, Description: test.description, Action: "Undo"})
				}
			}, 390, 400)
			defer tt.Close()
			tt.SetScale(2)
			tt.Advance(300 * time.Millisecond)
			card, cardOK := tt.AccessByRole(ui.RoleStatus, test.title)
			label, labelOK := tt.AccessByRole(ui.RoleText, test.title)
			if !cardOK || !labelOK {
				t.Fatal(tt.Texts())
			}
			pixels := tt.Image()
			var ink image.Rectangle
			x0, y0 := int(2*card.Bounds.X), int(2*card.Bounds.Y)
			for x := x0; x < int(2*label.Bounds.X); x++ {
				for y := y0; y < int(2*(card.Bounds.Y+card.Bounds.H)); y++ {
					c := pixels.RGBAAt(x, y)
					if int(c.R)-int(tone.R) < 18 && int(c.R)-int(tone.R) > -18 && int(c.G)-int(tone.G) < 18 && int(c.G)-int(tone.G) > -18 && int(c.B)-int(tone.B) < 18 && int(c.B)-int(tone.B) > -18 {
						ink = ink.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if ink.Empty() {
				t.Fatal("没有画出首图标")
			}
			x, y := float32(ink.Min.X+ink.Max.X)/4, float32(ink.Min.Y+ink.Max.Y)/4
			left, firstLine := x-card.Bounds.X, label.Bounds.Y+12
			if left < 28 || left > 30 || y < firstLine-1 || y > firstLine+1 || label.Bounds.X-card.Bounds.X != 45 {
				t.Fatalf("首图标或第一行不齐：卡片 %v，墨迹中心 (%v,%v)，标题 %v", card.Bounds, x, y, label.Bounds)
			}
			if test.single {
				if top := y - card.Bounds.Y; top < left-1 || top > left+1 || card.Bounds.H-top < left-1 || card.Bounds.H-top > left+1 {
					t.Fatalf("单行首图标没有到卡片三边等距：左 %.2f，上 %.2f，下 %.2f", left, top, card.Bounds.H-top)
				}
			}
		})
	}
}
