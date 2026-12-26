package kit

import (
	"fmt"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
	"time"
)

// TestAttachmentChip 验证旧入口复用草稿文件卡及其行尾按钮。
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
			defer tt.Close()
			tt.Frame()
			chip := element.Bounds()
			if chip.H != 40 {
				t.Fatalf("chip=%v", chip)
			}
			button, ok := tt.Find("Remove attachment")
			if ok != test.removable || ok && (button.W != 20 || button.H != 20) {
				t.Fatalf("remove=%v ok=%v", button, ok)
			}
			if test.removable {
				tt.MoveTo(chip.Center())
				if err := tt.Click("Remove attachment"); err != nil || removed != 1 {
					t.Fatalf("removed=%d err=%v", removed, err)
				}
			}
		})
	}
}

// TestAttachmentThumbnail 验证草稿图片中心只打开预览，角标中心只移除。
func TestAttachmentThumbnail(t *testing.T) {
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 80, 80)))
	for _, tc := range []struct {
		name  string
		touch bool
		side  float32
	}{{"desktop", false, 40}, {"touch", true, 56}} {
		t.Run(tc.name, func(t *testing.T) {
			opened, removed := 0, 0
			tt := ui.NewTester(func() {
				theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
				ApplyTheme(theme)
				ui.Row().Style(s.Padding(32)).Children(func() {
					AttachmentThumbnail(ThumbnailOpt{Label: "Photo", Image: func() ui.ImageSource { return bitmap }, OnOpen: func() { opened++ }, OnRemove: func() { removed++ }})
				})
			}, 390, 180)
			defer tt.Close()
			r, ok := tt.Find("Photo")
			if !ok || r.W != tc.side || r.H != tc.side {
				t.Fatal(r, ok)
			}
			if !tc.touch {
				tt.MoveTo(r.Center())
			}
			x, ok := tt.Find("Remove attachment")
			if !ok || x.Intersect(r) != x || x.Center().X <= r.Center().X || x.Center().Y >= r.Center().Y {
				t.Fatal(r, x)
			}
			click := func(p ui.Point) {
				if tc.touch {
					tt.FingerDown(p)
					tt.FingerUp(p)
				} else {
					tt.ClickAt(p)
				}
			}
			click(r.Center())
			if opened != 1 || removed != 0 {
				t.Fatalf("center: opened=%d, removed=%d", opened, removed)
			}
			click(x.Center())
			if opened != 1 || removed != 1 {
				t.Fatalf("badge: opened=%d, removed=%d", opened, removed)
			}
			if x.X <= r.Center().X || x.Y+x.H >= r.Center().Y {
				t.Fatalf("badge %v crosses the photo midlines at %v", x, r.Center())
			}
		})
	}
}

// TestComposerChipRemoveVisibility 验证桌面悬停和键盘聚焦才显示移除按钮，触控静止时也显示。
func TestComposerChipRemoveVisibility(t *testing.T) {
	for _, tc := range []struct {
		name  string
		touch bool
		icon  *ui.SVG
	}{{"desktop file", false, IconFileText}, {"desktop quote", false, IconQuote}, {"touch quote", true, IconQuote}} {
		t.Run(tc.name, func(t *testing.T) {
			theme, _ := BuildTheme("workbench", "one", false, ThemeOptions{Touch: tc.touch})
			var chip ui.Element
			tt := ui.NewTester(func() {
				ApplyTheme(theme)
				ui.Row().Style(s.Padding(20)).Children(func() {
					chip = ComposerChip(ComposerChipOpt{Label: "Attachment", Icon: tc.icon, OnRemove: func() {}})
				})
			}, 320, 100)
			defer tt.Close()
			bounds := chip.Bounds()
			slot, ok := tt.Find("Remove attachment")
			if !ok || slot.Empty() {
				t.Fatal("remove slot missing")
			}
			shown := func() bool {
				p := tt.Image()
				for y := int(slot.Y); y < int(slot.Y+slot.H); y++ {
					for x := int(slot.X); x < int(slot.X+slot.W); x++ {
						v := p.RGBAAt(x, y)
						if v.R != theme.Colors.ComposerControl.R || v.G != theme.Colors.ComposerControl.G || v.B != theme.Colors.ComposerControl.B {
							return true
						}
					}
				}
				return false
			}
			if shown() != tc.touch {
				t.Errorf("idle remove button: visible=%v, want %v", shown(), tc.touch)
			}
			tt.MoveTo(ui.Point{X: bounds.X + 8, Y: bounds.Center().Y})
			if !shown() || chip.Bounds() != bounds {
				t.Error("hover did not reveal button in its reserved slot")
			}
			tt.MoveTo(ui.Point{})
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Remove attachment") || !shown() || chip.Bounds() != bounds {
				t.Error("keyboard focus did not reveal button in its reserved slot")
			}
		})
	}
}

