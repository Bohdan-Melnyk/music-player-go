package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	thinTrack = 4
	thinKnob  = 12
	thinHover = 14 // ручка під курсором
	thinMin   = 80

	thickTrack = 28
	thickIcon  = 16
	thickMin   = 110

	keyStep = 0.05
)

// PillSlider — повзунок від 0 до 1: тонка доріжка з ручкою або товста
// «пігулка» з іконкою всередині.
//
// OnChanged та OnChangeEnded повідомляють лише про дії користувача, а SetValue
// не збиває повзунок, поки його тягнуть.
type PillSlider struct {
	widget.BaseWidget
	OnChanged     func(float64)
	OnChangeEnded func(float64)

	value             float64
	icon, zeroIcon    fyne.Resource // nil у тонкого повзунка
	dragging, hovered bool
	focused           bool
}

var (
	_ fyne.Tappable     = (*PillSlider)(nil)
	_ fyne.Draggable    = (*PillSlider)(nil)
	_ fyne.Focusable    = (*PillSlider)(nil)
	_ desktop.Hoverable = (*PillSlider)(nil)
)

// NewPillSlider створює тонкий повзунок.
func NewPillSlider() *PillSlider {
	s := &PillSlider{}
	s.ExtendBaseWidget(s)
	return s
}

// NewThickPillSlider створює товстий повзунок; zeroIcon видно при нульовому
// значенні.
func NewThickPillSlider(icon, zeroIcon fyne.Resource) *PillSlider {
	s := &PillSlider{icon: icon, zeroIcon: zeroIcon}
	s.ExtendBaseWidget(s)
	return s
}

// Value повертає поточне значення.
func (s *PillSlider) Value() float64 { return s.value }

// SetValue змінює значення з програми.
func (s *PillSlider) SetValue(value float64) {
	if !s.dragging {
		s.update(value)
	}
}

// update повертає true, якщо значення змінилось.
func (s *PillSlider) update(value float64) bool {
	value = min(max(value, 0), 1)
	if value == s.value {
		return false
	}
	s.value = value
	s.Refresh()
	return true
}

func (s *PillSlider) changeTo(value float64) {
	if s.update(value) && s.OnChanged != nil {
		s.OnChanged(s.value)
	}
}

func (s *PillSlider) changeEnded() {
	if s.OnChangeEnded != nil {
		s.OnChangeEnded(s.value)
	}
}

func (s *PillSlider) thick() bool { return s.icon != nil }

// inset — відстань від краю до центра ручки у крайньому положенні.
func (s *PillSlider) inset() float32 {
	if s.thick() {
		return thickTrack / 2
	}
	return thinHover / 2
}

func (s *PillSlider) valueAt(x float32) float64 {
	travel := s.Size().Width - 2*s.inset()
	if travel <= 0 {
		return s.value
	}
	return float64((x - s.inset()) / travel)
}

func (s *PillSlider) Tapped(e *fyne.PointEvent) {
	s.changeTo(s.valueAt(e.Position.X))
	s.changeEnded()
}

func (s *PillSlider) Dragged(e *fyne.DragEvent) {
	s.dragging = true
	s.changeTo(s.valueAt(e.Position.X))
}

func (s *PillSlider) DragEnd() {
	s.dragging = false
	s.Refresh() // курсор міг піти з повзунка під час перетягування
	s.changeEnded()
}

func (s *PillSlider) MouseIn(*desktop.MouseEvent)    { s.hovered = true; s.Refresh() }
func (s *PillSlider) MouseMoved(*desktop.MouseEvent) {}
func (s *PillSlider) MouseOut()                      { s.hovered = false; s.Refresh() }

func (s *PillSlider) FocusGained() { s.focused = true; s.Refresh() }
func (s *PillSlider) FocusLost()   { s.focused = false; s.Refresh() }

func (s *PillSlider) TypedRune(rune) {}
func (s *PillSlider) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyLeft:
		s.changeTo(s.value - keyStep)
	case fyne.KeyRight:
		s.changeTo(s.value + keyStep)
	default:
		return
	}
	s.changeEnded()
}

func (s *PillSlider) CreateRenderer() fyne.WidgetRenderer {
	r := &pillRenderer{
		slider: s,
		track:  canvas.NewRectangle(color.Transparent),
		fill:   canvas.NewRectangle(color.Transparent),
		knob:   canvas.NewRectangle(color.Transparent),
	}
	r.objects = []fyne.CanvasObject{r.track, r.fill, r.knob}
	if s.thick() {
		r.image = canvas.NewImageFromResource(s.icon)
		r.image.FillMode = canvas.ImageFillContain
		r.objects = []fyne.CanvasObject{r.track, r.fill, r.image}
	}
	r.apply()
	return r
}

type pillRenderer struct {
	slider            *PillSlider
	track, fill, knob *canvas.Rectangle
	image             *canvas.Image // лише в товстого
	objects           []fyne.CanvasObject
}

// apply приводить кольори та іконку у відповідність до стану й теми.
func (r *pillRenderer) apply() {
	s := r.slider
	accent := colorOf(s, theme.ColorNamePrimary)
	r.track.FillColor = colorOf(s, theme.ColorNameInputBackground)
	r.fill.FillColor = accent
	r.knob.FillColor = accent
	focusRing := r.knob
	if s.thick() {
		focusRing = r.track
	}
	focusRing.StrokeWidth = 0
	if s.focused {
		focusRing.StrokeWidth = 2
		focusRing.StrokeColor = colorOf(s, theme.ColorNameForeground)
	}
	r.fill.Hidden = s.value == 0

	if r.image != nil {
		icon, name := s.icon, theme.ColorNameForegroundOnPrimary
		if s.value == 0 {
			icon, name = s.zeroIcon, theme.ColorNameForeground
		}
		r.image.Resource = theme.NewColoredResource(icon, name)
	}
}

func (r *pillRenderer) Layout(size fyne.Size) {
	s := r.slider
	middle := size.Height / 2
	height, inset := float32(thinTrack), s.inset()
	if s.thick() {
		height = thickTrack
	}
	head := inset + float32(s.value)*(size.Width-2*inset)

	// Доріжка тонкого повзунка коротша, щоб ручка на краю не виходила за неї
	start, end := inset-height/2, size.Width-inset+height/2
	r.track.Move(fyne.NewPos(start, middle-height/2))
	r.track.Resize(fyne.NewSize(end-start, height))
	r.track.CornerRadius = height / 2
	r.fill.Move(r.track.Position())
	r.fill.Resize(fyne.NewSize(head+height/2-start, height))
	r.fill.CornerRadius = height / 2

	if s.thick() {
		place(r.image, fyne.NewPos(inset, middle), fyne.NewSquareSize(thickIcon))
		return
	}
	knob := float32(thinKnob)
	if s.hovered || s.dragging {
		knob = thinHover
	}
	place(r.knob, fyne.NewPos(head, middle), fyne.NewSquareSize(knob))
	r.knob.CornerRadius = knob / 2
}

func (r *pillRenderer) Refresh() {
	r.apply()
	r.Layout(r.slider.Size())
	for _, o := range r.objects {
		o.Refresh()
	}
}

func (r *pillRenderer) MinSize() fyne.Size {
	if r.slider.thick() {
		return fyne.NewSize(thickMin, thickTrack)
	}
	return fyne.NewSize(thinMin, thinHover)
}

func (r *pillRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *pillRenderer) Destroy()                     {}
