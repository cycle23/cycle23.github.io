package main

import (
	"bytes"
	"github.com/sinshu/go-meltysynth/meltysynth"
	"math"
	"modern-donkey/chamber"
	"time"
)

func midiToStaffY(midi int32) float64 {
	// Maps orchestral MIDI range 31 (G1 Contrabass) .. 84 (C6 Piano/Harp) smoothly across staff y=492..148
	u := float64(84-midi) / float64(84-31)
	if u < 0 {
		u = 0
	} else if u > 1 {
		u = 1
	}
	y := 148.0 + u*(492.0-148.0)
	if y < 122 {
		y = 122
	} else if y > 514 {
		y = 514
	}
	return y
}

func (s *level8State) nextMeasureX() float64 {
	best := 0.0
	found := false
	for _, bl := range s.barLines {
		if bl.x > l8PlayheadX+48 && (!found || bl.x < best) {
			best = bl.x
			found = true
		}
	}
	if found {
		return best
	}
	return l8PlayheadX + l8BarPx*0.65
}

// rearrangeFromNextMeasure keeps the active in-progress measure untouched,
// dissolves old unplayed notes from the next measure onward, and blooms fresh measures in.
func (s *level8State) rearrangeFromNextMeasure(doubleBar bool, label string) {
	cutX := s.nextMeasureX()
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		if nt.x >= cutX-2 && !nt.played && !nt.dying && !nt.isChoirMel {
			nt.dying = true
		}
	}
	keptBL := s.barLines[:0]
	for _, bl := range s.barLines {
		if bl.x < cutX-10 {
			keptBL = append(keptBL, bl)
		}
	}
	s.barLines = keptBL
	keptB := s.birds[:0]
	for _, b := range s.birds {
		if !b.caught && b.x < cutX-2 {
			keptB = append(keptB, b)
		}
	}
	s.birds = keptB
	if s.birdRunBars == 0 && s.birdRestBars == 0 {
		s.birdRunBars = 3
	}
	s.nextBarX = cutX
	for i := 0; i < 3; i++ {
		s.spawnMovementBar()
		if i == 0 && doubleBar && len(s.barLines) > 0 {
			for j := len(s.barLines) - 1; j >= 0; j-- {
				if math.Abs(s.barLines[j].x-cutX) < 4 {
					s.barLines[j].isDouble = true
					s.barLines[j].label = label
					break
				}
			}
		}
	}
}

// rearrangeQueuedRosterInBars keeps the current in-progress bar and upcoming barsAhead-1 bars intact,
// stamps the barsAhead-th barline to apply s.queuedVoices, and regenerates lookahead notes from there onward.
func (s *level8State) rearrangeQueuedRosterInBars(barsAhead int) {
	if s == nil || !s.hasQueuedRoster {
		return
	}
	if barsAhead < 1 {
		barsAhead = 1
	}
	var futureXs []float64
	for _, bl := range s.barLines {
		if bl.x > l8PlayheadX+48 {
			futureXs = append(futureXs, bl.x)
		}
	}
	var cutX float64
	if len(futureXs) >= barsAhead {
		cutX = futureXs[barsAhead-1]
	} else if len(futureXs) > 0 {
		cutX = futureXs[len(futureXs)-1] + l8BarPx*float64(barsAhead-len(futureXs))
	} else {
		cutX = l8PlayheadX + l8BarPx*float64(barsAhead)
	}
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		if nt.x >= cutX-2 && !nt.played && !nt.dying && !nt.isChoirMel {
			nt.dying = true
		}
	}
	keptBL := s.barLines[:0]
	for _, bl := range s.barLines {
		if bl.x < cutX-10 {
			keptBL = append(keptBL, bl)
		}
	}
	s.barLines = keptBL
	lbl := "ROSTER: " + queuedRosterLabel(s.queuedVoices)
	s.nextBarX = cutX
	for i := 0; i < 3; i++ {
		s.spawnMovementBarWithRoster(s.queuedVoices)
		if i == 0 && len(s.barLines) > 0 {
			for j := len(s.barLines) - 1; j >= 0; j-- {
				if math.Abs(s.barLines[j].x-cutX) < 4 {
					s.barLines[j].isDouble = true
					s.barLines[j].label = lbl
					s.barLines[j].applyRoster = true
					s.barLines[j].roster = s.queuedVoices
					break
				}
			}
		}
	}
}

func (s *level8State) transposeQueuedNotes(delta int32) {
	if delta == 0 {
		return
	}
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		if nt.played || nt.dying {
			continue
		}
		info := chamber.Catalog[nt.inst]
		m := nt.midi + delta
		if m < info.MinMidi {
			m = info.MinMidi
		} else if m > info.MaxMidi {
			m = info.MaxMidi
		}
		nt.midi = m
		nt.targetY = midiToStaffY(m)
	}
	chInfo := chamber.Catalog[chamber.InstChoir]
	for i := range s.birds {
		b := &s.birds[i]
		if b.caught || b.midi <= 0 {
			continue
		}
		m := b.midi + delta
		if m < chInfo.MinMidi {
			m = chInfo.MinMidi
		} else if m > chInfo.MaxMidi {
			m = chInfo.MaxMidi
		}
		b.midi = m
		if b.isLow {
			b.y = lowChorusVisualY(m, 0)
		} else {
			b.y = midiToStaffY(m)
		}
	}
}

func (s *level8State) addSongNote(slot l8VoiceSlot, inst chamber.InstrumentID, x float64, midi int32, durTicks int, vel int32) {
	s.addSongNoteEx(slot, inst, x, midi, durTicks, vel, false, false, false)
}

