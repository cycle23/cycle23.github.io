export const WORLD_W = 1280;
export const WORLD_H = 720;
export const STEP_SEC = 1 / 60;
export const HIGH_SCORE_KEY = "donkey-highscore";

export const PINKIE_BASE_X = 160;
export const PINKIE_BASE_Y = 460;
export const GROUND_Y = PINKIE_BASE_Y + 72;

// Real-world units (px/s and px/s^2) matching the exact 30 Hz jump arc (apex ~275px).
export const GRAVITY = 792; // 0.88 * 30^2
export const HIT_GRAVITY = 450; // 0.5 * 30^2
export const JUMP_VY = -660; // -22 * 30
export const HIT_VY = -600; // -20 * 30
export const JUMP_CUT_FACTOR = 0.55;
export const JUMP_BUFFER_SEC = 0.12;

export const HATER_BASE_VX = -360; // -12 * 30
export const HATER_FACTOR_VX = -60; // -2 * 30
export const ROOSTER_BASE_VX = -240; // -8 * 30
export const ROOSTER_RISE_VY = -30; // -1 * 30
export const GROUND_BASE_SPEED = 240; // 8 * 30
export const GROUND_FACTOR_SPEED = 30; // 1 * 30
export const AMBIENT_GROUND_SPEED = 120; // 4 * 30

// True AABB hitboxes padded slightly inward from sprite silhouettes.
export const DONKEY_BOX = { w: 72, h: 68 } as const; // inside 106x96
export const GOAT_BOX = { w: 68, h: 54 } as const; // inside 96x72
export const ROOSTER_BOX = { w: 56, h: 56 } as const; // inside 72x72

export const LEVEL_SECONDS = 30;
export const STARTING_LIVES = 3;
export const TRANSITION_SEC = 1.8;
