package main

import (
	"fmt"
	"image/color"
	"math"
	"modern-donkey/chamber"
)

func (g *game) emitL8AudioEvents(evs ...string) {
	g.events = append(g.events, evs...)
	if g.sound != nil {
		g.sound.playEvents(evs, 8)
	}
}

func (g *game) fireWinCodaChord(stage int) {
	s := g.l8
	if s == nil {
		return
	}
	s.winCodaStage = stage
	tier := s.finaleTier
	missed := !s.finishedFullSymphony
	emit := func(slot l8VoiceSlot, inst chamber.InstrumentID, midi, vel int32, dur int, slur bool, vis bool, offsetX float64) {
		if g.l8Ensemble != nil {
			g.l8Ensemble.Trigger(inst, midi, vel, dur, slur)
		}
		g.recordComposerEvent(s.level, s.ticks, inst, midi, vel, dur, slur)
		s.slotPulse[slot] = 1.0
		if vis {
			s.addSongNoteEx(slot, inst, l8PlayheadX+offsetX, midi, dur, vel, true, false, false)
			nt := &s.songNotes[len(s.songNotes)-1]
			nt.played = true
			nt.visAlpha = 1.0
			nt.flash = 24
		}
	}
	ivory := color.RGBA{248, 240, 222, 255}
	gold := color.RGBA{244, 218, 146, 255}
	rose := color.RGBA{238, 186, 172, 255}
	amber := color.RGBA{242, 186, 108, 255}

	// Level 8 (Sunlit Tropical) & Level 9 (Cosmic Moog) finish with level-authentic cadences!
	if s.level == 8 {
		if stage == 1 {
			emit(l8SlotBass, chamber.InstIslandBass, 36, 104, 62, false, true, 0)
			emit(l8SlotCello, chamber.InstUkulele, 64, 92, 54, false, true, 16)
			emit(l8SlotPerc, chamber.InstMarimba, 60, 94, 42, false, false, 0)
			emit(l8SlotViolin, chamber.InstSteelPan, 72, 102, 66, false, true, 30)
			s.setBanner("TROPICAL FINALE — SUNLIT CADENCE...")
		} else if stage == 2 {
			emit(l8SlotBass, chamber.InstIslandBass, 38, 106, 62, false, true, 12)
			emit(l8SlotCello, chamber.InstUkulele, 66, 94, 54, false, true, 26)
			emit(l8SlotPerc, chamber.InstMarimba, 62, 96, 42, false, false, 0)
			emit(l8SlotViolin, chamber.InstSteelPan, 74, 104, 66, false, true, 40)
		} else {
			emit(l8SlotBass, chamber.InstIslandBass, 43, 112, 120, false, true, 24)
			emit(l8SlotCello, chamber.InstUkulele, 67, 100, 110, false, true, 42)
			emit(l8SlotPerc, chamber.InstMarimba, 71, 100, 86, false, false, 0)
			emit(l8SlotViolin, chamber.InstSteelPan, 79, 110, 126, false, true, 56)
			if missed {
				s.setBanner("SONG CUT SHORT — MISSED FULL BONUS")
				s.emitImpact(worldW/2, 280, "SONG CUT SHORT!", amber, ivory)
				g.emitL8AudioEvents("l8_fail_trumpet_cadence")
			} else {
				s.setBanner("SUNLIT TROPICAL COMPLETE!")
				s.emitImpact(worldW/2, 280, "ISLAND FINALE!", gold, ivory)
				g.emitL8AudioEvents("one_up")
			}
		}
		return
	}
	if s.level == 9 {
		if stage == 1 {
			emit(l8SlotBass, chamber.InstMoogBass, 36, 108, 70, false, true, 0)
			emit(l8SlotCello, chamber.InstSpacePad, 55, 92, 90, true, true, 16)
			emit(l8SlotPerc, chamber.InstCosmicArp, 64, 88, 36, false, false, 0)
			emit(l8SlotViolin, chamber.InstMoogLead, 72, 102, 74, true, true, 30)
			s.setBanner("COSMIC MOOG — WARP CADENCE...")
		} else if stage == 2 {
			emit(l8SlotBass, chamber.InstMoogBass, 35, 110, 70, false, true, 12)
			emit(l8SlotCello, chamber.InstSpacePad, 59, 94, 90, true, true, 26)
			emit(l8SlotPerc, chamber.InstCosmicArp, 66, 90, 36, false, false, 0)
			emit(l8SlotViolin, chamber.InstMoogLead, 75, 104, 74, true, true, 40)
		} else {
			emit(l8SlotBass, chamber.InstMoogBass, 40, 114, 140, false, true, 24)
			emit(l8SlotCello, chamber.InstSpacePad, 59, 98, 150, true, true, 42)
			emit(l8SlotPerc, chamber.InstCosmicArp, 71, 96, 48, false, false, 0)
			emit(l8SlotViolin, chamber.InstMoogLead, 76, 110, 146, true, true, 56)
			if missed {
				s.setBanner("SONG CUT SHORT — MISSED FULL BONUS")
				s.emitImpact(worldW/2, 280, "SONG CUT SHORT!", amber, ivory)
				g.emitL8AudioEvents("l8_fail_trumpet_cadence")
			} else {
				emit(l8SlotViolin, chamber.InstChoir, 76, 114, 140, true, true, 72)
				s.setBanner("COSMIC MOOG COMPLETE!")
				s.emitImpact(worldW/2, 280, "COSMIC FINALE!", gold, ivory)
				g.emitL8AudioEvents("one_up")
			}
		}
		return
	}

	emitG := func(withHarp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 43, 114, 72, false, true, 0)
		emit(l8SlotCello, chamber.InstCello, 50, 110, 72, true, true, 14)
		emit(l8SlotCello, chamber.InstViola, 59, 106, 72, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 67, 114, 76, true, true, 28)
		for i, pm := range []int32{55, 59, 62, 67} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 106, 28, false, i%2 == 0, float64(i*24))
		}
		if withHarp {
			for i, hm := range []int32{62, 67, 71} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 106, 48, false, false, float64(i*20))
			}
		}
		if missed {
			s.setBanner("FINALE — ALMOST REACHED THE END...")
			s.emitImpact(worldW/2, 290, "", amber, ivory)
		} else {
			s.setBanner("GRAND FINALE — SUBDOMINANT LIFT...")
			s.emitImpact(worldW/2, 290, "", ivory, ivory)
		}
	}
	emitBm := func(withHarp, withTimp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 35, 116, 74, false, true, 24)
		emit(l8SlotBass, chamber.InstContrabass, 47, 112, 74, false, false, 0)
		emit(l8SlotCello, chamber.InstCello, 54, 112, 74, true, true, 38)
		emit(l8SlotCello, chamber.InstViola, 59, 108, 74, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 71, 116, 76, true, true, 52)
		for i, pm := range []int32{59, 62, 66, 71} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 108, 28, false, i%2 == 0, float64(24+i*22))
		}
		if withHarp {
			for i, hm := range []int32{59, 62, 66, 71} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 108, 52, false, false, float64(24+i*18))
			}
		}
		if withTimp {
			emit(l8SlotPerc, chamber.InstTimpani, 47, 112, 60, false, false, 0)
		}
		if missed {
			s.setBanner("FINALE — SONG CUT SHORT...")
			s.emitImpact(worldW/2, 275, "CUT SHORT...", amber, ivory)
		} else {
			s.setBanner("GRAND FINALE — RISING DRAMA!")
			s.emitImpact(worldW/2, 275, "RISING DRAMA!", rose, ivory)
		}
	}
	emitEm7 := func() {
		emit(l8SlotBass, chamber.InstContrabass, 40, 118, 76, false, true, 48)
		emit(l8SlotCello, chamber.InstCello, 47, 114, 76, true, false, 0)
		emit(l8SlotCello, chamber.InstCello, 55, 114, 76, true, true, 62)
		emit(l8SlotCello, chamber.InstViola, 59, 110, 76, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 71, 116, 78, true, true, 76)
		emit(l8SlotViolin, chamber.InstViolin, 76, 116, 78, true, true, 88)
		for i, hm := range []int32{59, 64, 67, 71} {
			emit(l8SlotPerc, chamber.InstHarp, hm, 112, 56, false, i%2 == 0, float64(48+i*18))
		}
		if missed {
			s.setBanner("FINALE — ALMOST...")
			s.emitImpact(worldW/2, 268, "ALMOST...", amber, ivory)
		} else {
			s.setBanner("GRAND FINALE — OVATION SWELL!")
			s.emitImpact(worldW/2, 268, "OVATION SWELL!", gold, ivory)
		}
	}
	emitBb := func() {
		emit(l8SlotBass, chamber.InstContrabass, 34, 122, 80, false, true, 64)
		emit(l8SlotBass, chamber.InstContrabass, 46, 118, 80, false, false, 0)
		emit(l8SlotCello, chamber.InstCello, 50, 116, 80, true, true, 76)
		emit(l8SlotCello, chamber.InstCello, 53, 114, 80, true, false, 0)
		emit(l8SlotCello, chamber.InstViola, 58, 112, 80, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 70, 120, 82, true, true, 90)
		emit(l8SlotViolin, chamber.InstViolin, 74, 122, 82, true, true, 102)
		emit(l8SlotPerc, chamber.InstTimpani, 46, 120, 62, false, false, 0)
		for i, hm := range []int32{58, 62, 65, 70} {
			emit(l8SlotPerc, chamber.InstHarp, hm, 114, 60, false, i%2 == 0, float64(64+i*18))
		}
		if missed {
			g.shakeTicks = 6
			s.setBanner("FINALE — SO CLOSE TO FULL MOVEMENT!")
			s.emitImpact(worldW/2, 260, "NO CHOIR — FAIL HORNS!", amber, ivory)
			g.emitL8AudioEvents("l8_fail_trumpet_stab")
		} else {
			emit(l8SlotViolin, chamber.InstChoir, 70, 114, 82, true, true, 96)
			g.shakeTicks = 8
			s.setBanner("GRAND FINALE — APOTHEOSIS LIFT!")
			s.emitImpact(worldW/2, 260, "APOTHEOSIS LIFT!", gold, ivory)
		}
	}
	emitA7 := func(label string, withOctave bool, withHarpChoir bool, withTimp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 45, 118, 76, false, true, 40)
		emit(l8SlotCello, chamber.InstCello, 52, 114, 76, true, true, 54)
		emit(l8SlotCello, chamber.InstViola, 61, 110, 76, true, false, 0)
		if missed {
			if withOctave {
				emit(l8SlotViolin, chamber.InstViolin, 69, 116, 76, true, true, 68)
				emit(l8SlotViolin, chamber.InstViolin, 75, 118, 76, true, true, 82)
			} else {
				emit(l8SlotViolin, chamber.InstViolin, 67, 112, 44, true, false, 0)
				emit(l8SlotViolin, chamber.InstViolin, 75, 116, 76, true, true, 68)
			}
		} else {
			emit(l8SlotViolin, chamber.InstViolin, 67, 110, 44, true, false, 0)
			emit(l8SlotViolin, chamber.InstViolin, 69, 118, 78, true, true, 68)
			if withOctave {
				emit(l8SlotViolin, chamber.InstViolin, 73, 120, 78, true, true, 82)
			}
		}
		for i, pm := range []int32{57, 61, 64, 69} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 110, 28, false, i%2 == 0, float64(40+i*24))
		}
		if withHarpChoir {
			for i, hm := range []int32{57, 61, 64, 69, 73} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 114, 58, false, false, float64(40+i*16))
			}
			if !missed {
				emit(l8SlotViolin, chamber.InstChoir, 69, 116, 76, true, false, 0)
				emit(l8SlotViolin, chamber.InstChoir, 73, 118, 76, true, true, 76)
			}
		}
		if withTimp {
			emit(l8SlotPerc, chamber.InstTimpani, 45, 122, 34, false, false, 0)
			emit(l8SlotPerc, chamber.InstTimpani, 45, 124, 54, false, false, 0)
			if !missed {
				emit(l8SlotViolin, chamber.InstChoir, 76, 118, 76, true, false, 0)
			}
		}
		if missed {
			if s.hasMovements() {
				s.setBanner("MISSED FULL MOVEMENT BONUS...")
				s.emitImpact(worldW/2, 265, "MISSED FULL MOVEMENT BONUS!", amber, ivory)
			} else {
				s.setBanner("SONG CUT SHORT — MISSED FULL BONUS...")
				s.emitImpact(worldW/2, 265, "MISSED FULL BONUS!", amber, ivory)
			}
			g.emitL8AudioEvents("l8_fail_trumpet_stab")
		} else {
			s.setBanner("GRAND FINALE — " + label)
			s.emitImpact(worldW/2, 265, label, gold, gold)
		}
	}
	emitD := func(title string, bonus int, shake int, withHighVln, withHarpChoir, withTimp bool) {
		if missed {
			// Deflated D-minor voicing + descending chromatic fail sigh across strings; NO Choir!
			emit(l8SlotBass, chamber.InstContrabass, 38, 118, 180, false, true, 90)
			emit(l8SlotCello, chamber.InstCello, 45, 114, 180, true, true, 108)
			emit(l8SlotCello, chamber.InstCello, 50, 114, 180, true, false, 0)
			emit(l8SlotCello, chamber.InstViola, 53, 112, 180, true, false, 0)
			emit(l8SlotCello, chamber.InstViola, 57, 110, 180, true, false, 0)
			emit(l8SlotViolin, chamber.InstViolin, 74, 118, 180, true, true, 128)
			emit(l8SlotViolin, chamber.InstViolin, 77, 118, 180, true, true, 146)
			if withHighVln {
				emit(l8SlotViolin, chamber.InstViolin, 81, 116, 180, true, true, 162)
			}
			for i, pm := range []int32{62, 65, 69, 74} {
				emit(l8SlotPerc, chamber.InstPizzicato, pm, 108, 34, false, true, float64(90+i*28))
			}
			if withHarpChoir {
				for i, hm := range []int32{62, 65, 69, 74, 77, 81} {
					emit(l8SlotPerc, chamber.InstHarp, hm, 110, 140, false, false, float64(90+i*16))
				}
			}
			if withTimp {
				emit(l8SlotPerc, chamber.InstTimpani, 38, 118, 120, false, false, 0)
			}
			// Classic 4-note chromatic descending "wah-wah-wah-waaaah" sigh recorded into the composition.
			delays := [4]int{0, 20, 40, 60}
			midis := [4]int32{65, 64, 63, 62}
			durs := [4]int{22, 22, 22, 108}
			for i := 0; i < 4; i++ {
				s.queueSongFlourish(delays[i], chamber.InstViolin, midis[i], 112, durs[i], i > 0, l8SlotViolin)
				s.queueSongFlourish(delays[i], chamber.InstCello, midis[i]-12, 108, durs[i], i > 0, l8SlotCello)
			}
			g.shakeTicks = shake / 2
			if s.hasMovements() {
				s.setBanner(fmt.Sprintf("SURVIVED +%d — MISSED FULL MOVEMENT BONUS", bonus))
				s.emitImpact(worldW/2, 280, fmt.Sprintf("MISSED FULL MOVEMENT BONUS (+%d)", bonus), amber, ivory)
			} else {
				s.setBanner(fmt.Sprintf("SONG CUT SHORT +%d — MISSED FULL BONUS", bonus))
				s.emitImpact(worldW/2, 280, fmt.Sprintf("SONG CUT SHORT (+%d)", bonus), amber, ivory)
			}
			s.emitSparkles(worldW*0.30, 260, 14, amber)
			s.emitSparkles(worldW*0.50, 220, 17, amber)
			s.emitSparkles(worldW*0.70, 260, 14, amber)
			g.emitL8AudioEvents("l8_fail_trumpet_cadence")
			return
		}
		emit(l8SlotBass, chamber.InstContrabass, 38, 124, 180, false, true, 90)
		emit(l8SlotCello, chamber.InstCello, 45, 118, 180, true, true, 108)
		emit(l8SlotCello, chamber.InstCello, 50, 118, 180, true, false, 0)
		emit(l8SlotCello, chamber.InstViola, 54, 114, 180, true, false, 0)
		emit(l8SlotCello, chamber.InstViola, 57, 114, 180, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 74, 124, 180, true, true, 128)
		emit(l8SlotViolin, chamber.InstViolin, 78, 124, 180, true, true, 146)
		if withHighVln {
			emit(l8SlotViolin, chamber.InstViolin, 81, 126, 180, true, true, 162)
		}
		for i, pm := range []int32{62, 66, 69, 74} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 114, 34, false, true, float64(90+i*28))
		}
		if withHarpChoir {
			for i, hm := range []int32{62, 66, 69, 74, 78, 81} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 118, 140, false, false, float64(90+i*16))
			}
			emit(l8SlotViolin, chamber.InstChoir, 74, 120, 180, true, true, 134)
			emit(l8SlotViolin, chamber.InstChoir, 78, 122, 180, true, true, 152)
		}
		if withTimp {
			emit(l8SlotPerc, chamber.InstTimpani, 38, 126, 120, false, false, 0)
			emit(l8SlotViolin, chamber.InstChoir, 81, 124, 180, true, false, 0)
		}
		g.shakeTicks = shake
		s.setBanner(fmt.Sprintf("%s +%d", title, bonus))
		s.emitImpact(worldW/2, 280, fmt.Sprintf("%s +%d", title, bonus), gold, ivory)
		s.emitSparkles(worldW*0.30, 260, 28, gold)
		s.emitSparkles(worldW*0.50, 220, 34, ivory)
		s.emitSparkles(worldW*0.70, 260, 28, gold)
		g.emitL8AudioEvents("one_up", "rooster_tinkle_in")
	}

	switch tier {
	case 0:
		switch stage {
		case 1:
			emitG(false)
		case 2:
			emitA7("CRESCENDO!", false, false, false)
		case 3:
			emitD("SYMPHONY COMPLETE!", 500, 12, false, false, false)
		}
	case 1:
		switch stage {
		case 1:
			emitG(false)
		case 2:
			emitBm(false, false)
		case 3:
			emitA7("CRESCENDO!", true, false, false)
		case 4:
			emitD("DRAMATIC FINALE!", 750, 14, true, false, false)
		}
	case 2:
		switch stage {
		case 1:
			emitG(true)
		case 2:
			emitBm(true, false)
		case 3:
			emitEm7()
		case 4:
			emitA7("SOARING CLIMAX!", true, true, false)
		case 5:
			emitD("SYMPHONIC OVATION!", 1000, 16, true, true, false)
		}
	default:
		switch stage {
		case 1:
			emitG(true)
		case 2:
			emitBm(true, true)
		case 3:
			emitEm7()
		case 4:
			emitBb()
		case 5:
			emitA7("GRAND CRESCENDO!", true, true, true)
		case 6:
			emitD("GRAND APOTHEOSIS!", 1500, 20, true, true, true)
		case 7: // Crisp orchestral button stinger
			if missed {
				emit(l8SlotBass, chamber.InstContrabass, 38, 120, 120, false, true, 120)
				emit(l8SlotCello, chamber.InstCello, 53, 118, 120, true, true, 134)
				emit(l8SlotViolin, chamber.InstViolin, 63, 120, 120, true, true, 148)
				emit(l8SlotViolin, chamber.InstViolin, 62, 120, 120, true, false, 0)
				emit(l8SlotPerc, chamber.InstTimpani, 38, 120, 110, false, false, 0)
				emit(l8SlotPerc, chamber.InstPizzicato, 62, 116, 42, false, true, 162)
				g.shakeTicks = 6
				s.setBanner("SURVIVED LV 3 — WAH-WAH-WAAAH!")
				s.emitSparkles(worldW*0.50, 250, 21, amber)
				s.emitSparkles(worldW*0.25, 220, 12, amber)
				s.emitSparkles(worldW*0.75, 220, 12, amber)
				g.emitL8AudioEvents("l8_fail_trumpet_splat")
			} else {
				emit(l8SlotBass, chamber.InstContrabass, 38, 127, 140, false, true, 120)
				emit(l8SlotCello, chamber.InstCello, 50, 124, 140, true, true, 134)
				emit(l8SlotViolin, chamber.InstViolin, 74, 127, 140, true, true, 148)
				emit(l8SlotViolin, chamber.InstViolin, 78, 127, 140, true, false, 0)
				emit(l8SlotPerc, chamber.InstTimpani, 38, 127, 120, false, false, 0)
				emit(l8SlotPerc, chamber.InstPizzicato, 74, 124, 48, false, true, 162)
				g.shakeTicks = 10
				s.emitSparkles(worldW*0.50, 250, 42, gold)
				s.emitSparkles(worldW*0.25, 220, 24, ivory)
				s.emitSparkles(worldW*0.75, 220, 24, ivory)
			}
		}
	}
}