func (s *level8State) addSongNoteEx(slot l8VoiceSlot, inst chamber.InstrumentID, x float64, midi int32, durTicks int, vel int32, visual, isPlayerMel, isThorn bool) {
	info := chamber.Catalog[inst]
	if midi < info.MinMidi {
		midi = info.MinMidi
	} else if midi > info.MaxMidi {
		midi = info.MaxMidi
	}
	ty := midiToStaffY(midi)
	alpha := 1.0
	if visual {
		alpha = 0.0 // blooms smoothly onto the staff!
	}
	lv := s.level
	if lv < 8 || lv > 10 {
		lv = 8
	}
	s.songNotes = append(s.songNotes, l8SongNote{
		x: x, slot: slot, inst: inst, midi: midi, durTicks: durTicks, vel: vel,
		barNum: s.barIndex, visual: visual, isPlayerMel: isPlayerMel, isThorn: isThorn,
		visY: ty, targetY: ty, visAlpha: alpha,
	})
	_ = lv
}

func (s *level8State) applyLiveMix(ens *chamber.Ensemble) {
	if ens == nil {
		return
	}
	slots := s.levelSlots()
	if s.level == 8 || s.level == 9 {
		vols := [l8NumSlots]int32{96, 94, 106, 92}
		if s.level == 9 {
			vols = [l8NumSlots]int32{98, 92, 104, 88}
		}
		switch s.spotlight {
		case l8SlotBass:
			vols[l8SlotBass] = 122
		case l8SlotCello:
			vols[l8SlotCello] = 118
		case l8SlotViolin:
			vols[l8SlotViolin] = 122
		case l8SlotPerc:
			vols[l8SlotPerc] = 120
		}
		if s.flourishMode == l8BreakSoloCut || s.flourishMode == l8BreakDuoCut {
			vols = [l8NumSlots]int32{42, 42, 42, 42}
			vols[s.soloCutSlot] = 124
			if s.flourishMode == l8BreakDuoCut {
				vols[s.duoCutSlot] = 122
			}
		}
		for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
			ens.SetVolume(slots[i].inst, vols[i])
		}
		if s.level == 9 {
			choirV := int32(100)
			if s.choirSurgeTicks > 0 {
				choirV = 110
			}
			ens.SetVolume(chamber.InstChoir, choirV)
			boost := 0.0
			if s.modKind == l8ModFilterSweep && s.modTicks > 0 {
				boost = 0.85
			}
			for _, id := range []chamber.InstrumentID{chamber.InstMoogBass, chamber.InstSpacePad, chamber.InstMoogLead, chamber.InstCosmicArp} {
				ens.SetFilterBright(id, boost)
			}
			echoBoost := 0.0
			if s.modKind == l8ModTapeDelay && s.modTicks > 0 {
				echoBoost = 0.85
			}
			ens.SetEchoBoost(chamber.InstMoogLead, echoBoost)
			ens.SetEchoBoost(chamber.InstCosmicArp, echoBoost)
		}
		return
	}
	if s.usesQueuedInstrumentation() {
		// Level 10: active voices play full; dropped voices drop to TRUE silence (0) with soft release.
		setVoice := func(on bool, inst chamber.InstrumentID, vol int32) {
			if on {
				ens.SetVolume(inst, vol)
			} else {
				ens.SetVolume(inst, 0)
				ens.ReleaseSoft(inst)
			}
		}
		setVoice(s.playingVoices[l8SlotBass], chamber.InstContrabass, 124)
		setVoice(s.playingVoices[l8SlotCello], chamber.InstCello, 124)
		setVoice(s.playingVoices[l8SlotCello], chamber.InstViola, 112)
		setVoice(s.playingVoices[l8SlotViolin], chamber.InstViolin, 124)
		setVoice(s.playingVoices[l8SlotPerc], chamber.InstPizzicato, 124)
		ens.SetVolume(chamber.InstChoir, 100)
		ens.SetVolume(chamber.InstPiano, 118)
		ens.SetVolume(chamber.InstTimpani, 118)
		return
	}
	// Pure strings base ensemble (warmly balanced); Choir strictly for Donkey hits; Piano & Timpani strictly for Goat intrusions.
	bassV, celloV, violaV, violinV, pizzV := int32(98), int32(100), int32(94), int32(100), int32(100)
	choirV, pianoV, timpV := int32(124), int32(118), int32(118)
	switch s.spotlight {
	case l8SlotBass:
		bassV = 126
		celloV, violaV, violinV = 82, 76, 86
	case l8SlotCello:
		celloV = 126
		violaV = 112
		bassV, violinV = 80, 84
	case l8SlotViolin:
		violinV = 126
		bassV, celloV, violaV = 82, 82, 76
	case l8SlotPerc:
		pizzV = 126
		bassV, celloV, violaV, violinV = 84, 84, 80, 88
	}
	if s.flourishMode == l8BreakSoloCut || s.flourishMode == l8BreakDuoCut {
		// Keep non-solo voices at a soft floor (48) so sustaining accompaniment tails finish
		// naturally and never abruptly slam to 0 mid-bar; solo bars emit only solo/duo notes.
		bassV, celloV, violaV, violinV, pizzV = 48, 48, 48, 48, 48
		boost := func(slot l8VoiceSlot) {
			switch slot {
			case l8SlotBass:
				bassV = 127
			case l8SlotCello:
				celloV = 127
			case l8SlotPerc:
				pizzV = 127
			default:
				violinV = 127
			}
		}
		boost(s.soloCutSlot)
		if s.flourishMode == l8BreakDuoCut {
			boost(s.duoCutSlot)
		}
	}
	if s.choirSurgeTicks > 0 {
		// Choir sits naturally above strings (Gain 6.4 + formant EQ); never trim or duck the ensemble.
		choirV = 127
	}
	ens.SetVolume(chamber.InstContrabass, bassV)
	ens.SetVolume(chamber.InstCello, celloV)
	ens.SetVolume(chamber.InstViola, violaV)
	ens.SetVolume(chamber.InstViolin, violinV)
	ens.SetVolume(chamber.InstPizzicato, pizzV)
	ens.SetVolume(chamber.InstChoir, choirV)
	ens.SetVolume(chamber.InstPiano, pianoV)
	ens.SetVolume(chamber.InstTimpani, timpV)
}

