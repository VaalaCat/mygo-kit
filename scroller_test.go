package kit

import (
	"bytes"
	"fmt"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"image"
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// TestMessageScroller 验证跟随尾部、上滚后的回到底部按钮和到顶通知。
func TestMessageScroller(t *testing.T) {
	// 1. 每项用同一份 200 行列表，行高固定便于滚动。

	newScroller := func(state **ui.ListElement[int, int], top *int) *ui.Tester {
		return ui.NewTester(func() {
			theme := OneLight()
			theme.Motion.Reduced = true
			ApplyTheme(theme)
			items := make([]int, 200)
			for i := range items {
				items[i] = i
			}
			*state = MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{OnReachTop: func() { *top++ }}, func(i int, _ MessageListRow) {
				ui.Textf("message %03d", i).Style(s.Height(28))
			})
		}, 400, 300)
	}
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"jump button appears after scrolling up and returns to end", func(t *testing.T) {
			var state *ui.ListElement[int, int]
			top := 0
			tt := newScroller(&state, &top)
			if !state.AtEnd() || !tt.HasText("message 199") {
				t.Fatal("not following end", tt.Texts())
			}
			if _, ok := tt.Find("Jump to latest"); !ok || tt.Click("Jump to latest") == nil {
				t.Fatal("jump button unmounted or clickable at end")
			}
			tt.Scroll(ui.Point{X: 200, Y: 150}, 0, -400)
			if state.AtEnd() {
				t.Fatal("still at end")
			}
			if _, ok := tt.Find("Jump to latest"); !ok {
				t.Fatal("jump button missing")
			}
			if err := tt.Click("Jump to latest"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(2 * time.Second)
			tt.Frame()
			if !state.AtEnd() || !tt.HasText("message 199") {
				t.Fatalf("did not return to end end=%v last=%v", state.AtEnd(), tt.HasText("message 199"))
			}
			if _, ok := tt.Find("Jump to latest"); !ok || tt.Click("Jump to latest") == nil {
				t.Fatal("jump button unmounted or still clickable")
			}
		}},
		{"on reach top fires once per arrival", func(t *testing.T) {
			var state *ui.ListElement[int, int]
			top := 0
			tt := newScroller(&state, &top)
			if top != 0 {
				t.Fatal("fired at end", top)
			}
			for range 40 {
				tt.Scroll(ui.Point{X: 200, Y: 150}, 0, -2000)
			}
			if top != 1 {
				t.Fatal("reach top count", top)
			}
			tt.Scroll(ui.Point{X: 200, Y: 150}, 0, 600)
			tt.Scroll(ui.Point{X: 200, Y: 150}, 0, -3000)
			if top != 2 {
				t.Fatal("second arrival", top)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestTouchJumpToLatest 验证触控回到底部按钮居中，不遮住右下角复制操作。
func TestTouchJumpToLatest(t *testing.T) {
	opt := MessageScrollerOpt[int, int]{}
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		theme.Motion.Reduced = true
		ApplyTheme(theme)
		items := make([]int, 30)
		for i := range items {
			items[i] = i
		}
		MessageScroller(items, func(i int) int { return i }, opt, func(i int, _ MessageListRow) { ui.Textf("message %d", i).Style(s.Height(28)) })
	}, 390, 500)
	defer tt.Close()
	tt.Scroll(ui.Point{X: 195, Y: 200}, 0, -200)
	tt.Advance(time.Second)
	r, ok := tt.Find("Jump to latest")
	if !ok || r.Center().X != 195 || r.W != 44 || r.H != 44 || r.Y+r.H != 488 {
		t.Fatalf("jump=%v", r)
	}
	err := tt.Click("Jump to latest")
	tt.Advance(2 * time.Second)
	tt.Frame()
	if err != nil || !tt.HasText("message 29") {
		t.Fatalf("jump failed: %v", err)
	}
}

// TestMessageFingerScroll 用真正的手指事件验证虚拟列表与短页补载。
func TestMessageFingerScroll(t *testing.T) {
	for _, tc := range []struct {
		name string
		n    int
		dy   float32
		want int
	}{{"move", 80, 150, 0}, {"reach-top", 12, 330, 1}, {"short-pull", 2, 340, 1}, {"short-tap", 2, 10, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			var list *ui.ListElement[int, int]
			calls := 0
			items := make([]int, tc.n)
			for i := range items {
				items[i] = i
			}
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				list = MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{OnReachTop: func() { calls++ }}, func(i int, _ MessageListRow) { ui.Textf("row %d", i).Style(s.Height(40)) })
				list.Selectable()
			}, 390, 420)
			defer tt.Close()
			before, _ := list.Visible()
			tt.FingerDown(ui.Point{X: 160, Y: 30})
			tt.FingerMove(ui.Point{X: 160, Y: 46})
			tt.FingerMove(ui.Point{X: 160, Y: 46 + tc.dy})
			tt.FingerUp(ui.Point{X: 160, Y: 46 + tc.dy})
			tt.Frame()
			after, _ := list.Visible()
			if calls != tc.want || tc.n > 2 && after >= before {
				t.Fatalf("visible=%d->%d calls=%d want=%d", before, after, calls, tc.want)
			}
		})
	}
}

