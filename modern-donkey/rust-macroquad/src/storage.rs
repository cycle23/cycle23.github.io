use std::env;
use std::fs;
use std::path::{Path, PathBuf};

fn high_score_path() -> Option<PathBuf> {
    #[cfg(target_os = "windows")]
    let base = env::var_os("APPDATA").map(PathBuf::from)?;
    #[cfg(not(target_os = "windows"))]
    let base = env::var_os("XDG_CONFIG_HOME")
        .map(PathBuf::from)
        .or_else(|| env::var_os("HOME").map(|h| PathBuf::from(h).join(".config")))?;
    Some(base.join("refactor-donkey").join("highscore.txt"))
}

pub fn load_high_score_from(path: &Path) -> i32 {
    fs::read_to_string(path)
        .ok()
        .and_then(|s| s.trim().parse::<i32>().ok())
        .filter(|&v| v > 0)
        .unwrap_or(0)
}

pub fn save_high_score_to(path: &Path, score: i32) {
    if score <= load_high_score_from(path) {
        return;
    }
    if let Some(parent) = path.parent() {
        let _ = fs::create_dir_all(parent);
    }
    let _ = fs::write(path, score.to_string());
}

pub fn load_high_score() -> i32 {
    high_score_path()
        .map(|p| load_high_score_from(&p))
        .unwrap_or(0)
}

pub fn save_high_score(score: i32) {
    if let Some(path) = high_score_path() {
        save_high_score_to(&path, score);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn high_score_round_trip() {
        let path = env::temp_dir().join(format!("refactor-donkey-test-{}.txt", std::process::id()));
        let _ = fs::remove_file(&path);

        assert_eq!(load_high_score_from(&path), 0);
        save_high_score_to(&path, 12);
        assert_eq!(load_high_score_from(&path), 12);

        // Lower score must not overwrite.
        save_high_score_to(&path, 5);
        assert_eq!(load_high_score_from(&path), 12);

        let _ = fs::write(&path, "not-a-number");
        assert_eq!(load_high_score_from(&path), 0);

        let _ = fs::remove_file(&path);
    }
}
