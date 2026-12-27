package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// End-of-run finale and trophy room.
//
// When the run ends (out of lives, or clearing the final level) the game shows a full-screen
// collection: a hero banner (the goat that got you, or your donkey if you won) and four quadrants
// that pack every item gathered across the whole run: SIGNS, NATURE, OBJECTS, and SPECIALS (gold
// keys, roosters, power-ups, 1UP hearts). Space then opens the trophy room, which presents each
// distinct trophy one at a time, enlarged, spinning in fake 3D under a spotlight, fading in and
// out in random order. Space skips ahead; after the last one, Space starts a new run.

const (
	finaleFillTicks  = 180 // quadrants fill over 3s
	trophyShowTicks  = 270 // per trophy: fade in, hold/spin, fade out
	trophyFadeTicks  = 50
	trophyPerspF     = 900.0
	trophyTargetH    = 300.0
	trophyMaxW       = 560.0
)

type specialKind int

const (
	specialGold specialKind = iota
	specialRooster
	specialPower
	specialHeart
)

type specialItem struct {
	kind  specialKind
	prop  sceneProp
	power powerKind
}

type trophy struct {
	caption  string
	voiceKey string // optional assets/audio/trophyvo/<voiceKey>.ogg
	count    int
	level   int // 1..7 level where this item appeared (drives VO, music, and back-layer fade)
	gold    bool
	draw    func(g *game) *ebiten.Image // resolved lazily (assets may be nil in tests)
}

type runStats struct {
	signs       []sceneProp
	nature      []sceneProp
	objects     []sceneProp
	golds       []sceneProp
	roosters    int
	powers      []powerKind
	hearts      int
	goats       int         // goats handled by powers
	beatenGoats []powerKind // exact power that defeated each goat (for the goat-pile animation)
	committed   bool
	levelsDone  int
}

type fallingGoat struct {
	kind    powerKind
	x, y, z float64
	targetY float64
	vy      float64
	rot     float64
	spin    float64
	delay   int
	landed  bool
	frame   int
}