// TestMessageRefreshSpinner 验证加载图标原位旋转、减少动效和加载状态。
func TestMessageRefreshSpinner(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		themeReduced, systemReduced bool
	}{{"旋转", false, false}, {"主题减少动效", true, false}, {"系统减少动效", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			loading := ui.NewSignal(false)
			var list *ui.ListElement[int, int]
			items := make([]int, 30)
			for i := range items {
				items[i] = i
			}
			theme, _ := BuildTheme("floating", "one", true, ThemeOptions{Touch: true})
			theme.Motion.Reduced = tc.themeReduced
			tt := ui.NewTesterWith(func() {
				ApplyTheme(theme)
				list = MessageScroller(items, func(row int) int { return row }, MessageScrollerOpt[int, int]{
					HasEarlier: func() bool { return true }, LoadingEarlier: loading.Get,
					OnReachTop: func() { loading.Set(true) },
				}, func(i int, _ MessageListRow) { ui.Textf("Message %d", i).Style(s.Height(40)) })
			}, 390, 400, ui.TesterOptions{ReduceMotion: tc.systemReduced})
			defer tt.Close()
			list.ScrollTo(0, s.Start)
			tt.Frame()
			// 1. 下拉后，图标位于顶端留白，列表报告为忙碌。
			from, to := ui.Point{X: 150, Y: 130}, ui.Point{X: 150, Y: 370}
			tt.FingerDown(from)
			tt.FingerMove(to)
			tt.FingerUp(to)
			for range 65 {
				tt.Frame()
			}
			region := image.Rect(181, 20, 209, 76)
			busy := func() bool {
				for _, n := range tt.AccessAll() {
					if n.Role == ui.RoleList && n.Busy {
						return true
					}
				}
				return false
			}
			if !loading.Peek() || !busy() {
				t.Fatal("历史加载状态未报告", tt.AccessAll())
			}
			row, ok := tt.Find("Message 0")
			if !ok || row.Y < 40 {
				t.Fatal("正文未在加载指示器下方", row)
			}
			ink := func() []byte {
				im := tt.Image()
				var pixels []byte
				for y := region.Min.Y; y < region.Max.Y; y++ {
					for x := region.Min.X; x < region.Max.X; x++ {
						pixels = append(pixels, im.RGBAAt(x, y).R)
					}
				}
				return pixels
			}
			// 2. 两次加载帧之间正文位置不动；减少动效时图标也不变。
			first := ink()
			tt.Advance(230 * time.Millisecond)
			if later, _ := tt.Find("Message 0"); row != later {
				t.Fatal("加载时正文移动", row, later)
			}
			if same := bytes.Equal(first, ink()); same != (tc.themeReduced || tc.systemReduced) {
				t.Fatal("加载动效与设置不一致", same)
			}
			// 3. 完成后不再保留占位或忙碌状态。
			loading.Set(false)
			for range 65 {
				tt.Frame()
			}
			if busy() || bytes.Equal(first, ink()) {
				t.Fatal("历史加载图标未清除")
			}
		})
	}
}

