package widgets

import (
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const ellipsis = "…"

// Text — рядок без відступів, на відміну від widget.Label.
type Text struct {
	widget.BaseWidget
	text     string
	size     float32
	color    fyne.ThemeColorName
	bold     bool
	truncate bool
}

// NewText створює рядок, який завжди займає повну ширину тексту.
func NewText(text string, size float32, color fyne.ThemeColorName) *Text {
	t := &Text{text: text, size: size, color: color}
	t.ExtendBaseWidget(t)
	return t
}

// NewTitle створює рядок основного кольору, що скорочується трикрапкою.
func NewTitle(size float32, bold bool) *Text {
	t := NewText("", size, theme.ColorNameForeground)
	t.bold, t.truncate = bold, true
	return t
}

// NewSubtitle створює другорядний рядок, що скорочується трикрапкою.
func NewSubtitle(size float32) *Text {
	t := NewText("", size, theme.ColorNamePlaceHolder)
	t.truncate = true
	return t
}

// Text повертає повний, нескорочений текст.
func (t *Text) Text() string { return t.text }

// SetText змінює текст.
func (t *Text) SetText(text string) {
	if t.text != text {
		t.text = text
		t.Refresh()
	}
}

// SetBold змінює насиченість.
func (t *Text) SetBold(bold bool) {
	if t.bold != bold {
		t.bold = bold
		t.Refresh()
	}
}

func (t *Text) style() fyne.TextStyle { return fyne.TextStyle{Bold: t.bold} }

// fit скорочує текст до ширини.
func (t *Text) fit(width float32) string {
	wide := func(s string) bool { return fyne.MeasureText(s, t.size, t.style()).Width > width }
	if !t.truncate || !wide(t.text) {
		return t.text
	}
	runes := []rune(t.text)
	cut := sort.Search(len(runes), func(n int) bool { return wide(string(runes[:n+1]) + ellipsis) })
	return string(runes[:cut]) + ellipsis
}

func (t *Text) CreateRenderer() fyne.WidgetRenderer {
	r := &textRenderer{text: t, line: canvas.NewText("", nil)}
	r.apply()
	return r
}

type textRenderer struct {
	text *Text
	line *canvas.Text
}

func (r *textRenderer) apply() {
	r.line.Text = r.text.fit(r.text.Size().Width)
	r.line.TextSize = r.text.size
	r.line.TextStyle = r.text.style()
	r.line.Color = colorOf(r.text, r.text.color)
}

func (r *textRenderer) Layout(size fyne.Size) {
	r.line.Resize(size)
	if fitted := r.text.fit(size.Width); fitted != r.line.Text {
		r.line.Text = fitted
		r.line.Refresh()
	}
}

func (r *textRenderer) Refresh() {
	r.apply()
	r.line.Refresh()
}

func (r *textRenderer) MinSize() fyne.Size {
	size := fyne.MeasureText(r.text.text, r.text.size, r.text.style())
	if r.text.truncate {
		size.Width = min(size.Width, fyne.MeasureText(ellipsis, r.text.size, r.text.style()).Width)
	}
	return size
}

func (r *textRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.line} }
func (r *textRenderer) Destroy()                     {}
