package main

import (
	"bytes"
	"image/color"
	"math"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/sinshu/go-meltysynth/meltysynth"
	"modern-donkey/chamber"
)

func TestLevel8FixedFourVoicesAndHarpFirst(t *testing.T) {
	// Chamber Strings quartet lives in Level 10 (Grand Symphony).
	g := newGame()
	g.level = 10
	g.l8 = newComposerState(10, false)
	xs, _, _ := g.l8.medallionLayout()
	if len(xs) != 4 {
		t.Fatalf("expected exactly 4 fixed medallions, got %d", len(xs))
	}
	if l8Slots[l8SlotPerc].name != "Pizzicato" || l8Slots[l8SlotPerc].inst != chamber.InstPizzicato {
		t.Fatalf("expected 4th slot Pizzicato, got %+v", l8Slots[l8SlotPerc])
	}

	// Regular plain bars (no flourish) must be STRINGS ONLY:
	// ZERO InstChoir, ZERO InstPiano, ZERO InstHarp, ZERO InstTimpani.
	g.l8.playingVoices = [l8NumSlots]bool{true, true, true, true}
	g.l8.songNotes = nil
	g.l8.movement = 0
	g.l8.flourishMode = l8BreakNone
	g.l8.barsSinceFlourish = 0
	for i := 0; i < 3; i++ {
		g.l8.spawnMovementBar()
	}
	stringNotes, violinCount, violaCount := 0, 0, 0
	for _, nt := range g.l8.songNotes {
		switch nt.inst {
		case chamber.InstChoir, chamber.InstPiano, chamber.InstHarp, chamber.InstTimpani:
			t.Fatalf("expected strings-only base bar, found forbidden inst %v", nt.inst)
		case chamber.InstViolin:
			violinCount++
			stringNotes++
		case chamber.InstViola:
			violaCount++
			stringNotes++
		default:
			stringNotes++
		}
	}
	if violinCount < 6 || violaCount < 3 || stringNotes < 12 {
		t.Fatalf("expected rich string arrangement (violin>=6 viola>=3 total>=12), got violin=%d viola=%d total=%d", violinCount, violaCount, stringNotes)
	}

	// Level 10 bottom-panel medallions are display-only; setLevel8Spotlight must be a no-op.
	g.l8.playingVoices = [l8NumSlots]bool{false, false, false, false}
	g.l8.hasQueuedRoster = false
	g.setLevel8Spotlight(l8SlotPerc)
	if g.l8.hasQueuedRoster || g.l8.activeVoiceCount() != 0 {
		t.Fatalf("expected Level 10 bottom-panel medallion click to be a no-op, hasQueued=%v active=%d", g.l8.hasQueuedRoster, g.l8.activeVoiceCount())
	}
}

func TestLevel8SongbirdFlockAndCounterMelody(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)

	// Synthetic birds at playhead (midi=0 fallback): higher bird (y=195) sings strictly higher than lower bird (y=360).
	// Catching queues unplayed InstChoir l8SongNote entries onto songNotes (zero s.flourish emission).
	lowBird := &l8Songbird{x: l8PlayheadX, y: 360, flockID: 99, stepIdx: 0, spriteName: "l1_fg_14"}
	hiBird := &l8Songbird{x: l8PlayheadX, y: 195, flockID: 99, stepIdx: 1, spriteName: "l1_fg_14"}
	g.catchSongbird(lowBird)
	g.catchSongbird(hiBird)
	if len(g.l8.flourish) != 0 {
		t.Fatalf("expected zero s.flourish entries from catchSongbird, got %+v", g.l8.flourish)
	}
	var queuedChoir []l8SongNote
	for _, nt := range g.l8.songNotes {
		if nt.inst == chamber.InstChoir && nt.isChoirMel && !nt.played {
			queuedChoir = append(queuedChoir, nt)
		}
	}
	if len(queuedChoir) != 2 || queuedChoir[0].x != l8PlayheadX || queuedChoir[1].x != l8PlayheadX {
		t.Fatalf("expected exactly 2 queued unplayed InstChoir notes at playhead, got %+v", queuedChoir)
	}
	if queuedChoir[1].midi <= queuedChoir[0].midi {
		t.Fatalf("expected higher bird (y=195) to sing higher pitch than lower bird (y=360), got low=%d hi=%d",
			queuedChoir[0].midi, queuedChoir[1].midi)
	}

	// Reset and verify full 4-bird flock: exactly 4 queued InstChoir notes at beat X, ZERO s.flourish Choir notes.
	g2 := newGame()
	g2.level = 8
	g2.l8 = newLevel8State(false)
	g2.l8.birds = nil
	g2.l8.spawnSongbirdFlock()
	if len(g2.l8.birds) != 4 {
		t.Fatalf("expected 4-bird melodic arc, got %d", len(g2.l8.birds))
	}
	for i := range g2.l8.birds {
		g2.l8.birds[i].x = l8PlayheadX
		g2.catchSongbird(&g2.l8.birds[i])
	}
	if g2.run.l8Songbirds != 1 || len(g2.run.nature)+len(g2.run.objects) != 2 {
		t.Fatalf("expected 2 chorus stickers (stepIdx%%2==0) + 1 flock sweep bonus, got nature=%d objects=%d birds=%d", len(g2.run.nature), len(g2.run.objects), g2.run.l8Songbirds)
	}
	// Verify 3/5 Nature (12) + 2/5 Objects (8) across 10 Chorus flocks (40 birds -> 20 stickers).
	gSplit := newGame()
	gSplit.level = 8
	gSplit.l8 = newLevel8State(false)
	gSplit.l8.nextFlockID = 0
	gSplit.l8.birds = nil
	for f := 0; f < 10; f++ {
		gSplit.l8.spawnSongbirdFlock()
	}
	for i := range gSplit.l8.birds {
		gSplit.catchSongbird(&gSplit.l8.birds[i])
	}
	if len(gSplit.run.nature) != 12 || len(gSplit.run.objects) != 8 {
		t.Fatalf("expected 3/5 Nature (12) and 2/5 Objects (8) across 10 flocks, got nature=%d objects=%d",
			len(gSplit.run.nature), len(gSplit.run.objects))
	}
	for _, fn := range g2.l8.flourish {
		if fn.inst == chamber.InstChoir {
			t.Fatalf("unexpected InstChoir note in flourish queue: %+v", fn)
		}
	}
	choirQueued := 0
	for _, nt := range g2.l8.songNotes {
		if nt.inst == chamber.InstChoir && nt.isChoirMel && !nt.played {
			choirQueued++
		}
	}
	if choirQueued != 4 {
		t.Fatalf("expected exactly 4 queued InstChoir notes for 4 hits, got %d", choirQueued)
	}
	g2.l8.songNotes = nil
	g2.l8.spawnMovementBar()
	g2.advanceMovement(300, 260)
	for _, nt := range g2.l8.songNotes {
		if nt.inst == chamber.InstChoir && !nt.played {
			t.Fatalf("unexpected unplayed InstChoir note scheduled after spawnMovementBar/advanceMovement: %+v", nt)
		}
	}
}

func TestLevel8ThreeDistinctOrbModifiers(t *testing.T) {
	// 1. Velvet Echo queues non-recursive string delay echoes (no Choir/Piano/Harp)
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	g.activateMod(l8ModEcho, 300, 260, true)
	echoCount := 0
	for _, fn := range g.l8.flourish {
		if fn.inst == chamber.InstChoir || fn.inst == chamber.InstPiano || fn.inst == chamber.InstHarp {
			t.Fatalf("expected Velvet Echo preview to use strings only, got %v", fn.inst)
		}
		if fn.isEcho && fn.inst == chamber.InstViolin {
			echoCount++
		}
	}
	if g.l8.modKind != l8ModEcho || echoCount < 2 {
		t.Fatalf("expected l8ModEcho with >=2 non-recursive violin delay echoes, mod=%v echoes=%d", g.l8.modKind, echoCount)
	}

	// 2. Key Shift +5 shifts keyShift and transposes queued unplayed songNotes immediately
	g2 := newGame()
	g2.l8 = newLevel8State(false)
	if len(g2.l8.songNotes) == 0 {
		t.Fatalf("expected queued songNotes")
	}
	origMidi := g2.l8.songNotes[0].midi
	g2.activateMod(l8ModKeyShift, 300, 260, true)
	if g2.l8.keyShift != 5 {
		t.Fatalf("expected keyShift=+5, got %d", g2.l8.keyShift)
	}
	if g2.l8.songNotes[0].midi != origMidi+5 && g2.l8.songNotes[0].midi != chamber.Catalog[g2.l8.songNotes[0].inst].MaxMidi {
		t.Fatalf("expected queued note transposed +5 from %d, got %d", origMidi, g2.l8.songNotes[0].midi)
	}

	// 3. Pizzicato Rush schedules rich plucked string arpeggios and ZERO Harp notes (L10 Strings)
	g3 := newGame()
	g3.level = 10
	g3.l8 = newComposerState(10, false)
	g3.l8.playingVoices = [l8NumSlots]bool{true, true, true, true}
	g3.l8.songNotes = nil
	g3.l8.flourishMode = l8BreakNone
	g3.l8.barsSinceFlourish = 0
	g3.activateMod(l8ModHarpRiver, 300, 260, true)
	g3.l8.spawnMovementBar()
	pizzCount := 0
	for _, nt := range g3.l8.songNotes {
		if nt.inst == chamber.InstHarp {
			t.Fatalf("unexpected InstHarp in Pizzicato Rush bar")
		}
		if nt.inst == chamber.InstPizzicato {
			pizzCount++
		}
	}
	if pizzCount < 5 {
		t.Fatalf("expected Pizzicato Rush bar to schedule >=5 pizzicato notes, got %d", pizzCount)
	}
}

