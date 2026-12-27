# mAIgalaksija

**[Play online](https://tomcat666.github.io/mAIgalaksija/)** — hosted on GitHub Pages.

Portable Galaksija emulator for Windows and the browser. The original Galaksija and Galaksija Plus use a shared deterministic Z80 and hardware model.

## Windows

Run `mAIgalaksija.exe` directly. No installer, DirectX wrapper, SDL, graphics framework or runtime installation is needed. The program presents the framebuffer through Win32 GDI and plays the mono emulated sound through Windows waveOut.

- File → Open tape loads and starts a `.GTP` or compatible `.WAV` image. A file can also be supplied as a command-line argument.
- Machine → Reset, Pause / Resume, Toggle sound, 6 KB RAM, 22 KB RAM, 48 KB RAM, 54 KB RAM, or Galaksija Plus.
- The default configuration has RAM from 2800h to 7FFFh, suitable for Hopper 16K. Choose 6 KB for an original machine.
- Physical keyboard mapping includes letters, numbers, arrows, Space, Enter, Shift, Escape/Pause (Break), Delete (DEL), Tab (List) and Alt (Repeat).

On Windows and in the browser, Backspace holds Left in standard modes. In Plus mode it sends 70 ms of Left, a 70 ms gap and 70 ms of DEL. Holding Backspace repeats the sequence. A tap completes one sequence. The physical Delete key and on-screen Del still send DEL directly.

For Hopper, choose 22 KB, open `browser/Hopper 16k.gtp`, press Space and use arrows. The original `browser/HOPPER.GTP` also works with the 6 KB setting.

## Browser

Open `mAIgalaksija.html` in a current desktop or mobile browser. It contains the WebAssembly emulator, ROMs and the included games, so it works offline and can be copied to another computer as one file. Click Enable sound to start Web Audio. Choose a game from Load game. Each game loads and runs automatically. Click **Joystick** for a right-side eight-direction cursor-key joystick and left-side Space/fire control; touch the left half of the game display to fire as well. Click **Keyboard** to return to the virtual keyboard. Multi-touch allows movement and fire simultaneously. The virtual keyboard supports mouse and touch, including a toggleable virtual Shift key, and the physical keyboard works too.

The `browser/` directory also contains the conventional, separate HTML/WASM files for hosting on any static web server; include the directory's files together. No backend is needed. Use the single HTML file when launching straight from the filesystem.

Opening a tape selects the machine it needs: Galaksija Plus for programs that use its sound chip, or more RAM when the program does not fit into the selected machine.

Load game lists these games in alphabetical order:

- Galaksija: Abyss, Alien Wave, Alien Wave Small, Boulder Dash, Deathchase 3D, Fred, Hobbit, Hopper 16k, Night Tide, Rally Days, Roof Hopper, Skier.
- Galaksija Plus: Alien 8, Atic Atac, Back to Skool, Batty, Castle Master II: The Crypt, Chase H.Q., Contact Sam Cruise, Cybernoid, Deathchase, Dun Darach, Dynamite Dan, Dynamite Dan II, Elite, Fairlight, Gunfright, Head over Heels, Hobbit, Hungry Horace, Jet Set Willy, Jetpac, Knight Lore, Manic Miner, Sabre Wulf, Scuba Dive, Skool Daze, Splitting Images, The Great Escape, The Way of the Exploding Fist, Tir Na Nog, Underwurlde, West Bank. "Plus" is added to their names, and the emulator switches to the Plus by itself.

## Tape deck

A tape stays in the deck after its first program has been loaded and started. The deck knows which block it is at, so a program can load its next part from the same tape without help:

- When a program calls the byte reader of ROM A, the deck supplies the bytes directly. A block passes in about a second, and blocks the program skips pass even faster. With a name in front of each block this works almost like a disk.
- A program with its own tape routine gets ordinary pulses in real time. The deck starts when such a program listens, provided the tape has more blocks after the first program.
- After the last block the tape is rewound, so a block that has already gone by is found again. If nothing on the whole tape fits, the deck stops.

A program ends, and the parts it loads itself begin, where a name block follows data. A tape without such a name is loaded completely, as before.

On Windows the Tape menu lists the blocks, marks the current one, winds to the one you choose and has Play / Stop. In the browser the same controls appear under the toolbar for tapes with more than one block. Reset keeps the tape in the deck and rewinds it.

## Timing and hardware

- 3,072,000 Z80 T-states per second; 192 T-states per scanline; 320 scanlines per 50 Hz frame; two pixels per T-state.
- CPU memory and I/O activity, refresh addresses, character-generator row selection, A7 forcing, the video shifter and interrupt-acknowledge WAIT are evaluated by the same machine clock. Each frame is the actual beam output, including borders internally. Both frontends present a centered 320 × 320 view. Extended raster programs (such as the 249-line Abyss playfield) are captured across the nominal frame boundary and shown 32 lines higher, retaining their full image without changing CPU or interrupt timing.
- Cassette output uses latch bits 6 and 2. The speaker monitor uses writes to 2038h–203Fh, suppressing the video-latch row transitions that previously produced an audible raster buzz. The selected level changes are timestamped in CPU T-states and converted to mono PCM. This is a speaker-monitoring convention rather than an electrical model of writes to all mirror addresses.
- Plus mode maps its ROM C at E000h and has RAM through DFFFh. Latch bit 1 selects raw bitmap data on the refresh-bus video shifter, and the A7 clamp applies across the Plus RAM. Its AY-3-8910 runs from the 1.536 MHz clock with three tone generators, noise, envelope and logarithmic volume approximation.

The timing model has been tested with the supplied Hopper 16K and the original Hopper, as well as BASIC GRAPH/PLOT on Plus. It still needs more compatibility tests with other timing-sensitive programs and measurements against physical machines. In particular, the exact undocumented base-machine interrupt pulse duration and the PSG analog output characteristics are modeled assumptions; the AY volume curve is approximate.

## Source and build

The Go sources are in `source/`. Go 1.24 or newer is required for rebuilding the executables. The portable core and CPU source are included alongside their MIT licenses. No third-party graphics library is used in the frontends.

From PowerShell in `source/`:

```powershell
.\build.ps1
 go test -v ./machine
 go test ./core/...
```

The script rebuilds the native executable, browser WASM files and self-contained HTML. The release was compiled for Windows x64; the browser target uses WebAssembly.

## Attribution

- Machine core adapted from [Vremeplov](https://github.com/mtrisic/vremeplov), commit `b2a39f5c8cf186cd13fc84db48c583f02a48fd16`, by Mladen Trišić (MIT). Its [gozilog](https://github.com/mtrisic/gozilog) v1.1.1 Z80 core is included under MIT as well.
- Hardware references include [MAME Galaksija driver](https://github.com/mamedev/mame/blob/master/src/mame/sfrj/galaxy.cpp) and the [Galaksija ROM C listing](https://github.com/DigitalVS/Galaksija-Resources/blob/main/ROM%20Source/ROM-C.asm). The native and browser frontends and Plus extension here were written for mAIgalaksija.
- Hopper is supplied by the user. The included Hopper 16K is the attached tape file.
- Historical ROM images and their provenance are documented under `source/roms/PROVENANCE.md`. The firmware images have no explicit license in the preservation repository.

See `verification/` for captured Windows and browser output and the Plus graphics comparison.



The emulator source is licensed under the [MIT License](LICENSE), including the upstream copyright notices. Historical ROMs and game files retain their respective rights.


