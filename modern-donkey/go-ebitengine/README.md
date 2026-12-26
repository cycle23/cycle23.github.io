# Go + Ebitengine (`modern-donkey/go-ebitengine`)

Actively developed native port of `refactor-donkey`, built with **Go** and **Ebitengine v2**. Ships as a single self-contained executable using `//go:embed` for all imagery, audio, and fonts. Runs **100% offline** with no external or AI API calls at runtime.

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
* `M` — Toggle audio mute (music + SFX + voice)
* `N` — Cheat key: skip directly to the next level (cycles across all 7 song-themed levels)
* `G` / `Shift+G` — Cycle graphics pack forward/backward (starts on **`Smooth`** = cartoon donkey + 10-layer painted scenes + smooth goat & rooster; `Sticker` → `Original` → `Smooth`)

> Music, SFX, and voiceover banks are automatically paired per level (no manual `[B]`/`[S]`/`[V]` sound toggles in the current build).

## 7-Level, 10-Layer Parallax Architecture
Every song in `audio.go` has its own dedicated level (`1`–`7`): **L1 Folk**, **L2 Synth**, **L3 GoldRush**, **L4 Psychedelic (`Original` track)**, **L5 Ragtime**, **L6 FiddleHyb**, and **L7 Polka**. Each level uses its own AudioGen ambient bed (`amb_l1_farm.ogg`–`amb_l7_alpine.ogg`), seamless hand-painted vista, transparent cloud overlay, and 10 depth layers rendered back-to-front (`worldW = 1280`, `worldH = 720`, `groundY = 673`, base speed `240 px/s`):

| Layer | Rate | Asset | Repeat @ `240 px/s` | Visual Role |
| :--- | :--- | :--- | :--- | :--- |
| **L1** | `0.02×` | `assets/levels/bg_l{1..7}_*.png` | `267 s` | Seamless cosine wrap-blended gouache/watercolor vista (L4 uses the true original 2015 `orig/map.png` hills + `RGB(201,212,210)` sky) |
| **L2** | `0.06×` | `assets/layers/l{1..7}_L2_clouds.png` | `88.9 s` | 7 unique cloud sets (6 Nano Banana renders + L4 original 2015 cyan/white clouds), sky keyed to alpha `0`, drawn at `1.0` opacity |
| **L3** | `0.12×` | `assets/layers/l{1..7}_L3_far.png` | `55.6 s` | Far mountains/mesas/skyline (RGB-only `GaussianBlur 2.0`, monotonic solid opacity below skyline) |
| **L4** | `0.22×` | `assets/layers/l{1..7}_L4_midfar.png` | `41.7 s` | Mid-far rolling hills/cliffs/rooftops (RGB-only `GaussianBlur 1.0`, monotonic solid opacity below skyline) |
| **L5** | `0.38×` | `assets/layers/l{1..7}_L5_mid.png` | `35.1 s` | Midground full-sized painted buildings & terrain (valley-cut solid stitch, zero ghosting) |
| **L6** | `0.56×` | `assets/layers/l{1..7}_L6_midnear.png` | `30.5 s` | Mid-near trees, porches, fences, gardens & bridges (valley-cut solid stitch, zero ghosting) |
| **L7** | `0.78×` | `assets/layers/l{1..7}_L7_near_{a,b}.png` | `32.0 s` | Near roadside grass, wildflowers & low walls (monotonic solid opacity below skyline) |
| **L8** | `1.00×` | `assets/layers/l{1..7}_L8_path_{a,b}.png` | `30.0 s` | Flat overhead gouache road + undulating turf verges (`y = 632..720`, top `10 px` feathered) |
| **L9** | `0.96×` | `assets/props/*.png` (196 unique stickers) + Go-rendered signs | `41.7 s` | **Zero repeats per level:** 28 unique foreground stickers + 12 unique tilted (`±7°`) multi-font wooden signs (`40` items/level, lazy-loaded per level) |
| **L10** | gameplay | `render.go` | — | Donkey, goat, rooster + scoreboard, clock dial & countdown |

Layers L3–L8 and the 173 new Layer 9 stickers are generated locally on RTX 5080 via **`stabilityai/sdxl-turbo`** (`fp16`, `diffusers`), while L2's 6 new cloud sets (L1, L2, L3, L5, L6, L7) are rendered via Antigravity **`image-generator`** (**Nano Banana**). L3–L7 enforce monotonic solid opacity below each column's skyline (`0%` interior holes, `0%` bottom gaps, `<= 3.5%` semi-transparent edge anti-aliasing), verified by `TestTenLayerAssetsDecodeAndSizes`. Every GPU texture stays `<= 4096 px` wide; per-level layers and stickers load lazily on demand via `gameAssets.levelLayers()`.

