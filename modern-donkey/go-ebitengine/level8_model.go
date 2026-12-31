package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"modern-donkey/chamber"
	"strings"
)

func (s *level8State) spawnEncoreCrest(tier int) l8EncoreActor {
	if tier < 1 {
		tier = 1
	} else if tier > 3 {
		tier = 3
	}
	e := l8EncoreActor{
		x:       worldW + 70,
		tierNum: tier,
	}
	switch tier {
	case 1:
		// Tier 1: Brisk Swooper
		e.vx = -295
		e.baseY = 230 + rand.Float64()*70
		e.ampY = 96
		e.phaseSpeed = 0.155
		e.zipsLeft = 1
		e.zipTimer = 65
	case 2:
		// Tier 2: Darting Zig-Zag
		e.vx = -365
		e.baseY = 250 + rand.Float64()*90
		e.ampY = 112
		e.phaseSpeed = 0.190
		e.zipsLeft = 2
		e.zipTimer = 44
	default:
		// Tier 3: Hyper-Zipping Comet
		e.vx = -435
		e.baseY = 270 + rand.Float64()*90
		e.ampY = 128
		e.phaseSpeed = 0.225
		e.zipsLeft = 3
		e.zipTimer = 30
	}
	e.y = e.baseY
	return e
}

func (s *level8State) emitSparkles(x, y float64, count int, clr color.RGBA) {
	if s.mobile {
		count /= 2
		if count < 4 {
			count = 4
		}
	}
	for i := 0; i < count; i++ {
		if s.mobile && len(s.sparkles) >= 48 {
			break
		}
		ang := rand.Float64() * 2 * math.Pi
		spd := 42 + rand.Float64()*135
		life := 24 + rand.Intn(22)
		s.sparkles = append(s.sparkles, l8Sparkle{
			x: x, y: y, vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 26,
			life: life, maxLife: life, size: float32(2.4 + rand.Float64()*3.0), clr: clr,
		})
	}
}

func (s *level8State) emitImpact(x, y float64, label string, clr, flashClr color.RGBA) {
	s.rings = append(s.rings, l8ImpactRing{
		x: x, y: y, maxR: 104, life: 28, maxLife: 28, clr: clr,
	})
	if label != "" {
		s.popups = append(s.popups, l8Popup{
			x: x, y: y - 24, vy: -48, text: label, clr: clr, life: 68, maxLife: 68,
		})
	}
	s.emitSparkles(x, y, 20, clr)
	s.hitFlashTicks = 14
	s.hitFlashClr = flashClr
}

func (s *level8State) hasTargetNearby() bool {
	dx := s.donkeyX()
	inZone := func(x float64) bool {
		return x >= dx-40 && x <= dx+320
	}
	for _, r := range s.roosters {
		if !r.caught && inZone(r.x) {
			return true
		}
	}
	for _, o := range s.orbs {
		if !o.caught && inZone(o.x) {
			return true
		}
	}
	for _, e := range s.encores {
		if !e.caught && inZone(e.x) {
			return true
		}
	}
	for _, l := range s.lanterns {
		if !l.caught && inZone(l.x) {
			return true
		}
	}
	for _, b := range s.birds {
		if !b.caught && inZone(b.x) {
			return true
		}
	}
	for _, rel := range s.relics {
		if !rel.caught && inZone(rel.x) {
			return true
		}
	}
	for _, sg := range s.signs {
		if !sg.caught && inZone(sg.x) {
			return true
		}
	}
	for _, gt := range s.goats {
		if gt.active && !gt.vaulted && inZone(gt.x) {
			return true
		}
	}
	return false
}

func (s *level8State) rightmostGoatX() float64 {
	best := -9999.0
	for _, gt := range s.goats {
		if gt.active && !gt.vaulted && !gt.triggered && gt.x > best {
			best = gt.x
		}
	}
	return best
}

func pitchInRange(pc, lo, hi int32) int32 {
	best := lo
	bestDist := int32(99)
	mid := (lo + hi) / 2
	for m := lo; m <= hi; m++ {
		if ((m%12)+12)%12 == ((pc%12)+12)%12 {
			d := m - mid
			if d < 0 {
				d = -d
			}
			if d < bestDist {
				bestDist = d
				best = m
			}
		}
	}
	return best
}

func (s *level8State) activeNonBirdGroups() int {
	n := len(s.lanterns) + len(s.roosters)
	seenChoice := map[int]bool{}
	countChoice := func(cid int) {
		if cid > 0 {
			if seenChoice[cid] {
				return
			}
			seenChoice[cid] = true
		}
		n++
	}
	for _, r := range s.relics {
		if !r.caught {
			countChoice(r.choiceID)
		}
	}
	for _, sg := range s.signs {
		if !sg.caught {
			countChoice(sg.choiceID)
		}
	}
	for _, o := range s.orbs {
		if !o.caught {
			countChoice(o.choiceID)
		}
	}
	return n
}

func (s *level8State) rightmostBirdX() float64 {
	best := -9999.0
	for _, b := range s.birds {
		if !b.caught && b.x > best {
			best = b.x
		}
	}
	return best
}

func (s *level8State) activeSkyGroups() int {
	n := s.activeNonBirdGroups()
	if len(s.birds) > 0 {
		n++
	}
	return n
}

func (s *level8State) dismissChoiceSiblings(choiceID int) {
	if choiceID <= 0 {
		return
	}
	fade := color.RGBA{200, 192, 174, 255}
	for i := range s.relics {
		r := &s.relics[i]
		if !r.caught && r.choiceID == choiceID {
			r.caught = true
			s.emitSparkles(r.x, r.y+math.Sin(r.phase)*18, 8, fade)
		}
	}
	for i := range s.signs {
		sg := &s.signs[i]
		if !sg.caught && sg.choiceID == choiceID {
			sg.caught = true
			s.emitSparkles(sg.x, sg.y+math.Sin(sg.phase)*16, 8, fade)
		}
	}
	for i := range s.orbs {
		o := &s.orbs[i]
		if !o.caught && o.choiceID == choiceID {
			o.caught = true
			s.emitSparkles(o.x, o.y+math.Sin(o.phase)*22, 8, fade)
		}
	}
}

func (s *level8State) makeChoiceRelic(slot l8VoiceSlot, x, y, vx float64, cid int) l8SoloRelic {
	pool := l8RelicPool[slot]
	if s.level == 9 {
		pool = l9RelicPool[slot]
	} else if s.level == 10 {
		pool = l10RelicPool[slot]
	}
	sp := pool[s.relicCycle%len(pool)]
	s.relicCycle++
	return l8SoloRelic{x: x, y: y, vx: vx, slot: slot, spriteName: sp, choiceID: cid}
}

func (s *level8State) makeChoiceSign(idx int, x, y, vx float64, cid int) l8SignActor {
	var txt string
	var mod l8ModKind
	var fl l8FlourishMode
	var slot l8VoiceSlot
	hasSlot := false
	switch s.level {
	case 8:
		switch idx % 7 {
		case 0:
			txt, mod = "TRADE WIND", l8ModTradeWind
		case 1:
			txt, mod = "CALYPSO LIFT +2", l8ModCalypsoLift
		case 2:
			txt, mod = "LAGOON DRIFT", l8ModLagoonDrift
		case 3:
			txt, fl, slot, hasSlot = "SOLO STEEL PAN", l8BreakSoloCut, l8SlotViolin, true
		case 4:
			txt, fl, slot, hasSlot = "SOLO UKULELE", l8BreakSoloCut, l8SlotCello, true
		case 5:
			txt, fl, slot, hasSlot = "SOLO ISLAND BASS", l8BreakSoloCut, l8SlotBass, true
		default:
			txt, fl, slot, hasSlot = "SOLO MARIMBA", l8BreakSoloCut, l8SlotPerc, true
		}
	case 9:
		switch idx % 7 {
		case 0:
			txt, mod = "TAPE DELAY", l8ModTapeDelay
		case 1:
			txt, mod = "FILTER SWEEP", l8ModFilterSweep
		case 2:
			txt, mod = "WARP OCTAVE", l8ModWarpOctave
		case 3:
			txt, fl, slot, hasSlot = "SOLO MOOG LEAD", l8BreakSoloCut, l8SlotViolin, true
		case 4:
			txt, fl, slot, hasSlot = "SOLO SPACE PAD", l8BreakSoloCut, l8SlotCello, true
		case 5:
			txt, fl, slot, hasSlot = "SOLO MOOG BASS", l8BreakSoloCut, l8SlotBass, true
		default:
			txt, fl, slot, hasSlot = "SOLO COSMIC ARP", l8BreakSoloCut, l8SlotPerc, true
		}
	default:
		switch idx % 7 {
		case 0:
			txt, mod = "VELVET ECHO", l8ModEcho
		case 1:
			txt, mod = "KEY SHIFT +5", l8ModKeyShift
		case 2:
			txt, mod = "PIZZICATO RUSH", l8ModHarpRiver
		case 3:
			txt, fl, slot, hasSlot = "SOLO VIOLIN", l8BreakSoloCut, l8SlotViolin, true
		case 4:
			txt, fl, slot, hasSlot = "SOLO CELLO", l8BreakSoloCut, l8SlotCello, true
		case 5:
			txt, fl, slot, hasSlot = "SOLO BASS", l8BreakSoloCut, l8SlotBass, true
		default:
			txt, fl = "SOLO CUT", l8BreakSoloCut
		}
	}
	lv := s.level
	if lv < 8 || lv > 10 {
		lv = 8
	}
	prop := sceneProp{kind: propSign, text: txt, styleIdx: idx % 4, fontIdx: idx % 4, level: lv, fromL8: true}
	return l8SignActor{x: x, y: y, vx: vx, prop: prop, mod: mod, flourish: fl, soloSlot: slot, hasSoloSlot: hasSlot, choiceID: cid}
}

func (s *level8State) makeMeasureStyleSign(st l8MeasureStyle, x, y, vx float64, cid int) l8SignActor {
	styleIdx := int(st) % 4
	lv := s.level
	if lv < 8 || lv > 10 {
		lv = 8
	}
	prop := sceneProp{kind: propSign, text: measureStyleLabelForLevel(lv, st), styleIdx: styleIdx, fontIdx: styleIdx, level: lv, fromL8: true}
	return l8SignActor{x: x, y: y, vx: vx, prop: prop, measStyle: st, choiceID: cid}
}

func (s *level8State) makeDuoSign(slotA, slotB l8VoiceSlot, txt string, styleIdx int, x, y, vx float64, cid int) l8SignActor {
	lv := s.level
	if lv < 8 || lv > 10 {
		lv = 8
	}
	prop := sceneProp{kind: propSign, text: txt, styleIdx: styleIdx % 4, fontIdx: styleIdx % 4, level: lv, fromL8: true}
	return l8SignActor{
		x: x, y: y, vx: vx, prop: prop,
		flourish: l8BreakDuoCut, soloSlot: slotA, duoSlot: slotB, hasSoloSlot: true, choiceID: cid,
	}
}

func (s *level8State) spawnHighLowChoice() {
	if !s.walkChoiceShown {
		s.walkChoiceShown = true
		s.setBanner("HIGH vs LOW CHOICE! Pick top, bottom, or fly the middle to skip")
	}
	s.nextChoiceID++
	cid := s.nextChoiceID
	vx := -148.0
	x := worldW + 70.0
	highY := 144.0
	lowY := 492.0
	c := s.choiceCycle
	s.choiceCycle++

	highSlots := [2]l8VoiceSlot{l8SlotViolin, l8SlotPerc}
	lowSlots := [2]l8VoiceSlot{l8SlotBass, l8SlotCello}
	switch c % 5 {
	case 0:
		// Next-Measure choice: Rising Lift vs. Dark Drama.
		s.signs = append(s.signs,
			s.makeMeasureStyleSign(l8StyleRising, x, highY, vx, cid),
			s.makeMeasureStyleSign(l8StyleDark, x, lowY, vx, cid),
		)
	case 1:
		// Duo vs. Duo choice using the active level's ensemble names.
		dHi, dLo := "VIOLIN CELLO DUO", "BASS PIZZ DUO"
		if s.level == 8 {
			dHi, dLo = "PAN & UKE DUO", "BASS & MARIMBA"
		} else if s.level == 9 {
			dHi, dLo = "LEAD & PAD DUO", "BASS & ARP DUO"
		}
		s.signs = append(s.signs,
			s.makeDuoSign(l8SlotViolin, l8SlotCello, dHi, 1, x, highY, vx, cid),
			s.makeDuoSign(l8SlotBass, l8SlotPerc, dLo, 2, x, lowY, vx, cid),
		)
	case 2:
		// Solo vs. Solo: pick High voice or Low voice.
		hs := highSlots[(c/5)%2]
		ls := lowSlots[(c/5)%2]
		s.relics = append(s.relics,
			s.makeChoiceRelic(hs, x, highY, vx, cid),
			s.makeChoiceRelic(ls, x, lowY, vx, cid),
		)
	case 3:
		// Next-Measure choice: Spiccato Dance vs. Waltz Sway (level-themed labels).
		s.signs = append(s.signs,
			s.makeMeasureStyleSign(l8StyleSpiccato, x, highY, vx, cid),
			s.makeMeasureStyleSign(l8StyleWaltz, x, lowY, vx, cid),
		)
	default:
		if (c/5)%2 == 0 {
			// Alternate Duo vs. Duo choice.
			dHi, dLo := "VIOLIN PIZZ DUO", "CELLO BASS DUO"
			if s.level == 8 {
				dHi, dLo = "PAN & MARIMBA", "UKE & BASS DUO"
			} else if s.level == 9 {
				dHi, dLo = "LEAD & ARP DUO", "PAD & BASS DUO"
			}
			s.signs = append(s.signs,
				s.makeDuoSign(l8SlotViolin, l8SlotPerc, dHi, 0, x, highY, vx, cid),
				s.makeDuoSign(l8SlotCello, l8SlotBass, dLo, 3, x, lowY, vx, cid),
			)
		} else {
			ls := lowSlots[(c/5)%2]
			s.signs = append(s.signs, s.makeChoiceSign(c/2, x, highY, vx, cid))
			s.relics = append(s.relics, s.makeChoiceRelic(ls, x, lowY, vx, cid))
		}
	}
}

func queuedRosterLabel(voices [l8NumSlots]bool) string {
	var names []string
	for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
		if voices[i] {
			names = append(names, strings.ToUpper(l8Slots[i].name))
		}
	}
	if len(names) == 0 {
		return "FULL ENSEMBLE"
	}
	if len(names) == int(l8NumSlots) {
		return "FULL ENSEMBLE"
	}
	return strings.Join(names, " + ")
}

func (g *game) recordComposerEvent(lv int, tick int, inst chamber.InstrumentID, midi, vel int32, dur int, slur bool) {
	g.l8Composition.Events = append(g.l8Composition.Events, chamber.RecordedEvent{
		Tick: g.l8CompTickOffset + tick, Inst: inst, Midi: midi, Vel: vel, DurTicks: dur, Slurred: slur,
	})
	if lv >= 8 && lv <= 10 {
		idx := lv - 7
		g.levelComps[idx].Events = append(g.levelComps[idx].Events, chamber.RecordedEvent{
			Tick: tick, Inst: inst, Midi: midi, Vel: vel, DurTicks: dur, Slurred: slur,
		})
		if tick+dur > g.levelComps[idx].TotalTicks {
			g.levelComps[idx].TotalTicks = tick + dur
		}
	}
}

func (s *level8State) activeVoiceCount() int {
	if s == nil {
		return 0
	}
	n := 0
	for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
		if s.playingVoices[i] {
			n++
		}
	}
	return n
}

func (s *level8State) spawnL10OpeningWall() {
	if s == nil {
		return
	}
	s.nextChoiceID++
	cid := s.nextChoiceID
	order := [4]l8VoiceSlot{l8SlotViolin, l8SlotPerc, l8SlotCello, l8SlotBass}
	ys := [4]float64{144, 258, 372, 486}
	for i := 0; i < 4; i++ {
		s.relics = append(s.relics, s.makeChoiceRelic(order[i], worldW-80, ys[i], -124, cid))
	}
}

