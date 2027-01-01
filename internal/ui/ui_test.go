package ui

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	uitheme "music-player/internal/ui/theme"
)

type fakeEngine struct {
	playing  bool
	position time.Duration
	volume   float64
	err      error
}

func (f *fakeEngine) Load(string) error   { f.playing, f.position = false, 0; return f.err }
func (f *fakeEngine) Play()               { f.playing = true }
func (f *fakeEngine) Pause()              { f.playing = false }
func (f *fakeEngine) Stop()               { f.playing, f.position = false, 0 }
func (f *fakeEngine) Seek(k float64)      { f.position = time.Duration(k * float64(time.Minute)) }
func (f *fakeEngine) Playing() bool       { return f.playing }
func (f *fakeEngine) SetVolume(v float64) { f.volume = v }
func (f *fakeEngine) Progress() (time.Duration, time.Duration) {
	return f.position, time.Minute
}

func newTestUI(t *testing.T) (*UI, *fakeEngine) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(uitheme.New(uitheme.ModeDark))
	w := test.NewTempWindow(t, nil)
	engine := &fakeEngine{}
	return New(a, w, engine), engine
}

func addTracks(u *UI, from, to int) {
	var paths []string
	for i := from; i < to; i++ {
		paths = append(paths, fmt.Sprintf("/music/%02d.mp3", i))
	}
	u.addFiles(paths)
}

func TestControls(t *testing.T) {
	u, engine := newTestUI(t)
	if engine.volume != initialVolume || u.volume.Value() != initialVolume {
		t.Errorf("гучність: рушій %v, повзунок %v", engine.volume, u.volume.Value())
	}
	if !u.emptyHint.Visible() {
		t.Error("порожній плейлист без підказки")
	}

	addTracks(u, 0, 3)
	if !engine.playing || u.title.Text() != "00" || u.emptyHint.Visible() {
		t.Errorf("після додавання: playing=%v title=%q", engine.playing, u.title.Text())
	}
	test.Tap(u.play)
	if engine.playing {
		t.Error("пауза не спрацювала")
	}
	test.Tap(u.next)
	if u.title.Text() != "01" {
		t.Errorf("після «Далі» грає %q", u.title.Text())
	}
	u.TrackEnded()
	if u.title.Text() != "02" {
		t.Errorf("після кінця треку грає %q", u.title.Text())
	}
	test.Tap(u.prev)
	if u.title.Text() != "01" {
		t.Errorf("після «Назад» грає %q", u.title.Text())
	}

	test.TapAt(u.progress, fyne.NewPos(u.progress.Size().Width/2, 5))
	if engine.position != 30*time.Second || u.time.Text() != "0:30 / 1:00" {
		t.Errorf("перемотка: %v, показано %q", engine.position, u.time.Text())
	}
	test.Tap(u.stop)
	if engine.playing || u.progress.Value() != 0 {
		t.Error("стоп не повернув трек на початок")
	}
}

func TestLoadErrorIsShown(t *testing.T) {
	u, engine := newTestUI(t)
	engine.err = errors.New("пошкоджений файл")
	addTracks(u, 0, 1)
	if u.window.Canvas().Overlays().Top() == nil {
		t.Error("помилку не показано")
	}
}

// Обраний трек має бути видно повністю: не під острівцями й не за краєм.
func TestSelectedTrackIsNotCovered(t *testing.T) {
	u, _ := newTestUI(t)
	addTracks(u, 0, 10)
	addTracks(u, 10, 40)

	step := u.list.row + u.list.Theme().Size(theme.SizeNamePadding)
	visible := u.list.Size().Height - u.list.covered
	if visible < 3*step {
		t.Fatalf("замало місця для перевірки: %v", visible)
	}
	for _, id := range []int{0, 39, 20, 10, 11, 38, 1} {
		u.list.show(id)
		top := float32(id)*step - u.list.GetScrollOffset()
		if top < -0.5 || top+u.list.row > visible+0.5 {
			t.Errorf("трек %d на %v..%v, видима частина 0..%v", id, top, top+u.list.row, visible)
		}
	}
}

