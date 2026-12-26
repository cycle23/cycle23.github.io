# Modern Donkey — 3 Ports of `refactor-donkey`

Side-by-side rewrites of the original 2015 RxJS + React + jQuery [`../refactor-donkey`](../refactor-donkey), replacing `zipArray`/`scan`/`.connect()`, `React.renderComponent`, cookies, and `location.reload(true)` with an explicit **state machine**, fixed **60 Hz real-world physics (`px/s`, `px/s²`)**, and modular multi-file separation.

## Status of the Three Ports

| Folder | Stack | Status | Run Command | Test Command |
| :--- | :--- | :--- | :--- | :--- |
| [`go-ebitengine/`](go-ebitengine/) | Go + Ebitengine v2 | **Active** — continues evolving past the parity baseline (custom scoreboard, regenerated folk-farm art, normalized audio, HiDPI sizing). See [`go-ebitengine/README.md`](go-ebitengine/README.md). | `go run .` | `go test -v ./...` |
| [`ts-canvas/`](ts-canvas/) | TypeScript + HTML5 Canvas | **Baseline (PR #8)** — frozen at parity with 60 Hz physics, sprite-aligned AABBs, jump buffer, variable jump height, squash/stretch, stride-coupled animation, `[M]` mute, hit shake, and `localStorage` high score. | `npx.cmd vite` | `npm.cmd test` |
| [`rust-macroquad/`](rust-macroquad/) | Rust + macroquad | **Baseline (PR #8)** — frozen at parity with 60 Hz physics, sprite-aligned AABBs, jump buffer, variable jump height, squash/stretch, stride-coupled animation, embedded assets, and `%APPDATA%` high score. | `cargo run` | `cargo test` |

## Shared Architecture Pattern
Each port splits responsibilities cleanly across dedicated modules:
* `constants` — world dimensions, 60 Hz `px/s` physics constants, and sprite-aligned AABB hitboxes
* `state` (`types` + `storage` in TS) — entities, phase enum/union, constructors, collision helper, high-score persistence
* `update` — phase dispatch + focused physics and rule helpers
* `render` — background, entities, HUD, overlays
* `assets` / `audio` — image loading, frame slicing, music and SFX playback
* `main` — bootstrap, input handling, and main loop

## Shared Gameplay Rules
* **Controls:** `Space` / `ArrowUp` / click to jump (with `0.12 s` jump buffer and variable jump height on early release); `Space` / `Enter` to start or restart; `M` toggles mute in Go and TypeScript.
* **Kinematics (60 Hz):** `JUMP_VY = -660 px/s`, `GRAVITY = 792 px/s²` (~275 px apex), `HATER_BASE_VX = -360 px/s` (`-60 px/s` per `factor`), `ROOSTER_BASE_VX = -240 px/s`, `GROUND_BASE_SPEED = 240 px/s`.
* **Rooster (collectible):** Hit scores `factor + 1`, escalates `factor = points`, and launches upward. Missed left (`x < -300`) resets `points` and `factor` to `0`. Exiting top (`y < -1000`) respawns faster while keeping `points`.
* **Goat (hazard):** Exiting left (`x < -300`) increments `factor` by `1`. Colliding decrements `lives` (starts at `3`); surviving `30 s` advances to the next level.
* **Hitboxes:** Sprite-aligned AABBs padded slightly inward (`donkey 72×68`, `goat 68×54`, `rooster 56×56`).
* **Stride coupling:** Donkey gallop frame is derived from `floor(groundOffset / 31) % 3`, so leg cadence scales with ground speed.

The original 2015 `refactor-donkey/` and `media/` directories are left untouched.