func (g *game) beginWinEnding(completedAll bool) {
	s := g.l8
	s.ending = l8EndWin
	s.endingTicks = 0
	s.winFired = true
	s.finishedFullSymphony = completedAll
	s.discord = 0
	s.goatCurse = l8CurseNone
	s.curseTicks = 0
	s.swirlyEyes = false
	s.jumpStrain = 0
	s.flourish = nil
	s.flourishMode = l8BreakNone
	g.run.l8SymphonyWon = true
	g.run.l8FullSymphony = completedAll
	g.run.l8FinaleTier = s.finaleTier
	switch s.finaleTier {
	case 1:
		s.winDurTicks = 360
		g.score += 750
	case 2:
		s.winDurTicks = 432
		g.score += 1000
	case 3:
		s.winDurTicks = 510
		g.score += 1500
	default:
		s.winDurTicks = l8WinDurTicks
		g.score += 500
	}
	gold := color.RGBA{252, 224, 134, 255}
	amber := color.RGBA{242, 186, 108, 255}
	if completedAll {
		g.score += l8FullSymphonyBonus
		if s.hasMovements() {
			s.setBanner(fmt.Sprintf("FULL SYMPHONY COMPLETE! +%d BONUS!", l8FullSymphonyBonus))
			s.emitImpact(worldW/2, 240, fmt.Sprintf("FULL SYMPHONY +%d!", l8FullSymphonyBonus), gold, gold)
		} else {
			s.setBanner(fmt.Sprintf("NATURAL SONG END! +%d BONUS!", l8FullSymphonyBonus))
			s.emitImpact(worldW/2, 240, fmt.Sprintf("SONG COMPLETE +%d!", l8FullSymphonyBonus), gold, gold)
		}
	} else {
		if s.hasMovements() {
			s.setBanner("TIME UP! SURVIVED — MISSED FULL MOVEMENT BONUS")
			s.emitImpact(worldW/2, 240, "MISSED FULL MOVEMENT BONUS!", amber, amber)
		} else {
			s.setBanner("TIME UP! SONG CUT SHORT — MISSED FULL BONUS")
			s.emitImpact(worldW/2, 240, "SONG CUT SHORT!", amber, amber)
		}
	}

	// Banish all active goats away and dissolve remaining sky items into ivory-gold sparkles.
	ivory := color.RGBA{248, 240, 222, 255}
	for i := range s.goats {
		gt := &s.goats[i]
		gt.triggered = true
		gt.vaulted = true
		gt.vx = 280
		s.emitSparkles(gt.x, gt.y, 12, ivory)
	}
	for _, b := range s.birds {
		if !b.caught {
			s.emitSparkles(b.x, b.y, 6, ivory)
		}
	}
	s.birds = nil
	for _, rel := range s.relics {
		if !rel.caught {
			s.emitSparkles(rel.x, rel.y, 6, ivory)
		}
	}
	s.relics = nil
	for _, sg := range s.signs {
		if !sg.caught {
			s.emitSparkles(sg.x, sg.y, 6, ivory)
		}
	}
	s.signs = nil
	for _, o := range s.orbs {
		if !o.caught {
			s.emitSparkles(o.x, o.y, 6, ivory)
		}
	}
	s.orbs = nil
	for _, r := range s.roosters {
		if !r.caught {
			s.emitSparkles(r.x, r.y, 6, ivory)
		}
	}
	s.roosters = nil
	s.encores = nil

	if g.l8Ensemble != nil {
		g.l8Ensemble.ResetAllDetune()
		g.l8Ensemble.ApplyPitchDrop(chamber.InstContrabass, 0, 1.0)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstCello, 0, 1.0)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstViolin, 0, 1.0)
		g.l8Ensemble.SetVolume(chamber.InstContrabass, 126)
		g.l8Ensemble.SetVolume(chamber.InstCello, 124)
		g.l8Ensemble.SetVolume(chamber.InstViola, 120)
		g.l8Ensemble.SetVolume(chamber.InstViolin, 127)
		g.l8Ensemble.SetVolume(chamber.InstPizzicato, 122)
		if s.finaleTier >= 2 {
			g.l8Ensemble.SetVolume(chamber.InstHarp, 122)
			if completedAll {
				g.l8Ensemble.SetVolume(chamber.InstChoir, 120)
			}
		}
		if s.finaleTier >= 3 {
			g.l8Ensemble.SetVolume(chamber.InstTimpani, 122)
		}
	}
	g.fireWinCodaChord(1)
}