// TestMessageLeavingTop 读取上一页时反向拖动或点击回底，加载结束不能再挪动正文。
func TestMessageLeavingTop(t *testing.T) {
	for _, action := range []string{"reverse", "jump"} {
		t.Run(action, func(t *testing.T) {
			items := make([]int, 25)
			for i := range items {
				items[i] = i
			}
			loading := ui.NewSignal(false)
			var list *ui.ListElement[int, int]
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("floating", "one", true, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				list = MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{
					LoadingEarlier: loading.Get,
					OnReachTop:     func() { loading.Set(true) },
				}, func(i int, _ MessageListRow) { ui.Textf("entry %d", i).Style(s.Height(40)) })
			}, 390, 500)
			defer tt.Close()
			// 1. 从第三行拖到顶部，请求在手指松开前开始。
			list.ScrollTo(2, s.Start)
			tt.Advance(time.Second)
			point := ui.Point{X: 150, Y: 130}
			tt.FingerDown(point)
			point.Y = 400
			tt.FingerMove(point)
			tt.Advance(150 * time.Millisecond)
			if !loading.Peek() {
				t.Fatal("未加载上一页")
			}
			// 2. 离开顶部后，等待期间不再给加载图标留位。
			label := "entry 5"
			if action == "reverse" {
				point.Y = 40
				tt.FingerMove(point)
				tt.Advance(150 * time.Millisecond)
			}
			tt.FingerUp(point)
			tt.Advance(time.Second)
			if action == "jump" {
				if err := tt.Click("Jump to latest"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(2 * time.Second)
				label = "entry 24"
			}
			before, ok := tt.Find(label)
			loading.Set(false)
			tt.Advance(time.Second)
			after, found := tt.Find(label)
			if !ok || !found || math.Abs(float64(after.Y-before.Y)) > 1 {
				t.Fatalf("%s 阅读位置变化：%v → %v", label, before, after)
			}
		})
	}
}

// TestMessagePrependAnchor 验证补页后保留原首行位置，回到底部后继续跟随新消息。
func TestMessagePrependAnchor(t *testing.T) {
	items := ui.NewSignalFunc([]int{10, 11, 12, 13, 14, 15, 16, 17, 18, 19}, nil)
	var list *ui.ListElement[int, int]
	calls := 0
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		list = MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{OnReachTop: func() { calls++ }}, func(i int, _ MessageListRow) { ui.Textf("msg-%d", i).Style(s.Height(40)) })
	}, 400, 240)
	defer tt.Close()
	list.ScrollTo(0, s.Start)
	tt.Frame()
	first, _ := tt.Find("msg-10")
	items.Set(append([]int{7, 8, 9}, items.Peek()...))
	tt.Frame()
	after, ok := tt.Find("msg-10")
	if !ok || first.Y != after.Y {
		t.Fatalf("anchor=%v -> %v", first, after)
	}
	list.ScrollToEnd()
	tt.Frame()
	items.Set(append(items.Peek(), 20))
	tt.Advance(time.Second)
	if !tt.HasText("msg-20") || !list.AtEnd() {
		t.Fatal(tt.Texts())
	}
}

// TestShortMessageWheel 验证没有滚动空间时滚轮仍能请求更早的消息。
func TestShortMessageWheel(t *testing.T) {
	calls := 0
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		MessageScroller([]int{1}, func(i int) int { return i }, MessageScrollerOpt[int, int]{OnReachTop: func() { calls++ }}, func(int, MessageListRow) { ui.Text("short") })
	}, 400, 300)
	defer tt.Close()
	for range 3 {
		tt.Scroll(ui.Point{X: 100, Y: 80}, 0, -100)
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}