func pickChorusHarmonyMidi(chd chamber.Chord, shift, melodyMidi int32) int32 {
	info := chamber.Catalog[chamber.InstChoir]
	lo, hi := int32(60), int32(81)
	if lo < info.MinMidi {
		lo = info.MinMidi
	}
	if hi > info.MaxMidi {
		hi = info.MaxMidi
	}
	best := pitchInRange(chd.Tones[0]+shift, lo, hi)
	bestScore := -999
	for m := lo; m <= hi; m++ {
		pc := ((m % 12) + 12) % 12
		isTriad := false
		for t := 0; t < 3; t++ {
			if pc == (((chd.Tones[t]+shift)%12)+12)%12 {
				isTriad = true
				break
			}
		}
		if !isTriad {
			continue
		}
		diff := m - melodyMidi
		ad := diff
		if ad < 0 {
			ad = -ad
		}
		mod := ad % 12
		if mod == 1 || mod == 11 {
			continue // reject minor 2nd / major 7th clashes
		}
		score := 0
		switch ad {
		case 3, 4:
			score = 100
		case 8, 9:
			score = 92
		case 5, 7:
			score = 72
		case 12:
			score = 54
		case 0:
			score = 44
		default:
			score = 36 - int(ad)
		}
		if diff > 0 && m <= 80 {
			score += 8 // prefer soaring soprano harmony above the Violin
		} else if diff < 0 && melodyMidi >= 76 {
			score += 10 // prefer warm alto harmony when Violin is high
		}
		if score > bestScore {
			bestScore = score
			best = m
		}
	}
	return best
}

// pickChorusLowHarmonyMidi selects a consonant triad tone in the lower Choir register
// (A2..A3, clamped to InstChoir.MinMidi..MaxMidi) preferring warm 3rds/6ths/5ths below melodyMidi.
func pickChorusLowHarmonyMidi(chd chamber.Chord, shift, melodyMidi int32) int32 {
	info := chamber.Catalog[chamber.InstChoir]
	lo, hi := int32(45), int32(57)
	if lo < info.MinMidi {
		lo = info.MinMidi
	}
	if hi > info.MaxMidi {
		hi = info.MaxMidi
	}
	best := pitchInRange(chd.Tones[0]+shift-12, lo, hi)
	bestScore := -999
	for m := lo; m <= hi; m++ {
		pc := ((m % 12) + 12) % 12
		isTriad := false
		for t := 0; t < 3; t++ {
			if pc == (((chd.Tones[t]+shift)%12)+12)%12 {
				isTriad = true
				break
			}
		}
		if !isTriad {
			continue
		}
		diff := melodyMidi - m
		ad := diff
		if ad < 0 {
			ad = -ad
		}
		mod := ad % 12
		if mod == 1 || mod == 11 {
			continue
		}
		score := 0
		switch mod {
		case 3, 4:
			score = 100
		case 8, 9:
			score = 92
		case 5, 7:
			score = 78
		case 0:
			score = 52
		default:
			score = 32
		}
		if m >= 48 && m <= 55 {
			score += 10
		}
		if score > bestScore {
			bestScore = score
			best = m
		}
	}
	return best
}

// lowChorusVisualY places lower chorus targets in a clear lower corridor below high chorus notes.
func lowChorusVisualY(lowMidi int32, highY float64) float64 {
	y := midiToStaffY(lowMidi)
	if y < 368 {
		y = 368
	} else if y > 486 {
		y = 486
	}
	if highY > 0 && y-highY < 175 {
		y = math.Min(488, highY+180)
	}
	return y
}

func measureMelodySteps(mv, barInSec int, style l8MeasureStyle) []l8MelodyStep {
	switch style {
	case l8StyleRising:
		return []l8MelodyStep{{0.0, 0, 0, 44}, {0.25, 1, 0, 42}, {0.5, 2, 0, 44}, {0.75, 0, 12, 54}}
	case l8StyleWaltz:
		return []l8MelodyStep{{0.0, 2, 0, 68}, {0.333, 1, 0, 42}, {0.667, 0, 0, 44}}
	case l8StyleDark:
		return []l8MelodyStep{{0.0, 0, 0, 58}, {0.5, 2, 0, 50}, {0.75, 1, 0, 44}}
	case l8StyleSpiccato:
		return []l8MelodyStep{{0.0, 0, 0, 24}, {0.25, 2, 0, 22}, {0.5, 1, 0, 24}, {0.75, 2, 0, 22}}
	default:
		return l8MovementMelodies[mv][barInSec]
	}
}

func (s *level8State) pickChorusSprite(fid int) (sprite string, isObj bool) {
	if s.level == 9 {
		if fid%5 == 0 || fid%5 == 2 {
			return l9ObjectPool[(fid/2)%len(l9ObjectPool)], true
		}
		return l9NaturePool[fid%len(l9NaturePool)], false
	}
	if fid%5 == 0 || fid%5 == 2 {
		return l8ChorusObjectPool[(fid/2)%len(l8ChorusObjectPool)], true
	}
	return l8NaturePool[fid%len(l8NaturePool)], false
}

