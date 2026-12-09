// Package video lays Scramble's picture out for the window: the original
// upright screen, or the widescreen layout that moves the read-outs from the
// top and bottom of the tube into the side bars, with the Scramble+ stats.
package video

import (
	"image"
	"image/color"
)

// Upright picture: 224 wide, 256 tall (the monitor is turned on its side).
const (
	ScreenW = 224
	ScreenH = 256
)

// Widescreen: the 224 x 200 play field (upright rows 40..239, below the
// stage bar and above the fuel gauge) in the middle of a 384 x 216 (16:9)
// canvas, with an 80 pixel bar either side.
const (
	LandW    = 384
	LandH    = 216
	SideW    = 80
	FieldTop = 40
	FieldH   = 200
	FieldY   = 8
	RightX   = SideW + ScreenW
)

// HUD pieces of the upright picture.
var (
	HudP1    = Rect{0, 0, 72, 16}    // 1UP and score
	HudHigh  = Rect{72, 0, 80, 16}   // HIGH SCORE
	HudP2    = Rect{152, 0, 72, 16}  // 2UP and score
	HudFuel  = Rect{24, 240, 36, 8}  // the word FUEL
	HudGauge = Rect{64, 240, 128, 8} // the fuel gauge
	HudLives = Rect{0, 248, 80, 8}   // reserve ships
	HudFlags = Rect{144, 248, 80, 8} // loops completed
)

// The stage bar: six 32 x 16 boxes from (16, 24).
const stageX, stageY = 16, 24

// Top and bottom of the free space in each bar, for the stats.
const (
	LeftTop, LeftBottom   = 26, LandH - 54
	RightTop, RightBottom = 46, LandH - 6*16 - 18
)

// Landscape builds the widescreen picture. hud is the upright picture
// without sprites, shells or stars, which the read-outs are lifted from.
func Landscape(dst, up, hud *image.RGBA) {
	frame(dst, up)
	l1, r0 := SideW-1, RightX+1
	clipBlit(dst, hud, HudP1, 0, 4, 0, l1)
	// fuel: the word, then the gauge at half width
	clipBlit(dst, hud, HudFuel, 4, LandH-50, 0, l1)
	for y := 0; y < HudGauge.H; y++ {
		for x := 0; x < HudGauge.W/2; x++ {
			dst.SetRGBA(6+x, LandH-41+y, hud.RGBAAt(HudGauge.X+2*x, HudGauge.Y+y))
		}
	}
	clipBlit(dst, hud, HudLives, 2, LandH-30, 0, l1)
	clipBlit(dst, hud, HudHigh, RightX+1, 4, r0, LandW)
	clipBlit(dst, hud, HudP2, RightX-6, 24, r0, LandW)
	clipBlit(dst, hud, HudFlags, RightX+1, LandH-6*16-14, r0, LandW)
	// the stage bar, stood on end: 1ST at the top, BASE at the bottom
	for k := 0; k < 6; k++ {
		Blit(dst, hud, Rect{stageX + 32*k, stageY, 32, 16}, RightX+(SideW-32)/2, LandH-6*16-4+16*k)
	}
	dividers(dst)
}

// Rect is a rectangle in pixels.
type Rect struct{ X, Y, W, H int }

// Fill paints a rectangle.
func Fill(dst *image.RGBA, r Rect, c color.RGBA) {
	for y := r.Y; y < r.Y+r.H; y++ {
		o := dst.PixOffset(r.X, y)
		for x := 0; x < r.W; x++ {
			dst.Pix[o+4*x], dst.Pix[o+4*x+1], dst.Pix[o+4*x+2], dst.Pix[o+4*x+3] = c.R, c.G, c.B, c.A
		}
	}
}

// Blit copies src rectangle r to (dx, dy) in dst.
func Blit(dst, src *image.RGBA, r Rect, dx, dy int) {
	for y := 0; y < r.H; y++ {
		so := src.PixOffset(r.X, r.Y+y)
		do := dst.PixOffset(dx, dy+y)
		copy(dst.Pix[do:do+r.W*4], src.Pix[so:so+r.W*4])
	}
}

// clipBlit copies src rectangle r to (dx, dy), keeping it inside the bar
// x0 .. x1-1.
func clipBlit(dst, src *image.RGBA, r Rect, dx, dy, x0, x1 int) {
	if dx < x0 {
		r.X += x0 - dx
		r.W -= x0 - dx
		dx = x0
	}
	if dx+r.W > x1 {
		r.W = x1 - dx
	}
	if r.W > 0 {
		Blit(dst, src, r, dx, dy)
	}
}

var (
	black   = color.RGBA{0, 0, 0, 255}
	divider = color.RGBA{30, 40, 90, 255}
)

// frame clears the canvas, places the play field and draws the dividers'
// background; the caller adds the read-outs, then dividers().
func frame(dst, up *image.RGBA) {
	Fill(dst, Rect{0, 0, LandW, LandH}, black)
	Blit(dst, up, Rect{0, FieldTop, ScreenW, FieldH}, SideW, FieldY)
}

func dividers(dst *image.RGBA) {
	Fill(dst, Rect{SideW - 1, 0, 1, LandH}, divider)
	Fill(dst, Rect{RightX, 0, 1, LandH}, divider)
}
