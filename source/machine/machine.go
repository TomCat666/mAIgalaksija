package machine

import (
	"fmt"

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
