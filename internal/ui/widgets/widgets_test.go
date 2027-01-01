package widgets

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	uitheme "music-player/internal/ui/theme"
)

func setup(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(uitheme.New(uitheme.ModeDark))
}

func TestPillSliderReportsOnlyUserChanges(t *testing.T) {
	setup(t)
	for name, s := range map[string]*PillSlider{
		"тонкий":  NewPillSlider(),
		"товстий": NewThickPillSlider(theme.VolumeUpIcon(), theme.VolumeMuteIcon()),
	} {
		changed, ended := 0, 0
		s.OnChanged = func(float64) { changed++ }
		s.OnChangeEnded = func(float64) { ended++ }
		s.Resize(fyne.NewSize(200, 30))

		s.SetValue(0.3)
		if changed != 0 || ended != 0 {
			t.Errorf("%s: SetValue викликав обробники", name)
		}
		for x, want := range map[float32]float64{0: 0, 100: 0.5, 200: 1} {
			test.TapAt(s, fyne.NewPos(x, 15))
			if s.Value() != want {
				t.Errorf("%s: клік у x=%v дав %v, очікували %v", name, x, s.Value(), want)
			}
		}
		if changed != 3 || ended != 3 {
			t.Errorf("%s: changed=%d ended=%d, очікували 3 і 3", name, changed, ended)
		}
	}
}

func TestPillSliderIgnoresProgramWhileDragged(t *testing.T) {
	setup(t)
	s := NewPillSlider()
	s.Resize(fyne.NewSize(200, 30))
	var seeked []float64
	s.OnChangeEnded = func(v float64) { seeked = append(seeked, v) }

	s.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(100, 5)}})
	s.SetValue(0.9) // відтворення триває
	if s.Value() != 0.5 {
		t.Errorf("під час перетягування значення стало %v, очікували 0.5", s.Value())
	}
	s.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(500, 5)}})
	s.DragEnd()
	if len(seeked) != 1 || seeked[0] != 1 {
		t.Errorf("перемотки %v, очікували одну на 1", seeked)
	}
	s.SetValue(0.2)
	if s.Value() != 0.2 {
		t.Error("після перетягування SetValue не діє")
	}
}

func TestPillSliderKeys(t *testing.T) {
	setup(t)
	s := NewPillSlider()
	ended := 0
	s.OnChangeEnded = func(float64) { ended++ }
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if s.Value() != keyStep {
		t.Errorf("стрілка вправо дала %v", s.Value())
	}
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if s.Value() != 0 || ended != 2 {
		t.Errorf("value=%v ended=%d, очікували 0 і 2", s.Value(), ended)
	}
}

func TestIconButton(t *testing.T) {
	setup(t)
	taps := 0
	b := NewIconButton(theme.MediaPlayIcon(), func() { taps++ })
	b.Resize(b.MinSize())

	test.Tap(b)
	b.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if taps != 2 {
		t.Errorf("натискань %d, очікували 2", taps)
	}

	b.MouseIn(nil)
	b.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	if b.scale != pressedScale {
		t.Errorf("натиснута кнопка має масштаб %v", b.scale)
	}
	b.MouseOut() // курсор пішов, MouseUp сюди вже не прийде
	if b.scale != 1 || b.pressed {
		t.Errorf("після відведення курсора масштаб %v, pressed=%v", b.scale, b.pressed)
	}

	b.Disable()
	test.Tap(b)
	b.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	if taps != 2 || b.pressed {
		t.Error("вимкнена кнопка реагує на натискання")
	}
}

func TestSpringOut(t *testing.T) {
	if springOut(0) != 0 || springOut(1) != 1 {
		t.Errorf("крива йде від %v до %v, очікували від 0 до 1", springOut(0), springOut(1))
	}
	if springOut(0.7) <= 1 {
		t.Error("крива не проскакує ціль")
	}
}

func TestTextTruncation(t *testing.T) {
	setup(t)
	const long = "Дуже довга назва композиції"
	text := NewTitle(14, false)
	text.SetText(long)
	full := fyne.MeasureText(long, 14, fyne.TextStyle{}).Width

	if got := text.fit(full); got != long {
		t.Errorf("текст, що вміщується, скорочено до %q", got)
	}
	got := text.fit(full / 2)
	if !strings.HasSuffix(got, ellipsis) || !strings.HasPrefix(long, strings.TrimSuffix(got, ellipsis)) {
		t.Errorf("скорочено до %q", got)
	}
	if w := fyne.MeasureText(got, 14, fyne.TextStyle{}).Width; w > full/2 {
		t.Errorf("скорочений текст ширший за доступне місце: %v > %v", w, full/2)
	}
	if got := text.fit(0); got != ellipsis {
		t.Errorf("без місця показано %q", got)
	}
	if text.Text() != long {
		t.Error("скорочення змінило сам текст")
	}
}

func TestTrackRow(t *testing.T) {
	setup(t)
	r := NewTrackRow()
	r.Resize(r.MinSize())
	taps, plays := 0, 0
	r.OnTapped = func() { taps++ }
	r.OnDoubleTapped = func() { plays++ }
	r.SetTrack("Назва", "Виконавець", true)
	test.Tap(r)
	test.DoubleTap(r)
	if taps != 1 || plays != 1 || !r.title.bold {
		t.Errorf("taps=%d plays=%d bold=%v", taps, plays, r.title.bold)
	}

	r.SetBlank()
	test.Tap(r)
	test.DoubleTap(r)
	r.MouseIn(nil)
	if taps != 1 || plays != 1 || r.hovered || r.title.Visible() {
		t.Error("порожній рядок видно або він реагує на мишу")
	}

	r.SetTrack("Інша", "Виконавець", false) // список використовує рядки повторно
	if !r.title.Visible() || r.title.bold {
		t.Error("рядок не відновився після порожнього")
	}
}

// Клік по склу не має діставатись списку під острівцем.
func TestGlassPanelBlocksClicks(t *testing.T) {
	setup(t)
	taps := 0
	under := NewTrackRow()
	under.OnTapped = func() { taps++ }
	w := test.NewTempWindow(t, container.NewStack(under,
		NewGlassPanel(NewText("скло", 12, theme.ColorNameForeground), 10, 20)))
	w.Resize(fyne.NewSize(300, 100))
	test.TapCanvas(w.Canvas(), fyne.NewPos(150, 50))
	if taps != 0 {
		t.Error("клік пройшов крізь скло")
	}
}
