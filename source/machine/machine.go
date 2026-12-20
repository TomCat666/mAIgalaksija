package machine

import (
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
