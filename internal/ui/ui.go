// Package ui — вікно плеєра: плейлист і три скляні острівці над ним.
package ui

import (
	"errors"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/ncruces/zenity"

	"music-player/internal/model"
	"music-player/internal/player"
	uitheme "music-player/internal/ui/theme"
	"music-player/internal/ui/widgets"
)

const (
	panelRadius   = 22
	panelPadding  = 8
	coverSize     = 42
	initialVolume = 0.7
)

// UI пов'язує елементи вікна з контролером і рушієм.
type UI struct {
	app    fyne.App
	window fyne.Window
	engine player.Engine
	player *player.Controller

	title    *widgets.Text
	artist   *widgets.Text
	time     *widgets.Text
	progress *widgets.PillSlider
	volume   *widgets.PillSlider

	prev, play, next, stop  *widgets.IconButton
	open, showList, palette *widgets.IconButton

	list      *playlist
	listPanel fyne.CanvasObject
	emptyHint fyne.CanvasObject
}

// New збирає вміст вікна.
func New(a fyne.App, window fyne.Window, engine player.Engine) *UI {
	u := &UI{app: a, window: window, engine: engine, player: player.New(engine)}
	u.player.OnTrackChanged = u.trackChanged
	u.player.OnError = func(track model.Track, err error) {
		dialog.ShowError(fmt.Errorf("не вдалося відтворити «%s»: %w", track.Title, err), u.window)
	}

	u.listPanel = u.newListPanel()
	dock := container.New(dockLayout{},
		newIsland(u.newTransport()), newIsland(u.newNowPlaying()), newIsland(u.newTools()))

	window.SetPadded(false)
	window.SetContent(container.NewStack(newBackdrop(), u.listPanel, dock))
	window.Resize(fyne.NewSize(900, 560))
	return u
}

// newListPanel — плейлист на склі без розмиття: під ним лише нерухомий фон.
func (u *UI) newListPanel() fyne.CanvasObject {
	// Від низу списку до верху острівців, плюс проміжок над ними
	covered := float32(dockMargin + islandHeight - windowMargin - panelPadding + islandGap)
	u.list = newPlaylist(u.player, covered, func(id int) {
		u.player.PlayTrack(id)
		u.Refresh()
	})
	u.emptyHint = container.New(layout.NewCustomPaddedLayout(0, covered, 0, 0), container.NewCenter(
		widgets.NewText("Додайте музику кнопкою з текою", 14, theme.ColorNamePlaceHolder)))

	padding := layout.NewCustomPaddedLayout(panelPadding, panelPadding, panelPadding, panelPadding)
	panel := widgets.NewGlassPanel(
		container.New(padding, container.NewStack(u.list, u.emptyHint)), panelRadius, 0)
	return container.New(
		layout.NewCustomPaddedLayout(windowMargin, windowMargin, windowMargin, windowMargin), panel)
}

// newTransport — лівий острівець: керування відтворенням.
func (u *UI) newTransport() fyne.CanvasObject {
	button := func(create func(fyne.Resource, func()) *widgets.IconButton, icon fyne.Resource, action func()) *widgets.IconButton {
		return create(icon, func() {
			action()
			u.Refresh()
		})
	}
	u.prev = button(widgets.NewIconButton, theme.MediaSkipPreviousIcon(), u.player.Previous)
	u.play = button(widgets.NewFilledIconButton, theme.MediaPlayIcon(), u.player.TogglePlayPause)
	u.next = button(widgets.NewIconButton, theme.MediaSkipNextIcon(), u.player.Next)
	u.stop = button(widgets.NewIconButton, theme.MediaStopIcon(), u.player.Stop)
	return row(u.prev, u.play, u.next, u.stop)
}

// newNowPlaying — середній острівець: поточний трек і перемотка.
func (u *UI) newNowPlaying() fyne.CanvasObject {
	u.title = widgets.NewTitle(14, true)
	u.title.SetText("Нічого не грає")
	u.artist = widgets.NewSubtitle(12)
	u.artist.SetText("MP3, WAV, M4A, AAC")
	u.time = widgets.NewText("0:00 / 0:00", 12, theme.ColorNamePlaceHolder)

	u.progress = widgets.NewPillSlider()
	u.progress.OnChangeEnded = func(value float64) {
		u.engine.Seek(value)
		u.Refresh()
	}

	heading := container.NewBorder(nil, nil, nil, container.NewCenter(u.time),
		container.New(layout.NewCustomPaddedVBoxLayout(0), u.title, u.artist))
	return container.NewBorder(nil, nil,
		container.New(layout.NewCustomPaddedLayout(0, 0, 0, 8), container.NewCenter(widgets.NewTile(coverSize))), nil,
		container.New(layout.NewCustomPaddedVBoxLayout(1), heading, u.progress))
}

