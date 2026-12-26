use crate::constants::{GRAVITY, JUMP_VY, LEVEL_SECONDS, STEP_SEC, TRANSITION_SEC};
use crate::state::{intersects, Game, GameEvent, Phase};
use crate::storage::save_high_score;

impl Game {
    pub fn step(&mut self) {
        self.events.clear();
        match self.phase {
            Phase::Title | Phase::GameOver => {
                self.ground_offset += 4.0;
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
            save_high_score(self.high_score);
            self.phase = Phase::GameOver;
        } else {
            self.score = 0;
            self.reset_round(false);
        }
    }

    fn step_playing(&mut self) {
        self.frames += 1;
        self.ground_offset += 8.0 + self.factor as f32;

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
        self.events.push(GameEvent::LevelClear);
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
            self.events.push(GameEvent::Jump);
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
        if !intersects(self.hater.x, self.hater.y, px, py) {
            return;
        }
        self.lives -= 1;
        self.pinkie.vy = -20.0;
        self.phase = Phase::Hit { timer: TRANSITION_SEC };
        self.events.push(GameEvent::Hit);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::constants::{PINKIE_BASE_X, PINKIE_BASE_Y};

    fn playing_game() -> Game {
        let mut game = Game::new();
        game.reset_round(true);
        game
    }

    #[test]
    fn jump_only_when_grounded_and_clamps() {
        let mut game = playing_game();
        game.jump_queued = true;
        game.step();
        assert_eq!(game.pinkie.vy, JUMP_VY);

        game.pinkie.y = -20.0;
        let vy_before = game.pinkie.vy;
        game.jump_queued = true;
        game.step();
        assert!(game.pinkie.vy > vy_before);

        game.pinkie.y = 5.0;
        game.pinkie.vy = 10.0;
        game.step();
        assert_eq!((game.pinkie.y, game.pinkie.vy), (0.0, 0.0));
    }

    #[test]
    fn hater_factor_escalates_off_screen() {
        let mut game = playing_game();
        game.hater.x = -301.0;
        game.step();
        assert_eq!((game.factor, game.hater.x, game.hater.vx), (1, 1600.0, -14.0));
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
        assert_eq!(game.coin.vy, -1.0);

        game.coin = Game::new_coin(3);
        game.coin.y = -1001.0;
        game.coin.vy = -10.0;
        game.update_coin();
        assert_eq!((game.points, game.coin.x, game.coin.vx), (3, 1600.0, -16.0));

        game.factor = 4;
        game.coin.x = -301.0;
        game.update_coin();
        assert_eq!((game.points, game.factor, game.coin.x), (0, 0, 1600.0));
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

        for _ in 0..60 {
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
        for _ in 0..(LEVEL_SECONDS * 30) {
            game.frames += 1;
            if game.advance_clock() {
                break;
            }
        }
        assert!(matches!(game.phase, Phase::LevelClear { .. }));

        for _ in 0..60 {
            if !matches!(game.phase, Phase::LevelClear { .. }) {
                break;
            }
            game.step();
        }
        assert!(matches!(game.phase, Phase::Playing));
        assert_eq!(game.level, 2);
    }
}
