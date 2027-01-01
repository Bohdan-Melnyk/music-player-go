// Music Player — десктопний музичний плеєр.
package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"music-player/internal/audio"
	"music-player/internal/ui"
	uitheme "music-player/internal/ui/theme"
)

// appID визначає теку з налаштуваннями; після зміни збережений вибір губиться.
const appID = "music-player.desktop"

func main() {
	a := app.NewWithID(appID)
	a.Settings().SetTheme(uitheme.New(uitheme.LoadMode(a.Preferences())))
	window := a.NewWindow("Music Player")

	engine := audio.NewEngine()
	u := ui.New(a, window, engine)
	engine.SetOnEnd(func(id int) {
		fyne.Do(func() {
			if engine.IsCurrent(id) {
				u.TrackEnded()
			}
		})
	})

	// Оновлюємо прогрес кілька разів на секунду
	go func() {
		for range time.Tick(200 * time.Millisecond) {
			fyne.Do(u.Refresh)
		}
	}()

	a.Lifecycle().SetOnStarted(func() { uitheme.SyncTitleBar(a, window) })
	window.SetOnClosed(engine.Shutdown)
	window.ShowAndRun()
}
