use macroquad::audio::{load_sound, play_sound, stop_sound, PlaySoundParams, Sound};

use crate::state::GameEvent;

pub struct GameAudio {
    music: Option<Sound>,
    jump: Option<Sound>,
    music_playing: bool,
}

impl GameAudio {
    // macroquad decodes .ogg and .wav natively; coin.mp3 / gameover.mp3 are skipped unless converted.
    pub async fn load() -> Self {
        Self {
            music: load_sound("../../media/music/coldwet.ogg").await.ok(),
            jump: load_sound("../../media/sound/jump.ogg").await.ok(),
            music_playing: false,
        }
    }

    pub fn play_music(&mut self) {
        if self.music_playing {
            return;
        }
        if let Some(sound) = &self.music {
            play_sound(sound, PlaySoundParams { looped: true, volume: 0.25 });
            self.music_playing = true;
        }
    }

    pub fn stop_music(&mut self) {
        if let Some(sound) = &self.music {
            stop_sound(sound);
        }
        self.music_playing = false;
    }

    pub fn play_events(&self, events: &[GameEvent]) {
        for event in events {
            if matches!(event, GameEvent::Jump | GameEvent::LevelClear) {
                if let Some(sound) = &self.jump {
                    play_sound(sound, PlaySoundParams { looped: false, volume: 0.7 });
                }
            }
        }
    }
}
