//go:build js && wasm

package main

import (
	"github.com/mtrisic/vremeplov/core"
	"maigalaksija/machine"
	"syscall/js"
	"unsafe"
)

var m *core.Machine
var frame = make([]byte, core.FrameWidth*core.FrameHeight)
var rgba = make([]byte, len(frame)*4)
var callbacks []js.Func

func bind(name string, callback func(js.Value, []js.Value) any) {
	f := js.FuncOf(callback)
	callbacks = append(callbacks, f)
	js.Global().Set(name, f)
}
func main() {
	var err error
	m, err = machine.New(true)
	if err != nil {
		panic(err)
	}
	bind("galReset", func(_ js.Value, args []js.Value) any {
		var e error
		m, e = machine.NewMode(args[0].Int())
		if e != nil {
			return e.Error()
		}
		return ""
	})
	bind("galLoad", func(_ js.Value, args []js.Value) any {
		b := make([]byte, args[0].Length())
		js.CopyBytesToGo(b, args[0])
		if e := machine.Load(m, b); e != nil {
			return e.Error()
		}
		return ""
	})
	bind("galKey", func(_ js.Value, args []js.Value) any {
		switch args[0].String() {
		case "BACKSPACE":
			m.SetBackspace(args[1].Bool())
			return nil
		case "CANCEL_BACKSPACE":
			m.CancelBackspace()
			return nil
		}
		k, e := core.ParseKey(args[0].String())
		if e == nil {
			if args[1].Bool() {
				m.PressKey(k)
			} else {
				m.ReleaseKey(k)
			}
		}
		return nil
	})
	bind("galStep", func(_ js.Value, args []js.Value) any {
		m.RunDisplayFrame()
		m.DisplayFrame(frame)
		for i, v := range frame {
			p := i * 4
			c := v * 255
			rgba[p] = c
			rgba[p+1] = c
			rgba[p+2] = c
			rgba[p+3] = 255
		}
		js.CopyBytesToJS(args[0], rgba)
		samples := m.RenderAudio(args[1].Int())
		bytes := js.Global().Get("Uint8Array").New(len(samples) * 4)
		if len(samples) > 0 {
			js.CopyBytesToJS(bytes, unsafe.Slice((*byte)(unsafe.Pointer(&samples[0])), len(samples)*4))
		}
		out := js.Global().Get("Float32Array").New(bytes.Get("buffer"))
		return out
	})
	js.Global().Call("galReady")
	select {}
}
