# Modern Donkey — 3 Modular Ports of `refactor-donkey`

Side-by-side rewrites of the original 2015 RxJS + React + jQuery [`../refactor-donkey`](../refactor-donkey), replacing `zipArray`/`scan`/`.connect()`, `React.renderComponent`, cookies, and `location.reload(true)` with an explicit **state machine**, **fixed-timestep game loop** (30 Hz logic), and clean **multi-file module separation**.

## Shared Layout Pattern
Each port splits responsibilities cleanly across dedicated modules:
* `constants` — world dimensions, physics, and timing constants
* `state` (`types` + `storage` in TS) — entities, phase enum/union, constructors, collision helper
* `update` — phase dispatch + focused single-responsibility physics helpers
* `render` — background, entities, HUD, overlay
* `main` — bootstrap, input, and main loop

## Ports

| Folder | Stack | Files | Run Command |
| :--- | :--- | :--- | :--- |
| [`ts-canvas/`](ts-canvas/) | TypeScript + HTML5 Canvas | `src/{constants,types,storage,state,update,render,main}.ts` | `npm install && npm run build`, then open `index.html` (or `npm run dev`) |
| [`go-ebitengine/`](go-ebitengine/) | Go + Ebitengine v2 | `{constants,state,update,render,main}.go` | `go mod tidy && go run .` |
| [`rust-macroquad/`](rust-macroquad/) | Rust + macroquad | `src/{constants,state,update,render,main}.rs` | `cargo run --release` |

## Shared Game Rules (Faithful to 2015 Original)
* **Controls:** `Space` / `ArrowUp` (or tap/click) to jump; `Space` / `Enter` to start or restart.
* **Player (Pinkie):** `baseY = 460` (normalized), jump `vy = -22`, gravity `vy += 0.88`, `3` lives, `30`s survival clears a level.
* **Hater:** `vx = -12 - (factor * 2)`. Exiting left (`x < -300`) increments `factor` by `1` and respawns.
* **Coin:** `vx = -8`.
  * Hit: floats up (`vx = 0, vy = -1`, then `vy *= 2`), `points += factor + 1`, sets `factor = points`.
  * Missed left (`x < -300`): resets `points = 0` and `factor = 0`.
  * Exited top (`y < -1000`): respawns faster (`vx = -8 * (points + 1) / 2`), keeping `points`.
* **Collision:** `|cx - px| < 100 && |cy - py| < 100` (matching `donkey.utils.js`).
