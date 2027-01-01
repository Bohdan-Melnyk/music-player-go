package audio

import "fmt"

// pcm — повністю декодований у пам'ять 16-бітний звук.
type pcm struct {
	samples  []int16 // чергуються канали
	channels int
	pos      int // у кадрах
}

func (p *pcm) Stream(out [][2]float64) (int, bool) {
	n := 0
	for n < len(out) && p.pos < p.Len() {
		i := p.pos * p.channels
		left := float64(p.samples[i]) / 32768
		right := left
		if p.channels > 1 {
			right = float64(p.samples[i+1]) / 32768
		}
		out[n] = [2]float64{left, right}
		n++
		p.pos++
	}
	return n, n > 0
}

func (p *pcm) Err() error    { return nil }
func (p *pcm) Len() int      { return len(p.samples) / p.channels }
func (p *pcm) Position() int { return p.pos }
func (p *pcm) Close() error  { return nil }

func (p *pcm) Seek(pos int) error {
	if pos < 0 || pos > p.Len() {
		return fmt.Errorf("позиція %d поза межами треку", pos)
	}
	p.pos = pos
	return nil
}
