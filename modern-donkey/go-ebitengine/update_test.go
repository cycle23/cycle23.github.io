package main

import (
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"modern-donkey/chamber"
)

func TestPingScaleBankTunedAndQuiet(t *testing.T) {
	if letterScaleDegree('A') != 0 || letterScaleDegree('K') != 0 || letterScaleDegree('J') != 9 || letterScaleDegree('Z') != 5 {
		t.Fatalf("unexpected letter->degree mapping")
	}
	bank := buildPingBank()
	for tb := 0; tb < 3; tb++ {
		for d := 0; d < 10; d++ {
			pcm := bank[tb][d]
			if len(pcm) == 0 {
				t.Fatalf("empty tone timbre=%d degree=%d", tb, d)
			}
			peak := 0
			for i := 0; i+1 < len(pcm); i += 2 {
				v := int(int16(uint16(pcm[i]) | uint16(pcm[i+1])<<8))
				if v < 0 {
					v = -v
				}
				if v > peak {
					peak = v
				}
			}
			// Headroom: peak below ~0.72 FS so stacking with music/VO does not clip.
			if peak > 23600 {
				t.Fatalf("tone timbre=%d degree=%d too hot: peak=%d", tb, d, peak)
			}
			// Click-free tail: final sample near silence.
			last := int(int16(uint16(pcm[len(pcm)-4]) | uint16(pcm[len(pcm)-3])<<8))
			if last > 300 || last < -300 {
				t.Fatalf("tone timbre=%d degree=%d ends with click: last=%d", tb, d, last)
			}
		}
	}
}

func newPlayingGame() *game {
	g := newGame()
	g.resetRound(true)
	return g
}

// unhideAll makes every sticker eligible so tests that teleport the scroll offset are deterministic.
func unhideAll(g *game) {
	for i := range g.stickers {
		g.stickers[i].hidden = false
	}
}

func TestRoundStartHidesOnScreenStickers(t *testing.T) {
	g := newPlayingGame()
	props := worldParallax.props[0]
	hiddenN := 0
	for i, p := range props {
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180
		if sx < worldW+80 {
			if !g.stickers[i].hidden {
				t.Fatalf("sticker %d on screen at start (sx=%.0f) should be hidden", i, sx)
			}
			hiddenN++
		} else if g.stickers[i].hidden {
			t.Fatalf("sticker %d offscreen right (sx=%.0f) should not be hidden", i, sx)
		}
	}
	if hiddenN == 0 {
		t.Fatalf("expected some on-screen stickers hidden at round start")
	}
	// Hidden stickers never flip even as they cross the trigger zone.
	for f := 0; f < 120; f++ {
		g.groundOffset += 4
		g.updateStickers()
	}
	for i := range props {
		if g.stickers[i].hidden && g.stickers[i].flipped {
			t.Fatalf("hidden sticker %d flipped", i)
		}
	}
}

func TestJumpBufferFiresOnLanding(t *testing.T) {
	g := newPlayingGame()
	g.jumpHeld = true
	g.pinkie.y = -2
	g.pinkie.vy = 200
	g.jumpBuffer = jumpBufferSec
	g.updatePinkie()
	if g.pinkie.y != 0 || g.pinkie.vy != jumpVY || g.jumpBuffer != 0 {
		t.Fatalf("expected buffered jump on landing, got y=%v vy=%v buf=%v", g.pinkie.y, g.pinkie.vy, g.jumpBuffer)
	}
}

func TestHaterFactorEscalatesOffScreen(t *testing.T) {
	g := newPlayingGame()
	g.hater.x = -301
	g.updateHater()
	wantVX := haterBaseVX + haterFactorVX
	if g.factor != 1 || g.hater.x < 1600 || g.hater.vx != wantVX {
		t.Fatalf("unexpected hater reset: factor=%d x=%v vx=%v (want %v)", g.factor, g.hater.x, g.hater.vx, wantVX)
	}
}

func TestCoinHitMissAndRespawn(t *testing.T) {
	g := newPlayingGame()
	g.factor = 2
	g.streak = 2 // two catches already in a row -> this one is worth 3x
	g.coin.x = pinkieBaseX
	g.coin.y = pinkieBaseY
	g.coin.vx = 0
	g.updateCoin()
	wantScore := 3 * roosterScoreMult
	if g.points != 3 || g.score != wantScore || g.highScore != wantScore || g.factor != 3 || g.coin.vy != roosterRiseVY || g.roundRoosterCount != 1 {
		t.Fatalf("unexpected coin hit state: points=%d score=%d high=%d factor=%d vy=%v count=%d",
			g.points, g.score, g.highScore, g.factor, g.coin.vy, g.roundRoosterCount)
	}

	g.coin = newCoin(3)
	g.coin.y = -1001
	g.coin.vy = -60
	g.updateCoin()
	if g.points != 3 || g.coin.x < 1600 || g.coin.vx != roosterBaseVX*2 {
		t.Fatalf("unexpected top respawn: points=%d x=%v vx=%v", g.points, g.coin.x, g.coin.vx)
	}

	g.factor = 4
	g.coin.x = -301
	g.updateCoin()
	if g.points != 0 || g.factor != 0 || g.score != wantScore || g.coin.x < 1600 {
		t.Fatalf("unexpected miss reset: points=%d factor=%d score=%d x=%v", g.points, g.factor, g.score, g.coin.x)
	}

	// Score must accumulate monotonically after a miss instead of dropping back to 1.
	g.coin.x = pinkieBaseX
	g.coin.y = pinkieBaseY
	g.coin.vx = 0
	g.updateCoin()
	wantScore2 := wantScore + roosterScoreMult
	if g.score != wantScore2 || g.points != 1 || g.roundRoosterCount != 2 {
		t.Fatalf("expected monotonic score=%d with streak points=1, got score=%d points=%d count=%d", wantScore2, g.score, g.points, g.roundRoosterCount)
	}
}

func TestAABBRespectsSilhouette(t *testing.T) {
	if !intersectsAABB(100, 100, donkeyBox, 150, 100, goatBox) {
		t.Fatalf("expected overlapping AABBs to intersect")
	}
	if intersectsAABB(100, 100, donkeyBox, 180, 100, goatBox) {
		t.Fatalf("expected separated AABBs not to intersect")
	}
}

func TestHitToGameOver(t *testing.T) {
	g := newPlayingGame()
	g.lives = 1
	g.score = 7
	g.hater = newHater(0)
	g.hater.x = pinkieBaseX
	g.hater.y = pinkieBaseY
	g.checkHaterCollision()
	if g.phase != phaseHit || g.lives != 0 {
		t.Fatalf("expected phaseHit with 0 lives, got phase=%v lives=%d", g.phase, g.lives)
	}

	for i := 0; i < transitionTick+5 && g.phase == phaseHit; i++ {
		g.updateHit()
	}
	if g.phase != phaseFinale || g.finaleWon || g.highScore != 7 {
		t.Fatalf("expected losing finale with highScore=7, got phase=%v won=%v high=%d", g.phase, g.finaleWon, g.highScore)
	}
}

func TestStickerWrapRepeatCountsSeenAndPiles(t *testing.T) {
	g := newPlayingGame()
	unhideAll(g)
	props := worldParallax.props[0]
	idx := -1
	for i, p := range props {
		if p.kind == propSign {
			idx = i
			break
		}
	}
	place := func(sx float64) {
		g.groundOffset = (props[idx].x - (sx + 180)) / layer9PropSpeed
		g.updateStickers()
	}
	shoot := func() {
		// Teleporting flips unrelated stickers that may share the letter; isolate the target.
		for j := range g.stickers {
			if j != idx {
				g.stickers[j].flipped = false
			}
		}
		if !g.tryShootSticker(g.stickers[idx].combo[0]) {
			t.Fatalf("expected to shoot sign")
		}
	}
	// First pass: appear on the right, flip in the trigger zone, get caught.
	place(1200)
	place(g.stickers[idx].flipTriggerX - 5)
	shoot()
	seenAfterFirst := g.roundSeenSigns
	// Scroll it off to the left, then wrap it back in on the right as a fresh repeat.
	place(-150)
	place(-150 + parallaxSpan - 400) // wraps: sx jumps by most of the span
	if g.stickers[idx].knocked || g.stickers[idx].flipped {
		t.Fatalf("expected wrapped sticker to be fresh, got knocked=%v flipped=%v", g.stickers[idx].knocked, g.stickers[idx].flipped)
	}
	place(g.stickers[idx].flipTriggerX - 5)
	// (Teleporting the scroll offset flips other signs too, so only require an increase.)
	if !g.stickers[idx].flipped || g.roundSeenSigns <= seenAfterFirst {
		t.Fatalf("expected repeat flip to count as seen again: %d -> %d", seenAfterFirst, g.roundSeenSigns)
	}
	shoot()
	if g.roundSigns != 2 {
		t.Fatalf("expected 2 signs caught, got %d", g.roundSigns)
	}
	// Both captures are the same sign: they share a pile key.
	if k0, k1 := g.tallyStickerKey(0, 0), g.tallyStickerKey(0, 1); k0 == "" || k0 != k1 {
		t.Fatalf("expected matching pile keys, got %q vs %q", k0, k1)
	}
}

func TestRoosterSeenCountsOncePerPass(t *testing.T) {
	g := newPlayingGame()
	for i := 0; i < 120; i++ {
		g.frames++
		g.updateCoin()
	}
	if g.roundRoosterSeen != 1 {
		t.Fatalf("expected 1 rooster seen after it flies on screen, got %d", g.roundRoosterSeen)
	}
	g.respawnCoin(0)
	// Respawn now includes a random pause (up to ~2.6s at L1), so allow time for it to arrive.
	for i := 0; i < 300; i++ {
		g.frames++
		g.updateCoin()
	}
	if g.roundRoosterSeen != 2 {
		t.Fatalf("expected 2 roosters seen after second pass, got %d", g.roundRoosterSeen)
	}
}

func TestExtraSpawnsRampAndStayFair(t *testing.T) {
	if pg, pr, n := extraSpawnChance(1); pg != 0 || pr != 0 || n != 0 {
		t.Fatalf("L1 should have no extras, got %v %v %d", pg, pr, n)
	}
	prev := 0.0
	for lv := 2; lv <= 7; lv++ {
		pg, _, _ := extraSpawnChance(lv)
		if pg <= prev {
			t.Fatalf("goat chance should rise each level: L%d %v <= %v", lv, pg, prev)
		}
		prev = pg
	}

	// Simulate L7 goats only (donkey ignored) with forced extra spawns; gaps must never sit in the
	// unjumpable band (wider than a pair, tighter than safe) once goats are on screen.
	g := newPlayingGame()
	g.level = 7
	safe := g.safeGoatGap()
	for f := 0; f < 60*60; f++ {
		g.frames++
		g.updateHater()
		g.updateExtras()
		if f%90 == 0 && len(g.extraGoats) < 2 {
			g.spawnExtraGoat()
		}
		xs := g.goatXs(-2)
		for a := 0; a < len(xs); a++ {
			for b := a + 1; b < len(xs); b++ {
				if xs[a] > worldW || xs[b] > worldW || xs[a] < 0 || xs[b] < 0 {
					continue
				}
				d := math.Abs(xs[a] - xs[b])
				if d > goatPairMax+40 && d < safe*0.8 {
					t.Fatalf("frame %d: unjumpable goat gap %.0f (pair<=%.0f, safe>=%.0f)", f, d, goatPairMax, safe)
				}
			}
		}
	}
}

