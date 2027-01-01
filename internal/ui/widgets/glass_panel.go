package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uitheme "music-player/internal/ui/theme"
)

// GlassPanel кладе вміст на скло: тінь, розмиття, тонування з обводкою.
type GlassPanel struct {
	widget.BaseWidget
	content      fyne.CanvasObject
	cornerRadius float32
	blurRadius   float32
}

var (
	_ fyne.Tappable     = (*GlassPanel)(nil)
	_ desktop.Hoverable = (*GlassPanel)(nil)
)

// NewGlassPanel створює панель. Розмиття (blurRadius > 0) потрібне лише там,
// де під склом прокручується вміст.
func NewGlassPanel(content fyne.CanvasObject, cornerRadius, blurRadius float32) *GlassPanel {
	p := &GlassPanel{content: content, cornerRadius: cornerRadius, blurRadius: blurRadius}
	p.ExtendBaseWidget(p)
	return p
}

// Панель перехоплює кліки й наведення, щоб вони не діставались вмісту під нею.

func (p *GlassPanel) Tapped(*fyne.PointEvent)        {}
func (p *GlassPanel) MouseIn(*desktop.MouseEvent)    {}
func (p *GlassPanel) MouseMoved(*desktop.MouseEvent) {}
func (p *GlassPanel) MouseOut()                      {}

func (p *GlassPanel) CreateRenderer() fyne.WidgetRenderer {
	r := &glassRenderer{
		panel:  p,
		shadow: canvas.NewRectangle(color.Transparent),
		tint:   canvas.NewRectangle(color.Transparent),
	}
	r.shadow.CornerRadius = p.cornerRadius
	r.tint.CornerRadius = p.cornerRadius
	r.tint.StrokeWidth = uitheme.GlassBorderWidth

	r.objects = []fyne.CanvasObject{r.shadow}
	if p.blurRadius > 0 {
		blur := canvas.NewBlur(p.blurRadius)
		blur.CornerRadius = p.cornerRadius
		r.objects = append(r.objects, blur)
	}
	r.objects = append(r.objects, r.tint, p.content)
	r.applyTheme()
	return r
}

type glassRenderer struct {
	panel        *GlassPanel
	shadow, tint *canvas.Rectangle
	objects      []fyne.CanvasObject
}

func (r *glassRenderer) applyTheme() {
	r.shadow.Shadow = uitheme.GlassShadow(r.panel.Theme(), fyne.CurrentApp().Settings().ThemeVariant())
	r.tint.FillColor = colorOf(r.panel, uitheme.ColorNameGlassTint)
	r.tint.StrokeColor = colorOf(r.panel, uitheme.ColorNameGlassBorder)
}

func (r *glassRenderer) Layout(size fyne.Size) {
	for _, o := range r.objects {
		o.Resize(size)
	}
}

func (r *glassRenderer) Refresh() {
	r.applyTheme()
	r.shadow.Refresh()
	r.tint.Refresh()
}

func (r *glassRenderer) MinSize() fyne.Size           { return r.panel.content.MinSize() }
func (r *glassRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *glassRenderer) Destroy()                     {}
