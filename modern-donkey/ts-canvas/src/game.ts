// Modern TypeScript + Canvas port of cycle23/refactor-donkey (originally 2015 RxJS + React).
// Uses an explicit state machine + fixed 30 Hz step accumulator instead of zipArray/scan/setTimeout.

const WORLD_W = 1280;
const WORLD_H = 720;
const STEP_SEC = 1 / 30;
const HIGH_SCORE_KEY = "donkey-highscore";

const PINKIE_BASE_X = 160;
const PINKIE_BASE_Y = 460;
const GROUND_Y = PINKIE_BASE_Y + 72;
const GRAVITY = 0.88;
const JUMP_VY = -22;
const LEVEL_SECONDS = 30;
const STARTING_LIVES = 3;
const HIT_DIST = 100;
const TRANSITION_SEC = 1.8;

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

// --- State constructors & storage ---

function loadHighScore(): number {
  const raw = Number(localStorage.getItem(HIGH_SCORE_KEY) ?? "0");
  return Number.isFinite(raw) && raw > 0 ? raw : 0;
}

function saveHighScore(score: number): void {
  if (score > loadHighScore()) {
    localStorage.setItem(HIGH_SCORE_KEY, String(score));
  }
}

function createHater(factor = 0): Hater {
  return { x: 1600, y: 440, vx: -12 - factor * 2, factor };
}

function createCoin(points = 0): Coin {
  const vx = points === 0 ? -8 : -8 * ((points + 1) / 2);
  return { x: 1600, y: 180, vx, vy: 0, points };
}

function createRound(
  lives: number,
  level: number,
  score: number,
  highScore: number
): GameState {
  return {
    phase: { kind: "playing" },
    pinkie: { x: 0, y: 0, vy: 0 },
    hater: createHater(0),
    coin: createCoin(0),
    lives,
    level,
    frames: 0,
    seconds: 0,
    score,
    highScore,
    groundOffset: 0,
    jumpQueued: false,
  };
}

function pinkiePos(pinkie: Pinkie): { x: number; y: number } {
  return { x: PINKIE_BASE_X + pinkie.x, y: PINKIE_BASE_Y + pinkie.y };
}

function intersects(ax: number, ay: number, bx: number, by: number): boolean {
  return Math.abs(ax - bx) < HIT_DIST && Math.abs(ay - by) < HIT_DIST;
}

// --- Simulation step (state machine) ---

function step(state: GameState): GameState {
  switch (state.phase.kind) {
    case "title":
    case "game_over":
      state.groundOffset = (state.groundOffset + 4) % 80;
      return state;

    case "level_clear":
      return stepLevelClear(state, state.phase.timer);

    case "hit":
      return stepHit(state, state.phase.timer);

    case "playing":
      return stepPlaying(state);
  }
}

function stepLevelClear(state: GameState, timer: number): GameState {
  const nextTimer = timer - STEP_SEC;
  if (nextTimer <= 0) {
    return createRound(state.lives, state.level + 1, state.score, state.highScore);
  }
  state.phase = { kind: "level_clear", timer: nextTimer };
  return state;
}

function stepHit(state: GameState, timer: number): GameState {
  state.pinkie.y += state.pinkie.vy;
  state.pinkie.vy += 0.5;

  const nextTimer = timer - STEP_SEC;
  if (nextTimer > 0) {
    state.phase = { kind: "hit", timer: nextTimer };
    return state;
  }

  if (state.lives <= 0) {
    saveHighScore(state.score);
    state.highScore = Math.max(state.highScore, state.score);
    state.phase = { kind: "game_over" };
    return state;
  }

  return createRound(state.lives, state.level, 0, state.highScore);
}

function stepPlaying(state: GameState): GameState {
  state.frames += 1;
  state.groundOffset = (state.groundOffset + 8 + state.hater.factor) % 80;

  if (advanceClock(state)) return state;
  updatePinkie(state);
  updateHater(state);
  updateCoin(state);
  checkHaterCollision(state);
  return state;
}