func (g *game) queueNextMovementVoices(voices [l8NumSlots]bool, ix, iy float64) {
	g.queueNextMovementVoicesInBars(voices, 2, ix, iy)
}

func (g *game) queueNextMovementVoicesInBars(voices [l8NumSlots]bool, bars int, ix, iy float64) {
	s := g.l8
	if s == nil {
		return
	}
	if bars < 1 {
		bars = 1
	}
	prev := s.playingVoices
	if s.hasQueuedRoster {
		prev = s.queuedVoices
	}
	s.queuedVoices = voices
	s.hasQueuedRoster = true
	s.queuedBarsLeft = bars
	s.queuedBannerFlash = 50
	previewSlot := l8SlotViolin
	foundPreview := false
	for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
		if voices[i] {
			s.slotPulse[i] = 1.0
			g.run.l8LeadUsed[i] = true
			if !prev[i] && !foundPreview {
				previewSlot = i
				foundPreview = true
			}
		}
	}
	if !foundPreview {
		for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
			if voices[i] {
				previewSlot = i
				break
			}
		}
	}
	// Immediate unrecorded confirmation note on the queued voice so joining feels tactile.
	slots := s.levelSlots()
	chd := s.currentChord()
	sh := s.keyShift
	var pm int32
	switch previewSlot {
	case l8SlotBass:
		pm = chd.Bass + sh
	case l8SlotCello:
		pm = chd.Cello + sh
	case l8SlotPerc:
		pm = pitchInRange(chd.Tones[1]+sh, 55, 74)
	default:
		pm = pitchInRange(chd.Tones[2]+sh, 64, 79)
	}
	s.queueFlourish(0, slots[previewSlot].inst, pm, 86, 28, false, previewSlot)
	s.rearrangeQueuedRosterInBars(bars)

	lbl := queuedRosterLabel(voices)
	barWord := "BARS"
	if bars == 1 {
		barWord = "BAR"
	}
	cyan := color.RGBA{134, 244, 224, 255}
	msg := fmt.Sprintf("IN %d %s: %s", bars, barWord, lbl)
	s.setBanner(msg)
	s.emitImpact(ix, iy, msg, cyan, cyan)
	if g.sound != nil {
		g.sound.playEvents([]string{"l8_soft_ping"}, 8)
	}
}

func (g *game) collectL8LetterSticker(st *l8LetterSticker) {
	s := g.l8
	if s == nil || st == nil || st.collected {
		return
	}
	st.collected = true
	st.exitVY = -240
	st.exitAlpha = 1.0
	lv := s.level
	if lv < 8 || lv > 10 {
		lv = 8
	}
	if st.spriteName != "" {
		if st.isObject {
			g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: st.spriteName, level: lv, fromL8: true})
		} else {
			g.run.nature = append(g.run.nature, sceneProp{kind: propPerson, spriteName: st.spriteName, level: lv, fromL8: true})
		}
	}
	g.score += 35
	sy := st.y + math.Sin(st.phase)*10
	softGold := color.RGBA{242, 224, 174, 255}
	s.emitSparkles(st.x, sy, 6, softGold)
	deg := string(byte('0' + letterScaleDegree(st.letter)))
	if g.sound != nil {
		g.sound.playEvents([]string{"l8_sticker_soft_" + deg}, s.level)
	}
}

func (g *game) tryCollectL8LetterSticker(ch byte) bool {
	s := g.l8
	if s == nil || s.ending != l8EndNone {
		return false
	}
	bestIdx := -1
	bestX := math.MaxFloat64
	for i := range s.letterStickers {
		st := &s.letterStickers[i]
		if st.collected || st.x < 18 || st.x > worldW-18 {
			continue
		}
		if st.letter == ch && st.x < bestX {
			bestX = st.x
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return false
	}
	g.collectL8LetterSticker(&s.letterStickers[bestIdx])
	return true
}

func (g *game) tryTapL8LetterSticker(fx, fy float64) bool {
	s := g.l8
	if s == nil || s.ending != l8EndNone {
		return false
	}
	pad := 58.0
	if g.controls().isMobile() {
		pad = 76.0
	}
	for i := range s.letterStickers {
		st := &s.letterStickers[i]
		if st.collected || st.x < 18 || st.x > worldW-18 {
			continue
		}
		sy := st.y + math.Sin(st.phase)*10
		if math.Hypot(fx-st.x, fy-sy) <= pad {
			g.collectL8LetterSticker(st)
			return true
		}
	}
	return false
}

func (g *game) tryTriggerL10RoosterKey(ch byte) bool {
	s := g.l8
	if s == nil || !s.hasMovements() || s.ending != l8EndNone {
		return false
	}
	for i := range s.roosters {
		r := &s.roosters[i]
		if r.caught || !r.inRange || r.comboHit >= 2 {
			continue
		}
		if r.combo[r.comboHit] == ch {
			ry := r.y + math.Sin(r.phase)*28
			r.comboHit++
			deg := string(byte('0' + letterScaleDegree(ch)))
			if r.comboHit >= 2 {
				r.caught = true
				g.advanceMovement(r.x, ry)
			} else {
				if g.sound != nil {
					g.sound.playEvents([]string{"ping_1_" + deg}, 8)
				}
				gold := color.RGBA{252, 224, 134, 255}
				s.emitSparkles(r.x, ry, 10, gold)
				s.emitImpact(r.x, ry, string(ch)+"...", gold, gold)
			}
			return true
		}
	}
	return false
}

func (g *game) tryTapL10Rooster(r *l8Rooster, ry float64) bool {
	s := g.l8
	if s == nil || r == nil || r.caught || !r.inRange {
		return false
	}
	if r.tapCount == 1 && s.ticks-r.lastTapTick <= 36 {
		r.caught = true
		g.advanceMovement(r.x, ry)
		return true
	}
	r.tapCount = 1
	r.lastTapTick = s.ticks
	if g.sound != nil {
		g.sound.playEvents([]string{"ping_gold_0_2"}, 8)
	}
	gold := color.RGBA{252, 224, 134, 255}
	s.rings = append(s.rings, l8ImpactRing{x: r.x, y: ry, maxR: 72, life: 22, maxLife: 22, clr: gold})
	s.popups = append(s.popups, l8Popup{x: r.x, y: ry - 32, vy: -36, text: "TAP AGAIN! (1/2)", clr: gold, life: 42, maxLife: 42})
	return false
}

func (g *game) triggerDuoFlourish(slotA, slotB l8VoiceSlot, bars int, ix, iy float64) {
	s := g.l8
	if s == nil {
		return
	}
	if bars < 1 {
		bars = l8PlayerSoloBars
	}
	if slotA < 0 || slotA >= l8NumSlots {
		slotA = l8SlotViolin
	}
	if slotB < 0 || slotB >= l8NumSlots || slotB == slotA {
		slotB = (slotA + 1) % l8NumSlots
	}
	if s.usesQueuedInstrumentation() {
		var voices [l8NumSlots]bool
		voices[slotA] = true
		voices[slotB] = true
		g.queueNextMovementVoices(voices, ix, iy)
		return
	}
	s.flourishMode = l8BreakDuoCut
	s.schedFlourishMode = l8BreakDuoCut
	s.schedFlourishBars = bars
	s.soloCutSlot = slotA
	s.schedSoloCutSlot = slotA
	s.duoCutSlot = slotB
	s.schedDuoCutSlot = slotB
	s.spotlight = slotA
	s.lastStringSpot = slotA
	s.slotPulse[slotA] = 1.0
	s.slotPulse[slotB] = 1.0
	g.run.l8LeadUsed[slotA] = true
	g.run.l8LeadUsed[slotB] = true
	s.applyLiveMix(g.l8Ensemble)
	s.rearrangeFromNextMeasure(false, "")

	if g.sound != nil {
		g.sound.playEvents([]string{"l8_soft_ping"}, 7)
	}
	pearl := color.RGBA{242, 232, 206, 255}
	slots := s.levelSlots()
	lbl := "DUO: " + strings.ToUpper(slots[slotA].name) + " + " + strings.ToUpper(slots[slotB].name)
	s.setBanner(fmt.Sprintf("%s (%d BARS)!", lbl, bars))
	s.emitImpact(ix, iy, lbl, pearl, pearl)

	chd := s.currentChord()
	shift := s.keyShift
	queueSlotCue := func(delay int, slot l8VoiceSlot) {
		inst := slots[slot].inst
		switch slot {
		case l8SlotBass:
			s.queueFlourish(delay, inst, pitchInRange(chd.Bass+shift, 31, 55), 82, 40, false, l8SlotBass)
		case l8SlotCello:
			s.queueFlourish(delay, inst, pitchInRange(chd.Cello+shift, 45, 66), 80, 44, true, l8SlotCello)
		case l8SlotPerc:
			s.queueFlourish(delay, inst, pitchInRange(chd.Tones[1]+shift, 55, 74), 82, 24, false, l8SlotPerc)
		default:
			s.queueFlourish(delay, inst, pitchInRange(chd.Tones[2]+shift, 64, 79), 84, 44, true, l8SlotViolin)
		}
	}
	queueSlotCue(0, slotA)
	queueSlotCue(5, slotB)
}

func (g *game) triggerNextMeasureStyle(style l8MeasureStyle, ix, iy float64) {
	s := g.l8
	if s == nil || style == l8StyleNormal {
		return
	}
	s.schedStyle = style
	s.schedStyleBars = 2
	// Clear any queued solo cut so the full-string measure style lands cleanly.
	s.schedFlourishMode = l8BreakNone
	s.schedFlourishBars = 0
	s.rearrangeFromNextMeasure(false, "")

	lbl := measureStyleLabelForLevel(s.level, style)
	pearl := color.RGBA{242, 232, 206, 255}
	s.setBanner("NEXT MEASURE: " + lbl + "!")
	s.emitImpact(ix, iy, "NEXT: "+lbl, pearl, pearl)
	if g.sound != nil {
		g.sound.playEvents([]string{"ping"}, 7)
	}
	chd := s.currentChord()
	shift := s.keyShift
	slots := s.levelSlots()
	bassInst := slots[l8SlotBass].inst
	midInst := slots[l8SlotCello].inst
	leadInst := slots[l8SlotViolin].inst
	percInst := slots[l8SlotPerc].inst
	hiMidInst := midInst
	if s.level >= 10 || s.level < 8 {
		hiMidInst = chamber.InstViola
	}
	switch style {
	case l8StyleRising:
		s.queueFlourish(0, midInst, pitchInRange(chd.Tones[0]+shift, 45, 62), 104, 34, true, l8SlotCello)
		s.queueFlourish(4, hiMidInst, pitchInRange(chd.Tones[1]+shift, 55, 69), 106, 36, true, l8SlotCello)
		s.queueFlourish(8, leadInst, pitchInRange(chd.Tones[2]+shift, 67, 81), 112, 46, true, l8SlotViolin)
	case l8StyleWaltz:
		s.queueFlourish(0, bassInst, chd.Bass+shift, 108, 42, false, l8SlotBass)
		s.queueFlourish(6, hiMidInst, chd.Viola+shift, 96, 28, true, l8SlotCello)
		s.queueFlourish(12, midInst, chd.Cello+shift, 96, 28, true, l8SlotCello)
	case l8StyleDark:
		s.queueFlourish(0, bassInst, chd.Bass+shift, 114, 56, false, l8SlotBass)
		s.queueFlourish(4, midInst, chd.Cello+shift, 110, 52, true, l8SlotCello)
	case l8StyleSpiccato:
		s.queueFlourish(0, percInst, pitchInRange(chd.Tones[0]+shift, 58, 72), 108, 22, false, l8SlotPerc)
		s.queueFlourish(4, leadInst, pitchInRange(chd.Tones[2]+shift, 66, 79), 108, 22, false, l8SlotViolin)
		s.queueFlourish(8, percInst, pitchInRange(chd.Tones[1]+shift, 58, 74), 108, 22, false, l8SlotPerc)
	}
}

func (g *game) triggerFlourish(mode l8FlourishMode, soloSlot l8VoiceSlot, bars int, ix, iy float64, fromPlayer bool) {
	s := g.l8
	if s == nil {
		return
	}
	if bars < 1 {
		bars = 1
	}
	if mode != l8BreakSoloCut {
		mode = l8BreakSoloCut
	}
	if soloSlot < 0 || soloSlot >= l8NumSlots {
		soloSlot = l8SlotViolin
	}
	s.flourishMode = mode
	s.schedFlourishMode = mode
	s.schedFlourishBars = bars
	s.barsSinceFlourish = 0
	s.soloCutSlot = soloSlot
	s.schedSoloCutSlot = soloSlot
	s.spotlight = soloSlot
	s.lastStringSpot = soloSlot
	g.run.l8LeadUsed[soloSlot] = true
	s.slotPulse[soloSlot] = 1.0
	s.applyLiveMix(g.l8Ensemble)
	s.rearrangeFromNextMeasure(false, "")

	if !fromPlayer {
		return
	}
	if g.sound != nil {
		g.sound.playEvents([]string{"l8_soft_ping"}, 7)
	}
	chd := s.currentChord()
	shift := s.keyShift
	slots := s.levelSlots()
	pearl := color.RGBA{242, 232, 206, 255}
	lbl := "VIRTUOSO SOLO: " + strings.ToUpper(slots[soloSlot].name)
	if bars > 1 {
		s.setBanner(fmt.Sprintf("%s (%d BARS)!", lbl, bars))
	} else {
		s.setBanner(lbl + "!")
	}
	s.emitImpact(ix, iy, lbl, pearl, pearl)
	// Big immediate 4-note rising chord-tone entry arpeggio on the solo instrument.
	lo, hi := int32(55), int32(81)
	switch soloSlot {
	case l8SlotBass:
		lo, hi = 31, 55
	case l8SlotCello:
		lo, hi = 43, 66
	case l8SlotPerc:
		lo, hi = 55, 76
	}
	arp := chordArpPitches(chd, shift, lo, hi)
	if len(arp) > 0 {
		for k := 0; k < 4; k++ {
			idx := (k * (len(arp) - 1)) / 3
			s.queueFlourish(k*4, slots[soloSlot].inst, arp[idx], int32(94+k*6), 34, soloSlot == l8SlotViolin || soloSlot == l8SlotCello, soloSlot)
		}
	}
}

func (g *game) setLevel8Spotlight(slot l8VoiceSlot) {
	s := g.l8
	if s == nil {
		return
	}
	if s.usesQueuedInstrumentation() {
		// Level 10 bottom panel is strictly display-only; players build the ensemble in the sky!
		return
	}
	s.spotlight = slot
	s.lastStringSpot = slot
	s.slotPulse[slot] = 1.0
	g.run.l8LeadUsed[slot] = true
	s.applyLiveMix(g.l8Ensemble)
	s.rearrangeFromNextMeasure(false, "")
	s.setBanner("SOLO: " + l8Slots[slot].name)

	xs, cy, _ := s.medallionLayout()
	pearl := color.RGBA{242, 232, 206, 255}
	s.emitImpact(xs[slot], cy-16, "LEAD: "+strings.ToUpper(l8Slots[slot].name), pearl, pearl)
	if g.sound != nil {
		g.sound.playEvents([]string{"ping"}, 7)
	}

	chd := s.currentChord()
	shift := s.keyShift
	switch slot {
	case l8SlotBass:
		s.queueFlourish(0, chamber.InstContrabass, chd.Bass+shift, 112, 48, false, l8SlotBass)
		s.queueFlourish(6, chamber.InstContrabass, chd.Bass+12+shift, 98, 42, false, l8SlotBass)
	case l8SlotCello:
		s.queueFlourish(0, chamber.InstCello, chd.Cello+shift, 108, 52, true, l8SlotCello)
		s.queueFlourish(6, chamber.InstViola, chd.Viola+shift, 100, 48, true, l8SlotCello)
	case l8SlotViolin:
		hi := pitchInRange(chd.Tones[2]+shift, 67, 79)
		s.queueFlourish(0, chamber.InstViolin, hi-2, 98, 22, true, l8SlotViolin)
		s.queueFlourish(5, chamber.InstViolin, hi, 112, 58, true, l8SlotViolin)
	case l8SlotPerc:
		p1 := pitchInRange(chd.Tones[0]+shift, 55, 70)
		p2 := pitchInRange(chd.Tones[1]+shift, 58, 72)
		p3 := pitchInRange(chd.Tones[2]+shift, 62, 78)
		s.queueFlourish(0, chamber.InstPizzicato, p1, 112, 26, false, l8SlotPerc)
		s.queueFlourish(4, chamber.InstPizzicato, p2, 112, 26, false, l8SlotPerc)
		s.queueFlourish(8, chamber.InstPizzicato, p3, 116, 28, false, l8SlotPerc)
	}
}

// pickChorusHarmonyMidi selects a consonant triad tone (preferring 3rds/6ths)
// in Choir range that harmonizes cleanly with melodyMidi without 2nd/7th clashes.

func (g *game) catchSongbird(b *l8Songbird) {
	s := g.l8
	if s == nil || b == nil || b.caught || b.dismissed {
		return
	}
	b.caught = true
	by := b.y + math.Sin(b.phase)*5
	// Lock out the opposite branch of a Dual High/Low Chorus Fork while keeping the shared rejoin active.
	if b.forkID > 0 && b.track != 0 {
		for i := range s.birds {
			ob := &s.birds[i]
			if !ob.caught && ob.forkID == b.forkID && ob.track != 0 && ob.track != b.track {
				ob.caught = true
				ob.dismissed = true
				dissolveClr := color.RGBA{128, 224, 212, 255}
				if ob.isLow {
					dissolveClr = color.RGBA{244, 174, 108, 255}
				}
				s.emitSparkles(ob.x, ob.y+math.Sin(ob.phase)*5, 4, dissolveClr)
			}
		}
	}
	s.jumpStrain = 0
	if b.spriteName != "" && b.stepIdx%2 == 0 {
		lv := s.level
		if lv < 8 || lv > 10 {
			lv = 8
		}
		if b.isObject {
			g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: b.spriteName, level: lv, fromL8: true})
		} else {
			g.run.nature = append(g.run.nature, sceneProp{kind: propPerson, spriteName: b.spriteName, level: lv, fromL8: true})
		}
	}
	g.score += 40
	s.chorusCombo++
	if b.flockID != s.activeFlockID {
		s.activeFlockID = b.flockID
		s.flockCaught = 1
	} else {
		s.flockCaught++
	}
	streak := s.flockCaught
	if streak < 1 {
		streak = 1
	} else if streak > 4 {
		streak = 4
	}
	vel := int32(106 + streak*4)
	if vel > 124 {
		vel = 124
	}

	// Use the pre-harmonized measure chord pitch when beat-locked; fall back to live chord quantization.
	cm := b.midi
	if cm <= 0 {
		normY := (by - 148.0) / (492.0 - 148.0)
		if normY < 0 {
			normY = 0
		} else if normY > 1 {
			normY = 1
		}
		cm = chamber.QuantizeChordTone(chamber.InstChoir, normY, s.currentChord(), s.keyShift, 0)
	}
	dur := b.durTicks
	if dur < 32 {
		dur = 32
	} else if dur > 62 {
		dur = 62
	}
	// Release cleanly before the next chord change so standalone Chorus phrases never bleed across barlines.
	if s.scrollVX < -20 {
		stepPx := -s.scrollVX * stepSec
		for _, bl := range s.barLines {
			if bl.x > b.x+8 {
				remTicks := int(math.Floor((bl.x - b.x) / stepPx))
				if remTicks >= 24 && dur > remTicks-4 {
					dur = remTicks - 4
				}
				break
			}
		}
	}
	// Queue vocal harmony onto the living score at exact beat X.
	// skipScrollOnce prevents double-scrolling later in the same tick after updateL8Actors scrolled b.x.
	s.addSongNoteEx(l8SlotViolin, chamber.InstChoir, b.x, cm, dur, 104, true, true, false)
	nt := &s.songNotes[len(s.songNotes)-1]
	nt.isChoirMel = true
	nt.played = false
	nt.skipScrollOnce = true
	nt.visAlpha = 1.0

	dx := s.donkeyX()
	phraseTarget := b.flockSize
	if phraseTarget < 1 {
		phraseTarget = 4
	}
	teal := color.RGBA{128, 224, 212, 255}
	if b.isLow {
		teal = color.RGBA{246, 178, 114, 255}
	}
	earnedMagnet := s.chorusCombo > 0 && s.chorusCombo%l8ChorusMagnetTarget == 0
	modCombo := s.chorusCombo % l8ChorusMagnetTarget
	if earnedMagnet {
		s.chorusMagnetTicks = l8ChorusMagnetDurTicks
		s.chorusMagnetFlash = 34
		if g.sound != nil {
			g.sound.playEvents([]string{"l8_shield_up"}, 8)
		}
		magClr := color.RGBA{152, 240, 216, 255}
		s.rings = append(s.rings, l8ImpactRing{x: dx, y: l8DonkeyBaseY + s.donkeyY, maxR: 132, life: 32, maxLife: 32, clr: magClr})
		s.emitSparkles(dx, l8DonkeyBaseY+s.donkeyY, 16, color.RGBA{252, 224, 134, 255})
		s.emitImpact(b.x, by, "CHORUS MAGNET! (12x)", magClr, magClr)
		s.setBanner("3-PHRASE COMBO! Rooster & Visual Sky Magnet active!")
	} else if modCombo == 4 || modCombo == 8 {
		phNum := modCombo / 4
		ringClr := color.RGBA{136, 232, 214, 255}
		s.rings = append(s.rings, l8ImpactRing{x: dx, y: l8DonkeyBaseY + s.donkeyY, maxR: 102, life: 26, maxLife: 26, clr: ringClr})
		s.emitSparkles(dx, l8DonkeyBaseY+s.donkeyY, 8, color.RGBA{252, 224, 134, 255})
		s.emitImpact(b.x, by, fmt.Sprintf("PHRASE COMBO %d/3!", phNum), ringClr, ringClr)
	}
	if streak >= phraseTarget {
		g.score += 100
		g.run.l8Songbirds++
		s.celebrateTicks = 48
		s.launchFireworks(1)
		s.spawnMidPlants(3)
		if g.sound != nil {
			g.sound.playEvents([]string{"l8_fw_launch"}, 8)
		}
		if !earnedMagnet && modCombo != 4 && modCombo != 8 {
			s.emitImpact(b.x, by, "CHORUS PHRASE!", teal, teal)
			s.setBanner("CHORUS PHRASE! Clean vocal harmony!")
		}
	} else if !earnedMagnet && modCombo != 4 && modCombo != 8 {
		s.emitImpact(b.x, by, fmt.Sprintf("CHORUS +%d", streak), teal, teal)
	}
}

