//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var winmm = syscall.NewLazyDLL("winmm.dll")

type waveFormat struct {
	Tag, Channels        uint16
	Rate, BytesPerSecond uint32
	Align, Bits, Extra   uint16
}
type waveHeader struct {
	Data             uintptr
	Length, Recorded uint32
	User             uintptr
	Flags, Loops     uint32
	Next, Reserved   uintptr
}
type waveSlot struct {
	header   waveHeader
	samples  [1024]int16
	prepared bool
}
type wavePlayer struct {
	handle                  uintptr
	slots                   [5]waveSlot
	pin                     runtime.Pinner
	previousIn, previousOut float32
}

func newWavePlayer() *wavePlayer {
	a := new(wavePlayer)
	format := waveFormat{1, 1, 48000, 96000, 2, 16, 0}
	r, _, _ := winmm.NewProc("waveOutOpen").Call(ptr(&a.handle), 0xffffffff, ptr(&format), 0, 0, 0)
	if r != 0 {
		return nil
	}
	for i := range a.slots {
		s := &a.slots[i]
		a.pin.Pin(s)
		s.header.Data = ptr(&s.samples[0])
	}
	return a
}
func (a *wavePlayer) push(samples []float32) {
	if len(samples) == 0 || len(samples) > 1024 {
		return
	}
	for i := range a.slots {
		s := &a.slots[i]
		if s.prepared {
			if s.header.Flags&1 == 0 {
				continue
			}
			winmm.NewProc("waveOutUnprepareHeader").Call(a.handle, ptr(&s.header), unsafe.Sizeof(s.header))
			s.prepared = false
		}
		for j, v := range samples {
			filtered := v - a.previousIn + 0.994*a.previousOut
			a.previousIn = v
			a.previousOut = filtered
			s.samples[j] = int16(filtered * 26000)
		}
		s.header.Length = uint32(len(samples) * 2)
		s.header.Flags = 0
		r, _, _ := winmm.NewProc("waveOutPrepareHeader").Call(a.handle, ptr(&s.header), unsafe.Sizeof(s.header))
		if r == 0 {
			s.prepared = true
			winmm.NewProc("waveOutWrite").Call(a.handle, ptr(&s.header), unsafe.Sizeof(s.header))
		}
		return
	}
}
func (a *wavePlayer) flush() {
	winmm.NewProc("waveOutReset").Call(a.handle)
	a.previousIn = 0
	a.previousOut = 0
}
func (a *wavePlayer) close() {
	a.flush()
	for i := range a.slots {
		s := &a.slots[i]
		if s.prepared {
			winmm.NewProc("waveOutUnprepareHeader").Call(a.handle, ptr(&s.header), unsafe.Sizeof(s.header))
		}
	}
	winmm.NewProc("waveOutClose").Call(a.handle)
	a.pin.Unpin()
}
