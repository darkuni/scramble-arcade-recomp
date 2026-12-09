package board

import (
	"image"
	"image/color"
)

// The picture: a 32 x 32 map of 8 x 8 tiles whose columns scroll one by one,
// eight 16 x 16 sprites, the shells and the star field, on a 256 x 256 raster
// of which lines 16..239 are shown. The monitor is turned 90 degrees, so the
// player sees it 224 wide and 256 tall.
const (
	RawW    = 256
	RawH    = 224
	ScreenW = RawH
	ScreenH = RawW
	firstLn = 16
)

const starPeriod = 1<<17 - 1

// Gfx is the decoded graphics and colours.
type Gfx struct {
	Tiles   [256][64]byte // 2-bit pixels
	Sprites [64][256]byte
	Palette [32]color.RGBA
	Stars   []byte // the star generator's LFSR, one entry per clock
	StarRGB [64]color.RGBA
}

func bit(r []byte, n int) byte { return r[n>>3] >> (7 - uint(n&7)) & 1 }

// decode reads Galaxian-layout graphics: two planes, one in each half of
// the region, the first half being the high bit.
func decode(r []byte, size int) [][]byte {
	half := len(r) * 8 / 2
	var xo, yo []int
	for i := 0; i < 8; i++ {
		xo = append(xo, i)
		yo = append(yo, i*8)
	}
	if size == 16 {
		for i := 0; i < 8; i++ {
			xo = append(xo, 64+i)
			yo = append(yo, 128+i*8)
		}
	}
	inc := size * size
	out := make([][]byte, half/inc)
	for c := range out {
		px := make([]byte, inc)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				n := c*inc + yo[y] + xo[x]
				px[y*size+x] = bit(r, n)<<1 | bit(r, half+n)
			}
		}
		out[c] = px
	}
	return out
}

// weights is MAME's compute_resistor_weights for an output that sinks into
// 470 ohm: each resistor's share with the rest of the network as its load,
// scaled so the brightest channel tops out at 224 (head room for the stars
// and shells, which sit in parallel).
func weights(rs []float64) []float64 {
	w := make([]float64, len(rs))
	for i := range rs {
		g := 1 / 470.0
		for j, r := range rs {
			if j != i {
				g += 1 / r
			}
		}
		r0 := 1 / g
		w[i] = r0 / (r0 + rs[i])
	}
	return w
}

// NewGfx decodes the graphics ROMs, the colour PROM and the star generator.
func NewGfx(gfx, prom []byte) *Gfx {
	g := &Gfx{}
	for i, t := range decode(gfx, 8) {
		copy(g.Tiles[i][:], t)
	}
	for i, s := range decode(gfx, 16) {
		copy(g.Sprites[i][:], s)
	}
	rg := weights([]float64{1000, 470, 220})
	bl := weights([]float64{470, 220})
	scale := 224 / (rg[0] + rg[1] + rg[2])
	for i := 0; i < 32; i++ {
		v := prom[i]
		b := func(n uint) float64 { return float64(v >> n & 1) }
		r := scale * (rg[0]*b(0) + rg[1]*b(1) + rg[2]*b(2))
		gr := scale * (rg[0]*b(3) + rg[1]*b(4) + rg[2]*b(5))
		bb := scale * (bl[0]*b(6) + bl[1]*b(7))
		g.Palette[i] = color.RGBA{uint8(r + 0.5), uint8(gr + 0.5), uint8(bb + 0.5), 255}
	}
	// stars: a 17-bit LFSR clocked twice a pixel; lit where the top 8 bits
	// are set and bit 0 clear, coloured by the 6 bits under the top 8
	g.Stars = make([]byte, starPeriod)
	sr := uint32(0)
	for i := range g.Stars {
		on := byte(0)
		if sr&0x1fe01 == 0x1fe00 {
			on = 0x80
		}
		g.Stars[i] = byte(^sr&0x1f8)>>3 | on
		sr = sr>>1 | ((sr>>12^^sr)&1)<<16
	}
	const minv, midv, maxv = 224 * 130 / 150, 224 * 130 / 100, 224 * 130 / 60
	level := [4]uint8{0, minv, uint8(minv + (255-minv)*(midv-minv)/(maxv-minv)), 255}
	for i := 0; i < 64; i++ {
		c := func(lo, hi uint) uint8 { return level[(i>>hi&1)<<1|i>>lo&1] }
		g.StarRGB[i] = color.RGBA{c(5, 4), c(3, 2), c(1, 0), 255}
	}
	return g
}

func put(dst *image.RGBA, x, y int, c color.RGBA) {
	if x < 0 || x >= RawW || y < 0 || y >= RawH {
		return
	}
	o := dst.PixOffset(x, y)
	dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = c.R, c.G, c.B, 255
}

var (
	blue   = color.RGBA{0, 0, 0x56, 255}
	black  = color.RGBA{0, 0, 0, 255}
	yellow = color.RGBA{0xff, 0xff, 0, 255}
)