func (g *game) catchSoloRelic(rel *l8SoloRelic) {
	s := g.l8
	if s == nil || rel == nil || rel.caught {
		return
	}
	rel.caught = true
	s.dismissChoiceSiblings(rel.choiceID)
	g.score += 60
	if rel.spriteName != "" {
		lv := s.level
		if lv < 8 || lv > 10 {
			lv = 8
		}
		g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: rel.spriteName, level: lv, fromL8: true})
	}
	s.choirSurgeTicks = 0
	ry := rel.y + math.Sin(rel.phase)*18
	if s.celebrateTicks < 44 {
		s.celebrateTicks = 44
	}
	if s.usesQueuedInstrumentation() {
		if s.activeVoiceCount() == 0 {
			// Opening pick: immediately activate this single instrument and dismiss the other 3.
			s.playingVoices = [l8NumSlots]bool{}
			s.playingVoices[rel.slot] = true
			s.hasQueuedRoster = false
			s.queuedBarsLeft = 0
			s.queuedVoices = [l8NumSlots]bool{}
			s.slotPulse[rel.slot] = 1.0
			g.run.l8LeadUsed[rel.slot] = true
			s.l10NextJoinBar = s.barsCompleted + 2
			s.l10JoinOffers = 0
			s.applyLiveMix(g.l8Ensemble)
			s.populateImmediateL10Entry()
			slotName := strings.ToUpper(s.levelSlots()[rel.slot].name)
			gold := color.RGBA{252, 224, 114, 255}
			s.setBanner("OPENING VOICE: " + slotName + "!")
			s.emitImpact(rel.x, ry, "PLAYING: "+slotName, gold, gold)
			chd := s.currentChord()
			shift := s.keyShift
			slots := s.levelSlots()
			lo, hi := int32(55), int32(79)
			switch rel.slot {
			case l8SlotBass:
				lo, hi = 31, 52
			case l8SlotCello:
				lo, hi = 43, 64
			}
			arp := chordArpPitches(chd, shift, lo, hi)
			if len(arp) > 0 {
				for k := 0; k < 4; k++ {
					idx := (k * (len(arp) - 1)) / 3
					s.queueFlourish(k*4, slots[rel.slot].inst, arp[idx], int32(94+k*6), 34, rel.slot == l8SlotViolin || rel.slot == l8SlotCello, rel.slot)
				}
			}
			if g.sound != nil {
				g.sound.playEvents([]string{"l8_soft_ping"}, 8)
			}
			return
		}
		if !s.playingVoices[rel.slot] {
			// New instrument joining: bring it in cleanly on the next downbeat (1 bar)!
			base := s.playingVoices
			if s.hasQueuedRoster {
				base = s.queuedVoices
			}
			base[rel.slot] = true
			g.queueNextMovementVoicesInBars(base, 1, rel.x, ry)
			return
		}
		// Already playing: unleash a 3-bar virtuoso Solo showcase (keeps earned roster afterward!).
		g.triggerFlourish(l8BreakSoloCut, rel.slot, l8PlayerSoloBars, rel.x, ry, true)
		return
	}
	g.triggerFlourish(l8BreakSoloCut, rel.slot, l8PlayerSoloBars, rel.x, ry, true)
}

func (g *game) catchMusicalSign(sg *l8SignActor) {
	s := g.l8
	if s == nil || sg == nil || sg.caught {
		return
	}
	sg.caught = true
	s.dismissChoiceSiblings(sg.choiceID)
	g.score += 75
	g.run.signs = append(g.run.signs, sg.prop)
	sy := sg.y + math.Sin(sg.phase)*16
	if s.celebrateTicks < 44 {
		s.celebrateTicks = 44
	}
	if sg.measStyle != l8StyleNormal {
		g.triggerNextMeasureStyle(sg.measStyle, sg.x, sy)
	} else if sg.flourish == l8BreakDuoCut {
		g.triggerDuoFlourish(sg.soloSlot, sg.duoSlot, l8PlayerSoloBars, sg.x, sy)
	} else if sg.flourish == l8BreakSoloCut {
		slot := l8VoiceSlot(s.signCycle % int(l8NumSlots))
		if sg.hasSoloSlot {
			slot = sg.soloSlot
		}
		g.triggerFlourish(sg.flourish, slot, l8PlayerSoloBars, sg.x, sy, true)
	} else {
		g.activateMod(sg.mod, sg.x, sy, false)
	}
}

func (g *game) advanceMovement(ix, iy float64) {
	s := g.l8
	if s == nil || s.movement >= 4 || s.ending != l8EndNone {
		return
	}
	s.movement++
	s.movementBars = 0
	s.jumpStrain = 0
	s.celebrateTicks = 54
	g.run.roosters++
	g.score += 150
	spec := chamber.Movement(s.movement)
	s.scrollVX = -spec.ScrollSpeed
	if s.usesQueuedInstrumentation() {
		if s.hasQueuedRoster {
			anyOn := false
			for _, on := range s.queuedVoices {
				if on {
					anyOn = true
					break
				}
			}
			if anyOn {
				s.playingVoices = s.queuedVoices
			}
		}
		s.hasQueuedRoster = false
		s.queuedBarsLeft = 0
		s.queuedVoices = [l8NumSlots]bool{}
		s.applyLiveMix(g.l8Ensemble)
	}
	// Current measure finishes cleanly; old next-measure notes dissolve and the new movement blooms behind a double barline!
	s.rearrangeFromNextMeasure(true, fmt.Sprintf("%s · %s", spec.Roman, spec.Name))

	pearl := color.RGBA{244, 228, 192, 255}
	s.setBanner(fmt.Sprintf("%s · %s!", spec.Roman, spec.Name))
	s.emitImpact(ix, iy, fmt.Sprintf("%s · %s!", spec.Roman, spec.Name), pearl, pearl)
	s.slotPulse[l8SlotPerc] = 1.0
	s.slotPulse[l8SlotViolin] = 1.0

	if g.sound != nil {
		g.sound.playEvents([]string{"rooster_tinkle_in", "one_up"}, 7)
	}
	chd := spec.Chords[0]
	sh := s.keyShift
	s.queueFlourish(0, chamber.InstContrabass, chd.Bass+sh, 108, 66, false, l8SlotBass)
	s.queueFlourish(4, chamber.InstCello, chd.Cello+sh, 108, 64, true, l8SlotCello)
	s.queueFlourish(9, chamber.InstViola, chd.Viola+sh, 104, 62, true, l8SlotCello)
	s.queueFlourish(14, chamber.InstViolin, pitchInRange(chd.Tones[2]+sh, 69, 81), 112, 72, true, l8SlotViolin)
}

