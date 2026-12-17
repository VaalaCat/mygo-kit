package kit

import (
	"embed"
	"github.com/VaalaCat/mygo/i18n"
	"github.com/VaalaCat/mygo/ui"
	"io/fs"
	"sync"
)

//go:embed locales/*.json
var localeFiles embed.FS

var libraryCatalog = sync.OnceValue(func() *i18n.Catalog {
	files, err := fs.Sub(localeFiles, "locales")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.NewLibraryCatalog(files, "en", "mygokit")
	if err != nil {
		panic(err)
	}
	return catalog
})

// text 使用当前窗口的语言和应用覆盖文案。
func text(key string) string {
	// 1. 共用只读文案目录。
	return libraryCatalog().Format(ui.Current().Locale(), key, nil)
}
