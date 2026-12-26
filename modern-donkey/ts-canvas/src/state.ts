import { HIT_DIST, PINKIE_BASE_X, PINKIE_BASE_Y } from "./constants.js";
import type { Coin, GameState, Hater, Pinkie, Vec2 } from "./types.js";

export function createHater(factor = 0): Hater {
  return { x: 1600, y: 440, vx: -12 - factor * 2, factor };
}

export function createCoin(points = 0): Coin {
  const vx = points === 0 ? -8 : -8 * ((points + 1) / 2);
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
    shakeTicks: 0,
    jumpQueued: false,
    events: [],
  };
}

export function pinkiePos(pinkie: Pinkie): Vec2 {
  return { x: PINKIE_BASE_X + pinkie.x, y: PINKIE_BASE_Y + pinkie.y };
}

export function intersects(ax: number, ay: number, bx: number, by: number): boolean {
  return Math.abs(ax - bx) < HIT_DIST && Math.abs(ay - by) < HIT_DIST;
}
