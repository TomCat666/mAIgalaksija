package core

// plusPSG runs the AY-3-8910's counters from the Galaksija Plus 1.536 MHz
// clock: tone at /8, noise and envelope steps at /16. The output
// is captured at CPU-time transitions for the same audio pull as tape.
type plusPSG struct {
	Registers     [16]byte
	Selected      byte
	Active        bool
	Tone          [3]uint16
	ToneHigh      [3]bool
	Noise         uint8
	NoisePrescale bool
	Lfsr          uint32
	Env           uint32
	Count         int
	Attack        int
	Holding       bool
	Level         float32
}

func (p *plusPSG) reset() { *p = plusPSG{Lfsr: 1, Count: 15, Registers: [16]byte{}} }
func (p *plusPSG) write(value byte) {
	if !p.Active {
		return
	}
	r := p.Selected
	mask := [16]byte{255, 15, 255, 15, 255, 15, 31, 255, 31, 31, 31, 255, 255, 15, 255, 255}
	p.Registers[r] = value & mask[r]
	if r == 13 {
		p.Attack = 0
		if value&4 != 0 {
			p.Attack = 15
		}
		p.Count = 15
		p.Holding = false
		p.Env = 0
	}
}
func (p *plusPSG) tick(t uint64) float32 {
	if t%16 == 15 {
		for i := 0; i < 3; i++ {
			period := uint16(p.Registers[2*i]) | uint16(p.Registers[2*i+1])<<8
			if period == 0 {
				period = 1
			}
			p.Tone[i]++
			for p.Tone[i] >= period {
				p.Tone[i] -= period
				p.ToneHigh[i] = !p.ToneHigh[i]
			}
		}
	}
	if t%16 == 15 {
		period := p.Registers[6]
		if period == 0 {
			period = 1
		}
		p.Noise++
		if p.Noise >= period {
			p.Noise = 0
			p.NoisePrescale = !p.NoisePrescale
			if !p.NoisePrescale {
				p.Lfsr = (p.Lfsr >> 1) | ((p.Lfsr^(p.Lfsr>>3))&1)<<16
			}
		}
	}
	if t%16 == 15 && !p.Holding {
		period := 2 * (uint32(p.Registers[11]) | uint32(p.Registers[12])<<8)
		if period == 0 {
			period = 1
		}
		p.Env++
		if p.Env >= period {
			p.Env = 0
			p.Count--
			if p.Count < 0 {
				shape := p.Registers[13]
				if shape&8 == 0 {
					p.Attack = 0
					p.Count = 0
					p.Holding = true
				} else if shape&1 != 0 {
					if shape&2 != 0 {
						p.Attack ^= 15
					}
					p.Count = 0
					p.Holding = true
				} else {
					if shape&2 != 0 {
						p.Attack ^= 15
					}
					p.Count = 15
				}
			}
		}
	}
	// Measured-style logarithmic approximation, normalized for three channels.
	vol := [16]float32{0, .008, .012, .017, .025, .037, .053, .077, .11, .16, .23, .33, .47, .67, .83, 1}
	var sum float32
	for i := 0; i < 3; i++ {
		if (p.Registers[7]&(1<<i) != 0 || p.ToneHigh[i]) && (p.Registers[7]&(1<<(i+3)) != 0 || p.Lfsr&1 != 0) {
			v := p.Registers[8+i]
			if v&16 != 0 {
				v = byte(p.Count ^ p.Attack)
			}
			sum += vol[v&15]
		}
	}
	return sum * .12
}

type plusEvent struct {
	t     uint64
	Level float32
}

func (m *Machine) tickPlus(t uint64) {
	level := m.psg.tick(t)
	if level != m.psg.Level {
		m.psg.Level = level
		if m.sndEnabled {
			if len(m.plusPending) < sndPendingCap {
				m.plusPending = append(m.plusPending, plusEvent{t, level})
			}
		}
	}
}
func (m *Machine) mixPlus(out []float32, base uint64, rate int) {
	cur := 0
	for _, e := range m.plusPending {
		end := int(samplePos(e.t, rate) - base)
		for ; cur < end && cur < len(out); cur++ {
			out[cur] += m.plusLevel
		}
		m.plusLevel = e.Level
	}
	for ; cur < len(out); cur++ {
		out[cur] += m.plusLevel
	}
	m.plusPending = m.plusPending[:0]
}
