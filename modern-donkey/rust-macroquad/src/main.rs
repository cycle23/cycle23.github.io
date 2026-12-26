mod assets;
mod audio;
mod constants;
mod render;
mod state;
mod storage;
mod update;

use macroquad::prelude::*;

use assets::load_assets;
use audio::GameAudio;
use constants::{JUMP_BUFFER_SEC, STEP_SEC, WORLD_H, WORLD_W};
use state::{Game, Phase};

fn window_conf() -> Conf {
    Conf {
        window_title: "Refactor Donkey (Rust + macroquad)".to_owned(),
        window_width: WORLD_W as i32,
        window_height: WORLD_H as i32,
        window_resizable: true,
        high_dpi: true,
        ..Default::default()
    }
}

#[macroquad::main(window_conf)]
async fn main() {
    let assets = load_assets().await;
    let mut audio = GameAudio::load().await;
    let mut game = Game::new();
    game.high_score = storage::load_high_score();
    let mut prev = game.snapshot();
    let mut accumulator = 0.0_f32;

    loop {
        let action = is_key_pressed(KeyCode::Space)
            || is_key_pressed(KeyCode::Up)
            || is_key_pressed(KeyCode::Enter)
            || is_mouse_button_pressed(MouseButton::Left);

        if action {
            match game.phase {
                Phase::Title | Phase::GameOver => {
                    game.reset_round(true);
                    prev = game.snapshot();
                    audio.play_music();
                }
                Phase::Playing => game.jump_buffer = JUMP_BUFFER_SEC,
                _ => {}
            }
        }
        game.jump_held = is_key_down(KeyCode::Space)
            || is_key_down(KeyCode::Up)
            || is_key_down(KeyCode::Enter)
            || is_mouse_button_down(MouseButton::Left);

        accumulator += get_frame_time().min(0.1);
        while accumulator >= STEP_SEC {
            prev = game.snapshot();
            game.step();
            audio.play_events(&game.events);
            if matches!(game.phase, Phase::GameOver) {
                audio.stop_music();
            }
            accumulator -= STEP_SEC;
        }

        game.draw(&assets, &prev, accumulator / STEP_SEC, get_time());
        next_frame().await;
    }
}
