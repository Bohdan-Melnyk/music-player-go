// Прототип скляного острівця: перевіряємо вигляд і вартість canvas.Blur.
//
//	go run ./cmd/glass-prototype            темна тема
//	go run ./cmd/glass-prototype -light     світла тема
//	go run ./cmd/glass-prototype -bench 10s автопрокрутка із заміром кадрів
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	uitheme "music-player/internal/ui/theme"
)

const (
	islandHeight = 64
	islandMargin = 20
	trackCount   = 60
)

// backdrop малює фон один раз у малому розмірі, далі його розтягує GPU.
func backdrop(p uitheme.Palette) *canvas.Image {
	const w, h = 320, 200
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			r, g, b := float64(p.Base.R), float64(p.Base.G), float64(p.Base.B)
			for _, s := range p.Blobs {
				dx, dy := float64(x)/w-s.X, float64(y)/h-s.Y
				k := math.Exp(-(dx*dx + dy*dy) / (s.R * s.R) * 2.5)
				r += (float64(s.Color.R) - r) * k
				g += (float64(s.Color.G) - g) * k
				b += (float64(s.Color.B) - b) * k
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(b), 0xff})
		}
	}
	out := canvas.NewImageFromImage(img)
	out.FillMode = canvas.ImageFillStretch
	out.ScaleMode = canvas.ImageScaleSmooth
	return out
}

// glass кладе вміст на скло: тінь, розмиття, тонування з обводкою.
func glass(p uitheme.Palette, blurRadius float32, content fyne.CanvasObject) fyne.CanvasObject {
	const corner = islandHeight / 2

	shadow := canvas.NewRectangle(color.Transparent)
	shadow.CornerRadius = corner
	shadow.Shadow = uitheme.GlassShadow(theme.Current(), fyne.CurrentApp().Settings().ThemeVariant())

	tint := canvas.NewRectangle(p.GlassTint)
	tint.CornerRadius = corner
	tint.StrokeColor = p.GlassBorder
	tint.StrokeWidth = uitheme.GlassBorderWidth

	layers := []fyne.CanvasObject{shadow}
	if blurRadius > 0 {
		blur := canvas.NewBlur(blurRadius)
		blur.CornerRadius = corner
		layers = append(layers, blur)
	}
	layers = append(layers, tint, container.New(layout.NewCustomPaddedLayout(0, 0, 20, 20), content))
	return container.NewStack(layers...)
}

// floating тримає острівці в ряд по центру біля нижнього краю.
type floating struct{ widths []float32 }

func (f floating) MinSize([]fyne.CanvasObject) fyne.Size {
	total := float32(islandMargin)
	for _, w := range f.widths {
		total += w + islandMargin
	}
	return fyne.NewSize(total, islandHeight+2*islandMargin)
}

func (f floating) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	x := (size.Width - f.MinSize(nil).Width) / 2
	for i, o := range objects {
		x += islandMargin
		o.Move(fyne.NewPos(x, size.Height-islandHeight-islandMargin))
		o.Resize(fyne.NewSize(f.widths[i], islandHeight))
		x += f.widths[i]
	}
}

func text(s string, c color.Color, size float32, bold bool) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize = size
	t.TextStyle.Bold = bold
	return t
}

func transport() fyne.CanvasObject {
	icon := func(r fyne.Resource) fyne.CanvasObject {
		return container.NewGridWrap(fyne.NewSquareSize(24), widget.NewIcon(r))
	}
	return container.NewCenter(container.NewHBox(
		icon(theme.MediaSkipPreviousIcon()), icon(theme.MediaPauseIcon()), icon(theme.MediaSkipNextIcon())))
}

func nowPlaying(p uitheme.Palette) fyne.CanvasObject {
	cover := canvas.NewRectangle(p.Accent)
	cover.CornerRadius = 10
	info := container.New(layout.NewCustomPaddedVBoxLayout(0),
		text("Northern Lights", p.Text, 15, true),
		text("The Quiet Hours", p.Muted, 12, false))
	return container.NewBorder(nil, nil,
		container.New(layout.NewCustomPaddedLayout(0, 0, 0, 10),
			container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(40), cover))),
		container.NewCenter(text("1:23 / 3:34", p.Muted, 12, false)),
		container.NewVBox(layout.NewSpacer(), info, layout.NewSpacer()))
}

