# Modern Donkey — 3 Ports of `refactor-donkey`

Side-by-side rewrites of the original 2015 RxJS + React + jQuery [`../refactor-donkey`](../refactor-donkey), replacing `zipArray`/`scan`/`.connect()`, `React.renderComponent`, cookies, and `location.reload(true)` with an explicit **state machine** and a **fixed-timestep game loop** (30 Hz logic matching the original).

## Shared Game Rules (Faithful to 2015 Original)
* **Controls:** `Space` / `ArrowUp` (or tap/click) to jump; `Space` / `Enter` to start or restart.
* **Player (Pinkie):** `baseY = 320`, jump `vy = -22`, gravity `vy += 0.88`, `3` lives, `30`s survival clears a level.
* **Hater:** Starts at `x = 1600, y = 300`, speed `vx = -12 - (factor * 2)`. Going off-screen left (`x < -300`) increments `factor` by `1` and respawns.
* **Coin:** Starts at `x = 1600, y = 40`, speed `vx = -8`.
  * Hit: floats up (`vx = 0, vy = -1`, then `vy *= 2`), `points += factor + 1`, sets `factor = points`.
  * Missed left (`x < -300`): resets `points = 0` and `factor = 0`.
  * Exited top (`y < -1000`): respawns faster (`vx = -8 * (points + 1) / 2`), keeping `points`.
* **Collision:** `|cx - px| < 100 && |cy - py| < 100` (matching `donkey.utils.js`).

## Ports

| Folder | Stack | Key Modern Pattern | Run Command |
| :--- | :--- | :--- | :--- |
| [`ts-canvas/`](ts-canvas/) | TypeScript + HTML5 Canvas | Discriminated union state machine + `requestAnimationFrame` + fixed 30 Hz accumulator + `localStorage` | `npm install && npm run build`, then open `index.html` (or `npm run dev`) |
| [`go-ebitengine/`](go-ebitengine/) | Go + Ebitengine v2 | Value struct state + `Update()`/`Draw()`/`Layout()` interface | `go mod tidy && go run .` |
| [`rust-macroquad/`](rust-macroquad/) | Rust + macroquad | Exhaustive `enum Phase` + async frame loop with fixed accumulator | `cargo run --release` |

> **Note:** On this machine, `node`/`npm`, `go`, and `cargo`/`rustc` are not installed yet. Install whichever toolchain(s) you want to run or compile (`winget install OpenJS.NodeJS.LTS`, `winget install GoLang.Go`, `winget install Rustlang.Rustup`).
