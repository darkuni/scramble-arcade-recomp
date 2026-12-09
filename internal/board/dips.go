package board

import "github.com/darkuni/scramble-arcade-recomp/internal/dipui"

// DIPSpec is Scramble's switches, from MAME's scramble driver. The board
// reads them through the input ports: lives on IN1 bits 0-1, coinage and
// cabinet on IN2 bits 1-3.
var DIPSpec = &dipui.Spec{
	Title: "SCRAMBLE DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "SW IN1", Port: "IN1", Default: DefaultDSW1, Switch: [8]int{1, 2}},
		{Name: "SW IN2", Port: "IN2", Default: DefaultDSW2, Switch: [8]int{0, 3, 4, 5}},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x03, Name: "LIVES", Settings: []dipui.Setting{{Value: 0x00, Name: "3"}, {Value: 0x01, Name: "4"}, {Value: 0x02, Name: "5"}, {Value: 0x03, Name: "255 (CHEAT)", Warn: true}}},
		{Bank: 1, Mask: 0x06, Name: "COINAGE", Settings: []dipui.Setting{
			{Value: 0x00, Name: "A 1/1 B 2/1"}, {Value: 0x02, Name: "A 1/2 B 1/1"},
			{Value: 0x04, Name: "A 1/3 B 3/1"}, {Value: 0x06, Name: "A 1/4 B 4/1"}}},
		{Bank: 1, Mask: 0x08, Name: "CABINET", Settings: []dipui.Setting{{Value: 0x00, Name: "UPRIGHT"}, {Value: 0x08, Name: "COCKTAIL"}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S SCRAMBLE DRIVER. SAVED WITH YOUR SETTINGS.",
		"F3 OR RIGHT STICK CLICK RESETS ANY TIME.",
	},
}