func TestRoosterValueOnlyRisesWithStreak(t *testing.T) {
	g := newPlayingGame()
	v0 := g.roosterValue()
	// Goats passing (factor rising) must not change the displayed rooster prize.
	g.hater.x = -301
	g.updateHater()
	g.hater.x = -301
	g.updateHater()
	if g.factor != 2 || g.roosterValue() != v0 {
		t.Fatalf("rooster value changed without a catch: factor=%d value=%d (was %d)", g.factor, g.roosterValue(), v0)
	}
	// A catch raises it; a miss resets it.
	g.coin.x, g.coin.y, g.coin.vx = pinkieBaseX, pinkieBaseY, 0
	g.updateCoin()
	if g.roosterValue() != v0+roosterScoreMult {
		t.Fatalf("expected value %d after catch, got %d", v0+roosterScoreMult, g.roosterValue())
	}
	g.respawnCoin(0)
	g.coin.x, g.coinBaseX = -301, -301
	g.updateCoin()
	if g.roosterValue() != v0 {
		t.Fatalf("expected value reset to %d after miss, got %d", v0, g.roosterValue())
	}
	// Two more catches after the miss form a second run; the tally bundles by run.
	for i := 0; i < 2; i++ {
		g.respawnCoin(0)
		g.coin.x, g.coin.y, g.coin.vx = pinkieBaseX, pinkieBaseY, 0
		g.updateCoin()
	}
	if k0, k1, k2 := g.tallyStickerKey(4, 0), g.tallyStickerKey(4, 1), g.tallyStickerKey(4, 2); k0 == k1 || k1 != k2 {
		t.Fatalf("expected runs [A][B B], got keys %q %q %q", k0, k1, k2)
	}
}

func TestPileShapesArePyramids(t *testing.T) {
	cases := []struct{ n, r, rows int }{{1, 1, 1}, {2, 2, 1}, {3, 2, 2}, {4, 3, 2}, {6, 3, 3}, {7, 4, 2}}
	for _, c := range cases {
		r, rows, sc := pileShape(c.n)
		if r != c.r || rows != c.rows {
			t.Fatalf("pileShape(%d) = r%d rows%d, want r%d rows%d", c.n, r, rows, c.r, c.rows)
		}
		if c.n > 1 && sc >= 1 {
			t.Fatalf("pileShape(%d) should shrink items, sc=%v", c.n, sc)
		}
	}
	// Every item in a pile gets a distinct position, and the top sits above the bottom.
	for n := 2; n <= 10; n++ {
		seen := map[[2]int]bool{}
		_, yBottom, _ := pileOffset(n, 0)
		_, yTop, _ := pileOffset(n, n-1)
		for j := 0; j < n; j++ {
			dx, dy, _ := pileOffset(n, j)
			key := [2]int{int(math.Round(dx * 10)), int(math.Round(dy * 10))}
			if seen[key] {
				t.Fatalf("pile n=%d item %d overlaps exactly at %v", n, j, key)
			}
			seen[key] = true
		}
		if n >= 3 && yTop >= yBottom {
			t.Fatalf("pile n=%d top (y=%.1f) should be above bottom (y=%.1f)", n, yTop, yBottom)
		}
	}
}

func TestLifeTokenAppearsInWindowAndGrantsLife(t *testing.T) {
	for i := 0; i < 50; i++ {
		g := newPlayingGame()
		if g.life.spawnAt < 12 || g.life.spawnAt > 25 {
			t.Fatalf("life token spawn second %d outside [12,25]", g.life.spawnAt)
		}
	}
	g := newPlayingGame()
	g.level = 3 // Extra-life hearts unlock at Level 3
	g.seconds = g.life.spawnAt - 1
	g.updateLifeToken()
	if g.life.active {
		t.Fatalf("life token should not appear before its second")
	}
	g.seconds = g.life.spawnAt
	g.updateLifeToken()
	if !g.life.active {
		t.Fatalf("life token should appear at second %d", g.life.spawnAt)
	}
	// Still offscreen right: letters are not accepted yet.
	if g.tryShootLifeToken(g.life.combo[0]) {
		t.Fatalf("offscreen life token should not accept letters")
	}
	// Advance into the first open window.
	g.life.age = lifeFirstOpen
	g.updateLifeToken()
	g.life.x = 640
	c := g.life.combo
	// Out-of-order letter does nothing.
	if g.tryShootLifeToken(c[1]) {
		t.Fatalf("second letter first should not register")
	}
	lives := g.lives
	for i := 0; i < 3; i++ {
		if !g.tryShootLifeToken(c[i]) {
			t.Fatalf("expected letter %d (%q) to register", i, c[i])
		}
	}
	if g.lives != lives+1 || g.life.active || !g.life.done || !g.life.got {
		t.Fatalf("expected +1 life and token consumed, got lives=%d active=%v done=%v got=%v", g.lives, g.life.active, g.life.done, g.life.got)
	}
	// Only once per level.
	g.updateLifeToken()
	if g.life.active {
		t.Fatalf("life token must not reappear in the same level")
	}
	if len(buildOneUpSFX()) == 0 {
		t.Fatalf("one-up SFX empty")
	}
}

