package main

import (
	"fmt"
	"image/color"
	"math"
	"modern-donkey/chamber"
)

func (g *game) fireWinCodaChord(stage int) {
	s := g.l8
	if s == nil {
		return
	}
	s.winCodaStage = stage
	tier := s.finaleTier
	emit := func(slot l8VoiceSlot, inst chamber.InstrumentID, midi, vel int32, dur int, slur bool, vis bool, offsetX float64) {
		if g.l8Ensemble != nil {
			g.l8Ensemble.Trigger(inst, midi, vel, dur, slur)
		} else if g.l8Mobile != nil && (inst == chamber.InstChoir || inst == chamber.InstHarp || inst == chamber.InstViolin) {
			cg := 0.56
			if inst == chamber.InstChoir {
				cg = 0.78
			}
			g.l8Mobile.TriggerChime(midi, cg)
		}
		if !g.l8UseMobileAudio() {
			g.l8Composition.Events = append(g.l8Composition.Events, chamber.RecordedEvent{
				Tick: s.ticks, Inst: inst, Midi: midi, Vel: vel, DurTicks: dur, Slurred: slur,
			})
		}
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
		s.setBanner("GRAND FINALE — SUBDOMINANT LIFT...")
		s.emitImpact(worldW/2, 290, "", ivory, ivory)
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
		s.setBanner("GRAND FINALE — RISING DRAMA!")
		s.emitImpact(worldW/2, 275, "RISING DRAMA!", rose, ivory)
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
		s.setBanner("GRAND FINALE — OVATION SWELL!")
		s.emitImpact(worldW/2, 268, "OVATION SWELL!", gold, ivory)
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
		emit(l8SlotViolin, chamber.InstChoir, 70, 114, 82, true, true, 96)
		g.shakeTicks = 8
		s.setBanner("GRAND FINALE — APOTHEOSIS LIFT!")
		s.emitImpact(worldW/2, 260, "APOTHEOSIS LIFT!", gold, ivory)
	}
	emitA7 := func(label string, withOctave bool, withHarpChoir bool, withTimp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 45, 118, 76, false, true, 40)
		emit(l8SlotCello, chamber.InstCello, 52, 114, 76, true, true, 54)
		emit(l8SlotCello, chamber.InstViola, 61, 110, 76, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 67, 110, 44, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 69, 118, 78, true, true, 68)
		if withOctave {
			emit(l8SlotViolin, chamber.InstViolin, 73, 120, 78, true, true, 82)
		}
		for i, pm := range []int32{57, 61, 64, 69} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 110, 28, false, i%2 == 0, float64(40+i*24))
		}
		if withHarpChoir {
			for i, hm := range []int32{57, 61, 64, 69, 73} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 114, 58, false, false, float64(40+i*16))
			}
			emit(l8SlotViolin, chamber.InstChoir, 69, 116, 76, true, false, 0)
			emit(l8SlotViolin, chamber.InstChoir, 73, 118, 76, true, true, 76)
		}
		if withTimp {
			emit(l8SlotPerc, chamber.InstTimpani, 45, 122, 34, false, false, 0)
			emit(l8SlotPerc, chamber.InstTimpani, 45, 124, 54, false, false, 0)
			emit(l8SlotViolin, chamber.InstChoir, 76, 118, 76, true, false, 0)
		}
		s.setBanner("GRAND FINALE — " + label)
		s.emitImpact(worldW/2, 265, label, gold, gold)
	}
	emitD := func(title string, bonus int, shake int, withHighVln, withHarpChoir, withTimp bool) {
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
		if g.sound != nil {
			g.sound.playEvents([]string{"one_up", "rooster_tinkle_in"}, 7)
		}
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

func (g *game) beginWinEnding() {
	s := g.l8
	s.ending = l8EndWin
	s.endingTicks = 0
	s.winFired = true
	s.discord = 0
	s.goatCurse = l8CurseNone
	s.curseTicks = 0
	s.swirlyEyes = false
	s.jumpStrain = 0
	s.flourish = nil
	s.flourishMode = l8BreakNone
	g.run.l8SymphonyWon = true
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
			g.l8Ensemble.SetVolume(chamber.InstChoir, 120)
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
	s.setBanner("THE GOAT PULLS THE SONG INTO DISCORD...")
	s.goats = []l8GoatActor{{x: worldW - 80, y: 500, vx: -140, active: true, scale: 1.85, phase: l8GoatCharge, chargeVX: -140}}
	g.shakeTicks = 24
	if g.sound != nil {
		g.sound.playEvents([]string{"pw_crash", "classic_bong"}, 7)
	}
}

func (g *game) updateL8WinEnding(s *level8State) {
	dur := s.winDurTicks
	if dur <= 0 {
		dur = l8WinDurTicks
	}
	s.endingTicks++
	s.ticks++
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
	switch s.finaleTier {
	case 0:
		if s.endingTicks == 55 {
			g.fireWinCodaChord(2)
		} else if s.endingTicks == 118 {
			g.fireWinCodaChord(3)
		}
	case 1:
		if s.endingTicks == 55 {
			g.fireWinCodaChord(2)
		} else if s.endingTicks == 112 {
			g.fireWinCodaChord(3)
		} else if s.endingTicks == 172 {
			g.fireWinCodaChord(4)
		}
	case 2:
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
	if g.l8Mobile != nil {
		gain := l8LiveBaseGain
		if prog > 0.74 {
			gain = l8LiveBaseGain * math.Max(0, 1.0-(prog-0.74)/0.26)
		}
		g.l8Mobile.UpdateEffects(l8MobileFXParams{
			Movement:     4,
			TimeWarpMult: 1.0,
			TrophyRate:   1.0,
			MasterGain:   gain,
		})
	}
	if prog > 0.74 && g.l8Ensemble != nil {
		gain := l8LiveBaseGain * math.Max(0, 1.0-(prog-0.74)/0.26)
		g.l8Ensemble.SetMasterGain(gain)
	}
	if s.endingTicks >= dur {
		g.l8Composition.TotalTicks = s.ticks
		g.stopL8Audio()
		g.enterFinale(true)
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
		if gt.x < l8PlayheadX+110 {
			gt.x = l8PlayheadX + 110
			gt.vx = 0
		}
	}
	if g.l8Mobile != nil {
		if s.endingTicks < 180 && s.endingTicks-s.lastStabTick >= 28 {
			s.lastStabTick = s.endingTicks
			g.l8Mobile.TriggerChime(61, 0.56)
			g.l8Mobile.TriggerChime(67, 0.52)
			g.shakeTicks = 6
		}
		gain := l8LiveBaseGain * math.Pow(1.0-prog, 1.4)
		g.l8Mobile.UpdateEffects(l8MobileFXParams{
			Movement:     s.movement,
			Discord:      1.0,
			Curse:        l8CurseDetune,
			TimeWarpMult: 1.0,
			CollapseProg: prog,
			TrophyRate:   1.0,
			MasterGain:   gain,
		})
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
		g.l8Composition.TotalTicks = s.ticks
		g.stopL8Audio()
		g.enterFinale(false)
	}
	return
}