func (s *level8State) emitSoloVoiceBar(slot l8VoiceSlot, bx float64, chd chamber.Chord, mv, barInSec int, shift int32) {
	if s.level == 8 {
		switch slot {
		case l8SlotBass:
			s.addSongNoteEx(l8SlotBass, chamber.InstIslandBass, bx, pitchInRange(chd.Bass+shift, 31, 55), 48, 108, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstIslandBass, bx+l8BarPx*0.375, pitchInRange(chd.Bass+7+shift, 31, 55), 36, 98, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstIslandBass, bx+l8BarPx*0.75, pitchInRange(chd.Bass+12+shift, 31, 58), 40, 104, true, false, false)
		case l8SlotCello:
			for _, bt := range [3]float64{0.125, 0.5, 0.875} {
				s.addSongNoteEx(l8SlotCello, chamber.InstUkulele, bx+l8BarPx*bt, pitchInRange(chd.Tones[0]+shift, 55, 76), 28, 92, true, false, false)
				s.addSongNote(l8SlotCello, chamber.InstUkulele, bx+l8BarPx*bt+10, pitchInRange(chd.Tones[1]+shift, 58, 79), 26, 86)
			}
		case l8SlotPerc:
			for i, bt := range [4]float64{0.0, 0.25, 0.5, 0.75} {
				s.addSongNoteEx(l8SlotPerc, chamber.InstMarimba, bx+l8BarPx*bt, pitchInRange(chd.Tones[i%4]+shift, 55, 74), 26, 102, true, false, false)
			}
		default:
			for _, st := range l8TropicalMelodies[barInSec%8] {
				pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
				s.addSongNoteEx(l8SlotViolin, chamber.InstSteelPan, bx+l8BarPx*st.beat, pitchInRange(pc, 62, 81), st.durTicks+12, 104, true, false, false)
			}
		}
		return
	}
	if s.level == 9 {
		switch slot {
		case l8SlotBass:
			s.addSongNoteEx(l8SlotBass, chamber.InstMoogBass, bx, pitchInRange(chd.Bass+shift, 28, 52), 72, 108, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstMoogBass, bx+l8BarPx*0.5, pitchInRange(chd.Bass+12+shift, 31, 56), 66, 102, true, false, false)
		case l8SlotCello:
			s.addSongNoteEx(l8SlotCello, chamber.InstSpacePad, bx, pitchInRange(chd.Tones[0]+shift, 48, 67), 130, 88, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstSpacePad, bx, pitchInRange(chd.Tones[2]+shift, 55, 74), 130, 82)
		case l8SlotPerc:
			for i, bt := range [6]float64{0.0, 0.166, 0.333, 0.5, 0.666, 0.833} {
				pc := chd.Tones[i%len(chd.Tones)] + shift
				s.addSongNoteEx(l8SlotPerc, chamber.InstCosmicArp, bx+l8BarPx*bt, pitchInRange(pc, 52, 76), 22, 92, true, false, false)
			}
		default:
			for _, st := range l9SpaceRockMelodies[barInSec%8] {
				pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
				s.addSongNoteEx(l8SlotViolin, chamber.InstMoogLead, bx+l8BarPx*st.beat, pitchInRange(pc, 60, 81), st.durTicks+14, 102, true, false, false)
			}
		}
		return
	}
	switch slot {
	case l8SlotBass:
		if barInSec%2 == 1 {
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 44, 114, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 31, 52), 42, 108, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, pitchInRange(chd.Bass+7+shift, 31, 52), 44, 112, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.75, pitchInRange(chd.Bass+12+shift, 31, 53), 46, 114, true, false, false)
		} else {
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 64, 114, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.375, pitchInRange(chd.Bass+7+shift, 31, 52), 46, 108, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, pitchInRange(chd.Bass+12+shift, 31, 53), 56, 114, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 31, 52), 48, 110, true, false, false)
		}
	case l8SlotCello:
		for _, st := range l8MovementMelodies[mv][barInSec] {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			cm := pitchInRange(pc, 43, 64)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*st.beat, cm, st.durTicks+16, 112, true, false, false)
		}
	case l8SlotPerc:
		beats := [8]float64{0.0, 0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875}
		for i, bt := range beats {
			idx := i % len(chd.Tones)
			if barInSec%2 == 1 {
				idx = (2 - i + 8) % len(chd.Tones)
			}
			pc := chd.Tones[idx] + shift
			pm := pitchInRange(pc, 55, 76)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*bt, pm, 38, 116, true, false, false)
		}
	default:
		for _, st := range l8MovementMelodies[mv][barInSec] {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			vm := pitchInRange(pc, 64, 80)
			if st.octShift > 0 && vm+12 <= 81 {
				vm += 12
			}
			s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, 112, true, false, false)
		}
		pass := pitchInRange(chd.Tones[1]+shift, 66, 79)
		s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.375, pass, 34, 106, true, false, false)
	}
}

func (s *level8State) spawnMeasureChorus(bx float64, chd chamber.Chord, mv, barInSec int, shift int32, style l8MeasureStyle) {
	steps := measureMelodySteps(mv, barInSec, style)
	if s.level == 9 && style == l8StyleNormal {
		steps = l9SpaceRockMelodies[barInSec%8]
	}
	if len(steps) == 0 {
		return
	}
	s.nextFlockID++
	fid := s.nextFlockID
	mode := s.chorusModeCycle % 6
	s.chorusModeCycle++
	// Pattern of 6: 0=High single, 1=Dual Fork, 2=Low single, 3=Dual Fork, 4=Dual Fork, 5=Low single.
	isDual := (mode == 1 || mode == 3 || mode == 4) && len(steps) >= 2
	isLowOnly := mode == 2 || mode == 5
	sprite, isObj := s.pickChorusSprite(fid)
	if isDual {
		s.nextForkID++
		fkID := s.nextForkID
		if !s.walkChorusShown {
			s.walkChorusShown = true
			s.setBanner("CHORUS FORK! Pick High or Low — 3 full phrases (12) unlocks Rooster & Sky Magnet!")
		}
		for i, st := range steps {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			vm := pitchInRange(pc, 62, 79)
			if st.octShift > 0 && vm+12 <= 81 {
				vm += 12
			}
			if i == len(steps)-1 {
				// Shared mid-register rejoin note where High & Low branches converge cleanly.
				jm := pitchInRange(pc, 58, 67)
				jy := midiToStaffY(jm)
				if jy < 265 {
					jy = 265
				} else if jy > 335 {
					jy = 335
				}
				s.birds = append(s.birds, l8Songbird{
					x: bx + l8BarPx*st.beat, y: jy, vx: s.scrollVX,
					phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
					forkID: fkID, track: 0, isLow: false, stepIdx: i,
					toneIdx: st.toneIdx, octShift: st.octShift, midi: jm, durTicks: st.durTicks + 6,
					spriteName: sprite, isObject: isObj,
				})
				continue
			}
			hm := pickChorusHarmonyMidi(chd, shift, vm)
			hy := midiToStaffY(hm)
			if hy > 255 {
				hy = 255
			}
			lm := pickChorusLowHarmonyMidi(chd, shift, vm)
			ly := lowChorusVisualY(lm, hy)
			// Track 1: High Chorus
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: hy, vx: s.scrollVX,
				phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
				forkID: fkID, track: 1, isLow: false, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: hm, durTicks: st.durTicks + 6,
				spriteName: sprite, isObject: isObj,
			})
			// Track 2: Low Chorus
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: ly, vx: s.scrollVX,
				phase: float64(i)*0.75 + 1.1, flockID: fid, flockSize: len(steps),
				forkID: fkID, track: 2, isLow: true, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: lm, durTicks: st.durTicks + 6,
				spriteName: sprite, isObject: isObj,
			})
		}
		return
	}
	if !s.walkChorusShown {
		s.walkChorusShown = true
		s.setBanner("CHORUS ENTERING! Fly through glowing props to sing vocal harmony")
	}
	for i, st := range steps {
		pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
		vm := pitchInRange(pc, 62, 79)
		if st.octShift > 0 && vm+12 <= 81 {
			vm += 12
		}
		if isLowOnly {
			lm := pickChorusLowHarmonyMidi(chd, shift, vm)
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: lowChorusVisualY(lm, 0), vx: s.scrollVX,
				phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
				forkID: 0, track: 0, isLow: true, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: lm, durTicks: st.durTicks + 6,
				spriteName: sprite, isObject: isObj,
			})
		} else {
			hm := pickChorusHarmonyMidi(chd, shift, vm)
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: midiToStaffY(hm), vx: s.scrollVX,
				phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
				forkID: 0, track: 0, isLow: false, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: hm, durTicks: st.durTicks + 6,
				spriteName: sprite, isObject: isObj,
			})
		}
	}
}

