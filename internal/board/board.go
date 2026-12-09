// Package board is Konami's Scramble PCB: the Galaxian-family video board
// with a Z80, two 8255s for the inputs, sound commands and the protection
// chip, and Konami's two-AY sound board (a second Z80, two AY-3-8910s and
// switchable RC filters).
package board

import (
	"github.com/darkuni/scramble-arcade-recomp/internal/assets"
	"github.com/darkuni/scramble-arcade-recomp/internal/ay8910"
	"github.com/darkuni/scramble-arcade-recomp/internal/z80"
)

// Timing: an 18.432 MHz crystal; the pixel clock is 6.144 MHz with 384 x 264
// pixels a frame (60.6 Hz) and the CPU runs at half of it. The sound board
// runs from 14.318 MHz / 8.
const (
	MainHz       = 3072000
	SoundHz      = 1789772
	LinesPerFrm  = 264
	CyclesPerLn  = 192
	FrameHz      = 6144000.0 / (384 * 264)
	vblankLine   = 240
	soundPerLine = float64(SoundHz) / MainHz * CyclesPerLn
)

// IN0 bits (active low).
const (
	In0Fire2  = 0x02 // bomb
	In0Svc    = 0x04
	In0Fire1  = 0x08 // laser
	In0Right  = 0x10
	In0Left   = 0x20
	In0Coin2  = 0x40
	In0Coin1  = 0x80
	In1Start2 = 0x40
	In1Start1 = 0x80
	In2Up     = 0x10
	In2Down   = 0x40
)

// Board is the whole machine.
type Board struct {
	ROM   *assets.ROMs
	Main  *z80.CPU
	Sound *z80.CPU
	AY    [2]*ay8910.Chip

	RAM      [0x800]byte // 4000-47ff
	VideoRAM [0x400]byte // 4800-4bff
	ObjRAM   [0x100]byte // 5000-50ff: column scroll/colour, sprites, bullets
	SoundRAM [0x400]byte

	// Inputs, active low; the DIP switches are read through IN1/IN2 too.
	In0, In1, In2 byte
	// DIP switches (active high, as the bits read): IN1 bits 0-1, IN2 bits 1-3.
	DSW1, DSW2 byte

	ppi [2]ppi

	nmiEnable  bool
	nmiPending bool
	soundCmd   byte
	soundCtl   byte
	soundIRQ   bool
	Filter     uint16
	Mute       bool

	// video latches
	StarsOn  bool
	BlueOn   bool
	FlipX    bool
	FlipY    bool
	starTick float64 // the 555 that blinks the stars
	StarBlnk int

	protState  uint32
	protResult byte

	snd sound

	Hook    func(pc uint16)
	OnSound func(cmd byte)
	Frames  uint64

	frameMain  uint64
	frameSound float64
}

// Default DIP switches: 3 lives, coinage A 1/1 B 2/1 C 1/1, upright.
const (
	DefaultDSW1 = 0x00
	DefaultDSW2 = 0x00
)

// New builds the board around a ROM set and powers it on.
func New(r *assets.ROMs) *Board {
	b := &Board{ROM: r, DSW1: DefaultDSW1, DSW2: DefaultDSW2}
	b.In0, b.In1, b.In2 = 0xff, 0xff, 0xff
	b.Main = &z80.CPU{Bus: mainBus{b}}
	b.Sound = &z80.CPU{Bus: soundBus{b}}
	b.AY[0], b.AY[1] = ay8910.New(), ay8910.New()
	b.AY[0].PortARead = func() byte { return b.soundCmd }
	b.AY[0].PortBRead = b.soundTimer
	b.ppi[0].read = [3]func() byte{
		func() byte { return b.In0 },
		func() byte { return b.In1&0xfc | b.DSW1&0x03 },
		func() byte {
			v := b.In2&0xf1 | b.DSW2&0x0e
			// the protection's extra bits (0x20, 0x80) follow its result's top bit
			v &^= 0xa0
			if b.protResult&0x80 != 0 {
				v |= 0xa0
			}
			return v
		},
	}
	b.ppi[1].read[2] = func() byte { return b.protResult }
	b.ppi[1].written = [3]func(byte){
		func(v byte) {
			b.soundCmd = v
			if b.OnSound != nil {
				b.OnSound(v)
			}
		},
		b.soundControl,
		b.protection,
	}
	b.snd.init()
	b.Reset()
	return b
}

