# Scramble+

Konami's 1981 **Scramble**, running natively in Go - not an emulator front
end: the Galaxian-family video board (main Z80, column-scrolling tiles,
sprites, shells and the blinking star field), the two 8255s and the
protection chip, and Konami's sound board (second Z80, two AY-3-8910s and
the six switchable RC filters) are rebuilt in this program, with a
widescreen layout and the **Scramble+** statistics in the side bars. Press P
for the plain original, L for the original upright picture.

Part of [MonroeWorld's Arcade++](https://github.com/darkuni/monroeworld-arcade-plus-plus).

## ROMs

None of Konami's data is included. Put your own `scramble.zip` (MAME's
`scramble` set) next to the program, in a `roms` folder there, or drag it
onto the exe.

## Scramble+

- **This game:** score, lasers fired, bombs dropped, targets hit, hit rate
  and ships lost.
- **All time:** games, best score, lasers, bombs, targets, overall hit rate
  and your best single game (most targets hit).
- **DIP switches** on screen (Tab, the button in the left bar, or the left
  stick click), with the settings from MAME's driver; saved with your
  settings.

## Controls

| | Keyboard | Gamepad |
| --- | --- | --- |
| Fly | Arrow keys | D-pad / left stick |
| Laser | Z / Space / Left Ctrl | A |
| Bomb | X / Left Alt | B |
| Coin | 5 | Select |
| Start | 1 / 2 | Start / X or Y |
| Scramble+ on / off | P | Left bumper |
| View | L | Right bumper |
| DIP switches | Tab | Left stick click |
| Reset | F3 | Right stick click |
| Full screen | F11 | |
| Quit | Esc | Hold Select + Start |

## Building

`go build ./cmd/scramble` (Linux needs `libgl1-mesa-dev xorg-dev
libasound2-dev`). Publishing a GitHub release builds Windows, Linux (SteamOS)
and macOS and attaches them.