func (s *level8State) spawnSongbirdFlock() {
	s.nextFlockID++
	fid := s.nextFlockID
	chd := s.currentChord()
	shift := s.keyShift
	sprite, isObj := s.pickChorusSprite(fid)
	for i := 0; i < 4; i++ {
		mel := pitchInRange(chd.Tones[i%3]+shift, 62, 76)
		hm := pickChorusHarmonyMidi(chd, shift, mel)
		s.birds = append(s.birds, l8Songbird{
			x: worldW + 50 + float64(i)*(l8BarPx*0.25), y: midiToStaffY(hm), vx: s.scrollVX,
			phase: float64(i) * 0.75, flockID: fid, flockSize: 4, stepIdx: i,
			toneIdx: i % len(chd.Tones), midi: hm, durTicks: 58, spriteName: sprite, isObject: isObj,
		})
	}
}

func (s *level8State) emitTropicalBar(bx float64, chd chamber.Chord, barIn16, barInSec int, shift int32, barStyle l8MeasureStyle) {
	// Light sunlit calypso/bossa pocket with breathing room and 4-bar texture rotation.
	barTex := (barIn16 / 4) % 4
	bassRoot := pitchInRange(chd.Bass+shift, 31, 52)
	s.addSongNoteEx(l8SlotBass, chamber.InstIslandBass, bx, bassRoot, 44, 96, true, false, false)
	s.addSongNoteEx(l8SlotBass, chamber.InstIslandBass, bx+l8BarPx*0.375, pitchInRange(bassRoot+7, 31, 55), 34, 86, false, false, false)
	if barIn16%2 == 1 {
		s.addSongNote(l8SlotBass, chamber.InstIslandBass, bx+l8BarPx*0.75, pitchInRange(bassRoot+12, 31, 58), 32, 88)
	}

	// Airy offbeat Nylon Ukulele triad strums (sparse 2-beat feel, never frantic)
	ukeBeats := [2]float64{0.25, 0.75}
	for _, bt := range ukeBeats {
		s.addSongNoteEx(l8SlotCello, chamber.InstUkulele, bx+l8BarPx*bt, pitchInRange(chd.Tones[0]+shift, 55, 74), 30, 74, false, false, false)
		s.addSongNote(l8SlotCello, chamber.InstUkulele, bx+l8BarPx*bt+6, pitchInRange(chd.Tones[1]+shift, 58, 76), 28, 68)
		if barTex >= 2 {
			s.addSongNote(l8SlotCello, chamber.InstUkulele, bx+l8BarPx*bt+12, pitchInRange(chd.Tones[2]+shift, 60, 79), 28, 66)
		}
	}

	// Warm Rosewood Marimba woodblock-like counter-pulses
	if barStyle == l8StyleSpiccato || barTex == 0 || barTex == 3 {
		s.addSongNoteEx(l8SlotPerc, chamber.InstMarimba, bx+l8BarPx*0.125, pitchInRange(chd.Tones[1]+shift, 52, 70), 22, 78, true, false, false)
		s.addSongNote(l8SlotPerc, chamber.InstMarimba, bx+l8BarPx*0.625, pitchInRange(chd.Tones[2]+shift, 55, 74), 22, 80)
	} else {
		s.addSongNoteEx(l8SlotPerc, chamber.InstMarimba, bx+l8BarPx*0.5, pitchInRange(chd.Tones[0]+shift, 52, 68), 26, 76, true, false, false)
	}

	// Singing Steel Pan lead melody (rests softly on texture 0 even bars so the island groove breathes!)
	if barTex != 0 || barIn16%2 == 1 || s.spotlight == l8SlotViolin {
		steps := l8TropicalMelodies[barInSec%8]
		if barStyle != l8StyleNormal {
			steps = measureMelodySteps(0, barInSec, barStyle)
		}
		for _, st := range steps {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			pm := pitchInRange(pc, 62, 81)
			if st.octShift > 0 && pm+12 <= 84 {
				pm += 12
			}
			s.addSongNoteEx(l8SlotViolin, chamber.InstSteelPan, bx+l8BarPx*st.beat, pm, st.durTicks+10, 96, true, false, false)
		}
	}

	if s.modKind == l8ModLagoonDrift && s.modTicks > 0 {
		s.addSongNoteEx(l8SlotPerc, chamber.InstSteelPan, bx+l8BarPx*0.25, pitchInRange(chd.Tones[2]+shift+12, 69, 84), 26, 70, true, false, false)
		s.addSongNote(l8SlotCello, chamber.InstUkulele, bx+l8BarPx*0.5, pitchInRange(chd.Tones[3]+shift, 60, 79), 28, 66)
		s.addSongNote(l8SlotPerc, chamber.InstSteelPan, bx+l8BarPx*0.875, pitchInRange(chd.Tones[1]+shift+12, 69, 84), 26, 68)
	}
}