func TestPowerUpsScheduleCatchAndDefeatGoats(t *testing.T) {
	// Schedule: 1-3 orbs per level, spaced >= 6s, inside the level.
	for lv := 1; lv <= 7; lv++ {
		for k := 0; k < 20; k++ {
			g := newPlayingGame()
			g.level = lv
			g.resetPowers()
			n := len(g.pw.orbTimes)
			if n < 1 || n > 3 {
				t.Fatalf("L%d: expected 1-3 orbs, got %d", lv, n)
			}
			for i, s := range g.pw.orbTimes {
				if s < 5 || s >= g.levelDuration()-4 {
					t.Fatalf("L%d: orb time %d outside level", lv, s)
				}
				if i > 0 && s-g.pw.orbTimes[i-1] < 6 {
					t.Fatalf("L%d: orbs too close %v", lv, g.pw.orbTimes)
				}
			}
			if g.pw.kind != powerKind(lv-1) {
				t.Fatalf("L%d: expected themed power %d, got %d", lv, lv-1, g.pw.kind)
			}
		}
	}

	// Catching the orb grants the level's power for 5s.
	g := newPlayingGame()
	g.level = 2
	g.resetPowers()
	g.seconds = g.pw.orbTimes[0]
	g.updatePowers()
	if !g.pw.orb.active {
		t.Fatalf("orb should spawn at its scheduled second")
	}
	px, py := g.pinkiePos()
	if g.pw.orb.y > 0 {
		t.Fatalf("orb should start up in the sky, got y=%.0f", g.pw.orb.y)
	}
	// Hover pattern: sweeps across the donkey and bobs between jumpable and out-of-reach heights.
	o := g.pw.orb
	minX, maxX, minY, maxY := 9999.0, -9999.0, 9999.0, -9999.0
	for a := orbDescendSec; a < orbDescendSec+orbHoverSec; a += stepSec {
		o.age = a
		x, y, _ := o.pos()
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	if minX > px || maxX < px {
		t.Fatalf("orb should sweep across the donkey x=%.0f, got [%.0f,%.0f]", px, minX, maxX)
	}
	if minY > 280 || maxY < 380 {
		t.Fatalf("orb should bob from out of reach (<280) to jumpable (>380), got [%.0f,%.0f]", minY, maxY)
	}
	g.pw.orb.x, g.pw.orb.y = px, py
	g.catchOrbIfTouching()
	if g.pw.ticks <= 0 || g.pw.kind != powerLaser {
		t.Fatalf("expected laser power active, got ticks=%d kind=%d", g.pw.ticks, g.pw.kind)
	}
	if g.pw.orbsSeen != 1 || g.pw.orbsCaught != 1 {
		t.Fatalf("expected tally stats seen=1 caught=1, got %d/%d", g.pw.orbsCaught, g.pw.orbsSeen)
	}

	// Range power (laser) defeats a goat ahead without contact; no life lost.
	lives := g.lives
	g.hater.x = px + 300
	g.updatePowers()
	if g.hater.x < 1400 || len(g.pw.fx) == 0 || g.pw.goatsBeaten != 1 || g.roundGoatPts != 25 {
		t.Fatalf("expected laser to zap goat (+25 roundGoatPts), got x=%v fx=%d beaten=%d goatPts=%d", g.hater.x, len(g.pw.fx), g.pw.goatsBeaten, g.roundGoatPts)
	}
	// Goat bonus is added to total score after the tally's short delay with casino_bell.
	g.phase = phaseLevelTally
	g.tallyRow = 5
	g.tallyRowTicks = 27
	g.events = g.events[:0]
	g.updateLevelTally(false)
	if !g.goatBonusApplied || g.score < 25 {
		t.Fatalf("expected goatBonusApplied=true and score>=25, got applied=%v score=%d", g.goatBonusApplied, g.score)
	}

	// Contact during any power is harmless (shield on L1).
	g2 := newPlayingGame()
	g2.pw.kind, g2.pw.ticks = powerShield, powerDurTicks
	g2.hater.x, g2.hater.y = pinkieBaseX, pinkieBaseY
	g2.checkHaterCollision()
	if g2.phase != phasePlaying || g2.lives != lives {
		t.Fatalf("shielded contact should not hurt: phase=%v lives=%d", g2.phase, g2.lives)
	}
	// Power expires after 5s.
	for i := 0; i < powerDurTicks+1; i++ {
		g2.updatePowers()
	}
	if g2.powerActive() {
		t.Fatalf("power should expire after %d ticks", powerDurTicks)
	}
	for _, sfx := range [][]byte{buildSweepSFX(330, 1320, 0.35, 0), buildNoiseThudSFX()} {
		if len(sfx) == 0 {
			t.Fatalf("power SFX empty")
		}
	}
}

func TestLifeTokenFlipsThroughThreeWindows(t *testing.T) {
	// Phase timeline: closed -> open w0 -> closed -> open w1 -> closed -> open w2 -> closed forever.
	opens := map[int]bool{}
	for a := 0.0; a < 9; a += stepSec {
		open, w, fs, _ := lifePhase(a)
		if fs < 0 || fs > 1.0001 {
			t.Fatalf("flip scale out of range at %.2f: %v", a, fs)
		}
		if open {
			opens[w] = true
		}
	}
	if len(opens) != 3 || !opens[0] || !opens[1] || !opens[2] {
		t.Fatalf("expected exactly 3 open windows, got %v", opens)
	}
	// Crossing the screen (~7.5s) must cover all three windows.
	if end := lifeFirstOpen + 2*lifePeriod + lifeOpenDur; end > (worldW+90+140)/lifeTokenSpeed {
		t.Fatalf("third window ends at %.2fs, after token leaves screen", end)
	}

	g := newPlayingGame()
	g.level = 3 // Extra-life hearts unlock at Level 3
	g.seconds = g.life.spawnAt
	g.updateLifeToken()
	g.life.age = lifeFirstOpen
	g.updateLifeToken()
	g.life.x = 640
	c0 := g.life.combo
	if !g.tryShootLifeToken(c0[0]) {
		t.Fatalf("window 0 should accept its first letter")
	}
	// Flip closed: letters rejected, partial progress lost on the next window.
	g.life.age = lifeFirstOpen + lifeOpenDur + lifeFlipDur + 0.1
	g.updateLifeToken()
	g.life.x = 640
	if g.tryShootLifeToken(c0[1]) {
		t.Fatalf("closed (flipped) token should reject letters")
	}
	g.life.age = lifeFirstOpen + lifePeriod
	g.updateLifeToken()
	g.life.x = 640
	if g.life.window != 1 || g.life.hit != 0 || g.life.combo == c0 {
		t.Fatalf("window 1 should have a fresh combo and reset progress: w=%d hit=%d combo=%q (was %q)", g.life.window, g.life.hit, g.life.combo, c0)
	}
	// After the third window the token stays closed.
	g.life.age = lifeFirstOpen + 3*lifePeriod + 0.1
	g.updateLifeToken()
	g.life.x = 640
	if g.tryShootLifeToken(g.life.combo[0]) {
		t.Fatalf("token should stay closed after its third window")
	}
}

func TestLifeTokenWeavesThroughLayers(t *testing.T) {
	g := newPlayingGame()
	g.level = 3 // Extra-life hearts unlock at Level 3
	g.seconds = g.life.spawnAt
	g.updateLifeToken()
	if len(g.life.depths) == 0 {
		t.Fatalf("expected a depth sequence")
	}
	seen := map[int]bool{}
	minY, maxY := 9999.0, -9999.0
	for i := 0; i < 450; i++ {
		g.updateLifeToken()
		d := g.lifeDepth()
		if d != lifeDepthFront && (d < 3 || d > 6) {
			t.Fatalf("invalid depth %d", d)
		}
		seen[d] = true
		minY, maxY = math.Min(minY, g.life.y), math.Max(maxY, g.life.y)
	}
	if maxY-minY < 120 {
		t.Fatalf("expected the heart to dip in and out of the scenery (y range %.0f)", maxY-minY)
	}
	if s, a := lifeDepthScale(3); s >= 1 || a >= 1 {
		t.Fatalf("far depth should shrink and dim, got %v %v", s, a)
	}
	// Classic mode has no layer stack: always front.
	g.classicFlip = true
	if g.lifeDepth() != lifeDepthFront {
		t.Fatalf("classic mode should draw the heart in front")
	}
}

func TestRunFinaleAndTrophyRoom(t *testing.T) {
	g := newPlayingGame()
	props := worldParallax.props[0]
	var sign, nat sceneProp
	for _, p := range props {
		if p.kind == propSign && sign.text == "" {
			sign = p
		}
		if p.kind == propPerson && nat.spriteName == "" {
			nat = p
		}
	}
	// Round 1: two of the same sign, one nature, 3 roosters, a power, and the 1UP.
	g.roundSignProps = []sceneProp{sign, sign}
	g.roundPeopleProps = []sceneProp{nat}
	g.roundRoosterCount = 3
	g.pw.orbsCaught = 1
	g.life.got = true
	g.commitRoundToRun()
	g.commitRoundToRun() // idempotent per round
	if len(g.run.signs) != 2 || len(g.run.nature) != 1 || g.run.roosters != 3 || len(g.run.powers) != 1 || g.run.hearts != 1 {
		t.Fatalf("unexpected run totals: %+v", g.run)
	}
	// Next round keeps run totals and can commit again.
	g.resetRound(false)
	if len(g.run.signs) != 2 || g.run.committed {
		t.Fatalf("run totals should persist across levels and reset the commit flag")
	}

	// Winning Level 7 enters Level 8 Music Sheet World composer; finishing Level 8 opens the winning finale.
	g.level = 7
	g.phase = phaseLevelTally
	g.tallyRow = 5
	g.tallyTicks = 20
	g.updateLevelTally(true)
	if g.phase != phaseComposer {
		t.Fatalf("expected phaseComposer after Level 7 tally, got phase=%v", g.phase)
	}
	g.finishLevel8()
	if g.phase != phaseFinale || !g.finaleWon {
		t.Fatalf("expected winning finale after Level 8, got phase=%v won=%v", g.phase, g.finaleWon)
	}
	if g.finaleTotal() != 2+1+3+1+1 {
		t.Fatalf("expected 8 finale items, got %d", g.finaleTotal())
	}
	// First press finishes filling, second opens the trophy room.
	for i := 0; i < 12; i++ {
		g.updateFinale(false)
	}
	g.updateFinale(true)
	if g.finaleTicks < finaleFillTicks || g.phase != phaseFinale {
		t.Fatalf("first press should complete the fill")
	}
	g.updateFinale(true)
	if g.phase != phaseAchievements {
		t.Fatalf("second press should open achievements, got %v", g.phase)
	}
	g.updateAchievements(true)
	if g.phase != phaseTrophy {
		t.Fatalf("space on achievements should open the trophy room, got %v", g.phase)
	}
	// Distinct trophies: sign (x2), nature, power, heart, roosters (x3) = 5.
	if len(g.trophies) != 5 {
		t.Fatalf("expected 5 distinct trophies, got %d", len(g.trophies))
	}
	for _, tr := range g.trophies {
		if tr.caption == "ROOSTERS" && tr.count != 3 {
			t.Fatalf("rooster trophy should count 3, got %d", tr.count)
		}
	}
	// Space skips through every trophy, then returns to the title.
	for i := 0; i < 5*40 && !g.trophiesDone(); i++ {
		g.updateTrophyRoom(true)
	}
	if !g.trophiesDone() {
		t.Fatalf("expected to reach the end of the trophy room")
	}
	g.updateTrophyRoom(true)
	if g.phase != phaseDonkeyOutro {
		t.Fatalf("expected donkey outro after trophy room, got %v", g.phase)
	}
	g.outroTicks = 132
	g.updateDonkeyOutro(false)
	if g.phase != phaseTitle {
		t.Fatalf("expected title after donkey outro, got %v", g.phase)
	}

	if spriteLevel("l3_fg_10", 1) != 3 || spriteLevel("l5_fg_02", 1) != 4 || spriteLevel("l4_fg_01", 1) != 7 {
		t.Fatalf("unexpected spriteLevel mapping")
	}

	// Verify drawTrophyBackLayer does not panic with DrawRectShader.
	off := ebiten.NewImage(worldW, worldH)
	bg := ebiten.NewImage(128, 64)
	drawTrophyBackLayer(off, bg, 10, 0.22)

	if c, r, cell := packGrid(12, 600, 300); c*r < 12 || cell <= 0 {
		t.Fatalf("packGrid failed: %d x %d cell %.1f", c, r, cell)
	}
}

func TestTrophyNamesL7RainbowAndGoatPile(t *testing.T) {
	// Every sticker across all 7 levels has a specific display name (no bare category fallback).
	for lv := 0; lv < len(levelForegroundStickers); lv++ {
		for _, key := range levelForegroundStickers[lv] {
			name := stickerDisplayName(key)
			if name == "" || name == key || name == "NATURE" || name == "OBJECT" {
				t.Fatalf("missing specific display name for L%d sticker %q (got %q)", lv+1, key, name)
			}
		}
	}

	// Final Level 7: classicFlip alone does NOT grant rainbow power; catching the L7 orb grants 15s (900 ticks).
	g := newPlayingGame()
	g.level = 7
	g.classicFlip = false
	g.coin.x, g.coin.y, g.coin.vx = pinkieBaseX, pinkieBaseY, 0
	g.coinAlpha = 1
	g.coinCaught = false
	g.updateCoin()
	if !g.classicFlip || !g.powerActive() || g.pw.ticks != 180 {
		t.Fatalf("expected classicFlip=true with 3s (180 ticks) swirl power, got flip=%v ticks=%d", g.classicFlip, g.pw.ticks)
	}
	g.spawnPowerOrb()
	px, py := g.pinkiePos()
	g.pw.orb.x, g.pw.orb.y = px, py
	g.catchOrbIfTouching()
	if g.pw.kind != powerWarp || g.pw.ticks != powerDurTicksL7 {
		t.Fatalf("expected L7 orb to grant 15s rainbow power, got kind=%d ticks=%d", g.pw.kind, g.pw.ticks)
	}

	// Defeating goats records the exact power used for the goat-pile animation.
	g.pw.kind = powerPiano
	g.defeatGoat(-1)
	g.pw.kind = powerFreeze
	g.extraGoats = append(g.extraGoats, entity{x: 600, y: 637})
	g.defeatGoat(0)
	if len(g.run.beatenGoats) != 2 || g.run.beatenGoats[0] != powerPiano || g.run.beatenGoats[1] != powerFreeze {
		t.Fatalf("expected beatenGoats=[piano freeze], got %v", g.run.beatenGoats)
	}

	if len(loadVorbisBytes("assets/audio/goatpile_killed.ogg")) == 0 ||
		len(loadVorbisBytes("assets/audio/finale_won.ogg")) == 0 ||
		len(loadVorbisBytes("assets/audio/finale_lost.ogg")) == 0 {
		t.Fatalf("expected goatpile_killed.ogg, finale_won.ogg, and finale_lost.ogg to decode")
	}

	// Finale -> goat pile -> trophy room.
	g.enterFinale(true)
	g.finaleTicks = finaleFillTicks
	g.updateFinale(true)
	if g.phase != phaseGoatPile || len(g.goatPile) != 2 {
		t.Fatalf("expected phaseGoatPile with 2 goats, got phase=%v len=%d", g.phase, len(g.goatPile))
	}
	for i := 0; i < 20; i++ {
		g.updateGoatPile(false)
	}
	if g.goatPileVoiced {
		t.Fatalf("expected goatPileVoiced to wait for 48-tick echo after last goat lands")
	}
	for i := 0; i < 120; i++ {
		g.updateGoatPile(false)
	}
	if !g.goatPileVoiced {
		t.Fatalf("expected goatPileVoiced=true after landing + 48-tick echo tail")
	}
	g.updateGoatPile(true)
	if g.phase != phaseAchievements {
		t.Fatalf("expected phaseAchievements after skipping goat pile, got %v", g.phase)
	}
	g.updateAchievements(true)
	if g.phase != phaseTrophy {
		t.Fatalf("expected phaseTrophy after achievements, got %v", g.phase)
	}
}

func TestHitResumesLevelClock(t *testing.T) {
	g := newPlayingGame()
	g.lives = 3
	g.seconds = 17
	g.frames = 17*60 + 23
	g.roundSigns = 2
	g.hater = newHater(0)
	g.hater.x = pinkieBaseX
	g.hater.y = pinkieBaseY
	g.checkHaterCollision()
	if g.phase != phaseHit {
		t.Fatalf("expected phaseHit, got %v", g.phase)
	}
	for i := 0; i < transitionTick+5 && g.phase == phaseHit; i++ {
		g.updateHit()
	}
	if g.phase != phasePlaying || g.lives != 2 {
		t.Fatalf("expected playing with 2 lives, got phase=%v lives=%d", g.phase, g.lives)
	}
	if g.seconds != 17 || g.frames != 17*60+23 || g.roundSigns != 2 {
		t.Fatalf("expected clock & round progress preserved, got seconds=%d frames=%d signs=%d", g.seconds, g.frames, g.roundSigns)
	}
	if g.hater.x < 1600 {
		t.Fatalf("expected goat respawned offscreen, got x=%v", g.hater.x)
	}
}

func TestLevelClearAdvancesLevel(t *testing.T) {
	g := newPlayingGame()
	for i := 0; i < levelSeconds*60; i++ {
		g.frames++
		if g.advanceClock() {
			break
		}
	}
	if g.phase != phaseLevelClear {
		t.Fatalf("expected phaseLevelClear, got %v", g.phase)
	}
	for i := 0; i < levelClearTicks+5 && g.phase == phaseLevelClear; i++ {
		g.updateLevelClear()
	}
	if g.phase != phaseLevelTally {
		t.Fatalf("expected phaseLevelTally after level clear, got phase=%v level=%d", g.phase, g.level)
	}
	// Tally waits at least 12 ticks before accepting Space/Click/Enter;
	// first press skips straight to summary (row 5), second advances to next level.
	for i := 0; i < 12; i++ {
		g.updateLevelTally(false)
	}
	g.updateLevelTally(true)
	if g.phase != phaseLevelTally || g.tallyRow != 5 {
		t.Fatalf("expected skip to tally summary (row 5), got phase=%v row=%d", g.phase, g.tallyRow)
	}
	g.updateLevelTally(true)
	if g.phase != phaseIntro || g.level != 2 || g.phaseTimer != miniTutDurTicks {
		t.Fatalf("expected level 2 mini-tutorial intro after L1 tally confirm, got phase=%v level=%d timer=%d", g.phase, g.level, g.phaseTimer)
	}
}

func TestStickerShootingGoldenComboAndTally(t *testing.T) {
	// Triangular scoring: 0, 1, 3, 6, 10
	wants := []int{0, 1, 3, 6, 10}
	for n, want := range wants {
		if got := collectionPoints(n); got != want {
			t.Fatalf("collectionPoints(%d) = %d, want %d", n, got, want)
		}
	}

	g := newPlayingGame()
	unhideAll(g)
	props := worldParallax.props[0]
	// Verify visually-checked character/face sticker (l1_fg_03) is classified as NATURE (propPerson), not propObject.
	foundFace := false
	for _, p := range props {
		if p.spriteName == "l1_fg_03" {
			foundFace = true
			if p.kind != propPerson {
				t.Fatalf("expected l1_fg_03 (kid face) to be classified as propPerson (NATURE), got %v", p.kind)
			}
		}
	}
	if !foundFace {
		t.Fatalf("expected l1_fg_03 in L1 props")
	}

	// Golden 2-key objects are disabled on Level 1, and unlock from Level 2 onward after a rooster hit.
	if g.enableNextGoldenSticker() {
		t.Fatalf("expected Level 1 to block golden 2-key stickers")
	}
	g.level = 2
	props = worldParallax.props[1]
	g.initLevelStickers()
	unhideAll(g)
	for i := range g.stickers {
		if g.stickers[i].isGolden {
			t.Fatalf("expected no golden objects enabled before first rooster hit (idx=%d)", i)
		}
	}
	if !g.enableNextGoldenSticker() {
		t.Fatalf("expected enableNextGoldenSticker to unlock a golden object on Level 2")
	}

	// Find one normal sign and the newly unlocked golden 2-letter object.
	signIdx, goldIdx := -1, -1
	for i, p := range props {
		if p.kind == propSign && signIdx < 0 {
			signIdx = i
		}
		if g.stickers[i].isGolden {
			goldIdx = i
		}
	}
	if signIdx < 0 || goldIdx < 0 {
		t.Fatalf("expected both sign (%d) and golden object (%d) in L1", signIdx, goldIdx)
	}

	// Move sign into [worldW/3, 2*worldW/3] trigger zone and verify flip-up.
	targetSX := g.stickers[signIdx].flipTriggerX - 10
	g.groundOffset = (props[signIdx].x - (targetSX + 180)) / layer9PropSpeed
	g.updateStickers()
	if !g.stickers[signIdx].flipped {
		t.Fatalf("expected sign sticker to flip up at sx=%.1f (trigger=%.1f)", targetSX, g.stickers[signIdx].flipTriggerX)
	}
	// Tally "SEEN" counts only stickers that actually flipped up on screen (not the whole level deck).
	if s, n, o := g.seenCategoryCounts(); s < 1 || s+n+o > 6 {
		t.Fatalf("expected seen counts limited to on-screen flips, got signs=%d nature=%d objects=%d", s, n, o)
	}

	// Shoot the sign with its assigned letter -> knocks down with spin, increments roundSigns, emits "ping".
	g.events = g.events[:0]
	signKey := g.stickers[signIdx].combo[0]
	if !g.tryShootSticker(signKey) {
		t.Fatalf("expected tryShootSticker(%q) to hit sign", signKey)
	}
	if !g.stickers[signIdx].knocked || g.roundSigns != 1 || len(g.roundSignProps) != 1 {
		t.Fatalf("expected knocked=true roundSigns=1 len=1, got knocked=%v signs=%d props=%d", g.stickers[signIdx].knocked, g.roundSigns, len(g.roundSignProps))
	}
	if len(g.events) == 0 || g.events[0] != "ping_0_"+string(byte('0'+letterScaleDegree(signKey))) {
		t.Fatalf("expected sign scale-tone ping event, got %v", g.events)
	}

	// Move golden object into view and flip it up; require BOTH letters in order.
	g.stickers[goldIdx].flipped = true
	g.stickers[goldIdx].knocked = false
	g.stickers[goldIdx].comboHit = 0
	g.groundOffset = (props[goldIdx].x - (600 + 180)) / layer9PropSpeed
	c1, c2 := g.stickers[goldIdx].combo[0], g.stickers[goldIdx].combo[1]

	// First wrong order should not complete it.
	g.events = g.events[:0]
	if g.tryShootSticker(c2) && g.stickers[goldIdx].knocked {
		t.Fatalf("golden object should not knock down on second letter alone")
	}
	// First correct letter advances comboHit to 1 and emits "ping".
	g.events = g.events[:0]
	if !g.tryShootSticker(c1) {
		t.Fatalf("expected golden first letter %q to register", c1)
	}
	if g.stickers[goldIdx].comboHit != 1 || g.stickers[goldIdx].knocked {
		t.Fatalf("expected comboHit=1 knocked=false, got hit=%d knocked=%v", g.stickers[goldIdx].comboHit, g.stickers[goldIdx].knocked)
	}
	// Second correct letter completes combo, knocks down, sets roundGolden, emits "ping_gold".
	g.events = g.events[:0]
	if !g.tryShootSticker(c2) {
		t.Fatalf("expected golden second letter %q to complete combo", c2)
	}
	if !g.stickers[goldIdx].knocked || !g.roundGolden || g.roundGoldenCount != 1 || len(g.roundGoldenProps) != 1 {
		t.Fatalf("expected golden knocked=true count=1 len=1, got knocked=%v count=%d len=%d", g.stickers[goldIdx].knocked, g.roundGoldenCount, len(g.roundGoldenProps))
	}
	if len(g.events) == 0 || !strings.HasPrefix(g.events[0], "ping_gold_") {
		t.Fatalf("expected ping_gold_<d1>_<d2> event, got %v", g.events)
	}

	// Verify tally scoring & idempotency: 1 sign (1) + 0 nature (0) + 0 objects (0) + 1 golden (5) = 6.
	bonus := g.applyRoundStickerScore()
	if bonus != 6 || g.score != 6 {
		t.Fatalf("expected bonus=6 score=6, got bonus=%d score=%d", bonus, g.score)
	}
	g.applyRoundStickerScore()
	if g.score != 6 {
		t.Fatalf("expected idempotent applyRoundStickerScore(), got score=%d", g.score)
	}
}

func TestMotionIsMonotonicAt60Hz(t *testing.T) {
	g := newPlayingGame()
	prevX := g.hater.x
	for i := 0; i < 6; i++ {
		g.updateHater()
		if g.hater.x >= prevX {
			t.Fatalf("frame %d moved backward/stalled: prev=%v curr=%v", i, prevX, g.hater.x)
		}
		prevX = g.hater.x
	}
}

func TestRoosterDynamicFlightAcrossLevels(t *testing.T) {
	// L1: bobs vertically within catchable jump range [300, 520].
	g := newPlayingGame()
	g.level = 1
	minY, maxY := 9999.0, -9999.0
	for i := 0; i < 180; i++ {
		g.frames++
		g.updateCoin()
		if g.coin.y < minY {
			minY = g.coin.y
		}
		if g.coin.y > maxY {
			maxY = g.coin.y
		}
		if g.coin.y < 190 || g.coin.y > 525 {
			t.Fatalf("L1 rooster y=%v out of vertical range [190,525]", g.coin.y)
		}
	}
	if maxY-minY < 40 {
		t.Fatalf("L1 expected vertical bob >= 40px, got %.1f", maxY-minY)
	}

	// L4 (Ragtime): loop-de-loop stays catchable and exhibits horizontal reversal.
	g = newPlayingGame()
	g.level = 4
	g.coinBaseX = 1100
	sawRightward := false
	prevX := g.coin.x
	for i := 0; i < 120; i++ {
		g.frames++
		g.updateCoin()
		if i > 2 && g.coin.x > prevX {
			sawRightward = true
		}
		prevX = g.coin.x
		if g.coin.y < 190 || g.coin.y > 525 {
			t.Fatalf("L4 rooster y=%v out of vertical range [190,525]", g.coin.y)
		}
	}
	if !sawRightward {
		t.Fatalf("L4 loop-de-loop expected temporary rightward swing during loop")
	}

	// L7 (Original finale): vanishes (alpha==0), triggers warp flourish, and reappears (alpha==1).
	g = newPlayingGame()
	g.level = 7
	g.coinBaseX = 1400
	sawVanish, sawWarp, sawReappear := false, false, false
	for i := 0; i < 140; i++ {
		g.frames++
		g.updateCoin()
		if g.coinAlpha == 0 {
			sawVanish = true
		}
		if g.coinWarpTicks > 0 {
			sawWarp = true
		}
		if sawVanish && g.coinAlpha >= 0.99 {
			sawReappear = true
		}
	}
	if !sawVanish || !sawWarp || !sawReappear {
		t.Fatalf("L7 psychedelic warp incomplete: vanish=%v warp=%v reappear=%v", sawVanish, sawWarp, sawReappear)
	}
}

func TestCountdownEventsFireLastFiveSeconds(t *testing.T) {
	g := newPlayingGame()
	g.seconds = 24
	got := []string{}
	for sec := 0; sec < 5; sec++ {
		g.events = g.events[:0]
		g.frames = (sec + 1) * 60
		g.advanceClock()
		got = append(got, g.events...)
	}
	want := []string{"countdown_5", "countdown_4", "countdown_3", "countdown_2", "countdown_1"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("event[%d] expected %s, got %s", i, want[i], got[i])
		}
	}
	bank := buildCountdownBank()
	for i, pcm := range bank {
		if len(pcm) == 0 {
			t.Fatalf("countdown tone %d is empty", i)
		}
	}
}

