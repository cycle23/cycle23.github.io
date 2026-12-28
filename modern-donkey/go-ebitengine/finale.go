package main

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sinshu/go-meltysynth/meltysynth"
	"modern-donkey/chamber"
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
	specialL8Orb
	specialL8Symphony
)

type specialItem struct {
	kind  specialKind
	prop  sceneProp
	power powerKind
	slot  l8VoiceSlot
}

type trophy struct {
	caption  string
	voiceKey string // optional assets/audio/trophyvo/<voiceKey>.ogg
	count    int
	category int // 0=sign, 1=nature, 2=object, 3=gold, 4=special
	level    int // 1..7 level where this item appeared (drives VO, music, and back-layer fade)
	gold     bool
	draw     func(g *game) *ebiten.Image // resolved lazily (assets may be nil in tests)
}

type runStats struct {
	signs         []sceneProp
	nature        []sceneProp
	objects       []sceneProp
	golds         []sceneProp
	roosters      int
	powers        []powerKind
	hearts        int
	goats         int         // goats handled by powers
	beatenGoats   []powerKind // exact power that defeated each goat (for the goat-pile animation)
	l8Lanterns    int
	l8Orbs        int
	l8Songbirds   int
	l8LeapedGoats int
	l8GoatHits    int
	l8FinaleTier  int
	l8LeadUsed    [l8NumSlots]bool
	l8SymphonyWon bool
	committed     bool
	levelsDone    int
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
	for i := 0; i < g.run.l8Orbs; i++ {
		out = append(out, specialItem{kind: specialL8Orb})
	}
	if g.run.l8SymphonyWon {
		out = append(out, specialItem{kind: specialL8Symphony})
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
	g.pollCompositionExport()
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
			if len(g.l8Composition.Events) > 0 {
				g.trophyMusicGain = l8TrophyBaseGain
				g.startL8Audio(l8TrophyBaseGain)
			}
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

func signVoiceKey(text string) string {
	var b strings.Builder
	b.WriteString("sign_")
	prevUnderscore := true
	for _, r := range strings.ToLower(text) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	out := strings.TrimSuffix(b.String(), "_")
	return out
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
		lv := p.level
		if lv < 1 || lv > 8 {
			lv = 1 + len(p.text)%7
		}
		if p.fromL8 {
			lv = 8
		}
		add("sign:"+p.text, trophy{caption: "SIGN: \u201c" + p.text + "\u201d", voiceKey: signVoiceKey(p.text), category: 0, level: lv, draw: func(g *game) *ebiten.Image { return g.signBoardImage(p) }})
	}
	for _, p := range g.run.nature {
		p := p
		lv := spriteLevel(p.spriteName, g.level)
		if p.fromL8 {
			lv = 8
		}
		add(p.spriteName, trophy{caption: stickerDisplayName(p.spriteName), voiceKey: p.spriteName, category: 1, level: lv, draw: func(g *game) *ebiten.Image { return g.propImage(p.spriteName) }})
	}
	for _, p := range g.run.objects {
		p := p
		lv := spriteLevel(p.spriteName, g.level)
		if p.fromL8 {
			lv = 8
		}
		add(p.spriteName, trophy{caption: stickerDisplayName(p.spriteName), voiceKey: p.spriteName, category: 2, level: lv, draw: func(g *game) *ebiten.Image { return g.propImage(p.spriteName) }})
	}
	for _, p := range g.run.golds {
		p := p
		add("gold:"+p.spriteName, trophy{caption: "GOLD " + stickerDisplayName(p.spriteName), voiceKey: p.spriteName, category: 3, level: spriteLevel(p.spriteName, g.level), gold: true, draw: func(g *game) *ebiten.Image { return g.propImage(p.spriteName) }})
	}
	for _, k := range g.run.powers {
		k := k
		add(fmt.Sprintf("power:%d", k), trophy{caption: powerDefs[k].name, voiceKey: fmt.Sprintf("power_%d", k), category: 4, level: int(k) + 1, draw: func(g *game) *ebiten.Image { return powerOrbImage(g, k) }})
	}
	for i := 0; i < g.run.hearts; i++ {
		add("heart", trophy{caption: "EXTRA LIFE", voiceKey: "heart", category: 4, level: g.level, draw: func(g *game) *ebiten.Image { return heartImage() }})
	}
	for i := 0; i < g.run.roosters; i++ {
		add("rooster", trophy{caption: "ROOSTERS", voiceKey: "rooster", category: 4, level: g.level, draw: func(g *game) *ebiten.Image {
			if g.assets != nil && g.assets.coin != nil {
				return g.assets.coinFrame(g.frames)
			}
			return nil
		}})
	}
	for i := 0; i < g.run.l8Orbs; i++ {
		add("l8_orb", trophy{caption: "HARMONIC ORB", voiceKey: "l8_orb", category: 4, level: 8, draw: func(g *game) *ebiten.Image {
			if g.assets != nil {
				return g.assets.l8Orb
			}
			return nil
		}})
	}
	if g.run.l8SymphonyWon {
		add("l8_symphony", trophy{caption: "SYMPHONY MAESTRO", voiceKey: "l8_symphony", category: 4, level: 8, gold: true, draw: func(g *game) *ebiten.Image {
			if g.assets != nil {
				return g.assets.l8Bird
			}
			return nil
		}})
	}
	return out
}

// buildMixedTrophyOrder returns a random permutation of 0..len(trophies)-1 with
// two anti-clump passes so categories stay thoroughly mixed across the parade.
func buildMixedTrophyOrder(trophies []trophy) []int {
	n := len(trophies)
	if n == 0 {
		return nil
	}
	order := rand.Perm(n)
	if n <= 2 {
		return order
	}
	for pass := 0; pass < 2; pass++ {
		for i := 1; i < n; i++ {
			prevCat := trophies[order[i-1]].category
			if trophies[order[i]].category != prevCat {
				continue
			}
			best := -1
			start := rand.Intn(n)
			for off := 0; off < n; off++ {
				j := (start + off) % n
				if j <= i {
					continue
				}
				candCat := trophies[order[j]].category
				if candCat == prevCat {
					continue
				}
				if i+1 < n && candCat != trophies[order[i+1]].category {
					best = j
					break
				}
				if best < 0 {
					best = j
				}
			}
			if best >= 0 {
				order[i], order[best] = order[best], order[i]
			}
		}
		if trophies[order[n-1]].category == trophies[order[0]].category {
			for j := 1; j < n-1; j++ {
				c := trophies[order[j]].category
				if c != trophies[order[0]].category && c != trophies[order[n-2]].category {
					order[n-1], order[j] = order[j], order[n-1]
					break
				}
			}
		}
	}
	return order
}

func (g *game) paradeOrder() []int {
	if len(g.trophyParadeOrder) == len(g.trophies) {
		return g.trophyParadeOrder
	}
	order := make([]int, len(g.trophies))
	for i := range order {
		order[i] = i
	}
	return order
}

func levelDanceBPM(lv int) float64 {
	switch lv {
	case 1:
		return 116
	case 2:
		return 126
	case 3:
		return 132
	case 4:
		return 128
	case 5:
		return 140
	case 6:
		return 136
	case 7:
		return 124
	case 8:
		return 136
	default:
		return 132
	}
}

func (g *game) resetTrophySpeed() {
	g.trophyToggleSpeed = 1.0
	g.trophyHoldTicks = 0
	g.trophyAudioSpeed = 1.0
	g.trophyVoiceSpeed = 1.0
	if g.sound != nil {
		g.sound.setTrophyAudioSpeed(1.0, 1.0)
	}
	if g.l8Ensemble != nil {
		g.l8Ensemble.ResetAllDetune()
	}
}

func (g *game) cycleTrophySpeed() {
	switch {
	case g.trophyToggleSpeed < 1.5:
		g.trophyToggleSpeed = 2.0
	case g.trophyToggleSpeed < 3.0:
		g.trophyToggleSpeed = 4.0
	case g.trophyToggleSpeed < 6.0:
		g.trophyToggleSpeed = 8.0
	case g.trophyToggleSpeed < 12.0:
		g.trophyToggleSpeed = 16.0
	case g.trophyToggleSpeed < 24.0:
		g.trophyToggleSpeed = 32.0
	case g.trophyToggleSpeed < 48.0:
		g.trophyToggleSpeed = 64.0
	case g.trophyToggleSpeed < 96.0:
		g.trophyToggleSpeed = 128.0
	default:
		g.trophyToggleSpeed = 1.0
	}
}

func trophyHoldSpeed(ticks int, shiftHeld bool) float64 {
	switch {
	case shiftHeld || ticks >= 215:
		return 128.0
	case ticks >= 180:
		return 64.0
	case ticks >= 145:
		return 32.0
	case ticks >= 110:
		return 16.0
	case ticks >= 75:
		return 8.0
	case ticks >= 42:
		return 4.0
	case ticks >= 16:
		return 2.0
	default:
		return 1.0
	}
}

func (g *game) skipTrophyParade() {
	if len(g.trophies) <= 1 {
		return
	}
	spanW := float64(len(g.trophies))*165.0 + worldW
	g.trophyParadeOrder = buildMixedTrophyOrder(g.trophies)
	g.trophyParadeOffset = posMod(g.trophyParadeOffset+worldW*0.65+rand.Float64()*spanW, spanW)
}

func (g *game) pauseTrophyAudio() {
	g.resetTrophySpeed()
	g.stopL8Audio()
	if g.sound != nil {
		g.sound.stopAllVO()
		g.sound.stopMusic()
	}
}

func (g *game) announceCurrentTrophy() {
	if g.trophiesDone() || g.sound == nil {
		return
	}
	tr := g.trophies[g.trophyOrder[g.trophyIdx]]
	if len(g.l8Composition.Events) == 0 && tr.level != 8 {
		g.sound.setMusicForLevel(tr.level)
	}
	if !g.trophyVOMuted {
		g.sound.playTrophyVO(tr.level, tr.voiceKey)
	}
}

func (g *game) toggleTrophyVO() {
	g.trophyVOMuted = !g.trophyVOMuted
	if g.trophyVOMuted {
		if g.sound != nil {
			g.sound.stopAllVO()
		}
	} else if !g.trophiesDone() {
		g.announceCurrentTrophy()
	}
}

func (g *game) enterTrophyRoom() {
	g.phase = phaseTrophy
	g.trophies = g.buildTrophies()
	g.trophyOrder = buildMixedTrophyOrder(g.trophies)
	g.trophyParadeOrder = buildMixedTrophyOrder(g.trophies)
	g.trophyParadeOffset = 0
	g.trophyIdx = 0
	g.trophyTicks = 0
	g.trophyVisualTicks = 0
	g.l7ReplayIdx = 0
	g.l7ReplayTick = 0
	g.l7ReplayAccum = 0
	g.l8ReplayIdx = 0
	g.l8ReplayTick = 0
	g.l8ReplayAccum = 0
	g.resetTrophySpeed()
	if len(g.l8Composition.Events) > 0 {
		minTick := g.l8Composition.Events[0].Tick
		for _, ev := range g.l8Composition.Events[1:] {
			if ev.Tick < minTick {
				minTick = ev.Tick
			}
		}
		if minTick > 12 {
			g.l8ReplayTick = minTick - 12
		}
	}
	g.trophyDancePulse = 0
	g.trophyBassPos = 0
	g.trophyBassVel = 0
	g.trophyMelodyPitch = 0.45
	g.trophyMelodyTarget = 0.45
	g.trophyMelodyEnv = 0
	g.trophyChoirEnv = 0
	g.trophyDancePhase = 0
	g.trophyBeatPos = 0
	g.trophyBeatsPerSec = 2.2
	g.trophyBeatRate = 2.2
	g.trophyLastBeatTick = -1
	g.trophyVOMuted = false
	g.trophyMusicGain = l8TrophyBaseGain
	if len(g.l8Composition.Events) > 0 {
		g.startL8Audio(l8TrophyBaseGain)
	}
	g.trophyJitter = [2]float64{(rand.Float64() - 0.5) * 360, (rand.Float64() - 0.5) * 50}
	if len(g.trophies) > 0 {
		if len(g.l8Composition.Events) == 0 {
			g.events = append(g.events, "life_appear")
		}
		g.announceCurrentTrophy()
	}
}

func (g *game) trophiesDone() bool { return g.trophyIdx >= len(g.trophies) }

func (g *game) updateTrophyRoom(advance bool) {
	g.pollCompositionExport()
	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		g.toggleTrophyVO()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		g.cycleTrophySpeed()
		return
	}
	if hit, kind := g.trophyButtonHit(); hit {
		switch kind {
		case "ach":
			g.pauseTrophyAudio()
			g.trophyPausedInAch = true
			g.phase = phaseAchievements
		case "vo":
			g.toggleTrophyVO()
		case "speed":
			g.cycleTrophySpeed()
		case "export":
			g.triggerCompositionExport()
		default:
			g.resetTrophySpeed()
			g.sound.stopAllVO()
			g.sound.stopMusic()
			g.stopL8Audio()
			g.enterDonkeyOutro()
		}
		return
	}
	if g.exportStatusTicks > 0 {
		g.exportStatusTicks--
	}
	g.trophyDancePulse = math.Max(0, g.trophyDancePulse-0.04)
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		g.pauseTrophyAudio()
		g.trophyPausedInAch = true
		g.phase = phaseAchievements
		return
	}
	g.frames++

	// Super-zoom speed: toggle [F]/button (1x->5x->10x->25x->50x) or hold Space/Right/click/touch (above button strip).
	effSpeed := 1.0
	audioRate := 1.0
	voiceRate := 1.0
	if !g.trophiesDone() {
		heldZoom := ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyArrowRight)
		if !heldZoom && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			_, my := ebiten.CursorPosition()
			if my < worldH-80 {
				heldZoom = true
			}
		}
		if !heldZoom {
			for _, id := range ebiten.TouchIDs() {
				_, ty := ebiten.TouchPosition(id)
				if ty < worldH-80 {
					heldZoom = true
					break
				}
			}
		}
		holdSpeed := 1.0
		if heldZoom {
			g.trophyHoldTicks++
			shiftHeld := ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)
			holdSpeed = trophyHoldSpeed(g.trophyHoldTicks, shiftHeld)
		} else {
			g.trophyHoldTicks = 0
		}
		if g.trophyToggleSpeed < 1.0 {
			g.trophyToggleSpeed = 1.0
		}
		effSpeed = math.Max(g.trophyToggleSpeed, holdSpeed)
		audioRate = trophyAudioRate(effSpeed)
		voiceRate = trophyVoiceRate(effSpeed)
	} else {
		g.trophyHoldTicks = 0
		g.trophyToggleSpeed = 1.0
	}
	g.trophyAudioSpeed = audioRate
	g.trophyVoiceSpeed = voiceRate
	if g.sound != nil {
		g.sound.setTrophyAudioSpeed(audioRate, voiceRate)
	}
	if g.l8Ensemble != nil {
		detune := 2200.0 * (audioRate - 1.0)
		for inst := chamber.InstrumentID(0); inst < chamber.NumInstruments; inst++ {
			g.l8Ensemble.SetDetune(inst, detune)
		}
	}

	// Replay player's Level 8 composition (scaled logarithmically by audioRate 1.0x..2.0x).
	if len(g.l8Composition.Events) > 0 {
		g.l8ReplayAccum += audioRate
		for g.l8ReplayAccum >= 1.0 {
			g.l8ReplayAccum -= 1.0
			g.l8ReplayTick++
			if g.l8Ensemble != nil {
				g.l8Ensemble.Tick()
			}
			for g.l8ReplayIdx < len(g.l8Composition.Events) && g.l8Composition.Events[g.l8ReplayIdx].Tick <= g.l8ReplayTick {
				ev := g.l8Composition.Events[g.l8ReplayIdx]
				if g.l8Ensemble != nil {
					dur := int(math.Round(float64(ev.DurTicks) / audioRate))
					if dur < 6 {
						dur = 6
					}
					g.l8Ensemble.Trigger(ev.Inst, ev.Midi, ev.Vel, dur, ev.Slurred)
				}
				velNorm := float64(ev.Vel) / 110.0
				if ev.Inst == chamber.InstContrabass || ev.Inst == chamber.InstTimpani {
					g.trophyBassVel = math.Min(3.2, g.trophyBassVel+2.1*velNorm)
					if g.trophyLastBeatTick >= 0 {
						dt := g.l8ReplayTick - g.trophyLastBeatTick
						if dt >= 16 && dt <= 160 {
							var beatTicks, targetBeat float64
							inBar := posMod(g.trophyBeatPos, 4.0)
							switch {
							case dt >= 72: // full 4-beat bar
								beatTicks = float64(dt) / 4.0
								targetBeat = 0.0
							case dt >= 36: // half-bar 1&3 pulse
								beatTicks = float64(dt) / 2.0
								if math.Abs(inBar-2.0) < math.Abs(posMod(inBar+2.0, 4.0)-2.0) {
									targetBeat = 2.0
								} else {
									targetBeat = 0.0
								}
							default: // quarter-note beat
								beatTicks = float64(dt)
								targetBeat = math.Mod(math.Round(inBar), 4.0)
							}
							bps := math.Max(1.6, math.Min(3.0, 60.0/beatTicks))
							g.trophyBeatsPerSec += (bps - g.trophyBeatsPerSec) * 0.28
							g.trophyBeatRate = g.trophyBeatsPerSec
							phaseErr := targetBeat - inBar
							if phaseErr > 2.0 {
								phaseErr -= 4.0
							} else if phaseErr < -2.0 {
								phaseErr += 4.0
							}
							if phaseErr > 0.35 {
								phaseErr = 0.35
							} else if phaseErr < -0.35 {
								phaseErr = -0.35
							}
							g.trophyBeatPos = math.Max(0, g.trophyBeatPos+phaseErr*0.32)
						}
					}
					g.trophyLastBeatTick = g.l8ReplayTick
				}
				if ev.Inst == chamber.InstViolin || ev.Inst == chamber.InstPiano || ev.Inst == chamber.InstCello || ev.Inst == chamber.InstChoir {
					h := math.Max(0, math.Min(1, (float64(ev.Midi)-44.0)/38.0))
					g.trophyMelodyTarget = h
					g.trophyMelodyEnv = math.Min(1.0, g.trophyMelodyEnv+0.35*velNorm)
					if ev.Inst == chamber.InstChoir {
						g.trophyChoirEnv = 1.0
					}
				}
				g.trophyDancePulse = math.Max(g.trophyDancePulse, 0.55*velNorm)
				g.l8ReplayIdx++
			}
			maxTick := g.l8Composition.TotalTicks
			if maxTick < 180 {
				maxTick = 180
			}
			if g.l8ReplayIdx >= len(g.l8Composition.Events) && g.l8ReplayTick >= maxTick+60 {
				g.l8ReplayIdx = 0
				g.l8ReplayTick = 0
				g.trophyLastBeatTick = -1
			}
		}
	} else if len(g.l7Events) > 0 {
		g.l7ReplayAccum += audioRate
		for g.l7ReplayAccum >= 1.0 {
			g.l7ReplayAccum -= 1.0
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
	}
	// Critically damped bass spring + smooth melody contour glide + beat-locked phase.
	acc := -38.0*g.trophyBassPos - 11.0*g.trophyBassVel
	g.trophyBassVel += acc * stepSec
	g.trophyBassPos += g.trophyBassVel * stepSec
	if g.trophyBassPos < -0.15 {
		g.trophyBassPos = -0.15
		g.trophyBassVel = 0
	} else if g.trophyBassPos > 1.25 {
		g.trophyBassPos = 1.25
	}
	g.trophyMelodyPitch += (g.trophyMelodyTarget - g.trophyMelodyPitch) * 0.08
	g.trophyMelodyEnv *= 0.965
	g.trophyChoirEnv *= 0.975
	if len(g.l8Composition.Events) == 0 {
		curLv := g.level
		if !g.trophiesDone() && g.trophyIdx < len(g.trophyOrder) {
			curLv = g.trophies[g.trophyOrder[g.trophyIdx]].level
		}
		targetBPS := levelDanceBPM(curLv) / 60.0
		g.trophyBeatsPerSec += (targetBPS - g.trophyBeatsPerSec) * 0.05
		g.trophyBeatRate = g.trophyBeatsPerSec
	}
	if g.trophyBeatsPerSec <= 0 {
		g.trophyBeatsPerSec = 2.2
	}
	g.trophyBeatPos += g.trophyBeatsPerSec * stepSec * audioRate
	g.trophyDancePhase = g.trophyBeatPos * math.Pi * 0.5
	g.trophyVisualTicks += audioRate
	if len(g.l8Composition.Events) > 0 && g.l8Ensemble != nil {
		g.syncL8PlayerVolume()
		g.trophyMusicGain = l8TrophyBaseGain
		g.l8Ensemble.SetMasterGain(g.trophyMusicGain)
	}
	if g.trophiesDone() {
		if advance {
			g.enterDonkeyOutro()
		}
		return
	}
	g.trophyTicks += int(effSpeed)
	if advance && effSpeed == 1.0 && g.trophyTicks >= 20 && g.trophyTicks < trophyShowTicks-20 {
		// Skip ahead: jump into a short fade-out.
		g.trophyTicks = trophyShowTicks - 20
	}
	if g.trophyTicks >= trophyShowTicks {
		advanced := false
		for g.trophyTicks >= trophyShowTicks && !g.trophiesDone() {
			g.trophyTicks -= trophyShowTicks
			g.trophyIdx++
			g.trophyJitter = [2]float64{(rand.Float64() - 0.5) * 360, (rand.Float64() - 0.5) * 50}
			advanced = true
		}
		if advanced {
			if !g.trophiesDone() {
				g.skipTrophyParade()
				if len(g.l8Composition.Events) == 0 {
					g.events = append(g.events, "life_appear")
				}
				g.announceCurrentTrophy()
			} else {
				g.trophyTicks = 0
				g.resetTrophySpeed()
				if len(g.l8Composition.Events) == 0 {
					g.events = append(g.events, "tally_done")
				}
			}
		}
	}
}

