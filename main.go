// Music Player — десктопний музичний плеєр.
package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"music-player/internal/audio"
)

func main() {
	a := app.New()
	window := a.NewWindow("Music Player")

	engine := audio.NewEngine()
	u := newUI(window, engine)
	engine.SetOnEnd(func(id int) {
		fyne.Do(func() {
			if engine.IsCurrent(id) {
				u.player.Next()
				u.refresh()
			}
		})
	})

	// Оновлюємо прогрес кілька разів на секунду
	go func() {
		for range time.Tick(200 * time.Millisecond) {
			fyne.Do(u.refresh)
		}
	}()

	window.SetOnClosed(engine.Shutdown)
	window.ShowAndRun()
}