// Specific display names for all 196 stickers (visually audited from the contact sheets).
var stickerDisplayNames = map[string]string{
	// Named character sprites
	"grandma": "GRANDMA", "scarecrow": "SCARECROW", "l1_milkmaid": "MILKMAID", "l1_dog": "FARM DOG",
	"guitarist": "GUITARIST", "l2_banjo_man": "BANJO MAN", "l2_fiddle_girl": "FIDDLE GIRL",
	"prospector": "PROSPECTOR", "sheriff": "SHERIFF", "l3_cowboy": "COWBOY", "l3_burro": "BURRO",
	"wizard": "WIZARD", "l4_flower_girl": "FLOWER GIRL", "l4_hippie_dog": "HIPPIE DOG",
	"pianist": "PIANIST", "l5_tuba_man": "TUBA MAN", "l5_newsboy": "NEWSBOY",
	"ranger": "PARK RANGER", "l6_fiddler": "FIDDLER", "l6_bear_cub": "BEAR CUB",
	"dancer": "DANCER", "l7_alphorn": "ALPHORN PLAYER", "l7_dirndl_girl": "DIRNDL GIRL",
	// L1 Folk _fg_
	"l1_fg_01": "OLD GUITARIST", "l1_fg_02": "BEEKEEPER", "l1_fg_03": "FARM KID", "l1_fg_04": "PIE BAKER",
	"l1_fg_05": "PARTY ROOSTER", "l1_fg_06": "TRACTOR FARMER", "l1_fg_07": "OLD FARMER", "l1_fg_08": "HAPPY PIG",
	"l1_fg_09": "FLUFFY SHEEP", "l1_fg_10": "DUCK & DUCKLINGS", "l1_fg_11": "BARN CAT", "l1_fg_12": "BANJO FROG",
	"l1_fg_13": "RED ROOSTER", "l1_fg_14": "BLUEBIRD", "l1_fg_15": "HAY BALES", "l1_fg_16": "MILK CANS",
	"l1_fg_17": "APPLE BASKET", "l1_fg_18": "FLOWER BARROW", "l1_fg_19": "PUMPKINS", "l1_fg_20": "BEEHIVE",
	"l1_fg_21": "WATERING CAN", "l1_fg_22": "FRUIT BASKET", "l1_fg_23": "VINTAGE BIKE", "l1_fg_24": "SUNFLOWER BARREL",
	// L2 Synth _fg_
	"l2_fg_01": "DUSK GUITARIST", "l2_fg_02": "LOG BOY", "l2_fg_03": "TAMBOURINE DANCER", "l2_fg_04": "LANTERN READER",
	"l2_fg_05": "MEADOW COUPLE", "l2_fg_06": "SLEEPING FOX", "l2_fg_07": "BARN OWL", "l2_fg_08": "SPOTTED FAWN",
	"l2_fg_09": "FIREFLY JAR", "l2_fg_10": "CAMPFIRE", "l2_fg_11": "IRON LANTERN", "l2_fg_12": "ACOUSTIC GUITAR",
	"l2_fg_13": "ORCHARD BRANCH", "l2_fg_14": "HAMMOCK", "l2_fg_15": "BRASS TELESCOPE", "l2_fg_16": "VINYL RECORDS",
	"l2_fg_17": "STUMP MUG", "l2_fg_18": "PAPER LANTERN", "l2_fg_19": "BIRDHOUSE", "l2_fg_20": "COTTONTAIL RABBIT",
	"l2_fg_21": "LUNA MOTH", "l2_fg_22": "SIGNPOST", "l2_fg_23": "QUILTED BENCH", "l2_fg_24": "CAMP STOVE",
	"l2_fg_25": "STRAW HAT",
	// L3 GoldRush _fg_
	"l3_fg_01": "COWBOY BARD", "l3_fg_02": "BLACKSMITH", "l3_fg_03": "MARSHAL", "l3_fg_04": "OUTLAW",
	"l3_fg_05": "CARD GAMBLER", "l3_fg_06": "RATTLESNAKE", "l3_fg_07": "ROADRUNNER", "l3_fg_08": "HOWLING COYOTE",
	"l3_fg_09": "GILA MONSTER", "l3_fg_10": "GOLD PAN", "l3_fg_11": "GOLD WAGON", "l3_fg_12": "TNT CRATES",
	"l3_fg_13": "WAGON WHEEL", "l3_fg_14": "SADDLEBAGS", "l3_fg_15": "COWBOY BOOTS", "l3_fg_16": "FLOWERING CACTUS",
	"l3_fg_17": "SAGUARO CACTUS", "l3_fg_18": "OAK BARREL", "l3_fg_19": "MINE LANTERN", "l3_fg_20": "PROSPECTOR PACK",
	"l3_fg_21": "PICKAXE", "l3_fg_22": "LONGHORN SKULL", "l3_fg_23": "CAMP COFFEEPOT", "l3_fg_24": "WATER CASK",
	// L4 Original / Psychedelic _fg_
	"l4_fg_01": "BONGO DRUMMER", "l4_fg_02": "SITARGURU", "l4_fg_03": "SKATER KID", "l4_fg_04": "MYSTIC TRAVELER",
	"l4_fg_05": "CIRCUS CLOWN", "l4_fg_06": "CATERPILLAR", "l4_fg_07": "CHAMELEON", "l4_fg_08": "MONARCH BUTTERFLY",
	"l4_fg_09": "COSMIC ORB", "l4_fg_10": "TOADSTOOL", "l4_fg_11": "AMETHYST CLUSTER", "l4_fg_12": "CAMPER VAN",
	"l4_fg_13": "SWIRL TEACUP", "l4_fg_14": "MOD LAMP", "l4_fg_15": "BOOMBOX", "l4_fg_16": "GOLD MEDALLION",
	"l4_fg_17": "RAINBOW GUITAR", "l4_fg_18": "STAR JAR", "l4_fg_19": "KALEIDOSCOPE", "l4_fg_20": "TREE CLOCK",
	"l4_fg_21": "VENUS FLYTRAP", "l4_fg_22": "MOON LANTERN", "l4_fg_23": "PINWHEEL", "l4_fg_24": "PLATFORM BOOT",
	"l4_fg_25": "GALAXY SNAIL",
	// L5 Ragtime _fg_
	"l5_fg_01": "FLAPPER DANCER", "l5_fg_02": "JAZZ TRUMPETER", "l5_fg_03": "SHOESHINE BOY", "l5_fg_04": "DANDY GENTLEMAN",
	"l5_fg_05": "SODA JERK", "l5_fg_06": "BANDLEADER", "l5_fg_07": "ORGAN MONKEYS", "l5_fg_08": "DAPPER BULLDOG",
	"l5_fg_09": "TOP-HAT CAT", "l5_fg_10": "BARBER POLE", "l5_fg_11": "GUMBALL MACHINE", "l5_fg_12": "TUBE RADIO",
	"l5_fg_13": "GRAMOPHONE", "l5_fg_14": "POPCORN CART", "l5_fg_15": "MILK CART", "l5_fg_16": "STREET LAMP",
	"l5_fg_17": "NEWSPAPER", "l5_fg_18": "FIRE HYDRANT", "l5_fg_19": "ROTARY PHONE", "l5_fg_20": "SUITCASES",
	"l5_fg_21": "BRASS TUBA", "l5_fg_22": "COAT & CHAIR", "l5_fg_23": "CHECKER CAB", "l5_fg_24": "CASH REGISTER",
	"l5_fg_25": "PARK BENCH",
	// L6 FiddleHyb / Forest _fg_
	"l6_fg_01": "PORCH PICKER", "l6_fg_02": "MOUNTAIN MAN", "l6_fg_03": "WHITTLER", "l6_fg_04": "TRAIL HIKER",
	"l6_fg_05": "LUMBERJACK", "l6_fg_06": "BANJO RACCOON", "l6_fg_07": "RED SQUIRREL", "l6_fg_08": "WHITE-TAIL DEER",
	"l6_fg_09": "GREAT HORNED OWL", "l6_fg_10": "BLACK BEAR CUB", "l6_fg_11": "RIVER OTTER", "l6_fg_12": "RED CARDINAL",
	"l6_fg_13": "FLORAL PITCHER", "l6_fg_14": "CAMP KETTLE", "l6_fg_15": "LOG STACK", "l6_fg_16": "WOOD CANOE",
	"l6_fg_17": "RAIN BARREL", "l6_fg_18": "TRAIL SIGN", "l6_fg_19": "PINECONE WREATH", "l6_fg_20": "COMPASS",
	"l6_fg_21": "THERMOS MUG", "l6_fg_22": "MUSHROOM BASKET", "l6_fg_23": "CABIN LANTERNS", "l6_fg_24": "WOOD SLICE",
	"l6_fg_25": "TUB SAILOR",
	// L7 Polka / Alpine _fg_
	"l7_fg_01": "ACCORDIONIST", "l7_fg_02": "PRETZEL BAKER", "l7_fg_03": "TUBA OOMPAH", "l7_fg_04": "ALPINE HIKER",
	"l7_fg_05": "CHEESEMAKER", "l7_fg_06": "BEER STEWARD", "l7_fg_07": "FOLK DANCER", "l7_fg_08": "ST. BERNARD",
	"l7_fg_09": "ALPINE COW", "l7_fg_10": "MARMOT", "l7_fg_11": "GOLDEN EAGLE", "l7_fg_12": "SNOW HARE",
	"l7_fg_13": "GIANT PRETZEL", "l7_fg_14": "ALE BARREL", "l7_fg_15": "FLOWER CART", "l7_fg_16": "FESTIVAL BANNER",
	"l7_fg_17": "CUCKOO CLOCK", "l7_fg_18": "SWISS CHEESE", "l7_fg_19": "WOODEN SKIS", "l7_fg_20": "COWBELLS",
	"l7_fg_21": "BEER STEIN", "l7_fg_22": "EDELWEISS", "l7_fg_23": "BRATWURST GRILL", "l7_fg_24": "NUTCRACKER",
	"l7_fg_25": "PICNIC TABLE",
}