function advanceClock(state: GameState): boolean {
  if (state.frames % 30 !== 0) return false;
  state.seconds += 1;
  if (state.seconds < LEVEL_SECONDS) return false;

  state.pinkie.vy = JUMP_VY;
  state.phase = { kind: "level_clear", timer: TRANSITION_SEC };
  return true;
}

function updatePinkie(state: GameState): void {
  const { pinkie } = state;
  pinkie.y += pinkie.vy;
  pinkie.vy += GRAVITY;

  if (pinkie.y >= 0 && pinkie.vy > 0) {
    pinkie.y = 0;
    pinkie.vy = 0;
  }
  if (state.jumpQueued && pinkie.y === 0) {
    pinkie.vy = JUMP_VY;
  }
  state.jumpQueued = false;
}

function updateHater(state: GameState): void {
  state.hater.vx = -12 - state.hater.factor * 2;
  state.hater.x += state.hater.vx;
  if (state.hater.x < -300) {
    state.hater = createHater(state.hater.factor + 1);
  }
}

function updateCoin(state: GameState): void {
  const { coin } = state;
  coin.x += coin.vx;
  coin.y += coin.vy;
  if (coin.vy < 0) coin.vy *= 2;

  const p = pinkiePos(state.pinkie);
  if (coin.vy === 0 && intersects(coin.x, coin.y, p.x, p.y)) {
    coin.vx = 0;
    coin.vy = -1;
    coin.points += state.hater.factor + 1;
    state.hater.factor = coin.points;
    state.score = coin.points;

    if (state.score > state.highScore) {
      state.highScore = state.score;
      saveHighScore(state.highScore);
    }
  }

  if (coin.x < -300) {
    state.hater.factor = 0;
    state.coin = createCoin(0);
  } else if (coin.y < -1000) {
    state.coin = createCoin(coin.points);
  }
}

function checkHaterCollision(state: GameState): void {
  const p = pinkiePos(state.pinkie);
  if (!intersects(state.hater.x, state.hater.y, p.x, p.y)) return;

  state.lives -= 1;
  state.pinkie.vy = -20;
  state.phase = { kind: "hit", timer: TRANSITION_SEC };
}

// --- Rendering ---

function draw(ctx: CanvasRenderingContext2D, state: GameState): void {
  drawBackground(ctx, state.groundOffset);
  drawCoin(ctx, state.coin);
  drawHater(ctx, state.hater);
  drawPinkie(ctx, state);
  drawHud(ctx, state);
  drawOverlay(ctx, state);
}

function drawBackground(ctx: CanvasRenderingContext2D, groundOffset: number): void {
  const sky = ctx.createLinearGradient(0, 0, 0, WORLD_H);
  sky.addColorStop(0, "#1d2547");
  sky.addColorStop(1, "#323d6b");
  ctx.fillStyle = sky;
  ctx.fillRect(0, 0, WORLD_W, WORLD_H);

  ctx.fillStyle = "#2c8c58";
  ctx.fillRect(0, GROUND_Y, WORLD_W, WORLD_H - GROUND_Y);

  ctx.fillStyle = "#216e45";
  for (let x = -groundOffset; x < WORLD_W + 80; x += 80) {
    ctx.fillRect(x, GROUND_Y, 40, 14);
  }
}

function drawLabel(
  ctx: CanvasRenderingContext2D,
  text: string,
  x: number,
  y: number,
  color: string,
  size = 20
): void {
  ctx.fillStyle = color;
  ctx.font = `bold ${size}px system-ui`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(text, x, y);
}

function drawCoin(ctx: CanvasRenderingContext2D, coin: Coin): void {
  ctx.fillStyle = "#ffd166";
  ctx.beginPath();
  ctx.arc(coin.x, coin.y, 28, 0, Math.PI * 2);
  ctx.fill();
  drawLabel(ctx, String(coin.points), coin.x, coin.y, "#5c4300", 20);
}