func (g *game) activateMod(kind l8ModKind, x, y float64, fromOrb bool) {
	s := g.l8
	if s == nil {
		return
	}
	// Restore previous key shift cleanly before switching modifier.
	if s.keyShift != 0 {
		s.transposeQueuedNotes(-s.keyShift)
		s.keyShift = 0
	}
	s.modKind = kind
	s.modTicks = 15 * 60
	s.jumpStrain = 0
	if s.celebrateTicks < 46 {
		s.celebrateTicks = 46
	}
	if fromOrb {
		g.run.l8Orbs++
	}
	g.score += 50
	if g.sound != nil {
		g.sound.playEvents([]string{"l8_soft_ping"}, 7)
	}
	chd := s.currentChord()
	slots := s.levelSlots()
	switch kind {
	case l8ModTradeWind:
		clr := color.RGBA{116, 224, 212, 255}
		s.setBanner("TRADE WIND! Warm sunlit island sustain!")
		s.emitImpact(x, y, "TRADE WIND!", clr, clr)
		s.queueFlourish(0, slots[l8SlotViolin].inst, pitchInRange(chd.Tones[2], 64, 79), 82, 54, false, l8SlotViolin)
		if s.sunbeamTicks < 6*60 {
			s.sunbeamTicks = 6 * 60
		}
	case l8ModCalypsoLift:
		s.keyShift = 2
		s.transposeQueuedNotes(2)
		clr := color.RGBA{252, 206, 108, 255}
		s.setBanner("CALYPSO LIFT +2! Bright island modulation!")
		s.emitImpact(x, y, "CALYPSO LIFT +2!", clr, clr)
		s.queueFlourish(0, slots[l8SlotViolin].inst, pitchInRange(chd.Tones[2]+2, 64, 81), 84, 42, false, l8SlotViolin)
	case l8ModLagoonDrift:
		clr := color.RGBA{96, 228, 224, 255}
		s.setBanner("LAGOON DRIFT! Shimmering steel-pan sparkles!")
		s.emitImpact(x, y, "LAGOON DRIFT!", clr, clr)
		s.queueFlourish(0, slots[l8SlotPerc].inst, pitchInRange(chd.Tones[1], 58, 76), 80, 32, false, l8SlotPerc)
		if s.lagoonTicks < 6*60 {
			s.lagoonTicks = 6 * 60
		}
	case l8ModTapeDelay:
		clr := color.RGBA{164, 198, 248, 255}
		s.setBanner("TAPE DELAY! Spacious analog echoes!")
		s.emitImpact(x, y, "TAPE DELAY!", clr, clr)
		s.applyLiveMix(g.l8Ensemble)
		s.queueFlourish(0, slots[l8SlotViolin].inst, pitchInRange(chd.Tones[2], 64, 79), 82, 56, true, l8SlotViolin)
		if s.auroraTicks < 6*60 {
			s.auroraTicks = 6 * 60
		}
	case l8ModFilterSweep:
		clr := color.RGBA{234, 118, 208, 255}
		s.setBanner("FILTER SWEEP! Resonant Moog ladder open!")
		s.emitImpact(x, y, "FILTER SWEEP!", clr, clr)
		s.applyLiveMix(g.l8Ensemble)
		s.queueFlourish(0, slots[l8SlotPerc].inst, pitchInRange(chd.Tones[2], 58, 79), 82, 30, false, l8SlotPerc)
		if s.pulsarTicks < 6*60 {
			s.pulsarTicks = 6 * 60
		}
	case l8ModWarpOctave:
		clr := color.RGBA{112, 236, 232, 255}
		s.setBanner("WARP OCTAVE! Soaring cosmic synth lift!")
		s.emitImpact(x, y, "WARP OCTAVE!", clr, clr)
		s.queueFlourish(0, slots[l8SlotCello].inst, pitchInRange(chd.Tones[0]+12, 55, 74), 78, 60, true, l8SlotCello)
		if s.meteorTicks < 5*60 {
			s.meteorTicks = 5 * 60
		}
	case l8ModEcho:
		clr := color.RGBA{164, 194, 242, 255}
		s.setBanner("VELVET ECHO! Lush string echoes & silky sustain!")
		s.emitImpact(x, y, "VELVET ECHO!", clr, clr)
		vTop := pitchInRange(chd.Tones[2], 67, 79)
		s.queueFlourish(0, chamber.InstViolin, vTop, 84, 58, true, l8SlotViolin)
		s.queueEchoPair(chamber.InstViolin, vTop, 74, 48, true, l8SlotViolin, false)
	case l8ModKeyShift:
		s.keyShift = 5
		s.transposeQueuedNotes(5)
		clr := color.RGBA{226, 152, 186, 255}
		s.setBanner("KEY SHIFT +5! Bold modulation upward!")
		s.emitImpact(x, y, "KEY SHIFT +5!", clr, clr)
		s.queueFlourish(0, slots[l8SlotViolin].inst, pitchInRange(chd.Tones[2]+5, 67, 81), 84, 46, true, l8SlotViolin)
	case l8ModHarpRiver:
		clr := color.RGBA{112, 218, 196, 255}
		s.setBanner("PIZZICATO RUSH! Plucked string arpeggios!")
		s.emitImpact(x, y, "PIZZICATO RUSH!", clr, clr)
		s.slotPulse[l8SlotViolin] = 1.0
		s.rearrangeFromNextMeasure(false, "")
		for i := 0; i < 3; i++ {
			pc := chd.Tones[i%len(chd.Tones)]
			s.queueFlourish(i*4, slots[l8SlotPerc].inst, pitchInRange(pc, 58+int32(i*3), 78), 80, 24, false, l8SlotPerc)
		}
	case l8ModShimmer:
		clr := color.RGBA{184, 236, 248, 255}
		s.setBanner("STARLIGHT SHIMMER! Celestial octave harmonics!")
		s.emitImpact(x, y, "STARLIGHT SHIMMER!", clr, clr)
		s.queueShimmerCascade(pitchInRange(chd.Tones[2]+s.keyShift, 64, 76), 78, l8SlotViolin, false)
		if s.meteorTicks < 5*60 {
			s.meteorTicks = 5 * 60
		}
	case l8ModTremolo:
		clr := color.RGBA{204, 184, 248, 255}
		s.setBanner("SKY TREMOLO! Soaring post-rock string waves!")
		s.emitImpact(x, y, "SKY TREMOLO!", clr, clr)
		s.queueTremoloWave(pitchInRange(chd.Tones[2]+s.keyShift, 64, 76), 80, chd, s.keyShift, l8SlotViolin, false)
		if s.auroraTicks < 6*60 {
			s.auroraTicks = 6 * 60
		}
	case l8ModHorizon:
		clr := color.RGBA{244, 198, 152, 255}
		s.setBanner("HORIZON BLOOM! Vast cathedral string drone!")
		s.emitImpact(x, y, "HORIZON BLOOM!", clr, clr)
		s.queueHorizonBed(chd, s.keyShift, false)
		s.spawnSkyLanterns(5)
		s.spawnMidPlants(3)
	}
}

func (g *game) catchLantern(l *l8Lantern) {
	s := g.l8
	if s == nil || l == nil || l.caught {
		return
	}
	l.caught = true
	ly := l.y + math.Sin(l.phase)*20
	s.discord = math.Max(0, s.discord-l8GoatDiscordStep)
	if s.discord < 0.001 {
		s.discord = 0
	}
	s.goatCurse = l8CurseNone
	s.curseTicks = 0
	s.swirlyEyes = false
	s.jumpStrain = 0
	if s.celebrateTicks < 52 {
		s.celebrateTicks = 52
	}
	if g.l8Ensemble != nil {
		g.l8Ensemble.ResetAllDetune()
	}
	g.run.l8Lanterns++
	if l.spriteName != "" {
		lv := s.level
		if lv < 8 || lv > 10 {
			lv = 8
		}
		g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: l.spriteName, level: lv, fromL8: true})
	}
	g.score += 50
	warmIvory := color.RGBA{242, 224, 184, 255}
	s.emitImpact(l.x, ly, "RETUNED!", warmIvory, warmIvory)
	if s.discord > 0 {
		s.setBanner("RETUNED! Discord eased (-1 goat)!")
	} else {
		s.setBanner("RETUNED! Harmony & clear eyes restored!")
	}
	if g.sound != nil {
		g.sound.playEvents([]string{"life_appear"}, 7)
	}
	chd := s.currentChord()
	sh := s.keyShift
	s.queueFlourish(0, chamber.InstContrabass, chd.Bass+sh, 108, 76, false, l8SlotBass)
	s.queueFlourish(3, chamber.InstCello, chd.Cello+sh, 106, 76, true, l8SlotCello)
	s.queueFlourish(6, chamber.InstViola, chd.Viola+sh, 102, 74, true, l8SlotCello)
	s.queueFlourish(10, chamber.InstViolin, pitchInRange(chd.Tones[0]+sh, 69, 81), 108, 72, true, l8SlotViolin)
}

// ---------- Audio lifecycle helpers ----------

func (g *game) enterComposerLevel(lv int) {
	if lv < 8 || lv > 10 {
		lv = 8
	}
	if g.sound != nil {
		g.sound.stopMusic()
		g.sound.stopAllVO()
		g.sound.setClassicMode(false)
	}
	g.startL8Audio(l8LiveBaseGain)
	if g.l8Ensemble != nil {
		g.l8Ensemble.Prewarm(
			chamber.InstContrabass, chamber.InstCello, chamber.InstViola,
			chamber.InstViolin, chamber.InstPizzicato, chamber.InstChoir,
			chamber.InstHarp, chamber.InstPiano, chamber.InstTimpani,
			chamber.InstIslandBass, chamber.InstUkulele, chamber.InstMarimba, chamber.InstSteelPan,
			chamber.InstMoogBass, chamber.InstSpacePad, chamber.InstMoogLead, chamber.InstCosmicArp,
		)
	}
	if lv == 8 {
		g.l8Composition = chamber.Composition{Title: "Donkey Suite No. 1"}
		g.l8CompTickOffset = 0
	} else {
		g.l8CompTickOffset = g.l8Composition.TotalTicks + 60
	}
	titles := [3]string{"Level 8 · Sunlit Tropical", "Level 9 · Cosmic Moog", "Level 10 · Grand Symphony"}
	g.levelComps[lv-7] = chamber.Composition{Title: titles[lv-8]}
	g.level = lv
	g.l8 = newComposerState(lv, g.controls().isMobile())
	g.l8.preIntroTicks = 195
	g.l8.preIntroVoiced = false
	g.l8.introTicks = l8IntroDurTicks
	g.l8.introElapsed = 0
	g.l8.banner = ""
	g.l8.bannerTick = 0
	g.phase = phaseComposer
	g.exportStatus = ""
	g.exportStatusTicks = 0
	g.exportBusy = false
	g.exportPrepTicks = 0
	g.exportProgress = 0
	g.exportPhase = ""
	g.exportWorker = nil
	g.exportPausedAudio = false
	g.exportSpinnerTicks = 0
	g.exportSuccessTicks = 0
	if g.assets != nil {
		g.assets.setLevelTheme(1)
		g.assets.loadLevel8Art()
	}
}

func (g *game) enterLevel8() {
	g.enterComposerLevel(8)
}

func (g *game) finishLevel8() {
	won := g.l8 == nil || g.l8.ending != l8EndCollapse
	if g.l8 != nil {
		g.l8Composition.TotalTicks = g.l8CompTickOffset + g.l8.ticks
	}
	g.stopL8Audio()
	g.enterFinale(won)
}

func (g *game) catchEncore(e *l8EncoreActor) {
	s := g.l8
	if s == nil || e == nil || e.caught {
		return
	}
	e.caught = true
	if s.finaleTier < 3 {
		s.finaleTier++
	}
	ey := e.y
	if ey <= 0 {
		ey = e.baseY + math.Sin(e.phase)*68
	}
	s.encoreMeterVel += 3.8
	s.encoreMeterFlash = 52
	s.celebrateTicks = 78
	s.launchFireworks(3)
	if g.sound != nil {
		g.sound.playEvents([]string{"l8_fw_launch"}, 8)
	}
	g.score += 175
	s.jumpStrain = 0
	if g.sound != nil {
		g.sound.playEvents([]string{"rooster_tinkle_in", "ping_gold_0_4"}, 8)
	}
	chd := s.currentChord()
	sh := s.keyShift
	s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Tones[0]+sh, 45, 62), 112, 42, true, l8SlotCello)
	s.queueFlourish(4, chamber.InstViola, pitchInRange(chd.Tones[1]+sh, 55, 69), 110, 44, true, l8SlotCello)
	s.queueFlourish(8, chamber.InstViolin, pitchInRange(chd.Tones[2]+sh, 69, 81), 118, 56, true, l8SlotViolin)
	s.queueFlourish(12, chamber.InstPizzicato, pitchInRange(chd.Tones[0]+sh, 62, 76), 114, 28, false, l8SlotPerc)

	gold := color.RGBA{246, 222, 148, 255}
	ivory := color.RGBA{252, 244, 222, 255}
	pop := fmt.Sprintf("FINALE ROOSTER LV %d!", s.finaleTier)
	if s.finaleTier >= 3 {
		pop = "FINALE ROOSTER MAX!"
	}
	s.emitImpact(e.x, ey, pop, gold, ivory)
	s.emitSparkles(e.x, ey, 30, gold)
	s.setBanner(fmt.Sprintf("FINALE ROOSTER! Intensity Lv %d unlocked!", s.finaleTier))
}

func (g *game) updateLevel8() {
	s := g.l8
	if s == nil {
		g.enterLevel8()
		return
	}
	g.frames++
	g.syncHighScore()
	if s.bannerTick > 0 {
		s.bannerTick--
	}
	if s.hitFlashTicks > 0 {
		s.hitFlashTicks--
	}
	for i := range s.slotPulse {
		s.slotPulse[i] = math.Max(0, s.slotPulse[i]-0.04)
	}
	if s.goatBumpTicks > 0 {
		s.goatBumpTicks--
	}
	if s.celebrateTicks > 0 {
		s.celebrateTicks--
	}
	if s.goatHitFlash > 0 {
		s.goatHitFlash--
	}
	if s.chorusMagnetTicks > 0 {
		s.chorusMagnetTicks--
	}
	if s.chorusMagnetFlash > 0 {
		s.chorusMagnetFlash--
	}
	if s.queuedBannerFlash > 0 {
		s.queuedBannerFlash--
	}
	for i := range s.goats {
		if s.goats[i].recoilTicks > 0 {
			s.goats[i].recoilTicks--
		}
	}
	if g.l8Ensemble != nil {
		g.l8Ensemble.Tick()
	}

	aliveR := s.rings[:0]
	for i := range s.rings {
		r := &s.rings[i]
		r.life--
		if r.life > 0 {
			aliveR = append(aliveR, *r)
		}
	}
	s.rings = aliveR

	aliveP := s.popups[:0]
	for i := range s.popups {
		p := &s.popups[i]
		p.y += p.vy * stepSec
		p.vy *= 0.94
		p.life--
		if p.life > 0 {
			aliveP = append(aliveP, *p)
		}
	}
	s.popups = aliveP

	aliveSp := s.sparkles[:0]
	for i := range s.sparkles {
		sp := &s.sparkles[i]
		sp.x += sp.vx * stepSec
		sp.y += sp.vy * stepSec
		sp.vy += 90 * stepSec
		sp.life--
		if sp.life > 0 {
			aliveSp = append(aliveSp, *sp)
		}
	}
	s.sparkles = aliveSp
	fwBursts, spawnedMeteor := s.updateSkySpectacles()
	if fwBursts > 0 && g.sound != nil {
		g.sound.playEvents([]string{"l8_fw_burst"}, 8)
	}
	if spawnedMeteor {
		s.meteorSoundCount++
		if s.meteorSoundCount%3 == 0 {
			chd := s.currentChord()
			s.queueFlourish(0, chamber.InstHarp, pitchInRange(chd.Tones[2]+s.keyShift+12, 72, 84), 52, 34, false, l8SlotPerc)
		}
	}

	if g.handleLevel8Input() {
		return
	}

	if g.updateL8Intro(s) {
		return
	}
	if s.ending == l8EndWin {
		g.updateL8WinEnding(s)
		return
	}
	if s.ending == l8EndCollapse {
		g.updateL8CollapseEnding(s)
		return
	}
	s.ticks++
	baseSpeed := s.levelScrollSpeed()
	targetMult := 1.0
	warpSlew := 0.08
	switch s.goatCurse {
	case l8CurseDrag:
		// Heavy syrupy turntable slowdown
		targetMult = 0.42 + 0.05*math.Sin(float64(s.ticks)*0.05)
		warpSlew = 0.06
	case l8CurseShatter:
		// Elastic rubber-band Time Warp oscillating slow <-> fast
		targetMult = 0.90 + 0.54*math.Sin(float64(s.ticks)*0.075)
		if targetMult < 0.36 {
			targetMult = 0.36
		} else if targetMult > 1.48 {
			targetMult = 1.48
		}
		warpSlew = 0.14
	case l8CurseDetune:
		targetMult = 0.94
	}
	s.timeWarpMult += (targetMult - s.timeWarpMult) * warpSlew
	s.scrollVX = -baseSpeed * s.timeWarpMult
	s.scrollX -= s.scrollVX * stepSec

	if s.modTicks > 0 {
		s.modTicks--
		if s.modTicks == 0 {
			if s.keyShift != 0 {
				s.transposeQueuedNotes(-s.keyShift)
				s.keyShift = 0
			}
			wasDSPMod := s.modKind == l8ModFilterSweep || s.modKind == l8ModTapeDelay
			s.modKind = l8ModNone
			if wasDSPMod {
				s.applyLiveMix(g.l8Ensemble)
			}
		}
	}
	if s.choirSurgeTicks > 0 {
		s.choirSurgeTicks--
		if s.choirSurgeTicks == 0 {
			s.applyLiveMix(g.l8Ensemble)
		}
	}
	if s.curseTicks > 0 {
		s.curseTicks--
		if s.curseTicks == 0 {
			s.goatCurse = l8CurseNone
		}
	}

	g.updateL8Flight(s)
	donkeyScreenY, windupTicks, inFinalStretch := g.updateL8Spawners(s)
	g.updateL8Goats(s, donkeyScreenY, windupTicks, inFinalStretch)
	g.updateL8Actors(s, donkeyScreenY)
	g.updateL8BarlinesAndNotes(s)
	g.flushL8Flourish(s)
	if s.discord >= 1.0 {
		g.beginCollapseEnding()
		return
	}
	if s.hasNaturalSongEnd() && s.barsCompleted >= s.naturalEndBars {
		g.beginWinEnding(true)
		return
	}
	if s.hasMovements() && s.movement == 4 && s.movementBars >= l8FinaleBars {
		g.beginWinEnding(true)
		return
	}
	if s.ticks >= s.totalTicks {
		g.beginWinEnding(false)
		return
	}
}

