// probe runs a scripted game and dumps RAM snapshots, for finding the
// stats addresses.
package main

import (
	"fmt"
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
	b := board.New(r)
	coin := 200
	if os.Getenv("NOCOIN") != "" {
		coin = 1 << 30
	}
	var marks []int
	for _, a := range os.Args[2:] {
		n, _ := strconv.Atoi(a)
		marks = append(marks, n)
	}
	cmds := map[byte]int{}
	b.OnSound = func(c byte) { cmds[c]++ }
	frame := 0
	for _, want := range marks {
		for ; frame < want; frame++ {
			b.In0, b.In1, b.In2 = 0xff, 0xff, 0xff
			switch {
			case frame >= coin && frame < coin+4:
				b.In0 &^= board.In0Coin1
			case frame >= coin+30 && frame < coin+34:
				b.In1 &^= board.In1Start1
			}
			if frame > coin+60 {
				if os.Getenv("NOLASER") == "" && frame%16 < 3 {
					b.In0 &^= board.In0Fire1
				}
				if os.Getenv("NOBOMB") == "" && frame%50 < 3 {
					b.In0 &^= board.In0Fire2
				}
				if frame%200 < 100 {
					b.In2 &^= board.In2Up
				} else {
					b.In2 &^= board.In2Down
				}
			}
			if os.Getenv("INF") != "" && frame > 300 { b.RAM[0x108] = 3 }
			b.RunFrame()
		}
		fmt.Printf("F%d ", frame)
		for i := 0; i < 0x800; i++ {
			fmt.Printf("%02x", b.RAM[i])
		}
		fmt.Println()
	}
	fmt.Fprintln(os.Stderr, cmds)
}