function drawHater(ctx: CanvasRenderingContext2D, hater: Hater): void {
  ctx.fillStyle = "#ef476f";
  ctx.fillRect(hater.x - 42, hater.y - 36, 84, 72);
  drawLabel(ctx, String(hater.factor), hater.x, hater.y, "#ffffff", 22);
}

function drawPinkie(ctx: CanvasRenderingContext2D, state: GameState): void {
  const p = pinkiePos(state.pinkie);
  ctx.fillStyle = state.phase.kind === "hit" ? "#ff99aa" : "#ff66b3";
  ctx.fillRect(p.x - 36, p.y - 36, 72, 72);
  drawLabel(ctx, String(state.seconds), p.x, p.y, "#1b1426", 20);
}

function drawHud(ctx: CanvasRenderingContext2D, state: GameState): void {
  ctx.fillStyle = "#f4f6fb";
  ctx.font = "600 22px system-ui";
  ctx.textAlign = "left";
  ctx.textBaseline = "alphabetic";
  ctx.fillText(
    `Score: ${state.score}   High: ${state.highScore}   Level: ${state.level}   Lives: ${state.lives}   Factor: ${state.hater.factor}`,
    28,
    40
  );
}

function overlayMessage(state: GameState): { title: string; subtitle?: string } | null {
  switch (state.phase.kind) {
    case "playing":
      return null;
    case "title":
      return {
        title: "Refactor Donkey (TS + Canvas)",
        subtitle: "Press Space / ArrowUp or Click to Play",
      };
    case "level_clear":
      return { title: `Level ${state.level} Clear!` };
    case "hit":
      return { title: "Ouch!" };
    case "game_over":
      return {
        title: `Game Over — Score ${state.score}`,
        subtitle: "Press Space / ArrowUp or Click to Play",
      };
  }
}

function drawOverlay(ctx: CanvasRenderingContext2D, state: GameState): void {
  const message = overlayMessage(state);
  if (!message) return;

  ctx.fillStyle = "rgba(15, 18, 32, 0.55)";
  ctx.fillRect(0, 0, WORLD_W, WORLD_H);
  drawLabel(ctx, message.title, WORLD_W / 2, WORLD_H / 2 - 20, "#ffffff", 52);

  if (message.subtitle) {
    ctx.fillStyle = "#d0d7f5";
    ctx.font = "24px system-ui";
    ctx.textAlign = "center";
    ctx.fillText(message.subtitle, WORLD_W / 2, WORLD_H / 2 + 34);
  }
}

// --- Bootstrap & main loop ---

const canvas = document.getElementById("game") as HTMLCanvasElement;
const ctx = canvas.getContext("2d");
if (!ctx) throw new Error("2D canvas context unavailable");

let state: GameState = {
  ...createRound(STARTING_LIVES, 1, 0, loadHighScore()),
  phase: { kind: "title" },
};

function handleAction(): void {
  if (state.phase.kind === "title" || state.phase.kind === "game_over") {
    state = createRound(STARTING_LIVES, 1, 0, state.highScore);
  } else if (state.phase.kind === "playing") {
    state.jumpQueued = true;
  }
}

window.addEventListener("keydown", (e) => {
  if (e.code === "Space" || e.code === "ArrowUp" || e.code === "Enter") {
    e.preventDefault();
    handleAction();
  }
});
canvas.addEventListener("pointerdown", handleAction);

let lastTime = performance.now();
let accumulator = 0;

function loop(now: number): void {
  const dt = Math.min((now - lastTime) / 1000, 0.1);
  lastTime = now;
  accumulator += dt;

  while (accumulator >= STEP_SEC) {
    state = step(state);
    accumulator -= STEP_SEC;
  }

  draw(ctx!, state);
  requestAnimationFrame(loop);
}

requestAnimationFrame(loop);
