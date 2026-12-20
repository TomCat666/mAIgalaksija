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
	m, e := machine.NewMode(46)
	if e != nil {
		panic(e)
	}
	fmt.Println(m.ScreenText())
	for _, s := range []string{"GRAPH\n", "PLOT 20,20\n"} {
		end, e := m.TypeText(s)
		if e != nil {
			panic(e)
		}
		m.RunTstates(end - m.Tstates() + 10*core.TstatesPerFrame)
		fmt.Println(s, m.ScreenText(), m.Latch())
	}
	b := make([]byte, core.FrameWidth*core.FrameHeight)
	m.Frame(b)
	state:=m.Snapshot(); ram:=state.RAM; rt:= int(ram[0x2a6a-0x2800]) | int(ram[0x2a6b-0x2800])<<8;start:=rt+32-0x2800;fmt.Printf("RAMTOP %04x, screen %04x\n",rt,rt+32); best:=1000000;bx,by:=0,0;for y:=48;y<=80;y++{for x:=50;x<=115;x++{diff:=0;for row:=0;row<208;row++{for col:=0;col<256;col++{pix:=(^ram[start+row*32+col/8]>>uint(col%8))&1;if pix!=b[(y+row)*384+x+col]{diff++}}};if diff<best{best=diff;bx=x;by=y}}};fmt.Println("best pixel comparison",best,bx,by);for y:=160;y<320;y++{for x:=0;x<384;x++{if b[y*384+x]!=0{fmt.Println("point",x,y)}}}
	img := image.NewGray(image.Rect(0, 0, core.FrameWidth, core.FrameHeight))
	for i, v := range b {
		img.SetGray(i%core.FrameWidth, i/core.FrameWidth, color.Gray{Y: v * 255})
	}
	f, e := os.Create("plus.png")
	if e != nil {
		panic(e)
	}
	defer f.Close()
	png.Encode(f, img)
}