func (s *level8State) emitSpaceRockBar(bx float64, chd chamber.Chord, barIn16, barInSec int, shift int32, barStyle l8MeasureStyle) {
	// Hypnotic E Dorian Moog space-rock groove with spacious pads & sustained Minimoog lead.
	barTex := (barIn16 / 4) % 4
	bassRoot := pitchInRange(chd.Bass+shift, 28, 48)
	s.addSongNoteEx(l8SlotBass, chamber.InstMoogBass, bx, bassRoot, 68, 98, true, false, false)
	s.addSongNote(l8SlotBass, chamber.InstMoogBass, bx+l8BarPx*0.5, pitchInRange(bassRoot+12, 31, 55), 58, 86)

	// Lush full-bar Space Pad chord (warm 3-note analog bed)
	octLift := int32(0)
	if s.modKind == l8ModWarpOctave && s.modTicks > 0 {
		octLift = 12
	}
	s.addSongNoteEx(l8SlotCello, chamber.InstSpacePad, bx, pitchInRange(chd.Tones[0]+shift+octLift, 45, 72), 128, 76, true, false, false)
	s.addSongNote(l8SlotCello, chamber.InstSpacePad, bx, pitchInRange(chd.Tones[1]+shift+octLift, 48, 74), 128, 68)
	s.addSongNote(l8SlotCello, chamber.InstSpacePad, bx, pitchInRange(chd.Tones[2]+shift+octLift, 52, 76), 128, 66)

	// Restrained Berlin-school Cosmic Arp pulse (4 notes per bar, never crowded)
	arpSteps := [4]float64{0.0, 0.25, 0.5, 0.75}
	if barTex >= 2 || s.modKind == l8ModWarpOctave {
		arpSteps = [4]float64{0.125, 0.375, 0.625, 0.875}
	}
	for i, bt := range arpSteps {
		pc := chd.Tones[(i+barInSec)%len(chd.Tones)] + shift + octLift
		s.addSongNoteEx(l8SlotPerc, chamber.InstCosmicArp, bx+l8BarPx*bt, pitchInRange(pc, 52, 81), 22, 72, i%2 == 0, false, false)
	}

	// Expressive sustained Moog Lead phrases (with built-in stereo tape echo)
	if barTex != 0 || barIn16%2 == 1 || s.spotlight == l8SlotViolin {
		steps := l9SpaceRockMelodies[barInSec%8]
		if barStyle != l8StyleNormal {
			steps = measureMelodySteps(1, barInSec, barStyle)
		}
		for _, st := range steps {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			lm := pitchInRange(pc, 60, 81)
			if st.octShift > 0 && lm+12 <= 84 {
				lm += 12
			}
			s.addSongNoteEx(l8SlotViolin, chamber.InstMoogLead, bx+l8BarPx*st.beat, lm, st.durTicks+14, 92, true, false, false)
		}
	}
}

func (s *level8State) spawnMovementBar() {
	roster := s.playingVoices
	if s.usesQueuedInstrumentation() && s.hasQueuedRoster {
		futureBars := 0
		for _, bl := range s.barLines {
			if bl.x > l8PlayheadX+48 {
				futureBars++
			}
		}
		if futureBars >= s.queuedBarsLeft {
			roster = s.queuedVoices
		}
	}
	s.spawnMovementBarWithRoster(roster)
}

