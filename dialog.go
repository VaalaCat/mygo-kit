package kit

import (
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

// dialogWidth 是 Dialog 面板的宽度。
const dialogWidth = 480

// isSheetDialog 在当前窗口宽度下是否使用底部面板？
func (t Theme) isSheetDialog(width float32) bool {
	return width < dialogWidth+t.Space(6)
}

// Dialog 创建模态对话框：标题栏加可滚动正文，焦点陷阱和 Escape 由框架处理；需要确认和取消按钮时用 DialogWith。
func Dialog(open *ui.Signal[bool], title string, content func(), options ...DialogOpt) {
	var opt DialogOpt
	if len(options) > 0 {
		opt = options[0]
	}
	opt.Title = title
	dialogLayout(open, func() DialogOpt { return opt }, func(func()) { content() }, false)
}

// DialogBodyKind 决定正文是否由行组件提供横向内缩。
type DialogBodyKind uint8

const (
	DialogBodyForm DialogBodyKind = iota // 表单正文与标题同列。
	DialogBodyList                       // 列表行和分隔线通栏。
)

// DialogOpt 描述 DialogWith 的标题、固定头部附加区、说明和确认按钮。
type DialogOpt struct {
	Body        DialogBodyKind
	FooterStart func() // 页脚起始端的附加操作。
	// FocusInput 由正文显式聚焦主输入，不自动聚焦确认按钮。
	FocusInput bool
	Title      string
	// Description 显示在滚动正文区域的开头，次要色；为空时不显示。
	Description string
	// HeaderExtra 放在标题栏下方、滚动正文上方且不随正文滚动，例如弹窗内的分段切换。
	HeaderExtra func()
	// ConfirmLabel 是确认按钮的文字；为空用库内置的「确定」。
	ConfirmLabel string
	// Danger 让确认按钮用 DangerButton，否则用 PrimaryButton。
	Danger bool
	// ConfirmDisabled 禁用确认按钮，Enter 也不会确认。
	ConfirmDisabled func() bool
	// OnConfirm 在点击确认或按 Enter 后调用。
	OnConfirm func()
	// KeepOpenOnConfirm 保留弹窗，由异步确认结果决定何时关闭。
	KeepOpenOnConfirm bool
}

// DialogWith 创建带固定标题栏、全宽滚动正文和固定页脚的模态对话框。
// body 为 nil 且没有说明或附加区时，只画标题和按钮。
// 桌面居中弹窗默认聚焦确认，触控端和底部面板默认聚焦标题；正文可指定主输入。取消和 Esc 只关闭对话框。
func DialogWith(open *ui.Signal[bool], opt DialogOpt, body func(confirm func())) {
	DialogDynamic(open, func() DialogOpt { return opt }, body)
}

// DialogDynamic 每次打开时读取标题、按钮和确认动作，关闭时由框架保留离场画面。
func DialogDynamic(open *ui.Signal[bool], build func() DialogOpt, body func(confirm func())) {
	dialogLayout(open, build, body, true)
}

// dialogLayout 根据窗口可用宽度选择底部面板或居中对话框。
func dialogLayout(open *ui.Signal[bool], build func() DialogOpt, body func(func()), confirming bool) {
	t := GetTheme()
	size := ui.Current().Size()
	ui.DynamicOn(func() bool { return t.isSheetDialog(size.Get().Width) }, func(narrow bool) {
		if narrow {
			bottomSheet(open, "", func() { dialogContent(open, ui.Untrack(build), body, confirming, true) })
			return
		}
		ui.DialogBase(open, func(back, panel ui.Element) {
			opt := ui.Untrack(build)
			dialogFrame(back, panel, &t, opt.Title)
			dialogContent(open, opt, body, confirming, false)
		})
	})
}

// dialogContent 固定标题与操作，只让正文滚动。
func dialogContent(open *ui.Signal[bool], opt DialogOpt, body func(func()), confirming, sheet bool) {
	// 1. 确认按钮和单行输入共用同一确认动作。
	t := GetTheme()
	disabled := func() bool { return opt.ConfirmDisabled != nil && opt.ConfirmDisabled() }
	submit := func() {
		if disabled() {
			return
		}
		if !opt.KeepOpenOnConfirm {
			open.Set(false)
		}
		if opt.OnConfirm != nil {
			opt.OnConfirm()
		}
	}
	if confirming {
		ui.Shortcut(0, ui.KeyEnter, submit)
	}
	// 2. 固定标题栏和附加区，正文独立滚动。
	hasContent := body != nil || opt.Description != "" || opt.HeaderExtra != nil
	edge, titleRole, align := t.Space(3), TextUI, s.Center
	headerBG := t.Colors.Panel
	minHeaderHeight, bottomPadding := t.Metrics.HeaderHeight, t.Space(2)
	if sheet {
		edge = t.Metrics.SheetInset + t.Metrics.HighlightInset
		headerBG = t.Colors.Raised
		if t.Touch {
			titleRole, align, headerBG = TextNavTitle, s.Start, s.Transparent
			minHeaderHeight, bottomPadding = 0, t.Space(5)
		}
	}
	if !hasContent && !sheet {
		headerBG = t.Colors.Raised
	}
	header := ui.Row().Style(s.MinHeight(minHeaderHeight), s.NoShrink(true), s.Padding(t.Space(2), edge, bottomPadding), s.Align(align), s.Background(headerBG)).Children(func() {
		t.TextRole(ui.Text(opt.Title), titleRole).Style(s.Shrink(1), s.MinWidth(0))
	})
	if sheet || t.Touch {
		header.TabStop(false).FocusRing(false).AutoFocus(ui.FocusOptions{PreventScroll: true})
	}
	if hasContent {
		Divider(DividerHorizontal)
	}
	if opt.HeaderExtra != nil {
		ui.Column().Style(s.NoShrink(true), s.Padding(t.Space(3), edge, 0)).Children(opt.HeaderExtra)
	}
	if hasContent {
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			inset, gap, foot := edge, t.Space(3), t.Space(2)
			if !confirming {
				gap, foot = t.Space(2), t.Space(3)
			}
			if opt.Body == DialogBodyList {
				inset, gap = edge-t.RowInset(), 0
			}
			inner := ui.Column().Style(s.Padding(t.Space(3), inset, foot), s.Gap(gap), s.NoShrink(true), s.Align(s.Stretch))
			inner.Children(func() {
				if opt.Description != "" {
					description := t.TextRole(ui.Text(opt.Description), TextUI).Style(s.TextColor(t.Colors.TextSecondary), s.MinWidth(0), s.NoShrink(true))
					if opt.Body == DialogBodyList {
						description.Style(s.Padding(0, edge-inset, t.Space(2)))
					}
				}
				if body != nil {
					body(submit)
				}
			})
		})
	}
	// 3. 页脚固定在底部并用反向行：确认按钮先于取消按钮建立，无输入控件时默认聚焦确认按钮，视觉仍在最右。
	if !confirming && opt.FooterStart == nil {
		return
	}
	ui.Row().Style(s.Reverse(true), s.Justify(s.Start), s.Padding(t.Space(1), edge, t.Space(3)), s.Gap(t.Space(2)), s.NoShrink(true)).Children(func() {
		if confirming {
			label := opt.ConfirmLabel
			if label == "" {
				label = text("confirm")
			}
			var confirm ui.Element
			if opt.Danger {
				confirm = DangerButton(label)
			} else {
				confirm = PrimaryButton(label)
			}
			confirm.Disabled(disabled).OnClick(submit)
			if !opt.FocusInput && !sheet && !t.Touch {
				confirm.AutoFocus()
				suppressButtonFocus[confirm] = true
				confirm.OnFocus(func(in bool) {
					if !in {
						delete(suppressButtonFocus, confirm)
						confirm.Repaint()
					}
				})
				ui.OnCleanup(func() { delete(suppressButtonFocus, confirm) })
			}
			Button(text("cancel")).OnClick(func() { open.Set(false) })
		}
		if opt.FooterStart != nil {
			ui.Spacer()
			opt.FooterStart()
		}
	})
}