func (g *game) skipL8Intro(s *level8State) {
	if g.sound != nil {
		g.sound.stopAllVO()
	}
	if g.l8Ensemble != nil {
		g.l8Ensemble.ReleaseAllSoft()
	}
	s.preIntroTicks = 0
	s.introTicks = 0
	s.donkeyY = 0
	s.donkeyVY = 0
	s.donkeyHolding = false
	s.donkeyWasHeld = false
	s.touchGuiding = false
	s.hasTouchGuideID = false
	s.touchDriftY = 0
	s.slotPulse = [l8NumSlots]float64{}
	s.applyLiveMix(g.l8Ensemble)
	switch s.level {
	case 9:
		s.setBanner("COSMIC MOOG — Analog synths & Choir chaining!")
	case 10:
		s.setBanner("GRAND SYMPHONY — Queue instruments & trigger Roosters in range!")
	default:
		s.setBanner("SUNLIT TROPICAL — Steel pan groove! Type letters for stickers!")
	}
}

func (g *game) updateL8Intro(s *level8State) bool {
	if s.preIntroTicks > 0 || s.introTicks > 0 {
		s.introElapsed++
		if s.introElapsed >= 18 && g.l8IntroSkipPressed() {
			g.skipL8Intro(s)
			return true
		}
	}
	if s.preIntroTicks > 0 {
		if !s.preIntroVoiced {
			s.preIntroVoiced = true
			g.events = append(g.events, "level_announce")
			if g.sound != nil {
				g.sound.playEvents([]string{"level_announce"}, s.level)
			}
		}
		s.donkeyY = 0
		s.donkeyVY = 0
		if s.preIntroTicks > 1 {
			s.preIntroTicks--
		} else if !g.sound.anyVOPlaying() {
			s.preIntroTicks = 0
		}
		return true
	}

	if s.introTicks > 0 {
		elapsed := l8IntroDurTicks - s.introTicks
		for _, cue := range s.introCues() {
			if cue.elapsed == elapsed {
				if g.l8Ensemble != nil {
					g.l8Ensemble.Trigger(cue.inst, cue.midi, cue.vel, cue.dur, cue.slurred)
				}
				s.slotPulse[cue.slot] = 1.0
			}
		}
		if elapsed == 356 && g.l8Ensemble != nil {
			g.l8Ensemble.ReleaseAllSoft()
		}
		switch elapsed {
		case 360, 408:
			g.events = append(g.events, "l8_beep_low")
			if g.sound != nil {
				g.sound.playEvents([]string{"l8_beep_low"}, 8)
			}
		case 456:
			g.events = append(g.events, "l8_beep_hi")
			if g.sound != nil {
				g.sound.playEvents([]string{"l8_beep_hi"}, 8)
			}
		}
		s.donkeyY = 0
		s.donkeyVY = 0
		s.introTicks--
		if s.introTicks == 0 {
			s.applyLiveMix(g.l8Ensemble)
			switch s.level {
			case 9:
				s.setBanner("COSMIC MOOG — Analog synths & Choir chaining!")
			case 10:
				s.setBanner("GRAND SYMPHONY — Queue instruments & trigger Roosters in range!")
			default:
				s.setBanner("SUNLIT TROPICAL — Steel pan groove! Type letters for stickers!")
			}
		}
		return true
	}

	return false
}

func (g *game) flushL8Flourish(s *level8State) {
	// Advance staggered musical flourish queue
	remFl := s.flourish[:0]
	for i := range s.flourish {
		fn := &s.flourish[i]
		if fn.delay <= 0 {
			if g.l8Ensemble != nil {
				g.l8Ensemble.Trigger(fn.inst, fn.midi, fn.vel, fn.durTicks, fn.slurred)
			}
			s.slotPulse[fn.slot] = math.Max(s.slotPulse[fn.slot], 0.92)
			if fn.recordInSong {
				g.recordComposerEvent(s.level, s.ticks, fn.inst, fn.midi, fn.vel, fn.durTicks, fn.slurred)
			}
		} else {
			fn.delay--
			remFl = append(remFl, *fn)
		}
	}
	s.flourish = remFl
}

func (g *game) updateL8Flight(s *level8State) {

	// Soaring Donkey flight physics (desktop) or direct 1:1 vertical touch slider (mobile).
	nearby := s.hasTargetNearby()
	if s.mobile {
		const (
			mobileHoldDriftVY = 78.0   // px/s gentle downward drift even while holding touch stationary
			mobileSteerAccel  = 2200.0 // px/s^2 smooth vertical steering acceleration (non-instant)
			mobileMaxUpVY     = -560.0 // px/s max active upward climb speed (faster than default float)
			mobileMaxDownVY   = 460.0  // px/s max active downward dive speed
			mobileDriftAccel  = 320.0  // px/s^2 gentle gravity when touch is released
			mobileDriftMaxVY  = 140.0  // px/s slow downward drift on release (~3.2s top to ground)
		)
		if s.touchGuiding {
			if !s.donkeyWasHeld {
				// Fresh touch resets accumulated drift and tracks straight to finger.
				s.touchDriftY = 0
				s.touchLastY = s.touchTargetY
			} else {
				dy := s.touchTargetY - s.touchLastY
				s.touchLastY = s.touchTargetY
				if dy < -2.0 {
					// Deliberate upward readjustment cancels drift so boosting up stays crisp near top edge.
					s.touchDriftY += dy * 1.8
					if s.touchDriftY < 0 {
						s.touchDriftY = 0
					}
				} else {
					if dy > 2.0 {
						// Downward drag sheds stale drift instead of overshooting below finger.
						s.touchDriftY = math.Max(0, s.touchDriftY-dy*0.6)
					}
					if s.donkeyY <= s.touchTargetY+s.touchDriftY+36 {
						s.touchDriftY += mobileHoldDriftVY * stepSec
					}
				}
			}
			maxDrift := -s.touchTargetY
			if maxDrift < 0 {
				maxDrift = 0
			}
			if s.touchDriftY > maxDrift {
				s.touchDriftY = maxDrift
			}
			effTarget := s.touchTargetY + s.touchDriftY
			if effTarget > 0 {
				effTarget = 0
			} else if effTarget < l8DonkeyMinY {
				effTarget = l8DonkeyMinY
			}
			err := effTarget - s.donkeyY
			desVY := err * 5.2
			if desVY < mobileMaxUpVY {
				desVY = mobileMaxUpVY
			} else if desVY > mobileMaxDownVY {
				desVY = mobileMaxDownVY
			}
			maxDv := mobileSteerAccel * stepSec
			dv := desVY - s.donkeyVY
			if dv > maxDv {
				dv = maxDv
			} else if dv < -maxDv {
				dv = -maxDv
			}
			s.donkeyVY += dv
			s.donkeyY += s.donkeyVY * stepSec
		} else {
			s.touchDriftY = 0
			if s.donkeyVY < mobileDriftMaxVY {
				s.donkeyVY += mobileDriftAccel * stepSec
				if s.donkeyVY > mobileDriftMaxVY {
					s.donkeyVY = mobileDriftMaxVY
				}
			} else {
				s.donkeyVY *= 0.88
				if s.donkeyVY < mobileDriftMaxVY {
					s.donkeyVY = mobileDriftMaxVY
				}
			}
			s.donkeyY += s.donkeyVY * stepSec
		}
		if s.donkeyY > 0 {
			s.donkeyY = 0
			s.donkeyVY = 0
		}
		if s.donkeyY < l8DonkeyMinY {
			s.donkeyY = l8DonkeyMinY
			if s.donkeyVY < 0 {
				s.donkeyVY = 0
			}
		}
		s.jumpStrain = 0
		s.donkeyWasHeld = s.touchGuiding
	} else {
		if s.donkeyHolding {
			if !s.donkeyWasHeld && s.donkeyY >= -2 {
				s.donkeyVY = -560
				if nearby && s.jumpStrain < 0.30 {
					chd := s.currentChord()
					h := pitchInRange(chd.Tones[2]+s.keyShift, 62, 76)
					s.queueFlourish(0, chamber.InstPizzicato, h, 88, 24, false, l8SlotViolin)
				} else if !nearby {
					s.jumpStrain = math.Min(1.0, s.jumpStrain+0.24)
				}
			} else {
				s.donkeyVY -= 1580 * stepSec
				if s.donkeyVY < -460 {
					s.donkeyVY = -460
				}
			}
		} else {
			s.donkeyVY += 920 * stepSec
			if s.donkeyVY > 420 {
				s.donkeyVY = 420
			}
		}
		s.donkeyWasHeld = s.donkeyHolding
		s.donkeyY += s.donkeyVY * stepSec
		if s.donkeyY > 0 {
			s.donkeyY = 0
			s.donkeyVY = 0
		}
		if s.donkeyY < l8DonkeyMinY {
			s.donkeyY = l8DonkeyMinY
			if s.donkeyVY < 0 {
				s.donkeyVY = 0
			}
		}
		if s.donkeyY < -8 && !nearby {
			s.jumpStrain = math.Min(1.0, s.jumpStrain+0.008)
		} else if s.donkeyY >= -2 {
			s.jumpStrain = math.Max(0, s.jumpStrain-0.022)
		}
	}

	// Persistent asymmetric per-instrument detune (survives Trigger!) + Time Drag / Time Warp pitch sag.
	if g.l8Ensemble != nil {
		tf := float64(s.ticks) * stepSec
		var strainWob float64
		if s.jumpStrain > 0.35 {
			strainWob = math.Sin(tf*20.0) * 520.0 * (s.jumpStrain - 0.35)
		}
		slots := s.levelSlots()
		switch s.goatCurse {
		case l8CurseDetune:
			g.l8Ensemble.SetDetune(slots[l8SlotBass].inst, -1950+280*math.Sin(tf*1.4))
			g.l8Ensemble.SetDetune(slots[l8SlotCello].inst, 1750+480*math.Sin(tf*1.8)+strainWob*0.7)
			g.l8Ensemble.SetDetune(slots[l8SlotViolin].inst, 2150*math.Sin(tf*2.1)+1150+strainWob)
			g.l8Ensemble.SetDetune(slots[l8SlotPerc].inst, -2100)
			if s.level == 10 {
				g.l8Ensemble.SetDetune(chamber.InstViola, -2450+360*math.Cos(tf*1.2))
			}
			g.l8Ensemble.SetDetune(chamber.InstPiano, -1650)
			g.l8Ensemble.SetDetune(chamber.InstTimpani, -1450)
			g.l8Ensemble.SetDetune(chamber.InstChoir, -850+420*math.Sin(tf*2.4))
		case l8CurseDrag:
			sag := -2650.0 * (1.0 - s.timeWarpMult) / 0.58
			if sag < -3200 {
				sag = -3200
			} else if sag > 0 {
				sag = 0
			}
			g.l8Ensemble.SetDetune(slots[l8SlotBass].inst, sag*0.94)
			g.l8Ensemble.SetDetune(slots[l8SlotCello].inst, sag*1.04)
			g.l8Ensemble.SetDetune(slots[l8SlotViolin].inst, sag*1.08+strainWob)
			g.l8Ensemble.SetDetune(slots[l8SlotPerc].inst, sag)
			if s.level == 10 {
				g.l8Ensemble.SetDetune(chamber.InstViola, sag*0.98)
			}
			g.l8Ensemble.SetDetune(chamber.InstPiano, sag)
			g.l8Ensemble.SetDetune(chamber.InstTimpani, sag)
			g.l8Ensemble.SetDetune(chamber.InstChoir, sag*0.65)
		case l8CurseShatter:
			warpBend := (s.timeWarpMult - 1.0) * 3800.0
			g.l8Ensemble.SetDetune(slots[l8SlotBass].inst, warpBend*0.88)
			g.l8Ensemble.SetDetune(slots[l8SlotCello].inst, warpBend*1.05)
			g.l8Ensemble.SetDetune(slots[l8SlotViolin].inst, warpBend*1.15+strainWob)
			g.l8Ensemble.SetDetune(slots[l8SlotPerc].inst, warpBend)
			if s.level == 10 {
				g.l8Ensemble.SetDetune(chamber.InstViola, warpBend*0.95)
			}
			g.l8Ensemble.SetDetune(chamber.InstPiano, warpBend)
			g.l8Ensemble.SetDetune(chamber.InstTimpani, warpBend)
			g.l8Ensemble.SetDetune(chamber.InstChoir, warpBend*0.6)
		default:
			if s.discord > 0.04 || s.jumpStrain > 0.35 {
				g.l8Ensemble.SetDetune(slots[l8SlotBass].inst, -900*s.discord)
				g.l8Ensemble.SetDetune(slots[l8SlotCello].inst, 780*s.discord+strainWob*0.7)
				g.l8Ensemble.SetDetune(slots[l8SlotViolin].inst, 1100*s.discord*math.Sin(tf*1.7)+strainWob)
				g.l8Ensemble.SetDetune(slots[l8SlotPerc].inst, -850*s.discord)
				if s.level == 10 {
					g.l8Ensemble.SetDetune(chamber.InstViola, -1050*s.discord)
				}
				g.l8Ensemble.SetDetune(chamber.InstPiano, 0)
				g.l8Ensemble.SetDetune(chamber.InstChoir, 0)
			} else {
				g.l8Ensemble.ResetAllDetune()
			}
		}
	}

	// Dust trail behind soaring Donkey
	for i := range s.donkeyTrail {
		s.donkeyTrail[i].x += s.scrollVX * 0.45 * stepSec
		s.donkeyTrail[i].alpha = math.Max(0, s.donkeyTrail[i].alpha-0.045)
	}
	if s.donkeyY < -8 && s.ticks%2 == 0 {
		tc := color.RGBA{238, 224, 192, 255}
		if s.modKind == l8ModEcho {
			tc = color.RGBA{164, 194, 242, 255}
		} else if s.modKind == l8ModKeyShift {
			tc = color.RGBA{226, 152, 186, 255}
		} else if s.modKind == l8ModHarpRiver {
			tc = color.RGBA{112, 218, 196, 255}
		} else if s.modKind == l8ModShimmer {
			tc = color.RGBA{184, 236, 248, 255}
		} else if s.modKind == l8ModTremolo {
			tc = color.RGBA{204, 184, 248, 255}
		} else if s.modKind == l8ModHorizon {
			tc = color.RGBA{244, 198, 152, 255}
		}
		if s.jumpStrain > 0.35 {
			tc = color.RGBA{168, 128, 255, 255}
			if (s.ticks/2)%2 == 0 {
				tc = color.RGBA{104, 236, 232, 255}
			}
		}
		s.donkeyTrail[s.donkeyTrailI] = l8TrailDot{
			x: s.donkeyX() - 18, y: l8DonkeyBaseY + s.donkeyY + 12, alpha: 0.9, clr: tc,
		}
		s.donkeyTrailI = (s.donkeyTrailI + 1) % len(s.donkeyTrail)
	}

}

