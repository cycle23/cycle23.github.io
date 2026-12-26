pub const WORLD_W: f32 = 1280.0;
pub const WORLD_H: f32 = 720.0;
pub const STEP_SEC: f32 = 1.0 / 60.0;

pub const PINKIE_BASE_X: f32 = 160.0;
pub const PINKIE_BASE_Y: f32 = 460.0;

// Real-world units (px/s and px/s^2) matching the exact original ~275px jump arc.
pub const GRAVITY: f32 = 792.0; // 0.88 * 30^2
pub const HIT_GRAVITY: f32 = 450.0; // 0.5 * 30^2
pub const JUMP_VY: f32 = -660.0; // -22 * 30
pub const HIT_VY: f32 = -600.0; // -20 * 30
pub const JUMP_CUT_FACTOR: f32 = 0.55;
pub const JUMP_BUFFER_SEC: f32 = 0.12;

pub const HATER_BASE_VX: f32 = -360.0; // -12 * 30
pub const HATER_FACTOR_VX: f32 = -60.0; // -2 * 30
pub const ROOSTER_BASE_VX: f32 = -240.0; // -8 * 30
pub const ROOSTER_RISE_VY: f32 = -30.0; // -1 * 30
pub const GROUND_BASE_SPEED: f32 = 240.0; // 8 * 30
pub const GROUND_FACTOR_SPEED: f32 = 30.0; // 1 * 30
pub const AMBIENT_SPEED: f32 = 120.0; // 4 * 30

pub const DONKEY_BOX: (f32, f32) = (72.0, 68.0);
pub const GOAT_BOX: (f32, f32) = (68.0, 54.0);
pub const ROOSTER_BOX: (f32, f32) = (56.0, 56.0);

pub const LEVEL_SECONDS: u32 = 30;
pub const STARTING_LIVES: i32 = 3;
pub const TRANSITION_SEC: f32 = 1.8;
