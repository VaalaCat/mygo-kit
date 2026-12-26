package kit

import (
	"bytes"
	"testing"
	"time"

	"github.com/VaalaCat/mygo/ui"
)

// TestSkeleton 检查主题骨架的宽高、圆角与透明度变化。
func TestSkeleton(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		component                   func() ui.Element
		height                      int
		themeReduced, windowReduced bool
	}{
		{name: "block", component: SkeletonBlock, height: 112},
		{name: "line", component: SkeletonLine, height: 48},
		{name: "block theme reduced", component: SkeletonBlock, height: 112, themeReduced: true},
		{name: "line window reduced", component: SkeletonLine, height: 48, windowReduced: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const width = 192
			theme := OneLight()
			theme.Motion.Reduced = tc.themeReduced
			tt := ui.NewTester(func() { ApplyTheme(theme); tc.component() }, width, 160)
			defer tt.Close()
			if tc.windowReduced {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}

			// 1. 骨架撑满宽度，圆角外和底部留出窗口背景。
			first := tt.Image()
			ink := first.RGBAAt(width/2, tc.height/2)
			bg := first.RGBAAt(width/2, tc.height)
			if ink == bg || first.RGBAAt(0, tc.height/2) != ink || first.RGBAAt(width-1, tc.height/2) != ink || first.RGBAAt(width/2, tc.height-1) != ink || first.RGBAAt(0, 0) != bg {
				t.Fatal("骨架没有撑满宽度、使用指定高度并画出圆角")
			}

			// 2. 半周期时颜色变淡，边界不动；减少动效时画面不变。
			tt.Advance(734 * time.Millisecond)
			second := tt.Image()
			if tc.themeReduced || tc.windowReduced {
				if !bytes.Equal(first.Pix, second.Pix) || tt.FrameRequested() {
					t.Fatal("减少动效时骨架仍在呼吸")
				}
				return
			}
			lighter := second.RGBAAt(width/2, tc.height/2)
			if lighter.R <= ink.R || lighter == bg || second.RGBAAt(width/2, tc.height-1) != lighter || second.RGBAAt(width/2, tc.height) != bg {
				t.Fatal("呼吸没有变淡，或改变了骨架高度")
			}
		})
	}
}

// TestConversationSkeleton 检查正文骨架的位置、行宽和共用呼吸相位。
func TestConversationSkeleton(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		// 1. 画出六行，按行测量宽度和组间留白。
		theme := OneLight()
		theme.Motion.Reduced = reduced
		tt := ui.NewTester(func() { ApplyTheme(theme); ConversationSkeleton() }, 980, 230)
		first := tt.Image()
		x := (980 - int(theme.Metrics.MessageMaxWidth)) / 2
		y := int(theme.Space(4) + theme.Space(3)/2)
		lineStep := int(theme.Space(3) + theme.Space(2))
		groupStep := 2*lineStep + int(theme.Space(3)+theme.Space(6))
		bg := first.RGBAAt(x+10, 0)
		ink := first.RGBAAt(x+10, y)
		if ink == bg || first.RGBAAt(x-1, y) != bg || first.RGBAAt(x+int(theme.Metrics.MessageMaxWidth), y) != bg {
			t.Fatal("正文未按消息边缘排布")
		}
		for _, start := range []int{y, y + groupStep} {
			for i, ratio := range []float32{.95, .65, .3} {
				if first.RGBAAt(x+int(theme.Metrics.MessageMaxWidth*ratio), start+i*lineStep) != ink {
					t.Fatal("正文骨架缺少长短不一的行")
				}
			}
			if first.RGBAAt(x+int(theme.Metrics.MessageMaxWidth*.55), start+2*lineStep) != bg {
				t.Fatal("段尾未缩短")
			}
		}
		// 2. 两组一同变淡；减少动效时不刷新。
		tt.Advance(734 * time.Millisecond)
		second := tt.Image()
		lighter := second.RGBAAt(x+10, y)
		if reduced {
			if !bytes.Equal(first.Pix, second.Pix) || tt.FrameRequested() {
				t.Fatal("减少动效时仍有刷新")
			}
		} else if lighter.R <= ink.R || lighter != second.RGBAAt(x+10, y+groupStep) {
			t.Fatal("两组没有同步呼吸")
		}
		tt.Close()
	}
}