func (g *game) beginCollapseEnding() {
	s := g.l8
	s.ending = l8EndCollapse
	s.endingTicks = 0
	s.lastStabTick = -30
	s.flourish = nil
	s.setBanner("GOAT BUSTED! THE GOAT LAUGHS OVER YOUR DISCORD...")
	s.emitImpact(worldW/2, 240, "GOAT BUSTED! BAAA-HA-HA!", color.RGBA{234, 92, 92, 255}, color.RGBA{248, 240, 222, 255})
	s.goats = []l8GoatActor{{x: worldW - 80, y: 500, vx: -140, active: true, scale: 1.85, phase: l8GoatCharge, chargeVX: -140}}
	g.shakeTicks = 24
	g.emitL8AudioEvents("pw_crash", "l8_goat_laugh")
}

func (g *game) updateL8WinEnding(s *level8State) {
	dur := s.winDurTicks
	if dur <= 0 {
		dur = l8WinDurTicks
	}
	s.endingTicks++
	s.ticks++
	if len(s.flourish) > 0 {
		g.flushL8Flourish(s)
	}
	prog := float64(s.endingTicks) / float64(dur)
	decel := math.Max(0.05, 0.35*(1.0-prog))
	s.scrollX -= s.scrollVX * decel * stepSec
	// Glide Donkey into a triumphant mid-sky hover.
	targetY := -190.0 - 35.0*math.Sin(prog*math.Pi)
	s.donkeyY += (targetY - s.donkeyY) * 0.06
	// Banish defeated goats upward & rightward off screen.
	aliveG := s.goats[:0]
	for i := range s.goats {
		gt := &s.goats[i]
		gt.x += gt.vx * stepSec
		gt.y -= 4.2
		gt.rot += 0.28
		if gt.x < worldW+180 && gt.y > -180 {
			aliveG = append(aliveG, *gt)
		}
	}
	s.goats = aliveG
	for i := range s.songNotes {
		s.songNotes[i].visY -= 0.45
	}
	for i := range s.slotPulse {
		s.slotPulse[i] = math.Max(s.slotPulse[i], 0.35+0.25*math.Sin(float64(s.endingTicks)*0.12+float64(i)))
	}
	finalStageTick := 118
	switch s.finaleTier {
	case 0:
		if s.endingTicks == 55 {
			g.fireWinCodaChord(2)
		} else if s.endingTicks == 118 {
			g.fireWinCodaChord(3)
		}
	case 1:
		finalStageTick = 172
		if s.endingTicks == 55 {
			g.fireWinCodaChord(2)
		} else if s.endingTicks == 112 {
			g.fireWinCodaChord(3)
		} else if s.endingTicks == 172 {
			g.fireWinCodaChord(4)
		}
	case 2:
		finalStageTick = 220
		if s.endingTicks == 52 {
			g.fireWinCodaChord(2)
		} else if s.endingTicks == 104 {
			g.fireWinCodaChord(3)
		} else if s.endingTicks == 158 {
			g.fireWinCodaChord(4)
		} else if s.endingTicks == 220 {
			g.fireWinCodaChord(5)
		}
	default:
		finalStageTick = 272
		if s.endingTicks == 50 {
			g.fireWinCodaChord(2)
		} else if s.endingTicks == 100 {
			g.fireWinCodaChord(3)
		} else if s.endingTicks == 152 {
			g.fireWinCodaChord(4)
		} else if s.endingTicks == 208 {
			g.fireWinCodaChord(5)
		} else if s.endingTicks == 272 {
			g.fireWinCodaChord(6)
		} else if s.endingTicks == 345 {
			g.fireWinCodaChord(7)
		}
	}
	if !s.finishedFullSymphony && g.l8Ensemble != nil && s.endingTicks >= finalStageTick {
		g.l8Ensemble.ApplyPitchDrop(chamber.InstViolin, -1800, 0.025)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstCello, -1800, 0.025)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstContrabass, -1800, 0.025)
	}
	fountainStart := 120 + s.finaleTier*46
	fountainEnd := dur - 60
	if s.endingTicks >= fountainStart && s.endingTicks <= fountainEnd && s.endingTicks%22 == 0 {
		xs, cy, _ := s.medallionLayout()
		gold := color.RGBA{244, 218, 146, 255}
		cnt := 8 + s.finaleTier*4
		for _, mx := range xs {
			s.emitSparkles(mx, cy-18, cnt, gold)
		}
	}
	if prog > 0.74 && g.l8Ensemble != nil {
		gain := l8LiveBaseGain * math.Max(0, 1.0-(prog-0.74)/0.26)
		g.l8Ensemble.SetMasterGain(gain)
	}
	if s.endingTicks >= dur {
		g.l8Composition.TotalTicks = g.l8CompTickOffset + s.ticks
		if s.level >= 8 && s.level <= 10 && s.ticks > g.levelComps[s.level-7].TotalTicks {
			g.levelComps[s.level-7].TotalTicks = s.ticks
		}
		if s.level == 8 {
			g.requestEnterLevel(9, "next")
			return
		}
		if s.level == 9 {
			g.requestEnterLevel(10, "next")
			return
		}
		g.stopL8Audio()
		evStart := len(g.events)
		g.enterFinale(true)
		if g.sound != nil && len(g.events) > evStart {
			g.sound.playEvents(g.events[evStart:], g.level)
		}
	}
}

