//go:build windows

package main

import (
	"fmt"
	"github.com/mtrisic/vremeplov/core"
	"maigalaksija/machine"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var dialogs = syscall.NewLazyDLL("comdlg32.dll")

func u(name string) *syscall.LazyProc { return user.NewProc(name) }
func p(v any) uintptr {
	switch v := v.(type) {
	case *uint16:
		return uintptr(unsafe.Pointer(v))
	default:
		panic("invalid pointer")
	}
}
func text(s string) uintptr   { return p(syscall.StringToUTF16Ptr(s)) }
func ptr[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

var m *core.Machine
var mode = 22
var hwnd uintptr
var frame = make([]byte, core.FrameWidth*core.FrameHeight)
var pixels = make([]uint32, len(frame))
var paused bool
var last time.Time
var elapsed time.Duration
var audio *wavePlayer
var muted bool
var held = map[uintptr]core.Key{}
var bitmap = bitmapInfo{Size: 40, Width: core.FrameWidth, Height: -core.FrameHeight, Planes: 1, Bits: 32}

type bitmapInfo struct {
	Size                   uint32
	Width, Height          int32
	Planes, Bits           uint16
	Compression, ImageSize uint32
	XPels, YPels           int32
	Colors, Important      uint32
}
type rect struct{ Left, Top, Right, Bottom int32 }
type paintStruct struct {
	DC              uintptr
	Erase           int32
	Rect            rect
	Restore, Update int32
	Reserved        [32]byte
}
type message struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	X, Y           int32
	Private        uint32
}
type wndclass struct {
	Size, Style                                                   uint32
	Proc                                                          uintptr
	ClsExtra, WndExtra                                            int32
	Instance, Icon, Cursor, Brush, MenuName, ClassName, IconSmall uintptr
}
type openFileName struct {
	Size                                             uint32
	Owner, Instance, Filter, CustomFilter            uintptr
	MaxCustomFilter, FilterIndex                     uint32
	File                                             uintptr
	MaxFile                                          uint32
	FileTitle                                        uintptr
	MaxFileTitle                                     uint32
	InitialDir, Title                                uintptr
	Flags                                            uint32
	FileOffset, FileExtension                        uint16
	DefaultExt, CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                               uint32
}

const (
	cmdOpen  = 100
	cmdReset = 101
	cmdPause = 102
	cmdSound = 103
	cmd6     = 104
	cmd22    = 105
	cmdExit  = 106
	cmdPlus  = 107
	cmd48    = 108
	cmd54    = 109
	cmdPlay  = 110
	cmdBlock = 1000 // and up: the blocks of the tape
)

func showError(e error) { u("MessageBoxW").Call(hwnd, text(e.Error()), text("mAIgalaksija"), 0x10) }
func setTitle(s string) { u("SetWindowTextW").Call(hwnd, text("mAIgalaksija — "+s)) }
func paint() {
	var ps paintStruct
	dc, _, _ := u("BeginPaint").Call(hwnd, ptr(&ps))
	paintTo(dc)
	u("EndPaint").Call(hwnd, ptr(&ps))
}
func paintTo(dc uintptr) {
	var r rect
	u("GetClientRect").Call(hwnd, ptr(&r))
	brush, _, _ := gdi.NewProc("GetStockObject").Call(4)

	w, h := int(r.Right), int(r.Bottom)
	dw, dh := w, w*core.FrameHeight/320
	if dh > h {
		dh = h
		dw = h * 320 / core.FrameHeight
	}
	left, top := int32((w-dw)/2), int32((h-dh)/2)
	for _, bar := range []rect{{0, 0, left, int32(h)}, {left + int32(dw), 0, int32(w), int32(h)}, {left, 0, left + int32(dw), top}, {left, top + int32(dh), left + int32(dw), int32(h)}} {
		u("FillRect").Call(dc, ptr(&bar), brush)
	}
	gdi.NewProc("SetStretchBltMode").Call(dc, 3)
	gdi.NewProc("StretchDIBits").Call(dc, uintptr((w-dw)/2), uintptr((h-dh)/2), uintptr(dw), uintptr(dh), 64, 0, 320, core.FrameHeight, ptr(&pixels[0]), ptr(&bitmap), 0, 0xCC0020)
}
func draw() {
	m.DisplayFrame(frame)
	for i, v := range frame {
		pixels[i] = uint32(v) * 0xFFFFFF
	}
	u("InvalidateRect").Call(hwnd, 0, 0)
}
func releaseKeys() {
	if m != nil {
		m.CancelBackspace()
	}
	for vk, k := range held {
		m.ReleaseKey(k)
		delete(held, vk)
	}
}
func reset() {
	releaseKeys()
	n, e := machine.Reboot(m, mode)
	if e != nil {
		showError(e)
		return
	}
	m = n
	if audio != nil {
		audio.flush()
	}
	setTitle("READY")
	draw()
	last = time.Now()
	elapsed = 0
}
func loadFile(name string) {
	b, e := os.ReadFile(name)
	if e == nil {
		releaseKeys()
		if need := machine.ModeFor(filepath.Base(name), b, mode); need != mode {
			mode = need
			reset()
		}
		e = machine.Load(m, b)
	}
	if e != nil {
		showError(e)
		return
	}
	if audio != nil {
		audio.flush()
	}
	setTitle(filepath.Base(name))
	draw()
	last = time.Now()
	elapsed = 0
}
// tapeMenu is the Tape menu: Play or stop, then every block of the tape.
var tapeMenu uintptr
var shownTape *core.Cassette
var shownDeck core.DeckState

// showDeck brings the Tape menu in line with the deck.
func showDeck() {
	c, d := m.Cassette(), m.Deck()
	if c != shownTape {
		for {
			if r, _, _ := u("DeleteMenu").Call(tapeMenu, 0, 0x400); r == 0 {
				break
			}
		}
		appendMenu(tapeMenu, cmdPlay, "&Play / Stop")
		u("AppendMenuW").Call(tapeMenu, 0x800, 0, 0)
		for i, name := range machine.BlockNames(m) {
			appendMenu(tapeMenu, cmdBlock+i, fmt.Sprintf("%d  %s", i+1, strings.ReplaceAll(name, "&", "&&")))
		}
	} else if d.Playing == shownDeck.Playing && d.Block == shownDeck.Block {
		return
	}
	shownTape, shownDeck = c, d
	check := func(id int, on bool) {
		f := uintptr(0)
		if on {
			f = 8
		}
		u("CheckMenuItem").Call(tapeMenu, uintptr(id), f)
	}
	check(cmdPlay, d.Playing)
	if c != nil {
		for i := range c.Blocks {
			check(cmdBlock+i, i == d.Block)
		}
	}
}
func openTape() {
	var buf [32768]uint16
	filter := []uint16{'T', 'a', 'p', 'e', ' ', 'i', 'm', 'a', 'g', 'e', 's', 0, '*', '.', 'g', 't', 'p', ';', '*', '.', 'w', 'a', 'v', 0, 'A', 'l', 'l', ' ', 'f', 'i', 'l', 'e', 's', 0, '*', '.', '*', 0, 0}
	of := openFileName{Size: uint32(unsafe.Sizeof(openFileName{})), Owner: hwnd, Filter: ptr(&filter[0]), FilterIndex: 1, File: ptr(&buf[0]), MaxFile: uint32(len(buf)), Title: text("Open Galaksija tape"), Flags: 0x1000 | 0x800 | 0x8 | 0x80000}
	r, _, _ := dialogs.NewProc("GetOpenFileNameW").Call(ptr(&of))
	if r != 0 {
		loadFile(syscall.UTF16ToString(buf[:]))
	}
	last = time.Now()
	elapsed = 0
}
func mapKey(v uintptr) (core.Key, bool) {
	if v >= 'A' && v <= 'Z' {
		return core.KeyA + core.Key(v-'A'), true
	}
	if v >= '0' && v <= '9' {
		return core.Key0 + core.Key(v-'0'), true
	}
	k, ok := map[uintptr]core.Key{0x20: core.KeySpace, 0x26: core.KeyUp, 0x28: core.KeyDown, 0x25: core.KeyLeft, 0x27: core.KeyRight, 0x0d: core.KeyEnter, 0x2e: core.KeyDelete, 0x10: core.KeyShift, 0x1b: core.KeyBreak, 0x13: core.KeyBreak, 0x09: core.KeyList, 0x12: core.KeyRepeat, 0xba: core.KeySemicolon, 0xde: core.KeyColon, 0xbc: core.KeyComma, 0xbb: core.KeyEquals, 0xbd: core.KeyEquals, 0xbe: core.KeyDot, 0xbf: core.KeySlash}[v]
	return k, ok
}
func tick() {
	now := time.Now()
	d := now.Sub(last)
	last = now
	if paused {
		return
	}
	if d > 100*time.Millisecond {
		d = 100 * time.Millisecond
	}
	elapsed += d
	n := 0
	for elapsed >= 20*time.Millisecond && n < 5 {
		m.RunDisplayFrame()
		samples := m.RenderAudio(48000)
		if audio != nil && !muted {
			audio.push(samples)
		}
		elapsed -= 20 * time.Millisecond
		n++
	}
	if n > 0 {
		draw()
		showDeck()
	}
}
func callback(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case 0x000f:
		paint()
		return 0
	case 0x0318: // WM_PRINTCLIENT
		paintTo(w)
		return 0
	case 0x0014:
		return 1
	case 0x0113:
		if m != nil {
			tick()
		}
		return 0
	case 0x0008:
		if m != nil {
			releaseKeys()
		}
		return 0
	case 0x0100, 0x0104:
		if w == 0x08 {
			if l&(1<<30) == 0 {
				m.SetBackspace(true)
			}
			return 0
		}
		if k, ok := mapKey(w); ok {
			if _, exists := held[w]; !exists {
				held[w] = k
				m.PressKey(k)
			}
			return 0
		}
	case 0x0101, 0x0105:
		if w == 0x08 {
			m.SetBackspace(false)
			return 0
		}
		if k, ok := held[w]; ok {
			delete(held, w)
			m.ReleaseKey(k)
			return 0
		}
	case 0x0111:
		if id := int(w & 0xffff); id >= cmdBlock {
			m.SelectBlock(id - cmdBlock)
			showDeck()
			return 0
		}
		switch int(w & 0xffff) {
		case cmdOpen:
			openTape()
		case cmdReset:
			reset()
		case cmdPause:
			paused = !paused
			elapsed = 0
			if audio != nil {
				audio.flush()
			}
			if paused {
				setTitle("Paused")
			} else {
				setTitle("Running")
			}
		case cmdSound:
			if audio == nil {
				audio = newWavePlayer()
				if audio == nil {
					showError(fmt.Errorf("No Windows audio output device available"))
					return 0
				}
				muted = true
			}
			muted = !muted
			if audio != nil {
				audio.flush()
			}
		case cmd6:
			mode = 6
			reset()
		case cmd22:
			mode = 22
			reset()
		case cmd48:
			mode = 48
			reset()
		case cmd54:
			mode = 54
			reset()
		case cmdPlus:
			mode = 46
			reset()
		case cmdPlay:
			machine.ToggleDeck(m)
			showDeck()
		case cmdExit:
			u("DestroyWindow").Call(h)
		}
		return 0
	case 0x0002:
		u("KillTimer").Call(h, 1)
		u("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := u("DefWindowProcW").Call(h, uintptr(msg), w, l)
	return r
}
func appendMenu(menu uintptr, id int, label string) {
	u("AppendMenuW").Call(menu, 0, uintptr(id), text(label))
}
func main() {
	runtime.LockOSThread()
	var e error
	m, e = machine.NewMode(mode)
	if e != nil {
		panic(e)
	}
	audio = newWavePlayer()
	defer func() {
		if audio != nil {
			audio.close()
		}
	}()
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := u("LoadCursorW").Call(0, 32512)
	className := syscall.StringToUTF16Ptr("mAIgalaksijaWindow")
	class := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Style: 3, Proc: syscall.NewCallback(callback), Instance: instance, Cursor: cursor, ClassName: ptr(className)}
	a, _, _ := u("RegisterClassExW").Call(ptr(&class))
	if a == 0 {
		panic("RegisterClassExW failed")
	}
	menu, _, _ := u("CreateMenu").Call()
	file, _, _ := u("CreatePopupMenu").Call()
	appendMenu(file, cmdOpen, "&Open tape…")
	appendMenu(file, cmdExit, "E&xit")
	machineMenu, _, _ := u("CreatePopupMenu").Call()
	appendMenu(machineMenu, cmdReset, "&Reset")
	appendMenu(machineMenu, cmdPause, "&Pause / Resume")
	appendMenu(machineMenu, cmdSound, "Toggle &sound")
	appendMenu(machineMenu, cmd6, "6 KB RAM")
	appendMenu(machineMenu, cmd22, "22 KB RAM (Hopper 16K)")
	appendMenu(machineMenu, cmd48, "48 KB RAM")
	appendMenu(machineMenu, cmd54, "54 KB RAM (full address space)")
	appendMenu(machineMenu, cmdPlus, "Galaksija Plus")
	u("AppendMenuW").Call(menu, 0x10, file, text("&File"))
	u("AppendMenuW").Call(menu, 0x10, machineMenu, text("&Machine"))
	tapeMenu, _, _ = u("CreatePopupMenu").Call()
	appendMenu(tapeMenu, cmdPlay, "&Play / Stop")
	u("AppendMenuW").Call(menu, 0x10, tapeMenu, text("&Tape"))
	hwnd, _, _ = u("CreateWindowExW").Call(0, class.ClassName, text("mAIgalaksija — READY"), 0x00CF0000, 0x80000000, 0x80000000, 800, 715, 0, menu, instance, 0)
	runtime.KeepAlive(className)
	if hwnd == 0 {
		panic("CreateWindowExW failed")
	}
	draw()
	u("ShowWindow").Call(hwnd, 5)
	if len(os.Args) > 1 {
		loadFile(os.Args[1])
	}
	last = time.Now()
	u("SetTimer").Call(hwnd, 1, 10, 0)
	var msg message
	for {
		r, _, _ := u("GetMessageW").Call(ptr(&msg), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) {
			break
		}
		u("TranslateMessage").Call(ptr(&msg))
		u("DispatchMessageW").Call(ptr(&msg))
	}

}
