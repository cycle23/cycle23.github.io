package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// packOrder is the canonical progressive download sequence after the initial HTML PLAY click.
// "boot" is fetched in parallel with the slim WASM binary; the rest stream gently during gameplay.
var packOrder = []string{
	"boot",
	"level2",
	"level3",
	"level4",
	"level5",
	"level6",
	"level7",
	"sf2",
	"level8",
	"level9",
	"level10",
	"trophyvo",
}

// requiredPacksForLevel returns the pack names that must be loaded before entering level.
func requiredPacksForLevel(level int) []string {
	switch {
	case level <= 1:
		return []string{"boot"}
	case level >= 2 && level <= 6:
		return []string{fmt.Sprintf("level%d", level)}
	case level == 7:
		return []string{"level7", "sf2"}
	case level == 8:
		return []string{"level8"} // pure-Go tropical DSP, zero SF2 required
	case level == 9:
		return []string{"level9", "sf2"}
	case level == 10:
		return []string{"level10", "sf2"}
	default:
		return []string{"trophyvo", "sf2"}
	}
}

func allPacksReady(packs []string) bool {
	for _, p := range packs {
		if !isPackReady(p) {
			return false
		}
	}
	return true
}

func firstMissingPack(packs []string) string {
	for _, p := range packs {
		if !isPackReady(p) {
			return p
		}
	}
	return ""
}

// fileIDToLogicalPack maps on-disk l1..l7 numbering (via levelLayerFileID = [7]int{1,2,3,5,6,7,4})
// to the progressive pack name.
func fileIDToLogicalPack(fileID int) string {
	for idx, fid := range levelLayerFileID {
		if fid == fileID {
			lv := idx + 1
			if lv == 1 {
				return "boot"
			}
			return fmt.Sprintf("level%d", lv)
		}
	}
	return "boot"
}

func parseLPrefix(name string) (int, bool) {
	if !strings.HasPrefix(name, "l") {
		return 0, false
	}
	i := 1
	for i < len(name) && name[i] >= '0' && name[i] <= '9' {
		i++
	}
	if i == 1 || i >= len(name) || (name[i] != '_' && name[i] != '.') {
		return 0, false
	}
	n, err := strconv.Atoi(name[1:i])
	if err != nil {
		return 0, false
	}
	return n, true
}

