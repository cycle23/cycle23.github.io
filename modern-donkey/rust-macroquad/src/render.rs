use macroquad::prelude::*;

use crate::assets::{GameAssets, DASH_FRAMES, DASH_FRAME_H, DASH_FRAME_SEC, DASH_FRAME_W};
use crate::constants::{WORLD_H, WORLD_W};
use crate::state::{Game, Phase, RenderSnapshot};

fn lerp_snap(prev: f32, curr: f32, alpha: f32) -> f32 {
    if (curr - prev).abs() > 400.0 {
        curr
    } else {
        prev + (curr - prev) * alpha
    }
}

impl Game {
    pub fn draw(&self, assets: &GameAssets, prev: &RenderSnapshot, alpha: f32, time_sec: f64) {
        let offset = lerp_snap(prev.ground_offset, self.ground_offset, alpha);
        let cx = lerp_snap(prev.coin.0, self.coin.x, alpha);
        let cy = lerp_snap(prev.coin.1, self.coin.y, alpha);
        let hx = lerp_snap(prev.hater.0, self.hater.x, alpha);
        let hy = lerp_snap(prev.hater.1, self.hater.y, alpha);
        let (cpx, cpy) = self.pinkie_pos();
        let px = lerp_snap(prev.pinkie.0, cpx, alpha);
        let py = lerp_snap(prev.pinkie.1, cpy, alpha);

        self.draw_background(assets, offset);
        self.draw_coin(assets, cx, cy);
        self.draw_hater(assets, hx, hy);
        self.draw_pinkie(assets, px, py, time_sec);
        self.draw_hud();
        self.draw_overlay(assets);
    }

    fn draw_tiled(&self, tex: &Texture2D, offset: f32, y: f32) {
        let tile_w = tex.width();
        let shift = ((offset % tile_w) + tile_w) % tile_w;
        let mut x = -shift;
        while x < WORLD_W + tile_w {
            draw_texture(tex, x, y, WHITE);
            x += tile_w;
        }
    }

    fn draw_background(&self, assets: &GameAssets, ground_offset: f32) {
        clear_background(Color::from_rgba(29, 37, 71, 255));
        draw_texture(&assets.clouds, 0.0, 0.0, WHITE);
        self.draw_tiled(&assets.ground_map, ground_offset, WORLD_H - assets.ground_map.height());
    }

    fn draw_coin(&self, assets: &GameAssets, x: f32, y: f32) {
        draw_texture(&assets.coin, x - 36.0, y - 36.0, WHITE);
        draw_text(&self.points.to_string(), x - 8.0, y + 52.0, 22.0, GOLD);
    }

    fn draw_hater(&self, assets: &GameAssets, x: f32, y: f32) {
        draw_texture(&assets.hater, x - 48.0, y - 36.0, WHITE);
        draw_text(&self.factor.to_string(), x - 8.0, y + 54.0, 24.0, WHITE);
    }

    fn draw_pinkie(&self, assets: &GameAssets, px: f32, py: f32, time_sec: f64) {
        let draw_w = DASH_FRAME_W * self.scale_x;
        let draw_h = DASH_FRAME_H * self.scale_y;
        let draw_x = px - draw_w / 2.0;
        let draw_y = py + 48.0 - draw_h;

        if matches!(self.phase, Phase::Hit { .. }) {
            draw_texture_ex(
                &assets.pinkie_oops,
                draw_x,
                draw_y,
                WHITE,
                DrawTextureParams {
                    dest_size: Some(vec2(draw_w, draw_h)),
                    ..Default::default()
                },
            );
        } else if self.pinkie.y < 0.0 {
            draw_texture_ex(
                &assets.pinkie_jump,
                draw_x,
                draw_y,
                WHITE,
                DrawTextureParams {
                    dest_size: Some(vec2(draw_w, draw_h)),
                    ..Default::default()
                },
            );
        } else {
            let frame = ((time_sec / DASH_FRAME_SEC) as usize % DASH_FRAMES) as f32;
            draw_texture_ex(
                &assets.pinkie_dash,
                draw_x,
                draw_y,
                WHITE,
                DrawTextureParams {
                    source: Some(Rect::new(frame * DASH_FRAME_W, 0.0, DASH_FRAME_W, DASH_FRAME_H)),
                    dest_size: Some(vec2(draw_w, draw_h)),
                    ..Default::default()
                },
            );
        }
        draw_text(&self.seconds.to_string(), px - 8.0, py - 56.0, 24.0, WHITE);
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
            draw_texture(&assets.logo, (WORLD_W - assets.logo.width()) / 2.0, 90.0, WHITE);
            draw_text(msg, WORLD_W / 2.0 - 340.0, 90.0 + assets.logo.height() + 48.0, 32.0, WHITE);
            return;
        }
        draw_text(msg, WORLD_W / 2.0 - 300.0, WORLD_H / 2.0, 36.0, WHITE);
    }
}