func TestGoatBehaviorsAndFinalLevelClassicFlip(t *testing.T) {
	// L2 triggers windup -> charge with audio cues.
	g := newPlayingGame()
	g.level = 2
	g.goatPassCount = 1 // next pass (2) triggers windup -> charge
	g.hater.x = 900
	sawWindup, sawCharge := false, false
	for i := 0; i < 60; i++ {
		g.events = g.events[:0]
		g.updateHater()
		for _, ev := range g.events {
			if ev == "goat_windup" {
				sawWindup = true
			}
			if ev == "goat_charge" {
				sawCharge = true
			}
		}
	}
	if !sawWindup || !sawCharge {
		t.Fatalf("expected goat windup and charge on L2, got windup=%v charge=%v", sawWindup, sawCharge)
	}

	// L4 triggers goat hop.
	g = newPlayingGame()
	g.level = 4
	g.goatPassCount = 2 // next pass (3 % 3 == 0) triggers hop
	g.hater.x = 900
	g.updateHater()
	if g.goatMode != goatHop || g.hater.vy >= 0 {
		t.Fatalf("expected L4 goat hop, got mode=%v vy=%v", g.goatMode, g.hater.vy)
	}

	// Final Level 7: 60s duration, rooster hit toggles classicFlip and grows goat on return to modern.
	g = newPlayingGame()
	g.level = 7
	if g.levelDuration() != 60 {
		t.Fatalf("expected final level 7 duration 60s, got %d", g.levelDuration())
	}
	// First rooster hit -> classicFlip = true, goatScale unchanged (1.0).
	g.coin.x = pinkieBaseX
	g.coin.y = pinkieBaseY
	g.coin.vx = 0
	g.updateCoin()
	if !g.classicFlip || g.goatScale != 1.0 {
		t.Fatalf("expected classicFlip=true goatScale=1.0, got flip=%v scale=%v", g.classicFlip, g.goatScale)
	}
	// Second rooster hit (after 12s minimum classic time) -> returns to modern psychedelic & goat grows!
	g.classicMinTicks = 0
	g.respawnCoin(g.points)
	g.coin.x = pinkieBaseX
	g.coin.y = pinkieBaseY
	g.coin.vx = 0
	g.updateCoin()
	if g.classicFlip || g.goatScale <= 1.0 {
		t.Fatalf("expected return to modern (flip=false) with larger goatScale > 1.0, got flip=%v scale=%v", g.classicFlip, g.goatScale)
	}
}

