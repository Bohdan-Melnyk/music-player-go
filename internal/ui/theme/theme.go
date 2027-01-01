// Package theme — скляна тема плеєра: кольори, обводки й тіні для темного
// та світлого вигляду, а також вибір між ними.
package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

// Власні кольори теми. Віджети беруть їх так само, як стандартні: через
// Color(name, variant), тому вони оновлюються разом із темою.
const (
	ColorNameGlassTint   fyne.ThemeColorName = "glassTint"
	ColorNameGlassBorder fyne.ThemeColorName = "glassBorder"
	ColorNameGlassShadow fyne.ThemeColorName = "glassShadow"
	ColorNameGlow        fyne.ThemeColorName = "glow"
)

// Розміри скла, однакові для обох тем.
const (
	GlassBlurRadius  float32 = 20
	GlassBorderWidth float32 = 1
)

// selectionAlpha — непрозорість акценту під виділеним рядком.
const selectionAlpha = 0x2b

// Theme — тема Fyne з кольорами Dark або Light; решту бере зі стандартної.
type Theme struct {
	fyne.Theme
	mode Mode
}

var _ fyne.Theme = (*Theme)(nil)

// New створює тему для режиму.
func New(mode Mode) *Theme {
	return &Theme{Theme: theme.DefaultTheme(), mode: mode}
}

// variant враховує режим: лише «системна» зважає на варіант від Fyne.
func (t *Theme) variant(system fyne.ThemeVariant) fyne.ThemeVariant {
	switch t.mode {
	case ModeDark:
		return theme.VariantDark
	case ModeLight:
		return theme.VariantLight
	}
	return system
}

// Palette повертає кольори, які діють за такого системного варіанта.
func (t *Theme) Palette(system fyne.ThemeVariant) Palette {
	if t.variant(system) == theme.VariantLight {
		return Light
	}
	return Dark
}

func (t *Theme) Color(name fyne.ThemeColorName, system fyne.ThemeVariant) color.Color {
	p := t.Palette(system)
	switch name {
	case ColorNameGlassTint:
		return p.GlassTint
	case ColorNameGlassBorder:
		return p.GlassBorder
	case ColorNameGlassShadow:
		return p.GlassShadow
	case ColorNameGlow:
		return p.Glow

	case theme.ColorNameBackground:
		return p.Base
	case theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground, theme.ColorNameHeaderBackground:
		return p.Surface
	case theme.ColorNameForeground:
		return p.Text
	case theme.ColorNamePlaceHolder:
		return p.Muted
	case theme.ColorNameDisabled:
		return p.Disabled
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return p.Accent
	case theme.ColorNameForegroundOnPrimary:
		return p.OnAccent
	case theme.ColorNameFocus, theme.ColorNameSelection:
		return withAlpha(p.Accent, selectionAlpha)
	case theme.ColorNameButton, theme.ColorNameDisabledButton,
		theme.ColorNameInputBackground, theme.ColorNameInputBorder:
		return p.Fill
	case theme.ColorNameHover:
		return p.Hover
	case theme.ColorNamePressed:
		return p.Pressed
	case theme.ColorNameScrollBar:
		return p.Disabled
	case theme.ColorNameScrollBarBackground, theme.ColorNameSeparator,
		theme.ColorNameShadow: // стандартна тінь — це смуга біля краю прокрутки
		return color.Transparent
	}
	return t.Theme.Color(name, t.variant(system))
}

func (t *Theme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius,
		theme.SizeNameSelectionRadius, theme.SizeNameMenuRadius, theme.SizeNamePopupRadius:
		return 10
	case theme.SizeNameDialogRadius:
		return 20
	}
	return t.Theme.Size(name)
}

// GlassShadow — м'яка тінь під острівцем.
func GlassShadow(th fyne.Theme, variant fyne.ThemeVariant) canvas.Shadow {
	return canvas.Shadow{
		Color:      th.Color(ColorNameGlassShadow, variant),
		BlurRadius: 24,
		Offset:     fyne.NewPos(0, 6),
		Variant:    canvas.DropShadow,
	}
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