// TestAttachmentThumbnailOutline 验证草稿与历史图片均有圆角及描边，历史图片仍为 64 点。
func TestAttachmentThumbnailOutline(t *testing.T) {
	for _, tc := range []struct {
		name   string
		theme  Theme
		bubble bool
	}{{"light", OneLight(), false}, {"dark", OneDark(), false}, {"bubble light", OneLight(), true}, {"bubble dark", OneDark(), true}} {
		t.Run(tc.name, func(t *testing.T) {
			ink := color.RGBA{R: 0xf0, G: 0x30, B: 0x70, A: 0xff}
			pixels := image.NewRGBA(image.Rect(0, 0, 64, 64))
			draw.Draw(pixels, pixels.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
			bitmap := ui.NewBitmap(pixels)
			tt := ui.NewTester(func() {
				ApplyTheme(tc.theme)
				ui.Row().Style(s.Background(tc.theme.Colors.Canvas), s.Padding(16)).Children(func() {
					AttachmentThumbnail(ThumbnailOpt{Label: "Photo", Image: func() ui.ImageSource { return bitmap }, InBubble: tc.bubble})
				})
			}, 160, 120)
			defer tt.Close()
			r, ok := tt.Find("Photo")
			want := float32(40)
			if tc.bubble {
				want = 64
			}
			if !ok || r.W != want || r.H != want {
				t.Fatalf("photo = %v, found = %v", r, ok)
			}
			im := tt.Image()
			x, y := int(r.X), int(r.Y)
			edge, inner, corner := im.RGBAAt(int(r.Center().X), y), im.RGBAAt(int(r.Center().X), y+1), im.RGBAAt(x, y)
			if edge == ink || edge == corner || inner != ink || corner != im.RGBAAt(x-1, y) {
				t.Fatalf("top edge = %v, inner = %v, corner = %v", edge, inner, corner)
			}
		})
	}
}

// TestComposerChipInBubble 验证历史图片、文件和引用共用主题外框，不显示移除按钮。
func TestComposerChipInBubble(t *testing.T) {
	for _, tc := range []struct {
		theme string
		touch bool
	}{
		{"workbench", false}, {"floating", false}, {"sharp", false}, {"workbench", true},
	} {
		for _, kind := range []string{"image", "file", "quote"} {
			t.Run(fmt.Sprintf("%s/touch=%t/%s", tc.theme, tc.touch, kind), func(t *testing.T) {
				theme, _ := BuildTheme(tc.theme, "one", false, ThemeOptions{Touch: tc.touch})
				theme.Colors.Border = s.Hex("#182c50")
				theme.Colors.Inset = s.Hex("#c7dff0")
				pixels := image.NewRGBA(image.Rect(0, 0, 64, 64))
				ink := theme.Colors.Inset
				draw.Draw(pixels, pixels.Bounds(), image.NewUniform(color.RGBA{ink.R, ink.G, ink.B, ink.A}), image.Point{}, draw.Src)
				bitmap := ui.NewBitmap(pixels)
				wantH := float32(40)
				if kind == "image" {
					wantH = 64
				}
				var card ui.Element
				tt := ui.NewTester(func() {
					ApplyTheme(theme)
					ui.Column().Style(s.Padding(16), s.Gap(16), s.Background(theme.Colors.Canvas)).Children(func() {
						if kind == "image" {
							card = AttachmentThumbnail(ThumbnailOpt{Label: "Item", Image: func() ui.ImageSource { return bitmap }, InBubble: true})
						} else {
							icon := IconFileText
							if kind == "quote" {
								icon = IconQuote
							}
							card = ComposerChip(ComposerChipOpt{Label: "Item", Icon: icon, InBubble: true})
						}
						radius := theme.Metrics.Radius
						reference := ui.Box().Label("Reference").Style(s.AlignSelf(s.Start), s.Width(64), s.Height(wantH), s.Overflow(s.Clip), s.Radius(radius), s.Background(ink)).DrawOver(func(p *ui.Painter, r ui.Rect) { p.Border(r, theme.Colors.Border, 1, radius) })
						if kind == "image" {
							reference.Children(func() { ui.Image(func() ui.ImageSource { return bitmap }).Style(s.Width(64), s.Height(64)) })
						}
					})
				}, 240, 200)
				defer tt.Close()
				r := card.Bounds()
				if r.H != wantH || kind == "image" && r.W != 64 || tt.HasText("Remove attachment") {
					t.Fatal(r, tt.Texts())
				}
				ref, _ := tt.Find("Reference")
				im := tt.Image()
				for y := 0; y <= int(theme.Metrics.Radius); y++ {
					for x := 0; x <= int(theme.Metrics.Radius); x++ {
						if got, want := im.RGBAAt(int(r.X)+x, int(r.Y)+y), im.RGBAAt(int(ref.X)+x, int(ref.Y)+y); got != want {
							t.Fatalf("outline at %d,%d: %v want %v", x, y, got, want)
						}
					}
				}
				if !pixelNear(tt, r.Center().X, r.Y, theme.Colors.Border, 1) || !pixelNear(tt, r.Center().X, r.Y+1, ink, 1) {
					t.Fatal("expected exactly one point of inner border")
				}
			})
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

// TestDraftAttachmentsMixed 验证混排和换行后的尺寸、描边和独立热区。
func TestDraftAttachmentsMixed(t *testing.T) {
	ink := color.RGBA{R: 0xf0, G: 0x30, B: 0x70, A: 0xff}
	pixels := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(pixels, pixels.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
	bitmap := ui.NewBitmap(pixels)
	for _, id := range []string{"workbench", "floating", "sharp"} {
		for _, height := range []float32{40, 56} {
			for _, tc := range []struct {
				name        string
				width       float32
				photo, wrap bool
			}{
				{"quote and photo", 360, false, false}, {"two photos", 180, true, false}, {"wrap", 168, false, true},
			} {
				t.Run(fmt.Sprintf("%s/%g/%s", id, height, tc.name), func(t *testing.T) {
					theme, _ := BuildTheme(id, "one", false, ThemeOptions{Touch: height == 56})
					// 不透明描边可在各个表面精确比对。
					theme.Colors.Border = s.Hex("#51446a")
					var cards [2]ui.Element
					var opened, removed [2]int
					tt := ui.NewTester(func() {
						ApplyTheme(theme)
						ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8), s.Wrap(true), s.Background(theme.Colors.Canvas)).Children(func() {
							for i, label := range []string{"First", "Second"} {
								open, remove := func() { opened[i]++ }, func() { removed[i]++ }
								if i == 1 || tc.photo {
									cards[i] = AttachmentThumbnail(ThumbnailOpt{Label: label, Image: func() ui.ImageSource { return bitmap }, OnOpen: open, OnRemove: remove})
								} else {
									cards[i] = ComposerChip(ComposerChipOpt{Label: label, Icon: IconQuote, Content: func() {
										ui.Text(strings.Repeat("Reference ", 20)).Style(s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0))
									}, OnOpen: open, OnRemove: remove, RemoveLabel: "Remove first"})
								}
							}
						})
					}, tc.width, 230)
					defer tt.Close()
					rects := [2]ui.Rect{cards[0].Bounds(), cards[1].Bounds()}
					if (rects[1].Y > rects[0].Y) != tc.wrap {
						t.Errorf("wrap=%t, cards=%v", tc.wrap, rects)
					}
					for i, r := range rects {
						if r.H != height || (i == 1 || tc.photo) && r.W != height {
							t.Fatalf("height or square mismatch: %v", rects)
						}
						if !pixelNear(tt, r.Center().X, r.Y, theme.Colors.Border, 1) {
							t.Errorf("missing border on card %d", i)
						}
						if (theme.Metrics.Radius > 0) != pixelNear(tt, r.X, r.Y, theme.Colors.Canvas, 1) {
							t.Errorf("wrong radius on card %d", i)
						}
						if !theme.Touch {
							tt.MoveTo(r.Center())
							tt.Advance(time.Millisecond * 30)
						}
						var remove ui.Rect
						for _, n := range tt.AccessAll() {
							b := ui.Rect{X: float32(n.UnclippedBounds.X), Y: float32(n.UnclippedBounds.Y), W: float32(n.UnclippedBounds.W), H: float32(n.UnclippedBounds.H)}
							if n.Role == ui.RoleButton && (n.Name == "Remove attachment" || n.Name == "Remove first") && r.Contains(b.Center()) {
								remove = b
								break
							}
						}
						if remove.Empty() || remove.Intersect(r) != remove || !remove.Intersect(rects[1-i]).Empty() {
							t.Fatalf("remove %d = %v, cards %v", i, remove, rects)
						}
						click := func(p ui.Point) {
							if theme.Touch {
								tt.FingerDown(p)
								tt.FingerUp(p)
							} else {
								tt.ClickAt(p)
							}
						}
						click(remove.Center())
						if removed[i] != 1 || opened[i] != 0 || opened[1-i] != i || removed[1-i] != i {
							t.Fatalf("removing %d: opened=%v removed=%v", i, opened, removed)
						}
						preview := r.Center()
						if i == 0 && !tc.photo {
							preview.X = r.X + 8
						}
						click(preview)
						if opened[i] != 1 || removed[i] != 1 || removed[1-i] != i {
							t.Fatalf("opening %d: opened=%v removed=%v", i, opened, removed)
						}
					}
				})
			}
		}
	}
}
