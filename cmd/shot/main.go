// shot runs Scramble headless and saves the picture as PNGs, for checking
// the port without a window: shot scramble.zip out-prefix frame [frame...]
// SHOT_COIN=frame inserts a coin and starts; SHOT_WAV=file saves the sound.
package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/scramble-arcade-recomp/internal/assets"
	"github.com/darkuni/scramble-arcade-recomp/internal/board"
	"github.com/darkuni/scramble-arcade-recomp/internal/stats"
	"github.com/darkuni/scramble-arcade-recomp/internal/video"
)

func main() {
	if len(os.Args) < 4 {
		log.Fatal("usage: shot scramble.zip out-prefix frame...")
	}
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(r)
	g := board.NewGfx(r.Gfx[:], r.PROM[:])
	raw := image.NewRGBA(image.Rect(0, 0, board.RawW, board.RawH))
	rot := image.NewRGBA(image.Rect(0, 0, board.ScreenW, board.ScreenH))
	coin, _ := strconv.Atoi(os.Getenv("SHOT_COIN"))
	tr := stats.New()
	tr.Attach(b)
	land := image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH))
	var wav []float32
	var peak float32
	frame := 0
	for _, a := range os.Args[3:] {
		want, _ := strconv.Atoi(a)
		for ; frame < want; frame++ {
			b.In0, b.In1, b.In2 = 0xff, 0xff, 0xff
			if coin > 0 {
				switch {
				case frame >= coin && frame < coin+4:
					b.In0 &^= board.In0Coin1
				case frame >= coin+30 && frame < coin+34:
					b.In1 &^= board.In1Start1
				}
				if frame > coin+60 {
					if frame%16 < 3 {
						b.In0 &^= board.In0Fire1
					}
					if frame%50 < 3 {
						b.In0 &^= board.In0Fire2
					}
					if frame%200 < 100 {
						b.In2 &^= board.In2Up
					} else {
						b.In2 &^= board.In2Down
					}
				}
			}
			b.RunFrame()
			tr.Frame()
			s := b.DrainSamples()
			if os.Getenv("SHOT_WAV") != "" {
				wav = append(wav, s...)
			}
			for _, v := range s {
				if v > peak {
					peak = v
				}
			}
		}
		b.Render(g, raw)
		board.Rotate(raw, rot)
		hud := image.NewRGBA(rot.Bounds())
		b.RenderHUD(g, raw)
		board.Rotate(raw, hud)
		b.Render(g, raw)
		video.Landscape(land, rot, hud)
		stats.DrawPanels(land, tr)
		name := fmt.Sprintf("%s%05d.png", os.Args[2], frame)
		f, err := os.Create(name)
		if err != nil {
			log.Fatal(err)
		}
		png.Encode(f, land)
		f.Close()
		fmt.Println(name, "peak", peak, "pc", fmt.Sprintf("%04x", b.Main.PC))
	}
	if p := os.Getenv("SHOT_WAV"); p != "" {
		f, _ := os.Create(p)
		n := len(wav)
		hdr := []any{[4]byte{'R', 'I', 'F', 'F'}, uint32(36 + n*2), [4]byte{'W', 'A', 'V', 'E'},
			[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(2), uint32(board.SampleRate),
			uint32(board.SampleRate * 4), uint16(4), uint16(16), [4]byte{'d', 'a', 't', 'a'}, uint32(n * 2)}
		for _, h := range hdr {
			binary.Write(f, binary.LittleEndian, h)
		}
		for _, v := range wav {
			binary.Write(f, binary.LittleEndian, int16(max(-1, min(1, v))*32767))
		}
		f.Close()
	}
}
