use std::fs::File;
use std::io::BufReader;

use image::codecs::gif::GifDecoder;
use image::AnimationDecoder;
use macroquad::prelude::*;

pub struct AnimSprite {
    pub frames: Vec<Texture2D>,
    pub delays_ms: Vec<u32>,
    pub total_ms: u32,
}

impl AnimSprite {
    pub fn frame_at(&self, time_sec: f64) -> Option<&Texture2D> {
        if self.frames.is_empty() {
            return None;
        }
        if self.frames.len() == 1 || self.total_ms == 0 {
            return self.frames.first();
        }
        let pos = ((time_sec * 1000.0) as u32) % self.total_ms;
        let mut acc = 0_u32;
        for (i, d) in self.delays_ms.iter().enumerate() {
            acc += *d;
            if pos < acc {
                return self.frames.get(i);
            }
        }
        self.frames.first()
    }
}

pub struct GameAssets {
    pub clouds: Option<Texture2D>,
    pub ground_map: Option<Texture2D>,
    pub logo: Option<Texture2D>,
    pub coin: Option<AnimSprite>,
    pub hater: Option<AnimSprite>,
    pub pinkie_dash: Option<AnimSprite>,
    pub pinkie_jump: Option<AnimSprite>,
    pub pinkie_oops: Option<AnimSprite>,
}

fn load_gif(path: &str) -> Option<AnimSprite> {
    let file = File::open(path).ok()?;
    let decoder = GifDecoder::new(BufReader::new(file)).ok()?;
    let decoded = decoder.into_frames().collect_frames().ok()?;
    if decoded.is_empty() {
        return None;
    }

    let mut frames = Vec::with_capacity(decoded.len());
    let mut delays_ms = Vec::with_capacity(decoded.len());
    let mut total_ms = 0_u32;

    for frame in decoded {
        let (num, den) = frame.delay().numer_denom_ms();
        let delay = if den > 0 && num / den > 0 { num / den } else { 100 };
        let rgba = frame.into_buffer();
        let tex = Texture2D::from_rgba8(rgba.width() as u16, rgba.height() as u16, rgba.as_raw());
        frames.push(tex);
        delays_ms.push(delay);
        total_ms += delay;
    }

    Some(AnimSprite { frames, delays_ms, total_ms })
}

async fn try_load_png(path: &str) -> Option<Texture2D> {
    load_texture(path).await.ok()
}

pub async fn load_assets() -> GameAssets {
    GameAssets {
        clouds: try_load_png("../../media/images/clouds.png").await,
        ground_map: try_load_png("../../media/images/map.png").await,
        logo: try_load_png("../../media/images/logo.png").await,
        coin: load_gif("../../media/animations/coin.gif"),
        hater: load_gif("../../media/animations/trollface.gif"),
        pinkie_dash: load_gif("../../media/animations/pie-dash.gif"),
        pinkie_jump: load_gif("../../media/animations/pie-jump.gif"),
        pinkie_oops: load_gif("../../media/animations/pie-oops.gif"),
    }
}
