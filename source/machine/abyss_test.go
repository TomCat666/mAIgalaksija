package machine

import (
	"github.com/mtrisic/vremeplov/core"
	"os"
	"testing"
)

func TestAbyssExtendedRaster(t *testing.T) {
	m, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../browser/Abyss.gtp")
	if err != nil {
		t.Fatal(err)
	}
	if err = Load(m, data); err != nil {
		t.Fatal(err)
	}
	frames(m, 100)
	m.PressKey(core.KeySpace)
	frames(m, 3)
	m.ReleaseKey(core.KeySpace)
	frames(m, 100)
	image := make([]byte, core.FrameWidth*core.FrameHeight)
	for frame := 0; frame < 12; frame++ {
		m.RunDisplayFrame()
		m.DisplayFrame(image)
		for y := 41; y < 41+249; y++ {
			lit := 0
			for x := 100; x < 350; x++ {
				if image[y*core.FrameWidth+x] != 0 {
					lit++
				}
			}
			if lit < 8 {
				t.Fatalf("frame %d: bitmap scanline %d is missing", frame, y)
			}
		}
		for y := 0; y < 25; y++ {
			for x := 100; x < 350; x++ {
				if image[y*core.FrameWidth+x] != 0 {
					t.Fatalf("frame %d: image wrapped to scanline %d", frame, y)
				}
			}
		}
	}
}

func TestNormalRasterPosition(t *testing.T) {
	m, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	frames(m, 10)
	raw := make([]byte, core.FrameWidth*core.FrameHeight)
	view := make([]byte, len(raw))
	m.Frame(raw)
	m.DisplayFrame(view)
	// The stock BASIC screen is static apart from the cursor. Compare its upper text row.
	for y := 59; y < 72; y++ {
		for x := 78; x < 334; x++ {
			if raw[y*core.FrameWidth+x] != view[y*core.FrameWidth+x] {
				t.Fatalf("normal raster moved at %d,%d", x, y)
			}
		}
	}
}