// TestMessageScrollerTouchFocus 验证只有消息列表开始纵向拖动时主动释放输入焦点。
func TestMessageScrollerTouchFocus(t *testing.T) {
	for _, tc := range []struct {
		name        string
		wantFocused bool
	}{
		{"追加消息后跟底", true},
		{"触控回底", true},
		{"轻触消息操作", true},
		{"内层横向拖动", true},
		{"纵向拖动", false},
		{"松手后的惯性", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 1. 将草稿框与消息滚动区放在同一窗口。
			var list, horizontal *ui.ListElement[int, int]
			rows := make([]int, 30)
			for i := range rows {
				rows[i] = i
			}
			items := ui.NewSignalFunc(rows, nil)
			scroll := ui.NewScrollState()
			clicks := 0
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				ui.Column().Style(s.Height(s.Fill)).Children(func() {
					list = MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{}, func(i int, _ MessageListRow) {
						if i == 29 && tc.name == "内层横向拖动" {
							horizontal = ui.List([]int{0}, func(i int) int { return i }, func(int, ui.ListRow) {
								ui.Text("Wide message")
							}).Style(s.Width(s.Fill), s.Height(50)).RowHeight(40).RowWidth(650)
							return
						}
						ui.Textf("row %d", i).Style(s.Height(50)).KeepFocus().OnClick(func() { clicks++ })
					})
					list.TrackScroll(scroll)
					TextInput(ui.NewSignal("")).Label("Draft")
				})
			}, 390, 400)
			defer tt.Close()
			if err := tt.Click("Draft"); err != nil || !tt.Focused("Draft") {
				t.Fatal("草稿框未取焦", err)
			}

			// 2. 操作消息滚动区，并检查实际发生的滚动或点击。
			switch tc.name {
			case "追加消息后跟底":
				items.Set(append(rows, 30))
				tt.Frame()
				tt.Advance(time.Second)
				if !list.AtEnd() || !tt.HasText("row 30") {
					t.Fatal("列表未跟随新消息")
				}
			case "触控回底":
				list.ScrollBy(-180)
				tt.Frame()
				tt.Advance(time.Second)
				jump, ok := tt.Find("Jump to latest")
				if !ok || list.AtEnd() {
					t.Fatal("未离开列表末尾", jump)
				}
				tt.FingerDown(jump.Center())
				tt.FingerUp(jump.Center())
				tt.Advance(time.Second)
				if !list.AtEnd() {
					t.Fatal("点击后未回底")
				}
			case "轻触消息操作":
				row, ok := tt.Find("row 29")
				if !ok {
					t.Fatal("消息末行未显示")
				}
				point := row.Center()
				tt.FingerDown(point)
				point.Y += 2
				tt.FingerMove(point)
				tt.FingerUp(point)
				if clicks != 1 {
					t.Fatal("轻触未触发消息操作", clicks)
				}
			case "内层横向拖动":
				point := horizontal.Bounds().Center()
				tt.FingerDown(point)
				point.X -= 60
				point.Y += 10
				tt.FingerMove(point)
				tt.FingerUp(point)
				if horizontal.ScrollX() <= 0 || !list.AtEnd() {
					t.Fatal("横向拖动没有交给内层列表", horizontal.ScrollX(), list.AtEnd())
				}
			case "纵向拖动", "松手后的惯性":
				point := ui.Point{X: 120, Y: 90}
				tt.FingerDown(point)
				point.Y += 60
				tt.FingerMove(point)
				if tt.Focused("Draft") || list.AtEnd() {
					t.Fatal("纵向拖动开始时未滚动并收起键盘")
				}
				point.Y += 60
				tt.FingerMove(point)
				tt.FingerUp(point)
				if tc.name == "松手后的惯性" {
					if err := tt.Focus("Draft"); err != nil {
						t.Fatal(err)
					}
					before := scroll.Y()
					tt.Advance(50 * time.Millisecond)
					if scroll.Y() >= before {
						t.Fatalf("松手后未继续惯性滚动：%g → %g", before, scroll.Y())
					}
				}
			}
			if focused := tt.Focused("Draft"); focused != tc.wantFocused {
				t.Fatalf("草稿框焦点=%v，期望 %v", focused, tc.wantFocused)
			}
		})
	}
}

// TestComposerStage 验证悬浮输入区的高度同步到列表留白，停靠或没有输入区时不预留悬浮空间。
func TestComposerStage(t *testing.T) {
	for _, tc := range []struct {
		name         string
		touch, input bool
	}{
		{"悬浮", true, true},
		{"停靠", false, true},
		{"无输入区", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			height := ui.NewSignal(float32(94))
			var list *ui.ListElement[int, int]
			var composer func(func() float32)
			if tc.input {
				composer = func(func() float32) { ui.Box().Label("composer").Style(s.Height(height)) }
			}
			floating := tc.touch && tc.input
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ConversationStage(func(composerInset func() float32) {
					if (composerInset != nil) != floating {
						t.Fatal("正文收到不符布局的悬浮占位")
					}
					ui.Show(func() bool { return true }, func() {
						list = MessageScroller([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, func(i int) int { return i }, MessageScrollerOpt[int, int]{ComposerInset: composerInset}, func(i int, _ MessageListRow) {
							ui.Textf("row %d", i).Style(s.Height(80))
						})
					})
				}, composer)
			}, 390, 600)
			defer tt.Close()
			composerTop := float32(600)
			for _, h := range []float32{94, 152, 94} {
				height.Set(h)
				tt.Frame()
				tt.Advance(time.Second)
				if tc.input {
					composerTop = 600 - h
					if card, ok := tt.Find("composer"); !ok || card.Y != composerTop {
						t.Fatalf("输入区=%v，期望顶边=%g", card, composerTop)
					}
				}
				listHeight := float32(600)
				if tc.input && !floating {
					listHeight = composerTop
				}
				row, ok := tt.Find("row 9")
				if !ok || list.Bounds().H != listHeight || row.Y+row.H != composerTop-16 {
					t.Fatalf("列表=%v，末行=%v，输入区顶边=%g", list.Bounds(), row, composerTop)
				}
			}
			list.ScrollBy(-350)
			tt.Frame()
			tt.Advance(time.Second)
			jump, ok := tt.Find("Jump to latest")
			if !ok || jump.Y+jump.H != composerTop-theme.Metrics.JumpInset {
				t.Errorf("回底按钮=%v，输入区顶边=%g", jump, composerTop)
			}
		})
	}
}

