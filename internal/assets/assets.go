// Package assets loads Scramble's ROM set (MAME "scramble") from the
// player's own zip files. None of Konami's data is part of this program.
package assets

import (
	"archive/zip"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// ROMs is the board's ROM content, laid out the way the hardware sees it.
type ROMs struct {
	Main  [0x4000]byte // s1.2d .. s8.2p
	Sound [0x2000]byte // ot1.5c ot2.5d ot3.5e
	Gfx   [0x1000]byte // c2.5f c1.5h
	PROM  [0x20]byte   // c01s.6e
}

type part struct {
	name string
	dst  func(r *ROMs) []byte
	size int
}

var parts = []part{
	{"s1.2d", func(r *ROMs) []byte { return r.Main[0x0000:] }, 0x800},
	{"s2.2e", func(r *ROMs) []byte { return r.Main[0x0800:] }, 0x800},
	{"s3.2f", func(r *ROMs) []byte { return r.Main[0x1000:] }, 0x800},
	{"s4.2h", func(r *ROMs) []byte { return r.Main[0x1800:] }, 0x800},
	{"s5.2j", func(r *ROMs) []byte { return r.Main[0x2000:] }, 0x800},
	{"s6.2l", func(r *ROMs) []byte { return r.Main[0x2800:] }, 0x800},
	{"s7.2m", func(r *ROMs) []byte { return r.Main[0x3000:] }, 0x800},
	{"s8.2p", func(r *ROMs) []byte { return r.Main[0x3800:] }, 0x800},
	{"ot1.5c", func(r *ROMs) []byte { return r.Sound[0x0000:] }, 0x800},
	{"ot2.5d", func(r *ROMs) []byte { return r.Sound[0x0800:] }, 0x800},
	{"ot3.5e", func(r *ROMs) []byte { return r.Sound[0x1000:] }, 0x800},
	{"c2.5f", func(r *ROMs) []byte { return r.Gfx[0x0000:] }, 0x800},
	{"c1.5h", func(r *ROMs) []byte { return r.Gfx[0x0800:] }, 0x800},
	{"c01s.6e", func(r *ROMs) []byte { return r.PROM[:] }, 0x20},
}

// MissingError lists the ROM files that could not be found.
type MissingError struct{ Missing []string }

func (e *MissingError) Error() string {
	return "missing ROM files: " + strings.Join(e.Missing, " ")
}

// Load reads the ROMs from one or more zips, matched by file name.
func Load(paths ...string) (*ROMs, error) {
	files := map[string][]byte{}
	for _, p := range paths {
		zr, err := zip.OpenReader(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(p), err)
		}
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			b, err := io.ReadAll(rc)
			rc.Close()
			if err == nil {
				files[strings.ToLower(filepath.Base(f.Name))] = b
			}
		}
		zr.Close()
	}
	r := &ROMs{}
	var missing []string
	for _, pt := range parts {
		b, ok := files[pt.name]
		if !ok || len(b) < pt.size {
			missing = append(missing, pt.name)
			continue
		}
		copy(pt.dst(r)[:pt.size], b[:pt.size])
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, &MissingError{missing}
	}
	return r, nil
}