func stickerDisplayName(key string) string {
	if name, ok := stickerDisplayNames[key]; ok {
		return name
	}
	return key
}

// commitRoundToRun folds this round's collection into the run totals (once per round).
func (g *game) commitRoundToRun() {
	if g.run.committed {
		return
	}
	g.run.committed = true
	g.run.signs = append(g.run.signs, g.roundSignProps...)
	g.run.nature = append(g.run.nature, g.roundPeopleProps...)
	g.run.objects = append(g.run.objects, g.roundObjectProps...)
	g.run.golds = append(g.run.golds, g.roundGoldenProps...)
	g.run.roosters += g.roundRoosterCount
	for i := 0; i < g.pw.orbsCaught; i++ {
		g.run.powers = append(g.run.powers, g.levelPower())
	}
	if g.life.got {
		g.run.hearts++
	}
	g.run.goats += g.pw.goatsBeaten
}

func (g *game) runSpecials() []specialItem {
	var out []specialItem
	for _, p := range g.run.golds {
		out = append(out, specialItem{kind: specialGold, prop: p})
	}
	for _, k := range g.run.powers {
		out = append(out, specialItem{kind: specialPower, power: k})
	}
	for i := 0; i < g.run.hearts; i++ {
		out = append(out, specialItem{kind: specialHeart})
	}
	for i := 0; i < g.run.roosters; i++ {
		out = append(out, specialItem{kind: specialRooster})
	}
	return out
}

func (g *game) enterFinale(won bool) {
	g.commitRoundToRun()
	g.phase = phaseFinale
	g.finaleWon = won
	g.finaleTicks = 0
	if won {
		g.events = append(g.events, "one_up", "finale_won")
	} else {
		g.events = append(g.events, "tally_done", "finale_lost")
	}
}

func (g *game) finaleTotal() int {
	return len(g.run.signs) + len(g.run.nature) + len(g.run.objects) + len(g.runSpecials())
}

func (g *game) updateFinale(advance bool) {
	g.frames++
	g.finaleTicks++
	if g.finaleTicks < finaleFillTicks && g.finaleTicks%6 == 0 && g.finaleTotal() > 0 {
		g.events = append(g.events, fmt.Sprintf("tally_pop_%d", (g.finaleTicks/6)%10))
	}
	if !advance || g.finaleTicks < 12 {
		return
	}
	if g.finaleTicks < finaleFillTicks {
		g.finaleTicks = finaleFillTicks // first press: finish filling
		return
	}
	if len(g.run.beatenGoats) > 0 {
		g.enterGoatPile()
		return
	}
	g.enterAchievements()
}

func (g *game) enterAchievements() {
	g.evaluateAchievements()
	g.phase = phaseAchievements
}

func (g *game) updateAchievements(advance bool) {
	g.frames++
	if g.achZoomCard > 0 {
		if advance || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.achZoomCard = 0
		}
		return
	}
	if card := heldAchievementCard(); card > 0 {
		if g.achHoldCard == card {
			g.achHoldTicks++
			if g.achHoldTicks >= 18 {
				g.achZoomCard = card
				g.achHoldCard = 0
				g.achHoldTicks = 0
				return
			}
		} else {
			g.achHoldCard = card
			g.achHoldTicks = 1
		}
		return
	}
	g.achHoldCard = 0
	g.achHoldTicks = 0
	if g.trophyPausedInAch {
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) || advance {
			g.trophyPausedInAch = false
			g.phase = phaseTrophy
		}
		return
	}
	if advance {
		g.enterTrophyRoom()
	}
}