// TestMessageArrival 验证从空列表加载、追加新消息、向上补页时只有追加行进场。
func TestMessageArrival(t *testing.T) {
	items := ui.NewSignalFunc([]int{}, nil)
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{}, func(i int, _ MessageListRow) { ui.Textf("row %d", i).Style(s.Height(40)) })
	}, 390, 400)
	defer tt.Close()
	for _, step := range []struct {
		rows    []int
		label   string
		animate bool
	}{
		{[]int{1, 2}, "row 1", false},
		{[]int{1, 2, 3}, "row 3", true},
		{[]int{0, 1, 2, 3}, "row 0", false},
	} {
		items.Set(step.rows)
		tt.Frame()
		start, shown := tt.Find(step.label)
		tt.Advance(time.Second)
		end, settled := tt.Find(step.label)
		dy := start.Y - end.Y
		if !shown || !settled || step.animate && (dy <= 0 || dy > 4) || !step.animate && dy != 0 {
			t.Errorf("rows=%v start=%v end=%v", step.rows, start, end)
		}
	}
}

// TestClampedTextFirstPresent 验证首帧正文和紧接其后的消息已使用实际折行高度。
func TestClampedTextFirstPresent(t *testing.T) {
	for _, tc := range []struct {
		name         string
		touch        bool
		width        float32
		text         string
		limit, lines int
	}{
		{"desktop short", false, 220, "Short message", 0, 1},
		{"touch paragraphs", true, 180, "First paragraph\n\nSecond paragraph", 0, 3},
		{"desktop wrapped", false, 80, "First paragraph", 0, 2},
		{"touch custom limit", true, 180, "One\nTwo\nThree", 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Column().Style(s.Width(tc.width), s.Gap(0)).Children(func() {
					ClampedText(tc.text, ClampedTextOpt{Lines: tc.limit}).Label("Preview")
					ui.Text("Next message")
				})
			}, 390, 360)
			defer tt.Close()
			want := float32(tc.lines) * theme.Typography.ProseLineHeight
			for frame := range 2 {
				preview, previewOK := tt.Find("Preview")
				next, nextOK := tt.Find("Next message")
				if !previewOK || !nextOK || preview.H != want || next.Y != preview.Y+want {
					t.Errorf("frame %d: preview=%v next=%v, height want %v", frame+1, preview, next, want)
				}
				tt.Frame()
			}
		})
	}
}

