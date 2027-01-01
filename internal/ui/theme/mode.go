package theme

import "fyne.io/fyne/v2"

// Mode — вибір користувача: яку тему показувати.
type Mode string

const (
	ModeSystem Mode = "system" // як у системі, змінюється разом із нею
	ModeDark   Mode = "dark"
	ModeLight  Mode = "light"
)

const modeKey = "theme.mode"

// LoadMode читає збережений вибір; без нього або з невідомим — ModeSystem.
func LoadMode(prefs fyne.Preferences) Mode {
	switch mode := Mode(prefs.String(modeKey)); mode {
	case ModeDark, ModeLight:
		return mode
	}
	return ModeSystem
}

// SetMode зберігає вибір і одразу застосовує його.
func SetMode(a fyne.App, mode Mode) {
	a.Preferences().SetString(modeKey, string(mode))
	a.Settings().SetTheme(New(mode))
}
