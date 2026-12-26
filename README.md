# Refactor Donkey

> **AI-Generated Modernization:** All modernized code, 10-layer parallax art, 196 foreground stickers, themed music/ambience, and character voiceovers in `modern-donkey/` and `/play/` were generated and iterated with AI assistance.

## Play in the Browser
- **WebAssembly Build:** [`/play/`](./play/) (compiles `modern-donkey/go-ebitengine/` directly to WASM with all assets embedded).

## Controls
- `Space` / `ArrowUp` / `Click`: Jump (press again midair for a higher-pitched double jump)
- `A–Z`: Shoot flipped-up stickers, 2-letter golden keys (unlocked by hitting roosters), and the 3-letter `1UP` heart
- `0`: Mute / Unmute audio
- `-` / `=`: Lower / Raise master volume
- `1`: Skip to next level

## Go + Ebitengine Features (`modern-donkey/go-ebitengine/`)
- **7 Themed Levels:** Folk, Synth, GoldRush, Ragtime, FiddleHyb, Polka, and the Original 2015 psychedelic finale (90s).
- **10-Layer Parallax & 196 Stickers:** Zero-repeat foreground stickers and tilted wooden signs per level, with drop shadows and atmospheric particles.
- **Dynamic Enemies & Power-Ups:** Goats brake, telegraph, charge, and hop; level-themed power-up orbs drop from the sky for 7.5s (15s on Level 7) of goat-defeating powers.
- **Tally, Goat Pile & 3D Trophy Room:** Animated split-flap level tally with shrinking pyramid piles, end-of-run 4-quadrant collection, falling goat-pile finale with voiceover, and spotlit 3D trophy room.

## Run Locally
```sh
cd modern-donkey/go-ebitengine
go run .
```