func (g *game) updateL8Spawners(s *level8State) (donkeyScreenY float64, windupTicks int, inFinalStretch bool) {
	// Scroll & spawn upcoming bars (live mix switches on barline crossing)
	s.nextBarX += s.scrollVX * stepSec
	if s.nextBarX < worldW+l8BarPx {
		s.spawnMovementBar()
	}

	donkeyScreenY = l8DonkeyBaseY + s.donkeyY

	// Three-third pacing arc: calm first 33%, growing middle 33%, full pace final 33% + final-25% Goat surge.
	third := 0
	if s.ticks >= (s.totalTicks*2)/3 || s.movement >= 4 {
		third = 2
	} else if s.ticks >= s.totalTicks/3 {
		third = 1
	}
	var maxGroups, minGap, relicCD, signCD, orbCD, goatCD int
	var maxGoats int
	var minGoatGapPx, chargeVX float64
	switch third {
	case 0:
		maxGroups, minGap = 1, 340
		relicCD, signCD, orbCD = 1320, 1200, 960
		maxGoats, goatCD, minGoatGapPx, windupTicks, chargeVX = 1, 390, 330, 34, -550
	case 1:
		maxGroups, minGap = 1, 240
		relicCD, signCD, orbCD = 1080, 960, 780
		maxGoats, goatCD, minGoatGapPx, windupTicks, chargeVX = 2, 225, 275, 27, -645
	default:
		maxGroups, minGap = 2, 165
		relicCD, signCD, orbCD = 900, 840, 660
		maxGoats, goatCD, minGoatGapPx, windupTicks, chargeVX = 3, 135, 225, 22, -740
	}
	inFinalStretch = s.ticks >= (s.totalTicks*3)/4 || (s.hasMovements() && s.movement == 4 && s.movementBars >= l8FinaleBars/2)
	if s.hasNaturalSongEnd() && s.ticks >= s.totalTicks-18*60 {
		inFinalStretch = true
	}
	if inFinalStretch {
		if !s.finalStretchAnnounced {
			s.finalStretchAnnounced = true
			if s.hasNaturalSongEnd() {
				s.setBanner("FINAL STRETCH! Hold the tempo to reach FINE!")
			} else {
				s.setBanner("FINAL STRETCH! Hold the line for the Grand Cadence!")
			}
		}
		if maxGoats < 4 {
			maxGoats = 4
		}
		if goatCD > 72 {
			goatCD = 72
		}
		if minGoatGapPx > 195 {
			minGoatGapPx = 195
		}
		if windupTicks > 20 {
			windupTicks = 20
		}
		if chargeVX > -785 {
			chargeVX = -785
		}
	}
	canSpawn := func() bool {
		return s.activeNonBirdGroups() < maxGroups && s.ticks-s.lastSpawnTick >= minGap
	}

	// 1. Healing Lantern (always allowed when cursed/discordant; 14s cooldown prevents starving Signs/Relics)
	if (s.discord > 0.01 || s.goatCurse != l8CurseNone || s.swirlyEyes || (s.hasMovements() && s.movement >= 4)) && s.ticks >= s.nextLanternTick && len(s.lanterns) == 0 {
		s.nextLanternTick = s.ticks + 14*60
		s.lastSpawnTick = s.ticks
		pool := l8LanternPool
		if s.level == 9 {
			pool = l9LanternPool
		} else if s.level == 10 {
			pool = l10LanternPool
		}
		sp := pool[s.lanternCycle%len(pool)]
		s.lanternCycle++
		s.lanterns = append(s.lanterns, l8Lantern{
			x: worldW + 60, y: 205 + rand.Float64()*195, vx: -148, spriteName: sp,
		})
	}
	// 1b. Hard-to-collect Encore Crests (independent of canSpawn; unlock Finale Intensity Lv 1..3)
	if s.finaleTier < 3 && s.encoreSpawned < 4 && len(s.encores) == 0 && s.ticks >= s.nextEncoreTick {
		s.encoreSpawned++
		if s.hasNaturalSongEnd() {
			switch s.encoreSpawned {
			case 1:
				s.nextEncoreTick = s.ticks + 15*60
			case 2:
				s.nextEncoreTick = s.ticks + 14*60
			default:
				s.nextEncoreTick = s.ticks + 12*60
			}
		} else {
			switch s.encoreSpawned {
			case 1:
				s.nextEncoreTick = s.ticks + 32*60
			case 2:
				s.nextEncoreTick = s.ticks + 28*60
			default:
				s.nextEncoreTick = s.ticks + 22*60
			}
		}
		s.encores = append(s.encores, s.spawnEncoreCrest(s.finaleTier+1))
		if !s.walkEncoreShown {
			s.walkEncoreShown = true
			s.setBanner("FINALE ROOSTER! Catch it to power up the Finale (Lv 1-3)")
		} else {
			s.setBanner("FINALE ROOSTER! Soar high to power up the Finale!")
		}
	}
	// 2. Movement Rooster (Level 10 only: 4 normal + up to 2 faster catch-up chances after 2/3 if behind)
	if s.hasMovements() && s.movement < 4 && len(s.roosters) == 0 {
		if third == 2 && s.roostersSpawned < 4 && s.movement < 3 && s.nextRoostTick > s.ticks+6*60 {
			s.nextRoostTick = s.ticks + 6*60
		}
		if s.roostersSpawned < 4 {
			if s.ticks >= s.nextRoostTick && canSpawn() {
				s.roostersSpawned++
				if third == 2 && s.roostersSpawned >= 4 {
					s.nextRoostTick = s.ticks + 10*60
				} else {
					s.nextRoostTick = s.ticks + 26*60
				}
				s.lastSpawnTick = s.ticks
				combo := l10RoosterCombos[s.roosterComboCycle%len(l10RoosterCombos)]
				s.roosterComboCycle++
				s.roosters = append(s.roosters, l8Rooster{
					x: worldW + 60, y: 195 + rand.Float64()*210, vx: -158, combo: combo,
				})
			}
		} else if third == 2 && s.bonusRoostersSpawned < 2 && s.ticks >= s.nextRoostTick {
			s.bonusRoostersSpawned++
			s.nextRoostTick = s.ticks + 10*60
			s.lastSpawnTick = s.ticks
			combo := l10RoosterCombos[s.roosterComboCycle%len(l10RoosterCombos)]
			s.roosterComboCycle++
			s.roosters = append(s.roosters, l8Rooster{
				x: worldW + 60, y: 195 + rand.Float64()*210, vx: -225, combo: combo,
			})
			s.setBanner("BONUS ROOSTER! Trigger in range for Movement V bonus!")
		}
	}
	// 4. Solo Relic / L10 Instrument-Join Wall & Expanding Measure Cadence
	if s.usesQueuedInstrumentation() {
		if s.activeVoiceCount() == 0 && len(s.relics) == 0 {
			s.spawnL10OpeningWall()
		} else if s.activeVoiceCount() > 0 && len(s.relics) == 0 && s.barsCompleted >= s.l10NextJoinBar {
			var missing []l8VoiceSlot
			for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
				if !s.playingVoices[i] && !(s.hasQueuedRoster && s.queuedVoices[i]) {
					missing = append(missing, i)
				}
			}
			s.l10JoinOffers++
			var gap int
			switch {
			case s.l10JoinOffers <= 2:
				gap = 2
			case s.l10JoinOffers == 3:
				gap = 2 + rand.Intn(2)
			case s.l10JoinOffers == 4:
				gap = 3 + rand.Intn(3)
			default:
				gap = 4 + rand.Intn(5)
			}
			s.l10NextJoinBar = s.barsCompleted + gap
			s.lastSpawnTick = s.ticks
			if len(missing) > 0 {
				if len(missing) >= 2 && s.l10JoinOffers%2 == 0 {
					s.nextChoiceID++
					cid := s.nextChoiceID
					s.relics = append(s.relics,
						s.makeChoiceRelic(missing[0], worldW+60, 168, -146, cid),
						s.makeChoiceRelic(missing[1], worldW+60, 446, -146, cid),
					)
				} else {
					pick := missing[rand.Intn(len(missing))]
					s.relics = append(s.relics, s.makeChoiceRelic(pick, worldW+60, 185+rand.Float64()*245, -146, 0))
				}
			} else {
				s.l10NextJoinBar = s.barsCompleted + 5 + rand.Intn(4)
				if s.relicCycle%2 == 1 {
					s.relicCycle++
					s.spawnHighLowChoice()
				} else {
					slot := l8VoiceSlot(s.relicCycle % int(l8NumSlots))
					s.relicCycle++
					s.relics = append(s.relics, s.makeChoiceRelic(slot, worldW+60, 190+rand.Float64()*240, -152, 0))
				}
			}
		}
	} else if s.ticks >= s.nextRelicTick && len(s.relics) == 0 && canSpawn() {
		s.nextRelicTick = s.ticks + relicCD
		s.lastSpawnTick = s.ticks
		if s.relicCycle%2 == 1 {
			s.relicCycle++
			s.spawnHighLowChoice()
		} else {
			slot := l8VoiceSlot(s.relicCycle % int(l8NumSlots))
			s.relicCycle++
			s.relics = append(s.relics, s.makeChoiceRelic(slot, worldW+60, 190+rand.Float64()*240, -152, 0))
		}
	}
	// 5. Musical Expression Sign (calmer: at most 1 wooden Sign active at a time)
	signReady := canSpawn() || (third >= 1 && len(s.signs) == 0 && s.ticks-s.lastSpawnTick >= minGap)
	if s.ticks >= s.nextSignTick && len(s.signs) == 0 && signReady {
		s.nextSignTick = s.ticks + signCD
		s.lastSpawnTick = s.ticks
		idx := s.signCycle % 4
		s.signCycle++
		var sg l8SignActor
		sy := 175 + rand.Float64()*255
		switch idx {
		case 0:
			sg = s.makeMeasureStyleSign(l8StyleRising, worldW+80, sy, -144, 0)
		case 1:
			sg = s.makeMeasureStyleSign(l8StyleWaltz, worldW+80, sy, -144, 0)
		case 2:
			sg = s.makeMeasureStyleSign(l8StyleSpiccato, worldW+80, sy, -144, 0)
		default:
			sg = s.makeMeasureStyleSign(l8StyleDark, worldW+80, sy, -144, 0)
		}
		s.signs = append(s.signs, sg)
		if !s.walkSignShown {
			s.walkSignShown = true
			s.setBanner("MUSICAL SIGN! Shape the next bar's groove & feel")
		}
	}
	// 6. Level-Specific Modifier Orb (L8 Tropical, L9 Cosmic Moog, L10 Grand Symphony)
	orbUnlocked := s.movement >= 1
	if s.hasNaturalSongEnd() {
		orbUnlocked = third >= 1
	}
	if orbUnlocked && s.ticks >= s.nextOrbTick && len(s.orbs) == 0 && canSpawn() {
		s.nextOrbTick = s.ticks + orbCD + rand.Intn(3*60)
		s.lastSpawnTick = s.ticks
		pool := [3]l8ModKind{l8ModEcho, l8ModHorizon, l8ModKeyShift}
		switch s.level {
		case 8:
			pool = [3]l8ModKind{l8ModTradeWind, l8ModLagoonDrift, l8ModCalypsoLift}
		case 9:
			pool = [3]l8ModKind{l8ModTapeDelay, l8ModFilterSweep, l8ModWarpOctave}
		}
		kind := pool[s.orbCycle%len(pool)]
		s.orbCycle++
		s.orbs = append(s.orbs, l8Orb{
			x: worldW + 60, y: 185 + rand.Float64()*240, vx: -140, kind: kind,
		})
	}
	// 6b. Level-Specific Visual Sky Spectacles (subdued audio, zero disruption!)
	if s.ticks >= s.nextSkyTick && len(s.skyTriggers) == 0 {
		s.nextSkyTick = s.ticks + 13*60 + rand.Intn(4*60)
		pool := [3]l8SkyTriggerKind{l8SkyFirework, l8SkyLanterns, l8SkyBloom}
		switch s.level {
		case 8:
			pool = [3]l8SkyTriggerKind{l8SkySunbeams, l8SkyPetals, l8SkyLagoon}
		case 9:
			pool = [3]l8SkyTriggerKind{l8SkyAurora, l8SkyMeteor, l8SkyPulsar}
		}
		kind := pool[s.skyCycle%len(pool)]
		s.skyCycle++
		s.skyTriggers = append(s.skyTriggers, l8SkyTrigger{
			x: worldW + 60, y: 165 + rand.Float64()*275, vx: -158, kind: kind,
		})
	}
	// 6c. Subdued Collectible Letter Stickers (higher density on Level 8, disjoint from active L10 Rooster combos)
	maxActiveStickers := 4
	minStickerGap := 180.0
	if s.level == 8 {
		maxActiveStickers = 5
		minStickerGap = 145.0
	}
	activeStickers := 0
	rightmostStX := -9999.0
	for i := range s.letterStickers {
		if !s.letterStickers[i].collected {
			activeStickers++
			if s.letterStickers[i].x > rightmostStX {
				rightmostStX = s.letterStickers[i].x
			}
		}
	}
	if s.ticks >= s.nextStickerTick && activeStickers < maxActiveStickers && (worldW+60)-rightmostStX >= minStickerGap {
		if s.level == 8 {
			s.nextStickerTick = s.ticks + 90 + rand.Intn(48)
		} else {
			s.nextStickerTick = s.ticks + 156 + rand.Intn(54)
		}
		used := [26]bool{}
		for i := range s.letterStickers {
			st := &s.letterStickers[i]
			if !st.collected && st.letter >= 'A' && st.letter <= 'Z' {
				used[st.letter-'A'] = true
			}
		}
		if s.hasMovements() {
			for i := range s.roosters {
				r := &s.roosters[i]
				if !r.caught {
					for _, c := range r.combo {
						if c >= 'A' && c <= 'Z' {
							used[c-'A'] = true
						}
					}
				}
			}
		}
		var avail []byte
		for c := byte('A'); c <= 'Z'; c++ {
			if !used[c-'A'] {
				avail = append(avail, c)
			}
		}
		letter := byte('A')
		if len(avail) > 0 {
			letter = avail[rand.Intn(len(avail))]
		}
		pool := l8StickerPool
		if s.level == 9 {
			pool = l9StickerPool
		} else if s.level == 10 {
			pool = l10StickerPool
		}
		def := pool[s.stickerCycle%len(pool)]
		s.stickerCycle++
		s.letterStickers = append(s.letterStickers, l8LetterSticker{
			x: worldW + 58, y: 185 + rand.Float64()*275, vx: -138,
			phase: rand.Float64() * math.Pi * 2, letter: letter,
			spriteName: def.spriteName, isObject: def.isObject, exitAlpha: 1.0,
		})
	}

	// Escalating Multi-Goat Spawner: alternates aiming at Donkey vs. oncoming Chorus lanes with fair Y stagger.
	activeThreat := 0
	for i := range s.goats {
		if s.goats[i].active && !s.goats[i].vaulted && !s.goats[i].triggered {
			activeThreat++
		}
	}
	spawnX := worldW + 60.0
	if s.ticks >= s.nextGoatTick && activeThreat < maxGoats && spawnX-s.rightmostGoatX() >= minGoatGapPx {
		s.nextGoatTick = s.ticks + goatCD + rand.Intn(45)
		aimY := 0.0
		initY := math.Max(145, math.Min(530, donkeyScreenY))
		if s.goatSpawnCycle%2 == 1 {
			for i := range s.birds {
				b := &s.birds[i]
				if !b.caught && b.x >= s.donkeyX()+120 && b.x <= worldW+120 {
					aimY = math.Max(145, math.Min(530, b.y))
					initY = aimY
					break
				}
			}
		}
		s.goatSpawnCycle++
		tooClose := false
		for i := range s.goats {
			gt := &s.goats[i]
			if gt.active && !gt.vaulted && spawnX-gt.x < 400 && math.Abs(gt.y-initY) < 110 {
				tooClose = true
				break
			}
		}
		if tooClose {
			lanes := [4]float64{165.0, 290.0, 415.0, 515.0}
			bestLane := lanes[0]
			bestMinDist := -1.0
			for _, ln := range lanes {
				minDist := 9999.0
				for i := range s.goats {
					gt := &s.goats[i]
					if gt.active && !gt.vaulted && spawnX-gt.x < 400 {
						d := math.Abs(gt.y - ln)
						if d < minDist {
							minDist = d
						}
					}
				}
				if minDist > bestMinDist {
					bestMinDist = minDist
					bestLane = ln
				}
			}
			initY = bestLane
			if aimY > 0 {
				aimY = initY
			}
		}
		strat := l8GoatStratClassic
		spawnPair := false
		switch s.level {
		case 9:
			if s.goatSpawnCycle%2 == 1 {
				strat = l8GoatStratSwoop
				initY = 148.0 + rand.Float64()*48.0
			} else {
				strat = l8GoatStratWeave
				initY = 230.0 + rand.Float64()*210.0
			}
		case 10:
			switch s.goatSpawnCycle % 3 {
			case 1:
				strat = l8GoatStratFeint
			case 2:
				strat = l8GoatStratPincer
				spawnPair = activeThreat+2 <= maxGoats
			default:
				strat = l8GoatStratClassic
			}
		}
		if strat == l8GoatStratPincer && spawnPair {
			s.goats = append(s.goats, l8GoatActor{
				x: spawnX, y: 175.0, vx: -225, active: true, scale: 1.24,
				phase: l8GoatApproach, targetY: 175.0, chargeVX: chargeVX * 0.94, aimY: 175.0,
				strategy: l8GoatStratPincer,
			})
			s.goats = append(s.goats, l8GoatActor{
				x: spawnX, y: 495.0, vx: -225, active: true, scale: 1.24,
				phase: l8GoatApproach, targetY: 495.0, chargeVX: chargeVX * 0.94, aimY: 495.0,
				strategy: l8GoatStratPincer,
			})
			if !s.walkGoatShown {
				s.walkGoatShown = true
				s.setBanner("PINCER GOATS! Thread the middle corridor!")
			} else {
				s.setBanner("PINCER WAVE! Stay centered between the horns!")
			}
		} else {
			gt := l8GoatActor{
				x: spawnX, y: initY, vx: -235, active: true, scale: 1.32,
				phase: l8GoatApproach, targetY: initY, chargeVX: chargeVX, aimY: aimY,
				strategy: strat, waveBaseY: initY, wavePhase: rand.Float64() * math.Pi * 2,
			}
			if strat == l8GoatStratSwoop {
				gt.diveVY = 165
				if donkeyScreenY < 260 {
					gt.diveVY = 115
				}
			}
			s.goats = append(s.goats, gt)
			if !s.walkGoatShown {
				s.walkGoatShown = true
				s.setBanner("FIRST GOAT! Watch its lock-on line & dodge (-100 if hit)")
			} else if strat == l8GoatStratSwoop {
				s.setBanner("SWOOP GOAT! Diagonal dive incoming!")
			} else if strat == l8GoatStratWeave {
				s.setBanner("WEAVE GOAT! Oscillating across Chorus lanes!")
			} else if strat == l8GoatStratFeint {
				s.setBanner("FEINT GOAT! Expect a late altitude snap!")
			} else if activeThreat >= 1 {
				s.setBanner("MULTI-GOAT WAVE! Hold your nerve!")
			} else {
				s.setBanner("GOAT INCOMING! Watch its altitude!")
			}
		}
	}

	return donkeyScreenY, windupTicks, inFinalStretch
}