func (s *level8State) spawnMovementBarWithRoster(roster [l8NumSlots]bool) {
	mv := s.movement
	barIn16 := s.barIndex % 16
	phraseHalf := (s.barIndex / 8) % 2
	barInSec := s.barIndex % 8
	var chd chamber.Chord
	switch s.level {
	case 8:
		chd = chamber.TropicalChords(phraseHalf)[barInSec]
	case 9:
		chd = chamber.SpaceRockChords(phraseHalf)[barInSec]
	default:
		chd = chamber.MovementChords(mv, phraseHalf)[barInSec]
	}
	barTex := l8EnsembleTexture((barIn16 / 4) % 4)
	s.barIndex++
	if s.movementBars < 99 {
		s.movementBars++
	}
	bx := s.nextBarX
	s.nextBarX += l8BarPx
	shift := s.keyShift

	// Consume strictly player-triggered solo/duo and measure-style schedules (no auto solos!).
	barMode := s.schedFlourishMode
	barSolo := s.schedSoloCutSlot
	barDuo := s.schedDuoCutSlot
	barStyle := s.schedStyle
	isDouble := false
	barLabel := ""
	if s.hasNaturalSongEnd() && s.naturalEndBars > 0 && s.barIndex == s.naturalEndBars {
		isDouble = true
		barLabel = "FINE · SONG END"
		s.naturalEndSpawned = true
	}
	s.barLines = append(s.barLines, l8BarLine{x: bx, barNum: s.barIndex, isDouble: isDouble, label: barLabel, flourish: barMode, soloCut: barSolo, duoCut: barDuo, style: barStyle, texture: barTex, chord: chd})

	allPlaying := true
	if s.usesQueuedInstrumentation() {
		for i := 0; i < int(l8NumSlots); i++ {
			if !roster[i] {
				allPlaying = false
				break
			}
		}
	}
	if s.usesQueuedInstrumentation() && !allPlaying {
		for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
			if roster[i] {
				s.emitSoloVoiceBar(i, bx, chd, mv, barInSec, shift)
			}
		}
	} else if barMode == l8BreakSoloCut {
		s.emitSoloVoiceBar(barSolo, bx, chd, mv, barInSec, shift)
	} else if barMode == l8BreakDuoCut {
		s.emitSoloVoiceBar(barSolo, bx, chd, mv, barInSec, shift)
		s.emitSoloVoiceBar(barDuo, bx, chd, mv, barInSec, shift)
	} else if s.level == 8 {
		s.emitTropicalBar(bx, chd, barIn16, barInSec, shift, barStyle)
	} else if s.level == 9 {
		s.emitSpaceRockBar(bx, chd, barIn16, barInSec, shift, barStyle)
		// Spawn beat-locked Choir harmony birds ONLY in Level 9 (Cosmic Moog + Choir).
		if s.birdRestBars > 0 {
			s.birdRestBars--
			if s.birdRestBars == 0 {
				s.birdRunBars = 4
			}
		} else if s.birdRunBars > 0 {
			s.spawnMeasureChorus(bx, chd, mv, barInSec, shift, barStyle)
			s.birdRunBars--
			if s.birdRunBars == 0 {
				s.birdRestBars = 1
			}
		}
	} else {
		// Pure strings-only base ensemble (ZERO Choir, ZERO Piano, ZERO Harp, ZERO Timpani!).
		bassVel := int32(92)
		if s.spotlight == l8SlotBass {
			bassVel = 110
		}
		celloVel := int32(88)
		violaVel := int32(82)
		if s.spotlight == l8SlotCello {
			celloVel = 108
			violaVel = 100
		}
		vVel := int32(104)
		if s.spotlight == l8SlotViolin {
			vVel = 116
		}
		switch barStyle {
		case l8StyleRising:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 86, bassVel, true, false, false)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 45, 62), 62, celloVel+4, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.5, pitchInRange(chd.Tones[2]+shift, 55, 69), 58, violaVel+6)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[0]+shift, 60, 76), 24, 98)
		case l8StyleWaltz:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 66, bassVel+6, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.333, chd.Viola+shift, 38, violaVel)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.667, chd.Cello+shift, 38, celloVel, true, false, false)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.333, pitchInRange(chd.Tones[1]+shift, 55, 70), 22, 92)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.667, pitchInRange(chd.Tones[2]+shift, 55, 72), 22, 92)
		case l8StyleDark:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 112, bassVel+14, true, false, false)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx, chd.Cello+shift, 96, celloVel+10, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 48, 64), 72, violaVel+8)
		case l8StyleSpiccato:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 42, bassVel, true, false, false)
			s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 40, bassVel-4)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.125, pitchInRange(chd.Tones[0]+shift, 55, 72), 22, 100)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.375, pitchInRange(chd.Tones[1]+shift, 58, 74), 22, 100)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.625, pitchInRange(chd.Tones[2]+shift, 60, 76), 22, 102)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.875, pitchInRange(chd.Tones[1]+shift, 58, 74), 22, 100)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.25, chd.Cello+shift, 26, celloVel, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.75, chd.Viola+shift, 26, violaVel)
		default:
			switch barTex {
			case l8TexWarmLow: // Bars 0-3: Cello melody + Pizzicato sparkle; Violin rests/whispers!
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 96, bassVel+4, true, false, false)
				if barIn16%2 == 0 {
					s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 58, bassVel-4)
				}
				s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.25, chd.Viola+shift, 72, 84)
				s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 55, 72), 24, 94, true, false, false)
				s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 58, 74), 24, 94)
				for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					cm := pitchInRange(pc, 45, 62)
					s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*st.beat, cm, st.durTicks+14, 104, true, false, false)
				}
				// Violin RESTS completely on barIn16==0 and barIn16==2; whispers on bar 1; pickups on bar 3.
				if barIn16 == 1 {
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.5, pitchInRange(chd.Tones[2]+shift, 64, 76), 66, 74, true, false, false)
				} else if barIn16 == 3 {
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 64, 76), 44, 84, true, false, false)
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 66, 78), 44, 84, true, false, false)
				}
			case l8TexBridge: // Bars 8-11: B-section Viola/Cello dialogue + 4-beat Pizzicato; sparse Violin!
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 92, bassVel, true, false, false)
				if barIn16%2 == 1 {
					s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 56, bassVel-6)
				}
				for _, bt := range [4]float64{0.0, 0.25, 0.5, 0.75} {
					pc := chd.Tones[int(bt*4)%len(chd.Tones)] + shift
					s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*bt, pitchInRange(pc, 55, 74), 22, 96)
				}
				for i, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					if i%2 == 0 {
						s.addSongNoteEx(l8SlotCello, chamber.InstViola, bx+l8BarPx*st.beat, pitchInRange(pc, 55, 69), st.durTicks+12, 98, true, false, false)
					} else {
						s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*st.beat, pitchInRange(pc, 45, 62), st.durTicks+12, 96, true, false, false)
					}
				}
				// Violin RESTS on barIn16==10; soft echoes on bars 8, 9, 11.
				if barIn16 != 10 {
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx, pitchInRange(chd.Tones[0]+shift, 66, 78), 52, 80, true, false, false)
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.5, pitchInRange(chd.Tones[2]+shift, 67, 79), 52, 80, true, false, false)
				}
			case l8TexTuttiSwell: // Bars 12-15: Full 4-voice symphonic counterpoint swell
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 86, bassVel+4, true, false, false)
				s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 62, bassVel)
				s.addSongNote(l8SlotCello, chamber.InstViola, bx, chd.Viola+shift, 74, violaVel+6)
				s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 55, 69), 70, violaVel+6)
				s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.25, chd.Cello+shift, 56, celloVel+4, true, false, false)
				s.addSongNote(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 45, 62), 52, celloVel+2)
				s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.25, pitchInRange(chd.Tones[0]+shift, 55, 74), 24, 98)
				s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 58, 76), 24, 98)
				for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					vm := pitchInRange(pc, 64, 79)
					if (st.octShift > 0 || barIn16 >= 14) && vm+12 <= 81 {
						vm += 12
					}
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, vVel, true, false, false)
				}
			default: // l8TexViolinLead (Bars 4-7): fresh lyrical Violin melody + lush lower strings
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 98, bassVel, true, false, false)
				if mv >= 3 || s.spotlight == l8SlotBass {
					s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 62, bassVel-8)
				}
				s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.5, chd.Cello+shift, 78, celloVel, true, false, false)
				s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.25, chd.Viola+shift, 76, violaVel)
				if mv == 1 || mv >= 3 || s.spotlight == l8SlotCello {
					lead := pitchInRange(chd.Tones[2]+shift, 45, 62)
					s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.75, lead, 52, celloVel-6, s.spotlight == l8SlotCello, false, false)
				}
				if mv >= 2 {
					s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 55, 72), 24, 94)
				}
				if s.spotlight == l8SlotPerc {
					s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.25, pitchInRange(chd.Tones[0]+shift, 55, 72), 26, 108, true, false, false)
					s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 58, 76), 26, 110, true, false, false)
				}
				leadVel := int32(98)
				if s.spotlight == l8SlotViolin {
					leadVel = 112
				}
				for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					vm := pitchInRange(pc, 62, 79)
					if st.octShift > 0 && vm+12 <= 81 {
						vm += 12
					}
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, leadVel, true, false, false)
				}
			}
		}

		// Violin melody for explicit player-selected Measure Styles (matches exact beat X of Chorus birds)
		if barStyle != l8StyleNormal {
			for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
				pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
				vm := pitchInRange(pc, 62, 79)
				if st.octShift > 0 && vm+12 <= 81 {
					vm += 12
				}
				s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, vVel, true, false, false)
			}
		}

		if s.modKind == l8ModHarpRiver {
			p0 := pitchInRange(chd.Tones[0]+shift, 55, 72)
			p1 := pitchInRange(chd.Tones[1]+shift, 58, 74)
			p2 := pitchInRange(chd.Tones[2]+shift, 60, 78)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx, p0, 26, 106, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.125, p1, 24, 102, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.375, p2, 24, 106, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.5, pitchInRange(chd.Tones[0]+shift, 48, 66), 24, 100, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.625, p1, 24, 102, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.875, p2, 26, 106, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 55, 69), 26, 94)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 55, 71), 26, 96)
		}

		// Spawn beat-locked Chorus harmony birds ONLY in Level 9 (handled above).
		if s.hasChorus() {
			if s.birdRestBars > 0 {
				s.birdRestBars--
				if s.birdRestBars == 0 {
					s.birdRunBars = 4
				}
			} else if s.birdRunBars > 0 {
				s.spawnMeasureChorus(bx, chd, mv, barInSec, shift, barStyle)
				s.birdRunBars--
				if s.birdRunBars == 0 {
					s.birdRestBars = 1
				}
			}
		}
	}

	// Advance lookahead flourish and measure-style countdowns without disturbing live mix/UI state.
	if s.schedFlourishMode != l8BreakNone {
		s.schedFlourishBars--
		if s.schedFlourishBars <= 0 {
			s.schedFlourishMode = l8BreakNone
		}
	}
	if s.schedStyle != l8StyleNormal {
		s.schedStyleBars--
		if s.schedStyleBars <= 0 {
			s.schedStyle = l8StyleNormal
		}
	}
}

