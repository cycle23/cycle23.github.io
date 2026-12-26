use macroquad::prelude::*;

pub const DASH_FRAMES: usize = 3;
pub const DASH_FRAME_W: f32 = 106.0;
pub const DASH_FRAME_H: f32 = 96.0;
pub const DASH_STRIDE_PX: f32 = 31.0; // 240 px/s base / 31 px ~= 7.7 fps; scales with run speed.

pub struct GameAssets {
    pub clouds: Texture2D,
    pub ground_map: Texture2D,
    pub logo: Texture2D,
    pub coin: Texture2D,
    pub hater: Texture2D,
    pub pinkie_dash: Texture2D,
    pub pinkie_jump: Texture2D,
    pub pinkie_oops: Texture2D,
}

fn load_png(bytes: &[u8]) -> Texture2D {
    let tex = Texture2D::from_file_with_format(bytes, Some(ImageFormat::Png));
    tex.set_filter(FilterMode::Linear);
    tex
}

pub async fn load_assets() -> GameAssets {
    GameAssets {
        clouds: load_png(include_bytes!("../assets/clouds.png")),
        ground_map: load_png(include_bytes!("../assets/map.png")),
        logo: load_png(include_bytes!("../assets/logo.png")),
        coin: load_png(include_bytes!("../assets/rooster.png")),
        hater: load_png(include_bytes!("../assets/goat.png")),
        pinkie_dash: load_png(include_bytes!("../assets/donkey-dash.png")),
        pinkie_jump: load_png(include_bytes!("../assets/donkey-jump.png")),
        pinkie_oops: load_png(include_bytes!("../assets/donkey-oops.png")),
    }
}