### High-Score Persistence
Saved to `os.UserConfigDir()/refactor-donkey/highscore.txt` (on Windows: `%APPDATA%\refactor-donkey\highscore.txt`). Higher scores overwrite; corrupt or missing files fall back cleanly to `0`.

## Module Layout
* `main.go` — Window setup, `Monitor().DeviceScaleFactor()` sizing (1:1 physical pixels on HiDPI displays), resizable window, `ebiten.RunGame`
* `constants.go` — Logical `1280×720` canvas, measured dirt-track baseline (`groundY = 673`), 60 Hz `px/s` physics constants, AABB hitboxes
* `state.go` — `phase` enum, `entity`/`game` structs, constructors, `pinkiePos`, `intersectsAABB`
* `update.go` — Native 60 Hz loop, jump buffer, variable jump height, squash-and-stretch relaxation, collision and state transitions, stride-triggered `hoof` events
* `render.go` — Custom scoreboard HUD, dark-ink typography, outlined entity pill badges, feet-pivoted sprite squash/stretch, hit screen-shake
* `assets.go` — `//go:embed assets/*.png assets/audio/*.ogg`, distance-coupled `dashFrame`, 2-frame airborne `jumpFrame`
* `audio.go` — `ebiten/v2/audio/vorbis` decoder, looping music, one-shot SFX, mute state
* `fonts.go` — Embedded `goregular` / `gobold` TTF faces via Ebitengine `text/v2`
* `storage.go` — Cross-platform high-score persistence
* `*_test.go` — Unit tests for physics, AABBs, jump buffer, monotonic motion, audio decode, fonts, mute toggle, and storage round-trip

## AI & Tooling Provenance (How Everything Was Made)
No generative model or external API is called by the game itself. At **development time**, this port was built inside **Google Antigravity** using a mix of Gemini models and local deterministic tools:

| Artifact | How It Was Produced | Model / API / Tool |
| :--- | :--- | :--- |
| **Go code, refactors, tests & READMEs** | Iterative pair-programming inside Antigravity | **Gemini Neon** and **Gemini Helium** (with **Gemini Flash** for earlier browser checks) |
| **Visual art (`assets/*.png`)** | Text-to-image generation of raw `.jpg` frames on `#FFFFFF` backgrounds, then processed locally into transparent game-ready PNGs | Antigravity **`image-generator`** subagent (powered by **Nano Banana**), followed by local **Go** stdlib scripts (`image/jpeg`, `image/png`) and **`ffmpeg`** |
| **Audio — Synth bank (`coldwet.ogg`, `hoof.ogg`, `coin.ogg`, `jump.ogg`, `gameover.ogg`)** | Programmatic DSP synthesis written as raw 44.1 kHz stereo PCM WAVs, then encoded and loudness-normalized locally | Local **Node.js** DSP script + local **`ffmpeg`** (`libvorbis`, `loudnorm`) |
| **Audio — MusicGen bank (`music_folk.ogg`, `music_goldrush.ogg`)** | Locally generated 24 s stereo folk/gold-rush loops on RTX 5080 (`sm_120`), 1.5 s crossfade-looped & normalized | **`facebook/musicgen-stereo-medium`** (`audiocraft 1.3.0`, PyTorch `2.11.0+cu128`, CC-BY-NC 4.0 weights) + **`ffmpeg`** |
| **Audio — AudioGen SFX bank (`ag_*.ogg`)** | Locally generated farm foley & animal SFX on RTX 5080, trimmed, layered (`bonk` + `goat` + `donkey`), & normalized | **`facebook/audiogen-medium`** (`audiocraft 1.3.0`, PyTorch `2.11.0+cu128`, CC-BY-NC 4.0 weights) + **`ffmpeg`** |
| **Audio — Gold Miner voice banks (`miner_custom_*.ogg`, `miner_algenib_*.ogg`)** | Free-tier TTS voiceovers (`Off` by default; toggle with `[V]`), silence-trimmed & normalized | **Gemini API `gemini-3.8-flash-tts`** via `gemini-api` CLI (`voice_btlk9t3yq915` high-pitched whistly/nasal miner + prebuilt `Algenib`) + **`ffmpeg`** |
| **Audio — Original bank (`orig_coldwet.ogg`, `orig_coin.ogg`, `orig_jump.ogg`, `orig_gameover.ogg`)** | Original 2015 `media/` music and coin/jump SFX (copyrighted original `gameover` line excluded; paired with safe synthesized 8-bit collision SFX) | Re-encoded & normalized locally via **`ffmpeg`** (`libvorbis`, `loudnorm`) |
| **Visual art — Original pack (`assets/orig/*.png`)** | Optimized copies of the original 2015 photos/backgrounds (from `ts-canvas/public/assets/`), toggleable live with `[G]` | Local Lanczos PNG optimization from PR #7 |
| **Fonts** | Standard bundled Go fonts (no AI generation) | `golang.org/x/image/font/gofont/{goregular,gobold}` |

