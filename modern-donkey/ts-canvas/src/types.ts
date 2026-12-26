export interface Vec2 {
  x: number;
  y: number;
}

export interface Hitbox {
  w: number;
  h: number;
}

export interface Pinkie {
  x: number;
  y: number;
  vy: number;
  scaleX: number;
  scaleY: number;
}

export interface Hater {
  x: number;
  y: number;
  vx: number;
  factor: number;
}

export interface Coin {
  x: number;
  y: number;
  vx: number;
  vy: number;
  points: number;
}

export type GameEvent = "jump" | "coin" | "hit" | "level_clear";

export type Phase =
  | { kind: "title" }
  | { kind: "playing" }
  | { kind: "level_clear"; timer: number }
  | { kind: "hit"; timer: number }
  | { kind: "game_over" };

export interface GameState {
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
  shakeTicks: number;
  jumpBuffer: number;
  jumpHeld: boolean;
  events: GameEvent[];
}