func TestLevel8FullYChargingGoatAndCurseHealing(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	// Position Donkey high in the sky; verify Goat windup locks onto Donkey's Y and charges!
	g.l8.donkeyY = -280 // donkeyScreenY = 288
	g.l8.goats = []l8GoatActor{{x: 860, y: 520, vx: -235, active: true, phase: l8GoatApproach, scale: 1.32}}
	g.updateLevel8()
	if len(g.l8.goats) == 0 || g.l8.goats[0].phase != l8GoatWindup {
		t.Fatalf("expected goat windup at x<=880, got goats=%+v", g.l8.goats)
	}
	for i := 0; i < 36; i++ {
		g.l8.donkeyY = -280
		g.updateLevel8()
	}
	if len(g.l8.goats) == 0 || g.l8.goats[0].phase != l8GoatCharge || g.l8.goats[0].y >= 400 {
		t.Fatalf("expected goat locked high and charging, goats=%+v", g.l8.goats)
	}

	// Direct 2D hit triggers Goat curse, -100 score penalty, l8GoatHits++, crimson flash, recoil.
	g.score = 250
	g.l8.goats = []l8GoatActor{{x: l8PlayheadX + 10, y: l8DonkeyBaseY + g.l8.donkeyY, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.updateLevel8()
	if g.l8.goatCurse == l8CurseNone || g.l8.discord <= 0.25 || g.l8.goats[0].recoilTicks <= 0 {
		t.Fatalf("expected goat curse & bump, curse=%v discord=%.2f recoil=%d", g.l8.goatCurse, g.l8.discord, g.l8.goats[0].recoilTicks)
	}
	if g.score != 150 || g.run.l8GoatHits != 1 || g.l8.goatHitFlash <= 0 {
		t.Fatalf("expected -100 penalty, l8GoatHits=1, flash>0; got score=%d hits=%d flash=%d", g.score, g.run.l8GoatHits, g.l8.goatHitFlash)
	}
	// Score floors at 0.
	g.score = 40
	g.l8.goats = []l8GoatActor{{x: l8PlayheadX + 10, y: l8DonkeyBaseY + g.l8.donkeyY, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.updateLevel8()
	if g.score != 0 || g.run.l8GoatHits != 2 {
		t.Fatalf("expected score floor 0 and l8GoatHits=2, got score=%d hits=%d", g.score, g.run.l8GoatHits)
	}

	// Golden Lantern ("SWELL") clears active curse and heals discord.
	prevDisc := g.l8.discord
	g.catchLantern(&l8Lantern{x: 300, y: 260})
	if g.l8.goatCurse != l8CurseNone || g.l8.discord >= prevDisc || g.run.l8Lanterns != 1 {
		t.Fatalf("expected lantern to clear curse & heal discord, curse=%v disc=%.2f lanterns=%d", g.l8.goatCurse, g.l8.discord, g.run.l8Lanterns)
	}

	// Dodging Goat adds +50 score and keeps discord unchanged, with ZERO Goat trophies or specials!
	g.score = 100
	g.l8.donkeyY = -300
	g.l8.goats = []l8GoatActor{{x: l8PlayheadX - 55, y: 520, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.updateLevel8()
	if !g.l8.goats[0].vaulted || g.score != 150 || g.run.l8LeapedGoats != 1 {
		t.Fatalf("expected dodge +50, vaulted=%v score=%d leaped=%d", g.l8.goats[0].vaulted, g.score, g.run.l8LeapedGoats)
	}
	if g.run.goats != 1 || len(g.run.beatenGoats) != 1 || g.run.beatenGoats[0] != powerL8Dodge {
		t.Fatalf("expected dodged goat counted as powerL8Dodge kill, goats=%d beaten=%v", g.run.goats, g.run.beatenGoats)
	}
	if len(g.runSpecials()) != 0 || len(g.buildTrophies()) != 0 {
		t.Fatalf("expected ZERO goat specials/trophies, specials=%d trophies=%d", len(g.runSpecials()), len(g.buildTrophies()))
	}
	g.enterFinale(true)
	g.finaleTicks = finaleFillTicks
	g.updateFinale(true)
	if g.phase != phaseGoatPile || len(g.goatPile) != 1 || g.goatPile[0].kind != powerL8Dodge {
		t.Fatalf("expected finale to enter Goat Pile with 1 powerL8Dodge goat, got phase=%v pile=%+v", g.phase, g.goatPile)
	}
}

func TestLevel8TrophiesUseLevel8Backdrop(t *testing.T) {
	g := newGame()
	g.run.l8Lanterns = 2
	g.run.l8Orbs = 1
	g.run.l8Songbirds = 3
	g.run.l8LeapedGoats = 2
	g.run.l8GoatHits = 4
	g.run.l8LeadUsed[l8SlotPerc] = true
	g.run.l8LeadUsed[l8SlotViolin] = true
	g.run.l8SymphonyWon = true
	specs := g.runSpecials()
	if len(specs) != 2 {
		t.Fatalf("expected only Orb + Symphony in SPECIALS (no Goats/Lanterns/Songbirds/Lead), got %d: %+v", len(specs), specs)
	}
	trs := g.buildTrophies()
	if len(trs) != 2 {
		t.Fatalf("expected only Orb + Symphony in trophies (no Goats/Lanterns/Songbirds/Lead), got %d: %+v", len(trs), trs)
	}
	for _, tr := range trs {
		if tr.level != 8 {
			t.Fatalf("expected Level 8 trophy %q to have level=8 for backdrop, got %d", tr.caption, tr.level)
		}
		if tr.voiceKey == "l8_goat" || tr.voiceKey == "l8_lantern" || tr.voiceKey == "l8_bird" {
			t.Fatalf("unexpected removed trophy %q", tr.voiceKey)
		}
	}
}

func TestLevel8FiveMovementsAndWinEnding(t *testing.T) {
	g := newGame()
	g.level = 10
	g.l8 = newComposerState(10, false)
	for expected := 1; expected <= 4; expected++ {
		g.advanceMovement(300, 260)
		if g.l8.movement != expected {
			t.Fatalf("expected movement %d, got %d", expected, g.l8.movement)
		}
	}
	beforeScore := g.score
	g.l8.goats = []l8GoatActor{{x: 680, y: 290, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.l8.movementBars = l8FinaleBars
	g.updateLevel8()
	if g.l8.ending != l8EndWin || !g.run.l8SymphonyWon || !g.l8.finishedFullSymphony || g.score != beforeScore+500+l8FullSymphonyBonus {
		t.Fatalf("expected l8EndWin, l8SymphonyWon, finishedFullSymphony, +%d bonus; got ending=%v won=%v full=%v score=%d (want %d)",
			500+l8FullSymphonyBonus, g.l8.ending, g.run.l8SymphonyWon, g.l8.finishedFullSymphony, g.score, beforeScore+500+l8FullSymphonyBonus)
	}
	if len(g.l8.goats) == 0 || !g.l8.goats[0].vaulted {
		t.Fatalf("expected active goats banished on win ending, goats=%+v", g.l8.goats)
	}
	for i := 0; i < l8WinDurTicks; i++ {
		if g.phase == phaseFinale {
			break
		}
		g.updateLevel8()
	}
	if g.phase != phaseFinale || !g.finaleWon || g.l8.winCodaStage != 3 {
		t.Fatalf("expected phaseFinale(won=true) after 3-stage coda, got phase=%v won=%v stage=%d", g.phase, g.finaleWon, g.l8.winCodaStage)
	}
	if len(g.l8Composition.Events) < 15 {
		t.Fatalf("expected 3-stage coda recorded into l8Composition.Events, got %d", len(g.l8Composition.Events))
	}
	for _, ev := range g.l8Composition.Events {
		if ev.Inst == chamber.InstChoir || ev.Inst == chamber.InstPiano || ev.Inst == chamber.InstTimpani {
			t.Fatalf("expected pure-string Grand Coda, found %v", ev.Inst)
		}
	}
}

func TestLevel8SurviveWinVsFullBonusAndCatchupRoosters(t *testing.T) {
	// 1. Surviving to totalTicks with discord < 1.0 counts as a WIN (base +500, no +1000 full bonus).
	gSurv := newGame()
	gSurv.level = 10
	gSurv.l8 = newComposerState(10, false)
	gSurv.l8.movement = 2
	gSurv.l8.discord = 0.6
	gSurv.l8.ticks = gSurv.l8.totalTicks - 1
	before := gSurv.score
	gSurv.updateLevel8()
	if gSurv.l8.ending != l8EndWin || gSurv.l8.finishedFullSymphony || gSurv.score != before+500 {
		t.Fatalf("expected survive win (+500, full=false), got ending=%v full=%v score=%d (want %d)",
			gSurv.l8.ending, gSurv.l8.finishedFullSymphony, gSurv.score, before+500)
	}

	// 2. Full discord (>= 1.0) still triggers collapse ending.
	gFail := newGame()
	gFail.level = 10
	gFail.l8 = newComposerState(10, false)
	gFail.l8.discord = 1.0
	gFail.updateLevel8()
	if gFail.l8.ending != l8EndCollapse {
		t.Fatalf("expected l8EndCollapse when discord>=1.0, got %v", gFail.l8.ending)
	}

	// 3. No bonus catch-up Roosters before 2/3; up to 2 faster catch-up Roosters (vx=-225) after 2/3 (Level 10).
	gR := newGame()
	gR.level = 10
	gR.l8 = newComposerState(10, false)
	s := gR.l8
	s.roostersSpawned = 4
	s.movement = 2
	s.ticks = (s.totalTicks * 2 / 3) - 100
	s.nextRoostTick = s.ticks
	gR.updateL8Spawners(s)
	if s.bonusRoostersSpawned != 0 || len(s.roosters) != 0 {
		t.Fatalf("expected 0 bonus roosters before 2/3, got count=%d len=%d", s.bonusRoostersSpawned, len(s.roosters))
	}

	s.ticks = (s.totalTicks * 2) / 3
	s.nextRoostTick = s.ticks
	gR.updateL8Spawners(s)
	if s.bonusRoostersSpawned != 1 || len(s.roosters) != 1 || s.roosters[0].vx != -225 {
		t.Fatalf("expected 1st faster catch-up rooster (vx=-225) after 2/3, got count=%d roosters=%+v", s.bonusRoostersSpawned, s.roosters)
	}
	s.roosters = nil
	s.ticks += 10 * 60
	gR.updateL8Spawners(s)
	if s.bonusRoostersSpawned != 2 || len(s.roosters) != 1 || s.roosters[0].vx != -225 {
		t.Fatalf("expected 2nd faster catch-up rooster (vx=-225) 10s later, got count=%d roosters=%+v", s.bonusRoostersSpawned, s.roosters)
	}
	s.roosters = nil
	s.ticks += 10 * 60
	gR.updateL8Spawners(s)
	if s.bonusRoostersSpawned != 2 || len(s.roosters) != 0 {
		t.Fatalf("expected cap of 2 bonus catch-up roosters, got count=%d len=%d", s.bonusRoostersSpawned, len(s.roosters))
	}
}

func TestLevel8DonkeyAnimationFrames(t *testing.T) {
	g := newGame()
	g.assets = loadAssets()
	g.l8 = newLevel8State(false)

	f0 := g.pickLevel8DonkeyFrame()
	g.l8.scrollX += 80
	f1 := g.pickLevel8DonkeyFrame()
	if f0 == nil || f1 == nil {
		t.Fatalf("expected non-nil running donkey frames")
	}
	if f0.Bounds().Min.X == f1.Bounds().Min.X && g.assets.pinkieDash.Bounds().Dx() > dashFrameW {
		t.Fatalf("expected dash frame to advance with scrollX, both at x=%d", f0.Bounds().Min.X)
	}

	g.l8.scrollX = 0
	g.l8.donkeyY = -120
	g.l8.celebrateTicks = 0
	g.frames = 4 // jumpFrame(frames*2) would select index 1 (Min.X=106); dashFrame(0) selects index 0 (Min.X=0).
	jf := g.pickLevel8DonkeyFrame()
	if jf == nil || jf.Bounds().Min.X != 0 {
		t.Fatalf("expected jumping without celebrateTicks to stay on dashFrame(0), got %+v", jf.Bounds())
	}
	g.l8.celebrateTicks = 30
	cf := g.pickLevel8DonkeyFrame()
	if cf == nil || cf.Bounds().Min.X != dashFrameW {
		t.Fatalf("expected celebrateTicks>0 to select tongue-waggle jumpFrame(1), got %+v", cf.Bounds())
	}
	g.l8.goatBumpTicks = 10
	if g.pickLevel8DonkeyFrame() != g.assets.pinkieOops {
		t.Fatalf("expected pinkieOops during goatBumpTicks")
	}
}

func TestLevel8SwirlyEyesPersistUntilRetune(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	s := g.l8
	s.nextGoatTick = 99999
	s.nextRelicTick = 99999
	s.nextSignTick = 99999
	s.nextRoostTick = 99999
	s.nextOrbTick = 99999
	s.nextBirdTick = 99999
	s.nextLanternTick = 99999

	// Hit Goat -> swirlyEyes turns true.
	s.goats = []l8GoatActor{{x: l8PlayheadX + 10, y: l8DonkeyBaseY + s.donkeyY, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.updateLevel8()
	if !s.swirlyEyes {
		t.Fatalf("expected Goat hit to enable swirlyEyes")
	}
	// Expire the 8s curse timer completely with discord=0 -> swirlyEyes MUST remain true.
	s.goatCurse = l8CurseDetune
	s.curseTicks = 1
	s.discord = 0
	s.goats = nil
	g.updateLevel8()
	if s.goatCurse != l8CurseNone {
		t.Fatalf("expected curse to expire after curseTicks hit 0, got %v", s.goatCurse)
	}
	if !s.swirlyEyes {
		t.Fatalf("expected swirlyEyes to persist after curse expiration until Retune Lantern")
	}
	// Retune Lantern still spawns solely because swirlyEyes is true even with discord=0.
	s.nextLanternTick = s.ticks
	s.lanterns = nil
	g.updateLevel8()
	if len(s.lanterns) == 0 {
		t.Fatalf("expected Retune Lantern to spawn while swirlyEyes is true even with discord=0")
	}
	// Catching Retune Lantern clears swirlyEyes and triggers tongue-waggle celebration.
	g.catchLantern(&s.lanterns[0])
	if s.swirlyEyes {
		t.Fatalf("expected catchLantern to clear swirlyEyes")
	}
	if s.celebrateTicks <= 0 {
		t.Fatalf("expected catchLantern to set celebrateTicks > 0")
	}
}

func TestTrophyRoomPauseAudioToAchievements(t *testing.T) {
	g := newGame()
	g.phase = phaseTrophy
	g.pauseTrophyAudio()
	g.trophyPausedInAch = true
	g.phase = phaseAchievements
	g.updateAchievements(true)
	if g.phase != phaseTrophy || g.trophyPausedInAch {
		t.Fatalf("expected advance in paused Achievements to resume Trophy Room, phase=%v paused=%v", g.phase, g.trophyPausedInAch)
	}
}

func TestLevel7TransitionToLevel8PreservesRun(t *testing.T) {
	g := newGame()
	g.level = 7
	g.phase = phasePlaying
	g.roundRoosterCount = 2
	g.commitRoundToRun()
	g.enterLevel8()
	if g.phase != phaseComposer || g.level != 8 {
		t.Fatalf("expected phaseComposer at level 8, got phase=%v level=%d", g.phase, g.level)
	}
	if g.run.roosters != 2 {
		t.Fatalf("expected run stats preserved on Level 7 -> Level 8 transition, got roosters=%d", g.run.roosters)
	}
}

func TestLevel8LivingScoreNextMeasureRearrangeAndWarp(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)

	visCount := 0
	for _, nt := range g.l8.songNotes {
		if nt.visual {
			visCount++
			if nt.targetY < 120 || nt.targetY > 520 {
				t.Fatalf("score note targetY out of staff bounds: %.1f", nt.targetY)
			}
		}
	}
	if visCount == 0 || len(g.l8.barLines) == 0 {
		t.Fatalf("expected visible calligraphic notes and barlines, vis=%d barLines=%d", visCount, len(g.l8.barLines))
	}

	// Capture measure boundary and verify advanceMovement leaves active measure untouched,
	// dissolves old next-measure notes, and stamps a labeled double barline.
	cutX := g.l8.nextMeasureX()
	g.advanceMovement(300, 260)
	hasDying, hasDouble, hasBlooming := false, false, false
	for _, nt := range g.l8.songNotes {
		if nt.x >= cutX-2 && nt.dying {
			hasDying = true
		}
		if nt.x >= cutX-2 && !nt.dying && nt.visual && nt.visAlpha == 0 {
			hasBlooming = true
		}
	}
	for _, bl := range g.l8.barLines {
		if bl.isDouble && bl.label != "" {
			hasDouble = true
		}
	}
	if !hasDying || !hasDouble || !hasBlooming {
		t.Fatalf("expected next-measure rearrange: dying=%v doubleBar=%v blooming=%v", hasDying, hasDouble, hasBlooming)
	}

	// Instant Key Shift +5 moves targetY upward (smaller Y) immediately on non-dying notes.
	var sampleIdx = -1
	var origY float64
	for i, nt := range g.l8.songNotes {
		if nt.visual && !nt.dying && !nt.played && nt.midi < 75 {
			sampleIdx = i
			origY = nt.targetY
			break
		}
	}
	if sampleIdx < 0 {
		t.Fatalf("expected a non-dying visual note to verify instant Key Shift")
	}
	g.activateMod(l8ModKeyShift, 300, 260, true)
	if g.l8.songNotes[sampleIdx].targetY >= origY {
		t.Fatalf("expected Key Shift +5 to move targetY upward (smaller), before=%.1f after=%.1f", origY, g.l8.songNotes[sampleIdx].targetY)
	}

	// Catching a Songbird queues an unplayed isChoirMel note at b.x, and rearrangeFromNextMeasure preserves it.
	g.l8.spawnSongbirdFlock()
	bx := g.l8.birds[0].x
	g.catchSongbird(&g.l8.birds[0])
	foundQueued := false
	for _, nt := range g.l8.songNotes {
		if nt.visual && nt.isPlayerMel && nt.isChoirMel && !nt.played && nt.x == bx {
			foundQueued = true
		}
	}
	if !foundQueued {
		t.Fatalf("expected caught Songbird to queue an unplayed isChoirMel note at x=%.1f", bx)
	}
	g.l8.rearrangeFromNextMeasure(false, "")
	for _, nt := range g.l8.songNotes {
		if nt.isChoirMel && !nt.played && nt.x == bx && nt.dying {
			t.Fatalf("expected rearrangeFromNextMeasure to preserve queued caught Choir note, got dying=%v", nt.dying)
		}
	}
}

func TestLevel8ChoralDominanceSoloRelicsAndAllFourTrophyCategories(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)

	// Movement I must start with ZERO InstChoir notes (Choir is exclusively for Donkey-caught melody!).
	for _, nt := range g.l8.songNotes {
		if nt.inst == chamber.InstChoir {
			t.Fatalf("expected zero base InstChoir notes before catching a melody creature, got %+v", nt)
		}
	}

	// Nature creature catch -> NATURE category + queued Choir note played & surging when playhead crosses.
	g.l8.birds = nil
	g.l8.spawnSongbirdFlock()
	if len(g.l8.birds) >= 2 && g.l8.birds[1].x-g.l8.birds[0].x > 90 {
		t.Fatalf("expected quarter-beat melody flock spacing (<=90px), got %.1f", g.l8.birds[1].x-g.l8.birds[0].x)
	}
	g.l8.birds[0].x = l8PlayheadX
	g.l8.birds[0].isObject = false
	g.catchSongbird(&g.l8.birds[0])
	if len(g.run.nature) != 1 || !g.run.nature[0].fromL8 {
		t.Fatalf("expected fromL8 nature trophy, nature=%+v", g.run.nature)
	}
	if g.l8.choirSurgeTicks != 0 {
		t.Fatalf("expected choirSurgeTicks to activate at playhead rather than catch, got %d", g.l8.choirSurgeTicks)
	}
	if len(g.l8.flourish) != 0 {
		t.Fatalf("expected zero s.flourish Choir notes from catchSongbird, got %+v", g.l8.flourish)
	}
	foundQueuedChoir := false
	for _, nt := range g.l8.songNotes {
		if nt.inst == chamber.InstChoir && !nt.played && nt.x == l8PlayheadX {
			foundQueuedChoir = true
		}
	}
	if !foundQueuedChoir {
		t.Fatalf("expected queued unplayed InstChoir note at playhead X")
	}
	g.updateL8BarlinesAndNotes(g.l8)
	if g.l8.choirSurgeTicks <= 0 || g.l8.choirSurgeTicks > 90 {
		t.Fatalf("expected short choirSurge (<=90) once queued Choir note crosses playhead, got %d", g.l8.choirSurgeTicks)
	}

	// Solo relic catch -> OBJECTS category + dynamic Solo Cut spotlight switch.
	rel := &l8SoloRelic{x: 320, y: 280, slot: l8SlotBass, spriteName: "l5_fg_21"}
	g.catchSoloRelic(rel)
	if g.l8.spotlight != l8SlotBass || g.l8.flourishMode != l8BreakSoloCut || len(g.run.objects) != 1 || !g.run.objects[0].fromL8 {
		t.Fatalf("expected Solo Cut to Bass and fromL8 object trophy, spot=%v mode=%v objs=%+v", g.l8.spotlight, g.l8.flourishMode, g.run.objects)
	}

	// Musical sign catch -> SIGNS category + pure-string Solo Cut flourish.
	sg := &l8SignActor{x: 340, y: 240, prop: sceneProp{kind: propSign, text: "SOLO CUT", fromL8: true}, flourish: l8BreakSoloCut}
	g.catchMusicalSign(sg)
	if g.l8.flourishMode != l8BreakSoloCut || len(g.run.signs) != 1 || !g.run.signs[0].fromL8 {
		t.Fatalf("expected Solo Cut flourish and fromL8 sign trophy, mode=%v signs=%+v", g.l8.flourishMode, g.run.signs)
	}

	// Rooster catch -> SPECIALS category, and must NOT schedule any InstChoir notes on movement change.
	g.advanceMovement(300, 260)
	for _, nt := range g.l8.songNotes {
		if nt.inst == chamber.InstChoir && !nt.played {
			t.Fatalf("expected advanceMovement to add zero unplayed InstChoir notes, got %+v", nt)
		}
	}
	if len(g.run.signs) == 0 || len(g.run.nature) == 0 || len(g.run.objects) == 0 || len(g.runSpecials()) == 0 {
		t.Fatalf("expected all 4 Finale quadrants populated: signs=%d nature=%d objects=%d specials=%d",
			len(g.run.signs), len(g.run.nature), len(g.run.objects), len(g.runSpecials()))
	}
	for _, tr := range g.buildTrophies() {
		if tr.level != 8 {
			t.Fatalf("expected every Level 8 trophy to have level=8, got %q level=%d", tr.caption, tr.level)
		}
	}
}

func TestLevel8OccasionalFlourishesPianoSoloCutAndDrumBeats(t *testing.T) {
	// 1. Solo Cut emits ONLY the selected single string instrument across ALL 4 slots
	//    and lasts l8PlayerSoloBars (3) consecutive bars before returning to full strings.
	for _, tc := range []struct {
		slot l8VoiceSlot
		inst chamber.InstrumentID
	}{
		{l8SlotBass, chamber.InstContrabass},
		{l8SlotCello, chamber.InstCello},
		{l8SlotViolin, chamber.InstViolin},
		{l8SlotPerc, chamber.InstPizzicato},
	} {
		gs := newGame()
		gs.level = 10
		gs.l8 = newComposerState(10, false)
		gs.l8.songNotes = nil
		gs.l8.schedFlourishMode = l8BreakSoloCut
		gs.l8.schedSoloCutSlot = tc.slot
		gs.l8.schedFlourishBars = l8PlayerSoloBars
		for b := 0; b < l8PlayerSoloBars; b++ {
			gs.l8.songNotes = nil
			gs.l8.spawnMovementBar()
			count := 0
			for _, nt := range gs.l8.songNotes {
				if nt.inst != tc.inst {
					t.Fatalf("Solo Cut bar %d for %v expected only %v, got %v", b+1, tc.slot, tc.inst, nt.inst)
				}
				count++
			}
			if count < 2 {
				t.Fatalf("Solo Cut bar %d for %v expected >=2 notes, got %d", b+1, tc.slot, count)
			}
		}
		if gs.l8.schedFlourishMode != l8BreakNone {
			t.Fatalf("expected schedFlourishMode reset to l8BreakNone after %d bars, got %v", l8PlayerSoloBars, gs.l8.schedFlourishMode)
		}
	}

	// 2. ZERO automatic/un-triggered solos in Movement I or Movement IV across 12 plain bars.
	for _, mv := range []int{0, 3} {
		ga := newGame()
		ga.level = 8
		ga.l8 = newLevel8State(false)
		ga.l8.movement = mv
		ga.l8.barLines = nil
		for b := 0; b < 12; b++ {
			ga.l8.spawnMovementBar()
		}
		for _, bl := range ga.l8.barLines {
			if bl.flourish != l8BreakNone {
				t.Fatalf("expected zero auto solos in mov %d, found flourish=%v on bar %d", mv, bl.flourish, bl.barNum)
			}
		}
	}

	// 3. Player-triggered Solo Relic & Solo Sign last l8PlayerSoloBars (3) consecutive bars.
	gp := newGame()
	gp.level = 8
	gp.l8 = newLevel8State(false)
	gp.catchSoloRelic(&l8SoloRelic{x: 320, y: 260, slot: l8SlotCello, spriteName: "l2_fg_12"})
	if len(gp.l8.barLines) < l8PlayerSoloBars {
		t.Fatalf("expected >=%d lookahead bars after Solo Relic", l8PlayerSoloBars)
	}
	soloBars := 0
	for _, bl := range gp.l8.barLines {
		if bl.flourish == l8BreakSoloCut && bl.soloCut == l8SlotCello {
			soloBars++
		}
	}
	if soloBars != l8PlayerSoloBars {
		t.Fatalf("expected player Solo Relic to span %d solo bars, got %d", l8PlayerSoloBars, soloBars)
	}
	gsign := newGame()
	gsign.level = 8
	gsign.l8 = newLevel8State(false)
	gsign.catchMusicalSign(&l8SignActor{x: 340, y: 240, prop: sceneProp{kind: propSign, text: "SOLO VIOLIN", fromL8: true}, flourish: l8BreakSoloCut, soloSlot: l8SlotViolin, hasSoloSlot: true})
	vBars := 0
	for _, bl := range gsign.l8.barLines {
		if bl.flourish == l8BreakSoloCut && bl.soloCut == l8SlotViolin {
			vBars++
		}
	}
	if vBars != l8PlayerSoloBars {
		t.Fatalf("expected SOLO VIOLIN sign to span %d solo bars, got %d", l8PlayerSoloBars, vBars)
	}

	// 4. Player-triggered Duo Cut emits ONLY those 2 string instruments for l8PlayerSoloBars (3) bars.
	for _, tc := range []struct {
		slotA, slotB l8VoiceSlot
		instA, instB chamber.InstrumentID
		txt          string
	}{
		{l8SlotViolin, l8SlotCello, chamber.InstViolin, chamber.InstCello, "VIOLIN CELLO DUO"},
		{l8SlotBass, l8SlotPerc, chamber.InstContrabass, chamber.InstPizzicato, "BASS PIZZ DUO"},
	} {
		gd := newGame()
		gd.level = 10
		gd.l8 = newComposerState(10, false)
		gd.l8.schedFlourishMode = l8BreakDuoCut
		gd.l8.schedSoloCutSlot = tc.slotA
		gd.l8.schedDuoCutSlot = tc.slotB
		gd.l8.schedFlourishBars = 1
		gd.l8.songNotes = nil
		gd.l8.spawnMovementBar()
		sawA, sawB := false, false
		for _, nt := range gd.l8.songNotes {
			if nt.inst == tc.instA {
				sawA = true
			} else if nt.inst == tc.instB {
				sawB = true
			} else {
				t.Fatalf("Duo %s emitted unexpected inst %v", tc.txt, nt.inst)
			}
		}
		if !sawA || !sawB {
			t.Fatalf("Duo %s missing voice: sawA=%v sawB=%v", tc.txt, sawA, sawB)
		}
		if gd.l8.schedFlourishMode != l8BreakNone {
			t.Fatalf("expected Duo %s to reset after bar countdown", tc.txt)
		}
	}
}

func TestLevel8GoatWeirdPianoAndDrumIntrusions(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	// Confirm normal uncursed bars never emit Piano or Timpani.
	for _, nt := range g.l8.songNotes {
		if nt.inst == chamber.InstPiano || nt.inst == chamber.InstTimpani {
			t.Fatalf("expected zero Piano/Timpani in normal uncursed bars, got %v", nt.inst)
		}
	}
	// Direct Goat collision triggers weird Piano cluster + Timpani thumps.
	g.l8.goats = []l8GoatActor{{x: l8PlayheadX + 5, y: l8DonkeyBaseY + g.l8.donkeyY, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.updateLevel8()
	hasPiano, hasTimp := false, false
	for _, fn := range g.l8.flourish {
		if fn.inst == chamber.InstPiano {
			hasPiano = true
		}
		if fn.inst == chamber.InstTimpani {
			hasTimp = true
		}
	}
	if !hasPiano || !hasTimp {
		t.Fatalf("expected Goat hit to intrude weird Piano and Timpani, piano=%v timp=%v", hasPiano, hasTimp)
	}
}

func TestLevel8HighLowChoiceMutuallyExclusive(t *testing.T) {
	// 1. Cycle 0: Next-Measure Sign choice (RISING LIFT vs DARK DRAMA), wider separation >=320px.
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	g.l8.spawnHighLowChoice()
	if len(g.l8.signs) != 2 {
		t.Fatalf("expected 2 Next-Measure choice signs on cycle 0, got %d", len(g.l8.signs))
	}
	s0, s1 := &g.l8.signs[0], &g.l8.signs[1]
	if s0.choiceID <= 0 || s0.choiceID != s1.choiceID || s1.y-s0.y < 320 {
		t.Fatalf("expected paired Next-Measure signs >=320px apart, got id=(%d,%d) y=(%.1f,%.1f)", s0.choiceID, s1.choiceID, s0.y, s1.y)
	}
	if s0.measStyle != l8StyleRising || s1.measStyle != l8StyleDark {
		t.Fatalf("expected RISING LIFT vs DARK DRAMA, got %v vs %v", s0.measStyle, s1.measStyle)
	}
	if g.l8.activeNonBirdGroups() != 1 {
		t.Fatalf("expected paired choice to count as 1 active non-bird sky group, got %d", g.l8.activeNonBirdGroups())
	}

	// Flying right through the middle (donkeyScreenY=318) misses BOTH signs!
	gMid := newGame()
	gMid.level = 8
	gMid.l8 = newLevel8State(false)
	gMid.l8.nextGoatTick = 99999
	gMid.l8.nextSignTick = 99999
	gMid.l8.nextRelicTick = 99999
	gMid.l8.nextLanternTick = 99999
	gMid.l8.nextRoostTick = 99999
	gMid.l8.spawnHighLowChoice()
	gMid.l8.signs[0].x = l8PlayheadX
	gMid.l8.signs[1].x = l8PlayheadX
	gMid.l8.donkeyY = 318 - l8DonkeyBaseY
	gMid.l8.donkeyVY = 0
	gMid.updateLevel8()
	if len(gMid.l8.signs) != 2 || gMid.l8.signs[0].caught || gMid.l8.signs[1].caught {
		t.Fatalf("expected middle flight (y=318) to miss both High and Low choices, remaining=%d", len(gMid.l8.signs))
	}

	// Catching RISING LIFT dismisses DARK DRAMA and stamps 2 consecutive Rising measures.
	g.catchMusicalSign(s0)
	if !s1.caught {
		t.Fatalf("expected catching RISING LIFT to dismiss DARK DRAMA")
	}
	risingBars := 0
	for _, bl := range g.l8.barLines {
		if bl.style == l8StyleRising {
			risingBars++
		}
	}
	if risingBars != 2 {
		t.Fatalf("expected 2 consecutive RISING LIFT bars scheduled, got %d", risingBars)
	}

	// 2. Cycle 1: Duo Sign choice (VIOLIN CELLO DUO vs BASS PIZZ DUO) >=320px apart & mutually exclusive.
	g.l8.signs = nil
	g.l8.spawnHighLowChoice()
	if len(g.l8.signs) != 2 {
		t.Fatalf("expected 2 Duo choice signs on cycle 1, got %d", len(g.l8.signs))
	}
	d0, d1 := &g.l8.signs[0], &g.l8.signs[1]
	if d0.choiceID <= 0 || d0.choiceID != d1.choiceID || d1.y-d0.y < 320 || d0.flourish != l8BreakDuoCut || d1.flourish != l8BreakDuoCut {
		t.Fatalf("expected paired Duo signs >=320px apart, got (%+v, %+v)", d0, d1)
	}
	g.catchMusicalSign(d0)
	if !d1.caught {
		t.Fatalf("expected catching high Duo sign to dismiss low sibling")
	}
	duoBars := 0
	for _, bl := range g.l8.barLines {
		if bl.flourish == l8BreakDuoCut {
			duoBars++
		}
	}
	if duoBars != l8PlayerSoloBars {
		t.Fatalf("expected %d Duo bars scheduled, got %d", l8PlayerSoloBars, duoBars)
	}

	// 3. Cycle 2: Solo vs Solo Relic choice >=320px apart & mutually exclusive.
	g.l8.signs = nil
	g.l8.spawnHighLowChoice()
	if len(g.l8.relics) != 2 {
		t.Fatalf("expected 2 mutually exclusive solo relics on cycle 2, got %d", len(g.l8.relics))
	}
	r0, r1 := &g.l8.relics[0], &g.l8.relics[1]
	if r0.choiceID <= 0 || r0.choiceID != r1.choiceID || r1.y-r0.y < 320 {
		t.Fatalf("expected paired solo relics >=320px apart, got y=(%.1f,%.1f)", r0.y, r1.y)
	}
	g.catchSoloRelic(r0)
	if !r1.caught {
		t.Fatalf("expected catching high choice to dismiss low sibling")
	}
}

func TestLevel8IntroTutorialAndCountdown(t *testing.T) {
	g := newGame()
	if len(quartetSF2) > 0 {
		sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
		if err != nil {
			t.Fatalf("parse SF2: %v", err)
		}
		g.l8Ensemble = chamber.NewEnsemble(sf, false)
	}
	g.enterLevel8()
	if g.l8.preIntroTicks != 195 {
		t.Fatalf("expected preIntroTicks=195, got %d", g.l8.preIntroTicks)
	}
	if g.l8.introTicks != l8IntroDurTicks || l8IntroDurTicks != 504 {
		t.Fatalf("expected introTicks=504 (8.4s), got %d (const %d)", g.l8.introTicks, l8IntroDurTicks)
	}
	sawL8Announce := false
	for p := 0; p < 200 && g.l8.preIntroTicks > 0; p++ {
		prevLen := len(g.events)
		g.updateLevel8()
		for _, ev := range g.events[prevLen:] {
			if ev == "level_announce" {
				sawL8Announce = true
			}
		}
		if g.l8.ticks != 0 || len(g.l8Composition.Events) != 0 {
			t.Fatalf("expected gameplay & composition held during preIntro")
		}
	}
	if !sawL8Announce || g.l8.preIntroTicks != 0 {
		t.Fatalf("expected level_announce during preIntro and preIntroTicks=0, saw=%v ticks=%d", sawL8Announce, g.l8.preIntroTicks)
	}
	var beepTicks []int
	var beepNames []string
	slotOrder := [4]l8VoiceSlot{l8SlotBass, l8SlotCello, l8SlotViolin, l8SlotPerc}
	var pulsed [4]bool
	nonSilentPCM := false
	pcmBuf := make([]byte, (chamber.SampleRate/60)*4)
	for f := 0; f < l8IntroDurTicks; f++ {
		prevLen := len(g.events)
		g.updateLevel8()
		if g.l8.ticks != 0 {
			t.Fatalf("expected gameplay ticks held at 0 during intro frame %d, got %d", f, g.l8.ticks)
		}
		if len(g.l8Composition.Events) != 0 {
			t.Fatalf("expected zero intro flourish notes recorded into l8Composition.Events at frame %d, got %d", f, len(g.l8Composition.Events))
		}
		if f < l8IntroZoomTicks {
			step := f / l8IntroStepTicks
			if g.l8.slotPulse[slotOrder[step]] >= 0.95 {
				pulsed[step] = true
			}
		}
		if g.l8Ensemble != nil && !nonSilentPCM {
			_, _ = g.l8Ensemble.Read(pcmBuf)
			for i := 0; i < len(pcmBuf); i += 2 {
				if pcmBuf[i] != 0 || pcmBuf[i+1] != 0 {
					nonSilentPCM = true
					break
				}
			}
		}
		for _, ev := range g.events[prevLen:] {
			if ev == "buzzer" || ev == "countdown_1" {
				t.Fatalf("unexpected buzzer/horn event %q during Level 8 intro", ev)
			}
			if ev == "l8_beep_low" || ev == "l8_beep_hi" {
				beepTicks = append(beepTicks, f)
				beepNames = append(beepNames, ev)
			}
		}
	}
	for i, ok := range pulsed {
		if !ok {
			t.Fatalf("expected zoom step %d instrument slot %d to pulse >=0.95 during intro flourish", i, slotOrder[i])
		}
	}
	if g.l8Ensemble != nil && !nonSilentPCM {
		t.Fatalf("expected non-silent PCM audio from intro instrument flourishes")
	}
	if len(beepNames) != 3 || beepNames[0] != "l8_beep_low" || beepNames[1] != "l8_beep_low" || beepNames[2] != "l8_beep_hi" {
		t.Fatalf("expected [l8_beep_low l8_beep_low l8_beep_hi], got %v", beepNames)
	}
	if beepTicks[0] != 360 || beepTicks[1] != 408 || beepTicks[2] != 456 {
		t.Fatalf("expected beep ticks [360 408 456], got %v", beepTicks)
	}
	g.updateLevel8()
	if g.l8.ticks != 1 {
		t.Fatalf("expected gameplay ticks to start at 1 immediately after intro, got %d", g.l8.ticks)
	}
}

func TestLevel8SongStructureVariationAndViolinRest(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	g.l8.movement = 0
	g.l8.barIndex = 0
	g.l8.barLines = nil
	violinRestBars := 0
	for b := 0; b < 16; b++ {
		g.l8.songNotes = nil
		g.l8.spawnMovementBar()
		vCount, otherCount := 0, 0
		for _, nt := range g.l8.songNotes {
			switch nt.inst {
			case chamber.InstChoir, chamber.InstPiano, chamber.InstHarp, chamber.InstTimpani:
				t.Fatalf("unexpected non-string inst %v on bar %d", nt.inst, b)
			case chamber.InstViolin:
				vCount++
			default:
				otherCount++
			}
		}
		if vCount == 0 {
			violinRestBars++
		}
		if otherCount == 0 {
			t.Fatalf("expected non-violin strings active on bar %d", b)
		}
	}
	if violinRestBars < 3 {
		t.Fatalf("expected >=3 Violin rest bars across 16-bar form, got %d", violinRestBars)
	}
	if g.l8.barLines[0].chord.Name == g.l8.barLines[8].chord.Name {
		t.Fatalf("expected distinct A vs B chord sections, both %s", g.l8.barLines[0].chord.Name)
	}
	if g.l8.barLines[0].texture != l8TexWarmLow ||
		g.l8.barLines[4].texture != l8TexViolinLead ||
		g.l8.barLines[8].texture != l8TexBridge ||
		g.l8.barLines[12].texture != l8TexTuttiSwell {
		t.Fatalf("unexpected texture cycle: %v %v %v %v",
			g.l8.barLines[0].texture, g.l8.barLines[4].texture, g.l8.barLines[8].texture, g.l8.barLines[12].texture)
	}

	// Verify one-time walkthrough banners fire for Chorus, Goat, Sign, Choice, and Encore.
	gw := newGame()
	gw.level = 8
	gw.l8 = newLevel8State(false)
	gw.l8.spawnMeasureChorus(900, gw.l8.currentChord(), 0, 0, 0, l8StyleNormal)
	gw.l8.spawnHighLowChoice()
	gw.l8.ticks = 45 * 60
	gw.l8.nextGoatTick = 0
	gw.l8.nextSignTick = 0
	gw.l8.nextRoostTick = 99999
	gw.l8.nextRelicTick = 99999
	gw.l8.lastSpawnTick = -999
	gw.l8.signs = nil
	gw.l8.relics = nil
	gw.updateLevel8()
	if !gw.l8.walkChorusShown || !gw.l8.walkChoiceShown || !gw.l8.walkGoatShown || !gw.l8.walkSignShown || !gw.l8.walkEncoreShown {
		t.Fatalf("expected all walkthrough flags set: chorus=%v choice=%v goat=%v sign=%v encore=%v",
			gw.l8.walkChorusShown, gw.l8.walkChoiceShown, gw.l8.walkGoatShown, gw.l8.walkSignShown, gw.l8.walkEncoreShown)
	}
}

func TestLevel8AudioCalibrationAndVolumeSync(t *testing.T) {
	if l8LiveBaseGain < 0.35 || l8LiveBaseGain > 0.55 {
		t.Fatalf("expected calibrated l8LiveBaseGain in [0.35, 0.55], got %.2f", l8LiveBaseGain)
	}
	beep := buildL8CountBeepSFX(440.0, 0.11, 0.62)
	if len(beep) < 44100*0.10*4 {
		t.Fatalf("expected 16-bit stereo PCM beep buffer, got %d bytes", len(beep))
	}
	nonZero := false
	for _, b := range beep {
		if b != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatalf("expected non-silent countdown beep PCM")
	}
}

func TestLevel8EncoreCrestsAndFinaleIntensityTiers(t *testing.T) {
	// 1. Encore Crest spawns at ~45s, swoops fast (vx <= -290), escalates strictly across tiers 1..3,
	//    records trails, stays clamped in [128, 512], drives the vertical fill meter spring, caps
	//    finaleTier at 3, adds +175 each, and does NOT bloat OBJECTS/NATURE/SIGNS/SPECIALS.
	ge := newGame()
	ge.level = 8
	ge.l8 = newLevel8State(false)
	c1 := ge.l8.spawnEncoreCrest(1)
	c2 := ge.l8.spawnEncoreCrest(2)
	c3 := ge.l8.spawnEncoreCrest(3)
	if !(c1.vx > c2.vx && c2.vx > c3.vx) {
		t.Fatalf("expected strictly faster vx across tiers: c1=%.1f c2=%.1f c3=%.1f", c1.vx, c2.vx, c3.vx)
	}
	if !(c1.ampY < c2.ampY && c2.ampY < c3.ampY) {
		t.Fatalf("expected strictly wider ampY across tiers: c1=%.1f c2=%.1f c3=%.1f", c1.ampY, c2.ampY, c3.ampY)
	}
	if !(c1.zipsLeft < c2.zipsLeft && c2.zipsLeft < c3.zipsLeft) {
		t.Fatalf("expected strictly more zipsLeft across tiers: c1=%d c2=%d c3=%d", c1.zipsLeft, c2.zipsLeft, c3.zipsLeft)
	}

	ge.l8.ticks = 45 * 60
	ge.l8.nextGoatTick = 99999
	ge.l8.nextSignTick = 99999
	ge.l8.nextRelicTick = 99999
	ge.l8.nextLanternTick = 99999
	ge.l8.nextRoostTick = 99999
	ge.updateLevel8()
	if len(ge.l8.encores) != 1 || ge.l8.encores[0].vx > -290 {
		t.Fatalf("expected fast zippy Encore Crest at 45s, got %+v", ge.l8.encores)
	}
	ge.l8.encores[0].zipsLeft = 2
	ge.l8.encores[0].zipTimer = 1
	sawBurst := false
	for i := 0; i < 60 && len(ge.l8.encores) > 0; i++ {
		ge.l8.donkeyY = 0
		ge.updateLevel8()
		if len(ge.l8.encores) > 0 {
			ec := ge.l8.encores[0]
			if ec.burstTicks > 0 {
				sawBurst = true
			}
			if ec.y < 127.9 || ec.y > 512.1 {
				t.Fatalf("expected Encore Crest Y clamped inside [128,512], got %.2f", ec.y)
			}
			if ec.trailLen == 0 {
				t.Fatalf("expected non-empty comet trailLen after update tick %d", i)
			}
		}
	}
	if !sawBurst {
		t.Fatalf("expected Encore Crest to execute at least one zip burst")
	}

	if ge.l8.encoreMeterFill != 0 {
		t.Fatalf("expected initial encoreMeterFill=0, got %.3f", ge.l8.encoreMeterFill)
	}
	for tier := 1; tier <= 3; tier++ {
		ge.catchEncore(&l8EncoreActor{x: 300, baseY: 220, tierNum: tier})
		if ge.l8.finaleTier != tier {
			t.Fatalf("expected finaleTier=%d, got %d", tier, ge.l8.finaleTier)
		}
		if ge.l8.encoreMeterFlash <= 0 {
			t.Fatalf("expected encoreMeterFlash > 0 on tier %d catch", tier)
		}
		for i := 0; i < 45; i++ {
			ge.updateLevel8()
		}
		wantMin := float64(tier)/3.0 - 0.14
		if ge.l8.encoreMeterFill < wantMin {
			t.Fatalf("expected encoreMeterFill to spring toward %.2f, got %.3f", float64(tier)/3.0, ge.l8.encoreMeterFill)
		}
	}
	ge.catchEncore(&l8EncoreActor{x: 300, baseY: 220, tierNum: 3})
	if ge.l8.finaleTier != 3 || ge.score != 700 {
		t.Fatalf("expected finaleTier capped at 3 and 4*175=700 score, got tier=%d score=%d", ge.l8.finaleTier, ge.score)
	}
	if len(ge.run.objects) != 0 || len(ge.run.nature) != 0 || len(ge.run.signs) != 0 || len(ge.runSpecials()) != 0 {
		t.Fatalf("Encore Crests must not bloat trophy quadrants: obj=%d nat=%d sgn=%d spc=%d",
			len(ge.run.objects), len(ge.run.nature), len(ge.run.signs), len(ge.runSpecials()))
	}

	// 2. Verify all 4 Finale Send-Off Intensity Tiers (0..3).
	type tierExpect struct {
		tier     int
		winDur   int
		bonus    int
		maxStage int
		wantHarp bool
		wantChr  bool
		wantTimp bool
	}
	expects := []tierExpect{
		{0, 300, 500, 3, false, false, false},
		{1, 360, 750, 4, false, false, false},
		{2, 432, 1000, 5, true, true, false},
		{3, 510, 1500, 7, true, true, true},
	}
	prevEvents := 0
	for _, ex := range expects {
		gt := newGame()
		gt.level = 10
		gt.l8 = newComposerState(10, false)
		gt.l8.finaleTier = ex.tier
		gt.beginWinEnding(true)
		if gt.l8.winDurTicks != ex.winDur || gt.score != ex.bonus+l8FullSymphonyBonus || gt.run.l8FinaleTier != ex.tier {
			t.Fatalf("tier %d mismatch: dur=%d (want %d) score=%d (want %d) runTier=%d",
				ex.tier, gt.l8.winDurTicks, ex.winDur, gt.score, ex.bonus+l8FullSymphonyBonus, gt.run.l8FinaleTier)
		}
		for i := 0; i < ex.winDur; i++ {
			if gt.phase == phaseFinale {
				break
			}
			gt.updateLevel8()
		}
		if gt.phase != phaseFinale || !gt.finaleWon || gt.l8.winCodaStage != ex.maxStage {
			t.Fatalf("tier %d finish mismatch: phase=%v won=%v stage=%d (want %d)",
				ex.tier, gt.phase, gt.finaleWon, gt.l8.winCodaStage, ex.maxStage)
		}
		sawHarp, sawChr, sawTimp, sawPiano := false, false, false, false
		for _, ev := range gt.l8Composition.Events {
			switch ev.Inst {
			case chamber.InstHarp:
				sawHarp = true
			case chamber.InstChoir:
				sawChr = true
			case chamber.InstTimpani:
				sawTimp = true
			case chamber.InstPiano:
				sawPiano = true
			}
		}
		if sawHarp != ex.wantHarp || sawChr != ex.wantChr || sawTimp != ex.wantTimp || sawPiano {
			t.Fatalf("tier %d orchestration mismatch: harp=%v(%v) choir=%v(%v) timp=%v(%v) piano=%v",
				ex.tier, sawHarp, ex.wantHarp, sawChr, ex.wantChr, sawTimp, ex.wantTimp, sawPiano)
		}
		curEvents := len(gt.l8Composition.Events)
		if curEvents <= prevEvents {
			t.Fatalf("expected tier %d events (%d) > tier %d events (%d)", ex.tier, curEvents, ex.tier-1, prevEvents)
		}
		prevEvents = curEvents
	}
}

func TestLevel8ConsecutiveMeasureChorusRunsAndFrequentGoats(t *testing.T) {
	// Chorus chaining lives exclusively in Level 9 (Choral Heights).
	g := newGame()
	g.level = 9
	g.l8 = newComposerState(9, false)
	if len(g.l8.birds) == 0 {
		t.Fatalf("expected Level 9 Choral Heights initial bars to debut Chorus birds immediately, got 0")
	}
	seenFlocks := map[int]bool{}
	firstBirdTick, firstGoatTick, firstSignTick, firstChoiceTick := -1, -1, -1, -1
	for i := 0; i < 3800; i++ {
		if g.l8.level != 9 || g.l8.ending != l8EndNone {
			break
		}
		// Hold Donkey on the ground far below floating items and prevent collapse so onboarding order is observed cleanly.
		g.l8.donkeyY = 0
		g.l8.discord = 0
		g.l8.goatCurse = l8CurseNone
		g.l8.swirlyEyes = false
		g.updateLevel8()
		for _, b := range g.l8.birds {
			seenFlocks[b.flockID] = true
			if firstBirdTick < 0 {
				firstBirdTick = g.l8.ticks
			}
		}
		if firstGoatTick < 0 && len(g.l8.goats) > 0 {
			firstGoatTick = g.l8.ticks
		}
		if firstSignTick < 0 && len(g.l8.signs) > 0 {
			firstSignTick = g.l8.ticks
		}
		if firstChoiceTick < 0 {
			for _, sg := range g.l8.signs {
				if sg.choiceID > 0 {
					firstChoiceTick = g.l8.ticks
					break
				}
			}
			for _, rel := range g.l8.relics {
				if rel.choiceID > 0 {
					firstChoiceTick = g.l8.ticks
					break
				}
			}
		}
	}
	if len(seenFlocks) < 2 {
		t.Fatalf("expected >=2 distinct Chorus flocks spawned in L9, got %d", len(seenFlocks))
	}
	if !(firstBirdTick > 0 && firstBirdTick < firstGoatTick) {
		t.Fatalf("expected Chorus before Goat: bird=%d goat=%d", firstBirdTick, firstGoatTick)
	}
	if !(firstGoatTick < firstSignTick) {
		t.Fatalf("expected Goat < Sign: goat=%d sign=%d", firstGoatTick, firstSignTick)
	}

	// Verify Final Stretch (last 25% of ticks) surges to >=3 simultaneous staggered Goats (L10 5-movement).
	g5 := newGame()
	g5.level = 10
	g5.l8 = newComposerState(10, false)
	g5.l8.movement = 4
	g5.l8.ticks = (g5.l8.totalTicks * 3) / 4
	g5.l8.nextGoatTick = 0
	maxSim := 0
	for i := 0; i < 600; i++ {
		g5.l8.movementBars = 0
		g5.l8.donkeyY = -220
		g5.updateLevel8()
		if len(g5.l8.goats) > maxSim {
			maxSim = len(g5.l8.goats)
		}
	}
	if maxSim < 3 || !g5.l8.finalStretchAnnounced {
		t.Fatalf("expected Final Stretch multi-Goat surge (>=3 simultaneous, announced=true), got max=%d announced=%v", maxSim, g5.l8.finalStretchAnnounced)
	}

	// Verify catching all 4 birds of flock #1 while flock #2 has already spawned still awards the phrase bonus.
	g2 := newGame()
	g2.level = 9
	g2.l8 = newComposerState(9, false)
	g2.l8.spawnSongbirdFlock() // flock 1 (indices 0..3)
	g2.l8.spawnSongbirdFlock() // flock 2 (indices 4..7)
	for i := 0; i < 4; i++ {
		g2.catchSongbird(&g2.l8.birds[i])
	}
	if g2.run.l8Songbirds != 1 {
		t.Fatalf("expected phrase bonus (l8Songbirds=1) for flock #1 even after flock #2 spawned, got %d", g2.run.l8Songbirds)
	}
}

func TestLevel8ChorusHarmonicAndBeatSync(t *testing.T) {
	// Chorus birds belong to Level 9 (Choral Heights).
	g := newGame()
	g.level = 9
	g.l8 = newComposerState(9, false)

	// 1. currentChord() returns the live playingChord at playhead, not the 3-bars-ahead lookahead bar.
	lookaheadChord := g.l8.currentMovement().Chords[g.l8.barIndex%8]
	if g.l8.currentChord().Name == lookaheadChord.Name {
		t.Fatalf("expected playingChord (%s) to stay locked to playhead rather than lookahead bar (%s)",
			g.l8.currentChord().Name, lookaheadChord.Name)
	}

	// 2. Level 9 debuts beat-locked Chorus birds
	//    sharing exact beat X with Violin notes, consonant chord tones, identical scrollVX, and Key Shift +5.
	if len(g.l8.birds) == 0 {
		t.Fatalf("expected Level 9 initial bars to spawn beat-locked Chorus birds")
	}
	for i := 0; i < 3; i++ {
		g.l8.spawnMovementBar()
	}
	if len(g.l8.birds) == 0 {
		t.Fatalf("expected Bar 6 to spawn beat-locked Chorus birds")
	}
	b := g.l8.birds[0]
	var matchedMel *l8SongNote
	for i := range g.l8.songNotes {
		nt := &g.l8.songNotes[i]
		if nt.x == b.x && (nt.slot == l8SlotViolin || nt.slot == l8SlotCello || nt.slot == l8SlotBass || nt.inst == chamber.InstMoogLead) {
			matchedMel = nt
			if nt.slot == l8SlotViolin || nt.inst == chamber.InstMoogLead {
				break
			}
		}
	}
	if matchedMel == nil {
		t.Fatalf("expected measure Chorus bird at x=%.2f to share exact beat X with a melody note", b.x)
	}
	diff := b.midi - matchedMel.midi
	if diff < 0 {
		diff = -diff
	}
	if mod := diff % 12; mod == 1 || mod == 11 {
		t.Fatalf("expected consonant harmony (no minor 2nd/major 7th clash), bird=%d mel=%d", b.midi, matchedMel.midi)
	}
	dxBefore := matchedMel.x - b.x
	g.updateLevel8()
	dxAfter := matchedMel.x - g.l8.birds[0].x
	if dxAfter != dxBefore {
		t.Fatalf("expected bird and Violin note to scroll identically at scrollVX, dxBefore=%.4f dxAfter=%.4f", dxBefore, dxAfter)
	}

	origBirdMidi := g.l8.birds[0].midi
	g.activateMod(l8ModKeyShift, 300, 260, true)
	if g.l8.birds[0].midi != origBirdMidi+5 && g.l8.birds[0].midi != chamber.Catalog[chamber.InstChoir].MaxMidi {
		t.Fatalf("expected Key Shift +5 to transpose in-flight Chorus bird from %d to %d, got %d",
			origBirdMidi, origBirdMidi+5, g.l8.birds[0].midi)
	}

	// 3. Catching a Chorus bird ahead of playhead queues an unplayed note at exact beat X (NOT in flourish).
	g2 := newGame()
	g2.level = 9
	g2.l8 = newComposerState(9, false)
	earlyX := l8PlayheadX + 120
	early := &l8Songbird{x: earlyX, y: 260, flockID: 55, flockSize: 4, midi: 72, durTicks: 58, spriteName: "l1_fg_14"}
	g2.catchSongbird(early)
	if len(g2.l8.flourish) != 0 {
		t.Fatalf("expected zero immediate s.flourish entries for queued bird contact, got %+v", g2.l8.flourish)
	}
	foundEarly := false
	for _, nt := range g2.l8.songNotes {
		if nt.inst == chamber.InstChoir && nt.isChoirMel && !nt.played && nt.x == earlyX {
			foundEarly = true
		}
	}
	if !foundEarly {
		t.Fatalf("expected caught bird ahead of playhead to queue unplayed InstChoir note at x=%.1f", earlyX)
	}
}

func TestLevel8PacingSparserUpFrontAndBuildsTowardFinale(t *testing.T) {
	// Level 9 First Third (after onboarding timers pass): maxGroups=1, Orbs blocked, Signs unlocked, Chorus active.
	g := newGame()
	g.level = 9
	g.l8 = newComposerState(9, false)
	g.l8.movement = 0
	g.l8.ticks = 400
	g.l8.lastSpawnTick = 0
	g.l8.birdRestBars = 0
	g.l8.birdRunBars = 2
	g.l8.spawnMovementBar()
	g.l8.nextRelicTick = 99999
	g.l8.nextSignTick = 0
	g.l8.nextOrbTick = 0
	g.l8.nextRoostTick = 99999
	g.l8.nextGoatTick = 99999
	g.updateLevel8()
	if len(g.l8.signs) == 0 || len(g.l8.orbs) != 0 || len(g.l8.birds) == 0 {
		t.Fatalf("First Third (L9) should unlock signs, block orbs, and allow birds; got birds=%d signs=%d orbs=%d",
			len(g.l8.birds), len(g.l8.signs), len(g.l8.orbs))
	}

	// Level 10 Middle Third (Mov II, ticks=3600): unlocks Modifier Orbs and allows 2 concurrent non-bird groups.
	g2 := newGame()
	g2.level = 10
	g2.l8 = newComposerState(10, false)
	g2.l8.relics = nil // opening wall already resolved in mid-game
	g2.l8.playingVoices = [l8NumSlots]bool{true, true, false, false}
	g2.l8.l10NextJoinBar = 99
	g2.l8.movement = 1
	g2.l8.ticks = 3600
	g2.l8.lastSpawnTick = 0
	g2.l8.nextRelicTick = 99999
	g2.l8.nextSignTick = 99999
	g2.l8.nextOrbTick = 0
	g2.l8.nextRoostTick = 99999
	g2.l8.nextGoatTick = 99999
	g2.updateLevel8()
	if len(g2.l8.orbs) == 0 {
		t.Fatalf("Middle Third (Mov II) should unlock Modifier Orbs")
	}

	// Level 10 Final Third (Mov V, ticks=6600): permits up to 3 concurrent sky groups at full pace.
	g5 := newGame()
	g5.level = 10
	g5.l8 = newComposerState(10, false)
	g5.l8.movement = 4
	g5.l8.ticks = 6600
	g5.l8.nextGoatTick = 99999
	g5.l8.nextBirdTick = 0
	g5.l8.nextRelicTick = 0
	g5.l8.nextSignTick = 0
	g5.l8.nextOrbTick = 0
	g5.l8.nextLanternTick = 99999
	g5.l8.lastSpawnTick = -200
	for i := 0; i < 400 && g5.l8.activeSkyGroups() < 3; i++ {
		g5.l8.movementBars = 0
		g5.updateLevel8()
	}
	if g5.l8.activeSkyGroups() < 2 {
		t.Fatalf("Movement V should allow multiple concurrent sky groups, got %d", g5.l8.activeSkyGroups())
	}
}

func TestTrophyRoomVoiceKeysAndMusicSyncDance(t *testing.T) {
	g := newGame()
	g.level = 8
	g.run.signs = []sceneProp{
		{kind: propSign, text: "SOLO CUT", fromL8: true},
		{kind: propSign, text: "PIZZICATO RUSH", fromL8: true},
		{kind: propSign, text: "VELVET ECHO", fromL8: true},
		{kind: propSign, text: "KEY SHIFT +5", fromL8: true},
		{kind: propSign, text: "SOLO VIOLIN", fromL8: true},
		{kind: propSign, text: "SOLO CELLO", fromL8: true},
		{kind: propSign, text: "SOLO BASS", fromL8: true},
		{kind: propSign, text: "RISING LIFT", fromL8: true},
		{kind: propSign, text: "WALTZ SWAY", fromL8: true},
		{kind: propSign, text: "DARK DRAMA", fromL8: true},
		{kind: propSign, text: "SPICCATO DANCE", fromL8: true},
		{kind: propSign, text: "VIOLIN CELLO DUO", fromL8: true},
		{kind: propSign, text: "BASS PIZZ DUO", fromL8: true},
		{kind: propSign, text: "VIOLIN PIZZ DUO", fromL8: true},
		{kind: propSign, text: "CELLO BASS DUO", fromL8: true},
	}
	g.run.nature = []sceneProp{{kind: propPerson, spriteName: "l1_fg_14", fromL8: true}}
	for _, key := range l8ChorusObjectPool {
		g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: key, fromL8: true})
	}
	g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: "l5_fg_21", fromL8: true})
	g.run.hearts = 1
	g.run.roosters = 1
	g.run.l8Lanterns = 1
	g.run.l8Orbs = 1
	g.run.l8Songbirds = 1
	g.run.l8LeapedGoats = 1
	g.run.l8LeadUsed[l8SlotBass] = true
	g.run.l8LeadUsed[l8SlotCello] = true
	g.run.l8LeadUsed[l8SlotViolin] = true
	g.run.l8LeadUsed[l8SlotPerc] = true
	g.run.l8SymphonyWon = true

	for _, tr := range g.buildTrophies() {
		if tr.voiceKey == "" {
			t.Fatalf("expected non-empty voiceKey for trophy %q", tr.caption)
		}
		path := "assets/audio/trophyvo/" + tr.voiceKey + ".ogg"
		f, err := embeddedAssets.Open(path)
		if err != nil {
			t.Fatalf("missing embedded trophy VO %s for %q: %v", path, tr.caption, err)
		}
		_ = f.Close()
	}

	g.l8Composition = chamber.Composition{
		Title:      "Dance Test",
		TotalTicks: 180,
		Events: []chamber.RecordedEvent{
			{Tick: 1, Inst: chamber.InstContrabass, Midi: 38, Vel: 112, DurTicks: 30},
			{Tick: 2, Inst: chamber.InstViolin, Midi: 76, Vel: 110, DurTicks: 30},
			{Tick: 3, Inst: chamber.InstChoir, Midi: 78, Vel: 118, DurTicks: 40},
		},
	}
	g.enterTrophyRoom()
	startPhase := g.trophyDancePhase
	for i := 0; i < 12; i++ {
		g.updateTrophyRoom(false)
	}
	if g.trophyBassPos <= 0.05 {
		t.Fatalf("expected positive damped bass spring bounce, got %.3f", g.trophyBassPos)
	}
	if g.trophyMelodyPitch <= 0.55 {
		t.Fatalf("expected melody contour glide to rise toward high MIDI 76/78, got %.3f", g.trophyMelodyPitch)
	}
	if g.trophyChoirEnv <= 0.4 {
		t.Fatalf("expected choir envelope swell, got %.3f", g.trophyChoirEnv)
	}
	if g.trophyDancePhase <= startPhase {
		t.Fatalf("expected trophyDancePhase to advance, start=%.3f cur=%.3f", startPhase, g.trophyDancePhase)
	}
	if g.trophyMusicGain > 0.50 {
		t.Fatalf("expected lighter Trophy Room music gain (<=0.50) under VO, got %.3f", g.trophyMusicGain)
	}
}

func TestLevel8GoatTimeDragTimeWarpAndOutOfTune(t *testing.T) {
	if len(quartetSF2) == 0 {
		t.Skip("quartetSF2 not embedded in this build")
	}
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
	if err != nil {
		t.Fatalf("parse SF2: %v", err)
	}
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	g.l8Ensemble = chamber.NewEnsemble(sf, false)
	g.l8Ensemble.Trigger(chamber.InstContrabass, 40, 96, 60, false)
	g.l8Ensemble.Trigger(chamber.InstCello, 52, 96, 60, false)

	baseSpeed := g.l8.currentMovement().ScrollSpeed

	// 1. TIME DRAG slows scrollVX below 0.60 * baseSpeed.
	g.l8.goatCurse = l8CurseDrag
	g.l8.curseTicks = 300
	for i := 0; i < 90; i++ {
		g.updateLevel8()
	}
	if -g.l8.scrollVX >= baseSpeed*0.60 {
		t.Fatalf("expected TIME DRAG scroll speed < %.1f, got %.1f", baseSpeed*0.60, -g.l8.scrollVX)
	}

	// 2. TIME WARP swings timeWarpMult both below 0.65 and above 1.20.
	g.l8.goatCurse = l8CurseShatter
	g.l8.curseTicks = 300
	minMult, maxMult := 9.0, 0.0
	for i := 0; i < 160; i++ {
		g.updateLevel8()
		if g.l8.timeWarpMult < minMult {
			minMult = g.l8.timeWarpMult
		}
		if g.l8.timeWarpMult > maxMult {
			maxMult = g.l8.timeWarpMult
		}
	}
	if minMult >= 0.65 || maxMult <= 1.20 {
		t.Fatalf("expected TIME WARP mult swing (<0.65 and >1.20), got min=%.2f max=%.2f", minMult, maxMult)
	}

	// 3. OUT OF TUNE applies opposite-sign persistent detune on the active level's Bass vs Cello/Pad slot, and Lantern clears it.
	g.l8.goatCurse = l8CurseDetune
	g.l8.curseTicks = 300
	g.updateLevel8()
	slots := g.l8.levelSlots()
	bassInst := slots[l8SlotBass].inst
	midInst := slots[l8SlotCello].inst
	bassDet := g.l8Ensemble.DetuneOf(bassInst)
	celloDet := g.l8Ensemble.DetuneOf(midInst)
	if bassDet >= 0 || celloDet <= 0 {
		t.Fatalf("expected opposite-sign OUT OF TUNE detune (%v<0, %v>0), got bass=%.0f mid=%.0f", bassInst, midInst, bassDet, celloDet)
	}
	g.catchLantern(&l8Lantern{x: 300, y: 260})
	if g.l8Ensemble.DetuneOf(bassInst) != 0 || g.l8Ensemble.DetuneOf(midInst) != 0 {
		t.Fatalf("expected Lantern to reset all detune to 0")
	}
}

func TestLevel8CompositionRenderWAV(t *testing.T) {
	if len(quartetSF2) == 0 {
		t.Skip("quartetSF2 not embedded in this build")
	}
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
	if err != nil {
		t.Fatalf("parse SF2: %v", err)
	}
	comp := chamber.Composition{
		Title:      "Unit Test Suite",
		TotalTicks: 90,
		Events: []chamber.RecordedEvent{
			{Tick: 0, Inst: chamber.InstContrabass, Midi: 38, Vel: 100, DurTicks: 60},
			{Tick: 20, Inst: chamber.InstHarp, Midi: 62, Vel: 104, DurTicks: 40},
		},
	}
	wav, err := chamber.RenderWAV(sf, comp)
	if err != nil || len(wav) <= 44 || string(wav[0:4]) != "RIFF" {
		t.Fatalf("expected valid RIFF WAVE output, err=%v len=%d", err, len(wav))
	}
}

func TestLevel8PureMusicAndTrophyRoomNoDuckOrSFX(t *testing.T) {
	// 1. Verify transient interaction cues do NOT enter l8Composition.Events,
	//    while Chorus songbird hits & Velvet Echo playhead string echoes DO enter it.
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	g.l8.songNotes = nil
	g.l8.barLines = nil
	// Queue transient hit cues: jump blip, Solo Relic preview, Goat-hit Piano/Timpani crash.
	g.l8.queueFlourish(0, chamber.InstPizzicato, 64, 90, 20, false, l8SlotPerc)
	g.l8.queueFlourish(0, chamber.InstPiano, 61, 116, 38, false, l8SlotPerc)
	g.l8.queueFlourish(0, chamber.InstTimpani, 38, 118, 42, false, l8SlotPerc)
	g.catchSoloRelic(&l8SoloRelic{x: l8PlayheadX, y: 260, slot: l8SlotCello})
	// Queue genuine musical parts: Chorus songbird hit + Velvet Echo playhead string echo.
	g.catchSongbird(&l8Songbird{x: l8PlayheadX, y: 240, midi: 74, durTicks: 50, flockID: 1, flockSize: 2})
	g.l8.modKind = l8ModEcho
	g.l8.modTicks = 300
	g.l8.addSongNoteEx(l8SlotViolin, chamber.InstViolin, l8PlayheadX-2, 69, 48, 100, true, false, false)

	for i := 0; i < 45; i++ {
		g.updateLevel8()
	}
	sawChoir, sawViolinEcho, sawTransient := false, false, false
	violinCount := 0
	for _, ev := range g.l8Composition.Events {
		switch ev.Inst {
		case chamber.InstChoir:
			sawChoir = true
		case chamber.InstViolin:
			violinCount++
		case chamber.InstPiano, chamber.InstTimpani, chamber.InstPizzicato:
			sawTransient = true
		}
	}
	if violinCount >= 3 {
		sawViolinEcho = true // original score note + 2 Velvet Echo repeats
	}
	if sawTransient {
		t.Fatalf("expected ZERO transient hit cues (Piano/Timpani/Pizzicato) in recorded song, got %+v", g.l8Composition.Events)
	}
	if !sawChoir || !sawViolinEcho {
		t.Fatalf("expected Chorus (%v) and Velvet Echo violin repeats (count=%d) in recorded song", sawChoir, violinCount)
	}

	// 2. Verify applyLiveMix does NOT trim/duck string volumes when choirSurgeTicks > 0.
	if len(quartetSF2) > 0 {
		sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
		if err != nil {
			t.Fatalf("parse SF2: %v", err)
		}
		renderSum := func(surge int) float64 {
			st := newLevel8State(false)
			st.choirSurgeTicks = surge
			ens := chamber.NewEnsemble(sf, false)
			st.applyLiveMix(ens)
			ens.Trigger(chamber.InstViolin, 69, 108, 40, true)
			ens.Trigger(chamber.InstCello, 50, 108, 40, true)
			buf := make([]byte, 4096)
			_, _ = ens.Read(buf)
			var sum float64
			for i := 0; i+1 < len(buf); i += 2 {
				sample := int16(buf[i]) | int16(buf[i+1])<<8
				sum += float64(sample) * float64(sample)
			}
			return sum
		}
		rmsBase := renderSum(0)
		rmsSurge := renderSum(72)
		if rmsBase > 0 && math.Abs(rmsSurge-rmsBase) > rmsBase*0.01 {
			t.Fatalf("expected applyLiveMix NOT to duck strings during choirSurgeTicks (base=%.1f surge=%.1f)", rmsBase, rmsSurge)
		}
	}

	// 3. Verify Trophy Room with Level 8 composition:
	//    - emits zero "life_appear" / "tally_done" chimes
	//    - holds trophyMusicGain steady at l8LiveBaseGain
	//    - toggleTrophyVO() toggles trophyVOMuted without stopping Level 8 replay
	//    - enterTrophyRoom() resets trophyVOMuted to false
	gt := newGame()
	gt.run.objects = []sceneProp{{kind: propObject, spriteName: "l2_fg_12", fromL8: true}}
	gt.run.nature = []sceneProp{{kind: propPerson, spriteName: "l1_fg_14", fromL8: true}}
	gt.l8Composition = chamber.Composition{
		Title:      "Pure Suite",
		TotalTicks: 180,
		Events: []chamber.RecordedEvent{
			{Tick: 1, Inst: chamber.InstContrabass, Midi: 38, Vel: 100, DurTicks: 30},
			{Tick: 10, Inst: chamber.InstViolin, Midi: 69, Vel: 104, DurTicks: 30},
		},
	}
	gt.trophyVOMuted = true
	gt.enterTrophyRoom()
	if gt.trophyVOMuted {
		t.Fatalf("expected enterTrophyRoom to reset trophyVOMuted to false")
	}
	if len(gt.trophies) < 2 {
		t.Fatalf("expected >=2 trophies, got %d", len(gt.trophies))
	}
	gt.toggleTrophyVO()
	if !gt.trophyVOMuted {
		t.Fatalf("expected toggleTrophyVO to set trophyVOMuted=true")
	}
	gt.toggleTrophyVO()
	if gt.trophyVOMuted {
		t.Fatalf("expected second toggleTrophyVO to set trophyVOMuted=false")
	}
	for i := 0; i < (len(gt.trophies)+1)*trophyShowTicks; i++ {
		gt.updateTrophyRoom(false)
		if gt.trophyMusicGain != l8TrophyBaseGain {
			t.Fatalf("expected steady trophyMusicGain=%.2f with zero ducking, got %.3f", l8TrophyBaseGain, gt.trophyMusicGain)
		}
		if gt.trophiesDone() {
			break
		}
	}
	if !gt.trophiesDone() {
		t.Fatalf("expected Trophy Room to finish iterating all trophies")
	}
	for _, ev := range gt.events {
		if ev == "life_appear" || ev == "tally_done" {
			t.Fatalf("expected zero %q game SFX during Level 8 Trophy Room playback, got %v", ev, gt.events)
		}
	}

	// 4. Verify Trophy Room trims excessive leading preroll, resets all muted voice volumes on replay,
	//    and runs async WAV export with immediate busy status + cleanup.
	if len(quartetSF2) > 0 {
		sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
		if err != nil {
			t.Fatalf("parse SF2: %v", err)
		}
		gx := newGame()
		gx.level = 10
		gx.l8 = newComposerState(10, false)
		gx.l8Ensemble = chamber.NewEnsemble(sf, false)
		gx.l8Ensemble.Prewarm(chamber.InstContrabass, chamber.InstCello, chamber.InstViola, chamber.InstViolin, chamber.InstPizzicato)
		gx.catchSoloRelic(&l8SoloRelic{x: l8PlayheadX, y: 260, slot: l8SlotCello})
		gx.l8Ensemble.SetVolume(chamber.InstViolin, 0)
		gx.l8Composition = chamber.Composition{
			Title:      "Async Export Suite",
			TotalTicks: 90,
			Events: []chamber.RecordedEvent{
				{Tick: 48, Inst: chamber.InstContrabass, Midi: 38, Vel: 100, DurTicks: 30},
				{Tick: 60, Inst: chamber.InstViolin, Midi: 69, Vel: 104, DurTicks: 30},
			},
		}
		gx.enterTrophyRoom()
		if gx.l8ReplayTick != 36 {
			t.Fatalf("expected l8ReplayTick trimmed to 36 (48-12), got %d", gx.l8ReplayTick)
		}
		for _, id := range []chamber.InstrumentID{chamber.InstContrabass, chamber.InstCello, chamber.InstViola, chamber.InstViolin, chamber.InstPizzicato} {
			if vol := gx.l8Ensemble.VolumeOf(id); vol != 118 {
				t.Fatalf("expected startL8Audio ResetAllVolumes to restore inst %d to 118, got %d", id, vol)
			}
		}

		gx.triggerCompositionExport()
		if !gx.exportBusy || gx.exportPrepTicks <= 0 || !strings.HasPrefix(gx.exportStatus, "SAVING .MP3") {
			t.Fatalf("expected immediate exportBusy=true, prepTicks>0, SAVING .MP3 status; got busy=%v prep=%d status=%q",
				gx.exportBusy, gx.exportPrepTicks, gx.exportStatus)
		}
		for steps := 0; gx.exportBusy && steps < 5000; steps++ {
			gx.pollCompositionExport()
		}
		if gx.exportBusy {
			t.Fatalf("incremental MP3 export did not finish before step cap")
		}
		if gx.exportProgress != 1.0 {
			t.Fatalf("expected exportProgress=1.0, got %.3f", gx.exportProgress)
		}
		if !strings.HasPrefix(gx.exportStatus, "SAVED: ") || !strings.HasSuffix(gx.exportStatus, ".mp3") {
			t.Fatalf("expected SAVED: <path>.mp3 status, got %q", gx.exportStatus)
		}
		savedPath := strings.TrimPrefix(gx.exportStatus, "SAVED: ")
		rawMP3, err := os.ReadFile(savedPath)
		if err != nil || len(rawMP3) <= 4000 || rawMP3[0] != 0xFF || (rawMP3[1]&0xE0) != 0xE0 {
			t.Fatalf("expected valid saved MP3 file at %q (len=%d err=%v)", savedPath, len(rawMP3), err)
		}
		_ = os.Remove(savedPath)
	}
}

func TestLevel8SpaceRockModsSparserChoicesAndSkySpectacles(t *testing.T) {
	// 1. Verify the 3 new Explosions-in-the-Sky modifiers last 15s, do NOT record orb-touch previews,
	//    and DO record additive harmonic/tremolo/drone layers on playhead note triggers.
	cases := []struct {
		mod      l8ModKind
		inst     chamber.InstrumentID
		midi     int32
		wantInst chamber.InstrumentID
	}{
		{l8ModShimmer, chamber.InstViolin, 69, chamber.InstHarp},
		{l8ModTremolo, chamber.InstViolin, 69, chamber.InstPizzicato},
		{l8ModHorizon, chamber.InstContrabass, 38, chamber.InstViola},
	}
	for _, tc := range cases {
		g := newGame()
		g.level = 8
		g.l8 = newLevel8State(false)
		g.l8.songNotes = nil
		g.l8.barLines = nil
		g.activateMod(tc.mod, 320, 260, true)
		if g.l8.modKind != tc.mod || g.l8.modTicks != 15*60 {
			t.Fatalf("mod %v expected modTicks=900 (15s), got kind=%v ticks=%d", tc.mod, g.l8.modKind, g.l8.modTicks)
		}
		// Advance preview flourishes without any score notes -> must stay 0 recorded events.
		for i := 0; i < 40; i++ {
			g.updateLevel8()
		}
		if len(g.l8Composition.Events) != 0 {
			t.Fatalf("mod %v expected 0 preview cues recorded into composition, got %+v", tc.mod, g.l8Composition.Events)
		}
		// Trigger a real score note at the playhead -> additive space-rock layer MUST record.
		slot := l8SlotViolin
		if tc.inst == chamber.InstContrabass {
			slot = l8SlotBass
		}
		g.l8.addSongNoteEx(slot, tc.inst, l8PlayheadX-2, tc.midi, 48, 100, true, false, false)
		for i := 0; i < 40; i++ {
			g.updateLevel8()
		}
		foundLayer := false
		for _, ev := range g.l8Composition.Events {
			if ev.Inst == tc.wantInst {
				foundLayer = true
				break
			}
		}
		if !foundLayer {
			t.Fatalf("mod %v expected recorded additive layer inst %v, got %+v", tc.mod, tc.wantInst, g.l8Composition.Events)
		}
	}

	// 2. Verify interactive background Sky Spectacles: pure visual joy, zero music/trophy disruption.
	gs := newGame()
	gs.level = 8
	gs.l8 = newLevel8State(false)
	gs.l8.songNotes = nil
	gs.l8.barLines = nil
	gs.catchSkyTrigger(&l8SkyTrigger{x: 300, y: 240, kind: l8SkyFirework})
	if len(gs.l8.fireworks) != 4 {
		t.Fatalf("expected 4 firework rockets launched, got %d", len(gs.l8.fireworks))
	}
	gs.catchSkyTrigger(&l8SkyTrigger{x: 300, y: 240, kind: l8SkyAurora})
	if gs.l8.auroraTicks <= 0 || len(gs.l8.farMotes) == 0 {
		t.Fatalf("expected auroraTicks > 0 and farMotes spawned after Aurora catch, ticks=%d motes=%d", gs.l8.auroraTicks, len(gs.l8.farMotes))
	}
	gs.catchSkyTrigger(&l8SkyTrigger{x: 300, y: 240, kind: l8SkyMeteor})
	if gs.l8.meteorTicks <= 0 {
		t.Fatalf("expected meteorTicks > 0 after Starfall catch")
	}
	gs.catchSkyTrigger(&l8SkyTrigger{x: 300, y: 240, kind: l8SkyLanterns})
	if len(gs.l8.skyLanterns) != 14 {
		t.Fatalf("expected 14 rising sky lanterns, got %d", len(gs.l8.skyLanterns))
	}
	hasFarL, hasMidL := false, false
	for _, l := range gs.l8.skyLanterns {
		if l.layer == 0 {
			hasFarL = true
		} else if l.layer == 1 {
			hasMidL = true
		}
	}
	if !hasFarL || !hasMidL {
		t.Fatalf("expected sky lanterns split across both Far (layer=0) and Mid (layer=1), far=%v mid=%v", hasFarL, hasMidL)
	}
	gs.catchSkyTrigger(&l8SkyTrigger{x: 300, y: 240, kind: l8SkyBloom})
	if len(gs.l8.midPlants) != 10 {
		t.Fatalf("expected 10 growing midground plants after Wild Bloom catch, got %d", len(gs.l8.midPlants))
	}
	if gs.score != 125 || gs.l8.modKind != l8ModNone || gs.l8.flourishMode != l8BreakNone {
		t.Fatalf("sky triggers should only add +125 score and zero music changes: score=%d mod=%v fl=%v",
			gs.score, gs.l8.modKind, gs.l8.flourishMode)
	}
	if len(gs.run.objects) != 0 || len(gs.run.nature) != 0 || len(gs.run.signs) != 0 || len(gs.runSpecials()) != 0 {
		t.Fatalf("sky triggers must not pollute trophy quadrants")
	}
	maxSparks := 0
	totalBursts := 0
	sawMeteor := false
	for i := 0; i < 100; i++ {
		b, sm := gs.l8.updateSkySpectacles()
		totalBursts += b
		if sm {
			sawMeteor = true
		}
		if len(gs.l8.fwSparks) > maxSparks {
			maxSparks = len(gs.l8.fwSparks)
		}
	}
	if totalBursts <= 0 {
		t.Fatalf("expected updateSkySpectacles to report fwBursts > 0 when rockets explode")
	}
	if maxSparks <= 40 {
		t.Fatalf("expected firework rockets to burst into >40 weeping-willow sparks, max=%d", maxSparks)
	}
	if !sawMeteor {
		t.Fatalf("expected meteor shower to spawn meteors while meteorTicks > 0")
	}
	if len(gs.l8.midPlants) == 0 || gs.l8.midPlants[0].growProg < 0.99 {
		t.Fatalf("expected midground plants to grow smoothly to 1.0, got %+v", gs.l8.midPlants)
	}
	if len(gs.l8Composition.Events) != 0 {
		t.Fatalf("expected zero composition events from background sky spectacles, got %d", len(gs.l8Composition.Events))
	}

	// Verify Finale Rooster catch triggers Donkey look-at-us tongue-waggle celebration.
	gs.catchEncore(&l8EncoreActor{x: 300, baseY: 220, tierNum: 1})
	if gs.l8.celebrateTicks <= 0 {
		t.Fatalf("expected catchEncore to set celebrateTicks > 0 for Donkey tongue waggle")
	}

	// Verify all new procedural Level 8 SFX buffers are non-empty 16-bit stereo PCM.
	if len(buildL8GoatWhooshSFX()) == 0 || len(buildL8GoatGrazeSFX()) == 0 || len(buildL8FireworkLaunchSFX()) == 0 {
		t.Fatalf("expected non-empty procedural whoosh/graze/launch SFX buffers")
	}
	for i, buf := range buildL8FireworkBurstBank() {
		if len(buf) == 0 {
			t.Fatalf("expected non-empty firework burst bank buffer %d", i)
		}
	}
}

func TestStraightRGBAPremultipliedAndFontsLoaded(t *testing.T) {
	c := straightRGBA(255, 240, 200, 40)
	if c.R > c.A || c.G > c.A || c.B > c.A || c.A != 40 {
		t.Fatalf("straightRGBA broke premultiplied invariant: %+v", c)
	}
	f := loadFonts()
	if f == nil || f.hudLabel == nil || f.hudValue == nil || f.label == nil ||
		f.title == nil || f.subtitle == nil || f.signItalic == nil || f.signCaps == nil || f.signMono == nil {
		t.Fatalf("expected all 8 embedded font faces non-nil, got %+v", f)
	}
}

func TestLevel8DualChorusForkAndLockout(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	s := g.l8
	s.birds = nil
	s.chorusModeCycle = 0
	chd := s.currentChord()

	// Mode 0: High single
	s.spawnMeasureChorus(800, chd, 0, 0, 0, l8StyleNormal)
	if len(s.birds) == 0 {
		t.Fatalf("expected mode 0 high chorus birds")
	}
	for _, b := range s.birds {
		if b.isLow || b.forkID != 0 {
			t.Fatalf("expected mode 0 standalone high chorus, got %+v", b)
		}
	}

	// Mode 1: Dual High + Low Fork with shared Rejoin note
	s.birds = nil
	s.spawnMeasureChorus(800, chd, 0, 0, 0, l8StyleNormal)
	var highCnt, lowCnt, rejoinCnt int
	var forkID int
	var firstHighIdx = -1
	for i, b := range s.birds {
		if b.forkID <= 0 {
			t.Fatalf("expected forkID > 0 on mode 1 dual fork, got %+v", b)
		}
		forkID = b.forkID
		switch b.track {
		case 1:
			highCnt++
			if firstHighIdx < 0 {
				firstHighIdx = i
			}
			if b.isLow || b.y > 260 {
				t.Fatalf("expected high track upper Y <= 260 and !isLow, got %+v", b)
			}
		case 2:
			lowCnt++
			if !b.isLow || b.midi > 57 || b.y < 360 {
				t.Fatalf("expected low track midi <= 57, y >= 360, isLow=true, got %+v", b)
			}
		case 0:
			rejoinCnt++
		}
	}
	if highCnt == 0 || highCnt != lowCnt || rejoinCnt != 1 {
		t.Fatalf("expected balanced dual fork + 1 rejoin note, got high=%d low=%d rejoin=%d", highCnt, lowCnt, rejoinCnt)
	}

	// Catching a High note locks out ALL Low notes in the fork while keeping remaining High + Rejoin active.
	s.chorusCombo = 0
	g.catchSongbird(&s.birds[firstHighIdx])
	remHigh, remLow, remRejoin, dismissedLow := 0, 0, 0, 0
	for _, b := range s.birds {
		if b.forkID != forkID {
			continue
		}
		if b.track == 2 && b.dismissed && b.caught {
			dismissedLow++
		} else if b.track == 2 && !b.caught {
			remLow++
		} else if b.track == 1 && !b.caught {
			remHigh++
		} else if b.track == 0 && !b.caught {
			remRejoin++
		}
	}
	if dismissedLow != lowCnt || remLow != 0 || remHigh != highCnt-1 || remRejoin != 1 {
		t.Fatalf("high pick lockout mismatch: dismissedLow=%d/%d remLow=%d remHigh=%d remRejoin=%d",
			dismissedLow, lowCnt, remLow, remHigh, remRejoin)
	}

	// Dismissed rival notes scrolling past playhead MUST NOT reset chorusCombo.
	for i := range s.birds {
		if s.birds[i].dismissed {
			s.birds[i].x = l8PlayheadX - 80
		}
	}
	s.nextGoatTick = 99999
	s.nextBirdTick = 99999
	s.nextRelicTick = 99999
	s.nextSignTick = 99999
	s.nextRoostTick = 99999
	s.nextOrbTick = 99999
	s.nextLanternTick = 99999
	g.updateLevel8()
	if s.chorusCombo != 1 {
		t.Fatalf("expected dismissed rival notes NOT to reset chorusCombo (want 1), got %d", s.chorusCombo)
	}

	// Mode 2: Standalone Low Chorus
	s.birds = nil
	s.spawnMeasureChorus(800, chd, 0, 0, 0, l8StyleNormal)
	if len(s.birds) == 0 {
		t.Fatalf("expected mode 2 low chorus birds")
	}
	for _, b := range s.birds {
		if !b.isLow || b.forkID != 0 || b.midi > 57 || b.y < 360 {
			t.Fatalf("expected standalone low chorus (midi<=57, y>=360), got %+v", b)
		}
	}

	// Mode 3: Dual fork again — catching a Low note locks out ALL High notes while keeping Low + Rejoin active.
	s.birds = nil
	s.spawnMeasureChorus(800, chd, 0, 0, 0, l8StyleNormal)
	firstLowIdx := -1
	for i, b := range s.birds {
		if b.track == 2 {
			firstLowIdx = i
			break
		}
	}
	if firstLowIdx < 0 {
		t.Fatalf("expected mode 3 dual fork to contain a low track bird")
	}
	g.catchSongbird(&s.birds[firstLowIdx])
	for _, b := range s.birds {
		if b.track == 1 && (!b.caught || !b.dismissed) {
			t.Fatalf("expected high track locked out after picking low, got %+v", b)
		}
		if b.track == 0 && b.caught {
			t.Fatalf("expected shared rejoin note kept active after picking low, got %+v", b)
		}
	}
}

func TestLevel8ThreePhraseChorusMagnetNoGoatShield(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	s := g.l8
	s.nextGoatTick = 99999
	s.nextBirdTick = 99999
	s.nextRelicTick = 99999
	s.nextSignTick = 99999
	s.nextRoostTick = 99999
	s.nextOrbTick = 99999
	s.nextLanternTick = 99999

	// Catch 11 continuous chorus notes -> no magnet yet, combo == 11.
	for i := 0; i < 11; i++ {
		b := &l8Songbird{x: l8PlayheadX, y: 220, flockID: 77 + i/4, flockSize: 4, stepIdx: i % 4, midi: 69, durTicks: 50}
		g.catchSongbird(b)
	}
	if s.chorusCombo != 11 || s.chorusMagnetTicks != 0 {
		t.Fatalf("expected combo=11 and no magnet yet, got combo=%d mag=%d", s.chorusCombo, s.chorusMagnetTicks)
	}

	// Miss an active non-dismissed chorus note -> resets combo to 0.
	s.birds = []l8Songbird{{x: l8PlayheadX - 80, y: 220, flockID: 80, flockSize: 4, stepIdx: 3, midi: 71, durTicks: 50}}
	g.updateLevel8()
	if s.chorusCombo != 0 {
		t.Fatalf("expected missed active chorus note to reset chorusCombo to 0, got %d", s.chorusCombo)
	}

	// Catch 12 continuous chorus notes (3 full phrases) -> unlocks 15s Rooster & Visual Sky Magnet.
	for i := 0; i < 12; i++ {
		b := &l8Songbird{x: l8PlayheadX, y: 410, flockID: 90 + i/4, flockSize: 4, stepIdx: i % 4, isLow: true, midi: 50, durTicks: 50}
		g.catchSongbird(b)
	}
	if s.chorusCombo != 12 || s.chorusMagnetTicks != l8ChorusMagnetDurTicks {
		t.Fatalf("expected combo=12 and chorusMagnetTicks=%d, got combo=%d mag=%d", l8ChorusMagnetDurTicks, s.chorusCombo, s.chorusMagnetTicks)
	}

	// Magnet pulls Movement Roosters, Finale Roosters, and Visual Sky Triggers toward Donkey,
	// while leaving Orbs, Signs, and Goats unpulled.
	s.roosters = []l8Rooster{{x: 700, y: 180, vx: -158}}
	s.encores = []l8EncoreActor{{x: 720, y: 200, baseY: 200, vx: -300, tierNum: 1}}
	s.skyTriggers = []l8SkyTrigger{{x: 680, y: 170, vx: -162, kind: l8SkyFirework}}
	s.orbs = []l8Orb{{x: 700, y: 180, vx: -140, kind: l8ModEcho}}
	s.signs = []l8SignActor{{x: 700, y: 180, vx: -144}}
	for i := 0; i < 3; i++ {
		g.updateLevel8()
	}
	if s.roosters[0].x >= 675 || s.encores[0].x >= 698 || s.skyTriggers[0].x >= 655 {
		t.Fatalf("expected magnet to pull rooster/encore/skyTrigger sharply left toward Donkey, got r=%.1f e=%.1f st=%.1f",
			s.roosters[0].x, s.encores[0].x, s.skyTriggers[0].x)
	}
	if math.Abs(s.orbs[0].x-(700-3*140*stepSec)) > 1.0 || math.Abs(s.signs[0].x-(700-3*144*stepSec)) > 1.0 {
		t.Fatalf("expected orbs and signs NOT pulled by magnet, got orb=%.2f sign=%.2f", s.orbs[0].x, s.signs[0].x)
	}

	// Colliding with a charging Goat while magnet is active MUST still inflict full penalty/curse/swirlyEyes.
	g.score = 200
	s.discord = 0
	s.goats = []l8GoatActor{{x: l8PlayheadX + 10, y: l8DonkeyBaseY + s.donkeyY, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.updateLevel8()
	if s.discord <= 0.25 || s.goatCurse == l8CurseNone || !s.swirlyEyes || g.run.l8GoatHits != 1 || g.score != 100 {
		t.Fatalf("expected Goat hit NOT blocked by magnet: discord=%.2f curse=%v swirly=%v hits=%d score=%d",
			s.discord, s.goatCurse, s.swirlyEyes, g.run.l8GoatHits, g.score)
	}
}

func TestLevel8ExaggeratedFireworksAndFlowingSkyParticles(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	s := g.l8
	s.songNotes = nil
	s.barLines = nil

	// Single rocket burst produces >=40 sparks, an l8FWFlash, and crackle sub-bursts.
	s.fireworks = []l8Firework{{x: 640, y: 180, vx: 0, vy: -30, apexY: 185, clr: l8FireworkPalette[0]}}
	bursts, _ := s.updateSkySpectacles()
	if bursts != 1 || len(s.fwSparks) < 40 || len(s.fwFlashes) != 1 {
		t.Fatalf("expected 1 exaggerated burst (>=40 sparks, 1 flash), got bursts=%d sparks=%d flashes=%d",
			bursts, len(s.fwSparks), len(s.fwFlashes))
	}
	hasSub := false
	for _, sp := range s.fwSparks {
		if sp.subBurst {
			hasSub = true
			break
		}
	}
	if !hasSub {
		t.Fatalf("expected exaggerated firework burst to tag secondary subBurst crackle sparks")
	}
	// Run until crackle sub-bursts pop.
	sawExtraFlash := false
	for i := 0; i < 85; i++ {
		s.updateSkySpectacles()
		if len(s.fwFlashes) > 1 {
			sawExtraFlash = true
		}
	}
	if !sawExtraFlash {
		t.Fatalf("expected crackle sub-bursts to spawn secondary l8FWFlash rings")
	}

	// Aurora catch spawns flowing aurora ribbon particles immediately and streams more over time.
	g.catchSkyTrigger(&l8SkyTrigger{x: 300, y: 240, kind: l8SkyAurora})
	initialParticles := len(s.skyParticles)
	if initialParticles < 20 {
		t.Fatalf("expected >=20 immediate flowing aurora particles, got %d", initialParticles)
	}
	for i := 0; i < 16; i++ {
		s.ticks++
		s.updateSkySpectacles()
	}
	auroraCnt := 0
	for _, p := range s.skyParticles {
		if p.kind == l8SkyPartAuroraRibbon {
			auroraCnt++
		}
	}
	if auroraCnt < 20 {
		t.Fatalf("expected flowing aurora ribbon particles to persist & stream, got %d", auroraCnt)
	}
	if len(g.l8Composition.Events) != 0 {
		t.Fatalf("expected zero composition pollution from fireworks/aurora particles, got %d", len(g.l8Composition.Events))
	}
}

func TestLevel8DiscordOnlyReducedByRetuneOneGoatWorth(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newLevel8State(false)
	s := g.l8

	// Two Goat collisions add exactly 2 * l8GoatDiscordStep (0.60).
	for i := 0; i < 2; i++ {
		s.donkeyY = -200
		s.goats = []l8GoatActor{{x: l8PlayheadX + 10, y: l8DonkeyBaseY + s.donkeyY, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
		g.updateLevel8()
	}
	want := 2 * l8GoatDiscordStep
	if math.Abs(s.discord-want) > 1e-6 {
		t.Fatalf("expected discord=%.2f after 2 goat hits, got %.4f", want, s.discord)
	}

	// Non-Retune actions must NOT lower discord.
	g.catchSongbird(&l8Songbird{x: l8PlayheadX, y: 260, midi: 69})
	if math.Abs(s.discord-want) > 1e-6 {
		t.Fatalf("chorus bird must not reduce discord: got %.4f, want %.4f", s.discord, want)
	}
	g.activateMod(l8ModEcho, 300, 260, true)
	if math.Abs(s.discord-want) > 1e-6 {
		t.Fatalf("activateMod must not reduce discord: got %.4f, want %.4f", s.discord, want)
	}
	g.advanceMovement(300, 260)
	if math.Abs(s.discord-want) > 1e-6 {
		t.Fatalf("advanceMovement must not reduce discord: got %.4f, want %.4f", s.discord, want)
	}
	g.catchEncore(&l8EncoreActor{x: 300, y: 260, baseY: 260})
	if math.Abs(s.discord-want) > 1e-6 {
		t.Fatalf("finale rooster must not reduce discord: got %.4f, want %.4f", s.discord, want)
	}
	s.donkeyY = -300
	s.goats = []l8GoatActor{{x: l8PlayheadX - 55, y: 520, vx: -580, active: true, phase: l8GoatCharge, scale: 1.32}}
	g.updateLevel8()
	if math.Abs(s.discord-want) > 1e-6 {
		t.Fatalf("dodging goat must not reduce discord: got %.4f, want %.4f", s.discord, want)
	}

	// First Retune Lantern lowers discord by exactly 1 goat's worth (0.60 -> 0.30).
	g.catchLantern(&l8Lantern{x: 300, y: 260})
	if math.Abs(s.discord-l8GoatDiscordStep) > 1e-6 {
		t.Fatalf("expected 1st Retune Lantern to reduce discord to %.2f, got %.4f", l8GoatDiscordStep, s.discord)
	}
	// Second Retune Lantern brings discord cleanly to 0.
	g.catchLantern(&l8Lantern{x: 300, y: 260})
	if s.discord != 0 {
		t.Fatalf("expected 2nd Retune Lantern to reduce discord to 0, got %.4f", s.discord)
	}
}

func TestLevel8MobileCapsAndPrewarm(t *testing.T) {
	s := newLevel8State(true)
	if !s.mobile {
		t.Fatalf("expected mobile=true on newLevel8State(true)")
	}
	// Firework bursts must respect mobile spark cap (160) and aurora bursts must respect sky particle cap (48).
	for i := 0; i < 12; i++ {
		s.launchFireworks(2)
		s.fireworks[len(s.fireworks)-1].y = 10
		s.fireworks[len(s.fireworks)-1].apexY = 100
		s.updateSkySpectacles()
	}
	if len(s.fwSparks) > 160 {
		t.Fatalf("expected mobile fwSparks <= 160, got %d", len(s.fwSparks))
	}
	s.spawnAuroraFlowBurst(120)
	if len(s.skyParticles) > 48 {
		t.Fatalf("expected mobile skyParticles <= 48, got %d", len(s.skyParticles))
	}
	s.emitSparkles(300, 300, 120, color.RGBA{255, 255, 255, 255})
	if len(s.sparkles) > 48 {
		t.Fatalf("expected mobile sparkles <= 48, got %d", len(s.sparkles))
	}

	// enterLevel8 must pre-warm all 9 ensemble instruments so VolumeOf != 0 (118).
	if len(quartetSF2) > 0 {
		sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
		if err != nil {
			t.Fatalf("parse SF2: %v", err)
		}
		g := newGame()
		g.l8Ensemble = chamber.NewEnsemble(sf, true)
		g.enterLevel8()
		for id := chamber.InstrumentID(0); id < chamber.NumInstruments; id++ {
			if vol := g.l8Ensemble.VolumeOf(id); vol != 118 {
				t.Fatalf("expected instrument %d pre-warmed to vol 118 after enterLevel8, got %d", id, vol)
			}
		}
	}
}

func TestLevel8NoHardcodedAntiAliasTrue(t *testing.T) {
	reAA := regexp.MustCompile(`,\s*true\)|AntiAlias:\s*true`)
	for _, f := range []string{"level8_art.go", "level8_render.go", "level8_render_hud.go"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if reAA.MatchString(line) {
				t.Fatalf("%s:%d contains hardcoded AntiAlias/true (triggers 2560x1440 FBO flush on mobile): %s", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}

func TestLevel8MobileDirectSliderAndBeatLockedChorus(t *testing.T) {
	g := newGame()
	g.mobileMode = true
	g.level = 8
	g.l8 = newLevel8State(true)
	s := g.l8

	// Initial touch accelerates smoothly (not instantaneously) toward target with zero jumpStrain.
	s.touchGuiding = true
	s.touchTargetY = -300
	for i := 0; i < 10; i++ {
		g.updateL8Flight(s)
	}
	if s.donkeyY >= -20 || s.donkeyY <= -120 {
		t.Fatalf("expected non-instant upward acceleration (-120..-20) after 10 ticks, got %.2f", s.donkeyY)
	}
	for i := 0; i < 35; i++ {
		g.updateL8Flight(s)
	}
	if s.donkeyY > -240 || s.donkeyY < -310 {
		t.Fatalf("expected mobile slider donkeyY settled near -300 after 45 ticks, got %.2f", s.donkeyY)
	}
	if s.jumpStrain != 0 {
		t.Fatalf("expected jumpStrain=0 on mobile slider mode, got %.3f", s.jumpStrain)
	}

	// Keeping finger completely stationary STILL lets Donkey slowly drift downward.
	for i := 0; i < 15; i++ {
		g.updateL8Flight(s)
	}
	holdStartY := s.donkeyY
	for i := 0; i < 60; i++ {
		g.updateL8Flight(s)
	}
	holdDrift := s.donkeyY - holdStartY
	if holdDrift < 60.0 || holdDrift > 96.0 {
		t.Fatalf("expected steady downward drift (60..96px/s) while holding touch stationary, got %.2f (from %.2f to %.2f)", holdDrift, holdStartY, s.donkeyY)
	}

	// Readjusting finger upward cancels drift and smoothly accelerates Donkey back up.
	driftedY := s.donkeyY
	for i := 0; i < 6; i++ {
		s.touchTargetY -= 8.0
		g.updateL8Flight(s)
	}
	for i := 0; i < 18; i++ {
		g.updateL8Flight(s)
	}
	if s.donkeyY >= driftedY-45.0 {
		t.Fatalf("expected upward readjustment to boost Donkey back up from %.2f, got %.2f (drift=%.2f)", driftedY, s.donkeyY, s.touchDriftY)
	}

	// Releasing touch lets Donkey drift smoothly downward toward ground.
	s.touchGuiding = false
	s.donkeyVY = 0
	heldY := s.donkeyY
	for i := 0; i < 20; i++ {
		g.updateL8Flight(s)
	}
	drift20 := s.donkeyY - heldY
	if drift20 < 5.0 || drift20 > 60.0 {
		t.Fatalf("expected gentle downward drift (5..60px) after 20 ticks of release, got %.2f (from %.2f to %.2f)", drift20, heldY, s.donkeyY)
	}
	for i := 0; i < 100; i++ {
		g.updateL8Flight(s)
	}
	if s.donkeyY <= heldY+120.0 || s.donkeyY > 0 {
		t.Fatalf("expected continued gentle descent toward ground (heldY=%.2f), got %.2f", heldY, s.donkeyY)
	}

	// Chorus prop well ahead of Donkey's mid-screen catch line (s.donkeyX() + 60) must NOT be caught prematurely.
	if s.donkeyX() != l8MobileDonkeyX {
		t.Fatalf("expected mobile donkeyX=%.1f, got %.1f", l8MobileDonkeyX, s.donkeyX())
	}
	s.birds = []l8Songbird{{x: s.donkeyX() + 60, y: l8DonkeyBaseY + s.donkeyY, flockID: 77, flockSize: 4, midi: 72, durTicks: 58, spriteName: "l1_fg_14"}}
	g.updateL8Actors(s, l8DonkeyBaseY+s.donkeyY)
	if len(s.birds) == 0 || s.birds[0].caught {
		t.Fatalf("expected Chorus prop at donkeyX+60 to wait until Donkey hitbox, got %+v", s.birds)
	}

	// Full Movement I measure scroll on BOTH desktop and mobile:
	// - Desktop catches at playhead (200): InstChoir fires on exact same tick (orchTick==choirTick, delay <= 2 ticks).
	// - Mobile catches at mid-screen (520): fireworks/popups fire immediately on catch, InstChoir waits until
	//   l8PlayheadX (200) and fires on exact same tick as orchestra note (orchTick==choirTick), and consecutive
	//   queued Choir notes receive legato extended durTicks (> gapTicks).
	for _, mobile := range []bool{false, true} {
		gm := newGame()
		gm.mobileMode = mobile
		gm.level = 9
		gm.l8 = newComposerState(9, mobile)
		sm := gm.l8
		sm.preIntroTicks = 0
		sm.introTicks = 0
		sm.songNotes = nil
		sm.barLines = nil
		sm.birds = nil
		sm.flourish = nil
		if mobile {
			sm.nextBarX = l8MobileDonkeyX + 120
		} else {
			sm.nextBarX = l8PlayheadX + 120
		}
		sm.birdRunBars = 1
		sm.birdRestBars = 0
		sm.nextGoatTick = 99999
		sm.nextRoostTick = 99999
		sm.nextOrbTick = 99999
		sm.nextLanternTick = 99999
		sm.nextRelicTick = 99999
		sm.nextSignTick = 99999
		sm.nextEncoreTick = 99999
		sm.nextSkyTick = 99999
		sm.spawnMovementBar()
		if len(sm.birds) < 2 {
			t.Fatalf("mobile=%v: expected spawned measure chorus birds (>=2), got %d", mobile, len(sm.birds))
		}
		targetBird := sm.birds[0]
		targetX := targetBird.x
		secondX := sm.birds[1].x
		stepPx := math.Max(1.0, -sm.scrollVX*stepSec)
		wantGapTicks := int(math.Round((secondX - targetX) / stepPx))
		orchTick := -1
		choirTick := -1
		choirDur := 0
		catchTick := -1
		var matchIdx = -1
		for i := range sm.songNotes {
			if math.Abs(sm.songNotes[i].x-targetX) < 0.01 {
				matchIdx = i
				break
			}
		}
		if matchIdx < 0 {
			t.Fatalf("mobile=%v: expected matching orchestra songNote at x=%.2f", mobile, targetX)
		}
		matchPtrMidi := sm.songNotes[matchIdx].midi
		for step := 0; step < 260; step++ {
			for bi := range sm.birds {
				if !sm.birds[bi].caught {
					sm.donkeyY = sm.birds[bi].y - l8DonkeyBaseY
					sm.touchTargetY = sm.donkeyY
					sm.touchGuiding = mobile
					break
				}
			}
			prevEvLen := len(gm.l8Composition.Events)
			prevCaught := false
			for i := range sm.birds {
				if sm.birds[i].flockID == targetBird.flockID && sm.birds[i].stepIdx == 0 {
					prevCaught = sm.birds[i].caught
					break
				}
			}
			gm.updateLevel8()
			nowCaught := prevCaught
			found0 := false
			for i := range sm.birds {
				if sm.birds[i].flockID == targetBird.flockID && sm.birds[i].stepIdx == 0 {
					found0 = true
					nowCaught = sm.birds[i].caught
					break
				}
			}
			if !prevCaught && (nowCaught || !found0) && catchTick < 0 {
				catchTick = sm.ticks
			}
			for _, ev := range gm.l8Composition.Events[prevEvLen:] {
				if ev.Inst == chamber.InstChoir && choirTick < 0 {
					choirTick = ev.Tick
					choirDur = ev.DurTicks
				}
				if ev.Inst != chamber.InstChoir && ev.Midi == matchPtrMidi && orchTick < 0 {
					orchTick = ev.Tick
				}
			}
			if orchTick >= 0 && choirTick >= 0 {
				break
			}
		}
		if orchTick < 0 || choirTick < 0 {
			t.Fatalf("mobile=%v: missing trigger tick orch=%d choir=%d catch=%d", mobile, orchTick, choirTick, catchTick)
		}
		if orchTick != choirTick {
			t.Fatalf("mobile=%v: expected exact 0-tick beat lock (orch=%d choir=%d)", mobile, orchTick, choirTick)
		}
		if mobile {
			if choirTick-catchTick < 60 {
				t.Fatalf("mobile=true: expected mid-screen catch well ahead of playhead (>=60 ticks), got catch=%d choir=%d", catchTick, choirTick)
			}
			if choirDur <= wantGapTicks {
				t.Fatalf("mobile=true: expected legato overlapping Choir durTicks > gapTicks (%d), got %d", wantGapTicks, choirDur)
			}
		} else if catchTick < 0 || choirTick-catchTick > 2 {
			t.Fatalf("mobile=false: expected live catch-to-sound delay <=2 ticks, got catch=%d choir=%d", catchTick, choirTick)
		}
	}
}

func TestLevel8IntroSkip(t *testing.T) {
	// Skip from pre-intro banner after grace period.
	g := newGame()
	g.enterLevel8()
	for i := 0; i < 20; i++ {
		g.updateLevel8()
	}
	if g.l8.introElapsed != 20 {
		t.Fatalf("expected introElapsed=20, got %d", g.l8.introElapsed)
	}
	g.l8.touchGuiding = true
	g.l8.hasTouchGuideID = true
	g.l8.slotPulse[0] = 1.0
	g.skipL8Intro(g.l8)
	if g.l8.preIntroTicks != 0 || g.l8.introTicks != 0 {
		t.Fatalf("expected preIntroTicks=0 and introTicks=0 after skip, got %d/%d", g.l8.preIntroTicks, g.l8.introTicks)
	}
	if g.l8.touchGuiding || g.l8.hasTouchGuideID || g.l8.slotPulse[0] != 0 {
		t.Fatalf("expected touchGuiding/hasTouchGuideID/slotPulse cleared after skip")
	}
	if !strings.Contains(g.l8.banner, "SUNLIT TROPICAL") {
		t.Fatalf("expected SUNLIT TROPICAL banner after skip, got %q", g.l8.banner)
	}
	g.updateLevel8()
	if g.l8.ticks != 1 {
		t.Fatalf("expected gameplay to advance to ticks=1 on tick after skip, got %d", g.l8.ticks)
	}

	// Skip mid-spotlight during introTicks.
	g2 := newGame()
	g2.enterLevel8()
	g2.l8.preIntroTicks = 0
	g2.l8.introTicks = 300
	g2.l8.slotPulse[0] = 1.0
	g2.l8.touchGuiding = true
	g2.skipL8Intro(g2.l8)
	if g2.l8.introTicks != 0 || g2.l8.slotPulse[0] != 0 || g2.l8.touchGuiding {
		t.Fatalf("expected clean mid-spotlight skip state, intro=%d pulse=%.2f guide=%v", g2.l8.introTicks, g2.l8.slotPulse[0], g2.l8.touchGuiding)
	}
	g2.updateLevel8()
	if g2.l8.ticks != 1 {
		t.Fatalf("expected ticks=1 after mid-spotlight skip, got %d", g2.l8.ticks)
	}
}

func TestGlobalPauseFreezesStateAndMusic(t *testing.T) {
	if !isTopLeftExitArea(36, 36) || isTopLeftExitArea(100, 36) {
		t.Fatalf("unexpected top-left exit hit bounds")
	}
	if !isTopLeftPauseArea(100, 36) || isTopLeftPauseArea(36, 36) {
		t.Fatalf("unexpected top-left pause hit bounds")
	}
	for x := 0; x <= 140; x++ {
		if isTopLeftExitArea(x, 36) && isTopLeftPauseArea(x, 36) {
			t.Fatalf("exit and pause hit areas overlap at x=%d", x)
		}
	}

	g := newGame()
	g.phase = phaseComposer
	g.level = 8
	g.l8 = newLevel8State(true)
	g.l8.preIntroTicks = 0
	g.l8.introTicks = 0
	g.l8.touchGuiding = true
	g.l8.hasTouchGuideID = true
	g.frames = 42
	g.l8.ticks = 17

	g.setPaused(true)
	if !g.paused {
		t.Fatalf("expected g.paused=true")
	}
	for i := 0; i < 10; i++ {
		if err := g.Update(); err != nil {
			t.Fatalf("paused Update err: %v", err)
		}
	}
	if g.frames != 42 || g.l8.ticks != 17 {
		t.Fatalf("expected paused state frozen at frames=42 ticks=17, got frames=%d ticks=%d", g.frames, g.l8.ticks)
	}

	// Verify active audio player pauses & resumes when audio context is available.
	if g.sound != nil && g.sound.ctx != nil {
		p := g.sound.ctx.NewPlayerFromBytes(make([]byte, 44100*4))
		p.Play()
		g.l8Player = p
		g.setPaused(false)
		g.setPaused(true)
		if p.IsPlaying() || !g.pausedL8Player {
			t.Fatalf("expected l8Player paused on setPaused(true), playing=%v flag=%v", p.IsPlaying(), g.pausedL8Player)
		}
		g.setPaused(false)
		if !p.IsPlaying() || g.pausedL8Player {
			t.Fatalf("expected l8Player resumed on setPaused(false), playing=%v flag=%v", p.IsPlaying(), g.pausedL8Player)
		}
		p.Pause()
	} else {
		g.setPaused(false)
	}
	if g.paused || g.l8.touchGuiding || g.l8.hasTouchGuideID {
		t.Fatalf("expected resume to clear paused/touchGuiding/hasTouchGuideID")
	}
}

func TestLevel8MissedMovementFailTrumpetsAndGoatBustLaughter(t *testing.T) {
	baseBonuses := [4]int{500, 750, 1000, 1500}
	winDurs := [4]int{300, 360, 432, 510}
	prevEvents := 0

	for tier := 0; tier <= 3; tier++ {
		g := newGame()
		g.level = 10
		g.l8 = newComposerState(10, false)
		g.l8.finaleTier = tier
		g.beginWinEnding(false)
		if g.l8.finishedFullSymphony || g.run.l8FullSymphony {
			t.Fatalf("tier %d: expected finishedFullSymphony/l8FullSymphony false", tier)
		}
		if g.score != baseBonuses[tier] {
			t.Fatalf("tier %d: expected base score %d without +%d bonus, got %d",
				tier, baseBonuses[tier], l8FullSymphonyBonus, g.score)
		}
		if !strings.Contains(g.l8.banner, "MISSED FULL MOVEMENT BONUS") && !strings.Contains(g.l8.banner, "ALMOST") {
			t.Fatalf("tier %d: expected missed-movement-bonus banner, got %q", tier, g.l8.banner)
		}
		sawMissedImpact := false
		for _, imp := range g.l8.popups {
			if strings.Contains(imp.text, "MISSED FULL MOVEMENT BONUS") {
				sawMissedImpact = true
				break
			}
		}
		if !sawMissedImpact {
			t.Fatalf("tier %d: expected 'MISSED FULL MOVEMENT BONUS' popup immediately on beginWinEnding(false), got %+v", tier, g.l8.popups)
		}
		for i := 0; i < winDurs[tier]; i++ {
			if g.phase == phaseFinale {
				break
			}
			g.updateLevel8()
		}
		if g.phase != phaseFinale || !g.finaleWon {
			t.Fatalf("tier %d: expected phaseFinale(won=true), got phase=%v won=%v", tier, g.phase, g.finaleWon)
		}
		if !strings.Contains(g.l8.banner, "MISSED FULL MOVEMENT BONUS") && !strings.Contains(g.l8.banner, "WAH-WAH-WAAAH") {
			t.Fatalf("tier %d: expected final coda missed-bonus banner, got %q", tier, g.l8.banner)
		}
		sawSigh := map[int32]bool{}
		for _, ev := range g.l8Composition.Events {
			if ev.Inst == chamber.InstChoir {
				t.Fatalf("tier %d: expected ZERO InstChoir events on missed Movement V, got %+v", tier, ev)
			}
			if ev.Inst == chamber.InstViolin && ev.Midi >= 62 && ev.Midi <= 65 {
				sawSigh[ev.Midi] = true
			}
		}
		for _, m := range []int32{65, 64, 63, 62} {
			if !sawSigh[m] {
				t.Fatalf("tier %d: missing descending chromatic fail sigh MIDI %d in composition", tier, m)
			}
		}
		sawStab, sawCadence, sawSplat, sawOneUp := false, false, false, false
		for _, ev := range g.events {
			switch ev {
			case "l8_fail_trumpet_stab":
				sawStab = true
			case "l8_fail_trumpet_cadence":
				sawCadence = true
			case "l8_fail_trumpet_splat":
				sawSplat = true
			case "one_up":
				sawOneUp = true
			}
		}
		if !sawStab || !sawCadence || sawOneUp {
			t.Fatalf("tier %d: expected stab=%v(true) cadence=%v(true) one_up=%v(false), events=%v",
				tier, sawStab, sawCadence, sawOneUp, g.events)
		}
		if tier == 3 && !sawSplat {
			t.Fatalf("tier 3: expected l8_fail_trumpet_splat on stage 7, events=%v", g.events)
		}
		curEvents := len(g.l8Composition.Events)
		if curEvents <= prevEvents {
			t.Fatalf("expected tier %d missed-bonus event count (%d) > tier %d (%d)", tier, curEvents, tier-1, prevEvents)
		}
		prevEvents = curEvents
	}

	// Verify Goat Bust collapse ending emits goat laughter on start and mid-collapse.
	gc := newGame()
	gc.level = 10
	gc.l8 = newComposerState(10, false)
	gc.beginCollapseEnding()
	if !strings.Contains(gc.l8.banner, "GOAT BUSTED") || !strings.Contains(gc.l8.banner, "LAUGHS") {
		t.Fatalf("expected goat-busted laughter banner, got %q", gc.l8.banner)
	}
	sawLaugh1, sawLaugh2 := false, false
	for i := 0; i < l8ColDurTicks; i++ {
		if gc.phase == phaseFinale {
			break
		}
		gc.updateLevel8()
	}
	for _, ev := range gc.events {
		if ev == "l8_goat_laugh" {
			sawLaugh1 = true
		} else if ev == "l8_goat_laugh_2" {
			sawLaugh2 = true
		}
	}
	if !sawLaugh1 || !sawLaugh2 {
		t.Fatalf("expected both l8_goat_laugh (%v) and l8_goat_laugh_2 (%v), events=%v", sawLaugh1, sawLaugh2, gc.events)
	}
	if gc.phase != phaseFinale || gc.finaleWon {
		t.Fatalf("expected phaseFinale(won=false) after collapse, got phase=%v won=%v", gc.phase, gc.finaleWon)
	}
}

func TestLevel8PureStrings60sNaturalEndAndAdvanceTo9(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newComposerState(8, false)
	s := g.l8
	if s.totalTicks != l8ShortDurTicks || s.hasChorus() || s.hasMovements() || !s.hasNaturalSongEnd() || s.naturalEndBars != l8NaturalEndBars {
		t.Fatalf("unexpected L8 flags: total=%d chorus=%v mov=%v nat=%v bars=%d",
			s.totalTicks, s.hasChorus(), s.hasMovements(), s.hasNaturalSongEnd(), s.naturalEndBars)
	}
	// Spawn many bars and verify zero chorus birds and zero movement roosters in L8.
	s.birdRestBars = 0
	s.birdRunBars = 4
	for i := 0; i < 30; i++ {
		s.spawnMovementBar()
	}
	if len(s.birds) != 0 {
		t.Fatalf("expected 0 chorus birds in L8 Pure Strings, got %d", len(s.birds))
	}
	if !s.naturalEndSpawned {
		t.Fatalf("expected FINE natural end double barline spawned in L8")
	}
	s.nextRoostTick = 0
	s.ticks = 300
	g.updateL8Spawners(s)
	if len(s.roosters) != 0 {
		t.Fatalf("expected 0 movement roosters in L8, got %d", len(s.roosters))
	}
	// Reaching naturalEndBars triggers win ending and chains into Level 9.
	s.barsCompleted = s.naturalEndBars
	g.updateLevel8()
	if g.l8.ending != l8EndWin || !g.l8.finishedFullSymphony {
		t.Fatalf("expected natural FINE win in L8, got ending=%v full=%v", g.l8.ending, g.l8.finishedFullSymphony)
	}
	for i := 0; i < l8WinDurTicks+20; i++ {
		if g.level == 9 {
			break
		}
		g.updateLevel8()
	}
	if g.level != 9 || g.l8.level != 9 || g.phase != phaseComposer {
		t.Fatalf("expected L8 win to advance into L9, got level=%d l8.level=%d phase=%v", g.level, g.l8.level, g.phase)
	}
}

func TestLevel9ChorusChainingSwoopWeaveGoatsAndAdvanceTo10(t *testing.T) {
	g := newGame()
	g.level = 9
	g.l8 = newComposerState(9, false)
	s := g.l8
	if s.totalTicks != l8ShortDurTicks || !s.hasChorus() || s.hasMovements() || !s.hasNaturalSongEnd() || s.naturalEndBars != l9NaturalEndBars {
		t.Fatalf("unexpected L9 flags: total=%d chorus=%v mov=%v nat=%v bars=%d",
			s.totalTicks, s.hasChorus(), s.hasMovements(), s.hasNaturalSongEnd(), s.naturalEndBars)
	}
	// Verify Swoop and Weave goat strategies spawn in L9.
	seenSwoop, seenWeave := false, false
	for i := 0; i < 6; i++ {
		s.goats = nil
		s.nextGoatTick = 0
		g.updateL8Spawners(s)
		for _, gt := range s.goats {
			if gt.strategy == l8GoatStratSwoop {
				seenSwoop = true
			}
			if gt.strategy == l8GoatStratWeave {
				seenWeave = true
			}
		}
	}
	if !seenSwoop || !seenWeave {
		t.Fatalf("expected L9 to spawn both Swoop (%v) and Weave (%v) goats", seenSwoop, seenWeave)
	}
	// Verify win chains to Level 10.
	s.barsCompleted = s.naturalEndBars
	g.updateLevel8()
	for i := 0; i < l8WinDurTicks+20; i++ {
		if g.level == 10 {
			break
		}
		g.updateLevel8()
	}
	if g.level != 10 || g.l8.level != 10 || g.phase != phaseComposer {
		t.Fatalf("expected L9 win to advance into L10, got level=%d l8.level=%d phase=%v", g.level, g.l8.level, g.phase)
	}
}

func TestLevel10QueuedInstrumentsRangeRoosterActionAndFeintPincerGoats(t *testing.T) {
	g := newGame()
	g.level = 10
	g.l8 = newComposerState(10, false)
	s := g.l8
	if s.totalTicks != l10FullDurTicks || s.hasChorus() || !s.hasMovements() || !s.usesQueuedInstrumentation() || s.hasNaturalSongEnd() {
		t.Fatalf("unexpected L10 flags: total=%d chorus=%v mov=%v queue=%v nat=%v",
			s.totalTicks, s.hasChorus(), s.hasMovements(), s.usesQueuedInstrumentation(), s.hasNaturalSongEnd())
	}
	// Zero chorus birds in Level 10.
	s.birdRestBars = 0
	s.birdRunBars = 4
	for i := 0; i < 8; i++ {
		s.spawnMovementBar()
	}
	if len(s.birds) != 0 {
		t.Fatalf("expected 0 chorus birds in L10, got %d", len(s.birds))
	}
	// Level 10 starts silent (0 instruments playing) with 4 opening relics sharing a choiceID.
	if s.activeVoiceCount() != 0 {
		t.Fatalf("expected L10 to start with 0 active instruments, got %d", s.activeVoiceCount())
	}
	if len(s.relics) != 4 {
		t.Fatalf("expected 4 opening instrument relics in L10, got %d", len(s.relics))
	}
	openCID := s.relics[0].choiceID
	if openCID <= 0 {
		t.Fatalf("expected opening relics to share a positive choiceID")
	}
	for i, rel := range s.relics {
		if rel.choiceID != openCID {
			t.Fatalf("opening relic %d has choiceID=%d, want %d", i, rel.choiceID, openCID)
		}
	}
	// Picking 1 opening relic immediately activates that voice, dismisses the other 3,
	// populates immediate notes, and schedules the next join offer in 2 measures.
	s.songNotes = nil
	s.barsCompleted = 0
	pick := &s.relics[2] // Cello
	pickSlot := pick.slot
	g.catchSoloRelic(pick)
	if !s.playingVoices[pickSlot] || s.activeVoiceCount() != 1 {
		t.Fatalf("expected opening pick %v to activate immediately as sole voice, playing=%v", pickSlot, s.playingVoices)
	}
	if len(s.songNotes) == 0 {
		t.Fatalf("expected immediate lookahead notes populated on opening voice pick")
	}
	if s.l10NextJoinBar != 2 {
		t.Fatalf("expected l10NextJoinBar=2 after opening pick, got %d", s.l10NextJoinBar)
	}
	for _, rel := range s.relics {
		if !rel.caught {
			t.Fatalf("expected sibling opening relics dismissed after picking 1")
		}
	}
	s.relics = nil
	// Bottom-panel setLevel8Spotlight must NOT modify playingVoices or queuedVoices.
	origPlaying := s.playingVoices
	g.setLevel8Spotlight(l8SlotViolin)
	if s.playingVoices != origPlaying || s.hasQueuedRoster {
		t.Fatalf("expected setLevel8Spotlight to be a no-op in L10")
	}
	// Join offer cadence starts at every 2 measures, then spaces out later.
	s.barsCompleted = 2
	g.updateL8Spawners(s)
	if len(s.relics) == 0 || s.l10NextJoinBar-s.barsCompleted != 2 {
		t.Fatalf("expected first join offer at bar 2 with gap=2, relics=%d next=%d", len(s.relics), s.l10NextJoinBar)
	}
	s.relics = nil
	s.barsCompleted = s.l10NextJoinBar
	g.updateL8Spawners(s)
	if s.l10NextJoinBar-s.barsCompleted != 2 {
		t.Fatalf("expected second join offer gap=2, got %d", s.l10NextJoinBar-s.barsCompleted)
	}
	// Simulate later offers spacing out to >= 3 bars.
	s.relics = nil
	s.l10JoinOffers = 5
	s.barsCompleted = 20
	s.l10NextJoinBar = 20
	g.updateL8Spawners(s)
	if gap := s.l10NextJoinBar - s.barsCompleted; gap < 4 || gap > 8 {
		t.Fatalf("expected later join offer gap in [4..8], got %d", gap)
	}
	s.relics = nil
	// Catching a relic for an already-playing instrument triggers a 3-bar virtuoso solo
	// without losing the earned playingVoices roster.
	beforeRoster := s.playingVoices
	g.catchSoloRelic(&l8SoloRelic{x: 300, y: 240, slot: pickSlot})
	soloBars := 0
	for _, bl := range s.barLines {
		if bl.flourish == l8BreakSoloCut && bl.soloCut == pickSlot {
			soloBars++
		}
	}
	if s.flourishMode != l8BreakSoloCut || s.soloCutSlot != pickSlot || soloBars != l8PlayerSoloBars {
		t.Fatalf("expected 3-bar virtuoso solo cut on already-playing slot, mode=%v slot=%v soloBars=%d",
			s.flourishMode, s.soloCutSlot, soloBars)
	}
	if s.playingVoices != beforeRoster {
		t.Fatalf("expected earned playingVoices preserved during solo, got %v vs %v", s.playingVoices, beforeRoster)
	}
	// Queue a NEW voice (Violin) to join on next bar, then verify advanceMovement applies it
	// while preserving previously earned voices (does NOT force all 4 on).
	g.catchSoloRelic(&l8SoloRelic{x: 300, y: 240, slot: l8SlotViolin})
	if !s.hasQueuedRoster || !s.queuedVoices[l8SlotViolin] || !s.queuedVoices[pickSlot] {
		t.Fatalf("expected Violin queued to join alongside %v, hasQueued=%v queued=%v", pickSlot, s.hasQueuedRoster, s.queuedVoices)
	}
	// Passive body collision with Movement Rooster must NOT catch it in L10.
	r := l8Rooster{x: s.donkeyX(), y: l8DonkeyBaseY + s.donkeyY, vx: -158, combo: [2]byte{'D', 'O'}, inRange: true}
	s.roosters = []l8Rooster{r}
	g.updateL8Actors(s, l8DonkeyBaseY+s.donkeyY)
	if s.movement != 0 || len(s.roosters) != 1 {
		t.Fatalf("expected passive collision NOT to advance movement in L10, mov=%d roosters=%d", s.movement, len(s.roosters))
	}
	// Out-of-range desktop key combo must fail.
	s.roosters[0].inRange = false
	g.tryTriggerL10RoosterKey('D')
	g.tryTriggerL10RoosterKey('O')
	if s.movement != 0 {
		t.Fatalf("expected out-of-range key combo NOT to advance movement")
	}
	// In-range desktop 2-letter combo advances movement AND applies queued roster (keeping un-earned voices silent)!
	s.roosters[0].inRange = true
	g.tryTriggerL10RoosterKey('D')
	g.tryTriggerL10RoosterKey('O')
	if s.movement != 1 {
		t.Fatalf("expected in-range [D][O] combo to advance movement to 1, got %d", s.movement)
	}
	if !s.playingVoices[pickSlot] || !s.playingVoices[l8SlotViolin] || s.playingVoices[l8SlotBass] || s.hasQueuedRoster {
		t.Fatalf("expected queued %v+Violin applied on movement 1 without forcing Bass on, playing=%v hasQueued=%v", pickSlot, s.playingVoices, s.hasQueuedRoster)
	}
	// Mobile double-tap advances movement when in range.
	gm := newGame()
	gm.mobileMode = true
	gm.level = 10
	gm.l8 = newComposerState(10, true)
	gm.l8.roosters = []l8Rooster{{x: l8MobileDonkeyX + 120, y: 260, inRange: true}}
	gm.tryTapL10Rooster(&gm.l8.roosters[0], 260)
	if gm.l8.movement != 0 {
		t.Fatalf("expected single tap NOT to advance movement")
	}
	gm.l8.ticks += 10
	gm.tryTapL10Rooster(&gm.l8.roosters[0], 260)
	if gm.l8.movement != 1 {
		t.Fatalf("expected mobile double-tap in range to advance movement to 1, got %d", gm.l8.movement)
	}
	// Verify Feint and Pincer goat strategies spawn in L10.
	seenFeint, seenPincer := false, false
	for i := 0; i < 6; i++ {
		s.goats = nil
		s.nextGoatTick = 0
		g.updateL8Spawners(s)
		for _, gt := range s.goats {
			if gt.strategy == l8GoatStratFeint {
				seenFeint = true
			}
			if gt.strategy == l8GoatStratPincer {
				seenPincer = true
			}
		}
	}
	if !seenFeint || !seenPincer {
		t.Fatalf("expected L10 to spawn both Feint (%v) and Pincer (%v) goats", seenFeint, seenPincer)
	}
}

func TestHighScoreSyncAndExportModalStitching(t *testing.T) {
	g := newGame()
	g.highScore = 777
	g.score = 15957
	g.enterFinale(true)
	if g.highScore != 15957 {
		t.Fatalf("expected enterFinale to sync highScore to 15957, got %d", g.highScore)
	}

	// Verify multi-level L7..L10 MP3 stitching combines checked levels in order with 60-tick gaps.
	ge := newGame()
	ge.levelComps[0] = chamber.Composition{Title: "L7", TotalTicks: 100, Events: []chamber.RecordedEvent{{Tick: 10, Inst: chamber.InstViolin, Midi: 69, Vel: 100, DurTicks: 30}}}
	ge.levelComps[1] = chamber.Composition{Title: "L8", TotalTicks: 120, Events: []chamber.RecordedEvent{{Tick: 0, Inst: chamber.InstSteelPan, Midi: 71, Vel: 96, DurTicks: 40}}}
	ge.levelComps[2] = chamber.Composition{Title: "L9", TotalTicks: 90, Events: []chamber.RecordedEvent{{Tick: 5, Inst: chamber.InstMoogLead, Midi: 64, Vel: 96, DurTicks: 30}}}
	ge.levelComps[3] = chamber.Composition{Title: "L10", TotalTicks: 150, Events: []chamber.RecordedEvent{{Tick: 0, Inst: chamber.InstCello, Midi: 50, Vel: 100, DurTicks: 50}}}
	ge.openExportModal()
	if !ge.exportModalOpen {
		t.Fatalf("expected exportModalOpen=true")
	}
	for i := 0; i < 4; i++ {
		if !ge.exportSel[i] {
			t.Fatalf("expected level %d auto-selected", i+7)
		}
	}
	ge.exportSel[2] = false // uncheck L9
	comp := ge.buildCombinedExportComp()
	if len(comp.Events) != 3 {
		t.Fatalf("expected 3 stitched events (L7+L8+L10), got %d", len(comp.Events))
	}
	if comp.Events[0].Tick >= comp.Events[1].Tick || comp.Events[1].Tick >= comp.Events[2].Tick {
		t.Fatalf("expected strictly ascending stitched ticks, got %+v", comp.Events)
	}
	// Cancel leaves exportBusy false and closes modal cleanly.
	ge.exportModalOpen = false
	if ge.exportBusy {
		t.Fatalf("expected cancel not to start export")
	}
}

func TestLogSpeedCurveAndL7FloatBlend(t *testing.T) {
	if effectiveSpeedFactor(0) != 0 || effectiveSpeedFactor(1) != 1 {
		t.Fatalf("expected exact effectiveSpeedFactor at 0 and 1")
	}
	if eff := effectiveSpeedFactor(31); eff > 6.81 || eff <= 4.0 {
		t.Fatalf("expected damped logarithmic speed factor at 31 in (4.0, 6.8], got %.2f", eff)
	}
	g := newGame()
	g.level = 7
	g.classicFlip = true
	for i := 0; i < 40; i++ {
		g.updatePlaying()
	}
	if g.l7FloatBlend < 0.95 {
		t.Fatalf("expected l7FloatBlend near 1.0 in classicFlip, got %.3f", g.l7FloatBlend)
	}
	g.classicFlip = false
	prev := g.l7FloatBlend
	for i := 0; i < 120; i++ {
		g.updatePlaying()
	}
	if g.l7FloatBlend >= prev || g.l7FloatBlend <= 0.1 {
		t.Fatalf("expected slow smooth bleed-back of l7FloatBlend after exiting classicFlip, prev=%.3f now=%.3f", prev, g.l7FloatBlend)
	}
}

func TestNoLegacyMissedMovVWording(t *testing.T) {
	files := []string{"finale.go", "level8_endings.go", "level8_render.go", "level8_model.go", "level8_state.go"}
	banned := []string{"MISSED MOV V", "NO MOV V", "MOV V BONUS"}
	for _, fn := range files {
		data, err := os.ReadFile(fn)
		if err != nil {
			t.Fatalf("read %s: %v", fn, err)
		}
		txt := string(data)
		for _, bad := range banned {
			if strings.Contains(txt, bad) {
				t.Fatalf("%s still contains legacy wording %q", fn, bad)
			}
		}
	}
}

func TestThreeDistinctMusicalWorldsScoresInstrumentsEffectsAndLetterStickers(t *testing.T) {
	// Level 8: Sunlit Tropical (pure-Go Island Bass / Uke / Steel Pan / Marimba + Tropical chords + orbs/sky)
	g8 := newGame()
	g8.level = 8
	g8.l8 = newComposerState(8, false)
	if g8.l8.currentChord().Name != "Gmaj7" {
		t.Fatalf("expected L8 Tropical opening chord Gmaj7, got %q", g8.l8.currentChord().Name)
	}
	sawTrop := map[chamber.InstrumentID]bool{}
	for _, nt := range g8.l8.songNotes {
		sawTrop[nt.inst] = true
		switch nt.inst {
		case chamber.InstIslandBass, chamber.InstUkulele, chamber.InstMarimba, chamber.InstSteelPan:
		default:
			t.Fatalf("unexpected non-Tropical instrument %v in L8", nt.inst)
		}
	}
	for _, need := range []chamber.InstrumentID{chamber.InstIslandBass, chamber.InstUkulele, chamber.InstMarimba, chamber.InstSteelPan} {
		if !sawTrop[need] {
			t.Fatalf("missing Tropical instrument %v in L8 opening bars", need)
		}
	}
	g8.l8.ticks = g8.l8.totalTicks / 2
	g8.l8.nextOrbTick = 0
	g8.l8.nextSkyTick = 0
	g8.l8.nextGoatTick = 99999
	g8.l8.nextRelicTick = 99999
	g8.l8.nextSignTick = 99999
	g8.l8.lastSpawnTick = -999
	g8.updateL8Spawners(g8.l8)
	if len(g8.l8.orbs) != 1 || g8.l8.orbs[0].kind != l8ModTradeWind {
		t.Fatalf("expected L8 Tropical orb l8ModTradeWind, got %+v", g8.l8.orbs)
	}
	if len(g8.l8.skyTriggers) != 1 || g8.l8.skyTriggers[0].kind != l8SkySunbeams {
		t.Fatalf("expected L8 Tropical sky trigger l8SkySunbeams, got %+v", g8.l8.skyTriggers)
	}

	// Level 9: Cosmic Moog (pure-Go Moog Bass / Space Pad / Moog Lead / Cosmic Arp + Choir Chorus + E Dorian)
	g9 := newGame()
	g9.level = 9
	g9.l8 = newComposerState(9, false)
	if g9.l8.currentChord().Name != "Em9" {
		t.Fatalf("expected L9 Cosmic Moog opening chord Em9, got %q", g9.l8.currentChord().Name)
	}
	sawMoog := map[chamber.InstrumentID]bool{}
	for _, nt := range g9.l8.songNotes {
		sawMoog[nt.inst] = true
		switch nt.inst {
		case chamber.InstMoogBass, chamber.InstSpacePad, chamber.InstMoogLead, chamber.InstCosmicArp:
		default:
			t.Fatalf("unexpected non-Moog instrument %v in L9", nt.inst)
		}
	}
	for _, need := range []chamber.InstrumentID{chamber.InstMoogBass, chamber.InstSpacePad, chamber.InstMoogLead, chamber.InstCosmicArp} {
		if !sawMoog[need] {
			t.Fatalf("missing Moog instrument %v in L9 opening bars", need)
		}
	}
	if len(g9.l8.birds) < 2 {
		t.Fatalf("expected L9 multi-note Choir Chorus birds (>=2), got %d", len(g9.l8.birds))
	}
	g9.l8.ticks = g9.l8.totalTicks / 2
	g9.l8.nextOrbTick = 0
	g9.l8.nextSkyTick = 0
	g9.l8.nextGoatTick = 99999
	g9.l8.nextRelicTick = 99999
	g9.l8.nextSignTick = 99999
	g9.l8.lastSpawnTick = -999
	g9.updateL8Spawners(g9.l8)
	if len(g9.l8.orbs) != 1 || g9.l8.orbs[0].kind != l8ModTapeDelay {
		t.Fatalf("expected L9 Moog orb l8ModTapeDelay, got %+v", g9.l8.orbs)
	}
	if len(g9.l8.skyTriggers) != 1 || g9.l8.skyTriggers[0].kind != l8SkyAurora {
		t.Fatalf("expected L9 Moog sky trigger l8SkyAurora, got %+v", g9.l8.skyTriggers)
	}

	// Level 10: Grand Symphony (Classical Chamber Strings + Dm + Fireworks/Echo)
	g10 := newGame()
	g10.level = 10
	g10.l8 = newComposerState(10, false)
	if g10.l8.currentChord().Name != "Dm" {
		t.Fatalf("expected L10 Symphony opening chord Dm, got %q", g10.l8.currentChord().Name)
	}
	g10.l8.roosters = []l8Rooster{{x: 600, y: 260, combo: [2]byte{'D', 'O'}, inRange: true}}
	g10.l8.nextStickerTick = 0
	g10.l8.ticks = 300
	g10.l8.nextGoatTick = 99999
	g10.l8.nextRelicTick = 99999
	g10.l8.nextSignTick = 99999
	g10.l8.nextOrbTick = 99999
	g10.l8.nextSkyTick = 99999
	g10.updateL8Spawners(g10.l8)
	if len(g10.l8.letterStickers) != 1 {
		t.Fatalf("expected 1 letter sticker spawned in L10, got %d", len(g10.l8.letterStickers))
	}
	st := &g10.l8.letterStickers[0]
	if st.letter == 'D' || st.letter == 'O' {
		t.Fatalf("expected sticker letter disjoint from active Rooster combo [D][O], got %q", st.letter)
	}
	// Collect via desktop key -> +35 score, trophy added with level=10, zero flourish notes.
	st.x = 640
	beforeScore := g10.score
	if !g10.tryCollectL8LetterSticker(st.letter) {
		t.Fatalf("expected tryCollectL8LetterSticker(%q) to succeed", st.letter)
	}
	if g10.score != beforeScore+35 || len(g10.l8.flourish) != 0 {
		t.Fatalf("expected +35 score and 0 flourish notes on subdued sticker collect, score=%d flourish=%d", g10.score-beforeScore, len(g10.l8.flourish))
	}
	if len(g10.run.objects)+len(g10.run.nature) != 1 {
		t.Fatalf("expected 1 trophy recorded from letter sticker, obj=%d nat=%d", len(g10.run.objects), len(g10.run.nature))
	}
	// Verify mobile tap collects sticker too.
	gm := newGame()
	gm.mobileMode = true
	gm.level = 8
	gm.l8 = newComposerState(8, true)
	gm.l8.letterStickers = []l8LetterSticker{{x: 420, y: 260, letter: 'K', spriteName: "l1_fg_14", exitAlpha: 1.0}}
	if !gm.tryTapL8LetterSticker(430, 265) {
		t.Fatalf("expected mobile tap to collect L8 letter sticker")
	}
	if gm.score != 35 || len(gm.run.nature) != 1 || gm.run.nature[0].level != 8 {
		t.Fatalf("expected mobile sticker trophy level=8 score=35, got score=%d nature=%+v", gm.score, gm.run.nature)
	}
}

func TestLevel8HigherStickerCadence(t *testing.T) {
	g := newGame()
	g.level = 8
	g.l8 = newComposerState(8, false)
	s := g.l8
	s.preIntroTicks = 0
	s.introTicks = 0
	s.nextOrbTick = 999999
	s.nextEncoreTick = 999999
	s.nextSkyTick = 999999
	if s.nextStickerTick != 60 {
		t.Fatalf("expected Level 8 initial nextStickerTick=60, got %d", s.nextStickerTick)
	}
	spawned := 0
	for tick := 0; tick < 60*60; tick++ {
		s.ticks = tick
		// Move existing stickers leftward at their real velocity & remove offscreen
		alive := s.letterStickers[:0]
		for i := range s.letterStickers {
			st := &s.letterStickers[i]
			st.x += st.vx * stepSec
			if st.x > -40 {
				alive = append(alive, *st)
			}
		}
		s.letterStickers = alive
		before := len(s.letterStickers)
		g.updateL8Spawners(s)
		if len(s.letterStickers) > before {
			spawned += len(s.letterStickers) - before
			// Verify active letters stay unique
			seen := map[byte]bool{}
			for i := range s.letterStickers {
				l := s.letterStickers[i].letter
				if seen[l] {
					t.Fatalf("duplicate active sticker letter %q at tick %d", l, tick)
				}
				seen[l] = true
			}
		}
	}
	if spawned < 22 {
		t.Fatalf("expected Level 8 to spawn >=22 letter stickers over 60s, got %d", spawned)
	}
	t.Logf("Level 8 spawned %d letter stickers over 60s", spawned)
}

func TestVirtuosoSoloArrangementsAllLevels(t *testing.T) {
	for _, lv := range []int{8, 9, 10} {
		g := newGame()
		g.level = lv
		g.l8 = newComposerState(lv, false)
		s := g.l8
		slots := s.levelSlots()
		for slot := l8VoiceSlot(0); slot < l8NumSlots; slot++ {
			wantInst := slots[slot].inst
			minM, maxM := int32(999), int32(-1)
			for bar := 0; bar < 3; bar++ {
				s.songNotes = nil
				chd := s.playingChord
				s.emitSoloVoiceBar(slot, l8PlayheadX+120, chd, 0, bar, 0)
				if len(s.songNotes) < 8 {
					t.Fatalf("L%d slot %v bar %d: expected >=8 virtuoso solo notes, got %d", lv, slots[slot].name, bar, len(s.songNotes))
				}
				for _, nt := range s.songNotes {
					if nt.inst != wantInst {
						t.Fatalf("L%d slot %v solo emitted wrong inst %v (want %v)", lv, slots[slot].name, nt.inst, wantInst)
					}
					if nt.midi < minM {
						minM = nt.midi
					}
					if nt.midi > maxM {
						maxM = nt.midi
					}
				}
			}
			if maxM-minM < 7 {
				t.Fatalf("L%d slot %v solo contour too narrow: %d semitones (%d..%d)", lv, slots[slot].name, maxM-minM, minM, maxM)
			}
		}
	}
}
