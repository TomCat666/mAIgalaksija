package core

import "math/bits"

// The tape deck keeps a whole cassette inserted while programs run and
// knows which block is under the head. A program that wants its next
// part from tape gets it without anyone touching the deck:
//
//   - When the CPU reaches the byte reader of ROM A, the deck puts the
//     next byte of the tape into C and lets the ROM finish. A block takes
//     no noticeable time, and blocks the program does not want pass just
//     as fast, so named blocks give something close to disk access.
//   - A program that listens to the tape input with its own routine
//     starts the deck too, and hears the ordinary pulses.
//
// After the last block the tape is rewound. A deck started by a program
// stops as soon as the program no longer listens.
const (
	// romByteReader is the routine of ROM A that reads one byte from tape
	// into C and adds it to B; romByteDone is the place in it where the
	// byte is complete. Both are the same in v28 and v29.
	romByteReader = 0x0EDD
	romByteDone   = 0x0EEE

	// deckGap is the silence between two blocks.
	deckGap = CPUClockHz / 10
	// deckIdle is how long a deck started by a program keeps running
	// without being listened to.
	deckIdle = CPUClockHz
	// A program listens when it reads the tape input at least deckPolls
	// times in deckPollWindow. Keyboard scans stay far below that.
	deckPollWindow = CPUClockHz / 10
	deckPolls      = 500
)

// romReaderCode is the start of the byte reader, compared before the deck
// takes over, so that another ROM is left alone.
var romReaderCode = [...]byte{0xD9, 0x06, 0x01, 0x3E, 0xA7, 0x80, 0x21, 0x00, 0x20, 0xCB, 0x46, 0x28, 0x07, 0x3D, 0x20, 0xF5, 0xD9, 0x79}

// TapeBlock is one block on a cassette: the native byte stream from the
// 0xA5 sync byte on, and the name recorded in front of it, if any.
type TapeBlock struct {
	Name string
	Data []byte
}

// Cassette is a tape for the deck. It must not change once inserted.
type Cassette struct {
	Blocks []TapeBlock
	// More is set when blocks follow the first program. Only then does
	// listening with an own routine start the deck: a game that merely
	// scans all keys reads the tape input as well.
	More bool
}

// DeckState is the position and the state of the deck.
type DeckState struct {
	Playing bool
	Block   int // index of the block under the head
	Pos     int // byte in that block, leader included; -1 in the gap before it

	At      uint64 // T-state at which Pos came under the head
	Held    bool   // the tape waits for the next byte the ROM reads
	Auto    bool   // started by the program
	GaveUp  bool   // the program found nothing on the whole tape
	Passed  int    // blocks gone by since the start
	Used    uint64 // T-state at which the program last listened
	Polls   int    // reads of the tape input since PollsAt
	PollsAt uint64
}

// InsertCassette puts a tape into the deck, stopped at the start of the
// given block. nil takes the tape out.
func (m *Machine) InsertCassette(c *Cassette, block int) {
	if c != nil && len(c.Blocks) == 0 {
		c = nil
	}
	if c == nil {
		block = 0
	}
	m.setDeck(c, DeckState{Pos: -1, Block: block})
	if c != nil {
		m.SelectBlock(block)
	}
}

// Cassette returns the tape in the deck, or nil.
func (m *Machine) Cassette() *Cassette { return m.cassette }

// Deck returns the state of the deck.
func (m *Machine) Deck() DeckState { return m.deck }

// SelectBlock winds the tape to the start of a block and stops it. A
// block outside the tape rewinds it.
func (m *Machine) SelectBlock(block int) {
	if m.cassette == nil {
		return
	}
	if block < 0 || block >= len(m.cassette.Blocks) {
		block = 0
	}
	m.setDeck(m.cassette, DeckState{Pos: -1, Block: block})
}

// PlayDeck starts the deck by hand. It then runs to the end of the tape
// or until StopDeck.
func (m *Machine) PlayDeck() {
	if m.cassette == nil {
		return
	}
	d := DeckState{Playing: true, Block: m.deck.Block, Pos: m.deck.Pos, At: m.tstates}
	m.setDeck(m.cassette, d)
}

// StopDeck stops the deck where it is.
func (m *Machine) StopDeck() {
	d := m.deck
	d.Playing = false
	m.setDeck(m.cassette, d)
}

func (m *Machine) setDeck(c *Cassette, d DeckState) {
	m.journal(histEvent{kind: histDeck, cassette: c, deck: d})
	m.cassette, m.deck = c, d
}