func TestLevel7GiantBottomGoatDonksOutAndPowerDrains(t *testing.T) {
	g := newPlayingGame()
	g.level = 7
	g.lives = startingLives
	g.classicFlip = false
	g.coin.x, g.coin.y, g.coin.vx = pinkieBaseX, pinkieBaseY, 0
	g.coinAlpha = 1
	g.coinCaught = false
	g.updateCoin()
	if !g.classicFlip || g.pw.ticks != 180 {
		t.Fatalf("expected classicFlip=true with 180 ticks, got flip=%v ticks=%d", g.classicFlip, g.pw.ticks)
	}
	if g.hater.x < 1150 {
		t.Fatalf("expected giant bottom goat spawned safely ahead offscreen (>=1150), got x=%.1f", g.hater.x)
	}

	// Power MUST drain naturally down to 0 during classicFlip (no infinite 60-tick clamp).
	g.pw.orb.active = false
	g.pw.extraOrbs = nil
	g.pw.nextOrb = len(g.pw.orbTimes)
	for i := 0; i < 180; i++ {
		g.hater.x = 1800
		g.extraGoats = nil
		g.pw.classicCd = 0
		g.updatePowers()
	}
	if g.pw.ticks != 0 {
		t.Fatalf("expected classicFlip power to drain to 0 after 180 ticks, got %d", g.pw.ticks)
	}

	// While Rainbow Power is active in classicFlip, floating extraGoats ARE auto-zapped,
	// but the Giant Bottom Goat (g.hater) is IMMUNE to auto-zap.
	g.pw.kind = powerWarp
	g.pw.ticks = powerDurTicksL7
	px, py := g.pinkiePos()
	g.hater.x, g.hater.y = px+180, 637
	g.extraGoats = []entity{{x: px + 180, y: 420, vx: -200, ch: 0, midi: 69, vel: 100, dur: 30}}
	g.updatePowers()
	if len(g.extraGoats) != 0 {
		t.Fatalf("expected floating orchestra goat auto-zapped, remaining=%d", len(g.extraGoats))
	}
	if g.hater.x != px+180 {
		t.Fatalf("expected giant bottom goat immune to auto-zap, moved to x=%.1f", g.hater.x)
	}

	// Colliding with the Giant Bottom Goat donks Donkey out of the orchestra,
	// strips power, keeps all lives, emits classic_bong, clears extraGoats, and grows goatScale.
	g.extraGoats = []entity{{x: 900, y: 500}}
	g.events = g.events[:0]
	prevScale := g.goatScale
	g.hater.x, g.hater.y = px, py
	g.checkHaterCollision()
	if g.classicFlip || g.pw.ticks != 0 {
		t.Fatalf("expected donkOutOfClassic to exit classicFlip and clear power, flip=%v ticks=%d", g.classicFlip, g.pw.ticks)
	}
	if g.lives != startingLives {
		t.Fatalf("expected no life lost when donked out of classic orchestra, lives=%d want=%d", g.lives, startingLives)
	}
	if len(g.extraGoats) != 0 || g.hater.x <= 1000 || g.donkBannerTicks <= 0 || g.goatScale <= prevScale {
		t.Fatalf("expected extras cleared, hater respawned (>1000), banner>0, scale grown: extras=%d hx=%.1f banner=%d scale=%.2f",
			len(g.extraGoats), g.hater.x, g.donkBannerTicks, g.goatScale)
	}
	sawBong := false
	for _, ev := range g.events {
		if ev == "classic_bong" {
			sawBong = true
		}
	}
	if !sawBong {
		t.Fatalf("expected classic_bong event on donkOutOfClassic, got %v", g.events)
	}
}

func TestFinalLevelRoosterVariesAndStaysVisibleInCatchZone(t *testing.T) {
	// Fly several full L7 passes; the rooster must never be invisible inside the catch zone.
	paths := make([][]float64, 0, 4)
	for pass := 0; pass < 4; pass++ {
		g := newPlayingGame()
		g.level = 7
		g.respawnCoin(0)
		ys := []float64{}
		for i := 0; i < 600 && g.coin.x > -300; i++ {
			g.frames++
			g.updateCoin()
			if g.coinCaught {
				break
			}
			if inCatchZone(g.coin.x) && g.coinAlpha < 0.35 && g.coin.x < pinkieBaseX+300 {
				t.Fatalf("pass %d: rooster invisible (alpha=%.2f) in catch zone at x=%.1f", pass, g.coinAlpha, g.coin.x)
			}
			if i%10 == 0 {
				ys = append(ys, g.coin.y)
			}
		}
		paths = append(paths, ys)
	}
	// At least two passes must differ meaningfully in their vertical trajectory.
	differs := false
	for p := 1; p < len(paths) && !differs; p++ {
		n := len(paths[0])
		if len(paths[p]) < n {
			n = len(paths[p])
		}
		for i := 0; i < n; i++ {
			if math.Abs(paths[0][i]-paths[p][i]) > 25 {
				differs = true
				break
			}
		}
	}
	if !differs {
		t.Fatalf("expected randomized L7 rooster paths across passes, all were identical")
	}
}

func TestDoubleJumpAndLevelSpeedScaling(t *testing.T) {
	g := newPlayingGame()
	g.level = 1
	if g.levelSpeedScale() != 1.0 {
		t.Fatalf("L1 speed scale expected 1.0, got %v", g.levelSpeedScale())
	}
	g.level = 2
	if g.levelSpeedScale() < 1.059 || g.levelSpeedScale() > 1.061 {
		t.Fatalf("L2 speed scale expected 1.06, got %v", g.levelSpeedScale())
	}
	g.level = 3
	if g.levelSpeedScale() < 1.123 || g.levelSpeedScale() > 1.124 {
		t.Fatalf("L3 speed scale expected 1.1236, got %v", g.levelSpeedScale())
	}

	// Verify pitch-shifted double-jump tone builds cleanly.
	rawJump := loadVorbisBytes("assets/audio/toons_jump.ogg")
	hiJump := pitchShiftPCM(rawJump, 1.28)
	if len(hiJump) == 0 || len(hiJump) >= len(rawJump) {
		t.Fatalf("expected shorter higher-pitched PCM, got len=%d (orig %d)", len(hiJump), len(rawJump))
	}
}

func TestTongueWaggleOnlyOnCelebrateL1IntroAndL7Hint(t *testing.T) {
	// 1. L1-L7 pickPinkieFrame: jumping alone stays on dashFrame; celebrateTicks selects jumpFrame.
	g := newPlayingGame()
	g.assets = loadAssets()
	g.groundOffset = 0
	g.pinkie.y = -80
	g.celebrateTicks = 0
	g.frames = 4 // jumpFrame(frames*2) => index 1 (Min.X=106); dashFrame(0) => index 0 (Min.X=0)
	if f := g.pickPinkieFrame(); f == nil || f.Bounds().Min.X != 0 {
		t.Fatalf("expected L1 jumping with celebrateTicks=0 to use dashFrame(0), got %v", f.Bounds())
	}
	g.celebrateTicks = 24
	if f := g.pickPinkieFrame(); f == nil || f.Bounds().Min.X != dashFrameW {
		t.Fatalf("expected L1 celebrateTicks>0 to use jumpFrame(1), got %v", f.Bounds())
	}

	// 2. Level 1 spotlight intro runs l1IntroDurTicks (440), emits beeps at [320 360 400], enters phasePlaying.
	g = newGame()
	g.level = 1
	g.phase = phaseIntro
	g.phaseTimer = l1IntroDurTicks
	var beepTicks []int
	var beepNames []string
	for f := 0; f < l1IntroDurTicks; f++ {
		if err := g.Update(); err != nil {
			t.Fatalf("Update failed at frame %d: %v", f, err)
		}
		for _, ev := range g.events {
			if ev == "l8_beep_low" || ev == "l8_beep_hi" {
				beepTicks = append(beepTicks, f)
				beepNames = append(beepNames, ev)
			}
		}
	}
	if g.phase != phasePlaying {
		t.Fatalf("expected phasePlaying after l1IntroDurTicks, got %v", g.phase)
	}
	if len(beepNames) != 3 || beepNames[0] != "l8_beep_low" || beepNames[1] != "l8_beep_low" || beepNames[2] != "l8_beep_hi" {
		t.Fatalf("expected [l8_beep_low l8_beep_low l8_beep_hi], got %v", beepNames)
	}
	if beepTicks[0] != 320 || beepTicks[1] != 360 || beepTicks[2] != 400 {
		t.Fatalf("expected beep ticks [320 360 400], got %v", beepTicks)
	}

	// 3. Level 7 sets l7HintTicks=300, decrements in updatePlaying, clears on classicFlip.
	g = newPlayingGame()
	g.level = 7
	g.resetRound(false)
	if g.l7HintTicks != 300 {
		t.Fatalf("expected l7HintTicks=300 on L7 start, got %d", g.l7HintTicks)
	}
	g.updatePlaying()
	if g.l7HintTicks != 299 {
		t.Fatalf("expected l7HintTicks to decrement to 299, got %d", g.l7HintTicks)
	}
	g.classicFlip = true
	g.updatePlaying()
	if g.l7HintTicks != 0 {
		t.Fatalf("expected l7HintTicks=0 after classicFlip, got %d", g.l7HintTicks)
	}
}

