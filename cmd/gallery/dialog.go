package main

import (
	"strings"

	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	dialogOpen, popoverOpen             = ui.NewSignal(false), ui.NewSignal(false)
	confirmOpen, dangerOpen, renameOpen = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	tabsDialogOpen, readOnlyDialogOpen  = ui.NewSignal(false), ui.NewSignal(false)
	dialogTab                           = ui.NewSignal(0)
	renameText                          = ui.NewSignal("Refactor the parser")
	dialogResult                        = ui.NewSignal("(none)")
)

func init() {
	register(page{name: "Dialog", order: 17, view: func() {
		pageBody(func() {
			sectionTitle(t("Dialog"))
			kit.Button(t("Open dialog")).Style(s.AlignSelf(s.Start)).OnClick(func() {
				dialogOpen.Set(true)
			})
			kit.Dialog(dialogOpen, t("Native dialog"), func() {
				ui.Text(t("Focus stays inside this dialog. Escape returns it to the trigger."))
				kit.PrimaryButton(t("Done")).OnClick(func() {
					dialogOpen.Set(false)
				})
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("DialogWith (cancel + confirm, Enter confirms, Esc cancels)"))
			ui.Row().Style(s.Gap(8)).Children(func() {
				kit.Button(t("Confirm")).OnClick(func() {
					confirmOpen.Set(true)
				})
				kit.Button(t("Danger")).OnClick(func() {
					dangerOpen.Set(true)
				})
				kit.Button(t("With input")).OnClick(func() {
					renameOpen.Set(true)
				})
				kit.Button(t("With tabs")).OnClick(func() {
					tabsDialogOpen.Set(true)
				})
				kit.Button(t("Read-only values")).OnClick(func() {
					readOnlyDialogOpen.Set(true)
				})
			})
			ui.Text(func() string {
				result := dialogResult.Get()
				if title, ok := strings.CutPrefix(result, "rename: "); ok {
					return t("Last result: ") + t("rename: ") + title
				}
				return t("Last result: ") + t(result)
			}).Style(s.TextColor(kit.GetTheme().Colors.TextSecondary))
			kit.DialogWith(confirmOpen, kit.DialogOpt{Title: t("Compact context"), Description: t("Older turns are summarized to free up the context window."), ConfirmLabel: t("Compact"), OnConfirm: func() { dialogResult.Set("compact") }}, nil)
			kit.DialogWith(dangerOpen, kit.DialogOpt{Title: t("Delete conversation"), Description: t("This cannot be undone."), ConfirmLabel: t("Delete"), Danger: true, OnConfirm: func() { dialogResult.Set("delete") }}, nil)
			empty := func() bool { return renameText.Get() == "" }
			kit.DialogWith(renameOpen, kit.DialogOpt{Title: t("Rename"), FocusInput: true, ConfirmLabel: t("Save"), ConfirmDisabled: empty, OnConfirm: func() { dialogResult.Set("rename: " + renameText.Peek()) }}, func(confirm func()) {
				theme := kit.GetTheme()
				kit.Field(kit.FieldOpt{Label: t("Title")}, func() ui.Element {
					return kit.TextInput(renameText).OnSubmit(confirm).Element.AutoFocus().Style(s.When(empty, s.BorderColor(theme.Colors.Danger)))
				})
				ui.Show(empty, func() { kit.FieldMessage(kit.MessageError, t("A title is required.")) })
			})
			// 正文是页签加一个输入框：打开时焦点落在输入框上，页签不显示焦点环。
			kit.DialogWith(tabsDialogOpen, kit.DialogOpt{Title: t("Settings"), FocusInput: true, ConfirmLabel: t("Save")}, func(confirm func()) {
				kit.Tabs(dialogTab, []string{t("General"), t("Advanced")})
				kit.Field(kit.FieldOpt{Label: t("Title")}, func() ui.Element {
					return kit.TextInput(renameText).OnSubmit(confirm).Element.AutoFocus()
				})
			})
			// 正文没有可编辑输入：打开时焦点不落在任何可见控件上，Enter 仍然确认。
			kit.DialogWith(readOnlyDialogOpen, kit.DialogOpt{Title: t("Provider details"), ConfirmLabel: t("Close")}, func(_ func()) {
				kit.Field(kit.FieldOpt{Label: t("Provider ID")}, func() ui.Element {
					return kit.TextInputWith(readOnlyValue, kit.InputOpt{ReadOnly: true}).Element
				})
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("Popover and tooltip"))
			ui.Row().Style(s.Gap(8)).Children(func() {
				anchor := kit.Button(t("Popover"))
				anchor.OnClick(func() {
					popoverOpen.Set(!popoverOpen.Peek())
				})
				kit.Popover(anchor, popoverOpen, func(panel ui.Element, _ *ui.Signal[ui.Element]) { ui.Text(t("Anchored content")) })
				kit.Tooltip(kit.Button(t("Hover for tooltip")), t("A short hint"))
			})
		})
	}})
}