// newTools — правий острівець: гучність, файли, плейлист і тема.
func (u *UI) newTools() fyne.CanvasObject {
	u.volume = widgets.NewThickPillSlider(theme.VolumeUpIcon(), theme.VolumeMuteIcon())
	u.volume.SetValue(initialVolume)
	u.volume.OnChanged = u.engine.SetVolume
	u.engine.SetVolume(initialVolume)

	u.open = widgets.NewIconButton(theme.FolderOpenIcon(), u.openFiles)
	u.showList = widgets.NewIconButton(theme.ListIcon(), u.toggleList)
	u.showList.SetActive(true)
	u.palette = widgets.NewIconButton(theme.ColorPaletteIcon(), u.showThemeMenu)
	return row(u.volume, u.open, u.showList, u.palette)
}

// row ставить елементи в ряд, центруючи кожен по висоті.
func row(objects ...fyne.CanvasObject) fyne.CanvasObject {
	box := container.New(layout.NewCustomPaddedHBoxLayout(4))
	for _, o := range objects {
		box.Add(container.NewCenter(o))
	}
	return box
}

func (u *UI) trackChanged() {
	current := u.player.Current()
	track := u.player.Track(current)
	u.title.SetText(track.Title)
	u.artist.SetText(track.Artist)
	u.emptyHint.Hide()
	u.list.sync()
	u.list.show(current)
	u.Refresh()
}

// TrackEnded переходить до наступного треку, коли поточний дограв.
func (u *UI) TrackEnded() {
	u.player.Next()
	u.Refresh()
}

// Refresh приводить кнопку, повзунок і час у відповідність до стану рушія.
func (u *UI) Refresh() {
	icon := theme.MediaPlayIcon()
	if u.engine.Playing() {
		icon = theme.MediaPauseIcon()
	}
	u.play.SetIcon(icon)

	position, total := u.engine.Progress()
	u.time.SetText(formatTime(position) + " / " + formatTime(total))
	fraction := 0.0
	if total > 0 {
		fraction = float64(position) / float64(total)
	}
	u.progress.SetValue(fraction)
}

// toggleList ховає або показує плейлист.
func (u *UI) toggleList() {
	show := !u.listPanel.Visible()
	if show {
		u.listPanel.Show()
	} else {
		u.listPanel.Hide()
	}
	u.showList.SetActive(show)
}

// showThemeMenu показує вибір теми над кнопкою.
func (u *UI) showThemeMenu() {
	current := uitheme.LoadMode(u.app.Preferences())
	item := func(label string, mode uitheme.Mode) *fyne.MenuItem {
		i := fyne.NewMenuItem(label, func() { uitheme.SetMode(u.app, mode) })
		i.Checked = mode == current
		return i
	}
	menu := widget.NewPopUpMenu(fyne.NewMenu("",
		item("Як у системі", uitheme.ModeSystem),
		item("Темна", uitheme.ModeDark),
		item("Світла", uitheme.ModeLight),
	), u.window.Canvas())
	// Меню стоїть над острівцем, правий край — урівень із кнопкою
	size, button := menu.MinSize(), u.palette.Size()
	gap := (islandHeight-button.Height)/2 + panelPadding
	menu.ShowAtRelativePosition(fyne.NewPos(button.Width-size.Width, -size.Height-gap), u.palette)
}

// openFiles показує системний діалог вибору кількох файлів.
func (u *UI) openFiles() {
	u.open.Disable()
	go func() {
		paths, err := zenity.SelectFileMultiple(
			zenity.Title("Обрати музичні файли"),
			zenity.FileFilters{{
				Name:     "Audio",
				Patterns: []string{"*.mp3", "*.wav", "*.m4a", "*.aac"},
				CaseFold: true,
			}},
		)
		fyne.Do(func() {
			u.open.Enable()
			if err != nil {
				if !errors.Is(err, zenity.ErrCanceled) {
					dialog.ShowError(err, u.window)
				}
				return
			}
			u.addFiles(paths)
		})
	}()
}

func (u *UI) addFiles(paths []string) {
	tracks := make([]model.Track, len(paths))
	for i, p := range paths {
		tracks[i] = model.NewTrack(p)
	}
	u.player.Add(tracks...)
	u.list.sync()
	u.Refresh()
}

func formatTime(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
