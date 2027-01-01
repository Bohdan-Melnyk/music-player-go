// Package player керує плейлистом і відтворенням.
package player

import (
	"time"

	"music-player/internal/model"
)

// Engine — те, що контролеру потрібно від аудіорушія.
type Engine interface {
	Load(filePath string) error
	Play()
	Pause()
	Stop()
	Seek(fraction float64)
	Playing() bool
	Progress() (position, total time.Duration)
	SetVolume(volume float64)
}

// Controller зберігає плейлист і поточний трек.
type Controller struct {
	engine  Engine
	tracks  []model.Track
	current int // -1 = нічого не обрано

	// OnTrackChanged викликається після зміни треку
	OnTrackChanged func()
	// OnError викликається, якщо трек не вдалося відкрити
	OnError func(track model.Track, err error)
}

// New створює контролер з порожнім плейлистом.
func New(engine Engine) *Controller {
	return &Controller{engine: engine, current: -1}
}

// PlayTrack відтворює трек за номером.
func (c *Controller) PlayTrack(index int) {
	if index < 0 || index >= len(c.tracks) {
		return
	}
	c.current = index
	err := c.engine.Load(c.tracks[index].FilePath)
	if err == nil {
		c.engine.Play()
	}
	if c.OnTrackChanged != nil {
		c.OnTrackChanged()
	}
	if err != nil && c.OnError != nil {
		c.OnError(c.tracks[index], err)
	}
}

// TogglePlayPause перемикає паузу.
func (c *Controller) TogglePlayPause() {
	if c.current < 0 {
		return
	}
	if c.engine.Playing() {
		c.engine.Pause()
	} else {
		c.engine.Play()
	}
}

// Next переходить до наступного треку, по колу.
func (c *Controller) Next() {
	if len(c.tracks) == 0 {
		return
	}
	c.PlayTrack((c.current + 1) % len(c.tracks))
}

// Previous перемотує на початок, якщо пройшло понад 3 секунди,
// інакше переходить до попереднього треку.
func (c *Controller) Previous() {
	if len(c.tracks) == 0 {
		return
	}
	if position, _ := c.engine.Progress(); position > 3*time.Second {
		c.engine.Seek(0)
		return
	}
	prev := c.current - 1
	if prev < 0 {
		prev = len(c.tracks) - 1
	}
	c.PlayTrack(prev)
}

// Stop зупиняє відтворення.
func (c *Controller) Stop() { c.engine.Stop() }

// Add додає треки; якщо нічого не обрано — грає перший доданий.
func (c *Controller) Add(tracks ...model.Track) {
	first := len(c.tracks)
	c.tracks = append(c.tracks, tracks...)
	if c.current < 0 && len(tracks) > 0 {
		c.PlayTrack(first)
	}
}

// Len повертає кількість треків.
func (c *Controller) Len() int { return len(c.tracks) }

// Track повертає трек за номером.
func (c *Controller) Track(index int) model.Track { return c.tracks[index] }

// Current повертає номер поточного треку або -1.
func (c *Controller) Current() int { return c.current }