func TestTrophyRoomSpeedModesAndReset(t *testing.T) {
	g := newGame()
	g.run.hearts = 1
	g.run.roosters = 1
	g.l8Composition = chamber.Composition{
		TotalTicks: 240,
		Events: []chamber.RecordedEvent{
			{Tick: 10, Inst: chamber.InstViolin, Midi: 69, Vel: 90, DurTicks: 24},
		},
	}
	g.enterTrophyRoom()
	if g.trophyToggleSpeed != 1.0 || g.trophyAudioSpeed != 1.0 {
		t.Fatalf("expected initial 1.0 speed, got toggle=%v audio=%v", g.trophyToggleSpeed, g.trophyAudioSpeed)
	}
	g.cycleTrophySpeed()
	if g.trophyToggleSpeed != 2.0 {
		t.Fatalf("expected 2x toggle, got %v", g.trophyToggleSpeed)
	}
	g.updateTrophyRoom(false)
	if g.trophyTicks != 2 {
		t.Fatalf("expected trophyTicks=2 at 2x, got %d", g.trophyTicks)
	}
	if math.Abs(g.trophyVoiceSpeed-1.2) > 1e-6 {
		t.Fatalf("expected 1.2x voice speed at 2x, got %.4f", g.trophyVoiceSpeed)
	}
	if math.Abs(g.trophyAudioSpeed-trophyAudioRate(2.0)) > 1e-6 {
		t.Fatalf("expected log audio speed %.4f, got %.4f", trophyAudioRate(2.0), g.trophyAudioSpeed)
	}
	g.cycleTrophySpeed() // 4x
	g.cycleTrophySpeed() // 8x
	if g.trophyToggleSpeed != 8.0 {
		t.Fatalf("expected 8x toggle, got %v", g.trophyToggleSpeed)
	}
	g.updateTrophyRoom(false)
	if g.trophyTicks != 10 {
		t.Fatalf("expected trophyTicks=10 after +8x frame, got %d", g.trophyTicks)
	}
	if math.Abs(g.trophyVoiceSpeed-1.6) > 1e-6 {
		t.Fatalf("expected 1.6x voice speed at 8x, got %.4f", g.trophyVoiceSpeed)
	}
	g.cycleTrophySpeed() // 16x
	g.cycleTrophySpeed() // 32x
	g.cycleTrophySpeed() // 64x
	if g.trophyToggleSpeed != 64.0 {
		t.Fatalf("expected 64x toggle, got %v", g.trophyToggleSpeed)
	}
	startReplay := g.l8ReplayTick
	g.updateTrophyRoom(false)
	if g.l8ReplayTick-startReplay != 2 {
		t.Fatalf("expected L8 replay to advance +2 ticks at 64x (2.0x audio), got +%d", g.l8ReplayTick-startReplay)
	}
	if math.Abs(g.trophyVoiceSpeed-2.5) > 1e-6 {
		t.Fatalf("expected 2.5x voice rate at 64x zoom, got %v", g.trophyVoiceSpeed)
	}
	if math.Abs(g.trophyAudioSpeed-2.0) > 1e-6 {
		t.Fatalf("expected 2.0x max audio rate at 64x, got %v", g.trophyAudioSpeed)
	}
	g.cycleTrophySpeed() // 128x
	if g.trophyToggleSpeed != 128.0 {
		t.Fatalf("expected 128x toggle, got %v", g.trophyToggleSpeed)
	}
	g.updateTrophyRoom(false)
	if math.Abs(g.trophyVoiceSpeed-3.0) > 1e-6 {
		t.Fatalf("expected 3.0x voice rate at 128x zoom, got %v", g.trophyVoiceSpeed)
	}
	if math.Abs(g.trophyAudioSpeed-2.0) > 1e-6 {
		t.Fatalf("expected 2.0x max music rate at 128x zoom, got %v", g.trophyAudioSpeed)
	}
	g.cycleTrophySpeed()
	if g.trophyToggleSpeed != 1.0 {
		t.Fatalf("expected wrap to 1x, got %v", g.trophyToggleSpeed)
	}
	// Reset on pauseTrophyAudio.
	g.cycleTrophySpeed()
	g.pauseTrophyAudio()
	if g.trophyToggleSpeed != 1.0 || g.trophyAudioSpeed != 1.0 || g.trophyVoiceSpeed != 1.0 {
		t.Fatalf("expected resetTrophySpeed on pause, got toggle=%v audio=%v vo=%v", g.trophyToggleSpeed, g.trophyAudioSpeed, g.trophyVoiceSpeed)
	}
	// Reset on completing all trophies.
	g.enterTrophyRoom()
	g.trophyToggleSpeed = 16.0
	g.trophyIdx = len(g.trophies) - 1
	g.trophyTicks = trophyShowTicks - 5
	g.updateTrophyRoom(false)
	if !g.trophiesDone() || g.trophyToggleSpeed != 1.0 || g.trophyAudioSpeed != 1.0 {
		t.Fatalf("expected reset on trophiesDone, done=%v toggle=%v audio=%v", g.trophiesDone(), g.trophyToggleSpeed, g.trophyAudioSpeed)
	}
}

func TestDrawPowerMeterNoPanicAtLargeTime(t *testing.T) {
	// Verify posMod stays strictly in [0, 7) even at huge negative arguments (repro for t > 29.16s crash).
	for _, x := range []float64{-0.001, -1.5, -70.0, -7000.3, -1e6, 0, 12.4} {
		v := posMod(x, 7.0)
		if v < 0 || v >= 7.0 {
			t.Fatalf("posMod(%.3f, 7) = %.6f outside [0, 7)", x, v)
		}
	}
	for _, f := range []int{0, 1800, 10000, 100000} {
		tSec := float64(f) * stepSec
		for u := 0.0; u <= 1.0; u += 0.25 {
			idx := posMod(u*6.0-tSec*2.4, 7.0)
			i0 := int(idx) % 7
			if i0 < 0 || i0 >= 7 {
				t.Fatalf("rainbow hue index out of range at frames=%d u=%.2f: %d", f, u, i0)
			}
		}
	}
}

func TestProgressiveUnlocksL1L2L3(t *testing.T) {
	g := newPlayingGame()
	g.level = 1
	g.initLevelStickers()
	if g.enableNextGoldenSticker() {
		t.Fatalf("L1 must not unlock double-key golden stickers")
	}
	g.seconds = g.life.spawnAt
	g.updateLifeToken()
	if g.life.active {
		t.Fatalf("L1 must not spawn triple-key extra-life heart")
	}

	g.level = 2
	g.initLevelStickers()
	if !g.enableNextGoldenSticker() {
		t.Fatalf("L2 should unlock double-key golden stickers")
	}
	g.updateLifeToken()
	if g.life.active {
		t.Fatalf("L2 must not spawn triple-key extra-life heart")
	}

	g.level = 3
	g.updateLifeToken()
	if !g.life.active {
		t.Fatalf("L3 should spawn triple-key extra-life heart at spawnAt=%d", g.life.spawnAt)
	}
}

func TestLevel456ThemeMechanics(t *testing.T) {
	// L4: Piano-Key Springboard bounces Donkey, sets 2x spotlight, emits l4_rag_spring.
	g4 := newPlayingGame()
	g4.level = 4
	g4.resetLevelThemes()
	px, _ := g4.pinkiePos()
	g4.theme.springboards = []l4Springboard{{x: px}}
	g4.pinkie.y = 0
	g4.pinkie.vy = 0
	baseVal := g4.roosterValue()
	g4.updateLevelThemes(false)
	if g4.pinkie.vy > -750 || g4.theme.spotlightTicks <= 0 {
		t.Fatalf("expected L4 springboard launch & spotlight, vy=%.1f spot=%d", g4.pinkie.vy, g4.theme.spotlightTicks)
	}
	if g4.roosterValue() != baseVal*2 {
		t.Fatalf("expected L4 spotlight to double roosterValue (%d -> %d), got %d", baseVal, baseVal*2, g4.roosterValue())
	}

	// L5: Zen Bell freezes all world time (clock, goats, roosters), then activates Zen Focus slow-mo.
	g5 := newPlayingGame()
	g5.level = 5
	g5.resetLevelThemes()
	px5, py5 := g5.pinkiePos()
	g5.theme.bell = l5ZenBell{active: true, x: px5, y: py5, baseY: py5}
	g5.updateLevelThemes(false)
	if g5.theme.meditateTicks != 200 {
		t.Fatalf("expected L5 Zen Bell to set meditateTicks=200, got %d", g5.theme.meditateTicks)
	}
	sec0, hx0, cx0 := g5.seconds, g5.hater.x, g5.coin.x
	for i := 0; i < 200; i++ {
		g5.updatePlaying()
	}
	if g5.seconds != sec0 || g5.hater.x != hx0 || g5.coin.x != cx0 {
		t.Fatalf("expected world frozen during L5 meditation: sec %d->%d hx %.1f->%.1f cx %.1f->%.1f",
			sec0, g5.seconds, hx0, g5.hater.x, cx0, g5.coin.x)
	}
	if g5.theme.zenFocusTicks <= 0 || g5.themeGoatSpeedMult() >= 1.0 {
		t.Fatalf("expected L5 Zen Focus slow-mo after meditation, ticks=%d mult=%.2f", g5.theme.zenFocusTicks, g5.themeGoatSpeedMult())
	}

	// L6: Ski-Jump Ramp launches Donkey + Big Air bonus on landing; cliff fall triggers takeHit().
	g6 := newPlayingGame()
	g6.level = 6
	g6.resetLevelThemes()
	px6, _ := g6.pinkiePos()
	g6.theme.cliffs = []l6Cliff{{x: px6 - 135, rampW: 156, rampH: 62, gapW: 255, hasRamp: true}}
	g6.pinkie.y = -45
	g6.updateLevelThemes(false)
	if g6.pinkie.vy > -700 || !g6.theme.bigAirActive {
		t.Fatalf("expected L6 ski jump launch & bigAirActive, vy=%.1f bigAir=%v", g6.pinkie.vy, g6.theme.bigAirActive)
	}
	// Landing past the chasm awards BIG AIR +50.
	g6.score = 0
	g6.theme.cliffs[0].x = px6 - 460
	g6.pinkie.y = 0
	g6.pinkie.vy = 0
	g6.updateLevelThemes(false)
	if g6.score != 50 {
		t.Fatalf("expected L6 BIG AIR +50 on landing past cliff, got score=%d", g6.score)
	}

	// Walking straight into open cliff gap drops Donkey and calls takeHit().
	g6b := newPlayingGame()
	g6b.level = 6
	g6b.lives = startingLives
	g6b.resetLevelThemes()
	px6b, _ := g6b.pinkiePos()
	g6b.theme.cliffs = []l6Cliff{{x: px6b - 220, rampW: 156, rampH: 62, gapW: 255, hasRamp: true}}
	g6b.pinkie.y = 0
	g6b.updateLevelThemes(false)
	if !g6b.theme.cliffFalling {
		t.Fatalf("expected cliffFalling=true when stepping into open alpine chasm")
	}
	for i := 0; i < 40 && g6b.phase == phasePlaying; i++ {
		g6b.updateLevelThemes(false)
	}
	if g6b.phase != phaseHit || g6b.lives != startingLives-1 {
		t.Fatalf("expected cliff fall to trigger takeHit, phase=%v lives=%d", g6b.phase, g6b.lives)
	}
}

