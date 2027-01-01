package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Tile — квадратна плитка з іконкою: місце обкладинки, поки її немає.
type Tile struct {
	widget.BaseWidget
	size   float32
	icon   fyne.Resource
	accent bool

	background *canvas.Rectangle
	image      *canvas.Image
}

// NewTile створює плитку з нотою.
func NewTile(size float32) *Tile {
	t := &Tile{
		size: size, icon: theme.MediaMusicIcon(),
		background: canvas.NewRectangle(color.Transparent),
		image:      canvas.NewImageFromResource(nil),
	}
	t.background.CornerRadius = size / 4
	t.image.FillMode = canvas.ImageFillContain
	t.ExtendBaseWidget(t)
	return t
}

// Set змінює іконку; accent виділяє плитку кольором акценту.
func (t *Tile) Set(icon fyne.Resource, accent bool) {
	if t.icon != icon || t.accent != accent {
		t.icon, t.accent = icon, accent
		t.Refresh()
	}
}

func (t *Tile) applyState() {
	icon, fill := theme.ColorNamePlaceHolder, theme.ColorNameButton
	if t.accent {
		icon, fill = theme.ColorNameForegroundOnPrimary, theme.ColorNamePrimary
	}
	t.background.FillColor = colorOf(t, fill)
	t.image.Resource = theme.NewColoredResource(t.icon, icon)
}

func (t *Tile) CreateRenderer() fyne.WidgetRenderer {
	t.applyState()
	return &tileRenderer{t}
}

type tileRenderer struct{ tile *Tile }

func (r *tileRenderer) Layout(size fyne.Size) {
	center := fyne.NewPos(size.Width/2, size.Height/2)
	place(r.tile.background, center, fyne.NewSquareSize(r.tile.size))
	place(r.tile.image, center, fyne.NewSquareSize(r.tile.size*0.55))
}

func (r *tileRenderer) Refresh() {
	r.tile.applyState()
	r.tile.background.Refresh()
	r.tile.image.Refresh()
}

func (r *tileRenderer) MinSize() fyne.Size { return fyne.NewSquareSize(r.tile.size) }

func (r *tileRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.tile.background, r.tile.image}
}

func (r *tileRenderer) Destroy() {}