// ---------- trophy room ----------

// spriteLevel infers which logical level (1..7) a sprite key belongs to.
func spriteLevel(key string, fallback int) int {
	switch {
	case len(key) >= 3 && key[:3] == "l1_":
		return 1
	case len(key) >= 3 && key[:3] == "l2_":
		return 2
	case len(key) >= 3 && key[:3] == "l3_":
		return 3
	case len(key) >= 3 && key[:3] == "l4_":
		return 7
	case len(key) >= 3 && key[:3] == "l5_":
		return 4
	case len(key) >= 3 && key[:3] == "l6_":
		return 5
	case len(key) >= 3 && key[:3] == "l7_":
		return 6
	}
	if fallback < 1 {
		return 1
	}
	return ((fallback - 1) % 7) + 1
}

func (g *game) buildTrophies() []trophy {
	var out []trophy
	byKey := map[string]int{}
	add := func(key string, t trophy) {
		if i, ok := byKey[key]; ok {
			out[i].count++
			return
		}
		t.count = 1
		if t.level < 1 {
			t.level = ((g.level - 1) % 7) + 1
		}
		byKey[key] = len(out)
		out = append(out, t)
	}
	for _, p := range g.run.signs {
		p := p
		add("sign:"+p.text, trophy{caption: "SIGN: \u201c" + p.text + "\u201d", level: 1 + len(p.text)%7, draw: func(g *game) *ebiten.Image { return g.signBoardImage(p) }})
	}
	for _, p := range g.run.nature {
		p := p
		add(p.spriteName, trophy{caption: stickerDisplayName(p.spriteName), voiceKey: p.spriteName, level: spriteLevel(p.spriteName, g.level), draw: func(g *game) *ebiten.Image { return g.propImage(p.spriteName) }})
	}
	for _, p := range g.run.objects {
		p := p
		add(p.spriteName, trophy{caption: stickerDisplayName(p.spriteName), voiceKey: p.spriteName, level: spriteLevel(p.spriteName, g.level), draw: func(g *game) *ebiten.Image { return g.propImage(p.spriteName) }})
	}
	for _, p := range g.run.golds {
		p := p
		add("gold:"+p.spriteName, trophy{caption: "GOLD " + stickerDisplayName(p.spriteName), voiceKey: p.spriteName, level: spriteLevel(p.spriteName, g.level), gold: true, draw: func(g *game) *ebiten.Image { return g.propImage(p.spriteName) }})
	}
	for _, k := range g.run.powers {
		k := k
		add(fmt.Sprintf("power:%d", k), trophy{caption: powerDefs[k].name, voiceKey: fmt.Sprintf("power_%d", k), level: int(k) + 1, draw: func(g *game) *ebiten.Image { return powerOrbImage(g, k) }})
	}
	for i := 0; i < g.run.hearts; i++ {
		add("heart", trophy{caption: "EXTRA LIFE", level: g.level, draw: func(g *game) *ebiten.Image { return heartImage() }})
	}
	for i := 0; i < g.run.roosters; i++ {
		add("rooster", trophy{caption: "ROOSTERS", level: g.level, draw: func(g *game) *ebiten.Image {
			if g.assets != nil && g.assets.coin != nil {
				return g.assets.coinFrame(g.frames)
			}
			return nil
		}})
	}
	return out
}

func (g *game) announceCurrentTrophy() {
	if g.trophiesDone() {
		return
	}
	tr := g.trophies[g.trophyOrder[g.trophyIdx]]
	g.sound.setMusicForLevel(tr.level)
	g.sound.playTrophyVO(tr.level, tr.voiceKey)
}

func (g *game) enterTrophyRoom() {
	g.phase = phaseTrophy
	g.trophies = g.buildTrophies()
	g.trophyOrder = rand.Perm(len(g.trophies))
	g.trophyIdx = 0
	g.trophyTicks = 0
	g.l7ReplayIdx = 0
	g.l7ReplayTick = 0
	g.trophyJitter = [2]float64{(rand.Float64() - 0.5) * 360, (rand.Float64() - 0.5) * 50}
	if len(g.trophies) > 0 {
		g.events = append(g.events, "life_appear")
		g.announceCurrentTrophy()
	}
}

func (g *game) trophiesDone() bool { return g.trophyIdx >= len(g.trophies) }

