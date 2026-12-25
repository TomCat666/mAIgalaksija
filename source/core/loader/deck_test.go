package loader

import (
	"testing"

	"github.com/mtrisic/vremeplov/core"
	"github.com/mtrisic/vremeplov/core/gtp"
)

func stream(start uint16, data ...byte) []byte {
	end := start + uint16(len(data))
	s := append([]byte{0xA5, byte(start), byte(start >> 8), byte(end), byte(end >> 8)}, data...)
	sum := byte(0)
	for _, v := range s {
		sum += v
	}
	return append(s, 0xFF-sum)
}

func image(blocks ...any) []byte {
	var out []byte
	for _, b := range blocks {
		typ, p := byte(gtp.BlockStandard), []byte(nil)
		switch b := b.(type) {
		case string:
			typ, p = byte(gtp.BlockName), append([]byte(b), 0)
		case []byte:
			p = b
		}
		out = append(append(out, typ, byte(len(p)), byte(len(p)>>8), 0, 0), p...)
	}
	return out
}

func peek(m *core.Machine, a uint16) byte { return m.Snapshot().RAM[a-0x2800] }

// The level loader of the test: call the byte reader until sync, read the
// header, and go on only if the first byte of the data is the wanted level
// (35C0h). Then store 1 in 35C1h and loop. All addresses have A7 set, so
// that the state of the latch does not matter.
var romLoader = []byte{
	0xF3,             // 3480 di
	0x0E, 0x00,       // 3481 ld c,0
	0xCD, 0xDD, 0x0E, // 3483 call 0edd
	0x79,             // 3486 ld a,c
	0xFE, 0xA5,       // 3487 cp a5
	0x20, 0xF8,       // 3489 jr nz,3483
	0x47,             // 348b ld b,a
	0xCD, 0xD9, 0x0E, // 348c call 0ed9 (start)
	0xCD, 0xD9, 0x0E, // 348f call 0ed9 (end)
	0xCD, 0xDD, 0x0E, // 3492 call 0edd (level)
	0x79,             // 3495 ld a,c
	0x21, 0xC0, 0x35, // 3496 ld hl,35c0
	0xBE,             // 3499 cp (hl)
	0x20, 0xE7,       // 349a jr nz,3483
	0xCD, 0xDD, 0x0E, // 349c call 0edd (sum)
	0x04,             // 349f inc b
	0x20, 0xE1,       // 34a0 jr nz,3483
	0x23,             // 34a2 inc hl
	0x36, 0x01,       // 34a3 ld (hl),1
	0x18, 0xFE,       // 34a5 jr 34a5
}

func start(t *testing.T, m *core.Machine, code []byte, want byte) {
	t.Helper()
	if err := m.LoadBinary(0x3480, code); err != nil {
		t.Fatal(err)
	}
	if err := m.LoadBinary(0x35C0, []byte{want, 0}); err != nil {
		t.Fatal(err)
	}
	s := m.CPU().State()
	s.PC, s.SP, s.Halted = 0x3480, 0x37F0, false
	m.CPU().SetState(s)
}

func levels() []byte {
	return image("GAME", stream(0x3080, 9), "LEVEL 2", stream(0x3580, 2), "LEVEL 3", stream(0x3580, 3), "LEVEL 1", stream(0x3580, 1))
}

// Only the first program goes into memory; the levels stay on the tape.
func TestLevelsStayOnTape(t *testing.T) {
	m := newMachine(t)
	if _, err := LoadAndRun(m, levels()); err != nil {
		t.Fatal(err)
	}
	if peek(m, 0x3080) != 9 || peek(m, 0x3580) == 1 {
		t.Fatal("wrong blocks in memory")
	}
	if c := m.Cassette(); len(c.Blocks) != 4 || c.Blocks[2].Name != "LEVEL 3" || m.Deck().Block != 1 {
		t.Fatalf("deck at %+v", m.Deck())
	}
}

