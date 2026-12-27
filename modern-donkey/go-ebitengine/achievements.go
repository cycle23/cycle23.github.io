package main

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type achievementDef struct {
	id    string
	name  string
	desc  string
	tier  int // 0=bronze, 1=silver, 2=gold, 3=mythic
	check func(g *game) bool
}

var allAchievements = []achievementDef{
	{"first_rooster", "First Cluck", "Catch your first rooster", 0, func(g *game) bool { return g.run.roosters >= 1 }},
	{"rooster_10", "Rooster Wrangler", "Catch 10 roosters in a run", 0, func(g *game) bool { return g.run.roosters >= 10 }},
	{"rooster_30", "Feathered Fury", "Catch 30 roosters in a run", 1, func(g *game) bool { return g.run.roosters >= 30 }},
	{"rooster_60", "Lord of the Coop", "Catch 120 roosters in a run", 3, func(g *game) bool { return g.run.roosters >= 120 }},
	{"first_sign", "Road Reader", "Shoot a wooden sign", 0, func(g *game) bool { return len(g.run.signs) >= 1 }},
	{"signs_15", "Sign Smasher", "Shoot 30 signs in a run", 1, func(g *game) bool { return len(g.run.signs) >= 30 }},
	{"signs_35", "Billboard Bane", "Shoot 70 signs in a run", 2, func(g *game) bool { return len(g.run.signs) >= 70 }},
	{"first_nature", "Critter Spotter", "Collect a nature sticker", 0, func(g *game) bool { return len(g.run.nature) >= 1 }},
	{"nature_20", "Barnyard Census", "Collect 35 nature stickers", 1, func(g *game) bool { return len(g.run.nature) >= 35 }},
	{"nature_45", "Ark Builder", "Collect 85 nature stickers", 3, func(g *game) bool { return len(g.run.nature) >= 85 }},
	{"first_obj", "Prop Collector", "Collect an object sticker", 0, func(g *game) bool { return len(g.run.objects) >= 1 }},
	{"obj_20", "Relic Hunter", "Collect 35 object stickers", 1, func(g *game) bool { return len(g.run.objects) >= 35 }},
	{"obj_45", "Hoarder Supreme", "Collect 85 object stickers", 3, func(g *game) bool { return len(g.run.objects) >= 85 }},
	{"gold_1", "Golden Eye", "Hit a 2-letter golden sticker", 0, func(g *game) bool { return len(g.run.golds) >= 1 }},
	{"gold_5", "Midas Touch", "Hit 10 golden stickers in a run", 2, func(g *game) bool { return len(g.run.golds) >= 10 }},
	{"gold_12", "Alchemist King", "Hit 25 golden stickers in a run", 3, func(g *game) bool { return len(g.run.golds) >= 25 }},
	{"life_1", "Nine Lives", "Earn an extra-life 1UP heart", 1, func(g *game) bool { return g.run.hearts >= 1 }},
	{"life_3", "Immortal Donkey", "Earn 6 extra-life hearts in a run", 3, func(g *game) bool { return g.run.hearts >= 6 }},
	{"orb_1", "Power Surge", "Catch a power-up orb", 0, func(g *game) bool { return len(g.run.powers) >= 1 }},
	{"orb_8", "Orb Magnet", "Catch 15 power-up orbs in a run", 1, func(g *game) bool { return len(g.run.powers) >= 15 }},
	{"orb_16", "Overcharged", "Catch 32 power-up orbs in a run", 2, func(g *game) bool { return len(g.run.powers) >= 32 }},
	{"goat_1", "Goat Bopper", "Defeat a goat with a power", 0, func(g *game) bool { return g.run.goats >= 1 }},
	{"goat_15", "Caprine Crusher", "Defeat 30 goats in a run", 1, func(g *game) bool { return g.run.goats >= 30 }},
	{"goat_35", "Stampede Breaker", "Defeat 75 goats in a run", 2, func(g *game) bool { return g.run.goats >= 75 }},
	{"goat_75", "Apocalypse Donkey", "Defeat 150 goats in a run", 3, func(g *game) bool { return g.run.goats >= 150 }},
	{"score_500", "Century Mark", "Reach 1,200 points in a run", 0, func(g *game) bool { return g.score >= 1200 }},
	{"score_2000", "High Roller", "Reach 5,000 points in a run", 2, func(g *game) bool { return g.score >= 5000 }},
	{"score_5000", "Grandmaster", "Reach 12,000 points in a run", 3, func(g *game) bool { return g.score >= 12000 }},
	{"win_run", "Pasture Champion", "Win all 7 levels", 2, func(g *game) bool { return g.finaleWon }},
	{"untouchable", "Untouchable", "Win with 4+ lives left", 3, func(g *game) bool { return g.finaleWon && g.lives >= 4 }},
}

func parseAchievementList(raw string) map[string]string {
	out := map[string]string{}
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if eq := strings.IndexByte(p, '='); eq > 0 {
			out[p[:eq]] = p[eq+1:]
		} else {
			out[p] = "Earned"
		}
	}
	return out
}

