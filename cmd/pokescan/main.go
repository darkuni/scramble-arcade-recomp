// pokescan finds RAM bytes that change part of the screen: for each
// candidate address it plays to a frame, writes a value there, runs on and
// compares a region of the upright HUD picture with an untouched run.
// pokescan zip frame value y0 y1 [settle]
package main

import (
	"bytes"
	"fmt"
	"image"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/scramble-arcade-recomp/internal/assets"
	"github.com/darkuni/scramble-arcade-recomp/internal/board"
)

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	at, _ := strconv.Atoi(os.Args[2])
	val, _ := strconv.ParseUint(os.Args[3], 16, 8)
	y0, _ := strconv.Atoi(os.Args[4])
	y1, _ := strconv.Atoi(os.Args[5])
	settle := 30
	if len(os.Args) > 6 {
		settle, _ = strconv.Atoi(os.Args[6])
	}
	g := board.NewGfx(r.Gfx[:], r.PROM[:])
	run := func(addr int) ([]byte, []byte) {
		b := board.New(r)
		for f := 0; f < at+settle; f++ {
			b.In0, b.In1, b.In2 = 0xff, 0xff, 0xff
			switch {
			case f >= 200 && f < 204:
				b.In0 &^= board.In0Coin1
			case f >= 230 && f < 234:
				b.In1 &^= board.In1Start1
			}
			if f == at && addr >= 0 {
				b.RAM[addr] = byte(val)
			}
			b.RunFrame()
			b.DrainSamples()
		}
		raw := image.NewRGBA(image.Rect(0, 0, board.RawW, board.RawH))
		up := image.NewRGBA(image.Rect(0, 0, board.ScreenW, board.ScreenH))
		b.RenderHUD(g, raw)
		board.Rotate(raw, up)
		return up.Pix[up.PixOffset(0, y0):up.PixOffset(0, y1)], append([]byte(nil), b.RAM[:]...)
	}
	base, ram := run(-1)
	for a := 0; a < len(ram); a++ {
		if ram[a] == byte(val) {
			continue
		}
		pic, _ := run(a)
		if !bytes.Equal(pic, base) {
			fmt.Printf("%03x (was %02x)\n", a, ram[a])
		}
	}
}
