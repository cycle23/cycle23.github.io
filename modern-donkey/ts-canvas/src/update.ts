import { GRAVITY, JUMP_VY, LEVEL_SECONDS, STEP_SEC, TRANSITION_SEC } from "./constants.js";
import { createCoin, createHater, createRound, intersects, pinkiePos } from "./state.js";
import { saveHighScore } from "./storage.js";
import type { GameState } from "./types.js";

export function step(state: GameState): GameState {
  state.events = [];
  if (state.shakeTicks > 0) state.shakeTicks -= 1;

  switch (state.phase.kind) {
    case "title":
    case "game_over":
      state.groundOffset += 4;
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
  state.groundOffset += 8 + state.hater.factor;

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
  state.events.push("level_clear");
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
    state.events.push("jump");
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
    state.events.push("coin");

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
  state.shakeTicks = 8;
  state.events.push("hit");
}
