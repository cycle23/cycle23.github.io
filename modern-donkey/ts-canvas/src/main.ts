import { loadAssets } from "./assets.js";
import { GameAudio } from "./audio.js";
import { JUMP_BUFFER_SEC, STARTING_LIVES, STEP_SEC } from "./constants.js";
import { captureSnapshot, draw } from "./render.js";
import { createRound } from "./state.js";
import { loadHighScore } from "./storage.js";
import type { GameState } from "./types.js";
import { step } from "./update.js";

const canvas = document.getElementById("game") as HTMLCanvasElement;
const ctx = canvas.getContext("2d");
if (!ctx) throw new Error("2D canvas context unavailable");

const assets = loadAssets();
const audio = new GameAudio();

let state: GameState = {
  ...createRound(STARTING_LIVES, 1, 0, loadHighScore()),
  phase: { kind: "title" },
};
let prev = captureSnapshot(state);

function handleAction(): void {
  if (state.phase.kind === "title" || state.phase.kind === "game_over") {
    state = createRound(STARTING_LIVES, 1, 0, state.highScore);
    prev = captureSnapshot(state);
    audio.playMusic();
  } else if (state.phase.kind === "playing") {
    state.jumpBuffer = JUMP_BUFFER_SEC;
    state.jumpHeld = true;
  }
}

window.addEventListener("keydown", (e) => {
  if (e.code === "KeyM") {
    audio.toggleMute();
    return;
  }
  if (e.code === "Space" || e.code === "ArrowUp" || e.code === "Enter") {
    e.preventDefault();
    if (!e.repeat) handleAction();
  }
});
window.addEventListener("keyup", (e) => {
  if (e.code === "Space" || e.code === "ArrowUp" || e.code === "Enter") {
    state.jumpHeld = false;
  }
});
canvas.addEventListener("pointerdown", handleAction);
window.addEventListener("pointerup", () => {
  state.jumpHeld = false;
});

let lastTime = performance.now();
let accumulator = 0;

function loop(now: number): void {
  const dt = Math.min((now - lastTime) / 1000, 0.1);
  lastTime = now;
  accumulator += dt;

  while (accumulator >= STEP_SEC) {
    prev = captureSnapshot(state);
    state = step(state);
    audio.playEvents(state.events);
    if (state.phase.kind === "game_over") audio.stopMusic();
    accumulator -= STEP_SEC;
  }

  draw(ctx!, state, assets, prev, accumulator / STEP_SEC, now / 1000, audio.isMuted());
  requestAnimationFrame(loop);
}

requestAnimationFrame(loop);
