// Package stats is Scramble+: it watches the game and keeps statistics for
// the widescreen side bars (this game and all time).
package stats

import (
	"encoding/json"
	"os"

	"github.com/darkuni/scramble-arcade-recomp/internal/board"
)

// RAM the tracker reads (offsets into work RAM at 0x4000).
const (
	ramGame   = 0x006 // 1 from a paid start to the next attract, 0 otherwise
	ramFlying = 0x019 // 1 while a ship is in the air (demo flights too)
	ramScore  = 0x0a2 // player 1 score, 3 bytes BCD, low byte first
	soundLsr  = 0x06  // the sound command for a laser shot
	soundBomb = 0x02  // the sound command for a bomb drop
	// Score comes in tens for distance flown; a jump of 50 or more in one
	// frame is something shot down or bombed.
	targetMin = 50
)

// Counts are totals for this game or for all time.
type Counts struct {
	Games       int
	Lasers      int
	Bombs       int
	Targets     int
	ShipsLost   int
	BestScore   int
	BestTargets int // most targets in one game
}

// Tracker follows the game.
type Tracker struct {
	b      *board.Board
	Active bool // a real (not attract-mode) game is running
	Game   Counts
	Life   Counts
	Score  int
	Dirty  bool // Life changed and should be saved
	flying bool
}

// New makes a tracker.
func New() *Tracker { return &Tracker{} }

// Attach hooks the tracker onto a board (again after a new board).
func (t *Tracker) Attach(b *board.Board) {
	t.b = b
	b.OnSound = t.onSound
}

func (t *Tracker) onSound(cmd byte) {
	if !t.Active {
		return
	}
	switch cmd {
	case soundLsr:
		t.Game.Lasers++
		t.Life.Lasers++
	case soundBomb:
		t.Game.Bombs++
		t.Life.Bombs++
	default:
		return
	}
	t.Dirty = true
}

func bcd(b byte) int { return int(b>>4)*10 + int(b&15) }

// Frame updates the tracker once per frame.
func (t *Tracker) Frame() {
	if t.b == nil {
		return
	}
	r := &t.b.RAM
	playing := r[ramGame] == 1
	if playing && !t.Active {
		t.Game = Counts{}
		t.Score = 0
		t.flying = false
		t.Life.Games++
		t.Dirty = true
	}
	t.Active = playing
	if !playing {
		return
	}
	score := bcd(r[ramScore+2])*10000 + bcd(r[ramScore+1])*100 + bcd(r[ramScore])
	if d := score - t.Score; d >= targetMin && d < 10000 {
		t.Game.Targets++
		t.Life.Targets++
		t.Dirty = true
		if t.Game.Targets > t.Life.BestTargets {
			t.Life.BestTargets = t.Game.Targets
		}
	}
	t.Score = score
	flying := r[ramFlying] == 1
	if t.flying && !flying {
		t.Game.ShipsLost++
		t.Life.ShipsLost++
		t.Dirty = true
	}
	t.flying = flying
	if t.Score > t.Game.BestScore {
		t.Game.BestScore = t.Score
	}
	if t.Score > t.Life.BestScore {
		t.Life.BestScore = t.Score
		t.Dirty = true
	}
}

// HitRate is targets per shot (lasers and bombs), per mille.
func HitRate(c Counts) int {
	if s := c.Lasers + c.Bombs; s > 0 {
		return min(1000, c.Targets*1000/s)
	}
	return 0
}

// Save writes the all-time counts.
func (t *Tracker) Save(file string) error {
	d, err := json.MarshalIndent(t.Life, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file, d, 0o644); err != nil {
		return err
	}
	t.Dirty = false
	return nil
}

// Load reads the all-time counts.
func (t *Tracker) Load(file string) {
	if d, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(d, &t.Life)
	}
}
