package core

// Host Backspace is separate from the matrix so it cannot release a physical
// cursor key, a joystick direction or a directly pressed Delete key.
type backspaceInput struct {
	held       bool
	start, end uint64
}

const backspacePhase = CPUClockHz * 70 / 1000
const backspaceCycle = 3 * backspacePhase

// SetBackspace handles host key transitions. A Plus tap always completes one
// sequence. Repeated host keydown events do not restart the emulated clock.
func (m *Machine) SetBackspace(down bool) {
	b := &m.backspace
	if b.held == down {
		return
	}
	b.held = down
	if !m.plus {
		return
	}
	now := m.tstates
	if down {
		if now >= b.end {
			b.start = now
			b.end = now
		}
		b.end += backspaceCycle
	} else if now > b.end {
		// Finish the current repetition on key-up, including the DEL pulse.
		b.end += ((now - b.end + backspaceCycle - 1) / backspaceCycle) * backspaceCycle
	}
}

// CancelBackspace discards held and queued input on focus loss or reset.
func (m *Machine) CancelBackspace() { m.backspace = backspaceInput{} }

func (m *Machine) backspaceDown(k Key) bool {
	b := &m.backspace
	if !m.plus {
		return b.held && k == KeyLeft
	}
	if (!b.held && m.tstates >= b.end) || m.tstates < b.start {
		return false
	}
	phase := (m.tstates - b.start) % backspaceCycle
	return (k == KeyLeft && phase < backspacePhase) || (k == KeyDelete && phase >= 2*backspacePhase)
}
