package main

import (
	"fmt"
	"github.com/mtrisic/vremeplov/core"
	"image"
	"image/color"
	"image/png"
	"maigalaksija/machine"
	"os"
)

func main() {
	m, e := machine.New(true)
	if e != nil {
		panic(e)
	}
	fmt.Println(m.ScreenText())
	b, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	if e = machine.Load(m, b); e != nil {
		panic(e)
	}
	for i := 0; i < 100; i++ {
		m.RunFrame()
		m.RenderAudio(48000)
	}
	save(m, "title.png")
	fmt.Println("title", m.DumpMemory(0x2950, 0x2953))
	m.PressKey(core.KeySpace)
	for i := 0; i < 3; i++ {
		m.RunFrame()
	}
	m.ReleaseKey(core.KeySpace)
	for i := 0; i < 100; i++ {
		m.RunFrame()
		m.RenderAudio(48000)
	}
	save(m, "play.png")
	fmt.Println("play", m.DumpMemory(0x2950, 0x2953))
	m.PressKey(core.KeyUp)
	for i := 0; i < 3; i++ {
		m.RunFrame()
	}
	m.ReleaseKey(core.KeyUp)
	a := m.RenderAudio(48000)
	var transitions int
	for i := 1; i < len(a); i++ {
		if a[i] != a[i-1] {
			transitions++
		}
	}
	fmt.Println("audio transitions", transitions, "sample count", len(a))
	save(m, "hop.png")
}
func save(m *core.Machine, name string) {
	b := make([]byte, core.FrameWidth*core.FrameHeight)
	m.Frame(b)
	img := image.NewGray(image.Rect(0, 0, core.FrameWidth, core.FrameHeight))
	for i, v := range b {
		img.SetGray(i%core.FrameWidth, i/core.FrameWidth, color.Gray{Y: v * 255})
	}
	f, e := os.Create(name)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	png.Encode(f, img)
}