func (g *game) updateL8Goats(s *level8State, donkeyScreenY float64, windupTicks int, inFinalStretch bool) {
	dx := s.donkeyX()
	windupX := math.Max(880.0, dx+440.0)
	// Aggressive 3-stage full-Y charging Multi-Goat AI
	aliveG := s.goats[:0]
	for i := range s.goats {
		gt := &s.goats[i]
		if !gt.active {
			continue
		}
		chg := gt.chargeVX
		if chg == 0 {
			chg = -580
		}
		trackY := donkeyScreenY
		if gt.aimY > 0 {
			trackY = gt.aimY
		}
		if !gt.vaulted && !gt.triggered {
			switch gt.phase {
			case l8GoatApproach:
				switch gt.strategy {
				case l8GoatStratWeave:
					gt.vx = -225
					gt.wavePhase += 0.085
					gt.y = math.Max(140, math.Min(534, gt.waveBaseY+math.Sin(gt.wavePhase)*112))
				case l8GoatStratSwoop:
					gt.vx = -240
					gt.y = math.Max(140, math.Min(534, gt.y+(168-gt.y)*0.08))
				case l8GoatStratPincer:
					gt.vx = -225
					gt.y += (gt.targetY - gt.y) * 0.14
				default:
					gt.vx = -235
					gt.y += (trackY - gt.y) * 0.06
					gt.y = math.Max(140, math.Min(534, gt.y))
				}
				if gt.x <= windupX {
					gt.phase = l8GoatWindup
					gt.phaseTimer = windupTicks
					if gt.strategy == l8GoatStratPincer {
						// Keep paired pincer lanes fixed so middle corridor stays clear.
					} else if gt.strategy == l8GoatStratSwoop {
						gt.targetY = math.Max(160, math.Min(520, donkeyScreenY))
						gt.diveVY = math.Max(-280, math.Min(280, (gt.targetY-gt.y)*1.25))
					} else if gt.strategy == l8GoatStratFeint {
						gt.targetY = gt.y
						gt.feintDone = false
						if donkeyScreenY < 330 {
							gt.feintTargetY = math.Min(515, gt.y+150)
						} else {
							gt.feintTargetY = math.Max(155, gt.y-150)
						}
					} else {
						gt.targetY = gt.y
					}
					if !inFinalStretch && g.sound != nil {
						g.sound.playEvents([]string{"l8_goat_whoosh_soft"}, 7)
					}
				}
			case l8GoatWindup:
				gt.vx = -25
				gt.phaseTimer--
				switch gt.strategy {
				case l8GoatStratPincer:
					// Locked lanes stay parallel.
				case l8GoatStratSwoop:
					gt.targetY = math.Max(160, math.Min(520, donkeyScreenY))
					gt.diveVY = math.Max(-280, math.Min(280, (gt.targetY-gt.y)*1.25))
				case l8GoatStratFeint:
					if !gt.feintDone && gt.phaseTimer <= windupTicks/2 {
						gt.feintDone = true
						gt.y = math.Max(140, math.Min(534, gt.feintTargetY))
						gt.targetY = gt.y
						if g.sound != nil {
							g.sound.playEvents([]string{"l8_goat_whoosh_soft"}, 7)
						}
					} else if gt.feintDone {
						gt.y += (gt.feintTargetY - gt.y) * 0.25
						gt.targetY = gt.y
					}
				case l8GoatStratWeave:
					gt.wavePhase += 0.11
					gt.y = math.Max(140, math.Min(534, gt.waveBaseY+math.Sin(gt.wavePhase)*112))
					gt.targetY = gt.y
				default:
					gt.y += (trackY - gt.y) * 0.14
					gt.y = math.Max(140, math.Min(534, gt.y))
					gt.targetY = gt.y
				}
				if gt.phaseTimer <= 0 {
					gt.phase = l8GoatCharge
					if gt.strategy != l8GoatStratSwoop {
						gt.y = gt.targetY
					}
					gt.vx = chg
					if g.sound != nil {
						ev := "l8_goat_whoosh"
						if inFinalStretch {
							ev = "l8_goat_whoosh_soft"
						}
						g.sound.playEvents([]string{ev}, 7)
					}
				}
			case l8GoatCharge:
				gt.vx = chg
				switch gt.strategy {
				case l8GoatStratSwoop:
					gt.y = math.Max(140, math.Min(534, gt.y+gt.diveVY*stepSec))
				case l8GoatStratWeave:
					gt.wavePhase += 0.095
					gt.y = math.Max(140, math.Min(534, gt.waveBaseY+math.Sin(gt.wavePhase)*98))
				}
			}
		}
		gt.x += gt.vx * stepSec
		if gt.vaulted {
			gt.rot -= 0.22
			gt.y -= 1.8
		}
		// 2D full-sky hit check (-100 score penalty, crimson top-right counter, never a trophy!)
		if !gt.triggered && math.Abs(gt.x-dx) < 58 && math.Abs(gt.y-donkeyScreenY) < 62 {
			gt.triggered = true
			gt.recoilTicks = 18
			s.goatBumpTicks = 28
			s.goatHitFlash = 36
			g.run.l8GoatHits++
			g.score -= 100
			if g.score < 0 {
				g.score = 0
			}
			g.shakeTicks = 16
			if donkeyScreenY <= gt.y {
				s.donkeyVY = -340
			} else {
				s.donkeyVY = 280
			}
			s.discord = math.Min(1.0, s.discord+l8GoatDiscordStep)
			// Cycle through 3 unmistakable Goat curses
			s.curseCycle = (s.curseCycle % 3) + 1
			s.goatCurse = l8GoatCurse(s.curseCycle)
			s.curseTicks = 8 * 60
			s.swirlyEyes = true
			if s.nextLanternTick < 90000 && s.nextLanternTick > s.ticks+6*60 {
				s.nextLanternTick = s.ticks + 6*60
			}
			curseLabel := "OUT OF TUNE!"
			switch s.goatCurse {
			case l8CurseDrag:
				curseLabel = "TIME DRAG!"
			case l8CurseShatter:
				curseLabel = "TIME WARP!"
			}
			crimson := color.RGBA{222, 62, 68, 255}
			s.emitImpact(dx, gt.y, curseLabel+" -100", crimson, crimson)
			s.setBanner(curseLabel + " -100! Catch a Lantern to heal!")
			if g.sound != nil {
				ev := "l8_goat_graze"
				if inFinalStretch {
					ev = "l8_goat_graze_soft"
				}
				g.sound.playEvents([]string{ev}, 7)
			}
			// Subtle dissonant Piano graze + muted Timpani thump strictly on Goat collisions!
			gv := int32(82)
			if inFinalStretch {
				gv = 66
			}
			s.queueFlourish(0, chamber.InstPiano, 61, gv, 32, false, l8SlotPerc)
			s.queueFlourish(0, chamber.InstPiano, 66, gv-2, 32, false, l8SlotPerc)
			s.queueFlourish(0, chamber.InstPiano, 67, gv-2, 32, false, l8SlotPerc)
			s.queueFlourish(0, chamber.InstTimpani, 38, gv+2, 36, false, l8SlotPerc)
			s.queueFlourish(5, chamber.InstPiano, 73, gv-6, 24, false, l8SlotPerc)
			s.queueFlourish(8, chamber.InstTimpani, 44, gv-2, 30, false, l8SlotPerc)
			if g.l8Ensemble != nil {
				g.l8Ensemble.Trigger(chamber.InstCello, 44, gv-4, 44, false)
				g.l8Ensemble.Trigger(chamber.InstViolin, 65, gv-6, 40, false)
			}
			if s.goatCurse == l8CurseShatter {
				s.addSongNoteEx(l8SlotViolin, chamber.InstPizzicato, l8PlayheadX+190, 67, 28, 102, true, false, true)
				s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, l8PlayheadX+330, 61, 28, 100, true, false, true)
			}
		} else if !gt.triggered && !gt.vaulted && gt.x < dx-48 {
			gt.triggered = true
			gt.vaulted = true
			gt.vx = -340
			s.jumpStrain = 0
			g.run.l8LeapedGoats++
			g.run.goats++
			g.run.beatenGoats = append(g.run.beatenGoats, powerL8Dodge)
			g.score += 50
			if g.sound != nil {
				g.sound.playEvents([]string{"l8_goat_whoosh_soft"}, 7)
			}
			pearl := color.RGBA{242, 232, 206, 255}
			s.emitImpact(dx, donkeyScreenY, "DODGED! +50", pearl, pearl)
			s.setBanner("DODGED GOAT! +50 · Harmony steady!")
		}
		if gt.active && gt.x > -140 {
			aliveG = append(aliveG, *gt)
		}
	}
	s.goats = aliveG

}