func encodeAchievementList(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k, ts := range m {
		if ts != "" {
			keys = append(keys, k+"="+ts)
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func achievementsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "refactor-donkey-go", "achievements_pr22.txt")
}

func loadAchievementsDesktop() map[string]string {
	p := achievementsPath()
	if p == "" {
		return map[string]string{}
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return map[string]string{}
	}
	return parseAchievementList(string(b))
}

func saveAchievementsDesktop(m map[string]string) {
	p := achievementsPath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, []byte(encodeAchievementList(m)), 0o644)
}

func (g *game) evaluateAchievements() {
	if g.achievements == nil {
		g.achievements = map[string]string{}
	}
	g.runAchievements = map[string]bool{}
	now := time.Now().Format("2006-01-02 15:04")
	changed := false
	for _, a := range allAchievements {
		if a.check(g) {
			g.runAchievements[a.id] = true
			if g.achievements[a.id] == "" {
				g.achievements[a.id] = now
				changed = true
			}
		}
	}
	if changed {
		saveAchievements(g.achievements)
	}
}

func heldAchievementCard() int {
	var px, py int
	held := false
	if ids := ebiten.TouchIDs(); len(ids) > 0 {
		px, py = ebiten.TouchPosition(ids[0])
		held = true
	} else if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		px, py = ebiten.CursorPosition()
		held = true
	}
	if !held {
		return 0
	}
	const cols, rows = 5, 6
	const x0, y0 = 28.0, 82.0
	const cellW, cellH = 242.0, 96.0
	fx, fy := float64(px), float64(py)
	if fx < x0 || fy < y0 {
		return 0
	}
	c := int((fx - x0) / cellW)
	r := int((fy - y0) / cellH)
	if c < 0 || c >= cols || r < 0 || r >= rows {
		return 0
	}
	idx := r*cols + c
	if idx < 0 || idx >= len(allAchievements) {
		return 0
	}
	return idx + 1
}

func (g *game) drawAchievementsScreen(screen *ebiten.Image) {
	screen.Fill(color.RGBA{16, 20, 22, 255})
	var titleFace, lblFace *text.GoTextFace
	if g.fonts != nil {
		titleFace, lblFace = g.fonts.title, g.fonts.label
	}
	unlocked := 0
	for _, a := range allAchievements {
		if g.achievements[a.id] != "" {
			unlocked++
		}
	}
	drawCenteredText(screen, titleFace, fmt.Sprintf("ACHIEVEMENTS  (%d / %d)", unlocked, len(allAchievements)), worldW/2, 42, roosterYellow)

	const cols, rows = 5, 6
	const x0, y0 = 28.0, 82.0
	const cellW, cellH = 242.0, 96.0
	tierColors := [4]color.RGBA{
		{186, 124, 64, 255},  // bronze
		{184, 198, 212, 255}, // silver
		{255, 216, 56, 255},  // gold
		{212, 112, 255, 255}, // mythic
	}
	for i, a := range allAchievements {
		c, r := i%cols, i/cols
		bx := float32(x0 + float64(c)*cellW)
		by := float32(y0 + float64(r)*cellH)
		got := g.achievements[a.id] != ""
		thisRun := g.runAchievements[a.id]
		bg := color.RGBA{30, 36, 34, 240}
		hdrBg := color.RGBA{22, 26, 25, 255}
		border := color.RGBA{64, 70, 68, 255}
		fg := color.Color(color.RGBA{120, 126, 122, 255})
		if got {
			bg = color.RGBA{42, 54, 48, 255}
			hdrBg = color.RGBA{28, 38, 34, 255}
			border = tierColors[a.tier%4]
			fg = creamColor
		}
		cw, ch := float32(cellW-8), float32(cellH-8)
		vector.DrawFilledRect(screen, bx, by, cw, ch, bg, false)
		// Distinct title label backdrop strip.
		vector.DrawFilledRect(screen, bx+2, by+2, cw-4, 28, hdrBg, false)
		vector.StrokeRect(screen, bx, by, cw, ch, 2, border, false)
		// Unique emblem on the left.
		mx, my := bx+26, by+ch/2
		drawAchievementEmblem(screen, i, mx, my, 15, border, got)
		titleF := g.signFace(i % 4)
		if titleF == nil {
			titleF = lblFace
		}
		drawCenteredText(screen, titleF, a.name, float64(bx+136), float64(by+16), fg)
		drawCenteredText(screen, g.hudLabelFace(), a.desc, float64(bx+136), float64(by+46), fg)
		if got {
			ts := g.achievements[a.id]
			foot := "EARNED " + ts
			footClr := color.Color(color.RGBA{180, 194, 176, 220})
			if thisRun {
				foot = "* THIS RUN - " + ts
				footClr = roosterYellow
			}
			drawCenteredText(screen, g.hudLabelFace(), foot, float64(bx+136), float64(by+72), footClr)
		}
	}
	achPrompt := "PRESS SPACE FOR TROPHY ROOM   -   ESC: RESTART"
	if g.trophyPausedInAch {
		achPrompt = "TAB / SPACE: RESUME TROPHY ROOM   -   ESC: RESTART"
	}
	drawPillBadge(screen, lblFace, achPrompt, worldW/2, 686, roosterYellow, inkColor)
	g.drawAchievementZoom(screen, titleFace, lblFace)
}

