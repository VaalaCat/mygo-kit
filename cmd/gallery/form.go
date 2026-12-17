package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var (
	fieldName, fieldBadName, fieldBaseURL = ui.NewSignal("my-provider"), ui.NewSignal("not a valid id"), ui.NewSignal("https://api.example.com/v1")
	fieldProtocol                         = ui.NewSignal("openai-chat")
	fieldInherit                          = ui.NewSignal(true)

	settingsAppearance                                        = ui.NewSignal(0)
	settingsReduceMotion, settingsNotify                      = ui.NewSignal(false), ui.NewSignal(false)
	settingsTheme                                             = ui.NewSignal("One Light")
	settingsProviderID, settingsProviderURL, settingsProvider = ui.NewSignal("openai"), ui.NewSignal("https://api.openai.com/v1"), ui.NewSignal("openai-chat")
)

func init() {
	register(page{name: "Field", order: 52, view: func() {
		theme := kit.GetTheme()
		pageBody(func() {
			sectionTitle(t("Field: label above, description or error below (16 between fields)"))

			ui.Column().Style(s.Width(360), s.Gap(theme.Space(4))).Children(func() {
				kit.Field(kit.FieldOpt{Label: t("Provider ID"), Description: t("Used in config.yaml and as the model prefix.")}, func() ui.Element {
					return kit.TextInputWith(fieldName, kit.InputOpt{Placeholder: "openai"}).Element
				})
				kit.Field(kit.FieldOpt{Label: t("Name"), Description: t("Hidden while there is an error."), Error: t("Only letters, digits and dashes.")}, func() ui.Element {
					return kit.TextInputWith(fieldBadName, kit.InputOpt{Invalid: true}).Element
				})
				kit.Field(kit.FieldOpt{Label: t("Base URL")}, func() ui.Element {
					return kit.TextInputWith(fieldBaseURL, kit.InputOpt{ReadOnly: true}).Element
				})
				kit.Field(kit.FieldOpt{Label: t("Protocol"), Description: t("Wire format of the provider.")}, func() ui.Element {
					return kit.Select(fieldProtocol, kit.SelectOpt{Bordered: true, Options: []kit.SelectOption{{Value: "openai-chat", Label: "OpenAI Chat"}, {Value: "anthropic", Label: "Anthropic"}}})
				})
				kit.Field(kit.FieldOpt{Label: t("Inherit settings"), Description: t("Use the default provider's headers.")}, func() ui.Element {
					return kit.Switch(fieldInherit, "")
				})
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("FieldMessage"))

			ui.Column().Style(s.Gap(theme.Space(1))).Children(func() {
				kit.FieldMessage(kit.MessageDescription, t("A description in muted text."))
				kit.FieldMessage(kit.MessageWarning, t("A warning in the warning color."))
				kit.FieldMessage(kit.MessageError, t("An error in the danger color."))
			})
			kit.Divider(kit.DividerHorizontal)
			sectionTitle(t("InlineHint"))

			ui.Column().Style(s.Width(280), s.Background(theme.Colors.Panel)).Children(func() {
				kit.InlineHint(t("Loading…"), true)
				kit.InlineHint(t("No conversations yet"), false)
			})
		})
	}})
	register(page{name: "Settings form", order: 53, view: func() {
		theme := kit.GetTheme()
		options := []kit.SelectOption{{Value: "One Light", Label: "One Light"}, {Value: "One Dark", Label: "One Dark"}}
		kit.SettingPage(t("Settings"), func() {
			kit.Button(t("Revert"))
			kit.PrimaryButton(t("Apply"))
		}, func() {
			kit.SettingSection(t("General"), func() {
				kit.FormRow(kit.FormRowOpt{Title: t("Appearance"), Description: t("System follows the operating system."), Kind: kit.FormKindValue, Control: func() {
					kit.Segmented(settingsAppearance, []string{t("System"), t("Light"), t("Dark")}).Label(t("Appearance"))
				}})
				kit.FormRow(kit.FormRowOpt{Title: t("Color theme"), Description: "", Kind: kit.FormKindValue, Control: func() {
					kit.Select(settingsTheme, kit.SelectOpt{Bordered: true, Options: options}).Label(t("Color theme")).Style(s.Width(theme.Space(40)))
				}})
				kit.FormRow(kit.FormRowOpt{Title: t("Reduce motion"), Description: t("Turns off transitions and spinners."), Kind: kit.FormKindValue, Control: func() {
					kit.Switch(settingsReduceMotion, "").Label(t("Reduce motion"))
				}})
				kit.FormRow(kit.FormRowOpt{Title: t("Notify when a turn finishes"), Description: "", Kind: kit.FormKindValue, Control: func() {
					kit.Switch(settingsNotify, "").Label(t("Notify"))
				}})
			})
			kit.SettingSection(t("Model provider"), func() {
				ui.Column().Style(s.Padding(theme.Space(3)), s.Gap(theme.Space(4))).Children(func() {
					kit.Field(kit.FieldOpt{Label: t("Provider ID")}, func() ui.Element {
						return kit.TextInputWith(settingsProviderID, kit.InputOpt{ReadOnly: true}).Element
					})
					kit.Field(kit.FieldOpt{Label: t("Base URL"), Description: t("Include the /v1 suffix.")}, func() ui.Element {
						return kit.TextInputWith(settingsProviderURL, kit.InputOpt{}).Element
					})
					kit.Field(kit.FieldOpt{Label: t("Protocol")}, func() ui.Element {
						return kit.Select(settingsProvider, kit.SelectOpt{Bordered: true, Options: []kit.SelectOption{{Value: "openai-chat", Label: "OpenAI Chat"}, {Value: "anthropic", Label: "Anthropic"}}})
					})
				})
			})
		})
	}})
}
