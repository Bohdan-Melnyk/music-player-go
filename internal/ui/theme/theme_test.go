package theme

import (
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestModeSelectsPalette(t *testing.T) {
	cases := []struct {
		mode   Mode
		system fyne.ThemeVariant
		want   Palette
	}{
		{ModeSystem, theme.VariantDark, Dark},
		{ModeSystem, theme.VariantLight, Light},
		{ModeDark, theme.VariantLight, Dark},
		{ModeLight, theme.VariantDark, Light},
	}
	for _, c := range cases {
		th := New(c.mode)
		if got := th.Color(theme.ColorNameForeground, c.system); got != c.want.Text {
			t.Errorf("%s, системний варіант %d: текст %v, очікували %v", c.mode, c.system, got, c.want.Text)
		}
		// Кольори, яких немає в палітрі, теж мають зважати на режим
		want := theme.DefaultTheme().Color(theme.ColorNameForegroundOnError, New(c.mode).variant(c.system))
		if got := th.Color(theme.ColorNameForegroundOnError, c.system); got != want {
			t.Errorf("%s, системний варіант %d: стандартний колір %v, очікували %v", c.mode, c.system, got, want)
		}
	}
}

func TestSetModeSavesAndApplies(t *testing.T) {
	a := test.NewTempApp(t)
	if got := LoadMode(a.Preferences()); got != ModeSystem {
		t.Fatalf("без збереженого вибору режим %q, очікували %q", got, ModeSystem)
	}
	for _, mode := range []Mode{ModeDark, ModeLight, ModeSystem} {
		SetMode(a, mode)
		if got := LoadMode(a.Preferences()); got != mode {
			t.Errorf("збережено %q, очікували %q", got, mode)
		}
		if th, ok := a.Settings().Theme().(*Theme); !ok || th.mode != mode {
			t.Errorf("режим %q не застосовано", mode)
		}
	}

	a.Preferences().SetString(modeKey, "sepia")
	if got := LoadMode(a.Preferences()); got != ModeSystem {
		t.Errorf("невідоме значення дало %q, очікували %q", got, ModeSystem)
	}
}

// Текст на склі має лишатися читабельним над будь-якою плямою фону.
func TestContrastOnGlass(t *testing.T) {
	for name, p := range map[string]Palette{"dark": Dark, "light": Light} {
		backgrounds := []color.NRGBA{p.Base}
		for _, b := range p.Blobs {
			backgrounds = append(backgrounds, b.Color)
		}
		for _, bg := range backgrounds {
			glass := over(p.GlassTint, bg)
			check(t, name+": текст на склі", p.Text, glass, 7)
			check(t, name+": другорядний текст на склі", p.Muted, glass, 4.5)
			check(t, name+": акцент на склі", p.Accent, glass, 3)

			selected := over(withAlpha(p.Accent, selectionAlpha), glass)
			check(t, name+": назва у виділеному рядку", p.Text, selected, 7)
			check(t, name+": виконавець у виділеному рядку", p.Muted, selected, 4.5)
		}
		check(t, name+": текст у меню", p.Text, p.Surface, 7)
		check(t, name+": другорядний текст у меню", p.Muted, p.Surface, 4.5)
		check(t, name+": текст на акценті", p.OnAccent, p.Accent, 4.5)
	}
}

func check(t *testing.T, what string, fg, bg color.NRGBA, min float64) {
	t.Helper()
	a, b := luminance(over(fg, bg)), luminance(bg)
	if got := (math.Max(a, b) + 0.05) / (math.Min(a, b) + 0.05); got < min {
		t.Errorf("%s (тло %v): контраст %.2f, потрібно щонайменше %.1f", what, bg, got, min)
	}
}

// over накладає напівпрозорий колір на непрозоре тло.
func over(c, bg color.NRGBA) color.NRGBA {
	mix := func(c8, bg8 uint8) uint8 {
		k := float64(c.A) / 255
		return uint8(math.Round(float64(c8)*k + float64(bg8)*(1-k)))
	}
	return color.NRGBA{mix(c.R, bg.R), mix(c.G, bg.G), mix(c.B, bg.B), 0xff}
}

// luminance — відносна яскравість за WCAG.
func luminance(c color.NRGBA) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}
