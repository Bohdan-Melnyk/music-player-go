package main

import (
	"errors"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/ncruces/zenity"

	"music-player/internal/model"
	"music-player/internal/player"
	uitheme "music-player/internal/ui/theme"
)

// trackRow — рядок плейлиста: клік виділяє, подвійний клік відтворює.
type trackRow struct {
	widget.Label
	onTap, onDoubleTap func()
}

func newTrackRow() *trackRow {
	row := &trackRow{}
	row.Truncation = fyne.TextTruncateEllipsis
	row.ExtendBaseWidget(row)
	return row
}

func (r *trackRow) Tapped(*fyne.PointEvent)       { r.onTap() }
func (r *trackRow) DoubleTapped(*fyne.PointEvent) { r.onDoubleTap() }

type ui struct {
	app    fyne.App
	window fyne.Window
	engine player.Engine
	player *player.Controller

	title    *widget.Label
	time     *widget.Label
	list     *widget.List
	progress *widget.Slider
	volume   *widget.Slider

	open, prev, play, next, stop, theme *widget.Button

	seeking  bool // користувач тягне повзунок
	updating bool // повзунок рухає програма
}

func newUI(a fyne.App, window fyne.Window, engine player.Engine) *ui {
	u := &ui{app: a, window: window, engine: engine, player: player.New(engine)}

	u.title = widget.NewLabel("Оберіть файл для відтворення")
	u.title.Truncation = fyne.TextTruncateEllipsis
	u.time = widget.NewLabel("0:00 / 0:00")

	u.list = widget.NewList(
		u.player.Len,
		func() fyne.CanvasObject { return newTrackRow() },
		func(id widget.ListItemID, object fyne.CanvasObject) {
			row := object.(*trackRow)
			row.onTap = func() { u.list.Select(id) }
			row.onDoubleTap = func() {
				u.list.Select(id)
				u.player.PlayTrack(id)
				u.refresh()
			}
			text := u.player.Track(id).String()
			current := id == u.player.Current()
			if current {
				text = "▶  " + text
			}
			row.TextStyle = fyne.TextStyle{Bold: current}
			row.SetText(text)
		},
	)

	u.progress = widget.NewSlider(0, 1)
	u.progress.Step = 0.001
	// Fyne викликає ці обробники і після SetValue, тому відрізняємо дії користувача
	u.progress.OnChanged = func(float64) {
		if !u.updating {
			u.seeking = true
		}
	}
	u.progress.OnChangeEnded = func(value float64) {
		if u.updating {
			return
		}
		u.engine.Seek(value)
		u.seeking = false
		u.refresh()
	}

	u.volume = widget.NewSlider(0, 1)
	u.volume.Step = 0.01
	u.volume.SetValue(0.7)
	u.volume.OnChanged = u.engine.SetVolume

	button := func(icon fyne.Resource, action func()) *widget.Button {
		return widget.NewButtonWithIcon("", icon, func() {
			action()
			u.refresh()
		})
	}
	u.open = button(theme.FolderOpenIcon(), u.openFiles)
	u.prev = button(theme.MediaSkipPreviousIcon(), u.player.Previous)
	u.play = button(theme.MediaPlayIcon(), u.player.TogglePlayPause)
	u.next = button(theme.MediaSkipNextIcon(), u.player.Next)
	u.stop = button(theme.MediaStopIcon(), u.player.Stop)
	u.theme = widget.NewButtonWithIcon("", theme.ColorPaletteIcon(), u.showThemeMenu)

	u.player.OnTrackChanged = func() {
		current := u.player.Current()
		u.title.SetText(u.player.Track(current).String())
		u.list.Select(current)
		u.list.Refresh()
		u.seeking = false
		u.refresh()
	}
	u.player.OnError = func(track model.Track, err error) {
		dialog.ShowError(fmt.Errorf("не вдалося відтворити «%s»: %w", track.Title, err), u.window)
	}

	buttons := container.NewHBox(u.open, u.prev, u.play, u.next, u.stop)
	right := container.NewHBox(
		u.time,
		widget.NewIcon(theme.VolumeUpIcon()),
		container.NewGridWrap(fyne.NewSize(90, u.volume.MinSize().Height), u.volume),
		u.theme,
	)
	controls := container.NewBorder(nil, nil, buttons, right, u.progress)
	window.SetContent(container.NewPadded(container.NewBorder(u.title, controls, nil, nil, u.list)))
	window.Resize(fyne.NewSize(660, 400))

	return u
}

// refresh приводить кнопку, повзунок і час у відповідність до стану рушія.
func (u *ui) refresh() {
	icon := theme.MediaPlayIcon()
	if u.engine.Playing() {
		icon = theme.MediaPauseIcon()
	}
	if u.play.Icon != icon {
		u.play.SetIcon(icon)
	}

	position, total := u.engine.Progress()
	if text := formatTime(position) + " / " + formatTime(total); u.time.Text != text {
		u.time.SetText(text)
	}
	if u.seeking {
		return
	}
	fraction := 0.0
	if total > 0 {
		fraction = float64(position) / float64(total)
	}
	u.updating = true
	u.progress.SetValue(fraction)
	u.updating = false
}

// showThemeMenu показує вибір теми над кнопкою.
func (u *ui) showThemeMenu() {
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
	menu.ShowAtRelativePosition(fyne.NewPos(0, -menu.MinSize().Height), u.theme)
}

// openFiles показує системний діалог вибору кількох файлів.
func (u *ui) openFiles() {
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

func (u *ui) addFiles(paths []string) {
	tracks := make([]model.Track, len(paths))
	for i, p := range paths {
		tracks[i] = model.NewTrack(p)
	}
	u.player.Add(tracks...)
	u.list.Refresh()
	u.refresh()
}

func formatTime(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
