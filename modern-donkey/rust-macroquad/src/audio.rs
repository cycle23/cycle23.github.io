use macroquad::audio::{load_sound_from_bytes, play_sound, stop_sound, PlaySoundParams, Sound};

use crate::state::GameEvent;

pub struct GameAudio {
    music: Option<Sound>,
    coin: Option<Sound>,
    jump: Option<Sound>,
    gameover: Option<Sound>,
    music_playing: bool,
}

impl GameAudio {
    pub async fn load() -> Self {
        Self {
            music: load_sound_from_bytes(include_bytes!("../assets/audio/coldwet.ogg")).await.ok(),
            coin: load_sound_from_bytes(include_bytes!("../assets/audio/coin.ogg")).await.ok(),
            jump: load_sound_from_bytes(include_bytes!("../assets/audio/jump.ogg")).await.ok(),
            gameover: load_sound_from_bytes(include_bytes!("../assets/audio/gameover.ogg")).await.ok(),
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
            let (sound, volume) = match event {
                GameEvent::Jump | GameEvent::LevelClear => (&self.jump, 0.7),
                GameEvent::Coin => (&self.coin, 0.7),
                GameEvent::Hit => (&self.gameover, 0.8),
            };
            if let Some(s) = sound {
                play_sound(s, PlaySoundParams { looped: false, volume });
            }
        }
    }
}
