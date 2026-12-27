package machine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mtrisic/vremeplov/core/gtp"
)

func tape(t *testing.T, name string, end int, code ...byte) []byte {
	t.Helper()
	const start = 0x2C36
	data := make([]byte, end-start)
	copy(data[100:], code)
	p := append([]byte{0xA5, start & 255, start >> 8, byte(end), byte(end >> 8)}, data...)
	sum := byte(0)
	for _, b := range p {
		sum += b
	}
	out, err := gtp.Build(name, append(p, 0xFF-sum))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestModeFor(t *testing.T) {
	psg := []byte{0xD3, 0xBE, 0x78, 0xD3, 0xBF}
	for _, c := range []struct {
		what       string
		data       []byte
		mode, want int
	}{
		{"small", tape(t, "A", 0x3000), 6, 6},
		{"small stays on Plus", tape(t, "A", 0x3000), 46, 46},
		{"too big for 6 KB", tape(t, "A", 0x5000), 6, 22},
		{"too big for 22 KB", tape(t, "A", 0x9000), 22, 48},
		{"very big", tape(t, "A", 0xF000), 22, 54},
		{"big, called Plus", tape(t, "A Plus", 0x9000), 22, 46},
		{"sound chip", tape(t, "A", 0x5000, psg...), 22, 46},
		{"sound chip and big", tape(t, "A", 0xA000, psg...), 54, 46},
		{"not a tape", []byte{1, 2, 3}, 22, 22},
	} {
		if got := ModeFor("x.gtp", c.data, c.mode); got != c.want {
			t.Errorf("%s: mode %d, want %d", c.what, got, c.want)
		}
	}
}

func TestModeForIncludedTapes(t *testing.T) {
	want := map[string]int{"Abyss.gtp": 22, "Boulder Dash.gtp": 48, "Deathchase 3D.gtp": 22, "Fred.gtp": 22, "Hopper 16k.gtp": 22, "Hobbit.gtp": 48, "Skier.gtp": 22, "Roof Hopper.gtp": 22}
	plus, err := filepath.Glob(filepath.Join("..", "..", "browser", "* Plus.gtp"))
	if err != nil || len(plus) == 0 {
		t.Fatal("no Plus tapes", err)
	}
	for _, p := range plus {
		want[filepath.Base(p)] = 46
	}
	for name, mode := range want {
		data, err := os.ReadFile(filepath.Join("..", "..", "browser", name))
		if err != nil {
			t.Fatal(err)
		}
		if got := ModeFor(name, data, 22); got != mode {
			t.Errorf("%s: mode %d, want %d", name, got, mode)
		}
	}
}