func (g *game) updateTrophyRoom(advance bool) {
	if hit, kind := trophyButtonHit(); hit {
		if kind == "ach" {
			g.trophyPausedInAch = true
			g.phase = phaseAchievements
		} else {
			g.sound.stopAllVO()
			g.sound.stopMusic()
			g.enterDonkeyOutro()
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		g.trophyPausedInAch = true
		g.phase = phaseAchievements
		return
	}
	g.frames++
	// Quietly replay recorded Level 7 audio events underneath the trophy room.
	if len(g.l7Events) > 0 {
		g.l7ReplayTick++
		for g.l7ReplayIdx < len(g.l7Events) && g.l7Events[g.l7ReplayIdx].tick <= g.l7ReplayTick {
			g.events = append(g.events, "replay_"+g.l7Events[g.l7ReplayIdx].ev)
			g.l7ReplayIdx++
		}
		if g.l7ReplayIdx >= len(g.l7Events) {
			g.l7ReplayIdx = 0
			g.l7ReplayTick = 0
		}
	}
	if g.trophiesDone() {
		if advance {
			g.enterDonkeyOutro()
		}
		return
	}
	g.trophyTicks++
	if advance && g.trophyTicks >= 20 && g.trophyTicks < trophyShowTicks-20 {
		// Skip ahead: jump into a short fade-out.
		g.trophyTicks = trophyShowTicks - 20
	}
	if g.trophyTicks >= trophyShowTicks {
		g.trophyIdx++
		g.trophyTicks = 0
		g.trophyJitter = [2]float64{(rand.Float64() - 0.5) * 360, (rand.Float64() - 0.5) * 50}
		if !g.trophiesDone() {
			g.events = append(g.events, "life_appear")
			g.announceCurrentTrophy()
		} else {
			g.events = append(g.events, "tally_done")
		}
	}
}

// ---------- images ----------

func (g *game) propImage(name string) *ebiten.Image {
	if g.assets == nil {
		return nil
	}
	lv := g.assets.levelIdx % len(levelPalettes)
	if layers := g.assets.levelLayers(lv); layers != nil && layers.props != nil {
		if img := layers.props[name]; img != nil {
			return img
		}
	}
	// Run trophies can come from any level: search every level's layer set.
	for i := 0; i < len(levelPalettes); i++ {
		if layers := g.assets.levelLayers(i); layers != nil && layers.props != nil {
			if img := layers.props[name]; img != nil {
				return img
			}
		}
	}
	if g.assets.props != nil {
		return g.assets.props[name]
	}
	return nil
}

var powerOrbImgs = map[powerKind]*ebiten.Image{}

func powerOrbImage(g *game, k powerKind) *ebiten.Image {
	if img := powerOrbImgs[k]; img != nil {
		return img
	}
	img := ebiten.NewImage(128, 128)
	def := powerDefs[k]
	vector.DrawFilledCircle(img, 64, 64, 60, inkColor, true)
	vector.DrawFilledCircle(img, 64, 64, 56, def.core, true)
	vector.DrawFilledCircle(img, 58, 58, 44, color.RGBA{255, 255, 255, 40}, true)
	g.drawPowerSymbol(img, k, 64, 64, 56)
	vector.DrawFilledCircle(img, 40, 38, 9, color.RGBA{255, 255, 255, 220}, true)
	powerOrbImgs[k] = img
	return img
}

var heartImg *ebiten.Image

func heartImage() *ebiten.Image {
	if heartImg != nil {
		return heartImg
	}
	heartImg = ebiten.NewImage(128, 128)
	drawHeart(heartImg, 64, 66, 52, inkColor)
	drawHeart(heartImg, 64, 66, 48, color.RGBA{232, 40, 72, 255})
	drawHeart(heartImg, 60, 60, 34, color.RGBA{255, 92, 118, 255})
	vector.DrawFilledCircle(heartImg, 44, 46, 8, color.RGBA{255, 255, 255, 220}, true)
	return heartImg
}

// ---------- layout helpers ----------

// packGrid picks the column count that maximises cell size for n items in a w x h box.
func packGrid(n int, w, h float64) (cols, rows int, cell float64) {
	if n <= 0 {
		return 1, 1, math.Min(w, h)
	}
	best := 0.0
	for c := 1; c <= n; c++ {
		r := (n + c - 1) / c
		s := math.Min(w/float64(c), h/float64(r))
		if s > best {
			best, cols, rows = s, c, r
		}
	}
	return cols, rows, best
}

func drawImageFit(screen, img *ebiten.Image, cx, cy, box float64, alpha float32, gold bool) {
	if img == nil {
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(box*0.3), creamColor, true)
		return
	}
	b := img.Bounds()
	sc := box / math.Max(float64(b.Dx()), float64(b.Dy()))
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(cx, cy)
	if gold {
		op.ColorScale.Scale(1.15, 1.0, 0.55, 1)
	}
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(img, op)
}

