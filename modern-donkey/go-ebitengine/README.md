# Go + Ebitengine (`modern-donkey/go-ebitengine`)

Actively developed native port of `refactor-donkey`, built with **Go** and **Ebitengine v2**. Ships as a single self-contained executable using `//go:embed` for all imagery, audio, and fonts.

## Run & Test
```powershell
cd modern-donkey\go-ebitengine
go run .          # run the game
go test -v ./...  # run all 11 unit, audio-decode, font, and storage tests
go build .        # produce standalone executable
```

### Controls
* `Space` / `ArrowUp` / Left Click — Start, jump (tap for short hop, hold for full arc, `0.12 s` landing buffer)
* `Enter` — Start / restart on title or game over
* `M` — Toggle audio mute (music + SFX)

### High-Score Persistence
Saved to `os.UserConfigDir()/refactor-donkey/highscore.txt` (on Windows: `%APPDATA%\refactor-donkey\highscore.txt`). Higher scores overwrite; corrupt or missing files fall back cleanly to `0`.

## Module Layout
* `main.go` — Window setup, `Monitor().DeviceScaleFactor()` sizing (1:1 physical pixels on HiDPI displays), resizable window, `ebiten.RunGame`
* `constants.go` — Logical `1280×720` canvas, measured dirt-track baseline (`groundY = 673`), 60 Hz `px/s` physics constants, AABB hitboxes
* `state.go` — `phase` enum, `entity`/`game` structs, constructors, `pinkiePos`, `intersectsAABB`
* `update.go` — Native 60 Hz loop, jump buffer, variable jump height, squash-and-stretch relaxation, collision and state transitions
* `render.go` — Custom scoreboard HUD, dark-ink typography, outlined entity pill badges, feet-pivoted sprite squash/stretch, hit screen-shake
* `assets.go` — `//go:embed assets/*.png assets/audio/*.ogg`, distance-coupled `dashFrame`, 2-frame airborne `jumpFrame`
* `audio.go` — `ebiten/v2/audio/vorbis` decoder, looping music, one-shot SFX, mute state
* `fonts.go` — Embedded `goregular` / `gobold` TTF faces via Ebitengine `text/v2`
* `storage.go` — Cross-platform high-score persistence
* `*_test.go` — Unit tests for physics, AABBs, jump buffer, monotonic motion, audio decode, fonts, mute toggle, and storage round-trip

## Visual Asset Pipeline
All images under `assets/` were generated specifically for this port using a shared folk-farm storybook sticker/collage direction, anchored to the palette established by `scoreboard.png`:

* **Palette:** Pale sage-gray sky (`#C8D4D1`), ivory clouds (`#F8F4E6`), electric-cyan rim accents (`#00D8D8`), muted moss green (`#4E6E4E`), barn-roof terracotta (`#B35346`), cream parchment (`#F6F0DC`), rooster-badge yellow (`#FFE600`), bold dark charcoal ink outlines (`#1D2421`).
* **Background removal & cropping:** Generated JPEGs on flat pure white (`#FFFFFF`) were processed with an **edge flood-fill** Go utility (clearing only exterior white connected to the image edges so white sticker borders and interior cream/white details stay opaque), then tightly cropped to the opaque bounding box.
* **Sprite sheet segmentation:** Multi-frame strips (`donkey-dash.png`, `donkey-jump.png`) were automatically segmented by vertical alpha projection, each frame scaled proportionally with area-averaging resampling, and **bottom-aligned** inside fixed `106×96` cells so hooves share a consistent baseline.
* **Seamless landscape tiling:** `map.png` (`786×256` after top-edge sky masking) was rebuilt as a mirror-tiled pair (`[tile | flipH(tile)]`, `1572×256`), guaranteeing a `0` RGBA wrap-edge delta across hills, fences, and dirt track.
* **Ground alignment:** The sandy-ochre dirt band inside `map.png` (drawn at `y = 464..720`) was measured at **`world y = 657..689`** (center `673`). Donkey (`pinkieBaseY = 625`, hoof offset `+48`) and goat (`y = 637`, hoof offset `+36`) both sit directly on `y = 673`; rooster flies at `y = 355` near the `~275 px` jump apex.

| Asset | Dimensions | Details |
| :--- | :--- | :--- |
| `scoreboard.png` | `520×127` | Riveted 5-slot farm signboard plaque; slot centers measured at `0.1492, 0.3258, 0.5021, 0.6792, 0.8558` |
| `clouds.png` | `1280×720` | Opaque sage-gray sky with cyan-rimmed cumulus clouds framing an open center |
| `map.png` | `1572×256` | Mirror-tiled hills, terracotta barns, wooden fences, and dirt track |
| `logo.png` | `204×260` | Riveted barn-shield crest with donkey profile |
| `donkey-dash.png` | `318×96` | 3-frame grounded gallop cycle (`106×96` per frame), driven by `groundOffset` |
| `donkey-jump.png` | `212×96` | 2-frame jump sheet (`106×96` per frame): oversized camera-facing head, crossed eyes, tongue waggling up/down |
| `donkey-oops.png` | `106×96` | Oversized camera-facing head with spiral dizzy eyes and cyan star accent |
| `goat.png` | `96×72` | Charging dark-charcoal goat with terracotta bell collar and cyan rim highlight |
| `rooster.png` | `72×72` | Golden-yellow enamel rooster coin badge |

## Audio Pipeline
* All four embedded audio files are **44.1 kHz mono OGG Vorbis** (`ebiten/v2/audio/vorbis`), avoiding `go-mp3`'s lack of support for the original 11,025 Hz MPEG-2.5 MP3 files.
* `gameover.ogg` is an original **synthesized 8-bit collision SFX** (`1.35 s`, generated programmatically as PCM WAV and encoded with `ffmpeg`): pitch-dropping thud + quantized noise, `17.5 Hz` tremolo goat bleat, and rising/falling donkey bray (`hee-haw`), quantized to 28 amplitude levels.
* Loudness was normalized with `ffmpeg loudnorm` (music target `-16 LUFS`, SFX target `-14 LUFS`, true peak `-1.5 dBTP`).
