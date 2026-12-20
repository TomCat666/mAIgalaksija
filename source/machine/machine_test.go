package machine

import (
	"bytes"
	"github.com/mtrisic/vremeplov/core"
	"os"
	"testing"
)

func frames(m *core.Machine, n int) {
	for i := 0; i < n; i++ {
		m.RunFrame()
		m.RenderAudio(48000)
	}
}
func TestHopper16(t *testing.T) {
	m, e := New(true)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile("../../browser/Hopper 16k.gtp")
	if e != nil {
		t.Fatal(e)
	}
	if e = Load(m, b); e != nil {
		t.Fatal(e)
	}
	frames(m, 100)
	if got := m.DumpMemory(0x2951, 0x2952)[0]; got != 0 {
		t.Fatalf("title state=%d", got)
	}
	m.PressKey(core.KeySpace)
	frames(m, 3)
	m.ReleaseKey(core.KeySpace)
	frames(m, 100)
	if got := m.DumpMemory(0x2951, 0x2952)[0]; got != 1 {
		t.Fatalf("play state=%d", got)
	}
	frame := make([]byte, core.FrameWidth*core.FrameHeight)
	m.Frame(frame)
	if bytes.Count(frame, []byte{1}) < 1000 {
		t.Fatal("display too sparse")
	}
	s := m.Snapshot()
	m.PressKey(core.KeyUp)
	for i := 0; i < 3; i++ {
		m.RunFrame()
	}
	m.ReleaseKey(core.KeyUp)
	hop := m.RenderAudio(48000)
	if e = m.Restore(s); e != nil {
		t.Fatal(e)
	}
	m.DisableAudio()
	m.EnableAudio()
	for i := 0; i < 3; i++ {
		m.RunFrame()
	}
	idle := m.RenderAudio(48000)
	if len(hop) == 0 || len(idle) != len(hop) {
		t.Fatalf("audio lengths %d %d", len(hop), len(idle))
	}
	for _, sample := range idle {
		if sample != 0 {
			t.Fatal("idle cassette audio is not silent")
		}
	}
	diff := 0
	for i := range hop {
		if hop[i] != idle[i] {
			diff++
		}
	}
	if diff == 0 {
		t.Fatal("hop did not change cassette audio")
	}
	t.Logf("Hopper playable; %d audio samples changed on hop", diff)
}
func TestPlusGraph(t *testing.T) {
	m, e := NewMode(46)
	if e != nil {
		t.Fatal(e)
	}
	for _, line := range []string{"GRAPH\n", "PLOT 20,20\n"} {
		end, e := m.TypeText(line)
		if e != nil {
			t.Fatal(e)
		}
		m.RunTstates(end - m.Tstates() + 10*core.TstatesPerFrame)
		m.RenderAudio(48000)
	}
	s := m.Snapshot()
	rt := int(s.RAM[0x2a6a-0x2800]) | int(s.RAM[0x2a6b-0x2800])<<8
	start := rt + 32 - 0x2800
	frame := make([]byte, core.FrameWidth*core.FrameHeight)
	m.Frame(frame)
	for y := 0; y < 208; y++ {
		for x := 0; x < 256; x++ {
			want := (^s.RAM[start+y*32+x/8] >> uint(x%8)) & 1
			if frame[(59+y)*core.FrameWidth+100+x] != want {
				t.Fatalf("graphics pixel mismatch at %d,%d", x, y)
			}
		}
	}
	if frame[(59+207-20)*core.FrameWidth+100+20] != 1 {
		t.Fatal("PLOT pixel missing")
	}
	t.Log("all 53,248 graphics pixels agree with RAM")
}
func TestPlusTone(t *testing.T) {
	m, e := NewMode(46)
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range [][2]byte{{0, 100}, {1, 0}, {7, 0x3e}, {8, 15}} {
		m.IOWrite(0xbe, r[0])
		m.IOWrite(0xbf, r[1])
	}
	m.EnableAudio()
	m.RunTstates(core.TstatesPerFrame)
	out := m.RenderAudio(48000)
	if len(out) < 950 {
		t.Fatal("insufficient samples")
	}
	var changes int
	for i := 1; i < len(out); i++ {
		if out[i] != out[i-1] {
			changes++
		}
	}
	if changes < 35 {
		t.Fatalf("tone transitions %d", changes)
	}
	t.Logf("PSG mono output: %d sample transitions", changes)
}
func TestHopper6K(t *testing.T) {
	m, e := New(false)
	if e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile("../../browser/HOPPER.GTP")
	if e != nil {
		t.Fatal(e)
	}
	if e = Load(m, data); e != nil {
		t.Fatal(e)
	}
	frames(m, 100)
	m.PressKey(core.KeySpace)
	frames(m, 3)
	m.ReleaseKey(core.KeySpace)
	frames(m, 100)
	if got := m.DumpMemory(0x2951, 0x2952)[0]; got != 1 {
		t.Fatalf("play state=%d", got)
	}
	frame := make([]byte, core.FrameWidth*core.FrameHeight)
	m.Frame(frame)
	if bytes.Count(frame, []byte{1}) < 1000 {
		t.Fatal("display too sparse")
	}
}

func TestExpandedRAM(t *testing.T) {
	for _, c := range []struct {
		mode int
		top  uint16
	}{{48, 0xe7ff}, {54, 0xffff}} {
		m, e := NewMode(c.mode)
		if e != nil {
			t.Fatal(e)
		}
		m.MemWrite(0x2038, 0x80)
		m.MemWrite(c.top, 0x5a)
		if m.MemRead(c.top) != 0x5a {
			t.Fatalf("RAM %d top not writable", c.mode)
		}
		if c.top != 0xffff && m.MemRead(c.top+1) != 0xff {
			t.Fatal("RAM exceeds configured end")
		}
	}
}
