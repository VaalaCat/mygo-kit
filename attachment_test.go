package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"image"
	"math"
	"testing"
)

// TestAttachmentChip 验证附件 chip 高 36，移除按钮是 28 见方。
func TestAttachmentChip(t *testing.T) {
	// 1. 有无移除回调各渲染一次，读取外框和移除按钮尺寸。
	tests := []struct {
		name      string
		removable bool
	}{
		{"removable", true},
		{"read-only", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			removed := 0
			var element ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())
				var onRemove func()
				if test.removable {
					onRemove = func() { removed++ }
				}
				element = AttachmentChip("report.png", nil, onRemove)
			}, 300, 100)
			tt.Frame()
			chip := element.Bounds()
			if chip.H != 36 {
				t.Fatalf("chip=%v", chip)
			}
			button, ok := tt.Find("Remove attachment")
			if ok != test.removable || ok && (button.W != 28 || button.H != 28) {
				t.Fatalf("remove=%v ok=%v", button, ok)
			}
			if test.removable {
				if err := tt.Click("Remove attachment"); err != nil || removed != 1 {
					t.Fatalf("removed=%d err=%v", removed, err)
				}
			}
		})
	}
}

// TestAttachmentThumbnail 验证文件和图片的移除操作与打开操作相互独立。
func TestAttachmentThumbnail(t *testing.T) {
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 80, 80)))
	for _, source := range []func() ui.ImageSource{nil, func() ui.ImageSource { return bitmap }} {
		opened, removed := 0, 0
		tt := ui.NewTester(func() {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
			ApplyTheme(theme)
			ui.Row().Style(s.Padding(32)).Children(func() {
				AttachmentThumbnail(ThumbnailOpt{Label: "File", Image: source, OnOpen: func() { opened++ }, OnRemove: func() { removed++ }})
			})
		}, 390, 180)
		defer tt.Close()
		r, _ := tt.Find("File")
		if r.H != AttachmentThumbnailSize || source != nil && r.W != AttachmentThumbnailSize {
			t.Fatal(r)
		}
		x, ok := tt.Find("Remove attachment")
		if !ok || x.W != 44 || x.H != 44 || x.Center().X < r.X+r.W-6 || x.Center().Y > r.Y+6 {
			t.Fatal(r, x)
		}
		tt.ClickAt(r.Center())
		tt.FingerDown(x.Center())
		tt.FingerUp(x.Center())
		if opened != 1 || removed != 1 {
			t.Fatal(opened, removed)
		}
	}
}

// TestComposerChip 验证引用、文件和图片共用同心圆角与移除热区。
func TestComposerChip(t *testing.T) {
	for _, tc := range []struct{ image, bubble bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		removed := 0
		remove := func() { removed++ }
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Row().Style(s.Padding(32)).Children(func() {
				if tc.image {
					bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 80, 80)))
					AttachmentThumbnail(ThumbnailOpt{Label: "Item", Image: func() ui.ImageSource { return bitmap }, InBubble: tc.bubble, OnRemove: remove})
					return
				}
				ComposerChip(ComposerChipOpt{Label: "Item", Icon: IconQuote, InBubble: tc.bubble, OnRemove: remove})
			})
		}, 390, 180)
		defer tt.Close()
		card, _ := tt.Find("Item")
		badge, _ := tt.Find("Remove attachment")
		radius := theme.NestedRadius(theme.Metrics.ComposerRadius, theme.Metrics.ComposerInset)
		if tc.bubble {
			radius = theme.NestedRadius(theme.Metrics.RadiusLarge, theme.Metrics.BubbleInset)
		}
		delta := radius * (1 - 1/float32(math.Sqrt2))
		if !tc.image && card.H != 40 || badge.H != 44 || math.Abs(float64(badge.Center().X-(card.X+card.W-delta))) > .01 || math.Abs(float64(badge.Center().Y-card.Y-delta)) > .01 {
			t.Fatal(tc, card, badge, radius)
		}
		tt.FingerDown(badge.Center())
		tt.FingerUp(badge.Center())
		if removed != 1 {
			t.Fatal(removed)
		}
	}
}

// TestComposerChipConcealed 验证落点仍参与换行，动画结束后才恢复点击。
func TestComposerChipConcealed(t *testing.T) {
	for _, width := range []float32{180, 390} {
		theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: true})
		hidden := ui.NewSignal(true)
		removed := 0
		var chip ui.Element
		tt := ui.NewTester(func() {
			ApplyTheme(theme)
			ui.Row().Style(s.Wrap(true), s.Padding(24), s.Gap(8)).Children(func() {
				ComposerChip(ComposerChipOpt{Label: "first quote"})
				chip = ComposerChip(ComposerChipOpt{Label: "next quote", Concealed: hidden.Get, OnRemove: func() { removed++ }})
			})
		}, width, 200)
		before := chip.Bounds()
		if before.Empty() {
			t.Fatal(before)
		}
		hidden.Set(false)
		tt.Frame()
		button, ok := tt.Find("Remove attachment")
		if !ok || chip.Bounds() != before {
			t.Fatal(button, chip.Bounds(), before)
		}
		for _, concealed := range []bool{true, false} {
			hidden.Set(concealed)
			tt.Frame()
			tt.FingerDown(button.Center())
			tt.FingerUp(button.Center())
			if (removed == 0) != concealed {
				t.Fatal(concealed, removed)
			}
		}
		tt.Close()
	}
}