// TestClampedTextVirtualRowFocus 检查滚出视口的折叠控件失焦后卸载，滚回时恢复展开。
func TestClampedTextVirtualRowFocus(t *testing.T) {
	open := ui.NewSignal(false)
	items := make([]int, 80)
	for i := range items {
		items[i] = i
	}
	var list *ui.ListElement[int, int]
	tt := ui.NewTester(func() {
		ApplyTheme(OneLight())
		list = MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{}, func(i int, _ MessageListRow) {
			if i == 0 {
				ClampedText("One\nTwo\nThree\nFour\nFive\nSix", ClampedTextOpt{Open: open}).Label("First message")
				return
			}
			ClampedText(fmt.Sprintf("Message %d", i), ClampedTextOpt{})
		})
	}, 640, 480)
	defer tt.Close()
	list.ScrollTo(0, s.Start)
	tt.Advance(time.Second)
	if err := tt.Click("Expand"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	before, _ := tt.Find("First message")
	list.ScrollTo(79, s.End)
	tt.Frame()
	if first, last := list.Visible(); first == 0 || last != len(items) || !tt.Focused("Collapse") {
		t.Fatalf("visible=[%d,%d), Collapse focused=%t", first, last, tt.Focused("Collapse"))
	}
	if err := tt.Click("Message 79"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if bounds, found := tt.Find("First message"); found {
		t.Fatalf("失焦后仍保留屏外消息：%v", bounds)
	}
	list.ScrollTo(0, s.Start)
	tt.Frame()
	if after, found := tt.Find("First message"); !found || !open.Peek() || after.H != before.H {
		t.Fatalf("展开状态未恢复：%v → %v，open=%t", before, after, open.Peek())
	}
}

// TestClampedText 验证折叠高度、末行按钮和展开后的避让。
func TestClampedText(t *testing.T) {
	for _, tc := range []struct {
		last  string
		lines int
	}{{"short", 5}, {"一二三四五六七八九十零", 6}} {
		open := ui.NewSignal(false)
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Column().Style(s.Width(180)).Children(func() {
				ClampedText("first\nsecond\nthird\nfourth\n"+tc.last, ClampedTextOpt{Open: open, Surface: theme.Colors.Panel}).Label("Body")
			})
		}, 240, 400)
		defer tt.Close()
		tt.Frame()
		line := theme.Typography.ProseLineHeight
		body, _ := tt.Find("Body")
		button, ok := tt.Find("Expand")
		if !ok || body.H != 4*line || button.H != 44 || button.Center().Y != body.Y+3.5*line || button.Center().X != body.X+body.W-14 {
			t.Fatal(body, button)
		}
		tt.Click("Expand")
		tt.Advance(time.Second)
		body, _ = tt.Find("Body")
		if !open.Peek() || body.H != float32(tc.lines)*line {
			t.Errorf("last=%q body=%v", tc.last, body)
		}
		tt.Click("Collapse")
		tt.Advance(time.Second)
		body, _ = tt.Find("Body")
		if open.Peek() || body.H != 4*line {
			t.Fatal(body)
		}
	}
}

// TestMessagePinnedKey 验证短回复期间用户消息可滚到顶部，回复溢出后能跳回底部。
func TestMessagePinnedKey(t *testing.T) {
	for _, touch := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
		pin := ui.NewSignal(false)
		height := ui.NewSignal(float32(40))
		var list *ui.ListElement[int, int]
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			list = MessageScroller([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, func(i int) int { return i }, MessageScrollerOpt[int, int]{PinnedKey: func() (int, bool) { return 8, pin.Get() }}, func(i int, _ MessageListRow) {
				row := ui.Textf("row %d", i).Style(s.Height(40))
				if i == 9 {
					row.Style(s.Height(height))
				}
			})
		}, 390, 400)
		defer tt.Close()
		pin.Set(true)
		tt.Frame()
		list.ScrollTo(8, s.Start, *theme.Motion.Panel)
		for range 80 {
			tt.Frame()
		}
		r, ok := tt.Find("row 8")
		if !ok || r.Y != theme.Space(4) || !list.AtEnd() {
			t.Fatalf("touch=%v pinned=%v end=%v", touch, r, list.AtEnd())
		}
		height.Set(600)
		tt.Frame()
		tt.Advance(time.Second)
		r, _ = tt.Find("row 8")
		if r.Y != theme.Space(4) || list.AtEnd() {
			t.Fatalf("touch=%v after growth=%v end=%v", touch, r, list.AtEnd())
		}
		if err := tt.Click("Jump to latest"); err != nil {
			t.Fatal(err)
		}
		for range 100 {
			tt.Frame()
		}
		if !list.AtEnd() {
			t.Fatal("not at end")
		}
	}
}

// TestJumpSurface 验证常驻跳转按钮在空白画布上的圆形边界和透明底色。
func TestJumpSurface(t *testing.T) {
	for _, dark := range []bool{false, true} {
		theme, _ := BuildTheme("workbench", "one", dark, ThemeOptions{Touch: true})
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			MessageScroller([]int{1, 2, 3, 4}, func(n int) int { return n }, MessageScrollerOpt[int, int]{}, func(int, MessageListRow) { ui.Box().Style(s.Height(200)) })
		}, 390, 500)
		defer tt.Close()
		tt.Scroll(ui.Point{X: 195, Y: 200}, 0, -200)
		tt.Advance(time.Second)
		r, ok := tt.Find("Jump to latest")
		p := r.Center()
		bg := theme.Colors.Hover.Alpha(.9).Over(theme.Colors.Canvas)
		if !ok || r.W != 44 || !pixelNear(tt, p.X-21, p.Y, theme.Colors.Canvas, 1) || pixelNear(tt, p.X-20, p.Y, theme.Colors.Canvas, 1) || !pixelNear(tt, p.X+15, p.Y, bg, 2) || !pixelNear(tt, p.X+17, p.Y+17, theme.Colors.Canvas, 1) {
			t.Errorf("dark=%v jump=%v", dark, r)
		}
	}
}

