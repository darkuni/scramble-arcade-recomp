package cabinet

import (
	"github.com/darkuni/scramble-arcade-recomp/internal/achieve"
	"github.com/darkuni/scramble-arcade-recomp/internal/board"
)

// RetroAchievements has no arcade Scramble set; this one follows the shape
// of its Vectrex Scramble set (loops, and reaching stages without dying),
// with arcade score goals, on default settings.
const achievementGame = "scramble"

var achievementList = []achieve.Def{
	{ID: 1, Title: "There and Back Again I", Desc: "Destroy the enemy base once and complete the first loop", Points: 10, Kind: "progression"},
	{ID: 2, Title: "There and Back Again II", Desc: "Destroy the enemy base twice", Points: 25},
	{ID: 3, Title: "There and Back Again III", Desc: "Destroy the enemy base three times", Points: 50},
	{ID: 4, Title: "Bonus Ships Are Overrated", Desc: "Reach stage 3 without dying", Points: 10},
	{ID: 5, Title: "Keep Calm and Dodge Fireballs", Desc: "Reach stage 4 without dying", Points: 10},
	{ID: 6, Title: "Nothing Can Stop Me", Desc: "Reach the base without dying", Points: 25},
	{ID: 7, Title: "Cave Diver", Desc: "Reach stage 2", Points: 3, Kind: "progression"},
	{ID: 8, Title: "City Limits", Desc: "Reach stage 4", Points: 5, Kind: "progression"},
	{ID: 9, Title: "Into the Maze", Desc: "Reach stage 5", Points: 5, Kind: "progression"},
	{ID: 10, Title: "Scramble Ace", Desc: "Score 20,000 points", Points: 5},
	{ID: 11, Title: "Scramble Hero", Desc: "Score 50,000 points", Points: 10},
	{ID: 12, Title: "Scramble Legend", Desc: "Score 100,000 points", Points: 25},
}

const ramLives = 0x108 // reserve ships

type achRun struct {
	frames int
	lives  int
	died   bool
	stage  int
	loops  int
}

// stockDIPs: the lives switches at the factory setting (coinage and
// cabinet don't change the game).
func (a *Cabinet) stockDIPs() (bool, string) {
	if a.b.DSW1&0x03 != board.DefaultDSW1&0x03 {
		return false, "ACHIEVEMENTS NEED FACTORY DIP SWITCHES"
	}
	return true, ""
}

// stage reads the stage bar at the top of the screen: the box drawn in the
// red "you are here" tile (0x82), with every box after it the empty purple
// tile (0x6f). 0 when the bar isn't showing that pattern (between lives,
// game over and high-score text all draw over that row).
func (a *Cabinet) stage() int {
	const col, empty, here = 4, 0x6f, 0x82
	scroll := int(a.b.ObjRAM[col*2])
	st := 0
	for k := 0; k < 6; k++ {
		x := 32 + 32*k // upright x of the box's middle
		line := (board.RawH - 1 - x) + 16
		code := a.b.VideoRAM[((line+scroll)&0xff)>>3*32+col]
		switch {
		case code == here:
			st = k + 1
		case code == empty:
		case st != 0:
			return 0 // something other than bar after the marker
		}
	}
	return st
}

func (a *Cabinet) checkAchievements() {
	lives := int(a.b.RAM[ramLives])
	st := a.stage()
	if a.run.frames == 0 {
		a.run = achRun{lives: lives, stage: st}
	}
	a.run.frames++
	if lives < a.run.lives {
		a.run.died = true
	}
	a.run.lives = lives
	if st == 0 {
		return
	}
	if a.run.stage == 6 && st == 1 { // the base fell: next loop
		a.run.loops++
	}
	a.run.stage = st
	switch {
	case a.run.loops >= 3:
		a.ach.Unlock(3)
		fallthrough
	case a.run.loops >= 2:
		a.ach.Unlock(2)
		fallthrough
	case a.run.loops >= 1:
		a.ach.Unlock(1)
	}
	if a.run.loops == 0 {
		if st >= 2 {
			a.ach.Unlock(7)
		}
		if st >= 4 {
			a.ach.Unlock(8)
		}
		if st >= 5 {
			a.ach.Unlock(9)
		}
		if !a.run.died {
			if st >= 3 {
				a.ach.Unlock(4)
			}
			if st >= 4 {
				a.ach.Unlock(5)
			}
			if st >= 6 {
				a.ach.Unlock(6)
			}
		}
	}
	switch s := a.tr.Score; {
	case s >= 100000:
		a.ach.Unlock(12)
		fallthrough
	case s >= 50000:
		a.ach.Unlock(11)
		fallthrough
	case s >= 20000:
		a.ach.Unlock(10)
	}
}