// Reset is the PCB reset: both CPUs and the I/O chips restart; RAM keeps
// its contents.
func (b *Board) Reset() {
	b.Main.Reset()
	b.Sound.Reset()
	b.ppi[0].reset()
	b.ppi[1].reset()
	b.nmiEnable, b.nmiPending = false, false
	b.soundIRQ = false
	b.soundCtl = 0
	b.Mute = false
	b.frameMain, b.frameSound = b.Main.Cycles, float64(b.Sound.Cycles)
}

// PowerOn clears every RAM as well.
func (b *Board) PowerOn() {
	b.RAM = [0x800]byte{}
	b.VideoRAM = [0x400]byte{}
	b.ObjRAM = [0x100]byte{}
	b.SoundRAM = [0x400]byte{}
	b.Reset()
}

// soundControl is the second 8255's port B: a falling edge on bit 3 raises
// the sound CPU's interrupt (cleared when taken); bit 4 mutes the sound.
func (b *Board) soundControl(v byte) {
	old := b.soundCtl
	b.soundCtl = v
	if old&0x08 != 0 && v&0x08 == 0 {
		b.soundIRQ = true
	}
	b.Mute = v&0x10 != 0
}

// protection is the PAL at 6J on the second 8255's port C: the game writes
// nibbles and reads an answer in the upper half (MAME's theend_protection).
func (b *Board) protection(v byte) {
	b.protState = b.protState<<4 | uint32(v&0x0f)
	num1 := int(b.protState>>8) & 0x0f
	num2 := int(b.protState>>4) & 0x0f
	switch b.protState & 0x0f {
	case 0x6:
		b.protResult ^= 0x80
	case 0x9:
		b.protResult = byte(min(num1+1, 0xf) << 4)
	case 0xb:
		b.protResult = byte(max(num2-num1, 0) << 4)
	case 0xa:
		b.protResult = 0x00
	case 0xf:
		b.protResult = byte(max(num1-num2, 0) << 4)
	}
}

// soundTimer is the sound board's divider chain, read on AY 1 port B.
func (b *Board) soundTimer() byte {
	const period = 16 * 16 * 2 * 8 * 5 * 2
	c := (b.Sound.Cycles * 8) % period
	hi := byte(0)
	if c >= period/2 {
		hi = 1
		c -= period / 2
	}
	bit := func(n uint) byte { return byte(c>>n) & 1 }
	return hi<<7 | bit(14)<<6 | bit(13)<<5 | bit(11)<<4 | 0x0e
}

// RunFrame runs one video frame (264 lines), the sound board alongside.
func (b *Board) RunFrame() {
	start := b.frameMain
	sStart := b.frameSound
	for line := 0; line < LinesPerFrm; line++ {
		if line == vblankLine && b.nmiEnable {
			b.Main.NMI()
		}
		target := start + uint64(line+1)*CyclesPerLn
		for b.Main.Cycles < target {
			if b.Hook != nil {
				b.Hook(b.Main.PC)
			}
			b.Main.Step()
		}
		st := uint64(sStart + float64(line+1)*soundPerLine)
		for b.Sound.Cycles < st {
			before := b.Sound.Cycles
			if b.soundIRQ && b.Sound.IRQ(0xff) {
				b.soundIRQ = false
			}
			b.Sound.Step()
			b.snd.run(b, int(b.Sound.Cycles-before))
		}
	}
	b.frameMain = start + LinesPerFrm*CyclesPerLn
	b.frameSound = sStart + float64(LinesPerFrm)*soundPerLine
	// the 555 that blinks the stars: Ra 100k, Rb 10k, C 10 uF
	b.starTick += 1 / FrameHz
	const blink = 0.693 * (100e3 + 2*10e3) * 10e-6
	for b.starTick >= blink {
		b.starTick -= blink
		b.StarBlnk++
	}
	b.Frames++
}