// TestClampedTextPrefix 验证折叠只排版完整字符前缀，展开再挂载原文或虚拟正文。
func TestClampedTextPrefix(t *testing.T) {
	for _, custom := range []bool{false, true} {
		src := strings.Repeat("界", 2001) + "tail"
		if custom {
			src = strings.Repeat("界", 1<<19) + "tail"
		}
		opt := ClampedTextOpt{Open: ui.NewSignal(false)}
		if custom {
			opt.Expanded = func() ui.Element { return ui.Text("virtual tail").Style(s.Height(200)) }
		}
		tt := ui.NewTester(func() { ApplyTheme(OneLight()); ClampedText(src, opt) }, 390, 400)
		defer tt.Close()
		tt.Frame()
		for _, v := range tt.Texts() {
			if !utf8.ValidString(v) || utf8.RuneCountInString(v) > 2000 {
				t.Fatalf("custom=%v preview bytes=%d", custom, len(v))
			}
		}
		if err := tt.Click("Expand"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if custom && !tt.HasText("virtual tail") || !custom && !tt.HasText(src) {
			t.Fatal("expanded content missing")
		}
	}
}

// TestMessageRowRhythm 验证列表重排时仍按相邻行角色分配留白。
func TestMessageRowRhythm(t *testing.T) {
	roles := []MessageRowRole{MessageRowUser, MessageRowActivity, MessageRowAssistant, MessageRowTurnTail, MessageRowTurnStart, MessageRowAssistant}
	items := ui.NewSignalFunc([]int{0, 1, 2, 3, 4, 5}, nil)
	var rows [6]ui.Element
	tt := ui.NewTester(func() {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		ApplyTheme(theme)
		MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{RowRole: func(i int) MessageRowRole { return roles[i] }}, func(i int, _ MessageListRow) { rows[i] = ui.Box().Style(s.Height(24)) })
	}, 390, 500)
	defer tt.Close()
	for _, tc := range []struct {
		order []int
		gaps  []float32
	}{{[]int{0, 1, 2, 3, 4, 5}, []float32{16, 8, 8, 32, 16}}, {[]int{0, 2, 3, 4, 5}, []float32{16, 8, 32, 16}}, {[]int{0, 1, 4, 5}, []float32{16, 32, 16}}} {
		items.Set(tc.order)
		tt.Advance(time.Second)
		for i, gap := range tc.gaps {
			a, b := rows[tc.order[i]].Bounds(), rows[tc.order[i+1]].Bounds()
			if b.Y-a.Y-a.H != gap {
				t.Errorf("i=%d got=%v→%v want=%g", i, a, b, gap)
			}
		}
	}
}

// TestScrolledTopEdge 验证无浮栏时，视口顶部没有额外渐隐。
func TestScrolledTopEdge(t *testing.T) {
	for _, settings := range []bool{false, true} {
		for _, touch := range []bool{false, true} {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: touch})
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				body := func() { ui.Box().Style(s.Height(800), s.NoShrink(true), s.Background(s.Hex("#000000"))) }
				if settings {
					SettingPage(SettingPageOpt{Title: "Settings"}, body)
				} else {
					MessageScroller([]int{1}, func(i int) int { return i }, MessageScrollerOpt[int, int]{}, func(int, MessageListRow) { body() })
				}
			}, 390, 400)
			defer tt.Close()
			pt := ui.Point{X: 140, Y: 200}
			tt.Scroll(pt, 0, -1000)
			tt.Advance(time.Second)
			y := 0
			if settings {
				y = int(theme.SettingsHeaderHeight())
				if touch && tt.Image().RGBAAt(140, y+int(theme.Space(4))).R > 3 {
					t.Fatal("fade at rest")
				}
			}
			tt.Scroll(pt, 0, 100)
			tt.Advance(time.Second)
			im := tt.Image()
			a, b, c := im.RGBAAt(140, y+1).R, im.RGBAAt(140, y+12).R, im.RGBAAt(140, y+25).R
			if a != 0 || b != 0 || c != 0 {
				t.Errorf("settings=%v touch=%v samples=%d,%d,%d", settings, touch, a, b, c)
			}
		}
	}
}

