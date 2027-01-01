package player

import (
	"testing"
	"time"

	"music-player/internal/model"
)

type fakeEngine struct {
	playing  bool
	position time.Duration
	loaded   string
}

func (f *fakeEngine) Load(p string) error { f.loaded, f.playing, f.position = p, false, 0; return nil }
func (f *fakeEngine) Play()               { f.playing = true }
func (f *fakeEngine) Pause()              { f.playing = false }
func (f *fakeEngine) Stop()               { f.playing, f.position = false, 0 }
func (f *fakeEngine) Seek(float64)        { f.position = 0 }
func (f *fakeEngine) Playing() bool       { return f.playing }
func (f *fakeEngine) SetVolume(float64)   {}
func (f *fakeEngine) Progress() (time.Duration, time.Duration) {
	return f.position, time.Minute
}

func TestPlaylist(t *testing.T) {
	engine := &fakeEngine{}
	c := New(engine)

	// порожній плейлист нічого не ламає
	c.Next()
	c.Previous()
	c.TogglePlayPause()

	c.Add(model.NewTrack(`C:\music\a.mp3`), model.NewTrack("/music/b.wav"))
	expect := func(index int, playing bool) {
		t.Helper()
		if c.Current() != index || engine.playing != playing {
			t.Fatalf("current=%d playing=%v, want %d %v", c.Current(), engine.playing, index, playing)
		}
	}
	expect(0, true)
	c.TogglePlayPause()
	expect(0, false)
	c.Next()
	expect(1, true)
	c.Next() // по колу
	expect(0, true)
	c.Previous()
	expect(1, true)

	engine.position = 5 * time.Second
	c.Previous() // перемотка на початок того ж треку
	expect(1, true)
	if engine.position != 0 {
		t.Fatal("трек не перемотано на початок")
	}

	if got := c.Track(0).String(); got != "Unknown Artist — a" {
		t.Fatalf("назва: %q", got)
	}
}