## Visual Asset Pipeline
Every image under `assets/` was generated via the `image-generator` subagent (Nano Banana) using a shared folk-farm storybook sticker/collage prompt style anchored to `scoreboard.png`:

* **Palette:** Pale sage-gray sky (`#C8D4D1`), ivory clouds (`#F8F4E6`), electric-cyan rim accents (`#00D8D8`), muted moss green (`#4E6E4E`), barn-roof terracotta (`#B35346`), cream parchment (`#F6F0DC`), rooster-badge yellow (`#FFE600`), bold dark charcoal ink outlines (`#1D2421`).
* **Local post-processing (Go stdlib):**
  * **Edge flood-fill masking:** Clears only exterior near-white (`RGB ≥ 240`) connected to image borders, keeping white sticker borders and interior cream/white details opaque.
  * **Tight cropping & area-averaging downscale:** Crops to the opaque bounding box and scales proportionally with alpha-weighted area averaging.
  * **Sprite-sheet segmentation:** Automatically detects horizontal opaque spans via vertical alpha projection (`donkey-dash.png` = 3 frames, `donkey-jump.png` = 2 frames) and bottom-aligns each frame in a `106×96` cell so hooves share one baseline.
  * **Seamless tiling:** `map.png` (`786×256` after top-edge sky masking) is mirror-tiled (`[tile | flipH(tile)]`, `1572×256`), giving a `0` RGBA wrap-edge delta.
  * **Ground alignment:** The dirt band inside `map.png` (drawn at `y = 464..720`) was measured at **`world y = 657..689`** (center `673`). Donkey (`pinkieBaseY = 625`, hoof offset `+48`) and goat (`y = 637`, hoof offset `+36`) both sit on `y = 673`; rooster flies at `y = 355`.

| Asset | Dimensions | Details |
| :--- | :--- | :--- |
| `scoreboard.png` | `520×127` | Riveted 5-slot farm signboard plaque; slot centers measured at `0.1492, 0.3258, 0.5021, 0.6792, 0.8558` |
| `clouds.png` | `1280×720` | Opaque sage-gray sky with cyan-rimmed cumulus clouds framing an open center |
| `map.png` | `1572×256` | Mirror-tiled hills, terracotta barns, wooden fences, and dirt track |
| `logo.png` | `204×260` | Riveted barn-shield crest with donkey profile |
| `donkey-dash.png` | `318×96` | 3-frame grounded gallop cycle (`106×96` per frame), driven by `groundOffset` |
| `donkey-jump.png` | `212×96` | 2-frame jump sheet (`106×96` per frame): oversized front-facing grinning head, crossed eyes, tongue waggling up-left / down-right |
| `donkey-oops.png` | `106×96` | Oversized 3/4 camera-facing head with spiral dizzy eyes and cyan star accent |
| `goat.png` | `96×72` | Charging dark-charcoal goat with terracotta bell collar and cyan rim highlight |
| `rooster.png` | `72×72` | Golden-yellow enamel rooster coin badge |

## Audio Pipeline (Local DSP — No Audio AI)
All five embedded audio files are **44.1 kHz stereo OGG Vorbis** (`ebiten/v2/audio/vorbis`), synthesized from scratch in Node.js (Karplus-Strong plucked strings, 2-pole biquad bandpass/lowpass filters, vocal formant filtering, stereo damped-comb room reverb, soft `tanh` saturation, `5.8 kHz` high-cut warmth), then encoded and normalized with `ffmpeg loudnorm` (`-q:a 6`, true peak `-1.0 dBTP`):

| File | Duration | Size | Mean / Max (`volumedetect`) | Synthesis Description |
| :--- | :--- | :--- | :--- | :--- |
| `coldwet.ogg` | `15.00 s` | 191 KB | `-16.2 dB` / `-7.5 dB` | Seamless `128 BPM` loop: Karplus-Strong bass (center), banjo chords (left), shaker + flute melody (right) |
| `hoof.ogg` | `0.26 s` | 10 KB | `-15.6 dB` / `-1.0 dB` | Warm woody coconut-clop hoofbeat, triggered on every grounded stride transition |
| `jump.ogg` | `0.68 s` | 12 KB | `-12.9 dB` / `-1.3 dB` | Low-mid takeoff thump + elastic damped-FM boing + rounded rising chirp |
| `coin.ogg` | `0.94 s` | 20 KB | `-16.2 dB` / `-1.0 dB` | C-major marimba chime arpeggio layered with a bandpass rooster chirp |
| `gameover.ogg` | `1.95 s` | 34 KB | `-15.5 dB` / `-0.9 dB` | Slapstick bonk, formant goat bleat (right), formant donkey *"hee-haw"* bray (left), panning dizzy chimes |