// Render draws the frame into dst (RawW x RawH, unrotated).
func (b *Board) Render(g *Gfx, dst *image.RGBA) { b.render(g, dst, false) }

// RenderHUD draws the frame without sprites (and anything else that moves
// over the read-outs), for lifting the HUD into the side bars.
func (b *Board) RenderHUD(g *Gfx, dst *image.RGBA) { b.render(g, dst, true) }

func (b *Board) render(g *Gfx, dst *image.RGBA, hud bool) {
	bg := black
	if b.BlueOn {
		bg = blue
	}
	mask := [4]byte{0x20, 0x08, 0xff, 0xff}[b.StarBlnk&3]
	for y := 0; y < RawH; y++ {
		line := y + firstLn
		o := dst.PixOffset(0, y)
		for x := 0; x < RawW; x++ {
			p := dst.Pix[o+4*x : o+4*x+4 : o+4*x+4]
			p[0], p[1], p[2], p[3] = bg.R, bg.G, bg.B, 255
		}
		if !hud && b.StarsOn && (b.StarBlnk&3 != 2 || line&2 != 0) {
			offs := line * 512
			for x := 0; x < RawW; x++ {
				if (line^x>>3)&1 == 0 {
					offs += 2
					continue
				}
				// two LFSR clocks a pixel: the first covers a third of it,
				// the second two thirds
				s1, s2 := g.Stars[offs%starPeriod], g.Stars[(offs+1)%starPeriod]
				offs += 2
				if s2&0x80 != 0 && s2&mask != 0 {
					put(dst, x, y, g.StarRGB[s2&0x3f])
				} else if s1&0x80 != 0 && s1&mask != 0 {
					put(dst, x, y, g.StarRGB[s1&0x3f])
				}
			}
		}
		// tiles: each column scrolls vertically on its own
		for col := 0; col < 32; col++ {
			scroll := int(b.ObjRAM[col*2])
			pal := int(b.ObjRAM[col*2+1]&7) * 4
			ty := (line + scroll) & 0xff
			t := &g.Tiles[b.VideoRAM[(ty>>3)*32+col]]
			row := (ty & 7) * 8
			for x := 0; x < 8; x++ {
				if pen := t[row+x]; pen != 0 {
					c := g.Palette[pal+int(pen)]
					q := dst.Pix[o+4*(col*8+x):]
					q[0], q[1], q[2] = c.R, c.G, c.B
				}
			}
		}
	}
	if hud {
		return
	}
	// sprites, lowest number on top; the first 16 pixels are clipped in the
	// line buffer (17 with the sprite layer's one-pixel offset)
	for n := 7; n >= 0; n-- {
		s := b.ObjRAM[0x40+n*4 : 0x44+n*4]
		adj := byte(0)
		if n < 3 {
			adj = 1
		}
		sy := int(byte(240 - (s[0] - adj)))
		code := int(s[1] & 0x3f)
		fx, fy := s[1]&0x40 != 0, s[1]&0x80 != 0
		pal := int(s[2]&7) * 4
		sx := int(byte(s[3] + 1))
		spr := &g.Sprites[code]
		for y := 0; y < 16; y++ {
			py := sy + y - firstLn
			if py < 0 || py >= RawH {
				continue
			}
			ty := y
			if fy {
				ty = 15 - y
			}
			for x := 0; x < 16; x++ {
				px := sx + x
				if px < 17 || px >= RawW {
					continue
				}
				tx := x
				if fx {
					tx = 15 - x
				}
				if pen := spr[ty*16+tx]; pen != 0 {
					put(dst, px, py, g.Palette[pal+int(pen)])
				}
			}
		}
	}
	// shells: entries 0-2 match the line before, 3-7 the line itself; one
	// shell a line, two yellow pixels
	base := b.ObjRAM[0x60:0x80]
	for y := 0; y < RawH; y++ {
		line := y + firstLn
		shell := -1
		for w := 0; w < 3; w++ {
			if byte(base[w*4+1]+byte(line-1)) == 0xff {
				shell = w
			}
		}
		for w := 3; w < 8; w++ {
			if byte(base[w*4+1]+byte(line)) == 0xff {
				shell = w
			}
		}
		if shell >= 0 {
			x := 255 - int(base[shell*4+3]) - 4
			put(dst, x-1, y, yellow)
			put(dst, x-2, y, yellow)
		}
	}
}

// Rotate turns the raw frame the way the monitor shows it (90 degrees
// clockwise): src is RawW x RawH, dst ScreenW x ScreenH.
func Rotate(src, dst *image.RGBA) {
	for y := 0; y < ScreenH; y++ {
		for x := 0; x < ScreenW; x++ {
			so := src.PixOffset(y, RawH-1-x)
			do := dst.PixOffset(x, y)
			copy(dst.Pix[do:do+4], src.Pix[so:so+4])
		}
	}
}