func fillEllipse(screen *ebiten.Image, cx, cy, rx, ry float32, clr color.RGBA) {
	var p vector.Path
	for i := 0; i <= 40; i++ {
		a := float64(i) / 40 * 2 * math.Pi
		x := cx + rx*float32(math.Cos(a))
		y := cy + ry*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	fillPath(screen, &p, clr)
}

// ---------- finale drawing ----------

func (g *game) drawFinale(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 26, 24, 255})
	var titleFace, subFace, lblFace *text.GoTextFace
	if g.fonts != nil {
		titleFace, subFace, lblFace = g.fonts.title, g.fonts.subtitle, g.fonts.label
	}
	t := float64(g.frames) * stepSec

	// Hero banner.
	bannerClr := color.RGBA{58, 92, 58, 255}
	title := fmt.Sprintf("YOU WON!  ALL %d LEVELS", 7)
	if !g.finaleWon {
		bannerClr = terracottaColor
		title = "THE GOAT GOT YOU!"
	}
	vector.DrawFilledRect(screen, 0, 0, worldW, 118, inkColor, false)
	vector.DrawFilledRect(screen, 0, 0, worldW, 112, bannerClr, false)
	var hero *ebiten.Image
	if g.assets != nil {
		if g.finaleWon {
			hero = g.assets.jumpFrame(g.frames)
		} else {
			hero = g.assets.haterFrame(g.frames)
		}
	}
	bob := 6 * math.Sin(t*5)
	vector.DrawFilledCircle(screen, 96, 58, 54, color.RGBA{255, 240, 175, 70}, true)
	drawImageFit(screen, hero, 96, 58+bob, 112, 1, false)
	drawImageFit(screen, hero, worldW-96, 58-bob, 112, 1, false)
	drawCenteredText(screen, titleFace, title, worldW/2, 44, creamColor)
	drawCenteredText(screen, subFace, fmt.Sprintf("FINAL SCORE %d   \u00b7   HIGH %d   \u00b7   %d ITEMS", g.score, g.highScore, g.finaleTotal()), worldW/2, 90, roosterYellow)

	// Four quadrants.
	fill := math.Min(1, float64(g.finaleTicks)/finaleFillTicks)
	type quad struct {
		label string
		n     int
		x, y  float64
		draw  func(i int, cx, cy, cell float64)
	}
	const qy0, qMid, qy1 = 128.0, 418.0, 708.0
	const qx0, qxMid, qx1 = 12.0, 640.0, 1268.0
	specials := g.runSpecials()
	quads := []quad{
		{"SIGNS", len(g.run.signs), qx0, qy0, func(i int, cx, cy, cell float64) {
			img := g.signBoardImage(g.run.signs[i])
			b := img.Bounds()
			sc := math.Min(cell*0.94/float64(b.Dx()), cell*0.94/float64(b.Dy())*2.2)
			sc = math.Min(sc, 1.4)
			g.drawTallySign(screen, g.run.signs[i], cx, cy, sc)
		}},
		{"NATURE", len(g.run.nature), qxMid + 4, qy0, func(i int, cx, cy, cell float64) {
			drawImageFit(screen, g.propImage(g.run.nature[i].spriteName), cx, cy, cell*0.9, 1, false)
		}},
		{"OBJECTS", len(g.run.objects), qx0, qMid + 4, func(i int, cx, cy, cell float64) {
			drawImageFit(screen, g.propImage(g.run.objects[i].spriteName), cx, cy, cell*0.9, 1, false)
		}},
		{"SPECIALS", len(specials), qxMid + 4, qMid + 4, func(i int, cx, cy, cell float64) {
			s := specials[i]
			switch s.kind {
			case specialGold:
				vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(cell*0.45), color.RGBA{255, 224, 48, 90}, true)
				drawImageFit(screen, g.propImage(s.prop.spriteName), cx, cy, cell*0.85, 1, true)
			case specialPower:
				drawImageFit(screen, powerOrbImage(g, s.power), cx, cy, cell*0.85, 1, false)
			case specialHeart:
				drawImageFit(screen, heartImage(), cx, cy, cell*0.85, 1, false)
			default:
				var img *ebiten.Image
				if g.assets != nil && g.assets.coin != nil {
					img = g.assets.coinFrame(g.frames + i*3)
				}
				drawImageFit(screen, img, cx, cy, cell*0.85, 1, false)
			}
		}},
	}
	qw, qh := qxMid-qx0-4, qMid-qy0-4
	_ = qx1
	_ = qy1
	for _, q := range quads {
		vector.DrawFilledRect(screen, float32(q.x), float32(q.y), float32(qw), float32(qh), color.RGBA{34, 44, 40, 255}, false)
		vector.StrokeRect(screen, float32(q.x), float32(q.y), float32(qw), float32(qh), 2, roosterYellow, false)
		drawCenteredText(screen, lblFace, fmt.Sprintf("%s  \u00b7  %d", q.label, q.n), q.x+qw/2, q.y+14, roosterYellow)
		if q.n == 0 {
			drawCenteredText(screen, subFace, "NONE", q.x+qw/2, q.y+qh/2, color.RGBA{150, 150, 140, 255})
			continue
		}
		ix, iy, iw, ih := q.x+8, q.y+30, qw-16, qh-38
		cols, _, cell := packGrid(q.n, iw, ih)
		shown := int(math.Ceil(float64(q.n) * fill))
		usedW := float64(cols) * cell
		for i := 0; i < shown; i++ {
			c, r := i%cols, i/cols
			cx := ix + (iw-usedW)/2 + cell*(float64(c)+0.5)
			cy := iy + cell*(float64(r)+0.5)
			q.draw(i, cx, cy, cell)
		}
	}

	if g.finaleTicks >= finaleFillTicks && (g.frames/30)%2 == 0 {
		drawPillBadge(screen, lblFace, "PRESS SPACE FOR THE TROPHY ROOM", worldW/2, 418, roosterYellow, inkColor)
	}
}