func TestL6SkiJumpLaunchClearsChasmPowersUpAndYodelCubes(t *testing.T) {
	g := newPlayingGame()
	g.level = 6
	g.lives = startingLives
	g.jumpHeld = false
	g.resetLevelThemes()
	g.resetPowers()
	g.pw.ticks = 0
	px, _ := g.pinkiePos()
	g.theme.cliffs = []l6Cliff{{x: px + 40, rampW: 156, rampH: 62, gapW: 255, hasRamp: true}}
	g.hater.x = worldW + 800 // keep main goat clear for the chasm test

	launched := false
	poweredOnLaunch := false
	sawNoCut := false
	bonusAwarded := false
	for i := 0; i < 260; i++ {
		g.updatePlaying()
		if len(g.theme.cliffs) > 0 && g.theme.cliffs[0].launched && !launched {
			launched = true
			if g.pw.kind == powerFreeze && g.pw.ticks >= g.powerDuration()-1 {
				poweredOnLaunch = true
			}
			if g.theme.noJumpCut && g.theme.bigAirActive {
				sawNoCut = true
			}
		}
		if len(g.theme.cliffs) > 0 && g.theme.cliffs[0].bonusAwarded {
			bonusAwarded = true
			break
		}
		if g.phase != phasePlaying {
			t.Fatalf("tick %d: expected Donkey to clear chasm without hit, got phase=%v y=%.1f vy=%.1f cliffFalling=%v",
				i, g.phase, g.pinkie.y, g.pinkie.vy, g.theme.cliffFalling)
		}
	}
	if !launched || !poweredOnLaunch || !sawNoCut {
		t.Fatalf("expected ramp launch=%v poweredOnLaunch=%v sawNoCut=%v", launched, poweredOnLaunch, sawNoCut)
	}
	if g.lives != startingLives || !bonusAwarded {
		t.Fatalf("expected lives=%d bonusAwarded=true, got lives=%d bonusAwarded=%v", startingLives, g.lives, bonusAwarded)
	}

	// Even with power drained to 0, sweeping a goat during bigAirActive yodel-cubes it without hurting Donkey!
	g2 := newPlayingGame()
	g2.level = 6
	g2.lives = startingLives
	g2.resetLevelThemes()
	g2.pw.ticks = 0
	g2.theme.bigAirActive = true
	g2.pinkie.y = -40
	px2, py2 := g2.pinkiePos()
	g2.hater.x = px2 + 30
	g2.hater.y = py2 + 20
	g2.pw.fx = nil
	g2.updateLevelThemes(false)
	if g2.lives != startingLives || len(g2.pw.fx) == 0 || g2.pw.fx[0].kind != powerFreeze {
		t.Fatalf("expected ski-jump bigAirActive to yodel-cube goat with 0 power, lives=%d fx=%+v", g2.lives, g2.pw.fx)
	}
}

func TestL6ApexSuperDoubleJumpOnlyOnLevel6(t *testing.T) {
	// Apex window detection: true ONLY on Level 6 at jump apex.
	g := newPlayingGame()
	g.level = 6
	g.phase = phasePlaying
	g.jumpsUsed = 1
	g.pinkie.y = -190
	g.pinkie.vy = 20
	if !g.isL6ApexWindow() {
		t.Fatalf("expected isL6ApexWindow=true at apex on Level 6")
	}
	g.level = 5
	if g.isL6ApexWindow() {
		t.Fatalf("expected isL6ApexWindow=false on Level 5")
	}
	g.level = 7
	if g.isL6ApexWindow() {
		t.Fatalf("expected isL6ApexWindow=false on Level 7")
	}

	// Compare hang-time of Level 6 apex super double-jump vs Level 5 normal double-jump (no jumpHeld).
	simHang := func(lv int, vy0 float64, apex bool) int {
		sg := newPlayingGame()
		sg.level = lv
		sg.jumpHeld = false
		sg.pinkie.y = -220
		sg.pinkie.vy = vy0
		sg.jumpsUsed = 2
		sg.theme.noJumpCut = apex
		sg.theme.apexBoostActive = apex
		ticks := 0
		for i := 0; i < 300; i++ {
			sg.updatePinkie()
			ticks++
			if sg.pinkie.y == 0 {
				break
			}
		}
		return ticks
	}
	l5Ticks := simHang(5, jumpVY*0.88, false)
	l6Ticks := simHang(6, -520, true)
	if float64(l6Ticks) <= float64(l5Ticks)*1.5 {
		t.Fatalf("expected L6 apex super double-jump hang time > 1.5x normal (%d vs %d)", l6Ticks, l5Ticks)
	}
}

func TestL6CanMissRampAndClearOrFall(t *testing.T) {
	// Jumping high over the ramp avoids triggering launch (player missed ramp intentionally).
	g := newPlayingGame()
	g.level = 6
	g.resetLevelThemes()
	px, _ := g.pinkiePos()
	g.theme.cliffs = []l6Cliff{{x: px - 60, rampW: 156, rampH: 62, gapW: 255, hasRamp: true}}
	g.pinkie.y = -180
	g.pinkie.vy = -120
	g.updateLevelThemes(false)
	if g.theme.cliffs[0].launched || g.theme.cliffs[0].rodeRamp {
		t.Fatalf("expected jumping over ramp to leave rodeRamp=false launched=false")
	}

	// Ramp-free Alpine chasm drops Donkey and triggers takeHit().
	g2 := newPlayingGame()
	g2.level = 6
	g2.lives = startingLives
	g2.resetLevelThemes()
	px2, _ := g2.pinkiePos()
	g2.theme.cliffs = []l6Cliff{{x: px2 - 60, rampW: 0, rampH: 0, gapW: 235, hasRamp: false}}
	g2.pinkie.y = 0
	g2.updateLevelThemes(false)
	if !g2.theme.cliffFalling {
		t.Fatalf("expected cliffFalling=true when walking into ramp-free Alpine gap")
	}
	for i := 0; i < 40 && g2.phase == phasePlaying; i++ {
		g2.updateLevelThemes(false)
	}
	if g2.phase != phaseHit || g2.lives != startingLives-1 {
		t.Fatalf("expected ramp-free chasm fall to trigger takeHit, phase=%v lives=%d", g2.phase, g2.lives)
	}
}

func TestTrophyParadeMixedCategories(t *testing.T) {
	g := newPlayingGame()
	g.run.signs = []sceneProp{
		{text: "SIGN A", level: 1},
		{text: "SIGN B", level: 2},
		{text: "SIGN C", level: 3},
	}
	g.run.nature = []sceneProp{
		{spriteName: "grandma"},
		{spriteName: "scarecrow"},
		{spriteName: "l1_dog"},
	}
	g.run.objects = []sceneProp{
		{spriteName: "l1_fg_01"},
		{spriteName: "l2_fg_05"},
		{spriteName: "l3_fg_06"},
	}
	g.run.golds = []sceneProp{
		{spriteName: "l2_fg_09"},
		{spriteName: "l3_fg_08"},
	}
	g.run.powers = []powerKind{powerShield, powerLaser}

	g.enterTrophyRoom()
	n := len(g.trophies)
	if n != 13 || len(g.trophyParadeOrder) != n {
		t.Fatalf("expected 13 trophies and matching parade order, got %d / %d", n, len(g.trophyParadeOrder))
	}
	seen := make([]bool, n)
	for _, idx := range g.trophyParadeOrder {
		if idx < 0 || idx >= n || seen[idx] {
			t.Fatalf("invalid or duplicate index %d in trophyParadeOrder=%v", idx, g.trophyParadeOrder)
		}
		seen[idx] = true
	}
	// Anti-clump check: no adjacent same-category pairs when categories are well balanced.
	for i := 1; i < n; i++ {
		cPrev := g.trophies[g.trophyParadeOrder[i-1]].category
		cCur := g.trophies[g.trophyParadeOrder[i]].category
		if cPrev == cCur {
			t.Fatalf("found adjacent same-category trophies at %d/%d (cat=%d) in order=%v", i-1, i, cCur, g.trophyParadeOrder)
		}
	}
	if g.trophies[g.trophyParadeOrder[0]].category == g.trophies[g.trophyParadeOrder[n-1]].category {
		t.Fatalf("expected wrap-around categories to differ in parade order")
	}
}

func TestTrophyDance13And24Choreography(t *testing.T) {
	// Beat 1: even slot (1&3) hops & leans left; odd slot (2&4) stays grounded in plie.
	e1 := trophyDancePose(0.14, 0, 0, 0, 0)
	o1 := trophyDancePose(0.14, 1, 0, 0, 0)
	if e1.liftY <= 15 || e1.rollZ >= 0 || e1.scaleY <= 1.05 {
		t.Fatalf("Beat 1 even slot expected hop/left-lean/stretch, got %+v", e1)
	}
	if o1.liftY != 0 || o1.scaleY >= 1.0 {
		t.Fatalf("Beat 1 odd slot expected grounded plie, got %+v", o1)
	}

	// Beat 2: odd slot (2&4) hops & leans right; even slot (1&3) stays grounded.
	e2 := trophyDancePose(1.14, 0, 0, 0, 0)
	o2 := trophyDancePose(1.14, 1, 0, 0, 0)
	if o2.liftY <= 15 || o2.rollZ <= 0 || o2.scaleY <= 1.05 {
		t.Fatalf("Beat 2 odd slot expected hop/right-lean/stretch, got %+v", o2)
	}
	if e2.liftY != 0 {
		t.Fatalf("Beat 2 even slot expected grounded, got %+v", e2)
	}

	// Beat 3: even slot (1&3) hops & leans right (opposite Beat 1); odd stays grounded.
	e3 := trophyDancePose(2.14, 0, 0, 0, 0)
	o3 := trophyDancePose(2.14, 1, 0, 0, 0)
	if e3.liftY <= 15 || e3.rollZ <= 0 {
		t.Fatalf("Beat 3 even slot expected hop/right-lean, got %+v", e3)
	}
	if o3.liftY != 0 {
		t.Fatalf("Beat 3 odd slot expected grounded, got %+v", o3)
	}

	// Beat 4: odd slot (2&4) hops & leans left (opposite Beat 2); even stays grounded.
	e4 := trophyDancePose(3.14, 0, 0, 0, 0)
	o4 := trophyDancePose(3.14, 1, 0, 0, 0)
	if o4.liftY <= 15 || o4.rollZ >= 0 {
		t.Fatalf("Beat 4 odd slot expected hop/left-lean, got %+v", o4)
	}
	if e4.liftY != 0 {
		t.Fatalf("Beat 4 even slot expected grounded, got %+v", e4)
	}
}

