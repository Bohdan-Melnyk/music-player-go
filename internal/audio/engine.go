// Package audio відтворює аудіофайли.
package audio

import (
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/effects"
	"github.com/gopxl/beep/v2/speaker"
)

const outputRate = beep.SampleRate(44100)

// Engine відтворює один трек. Методи викликаються з одного потоку (потоку UI).
type Engine struct {
	streamer beep.StreamSeekCloser
	format   beep.Format
	ctrl     *beep.Ctrl
	gain     *effects.Gain
	volume   float64 // зберігається між треками
	id       int     // номер поточного ланцюжка відтворення
	ready    bool    // динамік ініціалізовано
	onEnd    func(id int)
}

// NewEngine створює рушій з гучністю 70%.
func NewEngine() *Engine {
	return &Engine{volume: 0.7}
}

// SetOnEnd задає обробник кінця треку. Він викликається з окремої горутини;
// перш ніж реагувати, перевірте IsCurrent(id).
func (e *Engine) SetOnEnd(handler func(id int)) { e.onEnd = handler }

// IsCurrent відсіює запізнілі події від попереднього треку.
func (e *Engine) IsCurrent(id int) bool { return id == e.id }

// Load відкриває трек і залишає його на паузі.
func (e *Engine) Load(filePath string) error {
	e.unload()

	if !e.ready {
		if err := speaker.Init(outputRate, outputRate.N(time.Second/10)); err != nil {
			return err
		}
		e.ready = true
	}

	streamer, format, err := decode(filePath)
	if err != nil {
		return err
	}
	e.streamer, e.format = streamer, format
	e.attach(true)
	return nil
}

// attach будує новий ланцюжок відтворення з поточної позиції.
func (e *Engine) attach(paused bool) {
	speaker.Clear()
	e.id++
	id, onEnd := e.id, e.onEnd

	var source beep.Streamer = e.streamer
	if e.format.SampleRate != outputRate {
		source = beep.Resample(4, e.format.SampleRate, outputRate, source)
	}
	end := beep.Callback(func() {
		if onEnd != nil {
			go onEnd(id) // callback виконується під замком динаміка
		}
	})
	e.gain = &effects.Gain{Streamer: beep.Seq(source, end), Gain: e.volume - 1}
	e.ctrl = &beep.Ctrl{Streamer: e.gain, Paused: paused}
	speaker.Play(e.ctrl)
}

// Play відновлює відтворення.
func (e *Engine) Play() { e.setPaused(false) }

// Pause ставить на паузу.
func (e *Engine) Pause() { e.setPaused(true) }

func (e *Engine) setPaused(paused bool) {
	if e.ctrl == nil {
		return
	}
	speaker.Lock()
	e.ctrl.Paused = paused
	speaker.Unlock()
}

// Playing повідомляє, чи грає трек зараз.
func (e *Engine) Playing() bool {
	if e.ctrl == nil {
		return false
	}
	speaker.Lock()
	defer speaker.Unlock()
	return !e.ctrl.Paused
}

// Stop зупиняє та перемотує на початок, але не закриває трек.
func (e *Engine) Stop() {
	e.Pause()
	e.Seek(0)
}

// Seek перемотує: fraction від 0.0 до 1.0.
func (e *Engine) Seek(fraction float64) {
	if e.streamer == nil {
		return
	}
	paused := !e.Playing()
	speaker.Clear()

	length := e.streamer.Len()
	pos := int(float64(length) * min(max(fraction, 0), 1))
	// позиція в самому кінці — невалідна для частини декодерів
	pos = max(min(pos, length-1), 0)
	// якщо перемотати не вдалося, граємо далі з попередньої позиції
	_ = e.streamer.Seek(pos)

	e.attach(paused)
}

// Progress повертає поточну позицію та тривалість.
func (e *Engine) Progress() (position, total time.Duration) {
	if e.streamer == nil {
		return 0, 0
	}
	speaker.Lock()
	defer speaker.Unlock()
	return e.format.SampleRate.D(e.streamer.Position()), e.format.SampleRate.D(e.streamer.Len())
}

// SetVolume задає гучність від 0.0 до 1.0.
func (e *Engine) SetVolume(volume float64) {
	e.volume = volume
	if e.gain == nil {
		return
	}
	speaker.Lock()
	e.gain.Gain = volume - 1
	speaker.Unlock()
}

func (e *Engine) unload() {
	if e.streamer == nil {
		return
	}
	speaker.Clear()
	e.id++
	e.streamer.Close()
	e.streamer, e.ctrl, e.gain = nil, nil, nil
}

// Shutdown закриває поточний трек.
func (e *Engine) Shutdown() { e.unload() }
