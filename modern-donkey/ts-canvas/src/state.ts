import { HATER_BASE_VX, HATER_FACTOR_VX, PINKIE_BASE_X, PINKIE_BASE_Y, ROOSTER_BASE_VX } from "./constants.js";
import type { Coin, GameState, Hater, Hitbox, Pinkie, Vec2 } from "./types.js";

export function createHater(factor = 0): Hater {
  return { x: 1600, y: 440, vx: HATER_BASE_VX + factor * HATER_FACTOR_VX, factor };
}

export function createCoin(points = 0): Coin {
  const vx = points === 0 ? ROOSTER_BASE_VX : ROOSTER_BASE_VX * ((points + 1) / 2);
  return { x: 1600, y: 180, vx, vy: 0, points };
}

export function createRound(
  lives: number,
  level: number,
  score: number,
  highScore: number
): GameState {
  return {
    phase: { kind: "playing" },
    pinkie: { x: 0, y: 0, vy: 0, scaleX: 1, scaleY: 1 },
    hater: createHater(0),
    coin: createCoin(0),
    lives,
    level,
    frames: 0,
    seconds: 0,
    score,
    highScore,
    groundOffset: 0,
    shakeTicks: 0,
    jumpBuffer: 0,
    jumpHeld: false,
    events: [],
  };
}

export function pinkiePos(pinkie: Pinkie): Vec2 {
  return { x: PINKIE_BASE_X + pinkie.x, y: PINKIE_BASE_Y + pinkie.y };
}

export function intersectsAABB(
  ax: number,
  ay: number,
  a: Hitbox,
  bx: number,
  by: number,
  b: Hitbox
): boolean {
  return Math.abs(ax - bx) < (a.w + b.w) / 2 && Math.abs(ay - by) < (a.h + b.h) / 2;
}