func volume(p uitheme.Palette) fyne.CanvasObject {
	level := canvas.NewRectangle(p.Accent)
	level.CornerRadius = 6
	return container.NewCenter(container.NewHBox(
		container.NewGridWrap(fyne.NewSquareSize(24), widget.NewIcon(theme.VolumeUpIcon())),
		container.NewCenter(container.NewGridWrap(fyne.NewSize(80, 12), level))))
}

func main() {
	useLight := flag.Bool("light", false, "світла тема")
	radius := flag.Float64("blur", float64(uitheme.GlassBlurRadius), "радіус розмиття, 0 вимикає його")
	islands := flag.Int("islands", 1, "кількість острівців: 1 або 3")
	bench := flag.Duration("bench", 0, "прокручувати список стільки часу, вивести кадри й вийти")
	shot := flag.String("shot", "", "зберегти знімок у PNG і вийти")
	flag.Parse()

	mode := uitheme.ModeDark
	if *useLight {
		mode = uitheme.ModeLight
	}

	a := app.New()
	th := uitheme.New(mode)
	a.Settings().SetTheme(th)
	p := th.Palette(a.Settings().ThemeVariant())
	w := a.NewWindow("Glass prototype")
	w.SetPadded(false)

	list := widget.NewList(
		// порожні рядки в кінці дають останнім трекам вийти з-під острівця
		func() int { return trackCount + 3 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, o fyne.CanvasObject) {
			s := ""
			if id < trackCount {
				s = fmt.Sprintf("%02d   Виконавець %d — Назва треку номер %d", id+1, id%7+1, id+1)
			}
			o.(*widget.Label).SetText(s)
		},
	)

	blur := float32(*radius)
	dock := container.New(floating{[]float32{420}}, glass(p, blur, nowPlaying(p)))
	if *islands == 3 {
		dock = container.New(floating{[]float32{150, 340, 170}},
			glass(p, blur, transport()), glass(p, blur, nowPlaying(p)), glass(p, blur, volume(p)))
	}

	w.SetContent(container.NewStack(backdrop(p), container.NewPadded(list), dock))
	w.Resize(fyne.NewSize(820, 520))

	a.Lifecycle().SetOnStarted(func() {
		if *bench > 0 {
			runBench(a, list, *bench)
		}
		if *shot != "" {
			time.AfterFunc(time.Second, func() { fyne.Do(func() { save(w, *shot); a.Quit() }) })
		}
	})
	w.ShowAndRun()
}

// runBench прокручує список і рахує кадри: такти анімації йдуть у тому ж
// циклі, що й малювання, тому повільний кадр затримує наступний такт.
func runBench(a fyne.App, list *widget.List, d time.Duration) {
	frames, worst := 0, time.Duration(0)
	start := time.Now()
	last := start
	scroll := fyne.NewAnimation(3*time.Second, func(k float32) {
		now := time.Now()
		if frames > 10 { // перші кадри компілюють шейдери
			worst = max(worst, now.Sub(last))
		}
		last = now
		frames++
		list.ScrollToOffset(k * 1200)
	})
	scroll.AutoReverse = true
	scroll.RepeatCount = fyne.AnimationRepeatForever
	scroll.Start()
	time.AfterFunc(d, func() {
		fyne.Do(func() {
			scroll.Stop()
			fmt.Printf("fps=%.1f worst=%s\n", float64(frames)/time.Since(start).Seconds(), worst.Round(time.Millisecond))
			a.Quit()
		})
	})
}

func save(w fyne.Window, path string) {
	f, err := os.Create(path)
	if err == nil {
		err = png.Encode(f, w.Canvas().Capture())
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "знімок не збережено:", err)
	}
}
