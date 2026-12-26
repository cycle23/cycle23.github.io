import {
  AMBIENT_GROUND_SPEED,
  DONKEY_BOX,
  GOAT_BOX,
  GRAVITY,
  GROUND_BASE_SPEED,
  GROUND_FACTOR_SPEED,
  HATER_BASE_VX,
  HATER_FACTOR_VX,
  HIT_GRAVITY,
  HIT_VY,
  JUMP_CUT_FACTOR,
  JUMP_VY,
  LEVEL_SECONDS,
  ROOSTER_BOX,
  ROOSTER_RISE_VY,
  STEP_SEC,
  TRANSITION_SEC,
} from "./constants.js";
import { createCoin, createHater, createRound, intersectsAABB, pinkiePos } from "./state.js";
import { saveHighScore } from "./storage.js";
import type { GameState } from "./types.js";

export function step(state: GameState): GameState {
  state.events = [];
  if (state.shakeTicks > 0) state.shakeTicks -= 1;

  switch (state.phase.kind) {
    case "title":
    case "game_over":
      state.groundOffset += AMBIENT_GROUND_SPEED * STEP_SEC;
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
  state.pinkie.y += state.pinkie.vy * STEP_SEC;
  state.pinkie.vy += HIT_GRAVITY * STEP_SEC;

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
  state.groundOffset += (GROUND_BASE_SPEED + state.hater.factor * GROUND_FACTOR_SPEED) * STEP_SEC;

  if (advanceClock(state)) return state;
  updatePinkie(state);
  updateHater(state);
  updateCoin(state);
  checkHaterCollision(state);
  return state;
}

function advanceClock(state: GameState): boolean {
  if (state.frames % 60 !== 0) return false;
  state.seconds += 1;
  if (state.seconds < LEVEL_SECONDS) return false;

  state.pinkie.vy = JUMP_VY;
  state.phase = { kind: "level_clear", timer: TRANSITION_SEC };
  state.events.push("level_clear");
  return true;
}

function updatePinkie(state: GameState): void {
  const { pinkie } = state;
  const wasAirborne = pinkie.y < 0;

  if (state.jumpBuffer > 0) {
    state.jumpBuffer = Math.max(0, state.jumpBuffer - STEP_SEC);
  }

  pinkie.y += pinkie.vy * STEP_SEC;
  pinkie.vy += GRAVITY * STEP_SEC;

  // Variable jump height: releasing jump early while ascending softens the arc.
  if (!state.jumpHeld && pinkie.vy < 0) {
    pinkie.vy *= 1 - (1 - JUMP_CUT_FACTOR) * 6 * STEP_SEC;
  }

  if (pinkie.y >= 0 && pinkie.vy > 0) {
    pinkie.y = 0;
    pinkie.vy = 0;
    if (wasAirborne) {
      pinkie.scaleX = 1.18;
      pinkie.scaleY = 0.84;
    }
  }

  if (state.jumpBuffer > 0 && pinkie.y === 0) {
    pinkie.vy = JUMP_VY;
    state.jumpBuffer = 0;
    pinkie.scaleX = 0.86;
    pinkie.scaleY = 1.16;
    state.events.push("jump");
  }

  // Smoothly relax squash-and-stretch back to 1.0.
  const relax = 1 - Math.exp(-12 * STEP_SEC);
  pinkie.scaleX += (1 - pinkie.scaleX) * relax;
  pinkie.scaleY += (1 - pinkie.scaleY) * relax;
}

function updateHater(state: GameState): void {
  state.hater.vx = HATER_BASE_VX + state.hater.factor * HATER_FACTOR_VX;
  state.hater.x += state.hater.vx * STEP_SEC;
  if (state.hater.x < -300) {
    state.hater = createHater(state.hater.factor + 1);
  }
}

function updateCoin(state: GameState): void {
  const { coin } = state;
  coin.x += coin.vx * STEP_SEC;
  coin.y += coin.vy * STEP_SEC;
  if (coin.vy < 0) coin.vy *= 1 + 12 * STEP_SEC;

  const p = pinkiePos(state.pinkie);
  if (coin.vy === 0 && intersectsAABB(coin.x, coin.y, ROOSTER_BOX, p.x, p.y, DONKEY_BOX)) {
    coin.vx = 0;
    coin.vy = ROOSTER_RISE_VY;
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
  if (!intersectsAABB(state.hater.x, state.hater.y, GOAT_BOX, p.x, p.y, DONKEY_BOX)) return;

  state.lives -= 1;
  state.pinkie.vy = HIT_VY;
  state.phase = { kind: "hit", timer: TRANSITION_SEC };
  state.shakeTicks = 16;
  state.events.push("hit");
}
