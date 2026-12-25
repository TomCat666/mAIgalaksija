package machine

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/mtrisic/vremeplov/core"
	"github.com/mtrisic/vremeplov/core/loader"
	"github.com/mtrisic/vremeplov/roms"
)

func New(expanded bool) (*core.Machine, error) {
	mode := 6
	if expanded {
		mode = 22
	}
	return NewMode(mode)
}

// NewMode selects a stock 6K machine, the 22K expanded original, or the Plus.
func NewMode(mode int) (*core.Machine, error) {
	cfg := core.Config{ROMA: roms.ROMAWithROMBInit(), ROMB: roms.ROMB(), Chargen: roms.ChargenElektronika(), RAM: core.RAM6K}
	switch mode {
	case 48:
		cfg.RAM = core.RAM48K
	case 54:
		cfg.RAM = core.RAMExpanded
	case 22:
		cfg.RAM = core.RAM22K
	case 46:
		cfg.ROMA[0x3fb] = 0xe0
		cfg.ROMC = roms.ROMC()
		cfg.RAM = core.RAMExpanded
	}
	m, err := core.New(cfg)
	if err != nil {
		return nil, err
	}
	loader.ResetToReady(m)
	m.EnableAudio()
	return m, nil
}

func Load(m *core.Machine, data []byte) error {
	m.DisableAudio()
	defer m.EnableAudio()
	_, err := loader.LoadAndRun(m, data)
	return err
}

// ModeFor gives the machine a tape needs, starting from the selected one: the
// Plus for programs that use its sound chip, and the smallest machine with
// enough RAM for a program that does not fit into the selected one. The file
// name decides between the Plus and an original with as much RAM.
func ModeFor(name string, data []byte, mode int) int {
	t, err := loader.ParseTapeImage(data)
	if err != nil {
		return mode
	}
	end, plus := uint32(0), false
	for _, sec := range t.Program {
		end = max(end, uint32(sec.Start)+uint32(len(sec.Data)))
		plus = plus || usesPSG(sec.Data)
	}
	top := map[int]uint32{6: 0x4000, 22: 0x8000, 48: 0xE800, 54: 0x10000, 46: 0xE000}
	if plus && end <= top[46] {
		return 46
	}
	if end <= top[mode] {
		return mode
	}
	if end > top[22] && end <= top[46] && strings.Contains(strings.ToUpper(name+" "+t.Name), "PLUS") {
		return 46
	}
	for _, larger := range []int{22, 48, 54} {
		if end <= top[larger] {
			return larger
		}
	}
	return mode
}

// usesPSG finds OUT (BEh),A and OUT (BFh),A, the register and data ports of
// the sound chip that only the Plus has: close together, or each just before a
// RET, so that data is not mistaken for them.
func usesPSG(code []byte) bool {
	if bytes.Contains(code, []byte{0xD3, 0xBE, 0xC9}) && bytes.Contains(code, []byte{0xD3, 0xBF, 0xC9}) {
		return true
	}
	for i := 0; i+1 < len(code); i++ {
		if code[i] == 0xD3 && code[i+1] == 0xBE && bytes.Contains(code[i+2:min(i+17, len(code))], []byte{0xD3, 0xBF}) {
			return true
		}
	}
	return false
}

// Reboot gives a fresh machine with the tape of the old one still in the
// deck, rewound.
func Reboot(old *core.Machine, mode int) (*core.Machine, error) {
	m, err := NewMode(mode)
	if err == nil && old != nil {
		m.InsertCassette(old.Cassette(), 0)
	}
	return m, err
}

// BlockNames lists the blocks of the tape in the deck for a menu.
func BlockNames(m *core.Machine) []string {
	c := m.Cassette()
	if c == nil {
		return nil
	}
	names := make([]string, len(c.Blocks))
	for i, b := range c.Blocks {
		names[i] = b.Name
		if b.Name == "" {
			names[i] = fmt.Sprintf("Block %d", i+1)
		}
	}
	return names
}

// ToggleDeck starts the deck, or stops it.
func ToggleDeck(m *core.Machine) {
	if m.Deck().Playing {
		m.StopDeck()
	} else {
		m.PlayDeck()
	}
}
