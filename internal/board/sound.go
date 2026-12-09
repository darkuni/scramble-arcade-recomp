package board

import "math"

// Konami two-AY sound board: each of the six AY channels goes through
// an RC low-pass whose capacitor the program picks through the filter latch
// (two bits per channel: 0.22 uF and 0.047 uF), then they are mixed and
// AC-coupled.

// SampleRate is the default output rate; SetRate changes it.
const SampleRate = 48000

// Volume scales the output (1 = default).
var Volume = 1.0

// CapScale scales the filter capacitors. The Time Pilot port, on the same
// sound board, was tuned to 0.3 against a recording of the real board.
var CapScale = 0.3

const (
	ayTickHz = SoundHz / 8.0
	filterR  = 1000.0 * 5100.0 / (1000.0 + 5100.0)
	capLow   = 220e-9 // latch bit 0
	capHigh  = 47e-9  // latch bit 1
	chanGain = 0.45
)

// filterShift is where each channel's two filter bits sit in the latch:
// AY 1 channels A, B, C, then AY 2.
var filterShift = [6]uint{6, 8, 10, 0, 2, 4}

type sound struct {
	rate    float64
	pending int     // sound-CPU cycles not yet turned into AY ticks
	tickAcc float64 // AY ticks towards the next sample
	perSamp float64 // AY ticks per output sample
	sum     float64
	n       int
	lp      [6]float64
	hpX     float64
	hpY     float64
	alpha   [4]float64 // filter coefficient per capacitor setting
	out     []float32  // interleaved stereo
}

func (s *sound) init() { s.setRate(SampleRate) }

func (s *sound) setRate(r int) {
	s.rate = float64(r)
	s.perSamp = ayTickHz / s.rate
	dt := 1 / ayTickHz
	for i := 1; i < 4; i++ {
		c := 0.0
		if i&1 != 0 {
			c += capLow
		}
		if i&2 != 0 {
			c += capHigh
		}
		c *= CapScale
		s.alpha[i] = dt / (filterR*c + dt)
	}
	s.alpha[0] = 1
}

// SetRate sets the audio output rate.
func (b *Board) SetRate(r int) { b.snd.setRate(r) }

// run notes sound-CPU cycles; they are turned into sound at the next sync.
func (s *sound) run(b *Board, cycles int) {
	s.pending += cycles
	if s.pending >= 256 {
		s.sync(b)
	}
}

// sync brings the chips up to the sound CPU's present time.
func (s *sound) sync(b *Board) {
	for s.pending >= 8 {
		s.pending -= 8
		b.AY[0].Tick()
		b.AY[1].Tick()
		var v [6]float64
		v[0], v[1], v[2] = b.AY[0].Output()
		v[3], v[4], v[5] = b.AY[1].Output()
		mix := 0.0
		for i := 0; i < 6; i++ {
			a := s.alpha[b.Filter>>filterShift[i]&3]
			s.lp[i] += a * (v[i] - s.lp[i])
			mix += s.lp[i]
		}
		s.sum += mix
		s.n++
		s.tickAcc++
		if s.tickAcc >= s.perSamp {
			s.tickAcc -= s.perSamp
			x := s.sum / float64(s.n) * chanGain
			s.sum, s.n = 0, 0
			// AC coupling (~10 Hz)
			y := x - s.hpX + math.Exp(-2*math.Pi*10/s.rate)*s.hpY
			s.hpX, s.hpY = x, y
			y *= Volume
			if b.Mute {
				y = 0
			}
			if y > 1 {
				y = 1
			} else if y < -1 {
				y = -1
			}
			s.out = append(s.out, float32(y), float32(y))
		}
	}
}

// DrainSamples returns the stereo samples made since the last call.
func (b *Board) DrainSamples() []float32 {
	b.snd.sync(b)
	o := b.snd.out
	b.snd.out = b.snd.out[len(b.snd.out):]
	if cap(b.snd.out) > 1<<16 {
		b.snd.out = nil
	}
	return o
}
