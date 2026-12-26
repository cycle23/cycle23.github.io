use crate::constants::{
    HATER_BASE_VX, HATER_FACTOR_VX, PINKIE_BASE_X, PINKIE_BASE_Y, ROOSTER_BASE_VX, STARTING_LIVES,
};

#[derive(Clone, Copy)]
pub enum GameEvent {
    Jump,
    Coin,
    Hit,
    LevelClear,
}

#[derive(Clone, Copy)]
pub enum Phase {
    Title,
    Playing,
    LevelClear { timer: f32 },
    Hit { timer: f32 },
    GameOver,
}

#[derive(Clone, Copy)]
pub struct Entity {
    pub x: f32,
    pub y: f32,
    pub vx: f32,
    pub vy: f32,
}

#[derive(Clone, Copy)]
pub struct RenderSnapshot {
    pub pinkie: (f32, f32),
    pub hater: (f32, f32),
    pub coin: (f32, f32),
    pub ground_offset: f32,
}

pub struct Game {
    pub phase: Phase,
    pub pinkie: Entity,
    pub scale_x: f32,
    pub scale_y: f32,
    pub hater: Entity,
    pub coin: Entity,
    pub factor: i32,
    pub points: i32,
    pub lives: i32,
    pub level: u32,
    pub frames: u32,
    pub seconds: u32,
    pub score: i32,
    pub high_score: i32,
    pub ground_offset: f32,
    pub jump_buffer: f32,
    pub jump_held: bool,
    pub events: Vec<GameEvent>,
}

impl Game {
    pub fn new_hater(factor: i32) -> Entity {
        Entity {
            x: 1600.0,
            y: 440.0,
            vx: HATER_BASE_VX + factor as f32 * HATER_FACTOR_VX,
            vy: 0.0,
        }
    }

    pub fn new_coin(points: i32) -> Entity {
        let vx = if points == 0 {
            ROOSTER_BASE_VX
        } else {
            ROOSTER_BASE_VX * (points as f32 + 1.0) / 2.0
        };
        Entity { x: 1600.0, y: 180.0, vx, vy: 0.0 }
    }

    pub fn new() -> Self {
        Self {
            phase: Phase::Title,
            pinkie: Entity { x: 0.0, y: 0.0, vx: 0.0, vy: 0.0 },
            scale_x: 1.0,
            scale_y: 1.0,
            hater: Self::new_hater(0),
            coin: Self::new_coin(0),
            factor: 0,
            points: 0,
            lives: STARTING_LIVES,
            level: 1,
            frames: 0,
            seconds: 0,
            score: 0,
            high_score: 0,
            ground_offset: 0.0,
            jump_buffer: 0.0,
            jump_held: false,
            events: Vec::new(),
        }
    }

    pub fn reset_round(&mut self, reset_run: bool) {
        if reset_run {
            self.lives = STARTING_LIVES;
            self.level = 1;
            self.score = 0;
        }
        self.pinkie = Entity { x: 0.0, y: 0.0, vx: 0.0, vy: 0.0 };
        self.scale_x = 1.0;
        self.scale_y = 1.0;
        self.hater = Self::new_hater(0);
        self.coin = Self::new_coin(0);
        self.factor = 0;
        self.points = 0;
        self.frames = 0;
        self.seconds = 0;
        self.phase = Phase::Playing;
        self.jump_buffer = 0.0;
    }

    pub fn pinkie_pos(&self) -> (f32, f32) {
        (PINKIE_BASE_X + self.pinkie.x, PINKIE_BASE_Y + self.pinkie.y)
    }

    pub fn snapshot(&self) -> RenderSnapshot {
        RenderSnapshot {
            pinkie: self.pinkie_pos(),
            hater: (self.hater.x, self.hater.y),
            coin: (self.coin.x, self.coin.y),
            ground_offset: self.ground_offset,
        }
    }
}

pub fn intersects_aabb(ax: f32, ay: f32, a: (f32, f32), bx: f32, by: f32, b: (f32, f32)) -> bool {
    (ax - bx).abs() < (a.0 + b.0) / 2.0 && (ay - by).abs() < (a.1 + b.1) / 2.0
}