// Every level is found from any place on the tape, over its end too.
func TestDeckFindsLevel(t *testing.T) {
	m := newMachine(t)
	if _, err := LoadAndRun(m, levels()); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		level byte
		block int
	}{{2, 2}, {1, 0}, {3, 3}, {2, 2}} {
		start(t, m, romLoader, c.level)
		m.RunTstates(5 * core.TstatesPerFrame)
		if peek(m, 0x35C1) != 1 {
			t.Fatalf("level %d not loaded, deck %+v", c.level, m.Deck())
		}
		m.RunTstates(2 * core.CPUClockHz)
		if d := m.Deck(); d.Playing || d.Block != c.block {
			t.Fatalf("after level %d the deck is at %+v, want block %d", c.level, d, c.block)
		}
	}
}

// A program that asks for something that is not there gets the tape once.
func TestDeckGivesUp(t *testing.T) {
	m := newMachine(t)
	if _, err := LoadAndRun(m, levels()); err != nil {
		t.Fatal(err)
	}
	start(t, m, romLoader, 7)
	m.RunTstates(20 * core.TstatesPerFrame)
	if d := m.Deck(); d.Playing || !d.GaveUp {
		t.Fatalf("deck still runs: %+v", d)
	}
}

// A program with its own tape routine starts the deck by listening, and
// hears the pulses of a real tape.
func TestDeckPulses(t *testing.T) {
	m := newMachine(t)
	if _, err := LoadAndRun(m, levels()); err != nil {
		t.Fatal(err)
	}
	start(t, m, []byte{
		0xF3,             // di
		0x21, 0x00, 0x20, // ld hl,2000
		0x01, 0x00, 0x00, // ld bc,0
		0xCB, 0x46, // 3487 bit 0,(hl)
		0x20, 0xFC, // jr nz,3487
		0x03,       // inc bc
		0xCB, 0x46, // 348c bit 0,(hl)
		0x28, 0xFC, // jr z,348c
		0xED, 0x43, 0xC2, 0x35, // ld (35c2),bc
		0x18, 0xF1, // jr 3487
	}, 0)
	start := m.Tstates()
	for m.Deck().Block == 1 {
		m.StepInstruction()
		if m.Tstates()-start > 20*core.CPUClockHz {
			t.Fatal("block does not end")
		}
	}
	ones := 0
	data := m.Cassette().Blocks[1].Data
	for _, b := range data {
		for ; b != 0; b &= b - 1 {
			ones++
		}
	}
	want := (96+len(data))*8 + ones
	if got := int(peek(m, 0x35C2)) | int(peek(m, 0x35C3))<<8; got != want {
		t.Fatalf("%d pulses heard, want %d", got, want)
	}
}

// OLD in BASIC takes the next program from the deck.
func TestOldFromDeck(t *testing.T) {
	m := newMachine(t)
	if _, err := LoadAndRun(m, levels()); err != nil {
		t.Fatal(err)
	}
	c := m.Cassette()
	m.InsertCassette(nil, 0)
	ResetToReady(m)
	m.InsertCassette(c, 2)
	end, err := m.TypeText("OLD\n")
	if err != nil {
		t.Fatal(err)
	}
	m.RunTstates(end - m.Tstates() + 10*core.TstatesPerFrame)
	if peek(m, 0x3580) != 3 {
		t.Fatalf("OLD loaded nothing, deck %+v", m.Deck())
	}
}

// Rewinding the machine rewinds the deck with it.
func TestDeckHistory(t *testing.T) {
	m := newMachine(t)
	if _, err := LoadAndRun(m, levels()); err != nil {
		t.Fatal(err)
	}
	m.EnableHistory(core.TstatesPerFrame, 20)
	m.RunTstates(core.TstatesPerFrame / 2)
	at, before := m.Tstates(), m.Deck()
	m.RunTstates(core.TstatesPerFrame)
	m.SelectBlock(3)
	chosen := m.Tstates()
	m.RunTstates(3 * core.TstatesPerFrame)
	if err := m.RewindTo(chosen); err != nil {
		t.Fatal(err)
	}
	if m.Deck().Block != 3 {
		t.Fatalf("deck at %+v, want block 3", m.Deck())
	}
	if err := m.RewindTo(at); err != nil {
		t.Fatal(err)
	}
	if m.Deck() != before {
		t.Fatalf("deck at %+v, want %+v", m.Deck(), before)
	}
}
