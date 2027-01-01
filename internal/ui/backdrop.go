package ui

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uitheme "music-player/internal/ui/theme"
)

// backdrop — градієнтний фон вікна. Малюється один раз на тему в малому
// розмірі, далі його розтягує GPU.
type backdrop struct {
	widget.BaseWidget
	image *canvas.Image
	base  color.NRGBA // основа палітри, для якої намальовано image
}

func newBackdrop() *backdrop {
	b := &backdrop{image: canvas.NewImageFromImage(nil)}
	b.image.FillMode = canvas.ImageFillStretch
	b.image.ScaleMode = canvas.ImageScaleSmooth
	b.ExtendBaseWidget(b)
	b.paint()
	return b
}

func (b *backdrop) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.image)
}

// Refresh перемальовує фон лише тоді, коли змінилась палітра.
func (b *backdrop) Refresh() {
	if b.paint() {
		b.BaseWidget.Refresh()
	}
}

func (b *backdrop) paint() bool {
	palette := uitheme.Dark
	settings := fyne.CurrentApp().Settings()
	if th, ok := settings.Theme().(*uitheme.Theme); ok {
		palette = th.Palette(settings.ThemeVariant())
	}
	if b.image.Image != nil && b.base == palette.Base {
		return false
	}
	b.base = palette.Base
	b.image.Image = paintPalette(palette)
	return true
}

// paintPalette змішує основу палітри з її кольоровими плямами.
func paintPalette(p uitheme.Palette) image.Image {
	const w, h = 320, 200
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			r, g, b := float64(p.Base.R), float64(p.Base.G), float64(p.Base.B)
			for _, s := range p.Blobs {
				dx, dy := float64(x)/w-s.X, float64(y)/h-s.Y
				k := math.Exp(-(dx*dx + dy*dy) / (s.R * s.R) * 2.5)
				r += (float64(s.Color.R) - r) * k
				g += (float64(s.Color.G) - g) * k
				b += (float64(s.Color.B) - b) * k
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(b), 0xff})
		}
	}
	return img
}