// ---------- images ----------

func (g *game) propImage(name string) *ebiten.Image {
	if g.assets == nil {
		return nil
	}
	if g.assets.l8Props != nil {
		if img := g.assets.l8Props[name]; img != nil {
			return img
		}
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
	vt := g.trophyVisualTicks * stepSec
	if vt <= 0 {
		vt = t
	}

	// Hero banner.
	bannerClr := color.RGBA{58, 92, 58, 255}
	title := fmt.Sprintf("YOU WON!  ALL %d LEVELS", 8)
	if g.level == 8 {
		switch g.run.l8FinaleTier {
		case 1:
			title = "DRAMATIC FINALE COMPLETE! (LV 1)"
		case 2:
			title = "SYMPHONIC OVATION! (LV 2)"
		case 3:
			title = "GRAND APOTHEOSIS! (LV 3 MAX)"
		default:
			title = "SYMPHONY COMPLETE!"
		}
	}
	if !g.finaleWon {
		bannerClr = terracottaColor
		title = "THE GOAT GOT YOU!"
		if g.level == 8 {
			title = "THE GOAT DERAILED THE SONG!"
		}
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
	if g.level == 8 && g.run.l8GoatHits > 0 {
		drawRoundedPill(screen, lblFace, fmt.Sprintf("     GOAT HITS x%d (-%d)", g.run.l8GoatHits, g.run.l8GoatHits*100), worldW-144, 58, 248, 54, color.RGBA{120, 26, 32, 245}, color.RGBA{236, 128, 124, 240}, color.White)
		if g.assets != nil && g.assets.hater != nil {
			drawImageFit(screen, g.assets.haterFrame(g.frames), worldW-242, 58, 42, 1, false)
		}
	} else {
		drawImageFit(screen, hero, worldW-96, 58-bob, 112, 1, false)
	}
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
			case specialL8Orb:
				var img *ebiten.Image
				if g.assets != nil {
					img = g.assets.l8Orb
				}
				drawImageFit(screen, img, cx, cy, cell*0.85, 1, false)
			case specialL8Symphony:
				var img *ebiten.Image
				if g.assets != nil {
					img = g.assets.l8Bird
				}
				vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(cell*0.45), color.RGBA{255, 224, 48, 95}, true)
				drawImageFit(screen, img, cx, cy, cell*0.85, 1, true)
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

type dancePose struct {
	liftY  float64
	stepX  float64
	rollZ  float64
	yawY   float64
	scaleX float64
	scaleY float64
}

func smoothstep01(u float64) float64 {
	if u <= 0 {
		return 0
	}
	if u >= 1 {
		return 1
	}
	return u * u * (3 - 2*u)
}

// trophyDancePose computes crisp 4-beat choreography:
// even slots accent beats 1 & 3 (step left on 1, right on 3);
// odd slots accent beats 2 & 4 (step right on 2, left on 4).
// Off-beats stay planted in a grounded plie groove for clear beat contrast.
func trophyDancePose(beatPos float64, slot int, bassPos, melEnv, choirEnv float64) dancePose {
	beatInBar := posMod(beatPos, 4.0)
	beatIdx := int(beatInBar) // 0=1, 1=2, 2=3, 3=4
	f := beatInBar - float64(beatIdx)
	barNum := int(math.Floor(beatPos / 4.0))

	group := posMod(float64(slot), 2.0) // 0 -> 1&3, 1 -> 2&4
	isAccentBeat := false
	accentSide := 1.0
	isSecondAccent := false
	if group < 0.5 {
		if beatIdx == 0 {
			isAccentBeat = true
			accentSide = -1.0
		} else if beatIdx == 2 {
			isAccentBeat = true
			accentSide = 1.0
			isSecondAccent = true
		} else if beatIdx == 1 {
			accentSide = -1.0
		} else {
			accentSide = 1.0
		}
	} else {
		if beatIdx == 1 {
			isAccentBeat = true
			accentSide = 1.0
		} else if beatIdx == 3 {
			isAccentBeat = true
			accentSide = -1.0
			isSecondAccent = true
		} else if beatIdx == 2 {
			accentSide = 1.0
		} else {
			accentSide = -1.0
		}
	}

	if isAccentBeat {
		var pop float64
		if f < 0.14 {
			pop = math.Sin((f / 0.14) * math.Pi * 0.5)
		} else if f < 0.68 {
			pop = math.Cos(((f - 0.14) / 0.54) * math.Pi * 0.5)
		}
		var land float64
		if f >= 0.64 && f < 0.90 {
			land = math.Sin(((f - 0.64) / 0.26) * math.Pi)
		}
		energy := 1.0 + 0.35*math.Max(0, bassPos) + 0.22*melEnv + 0.28*choirEnv
		baseHop := 24.0
		if slot%3 == 0 {
			baseHop = 30.0
		}
		yawY := accentSide * 0.28 * pop
		if isSecondAccent && (barNum+slot/2)%2 == 0 {
			yawY = accentSide * 2 * math.Pi * smoothstep01(math.Min(1.0, f/0.75))
		}
		return dancePose{
			liftY:  baseHop * energy * pop,
			stepX:  accentSide * 11.0 * (0.40 + 0.60*pop),
			rollZ:  accentSide*(0.24*energy)*(0.35+0.65*pop) - accentSide*0.05*land,
			yawY:   yawY,
			scaleX: 1.0 - 0.12*pop + 0.14*land,
			scaleY: 1.0 + 0.16*pop - 0.13*land,
		}
	}

	dip := math.Sin(f * math.Pi)
	return dancePose{
		liftY:  0,
		stepX:  -accentSide * 4.0 * dip,
		rollZ:  -accentSide * 0.09 * dip,
		yawY:   -accentSide * 0.12 * dip,
		scaleX: 1.0 + 0.09*dip,
		scaleY: 1.0 - 0.10*dip,
	}
}

// drawImage3DDance renders img with 3D Y-yaw spin, 2D Z-tilt, and squash-stretch
// anchored at the bottom-center foot point (footX, footY) so hops land cleanly on the floor.
func drawImage3DDance(screen, img *ebiten.Image, footX, footY, targetH, yawY, rollZ, scaleX, scaleY float64, alpha float32, gold bool) {
	if img == nil {
		return
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	s := targetH / h
	if w*s > trophyMaxW {
		s = trophyMaxW / w
	}
	hw := w * s * 0.5 * scaleX
	fullH := h * s * scaleY
	ca, sa := math.Cos(yawY), math.Sin(yawY)
	cr, sr := math.Cos(rollZ), math.Sin(rollZ)
	corner := func(sideX, normY float64) (float64, float64) {
		z := sideX * sa * hw
		p := trophyPerspF / (trophyPerspF + z)
		lx := sideX * ca * hw * p
		ly := normY * fullH * p
		return footX + lx*cr - ly*sr, footY + lx*sr + ly*cr
	}
	lx0, ly0 := corner(-1, -1)
	rx0, ry0 := corner(1, -1)
	rx1, ry1 := corner(1, 0)
	lx1, ly1 := corner(-1, 0)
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
	vs := []ebiten.Vertex{mk(lx0, ly0, x0, y0), mk(rx0, ry0, x1, y0), mk(rx1, ry1, x1, y1), mk(lx1, ly1, x0, y1)}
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
	g.resetTrophySpeed()
	g.stopL8Audio()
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
	vt := g.trophyVisualTicks * stepSec
	if vt <= 0 {
		vt = t
	}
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

func drawLevel8TrophyBackdrop(screen *ebiten.Image, assets *gameAssets, t float64, alpha float32) {
	if assets == nil {
		return
	}
	if assets.l8Sky == nil {
		assets.loadLevel8Art()
	}
	if assets.l8Sky != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.ColorScale.Scale(0.42, 0.40, 0.44, alpha)
		screen.DrawImage(assets.l8Sky, op)
	}
	if assets.l8Far != nil {
		drawTiledScaledAlpha(screen, assets.l8Far, t*14, 104, 1.42, 0, 0, 0.36*alpha)
	}
	if assets.l8Mid != nil {
		drawTiledAlpha(screen, assets.l8Mid, t*28, 388, 0, 0, 0.34*alpha)
	}
	if assets.l8Ground != nil {
		drawTiledAlpha(screen, assets.l8Ground, t*46, 562, 0, 0, 0.36*alpha)
	}
}

func (g *game) drawTrophyRoom(screen *ebiten.Image) {
	screen.Fill(color.RGBA{8, 10, 12, 255})
	var titleFace, subFace, lblFace *text.GoTextFace
	if g.fonts != nil {
		titleFace, subFace, lblFace = g.fonts.title, g.fonts.subtitle, g.fonts.label
	}
	t := float64(g.frames) * stepSec
	vt := g.trophyVisualTicks * stepSec
	if vt <= 0 {
		vt = t
	}

	if g.trophiesDone() {
		if g.level == 8 || len(g.l8Composition.Events) > 0 {
			drawLevel8TrophyBackdrop(screen, g.assets, t, 0.85)
		}
		drawCenteredText(screen, titleFace, "TROPHY ROOM", worldW/2, 60, roosterYellow)
		n := len(g.trophies)
		if n == 0 {
			msg := "No trophies this time... the goats send their regards."
			if len(g.l8Composition.Events) > 0 {
				msg = "PLAYING YOUR COMPOSITION"
			}
			drawCenteredText(screen, subFace, msg, worldW/2, 340, creamColor)
		} else {
			order := g.paradeOrder()
			cols, _, cell := packGrid(n, 1180, 520)
			usedW := float64(cols) * cell
			for pos, idx := range order {
				tr := g.trophies[idx]
				c, r := pos%cols, pos/cols
				cx := 50 + (1180-usedW)/2 + cell*(float64(c)+0.5)
				cy := 120 + cell*(float64(r)+0.5)
				pose := trophyDancePose(g.trophyBeatPos, (c+r)%2, g.trophyBassPos, g.trophyMelodyEnv, g.trophyChoirEnv)
				drawImage3DDance(screen, tr.draw(g), cx+pose.stepX*0.35, cy+cell*0.42-pose.liftY*0.45, cell*0.8, pose.yawY, pose.rollZ*0.65, pose.scaleX, pose.scaleY, 1, tr.gold)
			}
		}
		g.drawTrophyButtons(screen, lblFace)
		drawPillBadge(screen, lblFace, fmt.Sprintf("%d TROPHIES  \u00b7  SCORE %d  \u00b7  PRESS SPACE TO PLAY AGAIN", n, g.score), worldW/2, 620, roosterYellow, inkColor)
		g.drawExportStatusBanner(screen, lblFace, 578)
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

	// Level 8 trophies use Music Sheet World parallax; Levels 1-7 keep their B&W backdrop.
	if g.assets != nil && tr.level == 8 {
		drawLevel8TrophyBackdrop(screen, g.assets, t, alpha)
	} else if g.assets != nil && tr.level >= 1 {
		lvIdx := (tr.level - 1) % 7
		var bgImg *ebiten.Image
		if lvIdx < len(g.assets.themes) && g.assets.themes[lvIdx].sky != nil {
			bgImg = g.assets.themes[lvIdx].sky
		}
		layers := g.assets.levelLayers(lvIdx)
		if bgImg == nil && layers != nil && layers.pieces[0] != nil {
			bgImg = layers.pieces[0]
		}
		if bgImg == nil {
			bgImg = g.assets.clouds
		}
		if bgImg != nil {
			drawTrophyBackLayer(screen, bgImg, vt*10, 0.22*alpha)
		}
		if layers != nil && layers.clouds != nil {
			drawTiledAlpha(screen, layers.clouds, vt*18, 0, 0, 0, 0.18*alpha)
		}
	}

	// Spotlight: soft premultiplied cone from above + pool of light on the floor.
	for i, wd := range []float32{300, 220, 140} {
		var p vector.Path
		p.MoveTo(float32(cx)-22, -10)
		p.LineTo(float32(cx)+22, -10)
		p.LineTo(float32(cx)+wd, floorY)
		p.LineTo(float32(cx)-wd, floorY)
		p.Close()
		fillPath(screen, &p, straightRGBA(255, 240, 204, uint8(float32(12+i*7)*alpha)))
	}
	fillEllipse(screen, float32(cx), floorY, 260, 34, straightRGBA(255, 236, 192, uint8(38*alpha)))
	fillEllipse(screen, float32(cx), floorY, 170, 20, straightRGBA(255, 246, 214, uint8(52*alpha)))
	// Pedestal shadow under the trophy.
	fillEllipse(screen, float32(cx), floorY-4, 120, 12, straightRGBA(0, 0, 0, uint8(120*alpha)))

	// Mixed-category Trophy Dance parade locked to 1&3 / 2&4 beats with foot-anchored hops & shadows.
	if len(g.trophies) > 1 {
		danceT := vt
		order := g.paradeOrder()
		paradeFloorY := float64(floorY) - 8
		spanW := float64(len(order))*165.0 + worldW
		for slot, idx := range order {
			dt := g.trophies[idx]
			px := posMod(float64(slot)*165.0-danceT*58.0+g.trophyParadeOffset, spanW) - 120.0
			if px < -90 || px > worldW+90 {
				continue
			}
			pose := trophyDancePose(g.trophyBeatPos, slot, g.trophyBassPos, g.trophyMelodyEnv, g.trophyChoirEnv)
			shadowRX := float32(34.0 / (1.0 + pose.liftY*0.015))
			shadowA := uint8(float32(105.0/(1.0+pose.liftY*0.02)) * alpha)
			fillEllipse(screen, float32(px+pose.stepX), float32(paradeFloorY), shadowRX, 7, straightRGBA(0, 0, 0, shadowA))
			drawImage3DDance(screen, dt.draw(g), px+pose.stepX, paradeFloorY-pose.liftY, 92, pose.yawY, pose.rollZ, pose.scaleX, pose.scaleY, 0.64*alpha, dt.gold)
		}
	}

	angle := g.trophyDancePhase*0.42 + float64(g.trophyIdx)*1.3
	heroPose := trophyDancePose(g.trophyBeatPos, g.trophyIdx*2, g.trophyBassPos, g.trophyMelodyEnv, g.trophyChoirEnv)
	heroFootY := float64(floorY) - 40 - heroPose.liftY*0.38 - (g.trophyMelodyPitch-0.45)*18.0*g.trophyMelodyEnv
	heroH := trophyTargetH * (1.0 + 0.04*math.Max(0, g.trophyBassPos) + 0.025*g.trophyChoirEnv)
	if tr.gold {
		fillEllipse(screen, float32(cx), float32(heroFootY-heroH*0.5), 190, 190, straightRGBA(255, 220, 68, uint8(32*alpha)))
	}
	drawImage3DDance(screen, tr.draw(g), cx+heroPose.stepX*0.38, heroFootY, heroH, angle, heroPose.rollZ*0.38, 1+(heroPose.scaleX-1)*0.38, 1+(heroPose.scaleY-1)*0.38, alpha, tr.gold)

	cap := tr.caption
	if tr.count > 1 {
		cap = fmt.Sprintf("%s  \u00d7%d", cap, tr.count)
	}
	drawShadowedText(screen, subFace, cap, cx, float64(floorY)+48, straightRGBA(255, 236, 160, uint8(255*alpha)))
	topHint := fmt.Sprintf("TROPHY %d / %d   ·   SPACE: NEXT / HOLD: ZOOM   ·   [F]: 2x..128x", g.trophyIdx+1, len(g.trophies))
	if g.controls().isMobile() {
		topHint = fmt.Sprintf("TROPHY %d / %d   ·   TAP: NEXT / HOLD: ZOOM", g.trophyIdx+1, len(g.trophies))
	}
	drawShadowedText(screen, lblFace, topHint, worldW/2, 30, straightRGBA(224, 216, 196, 232))
	effVis := math.Max(g.trophyToggleSpeed, trophyHoldSpeed(g.trophyHoldTicks, false))
	if effVis > 1.0 {
		pillTxt := fmt.Sprintf("%.0fx ZOOM · VO %.1fx", effVis, g.trophyVoiceSpeed)
		pillBg := color.RGBA{196, 134, 24, 246}
		switch {
		case effVis >= 64.0:
			pillBg = color.RGBA{136, 44, 198, 250}
		case effVis >= 16.0:
			pillBg = color.RGBA{196, 42, 118, 248}
		case effVis >= 4.0:
			pillBg = color.RGBA{214, 78, 36, 248}
		}
		drawRoundedPill(screen, lblFace, pillTxt, worldW-168, 30, 290, 36, pillBg, color.RGBA{255, 238, 152, 245}, color.White)
	}
	// Place export status banner cleanly near the top (y=66) so it never overlaps jittered trophy captions.
	g.drawExportStatusBanner(screen, lblFace, 66)
	g.drawTrophyButtons(screen, lblFace)
}

func (g *game) drawExportStatusBanner(screen *ebiten.Image, lblFace *text.GoTextFace, cy float64) {
	msg := g.exportStatus
	bg := color.RGBA{30, 128, 76, 244}
	if g.exportBusy {
		dots := strings.Repeat(".", 1+(g.exportSpinnerTicks/18)%3)
		msg = "SAVING .WAV — PLEASE WAIT" + dots
		bg = color.RGBA{176, 118, 20, 244}
	} else {
		if g.exportStatusTicks <= 0 || msg == "" {
			return
		}
		if strings.HasPrefix(msg, "SAVE FAILED") || strings.HasPrefix(msg, "EXPORT FAILED") || strings.HasPrefix(msg, "NO COMPOSITION") || strings.HasPrefix(msg, "SF2 LOAD FAILED") {
			bg = color.RGBA{168, 42, 46, 242}
		}
	}
	var w, h float64
	if lblFace != nil {
		w, h = text.Measure(msg, lblFace, 0)
	} else {
		w, h = float64(len(msg)*8), 14
	}
	bw := float32(math.Min(worldW-40, math.Max(220, w+40)))
	bh := float32(h + 14)
	bx := float32(worldW/2) - bw/2
	by := float32(cy) - bh/2
	vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, color.RGBA{255, 236, 168, 230}, false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, bg, false)
	if g.exportBusy {
		ang := float64(g.exportSpinnerTicks) * 0.22
		sx := bx + 16 + float32(math.Cos(ang))*4.5
		sy := float32(cy) + float32(math.Sin(ang))*4.5
		vector.DrawFilledCircle(screen, sx, sy, 3.0, color.RGBA{255, 248, 214, 245}, true)
	}
	drawCenteredText(screen, lblFace, msg, worldW/2, cy, color.White)
}

func (g *game) drawTrophyButtons(screen *ebiten.Image, lblFace *text.GoTextFace) {
	drawTrophyButton(screen, lblFace, 24, worldH-74, 220, 52, "ACHIEVEMENTS", color.RGBA{46, 86, 148, 235})
	voLbl := "STOP VOICE [V]"
	if g.controls().isMobile() {
		voLbl = "STOP VOICE"
	}
	voBg := color.RGBA{196, 98, 26, 242}
	if g.trophyVOMuted {
		voLbl = "VOICE OFF [V]"
		if g.controls().isMobile() {
			voLbl = "VOICE OFF"
		}
		voBg = color.RGBA{58, 66, 82, 235}
	}
	drawTrophyButton(screen, lblFace, 264, worldH-74, 220, 52, voLbl, voBg)
	spd := g.trophyToggleSpeed
	if spd < 1.0 {
		spd = 1.0
	}
	spdLbl := fmt.Sprintf("ZOOM %.0fx [F]", spd)
	if g.controls().isMobile() {
		spdLbl = fmt.Sprintf("ZOOM %.0fx", spd)
	}
	spdBg := color.RGBA{54, 78, 114, 238}
	switch {
	case spd >= 64.0:
		spdBg = color.RGBA{136, 44, 198, 250}
	case spd >= 16.0:
		spdBg = color.RGBA{196, 42, 118, 248}
	case spd >= 4.0:
		spdBg = color.RGBA{214, 82, 38, 246}
	case spd >= 2.0:
		spdBg = color.RGBA{198, 138, 24, 244}
	}
	drawTrophyButton(screen, lblFace, 504, worldH-74, 230, 52, spdLbl, spdBg)
	if len(g.l8Composition.Events) > 0 {
		expLbl := "EXPORT .WAV"
		expBg := color.RGBA{42, 126, 78, 235}
		if g.exportBusy {
			dots := strings.Repeat(".", 1+(g.exportSpinnerTicks/18)%3)
			expLbl = "  SAVING" + dots
			pulse := 0.5 + 0.5*math.Sin(float64(g.exportSpinnerTicks)*0.18)
			expBg = color.RGBA{uint8(178 + 34*pulse), uint8(124 + 28*pulse), uint8(24 + 12*pulse), 245}
		} else if g.exportSuccessTicks > 0 {
			expLbl = "SAVED!"
			expBg = color.RGBA{36, 158, 92, 248}
		}
		drawTrophyButton(screen, lblFace, 754, worldH-74, 230, 52, expLbl, expBg)
		if g.exportBusy {
			scx, scy := float32(776), float32(worldH-48)
			for i := 0; i < 6; i++ {
				ang := float64(g.exportSpinnerTicks)*0.18 + float64(i)*math.Pi/3.0
				a := uint8(80 + (i*170)/5)
				px := scx + float32(math.Cos(ang))*10
				py := scy + float32(math.Sin(ang))*10
				vector.DrawFilledCircle(screen, px, py, 2.6, color.RGBA{255, 250, 224, a}, true)
			}
		}
	}
	drawTrophyButton(screen, lblFace, 1076, worldH-74, 180, 52, "EXIT", color.RGBA{156, 48, 52, 235})
}

func (g *game) triggerCompositionExport() {
	if g.exportBusy {
		return
	}
	if len(g.l8Composition.Events) == 0 || len(quartetSF2) == 0 {
		g.exportStatus = "NO COMPOSITION TO EXPORT"
		g.exportStatusTicks = 240
		return
	}
	// Deep-copy composition events so background rendering never races live replay.
	eventsCopy := make([]chamber.RecordedEvent, len(g.l8Composition.Events))
	copy(eventsCopy, g.l8Composition.Events)
	compCopy := chamber.Composition{
		Title:      g.l8Composition.Title,
		TotalTicks: g.l8Composition.TotalTicks,
		Events:     eventsCopy,
	}
	g.exportBusy = true
	g.exportSpinnerTicks = 0
	g.exportSuccessTicks = 0
	g.exportStatus = "SAVING .WAV — PLEASE WAIT..."
	g.exportStatusTicks = 600
	ch := make(chan wavExportResult, 1)
	g.exportDoneCh = ch
	sfBytes := quartetSF2
	go func() {
		sf, err := meltysynth.NewSoundFont(bytes.NewReader(sfBytes))
		if err != nil {
			ch <- wavExportResult{err: err}
			return
		}
		wav, err := chamber.RenderWAV(sf, compCopy)
		ch <- wavExportResult{wav: wav, err: err}
	}()
}

func (g *game) pollCompositionExport() {
	if g.exportSuccessTicks > 0 {
		g.exportSuccessTicks--
	}
	if !g.exportBusy || g.exportDoneCh == nil {
		return
	}
	g.exportSpinnerTicks++
	select {
	case res := <-g.exportDoneCh:
		g.exportBusy = false
		g.exportDoneCh = nil
		if res.err != nil {
			g.exportStatus = "SAVE FAILED: " + res.err.Error()
			g.exportStatusTicks = 360
			return
		}
		msg, err := exportCompositionWAV(res.wav)
		if err != nil {
			g.exportStatus = "SAVE FAILED: " + err.Error()
			g.exportStatusTicks = 360
			return
		}
		g.exportStatus = msg
		g.exportStatusTicks = 600
		g.exportSuccessTicks = 180
	default:
	}
}

func drawTrophyButton(screen *ebiten.Image, face *text.GoTextFace, x, y, w, h float32, label string, bg color.RGBA) {
	ensureUITextures()
	// 1. Cast ground drop shadow + 3D extruded lower plinth
	vector.DrawFilledRect(screen, x-2, y+5, w+4, h+3, straightRGBA(8, 6, 10, 130), false)
	vector.DrawFilledRect(screen, x-3, y+1, w+6, h+4, straightRGBA(38, 28, 16, 245), false)
	// 2. Sculpted double antique-gold beveled outer rim
	vector.DrawFilledRect(screen, x-3, y-3, w+6, h+4, straightRGBA(198, 162, 86, 245), false)
	vector.StrokeLine(screen, x-3, y-2.5, x+w+3, y-2.5, 1.5, straightRGBA(255, 242, 196, 220), false)
	vector.StrokeLine(screen, x-3, y+h+0.5, x+w+3, y+h+0.5, 1.5, straightRGBA(112, 84, 38, 235), false)
	// 3. Textured 3D inner button face with curved sheen & lower shade
	vector.DrawFilledRect(screen, x, y, w, h, withAlpha(bg, bg.A), false)
	drawGrainOverlay(screen, uiBrushedGrain, x, y, w, h, 0.28)
	vector.DrawFilledRect(screen, x, y, w, h*0.46, straightRGBA(255, 250, 236, 32), false)
	vector.DrawFilledRect(screen, x, y+h-6, w, 6, straightRGBA(8, 6, 10, 58), false)
	vector.StrokeRect(screen, x+1, y+1, w-2, h-2, 1.2, straightRGBA(255, 244, 212, 72), false)
	// 4. Four small brass corner rivets
	for _, pt := range [4][2]float32{{x + 7, y + 7}, {x + w - 7, y + 7}, {x + 7, y + h - 7}, {x + w - 7, y + h - 7}} {
		vector.DrawFilledCircle(screen, pt[0], pt[1], 2.4, straightRGBA(44, 30, 18, 220), true)
		vector.DrawFilledCircle(screen, pt[0]-0.5, pt[1]-0.5, 1.8, straightRGBA(244, 214, 134, 235), true)
	}
	drawShadowedText(screen, face, label, float64(x+w/2), float64(y+h/2-1), color.White)
}

func (g *game) trophyButtonHit() (bool, string) {
	check := func(x, y int) (bool, string) {
		fx, fy := float32(x), float32(y)
		if fy >= worldH-76 && fy <= worldH-20 {
			if fx >= 22 && fx <= 246 {
				return true, "ach"
			}
			if fx >= 262 && fx <= 486 {
				return true, "vo"
			}
			if fx >= 502 && fx <= 736 {
				return true, "speed"
			}
			if len(g.l8Composition.Events) > 0 && fx >= 752 && fx <= 986 {
				return true, "export"
			}
			if fx >= 1074 && fx <= 1258 {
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
