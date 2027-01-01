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
	rowHeight  = 48
	rowPadding = 8
	rowGap     = 12
	tileSize   = 34
)

// TrackRow — рядок плейлиста: клік виділяє, подвійний клік відтворює.
type TrackRow struct {
	widget.BaseWidget
	OnTapped, OnDoubleTapped func()

	tile          *Tile
	title, artist *Text
	background    *canvas.Rectangle
	blank         bool
	hovered       bool
}

var (
	_ fyne.Tappable       = (*TrackRow)(nil)
	_ fyne.DoubleTappable = (*TrackRow)(nil)
	_ desktop.Hoverable   = (*TrackRow)(nil)
)

// NewTrackRow створює порожній рядок; вміст задає SetTrack.
func NewTrackRow() *TrackRow {
	r := &TrackRow{
		title:      NewTitle(14, false),
		artist:     NewSubtitle(12),
		background: canvas.NewRectangle(color.Transparent),
		tile:       NewTile(tileSize),
	}
	r.ExtendBaseWidget(r)
	return r
}

// SetTrack показує трек; current позначає той, що зараз обрано плеєром.
func (r *TrackRow) SetTrack(title, artist string, current bool) {
	r.blank = false
	icon := theme.MediaMusicIcon()
	if current {
		icon = theme.MediaPlayIcon()
	}
	r.tile.Set(icon, current)
	r.title.SetText(title)
	r.title.SetBold(current)
	r.artist.SetText(artist)
	r.Refresh()
}

// SetBlank робить рядок порожнім місцем, яке не реагує на мишу.
func (r *TrackRow) SetBlank() {
	r.blank, r.hovered = true, false
	r.OnTapped, r.OnDoubleTapped = nil, nil
	r.Refresh()
}

func (r *TrackRow) Tapped(*fyne.PointEvent) {
	if r.OnTapped != nil {
		r.OnTapped()
	}
}

func (r *TrackRow) DoubleTapped(*fyne.PointEvent) {
	if r.OnDoubleTapped != nil {
		r.OnDoubleTapped()
	}
}

func (r *TrackRow) MouseIn(*desktop.MouseEvent)    { r.hovered = !r.blank; r.Refresh() }
func (r *TrackRow) MouseMoved(*desktop.MouseEvent) {}
func (r *TrackRow) MouseOut()                      { r.hovered = false; r.Refresh() }

func (r *TrackRow) applyState() {
	r.background.FillColor = color.Transparent
	if r.hovered {
		r.background.FillColor = colorOf(r, theme.ColorNameHover)
	}
	r.background.CornerRadius = r.Theme().Size(theme.SizeNameSelectionRadius)

	for _, o := range []fyne.CanvasObject{r.tile, r.title, r.artist} {
		if r.blank {
			o.Hide()
		} else {
			o.Show()
		}
	}
}

func (r *TrackRow) CreateRenderer() fyne.WidgetRenderer {
	r.applyState()
	return &trackRowRenderer{r}
}

type trackRowRenderer struct{ row *TrackRow }

func (r *trackRowRenderer) Layout(size fyne.Size) {
	row := r.row
	row.background.Resize(size)

	place(row.tile, fyne.NewPos(rowPadding+tileSize/2, size.Height/2), fyne.NewSquareSize(tileSize))

	x := float32(rowPadding + tileSize + rowGap)
	width := max(size.Width-x-rowGap, 0)
	title, artist := row.title.MinSize().Height, row.artist.MinSize().Height
	y := (size.Height - title - artist) / 2
	row.title.Move(fyne.NewPos(x, y))
	row.title.Resize(fyne.NewSize(width, title))
	row.artist.Move(fyne.NewPos(x, y+title))
	row.artist.Resize(fyne.NewSize(width, artist))
}

func (r *trackRowRenderer) Refresh() {
	r.row.applyState()
	r.Layout(r.row.Size())
	r.row.background.Refresh()
}

func (r *trackRowRenderer) MinSize() fyne.Size { return fyne.NewSize(200, rowHeight) }

func (r *trackRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.row.background, r.row.tile, r.row.title, r.row.artist}
}

func (r *trackRowRenderer) Destroy() {}