// drawAchievementEmblem renders a distinct geometric emblem for each of the 30 achievements.
func drawAchievementEmblem(screen *ebiten.Image, idx int, cx, cy, r float32, clr color.RGBA, got bool) {
	fill := color.RGBA{56, 62, 60, 255}
	fg := color.RGBA{110, 116, 112, 255}
	if got {
		fill = clr
		fg = inkColor
	}
	vector.DrawFilledCircle(screen, cx, cy, r+2, inkColor, true)
	vector.DrawFilledCircle(screen, cx, cy, r, fill, true)
	switch idx % 6 {
	case 0: // diamond / gem
		var p vector.Path
		p.MoveTo(cx, cy-r*0.65)
		p.LineTo(cx+r*0.55, cy)
		p.LineTo(cx, cy+r*0.65)
		p.LineTo(cx-r*0.55, cy)
		p.Close()
		fillPath(screen, &p, fg)
	case 1: // crown / crest bars
		vector.DrawFilledRect(screen, cx-r*0.5, cy-r*0.2, r, r*0.55, fg, false)
		vector.DrawFilledCircle(screen, cx-r*0.35, cy-r*0.35, 2.5, fg, true)
		vector.DrawFilledCircle(screen, cx, cy-r*0.48, 3, fg, true)
		vector.DrawFilledCircle(screen, cx+r*0.35, cy-r*0.35, 2.5, fg, true)
	case 2: // starburst / cross
		vector.StrokeLine(screen, cx-r*0.55, cy, cx+r*0.55, cy, 2.5, fg, true)
		vector.StrokeLine(screen, cx, cy-r*0.55, cx, cy+r*0.55, 2.5, fg, true)
		vector.StrokeLine(screen, cx-r*0.38, cy-r*0.38, cx+r*0.38, cy+r*0.38, 2, fg, true)
		vector.StrokeLine(screen, cx+r*0.38, cy-r*0.38, cx-r*0.38, cy+r*0.38, 2, fg, true)
	case 3: // concentric target rings
		vector.StrokeCircle(screen, cx, cy, r*0.62, 2, fg, true)
		vector.DrawFilledCircle(screen, cx, cy, r*0.28, fg, true)
	case 4: // chevron / shield
		vector.StrokeLine(screen, cx-r*0.45, cy-r*0.2, cx, cy+r*0.35, 2.8, fg, true)
		vector.StrokeLine(screen, cx+r*0.45, cy-r*0.2, cx, cy+r*0.35, 2.8, fg, true)
		vector.StrokeLine(screen, cx-r*0.45, cy-r*0.48, cx, cy+r*0.05, 2.2, fg, true)
		vector.StrokeLine(screen, cx+r*0.45, cy-r*0.48, cx, cy+r*0.05, 2.2, fg, true)
	default: // triad dots
		for k := 0; k < 3; k++ {
			a := float64(idx)*0.4 + float64(k)*2.094
			vector.DrawFilledCircle(screen, cx+float32(math.Cos(a))*r*0.42, cy+float32(math.Sin(a))*r*0.42, 3.2, fg, true)
		}
	}
}

func (g *game) drawAchievementZoom(screen *ebiten.Image, titleFace, lblFace *text.GoTextFace) {
	if g.achZoomCard <= 0 || g.achZoomCard > len(allAchievements) {
		return
	}
	idx := g.achZoomCard - 1
	a := allAchievements[idx]
	got := g.achievements[a.id] != ""
	tierColors := [4]color.RGBA{
		{186, 124, 64, 255},
		{184, 198, 212, 255},
		{255, 216, 56, 255},
		{212, 112, 255, 255},
	}
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, color.RGBA{0, 0, 0, 185}, false)
	bw, bh := float32(680), float32(340)
	bx, by := float32(worldW/2)-bw/2, float32(worldH/2)-bh/2
	border := color.RGBA{96, 104, 100, 255}
	if got {
		border = tierColors[a.tier%4]
	}
	vector.DrawFilledRect(screen, bx-4, by-4, bw+8, bh+8, border, false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{26, 34, 32, 250}, false)
	drawAchievementEmblem(screen, idx, float32(worldW/2), by+78, 42, border, got)
	drawCenteredText(screen, titleFace, a.name, worldW/2, float64(by+156), roosterYellow)
	drawCenteredText(screen, lblFace, a.desc, worldW/2, float64(by+214), creamColor)
	status := "LOCKED"
	statusClr := color.RGBA{160, 160, 160, 255}
	if got {
		status = "UNLOCKED"
		statusClr = color.RGBA{112, 236, 128, 255}
	}
	drawCenteredText(screen, lblFace, status, worldW/2, float64(by+264), statusClr)
	drawCenteredText(screen, lblFace, "Tap anywhere to close", worldW/2, float64(by+308), color.RGBA{190, 190, 190, 220})
}
