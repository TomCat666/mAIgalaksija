# Verification

The Windows application and self-contained browser application were exercised using the same provided HOPPER16.GTP.

| Check | Result |
|---|---|
| Hopper 16K title, Space start and rendered gameplay | Passed |
| Hop changes cassette-output audio compared with a deterministically replayed idle interval | 14 PCM samples differed; idle audio was all zero |
| Hopper original on 6 KB machine | Passed |
| Plus ROM C boot, GRAPH and PLOT 20,20 | Passed |
| Plus raster compared with all 53,248 pixels of its graphics RAM | 0 mismatches |
| Plus AY tone with period 100, a 960 Hz square wave | 38 sampled transitions in one 20 ms frame |
| Original machine core, GTP, tape loader and monitor regression test packages | Passed |
| Windows GDI display | Actual program window capture shows the Hopper game |
| Offline browser file | Boots, loads Hopper, virtual Space starts the game and renders the HUD; no JavaScript exceptions in the test |

Captures are in this directory. The Hopper captures are different frames because the lanes continue moving as the CPU runs. Plus plotted pixel and raster were compared directly to graphics RAM. The tests demonstrate digital timing and display compatibility with these examples; verification on physical Galaksija hardware and other timing-sensitive games remains outstanding. The test compares rendered cassette and PSG PCM; listening tests on different physical speakers have not been performed.

Browser sound was enabled with a real pointer click; the AudioContext entered running state and audio buffers were scheduled. The Plus model selector was also exercised in the browser, and the Plus ROM boot screen was captured.


Update: 48 KB (2800h–E7FFh) and flat 54 KB (2800h–FFFFh) RAM boundary tests pass. The Windows paint path no longer clears the display rectangle before presenting a frame. A native capture confirms the centered Hopper picture. The ROM SAVE audio regression also passes.

The owner confirmed that the updated native display and speaker output work correctly.

ABYSS uses 83 groups of three scanlines (249 bitmap scanlines, plus its HUD). The extended-frame test verifies every one of those 249 lines is present and no pixels from the playfield wrap to the top, across twelve successive frames using the same presentation call as both frontends. The stock BASIC raster position test also passes. See abyss-extended.png for the full captured raster.
