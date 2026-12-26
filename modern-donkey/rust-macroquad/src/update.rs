use crate::constants::{
    AMBIENT_SPEED, DONKEY_BOX, GOAT_BOX, GRAVITY, GROUND_BASE_SPEED, GROUND_FACTOR_SPEED,
    HATER_BASE_VX, HATER_FACTOR_VX, HIT_GRAVITY, HIT_VY, JUMP_CUT_FACTOR, JUMP_VY, LEVEL_SECONDS,
    ROOSTER_BOX, ROOSTER_RISE_VY, STEP_SEC, TRANSITION_SEC,
};
use crate::state::{intersects_aabb, Game, GameEvent, Phase};
use crate::storage::save_high_score;

impl Game {
    pub fn step(&mut self) {
        self.events.clear();
        match self.phase {
            Phase::Title | Phase::GameOver => {
                self.ground_offset += AMBIENT_SPEED * STEP_SEC;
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
        self.pinkie.y += self.pinkie.vy * STEP_SEC;
        self.pinkie.vy += HIT_GRAVITY * STEP_SEC;

        let next = timer - STEP_SEC;
        if next > 0.0 {
            self.phase = Phase::Hit { timer: next };
            return;
        }

        if self.lives <= 0 {
            self.high_score = self.high_score.max(self.score);
            save_high_score(self.high_score);
            self.phase = Phase::GameOver;
        } else {
            self.score = 0;
            self.reset_round(false);
        }
    }

    fn step_playing(&mut self) {
        self.frames += 1;
        self.ground_offset +=
            (GROUND_BASE_SPEED + self.factor as f32 * GROUND_FACTOR_SPEED) * STEP_SEC;

        if self.advance_clock() {
            return;
        }
        self.update_pinkie();
        self.update_hater();
        self.update_coin();
        self.check_hater_collision();
    }

    fn advance_clock(&mut self) -> bool {
        if self.frames % 60 != 0 {
            return false;
        }
        self.seconds += 1;
        if self.seconds < LEVEL_SECONDS {
            return false;
        }
        self.pinkie.vy = JUMP_VY;
        self.phase = Phase::LevelClear { timer: TRANSITION_SEC };
        self.events.push(GameEvent::LevelClear);
        true
    }

    fn update_pinkie(&mut self) {
        let was_airborne = self.pinkie.y < 0.0;

        if self.jump_buffer > 0.0 {
            self.jump_buffer = (self.jump_buffer - STEP_SEC).max(0.0);
        }

        self.pinkie.y += self.pinkie.vy * STEP_SEC;
        self.pinkie.vy += GRAVITY * STEP_SEC;

        if !self.jump_held && self.pinkie.vy < 0.0 {
            self.pinkie.vy *= 1.0 - (1.0 - JUMP_CUT_FACTOR) * 6.0 * STEP_SEC;
        }

        if self.pinkie.y >= 0.0 && self.pinkie.vy > 0.0 {
            self.pinkie.y = 0.0;
            self.pinkie.vy = 0.0;
            if was_airborne {
                self.scale_x = 1.18;
                self.scale_y = 0.84;
            }
        }

        if self.jump_buffer > 0.0 && self.pinkie.y == 0.0 {
            self.pinkie.vy = JUMP_VY;
            self.jump_buffer = 0.0;
            self.scale_x = 0.86;
            self.scale_y = 1.16;
            self.events.push(GameEvent::Jump);
        }

        let relax = 1.0 - (-12.0 * STEP_SEC).exp();
        self.scale_x += (1.0 - self.scale_x) * relax;
        self.scale_y += (1.0 - self.scale_y) * relax;
    }

    fn update_hater(&mut self) {
        self.hater.vx = HATER_BASE_VX + self.factor as f32 * HATER_FACTOR_VX;
        self.hater.x += self.hater.vx * STEP_SEC;
        if self.hater.x < -300.0 {
            self.factor += 1;
            self.hater = Self::new_hater(self.factor);
        }
    }

    fn update_coin(&mut self) {
        self.coin.x += self.coin.vx * STEP_SEC;
        self.coin.y += self.coin.vy * STEP_SEC;
        if self.coin.vy < 0.0 {
            self.coin.vy *= 1.0 + 12.0 * STEP_SEC;
        }

        let (px, py) = self.pinkie_pos();
        if self.coin.vy == 0.0
            && intersects_aabb(self.coin.x, self.coin.y, ROOSTER_BOX, px, py, DONKEY_BOX)
        {
            self.coin.vx = 0.0;
            self.coin.vy = ROOSTER_RISE_VY;
            self.points += self.factor + 1;
            self.factor = self.points;
            self.score = self.points;
            self.high_score = self.high_score.max(self.score);
            save_high_score(self.high_score);
            self.events.push(GameEvent::Coin);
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
        if !intersects_aabb(self.hater.x, self.hater.y, GOAT_BOX, px, py, DONKEY_BOX) {
            return;
        }
        self.lives -= 1;
        self.pinkie.vy = HIT_VY;
        self.phase = Phase::Hit { timer: TRANSITION_SEC };
        self.events.push(GameEvent::Hit);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::constants::{JUMP_BUFFER_SEC, PINKIE_BASE_X, PINKIE_BASE_Y, ROOSTER_BASE_VX};

    fn playing_game() -> Game {
        let mut game = Game::new();
        game.reset_round(true);
        game
    }

    #[test]
    fn jump_buffer_fires_on_landing_and_clamps() {
        let mut game = playing_game();
        game.jump_held = true;
        game.pinkie.y = -2.0;
        game.pinkie.vy = 200.0;
        game.jump_buffer = JUMP_BUFFER_SEC;
        game.step();
        assert_eq!(game.pinkie.y, 0.0);
        assert_eq!(game.pinkie.vy, JUMP_VY);
        assert_eq!(game.jump_buffer, 0.0);
    }

    #[test]
    fn hater_factor_escalates_off_screen() {
        let mut game = playing_game();
        game.hater.x = -301.0;
        game.step();
        assert_eq!(game.factor, 1);
        assert_eq!(game.hater.x, 1600.0);
        assert_eq!(game.hater.vx, HATER_BASE_VX + HATER_FACTOR_VX);
    }

    #[test]
    fn coin_hit_respawn_and_miss_reset() {
        let mut game = playing_game();
        game.factor = 2;
        game.coin.x = PINKIE_BASE_X;
        game.coin.y = PINKIE_BASE_Y;
        game.coin.vx = 0.0;
        game.update_coin();
        assert_eq!((game.points, game.score, game.high_score, game.factor), (3, 3, 3, 3));
        assert_eq!(game.coin.vy, ROOSTER_RISE_VY);

        game.coin = Game::new_coin(3);
        game.coin.y = -1001.0;
        game.coin.vy = -60.0;
        game.update_coin();
        assert_eq!((game.points, game.coin.x, game.coin.vx), (3, 1600.0, ROOSTER_BASE_VX * 2.0));

        game.factor = 4;
        game.coin.x = -301.0;
        game.update_coin();
        assert_eq!((game.points, game.factor, game.coin.x), (0, 0, 1600.0));
    }

    #[test]
    fn aabb_respects_sprite_silhouette() {
        assert!(intersects_aabb(100.0, 100.0, DONKEY_BOX, 150.0, 100.0, GOAT_BOX));
        assert!(!intersects_aabb(100.0, 100.0, DONKEY_BOX, 180.0, 100.0, GOAT_BOX));
    }

    #[test]
    fn hit_transitions_to_game_over() {
        let mut game = playing_game();
        game.lives = 1;
        game.score = 7;
        game.hater = Game::new_hater(0);
        game.hater.x = PINKIE_BASE_X;
        game.hater.y = PINKIE_BASE_Y;
        game.check_hater_collision();
        assert!(matches!(game.phase, Phase::Hit { .. }));
        assert_eq!(game.lives, 0);

        for _ in 0..120 {
            if !matches!(game.phase, Phase::Hit { .. }) {
                break;
            }
            game.step();
        }
        assert!(matches!(game.phase, Phase::GameOver));
        assert_eq!(game.high_score, 7);
    }

    #[test]
    fn level_clear_advances_level() {
        let mut game = playing_game();
        for _ in 0..(LEVEL_SECONDS * 60) {
            game.frames += 1;
            if game.advance_clock() {
                break;
            }
        }
        assert!(matches!(game.phase, Phase::LevelClear { .. }));

        for _ in 0..120 {
            if !matches!(game.phase, Phase::LevelClear { .. }) {
                break;
            }
            game.step();
        }
        assert!(matches!(game.phase, Phase::Playing));
        assert_eq!(game.level, 2);
    }
}