// DialogListFooterButton 将触控抽屉的页脚操作对齐正文列表行。
func DialogListFooterButton(icon *ui.SVG, label string) ui.Element {
	button := ToolButton(icon, label, false)
	t := GetTheme()
	if t.Touch && t.isSheetDialog(ui.Current().Size().Peek().Width) {
		button.Style(s.MarginStart(-t.RowInset()), s.PaddingX(t.RowInset()))
	}
	return button
}

// dialogFrame 设置对话框遮罩和面板的统一外观。
func dialogFrame(back, panel ui.Element, t *Theme, title string) {
	// 1. 绘制遮罩与带阴影的对话框面板。
	back.Style(s.Background(t.Colors.Scrim))
	panel.Style(microTransition(*t, true))
	panel.Style(s.Width(dialogWidth), s.MaxWidth(s.Percent(90)), s.MaxHeight(s.Percent(85)), s.Radius(t.Metrics.RadiusLarge), s.Overflow(s.Clip), s.Background(t.Colors.Raised), s.BorderWidth(1), s.BorderColor(t.Colors.Border), s.Gap(0)).Label(title)
	applyPanelShadow(panel, t.Style.DialogShadow)
}

// SettingLayer 显示带固定页头和独立正文滚动区的设置弹层。有锚点时桌面从锚点展开。
func SettingLayer(open *ui.Signal[bool], anchor ui.Element, opt SettingPageOpt, compact func() bool, content func()) {
	t := GetTheme()
	const settingsLayerHeight, settingsPopoverHeight = 640, 420
	const settingsSheetFraction = .92
	opt.transparent, opt.titleInset = true, true
	actions := opt.Actions
	if !t.Touch {
		opt.Actions = func() {
			if actions != nil {
				actions()
			}
			root := func() bool { return opt.BackVisible == nil || !opt.BackVisible() }
			ui.Show(root, func() { IconButtonTip(IconX, text("close")).OnClick(func() { open.Set(false) }) })
		}
	}
	page := func() { SettingPage(opt, content) }
	viewport := ui.Current().Size()
	if t.Touch {
		opt.sheet = true
		sheet := bottomSheetOpt{detents: func() []float32 { return []float32{settingsSheetFraction} }, label: opt.Title, background: t.settingsPage, fitContent: compact != nil}
		if compact != nil {
			base := page
			safe := ui.Current().SafeArea()
			page = func() {
				ui.Column().Style(s.Height(func() s.Length {
					if compact() {
						return s.Auto
					}
					return s.Offset(max(0, viewport.Get().Height*settingsSheetFraction-safe.Get().Bottom-bottomSheetGrabberInset))
				}), s.MinHeight(0), s.Shrink(1)).Children(base)
			}
		}
		if t.Dark {
			// 工作位置和对话设置在抬高后的面板上再叠一层卡片。
			sheet.background = t.Colors.Raised
			t.settingsCard = sheet.background.Mix(t.Colors.Text, .09)
			t.settingsLine = t.settingsCard.Mix(t.Colors.Text, .135)
			base := page
			page = func() {
				nativeTheme := *ui.Untrack(ui.Current().Theme)
				ui.Themed(&nativeTheme).Style(s.Background(s.Transparent), s.Grow(1), s.MinHeight(0)).Children(func() {
					localThemes[&nativeTheme] = &t
					ui.OnCleanup(func() { delete(localThemes, &nativeTheme) })
					base()
				})
			}
		}
		bottomSheetPanel(open, sheet, page)
		return
	}
	if anchor.Valid() {
		PopoverWith(anchor, open, ui.Placement{Side: ui.SideTop, Align: s.End}, func(panel ui.Element, _ *ui.Signal[ui.Element]) {
			room := func() float32 {
				bounds := anchor.Bounds()
				return max(0, min(settingsPopoverHeight, max(bounds.Y, viewport.Get().Height-bounds.Y-bounds.H)-t.Space(2)))
			}
			panel.Style(s.Padding(0), s.Background(t.settingsPage), s.Width(dialogWidth), s.MaxWidth(s.Percent(90)), s.MaxHeight(room), s.Height(func() s.Length {
				if compact != nil && compact() {
					return s.Auto
				}
				return s.Offset(room())
			}), s.Overflow(s.Clip)).Children(page)
		})
		return
	}
	ui.DialogBase(open, func(back, panel ui.Element) {
		dialogFrame(back, panel, &t, opt.Title)
		panel.Style(s.Height(settingsLayerHeight), s.Background(t.settingsPage)).Children(page)
	})
}

// SettingLayerAction 使用对应密度设置页的主操作样式。
func SettingLayerAction(action NavAction) ui.Element {
	if GetTheme().Touch {
		return NavTextButton(action, true)
	}
	button := PrimaryButton(action.Label).OnClick(action.OnClick)
	if action.Disabled != nil {
		button.Disabled(action.Disabled)
	}
	return button
}