func (g *game) syncL8PlayerVolume() {
	if g.l8Player == nil {
		return
	}
	vol := 1.0
	if g.sound != nil {
		if g.sound.isMuted() {
			vol = 0
		} else {
			vol = g.sound.masterVolume()
		}
	}
	g.l8Player.SetVolume(vol)
}

func (g *game) ensureL8Ensemble() {
	var sf *meltysynth.SoundFont
	if g.sound != nil && g.sound.quartet != nil && g.sound.quartet.sf != nil {
		sf = g.sound.quartet.sf
	} else if g.cachedSF2 != nil {
		sf = g.cachedSF2
	} else if raw := getQuartetSF2Bytes(); len(raw) > 0 {
		if parsed, err := meltysynth.NewSoundFont(bytes.NewReader(raw)); err == nil {
			sf = parsed
			g.cachedSF2 = parsed
		}
	}
	if g.l8Ensemble != nil {
		if sf != nil && !g.l8Ensemble.HasSoundFont() {
			g.l8Ensemble.SetSoundFont(sf)
		}
		return
	}
	// Allow creating the ensemble with sf == nil for pure-Go DSP Level 8.
	g.l8Ensemble = chamber.NewEnsemble(sf, g.controls().isMobile())
	if g.sound != nil && g.sound.ctx != nil {
		if p, err := g.sound.ctx.NewPlayer(g.l8Ensemble); err == nil {
			if g.controls().isMobile() {
				p.SetBufferSize(220 * time.Millisecond)
			} else {
				p.SetBufferSize(140 * time.Millisecond)
			}
			g.l8Player = p
			g.l8Ensemble.SetAudioClocked(true)
			g.syncL8PlayerVolume()
			p.Play()
		}
	}
}

func (g *game) startL8Audio(gain float64) {
	g.ensureL8Ensemble()
	if g.l8Ensemble != nil {
		g.l8Ensemble.HardStopAll()
		g.l8Ensemble.ResetAllVolumes()
		g.l8Ensemble.SetMasterGain(gain)
	}
	g.syncL8PlayerVolume()
	if g.l8Player != nil && !g.l8Player.IsPlaying() {
		g.l8Player.Play()
	}
}

func (g *game) stopL8Audio() {
	if g.l8Ensemble != nil {
		g.l8Ensemble.HardStopAll()
	}
	if g.l8Player != nil {
		g.l8Player.Pause()
	}
}

// ---------- game lifecycle hooks for Level 8 ----------
