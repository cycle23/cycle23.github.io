import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  DONKEY_BOX,
  GOAT_BOX,
  HATER_BASE_VX,
  HATER_FACTOR_VX,
  JUMP_BUFFER_SEC,
  JUMP_VY,
  LEVEL_SECONDS,
  PINKIE_BASE_X,
  PINKIE_BASE_Y,
  ROOSTER_BASE_VX,
  ROOSTER_RISE_VY,
  STARTING_LIVES,
} from "./constants.js";
import { createCoin, createHater, createRound, intersectsAABB } from "./state.js";
import { step } from "./update.js";

function playingState() {
  return createRound(STARTING_LIVES, 1, 0, 0);
}

describe("modern-donkey (TypeScript 60 Hz)", () => {
  it("buffers jump slightly before landing and fires on touchdown", () => {
    let state = playingState();
    state.jumpHeld = true;
    state.pinkie.y = -2;
    state.pinkie.vy = 200;
    state.jumpBuffer = JUMP_BUFFER_SEC;
    state = step(state);

    assert.equal(state.pinkie.y, 0);
    assert.equal(state.pinkie.vy, JUMP_VY);
    assert.equal(state.jumpBuffer, 0);
  });

  it("increments hater factor when hater exits left", () => {
    let state = playingState();
    state.hater.x = -301;
    state = step(state);
    assert.equal(state.hater.factor, 1);
    assert.equal(state.hater.x, 1600);
    assert.equal(state.hater.vx, HATER_BASE_VX + HATER_FACTOR_VX);
  });

  it("scores and escalates hater factor on rooster hit", () => {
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
    assert.equal(state.coin.vy, ROOSTER_RISE_VY);
  });

  it("resets points and factor when rooster is missed off the left edge", () => {
    let state = playingState();
    state.hater.factor = 4;
    state.coin = createCoin(4);
    state.coin.x = -301;
    state = step(state);

    assert.equal(state.coin.points, 0);
    assert.equal(state.hater.factor, 0);
    assert.equal(state.coin.x, 1600);
  });

  it("respawns rooster faster when it flies off the top edge", () => {
    let state = playingState();
    state.coin = createCoin(3);
    state.coin.y = -1001;
    state.coin.vy = -60;
    state = step(state);

    assert.equal(state.coin.points, 3);
    assert.equal(state.coin.x, 1600);
    assert.equal(state.coin.vx, ROOSTER_BASE_VX * 2);
  });

  it("uses true AABB hitboxes matching sprite silhouettes", () => {
    assert.equal(intersectsAABB(100, 100, DONKEY_BOX, 150, 100, GOAT_BOX), true);
    assert.equal(intersectsAABB(100, 100, DONKEY_BOX, 180, 100, GOAT_BOX), false);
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

    for (let i = 0; i < 120 && state.phase.kind === "hit"; i++) {
      state = step(state);
    }
    assert.equal(state.phase.kind, "game_over");
    assert.equal(state.highScore, 7);
  });

  it("advances to level_clear and next level after surviving 30 seconds", () => {
    let state = playingState();
    state.coin.x = 5000;
    state.hater.x = 5000;
    for (let i = 0; i < LEVEL_SECONDS * 60; i++) {
      state = step(state);
      if (state.phase.kind === "level_clear") break;
      state.hater.x = 5000;
      state.coin.x = 5000;
    }
    assert.equal(state.phase.kind, "level_clear");

    for (let i = 0; i < 120 && state.phase.kind === "level_clear"; i++) {
      state = step(state);
    }
    assert.equal(state.phase.kind, "playing");
    assert.equal(state.level, 2);
  });
});