// drawImage3D draws img spinning about its vertical axis with simple perspective: the edge nearer
// the camera is taller, and the back face is mirrored and darkened.
func drawImage3D(screen, img *ebiten.Image, cx, cy, targetH, angle float64, alpha float32, gold bool) {
	if img == nil {
		return
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	s := targetH / h
	if w*s > trophyMaxW {
		s = trophyMaxW / w
	}
	hw, hh := w*s/2, h*s/2
	ca, sa := math.Cos(angle), math.Sin(angle)
	edge := func(side float64) (x, top, bot float64) {
		z := side * sa * hw
		p := trophyPerspF / (trophyPerspF + z)
		return cx + side*ca*hw*p, cy - hh*p, cy + hh*p
	}
	lx, lt, lb := edge(-1)
	rx, rt, rb := edge(1)
	shade := float32(1)
	if ca < 0 {
		shade = 0.45
	}
	r, gr, bl := shade, shade, shade
	if gold {
		r, gr, bl = shade*1.15, shade, shade*0.55
	}
	mk := func(x, y float64, sx, sy float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: float32(x), DstY: float32(y), SrcX: sx, SrcY: sy, ColorR: r * alpha, ColorG: gr * alpha, ColorB: bl * alpha, ColorA: alpha}
	}
	x0, y0 := float32(b.Min.X), float32(b.Min.Y)
	x1, y1 := float32(b.Max.X), float32(b.Max.Y)
	vs := []ebiten.Vertex{mk(lx, lt, x0, y0), mk(rx, rt, x1, y0), mk(rx, rb, x1, y1), mk(lx, lb, x0, y1)}
	is := []uint16{0, 1, 2, 0, 2, 3}
	screen.DrawTriangles(vs, is, img, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
}

var grayShader = func() *ebiten.Shader {
	s, err := ebiten.NewShader([]byte(`//kage:unit pixels
package main
var Alpha float
func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	c := imageSrc0At(srcPos)
	l := dot(c.rgb, vec3(0.299, 0.587, 0.114))
	return vec4(l, l, l, c.a) * Alpha
}
`))
	if err != nil {
		return nil
	}
	return s
}()

func drawTrophyBackLayer(screen, img *ebiten.Image, offset float64, alpha float32) {
	if img == nil {
		return
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	drawW := w * 2.0
	shift := math.Mod(math.Mod(offset, drawW)+drawW, drawW)
	for x := -shift; x < worldW+drawW; x += drawW {
		if grayShader != nil {
			op := &ebiten.DrawRectShaderOptions{}
			op.Images[0] = img
			op.Uniforms = map[string]any{"Alpha": alpha}
			op.GeoM.Scale(2.0, 2.0)
			op.GeoM.Translate(x, -h*0.35)
			screen.DrawRectShader(b.Dx(), b.Dy(), grayShader, op)
		} else {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Scale(2.0, 2.0)
			op.GeoM.Translate(x, -h*0.35)
			op.ColorScale.Scale(0.45, 0.45, 0.45, alpha)
			screen.DrawImage(img, op)
		}
	}
}

func (g *game) enterDonkeyOutro() {
	g.phase = phaseDonkeyOutro
	g.outroTicks = 0
}

func (g *game) updateDonkeyOutro(advance bool) {
	g.frames++
	g.outroTicks++
	if (advance && g.outroTicks >= 12) || g.outroTicks >= 132 {
		g.phase = phaseTitle
	}
}

func (g *game) drawDonkeyOutro(screen *ebiten.Image) {
	screen.Fill(color.RGBA{14, 16, 18, 255})
	t := float64(g.frames) * stepSec
	pulse := 5.4 + 0.85*math.Sin(t*8.0)
	vector.DrawFilledCircle(screen, worldW/2, worldH/2, float32(190+35*math.Sin(t*8.0)), color.RGBA{255, 224, 90, 48}, true)
	if g.assets != nil && g.assets.pinkieOops != nil {
		b := g.assets.pinkieOops.Bounds()
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
		op.GeoM.Scale(pulse, pulse)
		op.GeoM.Rotate(0.08 * math.Sin(t*6.0))
		op.GeoM.Translate(worldW/2, worldH/2)
		screen.DrawImage(g.assets.pinkieOops, op)
	}
}

func (g *game) drawTrophyRoom(screen *ebiten.Image) {
	screen.Fill(color.RGBA{8, 10, 12, 255})
	var titleFace, subFace, lblFace *text.GoTextFace
	if g.fonts != nil {
		titleFace, subFace, lblFace = g.fonts.title, g.fonts.subtitle, g.fonts.label
	}
	t := float64(g.frames) * stepSec

	if g.trophiesDone() {
		drawCenteredText(screen, titleFace, "TROPHY ROOM", worldW/2, 60, roosterYellow)
		n := len(g.trophies)
		if n == 0 {
			drawCenteredText(screen, subFace, "No trophies this time... the goats send their regards.", worldW/2, 340, creamColor)
		} else {
			cols, _, cell := packGrid(n, 1180, 520)
			usedW := float64(cols) * cell
			for i, tr := range g.trophies {
				c, r := i%cols, i/cols
				cx := 50 + (1180-usedW)/2 + cell*(float64(c)+0.5)
				cy := 120 + cell*(float64(r)+0.5)
				drawImage3D(screen, tr.draw(g), cx, cy, cell*0.8, math.Sin(t*0.9+float64(i))*0.6, 1, tr.gold)
			}
		}
		drawPillBadge(screen, lblFace, fmt.Sprintf("%d TROPHIES  \u00b7  SCORE %d  \u00b7  PRESS SPACE TO PLAY AGAIN", n, g.score), worldW/2, 680, roosterYellow, inkColor)
		return
	}

	tr := g.trophies[g.trophyOrder[g.trophyIdx]]
	cx := worldW/2 + g.trophyJitter[0]
	cy := 330 + g.trophyJitter[1]
	floorY := float32(cy + trophyTargetH/2 + 40)

	// Fade envelope.
	var alpha float32 = 1
	switch {
	case g.trophyTicks < trophyFadeTicks:
		alpha = float32(g.trophyTicks) / trophyFadeTicks
	case g.trophyTicks > trophyShowTicks-trophyFadeTicks:
		alpha = float32(trophyShowTicks-g.trophyTicks) / trophyFadeTicks
	}
	if alpha < 0 {
		alpha = 0
	}

	// Main landscape (bg_*.png) + clouds matching this trophy's level, 2x expanded in B&W and faded behind the spotlight.
	if g.assets != nil && tr.level >= 1 {
		lvIdx := (tr.level - 1) % 7
		var bgImg *ebiten.Image
		if lvIdx < len(g.assets.themes) && g.assets.themes[lvIdx].sky != nil {
			bgImg = g.assets.themes[lvIdx].sky
		}
		layers := g.assets.levelLayers(lvIdx)
		if bgImg == nil && layers != nil && layers.far != nil {
			bgImg = layers.far
		}
		if bgImg == nil {
			bgImg = g.assets.clouds
		}
		if bgImg != nil {
			drawTrophyBackLayer(screen, bgImg, t*10, 0.22*alpha)
		}
		if layers != nil && layers.clouds != nil {
			drawTiledAlpha(screen, layers.clouds, t*18, 0, 0, 0, 0.18*alpha)
		}
	}

	// Spotlight: layered cone from above + pool of light on the floor.
	for i, wd := range []float32{300, 220, 140} {
		var p vector.Path
		p.MoveTo(float32(cx)-22, -10)
		p.LineTo(float32(cx)+22, -10)
		p.LineTo(float32(cx)+wd, floorY)
		p.LineTo(float32(cx)-wd, floorY)
		p.Close()
		fillPath(screen, &p, color.RGBA{255, 244, 210, uint8(float32(14+i*8) * alpha)})
	}
	fillEllipse(screen, float32(cx), floorY, 260, 34, color.RGBA{255, 240, 200, uint8(60 * alpha)})
	fillEllipse(screen, float32(cx), floorY, 170, 20, color.RGBA{255, 250, 225, uint8(80 * alpha)})
	// Pedestal shadow under the trophy.
	fillEllipse(screen, float32(cx), floorY-4, 120, 12, color.RGBA{0, 0, 0, uint8(120 * alpha)})

	angle := t*0.9 + float64(g.trophyIdx)*1.3
	bob := 10 * math.Sin(t*1.7)
	if tr.gold {
		fillEllipse(screen, float32(cx), float32(cy+bob), 190, 190, color.RGBA{255, 224, 48, uint8(40 * alpha)})
	}
	drawImage3D(screen, tr.draw(g), cx, cy+bob, trophyTargetH, angle, alpha, tr.gold)

	cap := tr.caption
	if tr.count > 1 {
		cap = fmt.Sprintf("%s  \u00d7%d", cap, tr.count)
	}
	drawCenteredText(screen, subFace, cap, cx, float64(floorY)+48, color.RGBA{255, 236, 160, uint8(255 * alpha)})
	drawCenteredText(screen, lblFace, fmt.Sprintf("TROPHY %d / %d   ·   TAP/SPACE: NEXT", g.trophyIdx+1, len(g.trophies)), worldW/2, 30, color.RGBA{200, 196, 180, 220})
	// Big clickable/tappable ACHIEVEMENTS and EXIT buttons.
	drawTrophyButton(screen, lblFace, 36, worldH-74, 240, 52, "ACHIEVEMENTS", color.RGBA{46, 86, 148, 235})
	drawTrophyButton(screen, lblFace, worldW-216, worldH-74, 180, 52, "EXIT", color.RGBA{156, 48, 52, 235})
}

func drawTrophyButton(screen *ebiten.Image, face *text.GoTextFace, x, y, w, h float32, label string, bg color.RGBA) {
	vector.DrawFilledRect(screen, x-2, y-2, w+4, h+4, color.RGBA{255, 232, 140, 220}, false)
	vector.DrawFilledRect(screen, x, y, w, h, bg, false)
	drawCenteredText(screen, face, label, float64(x+w/2), float64(y+h/2), color.White)
}

func trophyButtonHit() (bool, string) {
	check := func(x, y int) (bool, string) {
		fx, fy := float32(x), float32(y)
		if fy >= worldH-76 && fy <= worldH-20 {
			if fx >= 34 && fx <= 278 {
				return true, "ach"
			}
			if fx >= worldW-218 && fx <= worldW-34 {
				return true, "exit"
			}
		}
		return false, ""
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if ok, kind := check(ebiten.TouchPosition(id)); ok {
			return true, kind
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if ok, kind := check(ebiten.CursorPosition()); ok {
			return true, kind
		}
	}
	return false, ""
}
