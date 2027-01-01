package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"music-player/internal/player"
	"music-player/internal/ui/widgets"
)

// playlist — список треків, що прокручується під острівцями. Після останнього
// треку йде порожній рядок, тож його можна вивести з-під них.
type playlist struct {
	widget.List
	player  *player.Controller
	covered float32 // скільки місця внизу списку закривають острівці
	row     float32 // висота рядка з треком
	focus   int     // рядок, виділений клавіатурою
	spacer  int     // номер порожнього рядка, 0 — ще немає
}

func newPlaylist(p *player.Controller, covered float32, play func(id int)) *playlist {
	l := &playlist{player: p, covered: covered}
	l.HideSeparators = true
	l.Length = func() int {
		if p.Len() == 0 {
			return 0
		}
		return p.Len() + 1
	}
	l.CreateItem = func() fyne.CanvasObject { return widgets.NewTrackRow() }
	l.row = l.CreateItem().MinSize().Height
	l.UpdateItem = func(id widget.ListItemID, object fyne.CanvasObject) {
		row := object.(*widgets.TrackRow)
		if id >= p.Len() {
			row.SetBlank()
			return
		}
		row.OnTapped = func() { l.show(id) }
		row.OnDoubleTapped = func() { play(id) }
		track := p.Track(id)
		row.SetTrack(track.Title, track.Artist, id == p.Current())
	}
	l.OnHighlighted = func(id widget.ListItemID) { l.focus = id }
	l.ExtendBaseWidget(l)
	return l
}

// sync показує зміни плейлиста й поточного треку.
func (l *playlist) sync() {
	if count := l.player.Len(); count != l.spacer {
		if l.spacer > 0 {
			l.SetItemHeight(l.spacer, l.row) // тепер тут справжній трек
		}
		l.spacer = count
		l.SetItemHeight(count, l.covered)
	}
	l.Refresh()
}

// show виділяє трек і прокручує список так, щоб його не закривали острівці.
func (l *playlist) show(id int) {
	l.Select(id)
	l.reveal(id)
}

func (l *playlist) reveal(id int) {
	visible := l.Size().Height - l.covered
	if visible <= 0 {
		return
	}
	top := float32(id) * (l.row + l.Theme().Size(theme.SizeNamePadding))
	offset := l.GetScrollOffset()
	if bottom := top + l.row; bottom > offset+visible {
		offset = bottom - visible
	}
	l.ScrollToOffset(min(offset, top))
}

// TypedKey не дає клавіатурі зайти на порожній рядок або під острівці.
func (l *playlist) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyDown && l.focus >= l.player.Len()-1 {
		return
	}
	l.List.TypedKey(e)
	l.reveal(l.focus)
}