func (g *game) updateL8Actors(s *level8State, donkeyScreenY float64) {
	dx := s.donkeyX()
	pickPad := 0.0
	if s.mobile {
		pickPad = 12.0
	}
	// Two-pass songbird update so rival-branch fork dismissals never trigger false misses.
	for i := range s.birds {
		b := &s.birds[i]
		b.phase += 0.08
		b.x += s.scrollVX * stepSec
		if b.caught || b.dismissed {
			continue
		}
		by := b.y + math.Sin(b.phase)*5
		yLim := 88.0 + pickPad
		if b.forkID > 0 && b.track != 0 {
			yLim = 76.0 + pickPad
		}
		leadWin := 8.0   // desktop catches right as prop enters playhead beam
		trailWin := 24.0 // tight late forgiveness inside the same beat & chord
		if s.mobile {
			leadWin = 42.0 // mid-screen Donkey queues caught vocal notes ahead of playhead
			trailWin = 42.0
		}
		if b.x <= dx+leadWin && b.x >= dx-trailWin && math.Abs(by-donkeyScreenY) < yLim {
			g.catchSongbird(b)
		}
	}
	aliveB := s.birds[:0]
	for i := range s.birds {
		b := &s.birds[i]
		if !b.caught && !b.dismissed && !b.missed && b.x < dx-66 {
			b.missed = true
			s.chorusCombo = 0
		}
		if !b.caught && !b.dismissed && b.x > -80 {
			aliveB = append(aliveB, *b)
		}
	}
	s.birds = aliveB

	aliveRel := s.relics[:0]
	for i := range s.relics {
		rel := &s.relics[i]
		rel.phase += 0.07
		rel.x += rel.vx * stepSec
		ry := rel.y + math.Sin(rel.phase)*18
		yLim := 92.0 + pickPad
		if rel.choiceID > 0 {
			yLim = 68.0 + pickPad
		}
		if !rel.caught && math.Abs(rel.x-dx) < 70+pickPad && math.Abs(ry-donkeyScreenY) < yLim {
			g.catchSoloRelic(rel)
		}
		if !rel.caught && rel.x > -90 {
			aliveRel = append(aliveRel, *rel)
		}
	}
	s.relics = aliveRel

	aliveSg := s.signs[:0]
	for i := range s.signs {
		sg := &s.signs[i]
		sg.phase += 0.055
		sg.x += sg.vx * stepSec
		sy := sg.y + math.Sin(sg.phase)*16
		yLim := 92.0 + pickPad
		if sg.choiceID > 0 {
			yLim = 68.0 + pickPad
		}
		if !sg.caught && math.Abs(sg.x-dx) < 76+pickPad && math.Abs(sy-donkeyScreenY) < yLim {
			g.catchMusicalSign(sg)
		}
		if !sg.caught && sg.x > -110 {
			aliveSg = append(aliveSg, *sg)
		}
	}
	s.signs = aliveSg

	aliveL := s.lanterns[:0]
	for i := range s.lanterns {
		l := &s.lanterns[i]
		l.phase += 0.065
		l.x += l.vx * stepSec
		ly := l.y + math.Sin(l.phase)*20
		if !l.caught && math.Abs(l.x-dx) < 70+pickPad && math.Abs(ly-donkeyScreenY) < 92+pickPad {
			g.catchLantern(l)
		}
		if !l.caught && l.x > -80 {
			aliveL = append(aliveL, *l)
		}
	}
	s.lanterns = aliveL

	aliveLS := s.letterStickers[:0]
	for i := range s.letterStickers {
		st := &s.letterStickers[i]
		st.phase += 0.06
		if st.collected {
			st.y += st.exitVY * stepSec
			st.exitVY += 120 * stepSec
			st.exitRot += 0.14
			st.exitAlpha -= 0.032
			if st.exitAlpha > 0.02 {
				aliveLS = append(aliveLS, *st)
			}
			continue
		}
		st.x += st.vx * stepSec
		sy := st.y + math.Sin(st.phase)*10
		if math.Abs(st.x-dx) < 58+pickPad && math.Abs(sy-donkeyScreenY) < 72+pickPad {
			g.collectL8LetterSticker(st)
		}
		if st.x > -90 {
			aliveLS = append(aliveLS, *st)
		}
	}
	s.letterStickers = aliveLS

	const magPullStep = 640.0 * stepSec
	pullTowardDonkey := func(x, y, maxStep float64) (float64, float64) {
		ddx, ddy := dx-x, donkeyScreenY-y
		dist := math.Hypot(ddx, ddy)
		if dist <= 0.001 || dist <= maxStep {
			return dx, donkeyScreenY
		}
		return x + ddx/dist*maxStep, y + ddy/dist*maxStep
	}
	aliveRoost := s.roosters[:0]
	for i := range s.roosters {
		r := &s.roosters[i]
		r.phase += 0.08
		r.x += r.vx * stepSec
		ry := r.y + math.Sin(r.phase)*28
		if s.hasMovements() {
			r.inRange = roosterInActionRange(s, r.x)
			if !r.inRange {
				r.comboHit = 0
				r.tapCount = 0
			} else if r.tapCount > 0 && s.ticks-r.lastTapTick > 38 {
				r.tapCount = 0
			}
		} else {
			if s.chorusMagnetTicks > 0 && !r.caught && r.x > dx-50 && r.x < worldW+40 {
				r.x, r.y = pullTowardDonkey(r.x, r.y, magPullStep)
				r.phase *= 0.82
				ry = r.y
			}
			if !r.caught && math.Abs(r.x-dx) < 72+pickPad && math.Abs(ry-donkeyScreenY) < 98+pickPad {
				r.caught = true
				g.advanceMovement(r.x, ry)
			}
		}
		if !r.caught && r.x > -80 {
			aliveRoost = append(aliveRoost, *r)
		}
	}
	s.roosters = aliveRoost

	aliveOrbs := s.orbs[:0]
	for i := range s.orbs {
		o := &s.orbs[i]
		o.phase += 0.07
		o.x += o.vx * stepSec
		oy := o.y + math.Sin(o.phase)*22
		if !o.caught && math.Abs(o.x-dx) < 72+pickPad && math.Abs(oy-donkeyScreenY) < 98+pickPad {
			o.caught = true
			s.dismissChoiceSiblings(o.choiceID)
			g.activateMod(o.kind, o.x, oy, true)
		}
		if !o.caught && o.x > -80 {
			aliveOrbs = append(aliveOrbs, *o)
		}
	}
	s.orbs = aliveOrbs

	aliveSky := s.skyTriggers[:0]
	for i := range s.skyTriggers {
		st := &s.skyTriggers[i]
		st.phase += 0.08
		st.x += st.vx * stepSec
		sy := st.y + math.Sin(st.phase)*18
		if s.chorusMagnetTicks > 0 && !st.caught && st.x > dx-50 && st.x < worldW+40 {
			st.x, st.y = pullTowardDonkey(st.x, st.y, magPullStep)
			st.phase *= 0.82
			sy = st.y
		}
		if !st.caught && math.Abs(st.x-dx) < 56+pickPad && math.Abs(sy-donkeyScreenY) < 62+pickPad {
			g.catchSkyTrigger(st)
		}
		if !st.caught && st.x > -80 {
			aliveSky = append(aliveSky, *st)
		}
	}
	s.skyTriggers = aliveSky

	targetFill := float64(s.finaleTier) / 3.0
	meterAcc := 34.0*(targetFill-s.encoreMeterFill) - 7.5*s.encoreMeterVel
	s.encoreMeterVel += meterAcc * stepSec
	s.encoreMeterFill += s.encoreMeterVel * stepSec
	if s.encoreMeterFill < 0 {
		s.encoreMeterFill = 0
		s.encoreMeterVel = 0
	} else if s.encoreMeterFill > 1.05 {
		s.encoreMeterFill = 1.05
	}
	if s.encoreMeterFlash > 0 {
		s.encoreMeterFlash--
	}

	aliveEnc := s.encores[:0]
	for i := range s.encores {
		e := &s.encores[i]
		if e.phaseSpeed <= 0 {
			e.phaseSpeed = 0.155
		}
		if e.ampY <= 0 {
			e.ampY = 92
		}
		e.phase += e.phaseSpeed
		if s.chorusMagnetTicks > 0 && !e.caught && e.x > dx-50 && e.x < worldW+40 {
			e.x, e.y = pullTowardDonkey(e.x, e.y, magPullStep)
			e.baseY = e.y
			e.zipsLeft = 0
			e.burstTicks = 0
		} else {
			if e.zipsLeft > 0 && e.x > dx+165 {
				e.zipTimer--
				if e.zipTimer <= 0 {
					e.zipsLeft--
					e.burstTicks = 16 + e.tierNum*3
					e.zipTimer = 46 - e.tierNum*8
					if donkeyScreenY < 320 {
						e.baseY = 375 + rand.Float64()*80
					} else {
						e.baseY = 175 + rand.Float64()*70
					}
					s.emitSparkles(e.x, e.y, 12, color.RGBA{255, 244, 192, 255})
				}
			}
			curVX := e.vx
			if e.burstTicks > 0 {
				e.burstTicks--
				curVX *= 1.32 + 0.14*float64(e.tierNum)
			}
			e.x += curVX * stepSec
			var targetY float64
			switch {
			case e.tierNum <= 1:
				targetY = e.baseY + math.Sin(e.phase)*e.ampY
			case e.tierNum == 2:
				targetY = e.baseY + math.Sin(e.phase)*e.ampY + math.Sin(e.phase*2.15)*44
			default:
				targetY = e.baseY + math.Sin(e.phase)*e.ampY + math.Cos(e.phase*2.65)*56
			}
			if targetY < 128 {
				targetY = 128
			} else if targetY > 512 {
				targetY = 512
			}
			if e.y <= 0 {
				e.y = targetY
			} else {
				e.y += (targetY - e.y) * 0.28
			}
		}
		// Shift true comet ribbon trail buffer
		if e.trailLen < len(e.trailX) {
			e.trailLen++
		}
		for k := e.trailLen - 1; k > 0; k-- {
			e.trailX[k] = e.trailX[k-1]
			e.trailY[k] = e.trailY[k-1]
		}
		e.trailX[0] = e.x
		e.trailY[0] = e.y

		hitX := 48.0 - float64(e.tierNum)*3.5 + pickPad
		hitY := 50.0 - float64(e.tierNum)*3.5 + pickPad
		if !e.caught && math.Abs(e.x-dx) < hitX && math.Abs(e.y-donkeyScreenY) < hitY {
			g.catchEncore(e)
		}
		if !e.caught && e.x > -120 {
			aliveEnc = append(aliveEnc, *e)
		}
	}
	s.encores = aliveEnc

}

func (s *level8State) prepareSongNotePlayback(nt *l8SongNote) (midi, vel int32, dur int, slur bool) {
	midi = nt.midi
	if (s.discord >= 0.30 || s.goatCurse == l8CurseDetune) && nt.slot != l8SlotBass {
		prob := s.discord * 0.55
		if s.goatCurse == l8CurseDetune {
			prob = 0.55
		}
		if rand.Float64() < prob {
			if rand.Intn(2) == 0 {
				midi++
			} else {
				midi--
			}
		}
	}
	vel = nt.vel
	dur = nt.durTicks
	if s.timeWarpMult < 0.90 {
		scale := 1.0 / math.Max(0.40, s.timeWarpMult)
		dur = int(float64(dur) * scale)
	}
	slur = nt.slot != l8SlotPerc && nt.inst != chamber.InstPizzicato && dur >= 40
	if s.spotlight == nt.slot && vel < 114 {
		vel += 10
	}
	if nt.inst == chamber.InstChoir {
		stepPx := math.Max(1.0, -s.scrollVX*stepSec)
		foundNext := false
		nextX := 0.0
		for j := range s.songNotes {
			nxt := &s.songNotes[j]
			if nxt.inst == chamber.InstChoir && !nxt.played && !nxt.dying && nxt.x > nt.x+2.0 {
				if !foundNext || nxt.x < nextX {
					foundNext = true
					nextX = nxt.x
				}
			}
		}
		if foundNext {
			gapTicks := int(math.Round((nextX - nt.x) / stepPx))
			if gapTicks > 0 && gapTicks <= 96 {
				dur = gapTicks + 14
				slur = true
			}
		} else {
			if dur < 46 {
				dur = 46
			}
			for _, bl := range s.barLines {
				if bl.x > nt.x+8 && bl.x < nt.x+l8BarPx {
					barRemTicks := int(math.Floor((bl.x - nt.x) / stepPx))
					if barRemTicks >= 32 && dur > barRemTicks-2 {
						dur = barRemTicks - 2
					}
					break
				}
			}
			if s.choirSurgeTicks > 0 {
				slur = true
			}
		}
	}
	switch s.modKind {
	case l8ModEcho:
		if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello {
			dur += 30
			slur = true
		}
	case l8ModTradeWind:
		if nt.inst == chamber.InstSteelPan || nt.inst == chamber.InstUkulele {
			dur += 26
		}
	case l8ModTapeDelay:
		if nt.inst == chamber.InstMoogLead || nt.inst == chamber.InstSpacePad {
			dur += 34
			slur = true
		}
	case l8ModShimmer:
		if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello {
			dur += 24
			slur = true
		}
	case l8ModHorizon:
		if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello || nt.inst == chamber.InstViola || nt.inst == chamber.InstContrabass {
			dur += 42
			slur = true
		}
	}
	return midi, vel, dur, slur
}

func (g *game) updateL8BarlinesAndNotes(s *level8State) {
	// Scroll measure barlines & switch live mix/flourish/style state cleanly on downbeats
	keptBL := s.barLines[:0]
	for i := range s.barLines {
		bl := &s.barLines[i]
		bl.x += s.scrollVX * stepSec
		if !bl.passed && bl.x <= l8PlayheadX+4 {
			bl.passed = true
			s.barsCompleted++
			if bl.chord.Name != "" {
				s.playingChord = bl.chord
			}
			if bl.texture != s.activeTexture {
				s.activeTexture = bl.texture
			}
			if bl.style != s.activeStyle {
				s.activeStyle = bl.style
			}
			if s.usesQueuedInstrumentation() && s.hasQueuedRoster {
				if bl.applyRoster || s.queuedBarsLeft <= 1 {
					next := s.queuedVoices
					if bl.applyRoster {
						next = bl.roster
					}
					anyOn := false
					for _, on := range next {
						if on {
							anyOn = true
							break
						}
					}
					if !anyOn {
						next = [l8NumSlots]bool{true, true, true, true}
					}
					prev := s.playingVoices
					s.playingVoices = next
					s.hasQueuedRoster = false
					s.queuedBarsLeft = 0
					s.queuedVoices = [l8NumSlots]bool{}
					s.applyLiveMix(g.l8Ensemble)
					for k := l8VoiceSlot(0); k < l8NumSlots; k++ {
						if next[k] && !prev[k] {
							s.slotPulse[k] = 1.0
						}
					}
					lbl := queuedRosterLabel(s.playingVoices)
					s.setBanner("NOW PLAYING: " + lbl)
					s.emitImpact(l8PlayheadX+80, 148, "NOW: "+lbl, color.RGBA{255, 224, 114, 255}, color.RGBA{134, 244, 224, 255})
				} else {
					s.queuedBarsLeft--
				}
			}
			if bl.flourish != s.flourishMode ||
				(bl.flourish == l8BreakSoloCut && bl.soloCut != s.soloCutSlot) ||
				(bl.flourish == l8BreakDuoCut && (bl.soloCut != s.soloCutSlot || bl.duoCut != s.duoCutSlot)) {
				s.flourishMode = bl.flourish
				s.soloCutSlot = bl.soloCut
				s.duoCutSlot = bl.duoCut
				if bl.flourish == l8BreakNone && s.spotlight == l8SlotPerc {
					s.spotlight = s.lastStringSpot
				}
				s.applyLiveMix(g.l8Ensemble)
			}
		}
		if bl.x > -120 {
			keptBL = append(keptBL, *bl)
		}
	}
	s.barLines = keptBL

	speed := math.Max(20.0, -s.scrollVX)
	preSchedPx := 0.0
	if s.mobile && g.l8Ensemble != nil && g.l8Ensemble.IsAudioClocked() {
		preSchedPx = speed * 0.16
	}

	// Scroll, animate, pre-schedule (mobile audio lookahead), & trigger live score notes.
	aliveN := s.songNotes[:0]
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		if nt.skipScrollOnce {
			nt.skipScrollOnce = false
		} else {
			nt.x += s.scrollVX * stepSec
		}
		nt.visY += (nt.targetY - nt.visY) * 0.16
		if nt.flash > 0 {
			nt.flash--
		}
		if nt.dying {
			nt.visAlpha -= 0.055
			nt.visY -= 0.6
			if nt.visAlpha > 0 {
				aliveN = append(aliveN, *nt)
			}
			continue
		}
		if nt.visAlpha < 1.0 {
			nt.visAlpha = math.Min(1.0, nt.visAlpha+0.065)
		}
		if preSchedPx > 0 && !nt.audioScheduled && !nt.played && nt.x <= l8PlayheadX+4+preSchedPx {
			midi, vel, dur, slur := s.prepareSongNotePlayback(nt)
			nt.schedMidi = midi
			nt.schedVel = vel
			nt.schedDur = dur
			nt.schedSlur = slur
			nt.audioScheduled = true
			if g.l8Ensemble != nil {
				delayFrames := int64(math.Round(math.Max(0, nt.x-(l8PlayheadX+4)) / speed * float64(chamber.SampleRate)))
				g.l8Ensemble.ScheduleAfter(delayFrames, nt.inst, midi, vel, dur, slur)
				if s.goatCurse != l8CurseNone {
					if nt.inst == chamber.InstViolin && rand.Intn(3) == 0 {
						g.l8Ensemble.ScheduleAfter(delayFrames, chamber.InstPiano, pitchInRange(midi+6, 48, 84), 92, 26, false)
					} else if nt.inst == chamber.InstContrabass && rand.Intn(2) == 0 {
						g.l8Ensemble.ScheduleAfter(delayFrames, chamber.InstTimpani, pitchInRange(midi+6, 38, 54), 98, 34, false)
					}
				}
			}
		}
		if !nt.played && nt.x <= l8PlayheadX+4 {
			nt.played = true
			nt.flash = 16
			if !nt.audioScheduled {
				midi, vel, dur, slur := s.prepareSongNotePlayback(nt)
				nt.schedMidi = midi
				nt.schedVel = vel
				nt.schedDur = dur
				nt.schedSlur = slur
				nt.audioScheduled = true
				if g.l8Ensemble != nil {
					g.l8Ensemble.Trigger(nt.inst, midi, vel, dur, slur)
					if s.goatCurse != l8CurseNone {
						if nt.inst == chamber.InstViolin && rand.Intn(3) == 0 {
							g.l8Ensemble.Trigger(chamber.InstPiano, pitchInRange(midi+6, 48, 84), 92, 26, false)
						} else if nt.inst == chamber.InstContrabass && rand.Intn(2) == 0 {
							g.l8Ensemble.Trigger(chamber.InstTimpani, pitchInRange(midi+6, 38, 54), 98, 34, false)
						}
					}
				}
			}
			midi, vel, dur, slur := nt.schedMidi, nt.schedVel, nt.schedDur, nt.schedSlur
			if nt.inst == chamber.InstChoir {
				wasSurging := s.choirSurgeTicks > 0
				s.choirSurgeTicks = 72
				if !wasSurging {
					s.applyLiveMix(g.l8Ensemble)
				}
			}
			switch s.modKind {
			case l8ModEcho:
				if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello {
					s.queueEchoPair(nt.inst, midi, vel, dur, slur, nt.slot, true)
				}
			case l8ModTapeDelay:
				if nt.inst == chamber.InstMoogLead {
					s.queueEchoPair(chamber.InstMoogLead, midi, vel, dur, true, nt.slot, true)
				}
			case l8ModShimmer:
				if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello {
					s.queueShimmerCascade(midi, vel, nt.slot, true)
				}
			case l8ModTremolo:
				if nt.inst == chamber.InstViolin {
					s.queueTremoloWave(midi, vel, s.currentChord(), s.keyShift, nt.slot, true)
				}
			case l8ModHorizon:
				if nt.inst == chamber.InstContrabass {
					s.queueHorizonBed(s.currentChord(), s.keyShift, true)
				}
			}
			s.slotPulse[nt.slot] = math.Max(s.slotPulse[nt.slot], 0.72)
			s.lastPulseVel = math.Min(1.0, float64(vel)/100.0)
			g.recordComposerEvent(s.level, s.ticks, nt.inst, midi, vel, dur, slur)
		}
		if nt.x > -90 {
			aliveN = append(aliveN, *nt)
		}
	}
	s.songNotes = aliveN
	s.lastPulseVel = math.Max(0, s.lastPulseVel-0.025)

}