// deckLen is the length of the block under the head, leader included.
func (m *Machine) deckLen() int {
	return tapeLeaderBytes + len(m.cassette.Blocks[m.deck.Block].Data)
}

// deckByte is the byte under the head.
func (m *Machine) deckByte() byte {
	if m.deck.Pos < tapeLeaderBytes {
		return 0
	}
	return m.cassette.Blocks[m.deck.Block].Data[m.deck.Pos-tapeLeaderBytes]
}

func (m *Machine) deckStart() {
	m.deck.Playing = true
	m.deck.Auto = true
	m.deck.Passed = 0
	m.deck.At = m.tstates
	m.deck.Used = m.tstates
	if m.deck.Pos < 0 {
		m.deck.Pos = 0
	}
}

// deckNext moves the tape on by one byte.
func (m *Machine) deckNext() {
	d := &m.deck
	d.Pos++
	if d.Pos < m.deckLen() {
		return
	}
	d.Pos = -1
	d.Block++
	d.Passed++
	if d.Block == len(m.cassette.Blocks) {
		d.Block = 0
		if !d.Auto {
			d.Playing = false
		}
	}
	if d.Auto && d.Passed > len(m.cassette.Blocks) {
		d.Playing = false
		d.GaveUp = true
	}
}

// deckRoll lets the tape run up to the current moment.
func (m *Machine) deckRoll() {
	d := &m.deck
	for d.Playing && !d.Held {
		n := uint64(deckGap)
		if d.Pos >= 0 {
			ones := uint64(bits.OnesCount8(m.deckByte()))
			n = ones*tapeOneCell + (8-ones)*tapeZeroCell + tapeInterbyteExtra
		}
		if m.tstates-d.At < n {
			return
		}
		d.At += n
		m.deckNext()
	}
}

// deckHeard is the tape input while a program reads it: true during a
// pulse. It also notices a program that is waiting for the tape.
func (m *Machine) deckHeard() bool {
	if m.cassette == nil {
		return false
	}
	d := &m.deck
	if m.tstates-d.PollsAt > deckPollWindow {
		d.PollsAt = m.tstates
		d.Polls = 0
	}
	d.Polls++
	if d.Polls >= deckPolls {
		d.Used = m.tstates
		if !d.Playing && !d.GaveUp && m.cassette.More {
			m.deckStart()
		}
	}
	if !d.Playing {
		return false
	}
	if d.Held {
		d.Held = false
		d.At = m.tstates
	}
	m.deckRoll()
	if !d.Playing || d.Pos < 0 {
		return false
	}
	t := m.tstates - d.At
	for b, i := m.deckByte(), 0; i < 8; i++ {
		one := b>>i&1 == 1
		if t < tapePulseWidth || one && t >= tapeOneSplit && t < tapeOneSplit+tapePulseWidth {
			return true
		}
		n := uint64(tapeZeroCell)
		if one {
			n = tapeOneCell
		}
		if t < n {
			return false
		}
		t -= n
	}
	return false
}

// deckStep runs before every instruction while a tape is inserted. It
// serves the byte reader of the ROM and stops a deck nobody listens to.
func (m *Machine) deckStep() {
	d := &m.deck
	if s := m.cpu.State(); s.PC == romByteReader && !d.GaveUp && m.romReads() {
		if !d.Playing {
			m.deckStart()
		}
		m.deckRoll()
		if d.Playing {
			if d.Pos < 0 {
				d.Pos = 0
			}
			s.BC = s.BC&0xFF00 | uint16(m.deckByte())
			s.PC = romByteDone
			m.cpu.SetState(s)
			d.Used = m.tstates
			d.At = m.tstates
			d.Held = true
			m.deckNext()
		}
	}
	if d.Playing && (d.Auto || d.Held) && m.tstates-d.Used > deckIdle {
		// The program has what it wanted. What it left of a block is of no
		// use to the next one that listens.
		if d.Pos > tapeLeaderBytes {
			d.Pos = -1
			d.Block = (d.Block + 1) % len(m.cassette.Blocks)
		}
		d.Playing = false
		d.Held = false
	}
}

// romReads reports whether ROM A has the known byte reader.
func (m *Machine) romReads() bool {
	for i, b := range romReaderCode {
		if m.romA[romByteReader+i] != b {
			return false
		}
	}
	return true
}