// TestMessageJumpToEnd 验证跳转途中追踪最新正文，并在落底后恢复自动跟随。
func TestMessageJumpToEnd(t *testing.T) {
	for _, kind := range []string{"append", "grow", "pinned"} {
		t.Run(kind, func(t *testing.T) {
			rows := make([]int, 80)
			for i := range rows {
				rows[i] = i
			}
			items := ui.NewSignalFunc(rows, nil)
			extra := ui.NewSignal(float32(0))
			pin := kind == "pinned"
			var list *ui.ListElement[int, int]
			var last [82]ui.Element
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
				ApplyTheme(theme)
				list = MessageScroller(items, func(i int) int { return i }, MessageScrollerOpt[int, int]{PinnedKey: func() (int, bool) { return 78, pin }}, func(i int, _ MessageListRow) {
					last[i] = ui.Box().Style(s.Height(func() float32 {
						h := float32(35 + (i*53)%137)
						if i == 79 {
							h += extra.Get()
						}
						return h
					}))
				})
			}, 390, 500)
			defer tt.Close()
			tt.Advance(time.Second)
			list.ScrollTo(0, s.Start)
			tt.Advance(time.Second)
			if list.AtEnd() {
				t.Fatal("not scrolled away")
			}
			if err := tt.Click("Jump to latest"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(50 * time.Millisecond)
			if kind == "append" {
				rows = append(rows, 80)
				items.Set(rows)
			} else if kind == "grow" {
				extra.Set(350)
			}
			check := func() {
				t.Helper()
				tt.Advance(2 * time.Second)
				tt.Frame()
				r := last[len(rows)-1].Bounds()
				if pin {
					if !list.AtEnd() || math.Abs(float64(last[78].Bounds().Y-16)) > .5 {
						t.Fatal("未回到预留的一屏", list.AtEnd(), last[78].Bounds(), r)
					}
				} else if !list.AtEnd() || r.Y+r.H != 484 {
					t.Fatal(list.AtEnd(), r)
				}
			}
			check()
			rows = append(rows, len(rows))
			items.Set(rows)
			check()
		})
	}
}

// TestMessageScrollerLiveArrival 区分尾栏前实时追加、历史补页和虚拟行重新挂载。
func TestMessageScrollerLiveArrival(t *testing.T) {
	for _, fixedTail := range []bool{false, true} {
		name := "append"
		if fixedTail {
			name = "before fixed tail"
		}
		t.Run(name, func(t *testing.T) {
			rows := make([]int, 4)
			for i := range rows {
				rows[i] = i
			}
			const tail, add = 1000, 80
			if fixedTail {
				rows = append(rows, tail)
			}
			items := ui.NewSignalFunc(rows, nil)
			var list *ui.ListElement[int, int]
			mounts := map[int]int{}
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				list = MessageScroller(items.Get, func(i int) int { return i }, MessageScrollerOpt[int, int]{RowRole: func(i int) MessageRowRole {
					if i == tail {
						return MessageRowTurnTail
					}
					return MessageRowAssistant
				}}, func(i int, _ MessageListRow) {
					mounts[i]++
					ui.Box().Label(fmt.Sprint(i)).Style(s.Width(20), s.Height(20), s.NoShrink(true), s.Background(s.RGB(0, 0, 0)))
				})
			}, 360, 250)
			defer tt.Close()
			sample := func(i int) uint8 {
				r, ok := tt.Find(fmt.Sprint(i))
				if !ok || r.Empty() {
					t.Fatalf("missing row %d", i)
				}
				p := r.Center()
				return tt.Image().RGBAAt(int(p.X), int(p.Y)).R
			}
			if sample(3) != 0 {
				t.Fatal("initial load faded")
			}
			next := append([]int(nil), rows[:4]...)
			next = append(next, add)
			if fixedTail {
				next = append(next, tail)
			}
			items.Set(next)
			tt.Frame()
			if v := sample(add); v == 0 {
				t.Error("new live row appeared fully opaque")
			}
			tt.Advance(time.Second)
			if v := sample(add); v != 0 {
				t.Errorf("live row did not settle: %d", v)
			}
			history := make([]int, 80)
			for i := range history {
				history[i] = i - 80
			}
			items.Set(append(history, next...))
			tt.Frame()
			list.ScrollTo(0, s.Start)
			tt.Frame()
			if v := sample(-80); v != 0 {
				t.Errorf("prepended history replayed entry: %d", v)
			}
			list.ScrollToEnd()
			tt.Frame()
			if mounts[add] < 2 {
				t.Fatal("fixture did not remount live row")
			}
			if v := sample(add); v != 0 {
				t.Errorf("virtual remount replayed entry: %d", v)
			}
		})
	}
}
