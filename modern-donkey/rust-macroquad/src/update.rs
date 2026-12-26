use crate::constants::{GRAVITY, JUMP_VY, LEVEL_SECONDS, STEP_SEC, TRANSITION_SEC};
use crate::state::{intersects, Game, Phase};

impl Game {
    pub fn step(&mut self) {
        match self.phase {
            Phase::Title | Phase::GameOver => {
                self.ground_offset = (self.ground_offset + 4.0) % 80.0;
            }
            Phase::LevelClear { timer } => self.step_level_clear(timer),
            Phase::Hit { timer } => self.step_hit(timer),
            Phase::Playing => self.step_playing(),
        }
    }

    fn step_level_clear(&mut self, timer: f32) {
        let next = timer - STEP_SEC;
        if next <= 0.0 {
            self.level += 1;
            self.reset_round(false);
        } else {
            self.phase = Phase::LevelClear { timer: next };
        }
    }

    fn step_hit(&mut self, timer: f32) {
        self.pinkie.y += self.pinkie.vy;
        self.pinkie.vy += 0.5;

        let next = timer - STEP_SEC;
        if next > 0.0 {
            self.phase = Phase::Hit { timer: next };
            return;
        }

        if self.lives <= 0 {
            self.high_score = self.high_score.max(self.score);
            self.phase = Phase::GameOver;
        } else {
            self.score = 0;
            self.reset_round(false);
        }
    }

    fn step_playing(&mut self) {
        self.frames += 1;
        self.ground_offset = (self.ground_offset + 8.0 + self.factor as f32) % 80.0;

        if self.advance_clock() {
            return;
        }
        self.update_pinkie();
        self.update_hater();
        self.update_coin();
        self.check_hater_collision();
    }

    fn advance_clock(&mut self) -> bool {
        if self.frames % 30 != 0 {
            return false;
        }
        self.seconds += 1;
        if self.seconds < LEVEL_SECONDS {
            return false;
        }
        self.pinkie.vy = JUMP_VY;
        self.phase = Phase::LevelClear { timer: TRANSITION_SEC };
        true
    }

    fn update_pinkie(&mut self) {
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
    }

    fn update_hater(&mut self) {
        self.hater.vx = -12.0 - (self.factor * 2) as f32;
        self.hater.x += self.hater.vx;
        if self.hater.x < -300.0 {
            self.factor += 1;
            self.hater = Self::new_hater(self.factor);
        }
    }

    fn update_coin(&mut self) {
        self.coin.x += self.coin.vx;
        self.coin.y += self.coin.vy;
        if self.coin.vy < 0.0 {
            self.coin.vy *= 2.0;
        }

        let (px, py) = self.pinkie_pos();
        if self.coin.vy == 0.0 && intersects(self.coin.x, self.coin.y, px, py) {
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
    }

    fn check_hater_collision(&mut self) {
        let (px, py) = self.pinkie_pos();
        if !intersects(self.hater.x, self.hater.y, px, py) {
            return;
        }
        self.lives -= 1;
        self.pinkie.vy = -20.0;
        self.phase = Phase::Hit { timer: TRANSITION_SEC };
    }
}
