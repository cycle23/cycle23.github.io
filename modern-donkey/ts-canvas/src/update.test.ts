import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { JUMP_VY, LEVEL_SECONDS, PINKIE_BASE_X, PINKIE_BASE_Y, STARTING_LIVES } from "./constants.js";
import { createCoin, createHater, createRound } from "./state.js";
import { step } from "./update.js";

function playingState() {
  return createRound(STARTING_LIVES, 1, 0, 0);
}

describe("modern-donkey (TypeScript)", () => {
  it("jumps only when grounded and clamps back to ground", () => {
    let state = playingState();
    state.jumpQueued = true;
    state = step(state);
    assert.equal(state.pinkie.vy, JUMP_VY);

    // Mid-air jump request should be ignored.
    state.pinkie.y = -20;
    state.jumpQueued = true;
    const vyBefore = state.pinkie.vy;
    state = step(state);
    assert.ok(state.pinkie.vy > vyBefore, "gravity should pull pinkie downward");

    // Landing on ground clamps y=0 and vy=0.
    state.pinkie.y = 5;
    state.pinkie.vy = 10;
    state = step(state);
    assert.equal(state.pinkie.y, 0);
    assert.equal(state.pinkie.vy, 0);
  });

  it("increments hater factor when hater exits left", () => {
    let state = playingState();
    state.hater.x = -301;
    state = step(state);
    assert.equal(state.hater.factor, 1);
    assert.equal(state.hater.x, 1600);
    assert.equal(state.hater.vx, -14);
  });

  it("scores and escalates hater factor on coin hit", () => {
    let state = playingState();
    state.coin.x = PINKIE_BASE_X;
    state.coin.y = PINKIE_BASE_Y;
    state.coin.vx = 0;
    state.hater.factor = 2;
    state = step(state);

    assert.equal(state.coin.points, 3);
    assert.equal(state.score, 3);
    assert.equal(state.highScore, 3);
    assert.equal(state.hater.factor, 3);
    assert.equal(state.coin.vy, -1);
  });

  it("resets points and factor when coin is missed off the left edge", () => {
    let state = playingState();
    state.hater.factor = 4;
    state.coin = createCoin(4);
    state.coin.x = -301;
    state = step(state);

    assert.equal(state.coin.points, 0);
    assert.equal(state.hater.factor, 0);
    assert.equal(state.coin.x, 1600);
  });

  it("respawns coin faster when it flies off the top edge", () => {
    let state = playingState();
    state.coin = createCoin(3);
    state.coin.y = -1001;
    state.coin.vy = -10;
    state = step(state);

    assert.equal(state.coin.points, 3);
    assert.equal(state.coin.x, 1600);
    assert.equal(state.coin.vx, -16);
  });

  it("transitions to hit and then game_over when out of lives", () => {
    let state = playingState();
    state.lives = 1;
    state.score = 7;
    state.hater = createHater(0);
    state.hater.x = PINKIE_BASE_X;
    state.hater.y = PINKIE_BASE_Y;
    state.hater.vx = 0;
    state = step(state);

    assert.equal(state.phase.kind, "hit");
    assert.equal(state.lives, 0);

    for (let i = 0; i < 60 && state.phase.kind === "hit"; i++) {
      state = step(state);
    }
    assert.equal(state.phase.kind, "game_over");
    assert.equal(state.highScore, 7);
  });

  it("advances to level_clear and next level after surviving 30 seconds", () => {
    let state = playingState();
    state.coin.x = 5000;
    state.hater.x = 5000;
    for (let i = 0; i < LEVEL_SECONDS * 30; i++) {
      state = step(state);
      if (state.phase.kind === "level_clear") break;
      state.hater.x = 5000;
      state.coin.x = 5000;
    }
    assert.equal(state.phase.kind, "level_clear");

    for (let i = 0; i < 60 && state.phase.kind === "level_clear"; i++) {
      state = step(state);
    }
    assert.equal(state.phase.kind, "playing");
    assert.equal(state.level, 2);
  });
});
