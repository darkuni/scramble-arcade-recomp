package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/scramble-arcade-recomp/internal/achieve"
	"github.com/darkuni/scramble-arcade-recomp/internal/assets"
	"github.com/darkuni/scramble-arcade-recomp/internal/board"
	"github.com/darkuni/scramble-arcade-recomp/internal/stats"
)

// TestAchievementsPlay runs a scripted game (lives held) and
// lists what unlocks, and when. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	a := &Cabinet{b: b, tr: stats.New()}
	a.tr.Attach(b)
	a.ach = achieve.New(achievementGame, achievementList, nil)
	lastSt := 0
	lastLives := byte(0)
	for f := 0; f < 40000; f++ {
		b.In0, b.In1, b.In2 = 0xff, 0xff, 0xff
		switch {
		case f >= 200 && f < 204:
			b.In0 &^= board.In0Coin1
		case f >= 230 && f < 234:
			b.In1 &^= board.In1Start1
		}
		if f > 260 {
			if f%16 < 3 {
				b.In0 &^= board.In0Fire1
			}
			if f%50 < 3 {
				b.In0 &^= board.In0Fire2
			}
			switch os.Getenv("PATTERN") {
			case "up":
				b.In2 &^= board.In2Up
			default:
				if f%40 < 20 {
					b.In2 &^= board.In2Up
				} else if f%40 < 38 {
					b.In2 &^= board.In2Down
				}
			}
		}
		if f < 38000 && os.Getenv("NOHOLD") == "" {
			b.RAM[0x108] = 3
			b.RAM[0x105] = 0xfc // fuel
		}
		b.RunFrame()
		b.DrainSamples()
		a.tr.Frame()
		if os.Getenv("NOHOLD") != "" && b.RAM[0x108] != lastLives {
			t.Logf("f%d lives %d", f, b.RAM[0x108])
			lastLives = b.RAM[0x108]
		}
		if os.Getenv("STAGELOG") != "" {
			if st := a.stage(); st != lastSt {
				const col = 4
				scroll := int(b.ObjRAM[col*2])
				codes := []int{}
				for k := 0; k < 6; k++ {
					line := (board.RawH - 1 - (32 + 32*k)) + 16
					codes = append(codes, int(b.VideoRAM[((line+scroll)&0xff)>>3*32+col]))
				}
				t.Logf("f%d stage %d->%d scroll %02x codes %02x ram %x", f, lastSt, st, scroll, codes, b.RAM[0:0x40])
				lastSt = st
			}
		}
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d score %6d: %s", f, a.tr.Score, d.Title)
			}
		}
	}
	g, n, gp, np := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", g, n, gp, np)
}
