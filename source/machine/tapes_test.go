package machine

import (
	"github.com/mtrisic/vremeplov/core"
	"os"
	"path/filepath"
	"testing"
)

func TestIncludedTapes(t *testing.T) {
	for _, name := range []string{"Abyss.gtp", "Alien Wave.gtp", "Alien Wave Small.gtp", "Hopper 16k.gtp", "Rally Days.gtp", "Roof Hopper.gtp", "Skier.gtp", "Night Tide.gtp"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "browser", name))
			if err != nil {
				t.Fatal(err)
			}
			m, err := New(true)
			if err != nil {
				t.Fatal(err)
			}
			if err = Load(m, data); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 50; i++ {
				m.RunFrame()
				m.RenderAudio(48000)
			}
			frame := make([]byte, core.FrameWidth*core.FrameHeight)
			m.Frame(frame)
			var lit int
			for _, p := range frame {
				if p != 0 {
					lit++
				}
			}
			if lit == 0 {
				t.Fatal("display blank after loading")
			}
			t.Logf("lit pixels: %d", lit)
		})
	}
}
