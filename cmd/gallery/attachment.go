package main

import (
	kit "github.com/VaalaCat/mygo-kit"
	s "github.com/VaalaCat/mygo/style"
	"github.com/VaalaCat/mygo/ui"
)

var attachmentNames = []string{"screenshot-2026-10-31.png", "design.png", "a-rather-long-attachment-file-name-that-gets-truncated.png"}

func init() {
	register(page{name: "AttachmentChip", order: 44, view: func() {
		theme := kit.GetTheme()
		pageBody(func() {
			ui.Row().Style(s.Gap(theme.Space(2)), s.Wrap(true)).Children(func() {
				for _, name := range attachmentNames {
					visible := ui.NewSignal(true)
					ui.Show(visible, func() {
						kit.AttachmentChip(name, galleryImage.Source, func() {
							visible.Set(false)
						})
					})
				}
				kit.AttachmentChip("notes.txt"+t(" (no thumbnail)"), nil, nil)
			})
		})
	}})
}