func TestTrophyParadeSkipsBetweenFades(t *testing.T) {
	g := newPlayingGame()
	g.run.signs = []sceneProp{{text: "SIGN A", level: 1}, {text: "SIGN B", level: 2}}
	g.run.nature = []sceneProp{{spriteName: "grandma"}, {spriteName: "scarecrow"}}
	g.run.objects = []sceneProp{{spriteName: "l1_fg_01"}, {spriteName: "l2_fg_05"}}
	g.run.powers = []powerKind{powerShield}
	g.enterTrophyRoom()
	if g.trophyParadeOffset != 0 {
		t.Fatalf("expected initial trophyParadeOffset=0, got %v", g.trophyParadeOffset)
	}
	g.trophyTicks = trophyShowTicks - 1
	g.updateTrophyRoom(false)
	if g.trophyIdx != 1 {
		t.Fatalf("expected trophyIdx=1 after fade boundary, got %d", g.trophyIdx)
	}
	if g.trophyParadeOffset == 0 {
		t.Fatalf("expected trophyParadeOffset to jump non-zero at fade boundary")
	}
	n := len(g.trophies)
	if len(g.trophyParadeOrder) != n {
		t.Fatalf("expected parade order len=%d, got %d", n, len(g.trophyParadeOrder))
	}
	seen := make([]bool, n)
	for _, idx := range g.trophyParadeOrder {
		if idx < 0 || idx >= n || seen[idx] {
			t.Fatalf("invalid or duplicate index %d in parade order %v", idx, g.trophyParadeOrder)
		}
		seen[idx] = true
	}
}

func TestTrophySignLayoutHoldersAndWallOverflow(t *testing.T) {
	// Case 1: Fewer signs than stickers -> all signs held by distinct stickers, 0 wallSigns.
	tr1 := []trophy{
		{caption: "S1", category: 0}, {caption: "S2", category: 0},
		{caption: "N1", category: 1}, {caption: "N2", category: 1},
		{caption: "O1", category: 2}, {caption: "G1", category: 3},
		{caption: "P1", category: 4},
	}
	ord1 := []int{0, 2, 1, 3, 4, 6, 5}
	l1 := buildTrophySignLayout(tr1, ord1)
	if len(l1.wallSigns) != 0 {
		t.Fatalf("case 1 expected 0 wallSigns, got %v", l1.wallSigns)
	}
	if len(l1.dancers) != 5 {
		t.Fatalf("case 1 expected 5 non-sign dancers, got %v", l1.dancers)
	}
	for _, d := range l1.dancers {
		if tr1[d].category == 0 {
			t.Fatalf("case 1 sign %d leaked into dancers", d)
		}
	}
	if len(l1.heldSign) != 2 {
		t.Fatalf("case 1 expected 2 held signs, got %v", l1.heldSign)
	}
	heldVals := map[int]bool{}
	for holder, sIdx := range l1.heldSign {
		if tr1[holder].category < 1 || tr1[holder].category > 3 {
			t.Fatalf("case 1 non-sticker %d holding sign %d", holder, sIdx)
		}
		heldVals[sIdx] = true
	}
	if !heldVals[0] || !heldVals[1] {
		t.Fatalf("case 1 missing held sign indices, got %v", l1.heldSign)
	}

	// Case 2: More signs than stickers -> every sticker holds 1 sign, surplus go to wallSigns.
	tr2 := []trophy{
		{caption: "S1", category: 0}, {caption: "S2", category: 0},
		{caption: "S3", category: 0}, {caption: "S4", category: 0},
		{caption: "S5", category: 0},
		{caption: "N1", category: 1}, {caption: "O1", category: 2},
		{caption: "P1", category: 4},
	}
	ord2 := []int{0, 5, 1, 6, 2, 7, 3, 4}
	l2 := buildTrophySignLayout(tr2, ord2)
	if len(l2.heldSign) != 2 {
		t.Fatalf("case 2 expected 2 held signs (one per sticker), got %v", l2.heldSign)
	}
	if len(l2.wallSigns) != 3 {
		t.Fatalf("case 2 expected 3 wallSigns, got %v", l2.wallSigns)
	}
	seenSigns := map[int]bool{}
	for _, sIdx := range l2.heldSign {
		if seenSigns[sIdx] {
			t.Fatalf("case 2 duplicate held sign %d", sIdx)
		}
		seenSigns[sIdx] = true
	}
	for _, sIdx := range l2.wallSigns {
		if seenSigns[sIdx] {
			t.Fatalf("case 2 duplicate wall sign %d", sIdx)
		}
		seenSigns[sIdx] = true
	}
	if len(seenSigns) != 5 {
		t.Fatalf("case 2 union of held+wall should cover all 5 signs, got %v", seenSigns)
	}

	// Case 3: Zero stickers + signs -> all signs placed on wallSigns, heldSign empty.
	tr3 := []trophy{
		{caption: "S1", category: 0}, {caption: "S2", category: 0},
		{caption: "P1", category: 4},
	}
	l3 := buildTrophySignLayout(tr3, []int{0, 1, 2})
	if len(l3.heldSign) != 0 || len(l3.wallSigns) != 2 || len(l3.dancers) != 1 {
		t.Fatalf("case 3 unexpected layout: held=%v wall=%v dancers=%v", l3.heldSign, l3.wallSigns, l3.dancers)
	}
}

func TestGoatPileAllPowerKindsInitialized(t *testing.T) {
	allKinds := []powerKind{
		powerShield, powerLaser, powerLasso, powerPiano,
		powerShock, powerFreeze, powerWarp, powerL8Dodge,
	}
	g := newPlayingGame()
	g.run.beatenGoats = append([]powerKind(nil), allKinds...)
	g.enterGoatPile()
	if g.phase != phaseGoatPile || len(g.goatPile) != len(allKinds) {
		t.Fatalf("expected phaseGoatPile with %d goats, got phase=%v len=%d", len(allKinds), g.phase, len(g.goatPile))
	}
	seen := map[powerKind]bool{}
	for _, fg := range g.goatPile {
		seen[fg.kind] = true
	}
	for _, k := range allKinds {
		if !seen[k] {
			t.Fatalf("missing powerKind %v in goatPile", k)
		}
	}
	// Advance until all goats land + 48-tick echo wait triggers voiceover.
	for i := 0; i < 400 && !g.goatPileVoiced; i++ {
		g.updateGoatPile(false)
	}
	for i, fg := range g.goatPile {
		if !fg.landed {
			t.Fatalf("goat %d (kind=%v) did not land", i, fg.kind)
		}
	}
	if !g.goatPileVoiced {
		t.Fatalf("expected goatPileVoiced=true after all 8 power kinds landed + echo wait")
	}
}

func TestDesktopTabPauseAndTrophyRoomNoConflict(t *testing.T) {
	g := newGame()
	for _, ph := range []phase{phasePlaying, phaseIntro, phaseLevelClear, phaseHit, phaseLevelTally, phaseComposer} {
		g.phase = ph
		g.paused = false
		g.exportModalOpen = false
		g.exportBusy = false
		g.pendingPackLevel = 0
		if !g.canTabPause() {
			t.Fatalf("expected canTabPause()=true in phase %v", ph)
		}
	}
	for _, ph := range []phase{phaseTrophy, phaseAchievements, phaseFinale, phaseGoatPile, phaseDonkeyOutro, phaseTitle, phaseGameOver} {
		g.phase = ph
		g.paused = false
		if g.canTabPause() {
			t.Fatalf("expected canTabPause()=false in phase %v (preserve Trophy Room Tab)", ph)
		}
	}
	g.phase = phaseTrophy
	g.paused = true
	if !g.canTabPause() {
		t.Fatalf("expected canTabPause()=true whenever already paused")
	}
	g.phase = phasePlaying
	g.paused = false
	g.exportModalOpen = true
	if g.canTabPause() {
		t.Fatalf("expected canTabPause()=false when exportModalOpen")
	}
}

func TestLevel5MeditationLazyLoadsSprite(t *testing.T) {
	a := loadAssets()
	a.donkeyMeditate = nil
	mf := a.meditateFrame(0)
	if mf == nil || a.donkeyMeditate == nil {
		t.Fatalf("expected meditateFrame(0) to lazily load assets/donkey-meditate.png")
	}
	b := mf.Bounds()
	if b.Dx() != 128 || b.Dy() != 128 {
		t.Fatalf("expected 128x128 meditate frame, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestLevel6ApexThirdPressForwardMomentumAndWhoosh(t *testing.T) {
	g := newPlayingGame()
	g.level = 6
	g.phase = phasePlaying
	g.pinkie.y = -190
	g.pinkie.vy = 15
	g.jumpsUsed = 2 // 3rd press!
	if !g.isL6ApexWindow() {
		t.Fatalf("expected isL6ApexWindow()=true on 3rd press (jumpsUsed=2) at apex on Level 6")
	}
	// Trigger surge manually matching update.go
	g.theme.apexBoostActive = true
	g.theme.apexSurgeTicks = 46
	g.theme.apexBurstTicks = 26
	g.theme.apexBurstX = pinkieBaseX
	g.theme.apexBurstY = pinkieBaseY + g.pinkie.y
	if g.isL6ApexWindow() {
		t.Fatalf("expected isL6ApexWindow()=false once apexBoostActive is already active")
	}
	if mult := g.l6ForwardSurgeMult(); mult <= 1.5 {
		t.Fatalf("expected peak l6ForwardSurgeMult() > 1.5, got %.2f", mult)
	}
	for i := 0; i < 10; i++ {
		g.updateLevelThemes(false)
	}
	if g.theme.apexLungeX <= 15.0 {
		t.Fatalf("expected positive forward apexLungeX during surge, got %.2f", g.theme.apexLungeX)
	}
	px, _ := g.pinkiePos()
	if px <= pinkieBaseX+15.0 {
		t.Fatalf("expected pinkiePos().x to lunge forward, got %.2f (base %.2f)", px, pinkieBaseX)
	}
}

func TestPerLevelDonkeyAssetsAndLevel7LegacyPreserved(t *testing.T) {
	a := loadAssets()
	a.packIdx = 2 // Smooth
	a.applyPack()
	// L7 stays strictly legacy (never loads bespoke donkey-l7-*.png)
	if a.levelDashSheet(7) != nil || a.levelJumpSheet(7) != nil {
		t.Fatalf("expected Level 7 to remain legacy without bespoke level sheet")
	}
	if got := a.levelDashFrame(7, 0); got == nil {
		t.Fatalf("expected non-nil legacy L7 dash frame")
	}
	// L1 uses base dash/jump sheet
	if a.levelDashSheet(1) != nil || a.levelJumpSheet(1) != nil {
		t.Fatalf("expected Level 1 to use base donkey sheet")
	}
	// Check Original pack bypasses bespoke sheets
	a.packIdx = 1 // Original
	if a.levelDashSheet(4) != nil || a.levelJumpSheet(4) != nil {
		t.Fatalf("expected Original pack to bypass bespoke level sheets")
	}
}
