use macroquad::prelude::*;

use crate::assets::{AnimSprite, GameAssets};
use crate::constants::{GROUND_Y, WORLD_H, WORLD_W};
use crate::state::{Game, Phase};

impl Game {
    pub fn draw(&self, assets: &GameAssets, time_sec: f64) {
        self.draw_background(assets);
        self.draw_coin(assets, time_sec);
        self.draw_hater(assets, time_sec);
        self.draw_pinkie(assets, time_sec);
        self.draw_hud();
        self.draw_overlay(assets);
    }

    fn draw_tiled(&self, tex: &Texture2D, offset: f32, y: f32, target_h: f32) {
        let tile_w = (tex.width() / tex.height()) * target_h;
        let shift = offset % tile_w;
        let mut x = -shift;
        while x < WORLD_W + tile_w {
            draw_texture_ex(
                tex,
                x,
                y,
                WHITE,
                DrawTextureParams {
                    dest_size: Some(vec2(tile_w, target_h)),
                    ..Default::default()
                },
            );
            x += tile_w;
        }
    }

    fn draw_cover(&self, tex: &Texture2D) {
        let scale = (WORLD_W / tex.width()).max(WORLD_H / tex.height());
        let w = tex.width() * scale;
        let h = tex.height() * scale;
        draw_texture_ex(
            tex,
            (WORLD_W - w) / 2.0,
            (WORLD_H - h) / 2.0,
            WHITE,
            DrawTextureParams {
                dest_size: Some(vec2(w, h)),
                ..Default::default()
            },
        );
    }

    fn draw_background(&self, assets: &GameAssets) {
        clear_background(Color::from_rgba(29, 37, 71, 255));
        if let Some(clouds) = &assets.clouds {
            self.draw_cover(clouds);
        }
        if let Some(ground) = &assets.ground_map {
            let map_h = 256.0;
            self.draw_tiled(ground, self.ground_offset, WORLD_H - map_h, map_h);
            return;
        }
        draw_rectangle(0.0, GROUND_Y, WORLD_W, WORLD_H - GROUND_Y, Color::from_rgba(44, 140, 88, 255));

        let mut x = -(self.ground_offset % 80.0);
        while x < WORLD_W + 80.0 {
            draw_rectangle(x, GROUND_Y, 40.0, 14.0, Color::from_rgba(33, 110, 69, 255));
            x += 80.0;
        }
    }

    fn draw_sprite(&self, sprite: &Option<AnimSprite>, time_sec: f64, x: f32, y: f32, w: f32, h: f32) -> bool {
        let Some(anim) = sprite else {
            return false;
        };
        let Some(tex) = anim.frame_at(time_sec) else {
            return false;
        };
        draw_texture_ex(
            tex,
            x,
            y,
            WHITE,
            DrawTextureParams {
                dest_size: Some(vec2(w, h)),
                ..Default::default()
            },
        );
        true
    }

    fn draw_coin(&self, assets: &GameAssets, time_sec: f64) {
        if self.draw_sprite(&assets.coin, time_sec, self.coin.x - 36.0, self.coin.y - 36.0, 72.0, 72.0) {
            draw_text(&self.points.to_string(), self.coin.x - 8.0, self.coin.y + 52.0, 22.0, GOLD);
            return;
        }
        draw_circle(self.coin.x, self.coin.y, 28.0, Color::from_rgba(255, 209, 102, 255));
        draw_text(&self.points.to_string(), self.coin.x - 8.0, self.coin.y + 8.0, 26.0, BLACK);
    }

    fn draw_hater(&self, assets: &GameAssets, time_sec: f64) {
        if self.draw_sprite(&assets.hater, time_sec, self.hater.x - 48.0, self.hater.y - 44.0, 96.0, 88.0) {
            draw_text(&self.factor.to_string(), self.hater.x - 8.0, self.hater.y + 62.0, 24.0, WHITE);
            return;
        }
        draw_rectangle(
            self.hater.x - 42.0,
            self.hater.y - 36.0,
            84.0,
            72.0,
            Color::from_rgba(239, 71, 111, 255),
        );
        draw_text(&self.factor.to_string(), self.hater.x - 8.0, self.hater.y + 8.0, 28.0, WHITE);
    }

    fn draw_pinkie(&self, assets: &GameAssets, time_sec: f64) {
        let (px, py) = self.pinkie_pos();
        let sprite = if matches!(self.phase, Phase::Hit { .. }) {
            &assets.pinkie_oops
        } else if self.pinkie.y < 0.0 {
            &assets.pinkie_jump
        } else {
            &assets.pinkie_dash
        };
        if self.draw_sprite(sprite, time_sec, px - 48.0, py - 48.0, 96.0, 96.0) {
            draw_text(&self.seconds.to_string(), px - 8.0, py - 56.0, 24.0, WHITE);
            return;
        }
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

    fn draw_overlay(&self, assets: &GameAssets) {
        let Some(msg) = self.overlay_text() else {
            return;
        };
        draw_rectangle(0.0, 0.0, WORLD_W, WORLD_H, Color::from_rgba(15, 18, 32, 140));
        if matches!(self.phase, Phase::Title) {
            if let Some(logo) = &assets.logo {
                let logo_w = 360.0;
                let logo_h = (logo.height() / logo.width()) * logo_w;
                draw_texture_ex(
                    logo,
                    WORLD_W / 2.0 - logo_w / 2.0,
                    110.0,
                    WHITE,
                    DrawTextureParams {
                        dest_size: Some(vec2(logo_w, logo_h)),
                        ..Default::default()
                    },
                );
                draw_text(msg, WORLD_W / 2.0 - 340.0, 110.0 + logo_h + 48.0, 32.0, WHITE);
                return;
            }
        }
        draw_text(msg, WORLD_W / 2.0 - 300.0, WORLD_H / 2.0, 36.0, WHITE);
    }
}