// Запас місця під острівцями лишається один, скільки б разів не додавали треки.
func TestSpacerMovesToTheEnd(t *testing.T) {
	u, _ := newTestUI(t)
	addTracks(u, 0, 10)
	addTracks(u, 10, 40)
	u.list.ScrollToBottom()
	step := u.list.row + u.list.Theme().Size(theme.SizeNamePadding)
	want := 40*step + u.list.covered - u.list.Size().Height
	if got := u.list.GetScrollOffset(); got < want-0.5 || got > want+0.5 {
		t.Errorf("кінець списку на %v, очікували %v", got, want)
	}
}

// Коліщатко над острівцем прокручує список під ним, хоча кліки туди не йдуть.
func TestScrollThroughIsland(t *testing.T) {
	u, _ := newTestUI(t)
	addTracks(u, 0, 40)
	dock := u.window.Content().(*fyne.Container).Objects[2].(*fyne.Container)
	island := dock.Objects[middleIsland]
	over := island.Position().AddXY(island.Size().Width/2, 3)

	test.TapCanvas(u.window.Canvas(), over)
	if u.player.Current() != 0 || u.list.GetScrollOffset() != 0 {
		t.Error("клік по острівцю дістався списку")
	}
	test.Scroll(u.window.Canvas(), over, 0, -100)
	if u.list.GetScrollOffset() <= 0 {
		t.Error("список не прокрутився")
	}
}

func TestKeyboardStopsAtLastTrack(t *testing.T) {
	u, _ := newTestUI(t)
	u.window.Canvas().Focus(u.list)
	u.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown}) // порожній плейлист
	addTracks(u, 0, 3)
	selected := -1
	u.list.OnSelected = func(id int) { selected = id }
	for range 5 {
		u.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	}
	u.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if selected != 2 {
		t.Errorf("виділено рядок %d, очікували 2", selected)
	}
}

func TestIslandsLayout(t *testing.T) {
	u, _ := newTestUI(t)
	addTracks(u, 0, 40)
	content := u.window.Content()
	dock := content.(*fyne.Container).Objects[2].(*fyne.Container)
	for _, width := range []float32{content.MinSize().Width, 900, 1600} {
		u.window.Resize(fyne.NewSize(width, 500))
		end := float32(0)
		for i, island := range dock.Objects {
			if start := island.Position().X; start < end {
				t.Errorf("ширина %v: острівець %d починається на %v, а попередній закінчується на %v", width, i, start, end)
			}
			end = island.Position().X + island.Size().Width
			if island.Size().Width < island.MinSize().Width {
				t.Errorf("ширина %v: острівець %d вужчий за свій вміст", width, i)
			}
		}
		if end > width {
			t.Errorf("ширина %v: острівці виходять за край (%v)", width, end)
		}
	}
}

func TestToggleList(t *testing.T) {
	u, _ := newTestUI(t)
	test.Tap(u.showList)
	if u.listPanel.Visible() {
		t.Error("плейлист не сховався")
	}
	addTracks(u, 0, 2) // схований список теж оновлюється
	test.Tap(u.showList)
	if !u.listPanel.Visible() {
		t.Error("плейлист не повернувся")
	}
}

func TestBackdropFollowsTheme(t *testing.T) {
	u, _ := newTestUI(t)
	b := u.window.Content().(*fyne.Container).Objects[0].(*backdrop)
	dark := b.image.Image
	b.Refresh()
	if b.image.Image != dark {
		t.Error("фон перемальовано без зміни теми")
	}
	u.app.Settings().SetTheme(uitheme.New(uitheme.ModeLight))
	b.Refresh()
	if b.image.Image == dark || b.base != uitheme.Light.Base {
		t.Error("фон не змінився разом із темою")
	}
}
