use macroquad::prelude::*;

use crate::constants::{GROUND_Y, WORLD_H, WORLD_W};
use crate::state::{Game, Phase};

impl Game {
    pub fn draw(&self) {
        self.draw_background();
        self.draw_coin();
        self.draw_hater();
        self.draw_pinkie();
        self.draw_hud();
        self.draw_overlay();
    }

    fn draw_background(&self) {
        clear_background(Color::from_rgba(29, 37, 71, 255));
        draw_rectangle(0.0, GROUND_Y, WORLD_W, WORLD_H - GROUND_Y, Color::from_rgba(44, 140, 88, 255));

        let mut x = -self.ground_offset;
        while x < WORLD_W + 80.0 {
            draw_rectangle(x, GROUND_Y, 40.0, 14.0, Color::from_rgba(33, 110, 69, 255));
            x += 80.0;
        }
    }

    fn draw_coin(&self) {
        draw_circle(self.coin.x, self.coin.y, 28.0, Color::from_rgba(255, 209, 102, 255));
        draw_text(&self.points.to_string(), self.coin.x - 8.0, self.coin.y + 8.0, 26.0, BLACK);
    }

    fn draw_hater(&self) {
        draw_rectangle(
            self.hater.x - 42.0,
            self.hater.y - 36.0,
            84.0,
            72.0,
            Color::from_rgba(239, 71, 111, 255),
        );
        draw_text(&self.factor.to_string(), self.hater.x - 8.0, self.hater.y + 8.0, 28.0, WHITE);
    }

    fn draw_pinkie(&self) {
        let (px, py) = self.pinkie_pos();
        let color = if matches!(self.phase, Phase::Hit { .. }) {
            Color::from_rgba(255, 153, 170, 255)
        } else {
            Color::from_rgba(255, 102, 179, 255)
        };
        draw_rectangle(px - 36.0, py - 36.0, 72.0, 72.0, color);
        draw_text(&self.seconds.to_string(), px - 8.0, py + 8.0, 26.0, BLACK);
    }

    fn draw_hud(&self) {
        let hud = format!(
            "Score: {}   High: {}   Level: {}   Lives: {}   Factor: {}",
            self.score, self.high_score, self.level, self.lives, self.factor
        );
        draw_text(&hud, 24.0, 38.0, 28.0, WHITE);
    }

    fn overlay_text(&self) -> Option<&'static str> {
        match self.phase {
            Phase::Title => Some("Refactor Donkey (Rust + macroquad) — Press Space / Up / Click"),
            Phase::LevelClear { .. } => Some("Level Clear!"),
            Phase::Hit { .. } => Some("Ouch!"),
            Phase::GameOver => Some("Game Over — Press Space / Enter to Restart"),
            Phase::Playing => None,
        }
    }

    fn draw_overlay(&self) {
        let Some(msg) = self.overlay_text() else {
            return;
        };
        draw_rectangle(0.0, 0.0, WORLD_W, WORLD_H, Color::from_rgba(15, 18, 32, 140));
        draw_text(msg, WORLD_W / 2.0 - 300.0, WORLD_H / 2.0, 36.0, WHITE);
    }
}