// classifyAssetPack assigns every relative path under assets/ (using forward slashes,
// e.g. "assets/layers/l8_sky.png") to one of the 12 progressive packs.
func classifyAssetPack(relPath string) string {
	p := filepath.ToSlash(relPath)
	p = strings.TrimPrefix(p, "./")
	if !strings.HasPrefix(p, "assets/") {
		p = "assets/" + p
	}
	base := filepath.Base(p)

	// 1. SoundFont
	if p == "assets/audio/chamber-gs.sf2" {
		return "sf2"
	}
	// 2. Fonts -> boot (also copied separately for HTML landing page)
	if strings.HasPrefix(p, "assets/fonts/") {
		return "boot"
	}
	// 3. Trophy room VO -> last pack
	if strings.HasPrefix(p, "assets/audio/trophyvo/") {
		return "trophyvo"
	}
	// 4. Per-level background images (on-disk l1..l7 numbering)
	if strings.HasPrefix(p, "assets/levels/") {
		if strings.HasPrefix(base, "bg_l") && len(base) > 4 && base[4] >= '1' && base[4] <= '7' {
			return fileIDToLogicalPack(int(base[4] - '0'))
		}
		return "boot"
	}
	// 5. Layers, pieces, props
	if strings.HasPrefix(p, "assets/layers/") || strings.HasPrefix(p, "assets/pieces/") || strings.HasPrefix(p, "assets/props/") {
		if n, ok := parseLPrefix(base); ok {
			if n >= 8 && n <= 10 {
				return fmt.Sprintf("level%d", n)
			}
			if n >= 1 && n <= 7 {
				return fileIDToLogicalPack(n)
			}
		}
		// Named character props live in the logical level where they shine; pianist in L4.
		switch base {
		case "pianist.png":
			return "level4"
		}
		return "boot"
	}
	// 6. Original 2015 art & smooth photo donkey -> final Level 7
	if strings.HasPrefix(p, "assets/orig/") {
		return "level7"
	}
	if strings.HasPrefix(p, "assets/smooth/donkey-") {
		return "level7"
	}
	if strings.HasPrefix(p, "assets/smooth/") {
		return "boot"
	}
	// 7. Root themed donkey sprites
	switch p {
	case "assets/donkey-meditate.png":
		return "level5"
	case "assets/donkey-ski.png", "assets/donkey-ski-jump.png":
		return "level6"
	}
	if strings.HasPrefix(base, "donkey-l") && strings.HasSuffix(base, ".png") {
		rest := strings.TrimPrefix(base, "donkey-l")
		if idx := strings.IndexByte(rest, '-'); idx > 0 {
			if n, err := strconv.Atoi(rest[:idx]); err == nil && n >= 2 && n <= 10 {
				return fmt.Sprintf("level%d", n)
			}
		}
	}
	// 8. Per-level VO banks (logical numbering l1..l7)
	if strings.HasPrefix(p, "assets/audio/lvlvo/") {
		if n, ok := parseLPrefix(base); ok && n >= 1 && n <= 7 {
			if n == 1 {
				return "boot"
			}
			return fmt.Sprintf("level%d", n)
		}
		return "boot"
	}
	// 9. vo45 variety clips: 01..05 boot (L1), 06..10 level2, 11..15 level3
	if strings.HasPrefix(p, "assets/audio/vo45/") {
		ext := strings.TrimSuffix(base, ".ogg")
		if len(ext) >= 2 {
			if num, err := strconv.Atoi(ext[len(ext)-2:]); err == nil {
				switch {
				case num >= 1 && num <= 5:
					return "boot"
				case num >= 6 && num <= 10:
					return "level2"
				case num >= 11 && num <= 15:
					return "level3"
				}
			}
		}
		return "boot"
	}
	// 10. Audio files
	if strings.HasPrefix(p, "assets/audio/") {
		switch base {
		// Default L1 music & ambience + core SFX/VO
		case "music_folk.ogg", "amb_l1_farm.ogg", "level_announce_1.ogg",
			"hoof.ogg", "coin.ogg", "toons_jump.ogg", "hyb_gameover.ogg",
			"vo_fenrir_coin.ogg", "vo_fenrir_jump.ogg", "vo_fenrir_gameover.ogg",
			"rooster_crow.ogg", "f_intro.ogg", "f_level_clear.ogg",
			"pw_fiddle_shock.ogg", "pw_piano_crash.ogg", "pw_yodel_get.ogg", "pw_yodel_hit.ogg":
			return "boot"
		// Logical L2
		case "coldwet.ogg", "amb_l2_meadow.ogg", "level_announce_2.ogg":
			return "level2"
		// Logical L3
		case "music_goldrush.ogg", "amb_l3_canyon.ogg", "level_announce_3.ogg":
			return "level3"
		// Logical L4
		case "music_ragtime.ogg", "amb_l5_town.ogg", "level_announce_4.ogg":
			return "level4"
		// Logical L5
		case "music_fiddle_hybrid.ogg", "amb_l6_forest.ogg", "level_announce_5.ogg":
			return "level5"
		// Logical L6
		case "music_polka.ogg", "amb_l7_alpine.ogg", "level_announce_6.ogg":
			return "level6"
		// Logical L7 (Original + Finale VOs)
		case "orig_coldwet.ogg", "amb_l4_psyched.ogg", "level_announce_7.ogg",
			"goatpile_killed.ogg", "finale_won.ogg", "finale_lost.ogg":
			return "level7"
		// Composer levels 8, 9, 10
		case "level_announce_8.ogg":
			return "level8"
		case "level_announce_9.ogg":
			return "level9"
		case "level_announce_10.ogg":
			return "level10"
		}
		// Alternate SFX & voice packs not needed on initial boot -> deferred into trophyvo
		if strings.HasPrefix(base, "ag_") ||
			strings.HasPrefix(base, "hyb_") ||
			strings.HasPrefix(base, "toons_") ||
			strings.HasPrefix(base, "lofi_") ||
			strings.HasPrefix(base, "orig_") ||
			strings.HasPrefix(base, "miner_") ||
			strings.HasPrefix(base, "vo_squeak_") ||
			strings.HasPrefix(base, "vo_radio_") ||
			strings.HasPrefix(base, "f_coin_") ||
			strings.HasPrefix(base, "f_hit_") ||
			strings.HasPrefix(base, "f_jump_") ||
			strings.HasPrefix(base, "jvo_") ||
			base == "jump.ogg" || base == "gameover.ogg" {
			return "trophyvo"
		}
		return "boot"
	}

	return "boot"
}