// ---- main CPU bus ---------------------------------------------------------

type mainBus struct{ b *Board }

func (m mainBus) Read(a uint16) uint8 {
	b := m.b
	switch {
	case a < 0x4000:
		return b.ROM.Main[a]
	case a < 0x4800:
		return b.RAM[a&0x7ff]
	case a < 0x5000:
		return b.VideoRAM[a&0x3ff]
	case a < 0x5800:
		return b.ObjRAM[a&0xff]
	case a >= 0x7000 && a < 0x7800:
		return 0xff // watchdog
	case a >= 0x8000:
		v := byte(0xff)
		if a&0x0100 != 0 {
			v &= b.ppi[0].Read(int(a & 3))
		}
		if a&0x0200 != 0 {
			v &= b.ppi[1].Read(int(a & 3))
		}
		return v
	}
	return 0xff
}

func (m mainBus) Write(a uint16, v uint8) {
	b := m.b
	switch {
	case a < 0x4000:
	case a < 0x4800:
		b.RAM[a&0x7ff] = v
	case a < 0x5000:
		b.VideoRAM[a&0x3ff] = v
	case a < 0x5800:
		b.ObjRAM[a&0xff] = v
	case a >= 0x6800 && a < 0x7000:
		on := v&1 != 0
		switch a & 7 {
		case 1:
			b.nmiEnable = on
		case 3:
			b.BlueOn = on
		case 4:
			b.StarsOn = on
		case 6:
			b.FlipX = on
		case 7:
			b.FlipY = on
		}
	case a >= 0x8000:
		if a&0x0100 != 0 {
			b.ppi[0].Write(int(a&3), v)
		}
		if a&0x0200 != 0 {
			b.ppi[1].Write(int(a&3), v)
		}
	}
}

func (m mainBus) In(uint16) uint8   { return 0xff }
func (m mainBus) Out(uint16, uint8) {}

// ---- sound CPU bus ---------------------------------------------------------

type soundBus struct{ b *Board }

func (s soundBus) Read(a uint16) uint8 {
	b := s.b
	switch {
	case a < 0x2000:
		return b.ROM.Sound[a]
	case a >= 0x8000 && a&0x9000 == 0x8000:
		return b.SoundRAM[a&0x3ff]
	}
	return 0xff
}

func (s soundBus) Write(a uint16, v uint8) {
	b := s.b
	switch {
	case a >= 0x8000 && a&0x9000 == 0x8000:
		b.SoundRAM[a&0x3ff] = v
	case a >= 0x8000 && a&0x9000 == 0x9000:
		b.snd.sync(b)
		b.Filter = a & 0x0fff
	}
}

// In reads the AYs: either or both by address bits 5 (AY 2) and 7 (AY 1).
func (s soundBus) In(port uint16) uint8 {
	b := s.b
	v := byte(0xff)
	if port&0x20 != 0 {
		v &= b.AY[1].Read()
	}
	if port&0x80 != 0 {
		v &= b.AY[0].Read()
	}
	return v
}

// Out writes the AYs: bit 4 / 5 address / data of AY 2, bit 6 / 7 of AY 1.
func (s soundBus) Out(port uint16, v uint8) {
	b := s.b
	b.snd.sync(b)
	if port&0x10 != 0 {
		b.AY[1].Address(v)
	} else if port&0x20 != 0 {
		b.AY[1].Write(v)
	}
	if port&0x40 != 0 {
		b.AY[0].Address(v)
	} else if port&0x80 != 0 {
		b.AY[0].Write(v)
	}
}
