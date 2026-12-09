package board

// ppi is an Intel 8255 in mode 0, as the Konami boards use it: three 8-bit
// ports, each (port C in two halves) set to input or output by the control
// word, and port C's bits settable one at a time.
type ppi struct {
	out     [3]byte // output latches
	inA     bool
	inB     bool
	inCHi   bool
	inCLo   bool
	read    [3]func() byte // inputs, nil = 0xff
	written [3]func(byte)  // output changes, nil = ignored
}

func (p *ppi) reset() {
	p.out = [3]byte{}
	p.inA, p.inB, p.inCHi, p.inCLo = true, true, true, true
}

func (p *ppi) input(i int) byte {
	if p.read[i] == nil {
		return 0xff
	}
	return p.read[i]()
}

func (p *ppi) Read(reg int) byte {
	switch reg & 3 {
	case 0:
		if p.inA {
			return p.input(0)
		}
		return p.out[0]
	case 1:
		if p.inB {
			return p.input(1)
		}
		return p.out[1]
	case 2:
		v := p.out[2]
		in := p.input(2)
		if p.inCHi {
			v = v&0x0f | in&0xf0
		}
		if p.inCLo {
			v = v&0xf0 | in&0x0f
		}
		return v
	}
	return 0xff
}

func (p *ppi) Write(reg int, v byte) {
	switch reg & 3 {
	case 0, 1, 2:
		i := reg & 3
		p.out[i] = v
		if p.written[i] != nil {
			p.written[i](p.outputs(i))
		}
	case 3:
		if v&0x80 != 0 { // mode set: outputs cleared
			p.inA = v&0x10 != 0
			p.inB = v&0x02 != 0
			p.inCHi = v&0x08 != 0
			p.inCLo = v&0x01 != 0
			p.out = [3]byte{}
			for i := 0; i < 3; i++ {
				if p.written[i] != nil {
					p.written[i](p.outputs(i))
				}
			}
			return
		}
		// bit set / reset on port C
		bit := (v >> 1) & 7
		if v&1 != 0 {
			p.out[2] |= 1 << bit
		} else {
			p.out[2] &^= 1 << bit
		}
		if p.written[2] != nil {
			p.written[2](p.outputs(2))
		}
	}
}

// outputs is what a port drives: its latch, with input pins floating high.
func (p *ppi) outputs(i int) byte {
	v := p.out[i]
	switch i {
	case 0:
		if p.inA {
			v = 0xff
		}
	case 1:
		if p.inB {
			v = 0xff
		}
	case 2:
		if p.inCHi {
			v |= 0xf0
		}
		if p.inCLo {
			v |= 0x0f
		}
	}
	return v
}
