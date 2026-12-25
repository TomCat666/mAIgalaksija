// Package loader turns tape-image files into running programs: the
// shared "user picked a .gtp or .wav" sequence every interactive
// frontend performs — parse, reset to READY, fast-load the sections,
// type RUN. It stays within core's purity rules (stdlib + core + gtp
// only); cmd/headless keeps its own finer-grained flag-driven paths.
package loader

import (
	"fmt"

	"github.com/mtrisic/vremeplov/core"
	"github.com/mtrisic/vremeplov/core/gtp"
)

// BootFrames is how long the ROM needs from reset to a settled READY
// prompt (RAM auto-size + init; same constant the headless runner uses).
const BootFrames = 100

// ResetToReady resets the machine and bursts it to the READY prompt, so
// the user doesn't watch two seconds of boot in real time.
func ResetToReady(m *core.Machine) {
	m.Reset()
	m.RunTstates(BootFrames * core.TstatesPerFrame)
}

// Tape is a parsed tape image.
type Tape struct {
	// Name is the program name (GTP name block only; WAVs carry none).
	Name string
	// Program holds the sections of the first program.
	Program []*gtp.Section
	// Cassette holds all blocks of the tape, for the deck.
	Cassette *core.Cassette
	// Next is the index of the first block after the program, or 0 if
	// there is none.
	Next int
}

// ParseTapeImage decodes a picked tape file — a GTP image, or digitized
// WAV audio (recognized by the RIFF magic). The first program ends where
// a name block follows its data: what comes then is for the program to
// load by itself.
func ParseTapeImage(data []byte) (*Tape, error) {
	t := &Tape{Cassette: &core.Cassette{}}
	add := func(b *gtp.Block, name string, program bool) error {
		sec, err := b.Section()
		if err != nil {
			return err
		}
		if program {
			t.Program = append(t.Program, sec)
		}
		t.Cassette.Blocks = append(t.Cassette.Blocks, core.TapeBlock{Name: name, Data: b.Payload})
		return nil
	}
	if len(data) >= 4 && string(data[:4]) == "RIFF" {
		sch, err := core.DecodeWAV(data)
		if err != nil {
			return nil, err
		}
		streams := sch.TapeStreams()
		if streams == nil {
			return nil, fmt.Errorf("no decodable tape data in the audio")
		}
		for i, s := range streams {
			if err := add(&gtp.Block{Type: gtp.BlockStandard, Payload: s}, "", true); err != nil {
				return nil, fmt.Errorf("audio stream %d: %w", i, err)
			}
		}
		return t, nil
	}
	f, err := gtp.Parse(data)
	if err != nil {
		return nil, err
	}
	t.Name = f.Name
	program := true
	name := ""
	for i := range f.Blocks {
		b := &f.Blocks[i]
		if b.Type == gtp.BlockName {
			name = b.Name()
			if len(t.Program) > 0 {
				program = false
			}
			continue
		}
		if err := add(b, name, program); err != nil {
			return nil, err
		}
		name = ""
	}
	if len(t.Program) == 0 {
		return nil, fmt.Errorf("gtp: no data blocks")
	}
	if len(t.Program) < len(t.Cassette.Blocks) {
		t.Next = len(t.Program)
		t.Cassette.More = true
	}
	return t, nil
}

// LoadAndRun brings the machine to a fresh READY prompt, fast-loads the
// first program of a .gtp image or .wav recording, and types RUN — the
// whole file-picker sequence. The tape stays in the deck, at the block
// after the program. A parse error leaves the machine untouched. It
// returns the program name from the image (or "" if none).
func LoadAndRun(m *core.Machine, data []byte) (string, error) {
	t, err := ParseTapeImage(data)
	if err != nil {
		return "", err
	}
	m.InsertCassette(nil, 0)
	ResetToReady(m)
	for _, sec := range t.Program {
		if err := m.LoadBinary(sec.Start, sec.Data); err != nil {
			return "", fmt.Errorf("section [0x%04X,0x%04X): %w", sec.Start, sec.End, err)
		}
	}
	m.InsertCassette(t.Cassette, t.Next)
	end, err := m.TypeText("RUN\n")
	if err != nil {
		return "", err
	}
	m.RunTstates(end - m.Tstates() + 2*core.TstatesPerFrame)
	return t.Name, nil
}
