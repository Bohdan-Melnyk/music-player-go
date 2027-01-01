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
)

const (
	islandHeight = 64
	islandMargin = 20
	trackCount   = 60
)

// palette — кольори однієї теми.
type palette struct {
	variant             fyne.ThemeVariant
	base                color.NRGBA
	blobs               []blob
	tint, border        color.NRGBA
	shadow              color.NRGBA
	text, muted, accent color.NRGBA
}

// blob — кольорова пляма фону; координати й радіус у частках вікна.
type blob struct {
	x, y, r float64
	c       color.NRGBA
}

var dark = palette{
	variant: theme.VariantDark,
	base:    color.NRGBA{0x12, 0x10, 0x22, 0xff},
	blobs: []blob{
		{0.10, 0.15, 0.55, color.NRGBA{0x52, 0x3a, 0xc8, 0xff}},
		{0.45, 1.00, 0.50, color.NRGBA{0x1c, 0x62, 0xd0, 0xff}},
		{0.95, 0.10, 0.45, color.NRGBA{0xc0, 0x42, 0x78, 0xff}},
		{1.00, 0.70, 0.40, color.NRGBA{0xf0, 0x86, 0x58, 0xff}},
	},
	tint:   color.NRGBA{0x14, 0x12, 0x20, 0x99},
	border: color.NRGBA{0xff, 0xff, 0xff, 0x2e},
	shadow: color.NRGBA{0x00, 0x00, 0x00, 0x80},
	text:   color.NRGBA{0xff, 0xff, 0xff, 0xff},
	muted:  color.NRGBA{0xff, 0xff, 0xff, 0xa6},
	accent: color.NRGBA{0x8f, 0x7c, 0xff, 0xff},
}

var light = palette{
	variant: theme.VariantLight,
	base:    color.NRGBA{0xe6, 0xe0, 0xee, 0xff},
	blobs: []blob{
		{0.10, 0.15, 0.55, color.NRGBA{0xff, 0xc6, 0xac, 0xff}},
		{0.45, 1.00, 0.50, color.NRGBA{0xc4, 0xe2, 0xee, 0xff}},
		{0.95, 0.10, 0.45, color.NRGBA{0xbc, 0xce, 0xff, 0xff}},
		{1.00, 0.80, 0.40, color.NRGBA{0xff, 0xb0, 0xc2, 0xff}},
	},
	tint:   color.NRGBA{0xff, 0xff, 0xff, 0x8c},
	border: color.NRGBA{0xff, 0xff, 0xff, 0xcc},
	shadow: color.NRGBA{0x30, 0x20, 0x50, 0x48},
	text:   color.NRGBA{0x16, 0x14, 0x1e, 0xff},
	muted:  color.NRGBA{0x16, 0x14, 0x1e, 0xa6},
	accent: color.NRGBA{0x7a, 0x5c, 0xf0, 0xff},
}

// forcedTheme — стандартна тема Fyne з фіксованим варіантом.
type forcedTheme struct {
	fyne.Theme
	p palette
}

func (t forcedTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return t.p.accent
	case theme.ColorNameForeground:
		return t.p.text
	case theme.ColorNameSeparator, theme.ColorNameShadow: // тінь — це смуга біля краю прокрутки
		return color.Transparent
	}
	return t.Theme.Color(name, t.p.variant)
}

// backdrop малює фон один раз у малому розмірі, далі його розтягує GPU.
func backdrop(p palette) *canvas.Image {
	const w, h = 320, 200
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			r, g, b := float64(p.base.R), float64(p.base.G), float64(p.base.B)
			for _, s := range p.blobs {
				dx, dy := float64(x)/w-s.x, float64(y)/h-s.y
				k := math.Exp(-(dx*dx + dy*dy) / (s.r * s.r) * 2.5)
				r += (float64(s.c.R) - r) * k
				g += (float64(s.c.G) - g) * k
				b += (float64(s.c.B) - b) * k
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
func glass(p palette, blurRadius float32, content fyne.CanvasObject) fyne.CanvasObject {
	const corner = islandHeight / 2

	shadow := canvas.NewRectangle(color.Transparent)
	shadow.CornerRadius = corner
	shadow.Shadow = canvas.Shadow{
		Color: p.shadow, BlurRadius: 24, Offset: fyne.NewPos(0, 6), Variant: canvas.DropShadow,
	}

	tint := canvas.NewRectangle(p.tint)
	tint.CornerRadius = corner
	tint.StrokeColor = p.border
	tint.StrokeWidth = 1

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

func nowPlaying(p palette) fyne.CanvasObject {
	cover := canvas.NewRectangle(p.accent)
	cover.CornerRadius = 10
	info := container.New(layout.NewCustomPaddedVBoxLayout(0),
		text("Northern Lights", p.text, 15, true),
		text("The Quiet Hours", p.muted, 12, false))
	return container.NewBorder(nil, nil,
		container.New(layout.NewCustomPaddedLayout(0, 0, 0, 10),
			container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(40), cover))),
		container.NewCenter(text("1:23 / 3:34", p.muted, 12, false)),
		container.NewVBox(layout.NewSpacer(), info, layout.NewSpacer()))
}

func volume(p palette) fyne.CanvasObject {
	level := canvas.NewRectangle(p.accent)
	level.CornerRadius = 6
	return container.NewCenter(container.NewHBox(
		container.NewGridWrap(fyne.NewSquareSize(24), widget.NewIcon(theme.VolumeUpIcon())),
		container.NewCenter(container.NewGridWrap(fyne.NewSize(80, 12), level))))
}

func main() {
	useLight := flag.Bool("light", false, "світла тема")
	radius := flag.Float64("blur", 20, "радіус розмиття, 0 вимикає його")
	islands := flag.Int("islands", 1, "кількість острівців: 1 або 3")
	bench := flag.Duration("bench", 0, "прокручувати список стільки часу, вивести кадри й вийти")
	shot := flag.String("shot", "", "зберегти знімок у PNG і вийти")
	flag.Parse()

	p := dark
	if *useLight {
		p = light
	}

	a := app.New()
	a.Settings().SetTheme(forcedTheme{theme.DefaultTheme(), p})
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
