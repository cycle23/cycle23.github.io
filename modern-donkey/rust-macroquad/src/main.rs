use macroquad::prelude::*;

const WORLD_W: f32 = 1280.0;
const WORLD_H: f32 = 720.0;
const STEP_SEC: f32 = 1.0 / 30.0;
const PINKIE_BASE_X: f32 = 160.0;
const PINKIE_BASE_Y: f32 = 460.0;
const GRAVITY: f32 = 0.88;
const JUMP_VY: f32 = -22.0;
const LEVEL_SECONDS: u32 = 30;
const STARTING_LIVES: i32 = 3;
const HIT_DIST: f32 = 100.0;

#[derive(Clone, Copy)]
enum Phase {
    Title,
    Playing,
    LevelClear { timer: f32 },
    Hit { timer: f32 },
    GameOver,
}

#[derive(Clone, Copy)]
struct Entity {
    x: f32,
    y: f32,
    vx: f32,
    vy: f32,
}

struct Game {
    phase: Phase,
    pinkie: Entity,
    hater: Entity,
    coin: Entity,
    factor: i32,
    points: i32,
    lives: i32,
    level: u32,
    frames: u32,
    seconds: u32,
    score: i32,
    high_score: i32,
    ground_offset: f32,
    jump_queued: bool,
}

impl Game {
    fn new_hater(factor: i32) -> Entity {
        Entity { x: 1600.0, y: 440.0, vx: -12.0 - (factor * 2) as f32, vy: 0.0 }
    }

    fn new_coin(points: i32) -> Entity {
        let vx = if points == 0 {
            -8.0
        } else {
            -8.0 * (points as f32 + 1.0) / 2.0
        };
        Entity { x: 1600.0, y: 180.0, vx, vy: 0.0 }
    }

    fn new() -> Self {
        Self {
            phase: Phase::Title,
            pinkie: Entity { x: 0.0, y: 0.0, vx: 0.0, vy: 0.0 },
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
            jump_queued: false,
        }
    }

    fn reset_round(&mut self, reset_run: bool) {
        if reset_run {
            self.lives = STARTING_LIVES;
            self.level = 1;
            self.score = 0;
        }
        self.pinkie = Entity { x: 0.0, y: 0.0, vx: 0.0, vy: 0.0 };
        self.hater = Self::new_hater(0);
        self.coin = Self::new_coin(0);
        self.factor = 0;
        self.points = 0;
        self.frames = 0;
        self.seconds = 0;
        self.phase = Phase::Playing;
        self.jump_queued = false;
    }

    fn intersects(ax: f32, ay: f32, bx: f32, by: f32) -> bool {
        (ax - bx).abs() < HIT_DIST && (ay - by).abs() < HIT_DIST
    }

    fn step(&mut self) {
        match self.phase {
            Phase::Title | Phase::GameOver => {
                self.ground_offset = (self.ground_offset + 4.0) % 80.0;
            }
            Phase::LevelClear { timer } => {
                let next = timer - STEP_SEC;
                if next <= 0.0 {
                    self.level += 1;
                    self.reset_round(false);
                } else {
                    self.phase = Phase::LevelClear { timer: next };
                }
            }
            Phase::Hit { timer } => {
                self.pinkie.y += self.pinkie.vy;
                self.pinkie.vy += 0.5;
                let next = timer - STEP_SEC;
                if next <= 0.0 {
                    if self.lives <= 0 {
                        self.high_score = self.high_score.max(self.score);
                        self.phase = Phase::GameOver;
                    } else {
                        self.score = 0;
                        self.reset_round(false);
                    }
                } else {
                    self.phase = Phase::Hit { timer: next };
                }
            }
            Phase::Playing => {
                self.frames += 1;
                self.ground_offset = (self.ground_offset + 8.0 + self.factor as f32) % 80.0;

                if self.frames % 30 == 0 {
                    self.seconds += 1;
                    if self.seconds >= LEVEL_SECONDS {
                        self.pinkie.vy = JUMP_VY;
                        self.phase = Phase::LevelClear { timer: 1.8 };
                        return;
                    }
                }

                // Player
                self.pinkie.y += self.pinkie.vy;
                self.pinkie.vy += GRAVITY;
                if self.pinkie.y >= 0.0 && self.pinkie.vy > 0.0 {
                    self.pinkie.y = 0.0;
                    self.pinkie.vy = 0.0;
                }
                if self.jump_queued && self.pinkie.y == 0.0 {
                    self.pinkie.vy = JUMP_VY;
                }
                self.jump_queued = false;

                // Hater
                self.hater.vx = -12.0 - (self.factor * 2) as f32;
                self.hater.x += self.hater.vx;
                if self.hater.x < -300.0 {
                    self.factor += 1;
                    self.hater = Self::new_hater(self.factor);
                }

                // Coin
                self.coin.x += self.coin.vx;
                self.coin.y += self.coin.vy;
                if self.coin.vy < 0.0 {
                    self.coin.vy *= 2.0;
                }

                let px = PINKIE_BASE_X + self.pinkie.x;
                let py = PINKIE_BASE_Y + self.pinkie.y;

                if self.coin.vy == 0.0 && Self::intersects(self.coin.x, self.coin.y, px, py) {
                    self.coin.vx = 0.0;
                    self.coin.vy = -1.0;
                    self.points += self.factor + 1;
                    self.factor = self.points;
                    self.score = self.points;
                    self.high_score = self.high_score.max(self.score);
                }

                if self.coin.x < -300.0 {
                    self.factor = 0;
                    self.points = 0;
                    self.coin = Self::new_coin(0);
                } else if self.coin.y < -1000.0 {
                    self.coin = Self::new_coin(self.points);
                }

                if Self::intersects(self.hater.x, self.hater.y, px, py) {
                    self.lives -= 1;
                    self.pinkie.vy = -20.0;
                    self.phase = Phase::Hit { timer: 1.8 };
                }
            }
        }
    }

