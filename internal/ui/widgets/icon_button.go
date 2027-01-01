package widgets

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	uitheme "music-player/internal/ui/theme"
)

const (
	hoverScale   = 1.06
	pressedScale = 0.88
	iconShare    = 0.56 // частка діаметра, яку займає іконка

	springDuration = 220 * time.Millisecond
	glowDuration   = 450 * time.Millisecond
)

// IconButton — кругла кнопка: пружно стискається під натисканням і світиться
// після кліку.
type IconButton struct {
	widget.DisableableWidget
	OnTapped func()

	icon     fyne.Resource
	diameter float32
	filled   bool // суцільне тло кольору тексту, як у головної кнопки
	active   bool // увімкнений перемикач

	hovered, pressed, focused bool

	scale  float32
	glow   float32 // 0 — світіння щойно почалось, 1 — згасло
	spring *fyne.Animation
	flash  *fyne.Animation

	halo, background *canvas.Rectangle
	image            *canvas.Image
}

var (
	_ fyne.Tappable     = (*IconButton)(nil)
	_ fyne.Focusable    = (*IconButton)(nil)
	_ fyne.Disableable  = (*IconButton)(nil)
	_ desktop.Hoverable = (*IconButton)(nil)
	_ desktop.Mouseable = (*IconButton)(nil)
)

// NewIconButton створює кнопку без тла.
func NewIconButton(icon fyne.Resource, tapped func()) *IconButton {
	b := &IconButton{
		OnTapped: tapped, icon: icon, diameter: 36, scale: 1, glow: 1,
		halo:       canvas.NewRectangle(color.Transparent),
		background: canvas.NewRectangle(color.Transparent),
		image:      canvas.NewImageFromResource(icon),
	}
	b.image.FillMode = canvas.ImageFillContain
	b.ExtendBaseWidget(b)
	return b
}

// NewFilledIconButton створює більшу кнопку із суцільним тлом.
func NewFilledIconButton(icon fyne.Resource, tapped func()) *IconButton {
	b := NewIconButton(icon, tapped)
	b.diameter, b.filled = 44, true
	return b
}

// SetIcon змінює іконку.
func (b *IconButton) SetIcon(icon fyne.Resource) {
	if b.icon != icon {
		b.icon = icon
		b.Refresh()
	}
}

// SetActive позначає кнопку-перемикач увімкненою.
func (b *IconButton) SetActive(active bool) {
	if b.active != active {
		b.active = active
		b.Refresh()
	}
}

func (b *IconButton) Tapped(*fyne.PointEvent) {
	if b.Disabled() {
		return
	}
	b.startGlow()
	if b.OnTapped != nil {
		b.OnTapped()
	}
}

func (b *IconButton) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary && !b.Disabled() {
		b.setPointer(b.hovered, true)
	}
}

func (b *IconButton) MouseUp(*desktop.MouseEvent)    { b.setPointer(b.hovered, false) }
func (b *IconButton) MouseIn(*desktop.MouseEvent)    { b.setPointer(true, false) }
func (b *IconButton) MouseMoved(*desktop.MouseEvent) {}

// MouseOut також відпускає кнопку: MouseUp отримає вже інший віджет.
func (b *IconButton) MouseOut() { b.setPointer(false, false) }

func (b *IconButton) FocusGained() { b.focused = true; b.Refresh() }
func (b *IconButton) FocusLost()   { b.focused = false; b.Refresh() }

func (b *IconButton) TypedRune(rune) {}
func (b *IconButton) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeySpace {
		b.Tapped(nil)
	}
}

func (b *IconButton) setPointer(hovered, pressed bool) {
	if b.hovered == hovered && b.pressed == pressed {
		return
	}
	b.hovered, b.pressed = hovered, pressed
	b.Refresh()

	target := float32(1)
	switch {
	case b.Disabled():
	case pressed:
		target = pressedScale
	case hovered:
		target = hoverScale
	}
	from := b.scale
	if b.spring != nil {
		b.spring.Stop()
	}
	b.spring = animate(springDuration, func(k float32) {
		b.scale = from + (target-from)*springOut(k)
		b.relayout()
	})
}

func (b *IconButton) startGlow() {
	if b.flash != nil {
		b.flash.Stop()
	}
	b.flash = animate(glowDuration, func(k float32) {
		b.glow = k
		b.relayout()
	})
}

// relayout переставляє частини кнопки. Анімація викликає його замість Refresh,
// щоб не розбирати SVG на кожному кадрі.
func (b *IconButton) relayout() {
	size := b.Size()
	center := fyne.NewPos(size.Width/2, size.Height/2)
	diameter := b.diameter * b.scale
	place(b.background, center, fyne.NewSquareSize(diameter))
	b.background.CornerRadius = diameter / 2
	place(b.image, center, fyne.NewSquareSize(diameter*iconShare))

	b.halo.Hidden = b.glow >= 1
	if b.halo.Hidden {
		return
	}
	// Світіння розходиться від центра й згасає
	spread := b.diameter * (0.4 + 0.6*b.glow)
	place(b.halo, center, fyne.NewSquareSize(spread))
	b.halo.CornerRadius = spread / 2
	c := color.NRGBAModel.Convert(colorOf(b, uitheme.ColorNameGlow)).(color.NRGBA)
	c.A = uint8(float32(c.A) * (1 - b.glow))
	b.halo.Shadow = canvas.Shadow{Color: c, BlurRadius: b.diameter * 0.4, Variant: canvas.BoxShadow}
	b.halo.Refresh()
}

// applyState приводить кольори у відповідність до стану й теми.
func (b *IconButton) applyState() {
	icon, fill := theme.ColorNameForeground, color.Color(color.Transparent)
	switch {
	case b.Disabled():
		icon = theme.ColorNameDisabled
	case b.filled:
		icon, fill = theme.ColorNameBackground, colorOf(b, theme.ColorNameForeground)
	case b.pressed:
		fill = colorOf(b, theme.ColorNamePressed)
	case b.hovered:
		fill = colorOf(b, theme.ColorNameHover)
	}
	if b.active && !b.Disabled() {
		icon = theme.ColorNamePrimary
	}
	b.background.FillColor = fill
	b.background.StrokeWidth = 0
	if b.focused {
		b.background.StrokeWidth = 2
		b.background.StrokeColor = colorOf(b, theme.ColorNamePrimary)
	}
	b.image.Resource = theme.NewColoredResource(b.icon, icon)
}

func (b *IconButton) CreateRenderer() fyne.WidgetRenderer {
	b.applyState()
	return &iconButtonRenderer{b}
}

type iconButtonRenderer struct{ button *IconButton }

func (r *iconButtonRenderer) Layout(fyne.Size) { r.button.relayout() }

func (r *iconButtonRenderer) Refresh() {
	r.button.applyState()
	r.button.relayout()
	r.button.background.Refresh()
	r.button.image.Refresh()
}

func (r *iconButtonRenderer) MinSize() fyne.Size {
	return fyne.NewSquareSize(r.button.diameter)
}

func (r *iconButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.button.halo, r.button.background, r.button.image}
}

func (r *iconButtonRenderer) Destroy() {}