func (g *game) updateL8CollapseEnding(s *level8State) {
	s.endingTicks++
	prog := float64(s.endingTicks) / float64(l8ColDurTicks)
	if prog > 1 {
		prog = 1
	}
	// Visually melt/droop all remaining score notes downward as the Goat collapses the piece
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		nt.targetY += 2.2
		nt.visY += (nt.targetY - nt.visY) * 0.16
	}
	for i := range s.goats {
		gt := &s.goats[i]
		gt.x += gt.vx * stepSec
		if gt.x < s.donkeyX()+110 {
			gt.x = s.donkeyX() + 110
			gt.vx = 0
		}
	}
	if s.endingTicks == 115 {
		g.emitL8AudioEvents("l8_goat_laugh_2")
		if len(s.goats) > 0 {
			gt := s.goats[0]
			s.emitImpact(gt.x, gt.y-95, "MEH-HEH-HEH-BAAA!", color.RGBA{234, 92, 92, 255}, color.RGBA{248, 240, 222, 255})
		}
	}
	if g.l8Ensemble != nil {
		drop := -7200.0 * prog
		g.l8Ensemble.ApplyPitchDrop(chamber.InstContrabass, drop, 0.14)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstCello, drop*0.92, 0.14)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstViolin, drop*1.08, 0.14)
		if s.endingTicks < 180 && s.endingTicks-s.lastStabTick >= 28 {
			s.lastStabTick = s.endingTicks
			g.l8Ensemble.Trigger(chamber.InstContrabass, 38, 102, 46, false)
			g.l8Ensemble.Trigger(chamber.InstCello, 44, 100, 46, false)
			g.l8Ensemble.Trigger(chamber.InstViolin, 65, 98, 44, false)
			g.l8Ensemble.Trigger(chamber.InstPiano, 61, 106, 40, false)
			g.l8Ensemble.Trigger(chamber.InstPiano, 67, 104, 40, false)
			g.l8Ensemble.Trigger(chamber.InstTimpani, 41, 104, 34, false)
			g.shakeTicks = 6
		}
		gain := l8LiveBaseGain * math.Pow(1.0-prog, 1.4)
		g.l8Ensemble.SetMasterGain(gain)
	}
	if s.endingTicks >= l8ColDurTicks {
		g.l8Composition.TotalTicks = g.l8CompTickOffset + s.ticks
		if s.level >= 8 && s.level <= 10 && s.ticks > g.levelComps[s.level-7].TotalTicks {
			g.levelComps[s.level-7].TotalTicks = s.ticks
		}
		g.stopL8Audio()
		evStart := len(g.events)
		g.enterFinale(false)
		if g.sound != nil && len(g.events) > evStart {
			g.sound.playEvents(g.events[evStart:], g.level)
		}
	}
	return
}
