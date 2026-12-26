// Modern TypeScript + Canvas port of cycle23/refactor-donkey (originally 2015 RxJS + React).
// Uses an explicit state machine + fixed 30 Hz step accumulator instead of zipArray/scan/setTimeout.

const WORLD_W = 1280;
const WORLD_H = 720;
const STEP_SEC = 1 / 30;
const HIGH_SCORE_KEY = "donkey-highscore";

const PINKIE_BASE_X = 160;
const PINKIE_BASE_Y = 460;
const GRAVITY = 0.88;
const JUMP_VY = -22;
const LEVEL_SECONDS = 30;
const STARTING_LIVES = 3;
const HIT_DIST = 100;

interface Pinkie {
  x: number;
  y: number;
  vy: number;
}

interface Hater {
  x: number;
  y: number;
  vx: number;
  factor: number;
}

interface Coin {
  x: number;
  y: number;
  vx: number;
  vy: number;
  points: number;
}

type Phase =
  | { kind: "title" }
  | { kind: "playing" }
  | { kind: "level_clear"; timer: number }
  | { kind: "hit"; timer: number }
  | { kind: "game_over" };

interface GameState {
  phase: Phase;
  pinkie: Pinkie;
  hater: Hater;
  coin: Coin;
  lives: number;
  level: number;
  frames: number;
  seconds: number;
  score: number;
  highScore: number;
  groundOffset: number;
  jumpQueued: boolean;
}

function loadHighScore(): number {
  const raw = Number(localStorage.getItem(HIGH_SCORE_KEY) ?? "0");
  return Number.isFinite(raw) && raw > 0 ? raw : 0;
}

function saveHighScore(score: number): void {
  if (score > loadHighScore()) {
    localStorage.setItem(HIGH_SCORE_KEY, String(score));
  }
}

function initialHater(factor = 0): Hater {
  return { x: 1600, y: 440, vx: -12 - factor * 2, factor };
}

function initialCoin(points = 0): Coin {
  const vx = points === 0 ? -8 : -8 * ((points + 1) / 2);
  return { x: 1600, y: 180, vx, vy: 0, points };
}

function initialState(keepRun?: Pick<GameState, "lives" | "level" | "score" | "highScore">): GameState {
  return {
    phase: { kind: "playing" },
    pinkie: { x: 0, y: 0, vy: 0 },
    hater: initialHater(0),
    coin: initialCoin(0),
    lives: keepRun?.lives ?? STARTING_LIVES,
    level: keepRun?.level ?? 1,
    frames: 0,
    seconds: 0,
    score: keepRun?.score ?? 0,
    highScore: keepRun?.highScore ?? loadHighScore(),
    groundOffset: 0,
    jumpQueued: false,
  };
}

function intersects(ax: number, ay: number, bx: number, by: number): boolean {
  return Math.abs(ax - bx) < HIT_DIST && Math.abs(ay - by) < HIT_DIST;
}

function step(state: GameState): void {
  const { phase } = state;

  if (phase.kind === "title" || phase.kind === "game_over") {
    state.groundOffset = (state.groundOffset + 4) % 80;
    return;
  }

  if (phase.kind === "level_clear") {
    phase.timer -= STEP_SEC;
    if (phase.timer <= 0) {
      const next = initialState({
        lives: state.lives,
        level: state.level + 1,
        score: state.score,
        highScore: state.highScore,
      });
      Object.assign(state, next);
    }
    return;
  }

  if (phase.kind === "hit") {
    state.pinkie.y += state.pinkie.vy;
    state.pinkie.vy += 0.5;
    phase.timer -= STEP_SEC;
    if (phase.timer <= 0) {
      if (state.lives <= 0) {
        saveHighScore(state.score);
        state.highScore = Math.max(state.highScore, state.score);
        state.phase = { kind: "game_over" };
      } else {
        const next = initialState({
          lives: state.lives,
          level: state.level,
          score: 0,
          highScore: state.highScore,
        });
        Object.assign(state, next);
      }
    }
    return;
  }

  // phase.kind === "playing"
  state.frames += 1;
  state.groundOffset = (state.groundOffset + 8 + state.hater.factor) % 80;

  if (state.frames % 30 === 0) {
    state.seconds += 1;
    if (state.seconds >= LEVEL_SECONDS) {
      state.pinkie.vy = JUMP_VY;
      state.phase = { kind: "level_clear", timer: 1.8 };
      return;
    }
  }

  // Player physics
  state.pinkie.y += state.pinkie.vy;
  state.pinkie.vy += GRAVITY;
  if (state.pinkie.y >= 0 && state.pinkie.vy > 0) {
    state.pinkie.y = 0;
    state.pinkie.vy = 0;
  }
  if (state.jumpQueued && state.pinkie.y === 0) {
    state.pinkie.vy = JUMP_VY;
  }
  state.jumpQueued = false;

  // Hater physics (donkey.hater.js)
  state.hater.vx = -12 - state.hater.factor * 2;
  state.hater.x += state.hater.vx;
  if (state.hater.x < -300) {
    state.hater = initialHater(state.hater.factor + 1);
  }

  // Coin physics (donkey.coin.js)
  state.coin.x += state.coin.vx;
  state.coin.y += state.coin.vy;
  if (state.coin.vy < 0) {
    state.coin.vy *= 2;
  }

  const px = PINKIE_BASE_X + state.pinkie.x;
  const py = PINKIE_BASE_Y + state.pinkie.y;

  if (state.coin.vy === 0 && intersects(state.coin.x, state.coin.y, px, py)) {
    state.coin.vx = 0;
    state.coin.vy = -1;
    state.coin.points += state.hater.factor + 1;
    state.hater.factor = state.coin.points;
    state.score = state.coin.points;
    if (state.score > state.highScore) {
      state.highScore = state.score;
      saveHighScore(state.highScore);
    }
  }

  if (state.coin.x < -300) {
    state.hater.factor = 0;
    state.coin = initialCoin(0);
  } else if (state.coin.y < -1000) {
    state.coin = initialCoin(state.coin.points);
  }

  // Hater collision
  if (intersects(state.hater.x, state.hater.y, px, py)) {
    state.lives -= 1;
    state.pinkie.vy = -20;
    state.phase = { kind: "hit", timer: 1.8 };
  }
}

