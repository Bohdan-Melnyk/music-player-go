// Package widgets — скляні елементи плеєра: панель, кнопка, повзунок, рядок
// треку. Кольори беруться з теми, тож віджети оновлюються разом із нею.
package widgets

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
)

// colorOf повертає колір теми, що діє для віджета.
func colorOf(w interface{ Theme() fyne.Theme }, name fyne.ThemeColorName) color.Color {
	return w.Theme().Color(name, fyne.CurrentApp().Settings().ThemeVariant())
}

// animate запускає tick від 0 до 1. Якщо анімації вимкнено в налаштуваннях
// системи, одразу показує кінцевий стан.
func animate(d time.Duration, tick func(float32)) *fyne.Animation {
	if !fyne.CurrentApp().Settings().ShowAnimations() {
		tick(1)
		return nil
	}
	a := fyne.NewAnimation(d, tick)
	a.Curve = fyne.AnimationLinear
	a.Start()
	return a
}

// springOut — крива, що трохи проскакує ціль і повертається.
func springOut(k float32) float32 {
	const overshoot = 1.70158
	k--
	return 1 + k*k*((overshoot+1)*k+overshoot)
}

// place ставить об'єкт розміру size центром у точку center.
func place(o fyne.CanvasObject, center fyne.Position, size fyne.Size) {
	o.Resize(size)
	o.Move(center.SubtractXY(size.Width/2, size.Height/2))
}
