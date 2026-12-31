// packassets bundles modern-donkey/go-ebitengine/assets into progressive DGPK binary packs
// plus manifest.json. Run from modern-donkey/go-ebitengine directory:
//
//	go run ./cmd/packassets -out ../../play/packs -build 20261231-1500
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

var levelLayerFileID = [7]int{1, 2, 3, 5, 6, 7, 4}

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

func classifyAssetPack(relPath string) string {
	p := filepath.ToSlash(relPath)
	p = strings.TrimPrefix(p, "./")
	if !strings.HasPrefix(p, "assets/") {
		p = "assets/" + p
	}
	base := filepath.Base(p)

	if p == "assets/audio/chamber-gs.sf2" {
		return "sf2"
	}
	if strings.HasPrefix(p, "assets/fonts/") {
		return "boot"
	}
	if strings.HasPrefix(p, "assets/audio/trophyvo/") {
		return "trophyvo"
	}
	if strings.HasPrefix(p, "assets/levels/") {
		if strings.HasPrefix(base, "bg_l") && len(base) > 4 && base[4] >= '1' && base[4] <= '7' {
			return fileIDToLogicalPack(int(base[4] - '0'))
		}
		return "boot"
	}
	if strings.HasPrefix(p, "assets/layers/") || strings.HasPrefix(p, "assets/pieces/") || strings.HasPrefix(p, "assets/props/") {
		if n, ok := parseLPrefix(base); ok {
			if n >= 8 && n <= 10 {
				return fmt.Sprintf("level%d", n)
			}
			if n >= 1 && n <= 7 {
				return fileIDToLogicalPack(n)
			}
		}
		if base == "pianist.png" {
			return "level4"
		}
		return "boot"
	}
	if strings.HasPrefix(p, "assets/orig/") {
		return "level7"
	}
	if strings.HasPrefix(p, "assets/smooth/donkey-") {
		return "level7"
	}
	if strings.HasPrefix(p, "assets/smooth/") {
		return "boot"
	}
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
	if strings.HasPrefix(p, "assets/audio/lvlvo/") {
		if n, ok := parseLPrefix(base); ok && n >= 1 && n <= 7 {
			if n == 1 {
				return "boot"
			}
			return fmt.Sprintf("level%d", n)
		}
		return "boot"
	}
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
	if strings.HasPrefix(p, "assets/audio/") {
		switch base {
		case "music_folk.ogg", "amb_l1_farm.ogg", "level_announce_1.ogg",
			"hoof.ogg", "coin.ogg", "toons_jump.ogg", "hyb_gameover.ogg",
			"vo_fenrir_coin.ogg", "vo_fenrir_jump.ogg", "vo_fenrir_gameover.ogg",
			"rooster_crow.ogg", "f_intro.ogg", "f_level_clear.ogg",
			"pw_fiddle_shock.ogg", "pw_piano_crash.ogg", "pw_yodel_get.ogg", "pw_yodel_hit.ogg":
			return "boot"
		case "coldwet.ogg", "amb_l2_meadow.ogg", "level_announce_2.ogg":
			return "level2"
		case "music_goldrush.ogg", "amb_l3_canyon.ogg", "level_announce_3.ogg":
			return "level3"
		case "music_ragtime.ogg", "amb_l5_town.ogg", "level_announce_4.ogg":
			return "level4"
		case "music_fiddle_hybrid.ogg", "amb_l6_forest.ogg", "level_announce_5.ogg":
			return "level5"
		case "music_polka.ogg", "amb_l7_alpine.ogg", "level_announce_6.ogg":
			return "level6"
		case "orig_coldwet.ogg", "amb_l4_psyched.ogg", "level_announce_7.ogg",
			"goatpile_killed.ogg", "finale_won.ogg", "finale_lost.ogg":
			return "level7"
		case "level_announce_8.ogg":
			return "level8"
		case "level_announce_9.ogg":
			return "level9"
		case "level_announce_10.ogg":
			return "level10"
		}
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

type manifest struct {
	BuildID string           `json:"buildId"`
	Order   []string         `json:"order"`
	Sizes   map[string]int64 `json:"sizes"`
	Counts  map[string]int   `json:"counts"`
}

func main() {
	srcDir := flag.String("src", "assets", "assets root directory")
	outDir := flag.String("out", "web/packs", "output packs directory")
	buildID := flag.String("build", "dev", "build id written into manifest.json")
	flag.Parse()

	buckets := make(map[string][]string, len(packOrder))
	for _, p := range packOrder {
		buckets[p] = nil
	}

	err := filepath.WalkDir(*srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// Keep OFL.txt out of packs; only bundle runtime assets.
		if strings.HasSuffix(strings.ToLower(path), ".txt") {
			return nil
		}
		rel, err := filepath.Rel(".", path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		pack := classifyAssetPack(relSlash)
		buckets[pack] = append(buckets[pack], relSlash)
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "walk %s: %v\n", *srcDir, err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", *outDir, err)
		os.Exit(1)
	}

	m := manifest{
		BuildID: *buildID,
		Order:   packOrder,
		Sizes:   make(map[string]int64, len(packOrder)),
		Counts:  make(map[string]int, len(packOrder)),
	}
	var grandTotal int64
	for _, name := range packOrder {
		paths := buckets[name]
		sort.Strings(paths)
		var buf bytes.Buffer
		buf.WriteString("DGPK")
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(paths)))
		for _, rp := range paths {
			data, err := os.ReadFile(rp)
			if err != nil {
				fmt.Fprintf(os.Stderr, "read %s: %v\n", rp, err)
				os.Exit(1)
			}
			_ = binary.Write(&buf, binary.LittleEndian, uint16(len(rp)))
			buf.WriteString(rp)
			_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
			buf.Write(data)
		}
		outPath := filepath.Join(*outDir, name+".pack")
		if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", outPath, err)
			os.Exit(1)
		}
		m.Sizes[name] = int64(buf.Len())
		m.Counts[name] = len(paths)
		grandTotal += int64(buf.Len())
		fmt.Printf("  %-10s %3d files  %6.2f MB\n", name, len(paths), float64(buf.Len())/(1024*1024))
	}

	mj, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal manifest: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(*outDir, "manifest.json"), mj, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write manifest: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("TOTAL: %.2f MB across %d packs -> %s\n", float64(grandTotal)/(1024*1024), len(packOrder), *outDir)
}
