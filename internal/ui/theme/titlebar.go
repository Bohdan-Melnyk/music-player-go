package theme

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// SyncTitleBar тримає заголовок вікна в кольорі теми: сам Fyne завжди бере
// системний. Викликати після запуску застосунку, щоб обробник спрацьовував
// після внутрішнього обробника Fyne.
func SyncTitleBar(a fyne.App, w fyne.Window) {
	sync := func(s fyne.Settings) {
		if t, ok := s.Theme().(*Theme); ok {
			setDarkTitleBar(w, t.variant(s.ThemeVariant()) != theme.VariantLight)
		}
	}
	a.Settings().AddListener(sync)
	sync(a.Settings())
}
