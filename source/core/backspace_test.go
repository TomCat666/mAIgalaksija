package core

import "testing"

func TestHostBackspace(t *testing.T) {
	m := &Machine{}
	check := func(ms uint64, left, del bool) {
		t.Helper()
		m.tstates = ms * CPUClockHz / 1000
		if (m.MemRead(0x201d)&1 == 0) != left || (m.MemRead(0x2033)&1 == 0) != del {
			t.Fatalf("matrix mismatch at %d ms", ms)
		}
	}
	m.SetBackspace(true)
	check(0, true, false)
	check(500, true, false)
	m.SetBackspace(false)
	check(500, false, false)
	m.plus = true
	m.SetBackspace(true)
	check(569, true, false)
	m.SetBackspace(true)
	check(570, false, false)
	check(639, false, false)
	check(640, false, true)
	check(709, false, true)
	check(710, true, false)
	check(711, true, false)
	m.SetBackspace(false)
	check(780, false, false)
	check(850, false, true)
	check(920, false, false)
	m.SetBackspace(true)
	m.SetBackspace(false)
	check(921, true, false)
	m.SetBackspace(true)
	m.SetBackspace(false)
	check(1060, false, true)
	check(1130, true, false)
	check(1270, false, true)
	check(1340, false, false)
	m.PressKey(KeyLeft)
	m.SetBackspace(true)
	check(1480, true, true)
	m.CancelBackspace()
	check(1480, true, false)
	m.ReleaseKey(KeyLeft)
	check(1481, false, false)
}