    fn draw(&self) {
        clear_background(Color::from_rgba(29, 37, 71, 255));

        // Ground
        draw_rectangle(0.0, PINKIE_BASE_Y + 72.0, WORLD_W, WORLD_H, Color::from_rgba(44, 140, 88, 255));
        let mut x = -self.ground_offset;
        while x < WORLD_W + 80.0 {
            draw_rectangle(x, PINKIE_BASE_Y + 72.0, 40.0, 14.0, Color::from_rgba(33, 110, 69, 255));
            x += 80.0;
        }

        // Coin
        draw_circle(self.coin.x, self.coin.y, 28.0, Color::from_rgba(255, 209, 102, 255));
        draw_text(&self.points.to_string(), self.coin.x - 8.0, self.coin.y + 8.0, 26.0, BLACK);

        // Hater
        draw_rectangle(self.hater.x - 42.0, self.hater.y - 36.0, 84.0, 72.0, Color::from_rgba(239, 71, 111, 255));
        draw_text(&self.factor.to_string(), self.hater.x - 8.0, self.hater.y + 8.0, 28.0, WHITE);

        // Pinkie
        let px = PINKIE_BASE_X + self.pinkie.x;
        let py = PINKIE_BASE_Y + self.pinkie.y;
        let p_col = if matches!(self.phase, Phase::Hit { .. }) {
            Color::from_rgba(255, 153, 170, 255)
        } else {
            Color::from_rgba(255, 102, 179, 255)
        };
        draw_rectangle(px - 36.0, py - 36.0, 72.0, 72.0, p_col);
        draw_text(&self.seconds.to_string(), px - 8.0, py + 8.0, 26.0, BLACK);

        // HUD
        let hud = format!(
            "Score: {}   High: {}   Level: {}   Lives: {}   Factor: {}",
            self.score, self.high_score, self.level, self.lives, self.factor
        );
        draw_text(&hud, 24.0, 38.0, 28.0, WHITE);

        let overlay = match self.phase {
            Phase::Title => Some("Refactor Donkey (Rust + macroquad) — Press Space / Up / Click"),
            Phase::LevelClear { .. } => Some("Level Clear!"),
            Phase::Hit { .. } => Some("Ouch!"),
            Phase::GameOver => Some("Game Over — Press Space / Enter to Restart"),
            Phase::Playing => None,
        };
        if let Some(msg) = overlay {
            draw_rectangle(0.0, 0.0, WORLD_W, WORLD_H, Color::from_rgba(15, 18, 32, 140));
            draw_text(msg, WORLD_W / 2.0 - 300.0, WORLD_H / 2.0, 36.0, WHITE);
        }
    }
}

fn window_conf() -> Conf {
    Conf {
        window_title: "Refactor Donkey (Rust + macroquad)".to_owned(),
        window_width: WORLD_W as i32,
        window_height: WORLD_H as i32,
        ..Default::default()
    }
}

#[macroquad::main(window_conf)]
async fn main() {
    let mut game = Game::new();
    let mut accumulator = 0.0_f32;

    loop {
        let action = is_key_pressed(KeyCode::Space)
            || is_key_pressed(KeyCode::Up)
            || is_key_pressed(KeyCode::Enter)
            || is_mouse_button_pressed(MouseButton::Left);

        if action {
            match game.phase {
                Phase::Title | Phase::GameOver => game.reset_round(true),
                Phase::Playing => game.jump_queued = true,
                _ => {}
            }
        }

        accumulator += get_frame_time().min(0.1);
        while accumulator >= STEP_SEC {
            game.step();
            accumulator -= STEP_SEC;
        }

        game.draw();
        next_frame().await;
    }
}