function draw(ctx: CanvasRenderingContext2D, state: GameState): void {
  // Sky
  const grad = ctx.createLinearGradient(0, 0, 0, WORLD_H);
  grad.addColorStop(0, "#1d2547");
  grad.addColorStop(1, "#323d6b");
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, WORLD_W, WORLD_H);

  // Ground
  ctx.fillStyle = "#2c8c58";
  ctx.fillRect(0, PINKIE_BASE_Y + 72, WORLD_W, WORLD_H);
  ctx.fillStyle = "#216e45";
  for (let x = -state.groundOffset; x < WORLD_W + 80; x += 80) {
    ctx.fillRect(x, PINKIE_BASE_Y + 72, 40, 14);
  }

  // Coin
  ctx.save();
  ctx.fillStyle = "#ffd166";
  ctx.beginPath();
  ctx.arc(state.coin.x, state.coin.y, 28, 0, Math.PI * 2);
  ctx.fill();
  ctx.fillStyle = "#5c4300";
  ctx.font = "bold 20px system-ui";
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(String(state.coin.points), state.coin.x, state.coin.y);
  ctx.restore();

  // Hater
  ctx.save();
  ctx.fillStyle = "#ef476f";
  ctx.fillRect(state.hater.x - 42, state.hater.y - 36, 84, 72);
  ctx.fillStyle = "#ffffff";
  ctx.font = "bold 22px system-ui";
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(String(state.hater.factor), state.hater.x, state.hater.y);
  ctx.restore();

  // Pinkie
  const px = PINKIE_BASE_X + state.pinkie.x;
  const py = PINKIE_BASE_Y + state.pinkie.y;
  ctx.save();
  ctx.fillStyle = state.phase.kind === "hit" ? "#ff99aa" : "#ff66b3";
  ctx.fillRect(px - 36, py - 36, 72, 72);
  ctx.fillStyle = "#1b1426";
  ctx.font = "bold 20px system-ui";
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(String(state.seconds), px, py);
  ctx.restore();

  // HUD
  ctx.fillStyle = "#f4f6fb";
  ctx.font = "600 22px system-ui";
  ctx.textAlign = "left";
  ctx.fillText(
    `Score: ${state.score}   High: ${state.highScore}   Level: ${state.level}   Lives: ${state.lives}   Factor: ${state.hater.factor}`,
    28,
    40
  );

  // Overlays
  if (state.phase.kind !== "playing") {
    ctx.fillStyle = "rgba(15, 18, 32, 0.55)";
    ctx.fillRect(0, 0, WORLD_W, WORLD_H);
    ctx.fillStyle = "#ffffff";
    ctx.textAlign = "center";
    ctx.font = "bold 52px system-ui";
    const headline =
      state.phase.kind === "title"
        ? "Refactor Donkey (TS + Canvas)"
        : state.phase.kind === "level_clear"
        ? `Level ${state.level} Clear!`
        : state.phase.kind === "hit"
        ? "Ouch!"
        : `Game Over — Score ${state.score}`;
    ctx.fillText(headline, WORLD_W / 2, WORLD_H / 2 - 20);
    if (state.phase.kind === "title" || state.phase.kind === "game_over") {
      ctx.font = "24px system-ui";
      ctx.fillStyle = "#d0d7f5";
      ctx.fillText("Press Space / ArrowUp or Click to Play", WORLD_W / 2, WORLD_H / 2 + 34);
    }
  }
}

const canvas = document.getElementById("game") as HTMLCanvasElement;
const ctx = canvas.getContext("2d");
if (!ctx) throw new Error("2D canvas context unavailable");

const state: GameState = { ...initialState(), phase: { kind: "title" } };

function triggerAction(): void {
  if (state.phase.kind === "title" || state.phase.kind === "game_over") {
    Object.assign(state, initialState({ lives: STARTING_LIVES, level: 1, score: 0, highScore: state.highScore }));
  } else if (state.phase.kind === "playing") {
    state.jumpQueued = true;
  }
}

window.addEventListener("keydown", (e) => {
  if (e.code === "Space" || e.code === "ArrowUp" || e.code === "Enter") {
    e.preventDefault();
    triggerAction();
  }
});
canvas.addEventListener("pointerdown", () => triggerAction());

let lastTime = performance.now();
let accumulator = 0;

function loop(now: number): void {
  const dt = Math.min((now - lastTime) / 1000, 0.1);
  lastTime = now;
  accumulator += dt;

  while (accumulator >= STEP_SEC) {
    step(state);
    accumulator -= STEP_SEC;
  }

  draw(ctx!, state);
  requestAnimationFrame(loop);
}

requestAnimationFrame(loop);
