package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	uitheme "music-player/internal/ui/theme"
	"music-player/internal/ui/widgets"
)

const (
	windowMargin = 16                // від краю вікна до панелі плейлиста
	dockMargin   = windowMargin + 12 // острівці стоять усередині панелі

	islandHeight  = 64
	islandGap     = 12
	islandPadding = 14

	// межі ширини середнього острівця
	islandMinWidth = 250
	islandMaxWidth = 480
)

// newIsland кладе вміст на плаваючий острівець, центруючи його по висоті.
func newIsland(content fyne.CanvasObject) *widgets.GlassPanel {
	padded := container.New(layout.NewCustomPaddedLayout(0, 0, islandPadding, islandPadding),
		container.New(middleLayout{}, content))
	return widgets.NewGlassPanel(padded, islandHeight/2, uitheme.GlassBlurRadius)
}

// middleLayout розтягує вміст по ширині й центрує по висоті.
type middleLayout struct{}

func (middleLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	size := fyne.Size{}
	for _, o := range objects {
		size = size.Max(o.MinSize())
	}
	return size
}

func (middleLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		height := o.MinSize().Height
		o.Resize(fyne.NewSize(size.Width, height))
		o.Move(fyne.NewPos(0, (size.Height-height)/2))
	}
}

// islandWidth — найменша ширина острівця: середній вужчим за islandMinWidth
// лишив би від назви треку саму трикрапку.
func islandWidth(i int, o fyne.CanvasObject) float32 {
	width := o.MinSize().Width
	if i == middleIsland {
		width = max(width, islandMinWidth)
	}
	return width
}

// dockLayout тримає три острівці в ряд по центру біля нижнього краю. Бічні
// мають сталу ширину, середній забирає вільне місце.
type dockLayout struct{}

const middleIsland = 1

func (dockLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	width := float32(2*dockMargin + islandGap*(len(objects)-1))
	for i, o := range objects {
		width += islandWidth(i, o)
	}
	return fyne.NewSize(width, islandHeight+2*dockMargin)
}

func (d dockLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	free := max(size.Width-d.MinSize(objects).Width, 0)
	widths := make([]float32, len(objects))
	total := float32(islandGap * (len(objects) - 1))
	for i, o := range objects {
		widths[i] = islandWidth(i, o)
		if i == middleIsland {
			widths[i] = min(widths[i]+free, max(widths[i], islandMaxWidth))
		}
		total += widths[i]
	}
	x := (size.Width - total) / 2
	for i, o := range objects {
		o.Move(fyne.NewPos(x, size.Height-islandHeight-dockMargin))
		o.Resize(fyne.NewSize(widths[i], islandHeight))
		x += widths[i] + islandGap
	}
}
