package main

import (
	"bytes"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sinshu/go-meltysynth/meltysynth"
	"image/color"
	"math"
	"math/rand"
	"modern-donkey/chamber"
	"strings"
	"time"
)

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
			if p.level >= 8 && p.level <= 10 {
				lv = p.level
			} else {
				lv = 8
			}
		}
		add("sign:"+p.text, trophy{caption: "SIGN: \u201c" + p.text + "\u201d", voiceKey: signVoiceKey(p.text), category: 0, level: lv, draw: func(g *game) *ebiten.Image { return g.signBoardImage(p) }})
	}
	for _, p := range g.run.nature {
		p := p
		lv := spriteLevel(p.spriteName, g.level)
		if p.fromL8 {
			if p.level >= 8 && p.level <= 10 {
				lv = p.level
			} else {
				lv = 8
			}
		}
		add(p.spriteName, trophy{caption: stickerDisplayName(p.spriteName), voiceKey: p.spriteName, category: 1, level: lv, draw: func(g *game) *ebiten.Image { return g.propImage(p.spriteName) }})
	}
	for _, p := range g.run.objects {
		p := p
		lv := spriteLevel(p.spriteName, g.level)
		if p.fromL8 {
			if p.level >= 8 && p.level <= 10 {
				lv = p.level
			} else {
				lv = 8
			}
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
				if j == i || j == i-1 {
					continue
				}
				candCat := trophies[order[j]].category
				curCat := trophies[order[i]].category
				if candCat == prevCat {
					continue
				}
				// Do not create a clash at j's slot if moving backward.
				if j < i && ((j > 0 && curCat == trophies[order[j-1]].category) || curCat == trophies[order[j+1]].category) {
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
	if g.exportModalOpen {
		g.updateExportModal()
		return
	}
	if g.exportBusy {
		return
	}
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
			g.openExportModal()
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
	shift := posMod(offset, drawW)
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

func drawLevel8TrophyBackdrop(screen *ebiten.Image, assets *gameAssets, level int, t float64, alpha float32) {
	if assets == nil {
		return
	}
	sky, far, mid, ground := assets.composerBackdrop(level)
	if sky != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.ColorScale.Scale(0.42, 0.40, 0.44, alpha)
		screen.DrawImage(sky, op)
	}
	if far != nil {
		drawTiledScaledAlpha(screen, far, t*14, 104, 1.42, 0, 0, 0.36*alpha)
	}
	if mid != nil {
		drawTiledAlpha(screen, mid, t*28, 388, 0, 0, 0.34*alpha)
	}
	if ground != nil {
		drawTiledAlpha(screen, ground, t*46, 562, 0, 0, 0.36*alpha)
	}
}

type trophySignLayout struct {
	dancers   []int       // non-sign trophy indices in order's mixed sequence
	heldSign  map[int]int // sticker dancer trophyIdx -> sign trophyIdx held aloft
	wallSigns []int       // leftover sign trophy indices when len(signs) > sticker holders
}

// buildTrophySignLayout removes solo signs from the dancing floor, pairs them
// evenly with sticker holders (nature/objects/gold), and puts any surplus signs
// on the back gallery wall.
func buildTrophySignLayout(trophies []trophy, order []int) trophySignLayout {
	layout := trophySignLayout{heldSign: make(map[int]int)}
	var signs []int
	var stickerDancers []int
	for _, idx := range order {
		if idx < 0 || idx >= len(trophies) {
			continue
		}
		cat := trophies[idx].category
		if cat == 0 {
			signs = append(signs, idx)
			continue
		}
		layout.dancers = append(layout.dancers, idx)
		if cat >= 1 && cat <= 3 {
			stickerDancers = append(stickerDancers, idx)
		}
	}
	if len(signs) == 0 {
		return layout
	}
	if len(stickerDancers) == 0 {
		layout.wallSigns = append(layout.wallSigns, signs...)
		return layout
	}
	if len(signs) <= len(stickerDancers) {
		for k, sIdx := range signs {
			carrier := stickerDancers[(k*len(stickerDancers))/len(signs)]
			layout.heldSign[carrier] = sIdx
		}
		return layout
	}
	for k, cIdx := range stickerDancers {
		layout.heldSign[cIdx] = signs[k]
	}
	layout.wallSigns = append(layout.wallSigns, signs[len(stickerDancers):]...)
	return layout
}

// drawHeldSignPole draws a wooden picket stick rising behind the dancing sticker
// and returns the anchor point (topX, topY) where the miniature sign mounts.
func drawHeldSignPole(screen *ebiten.Image, footX, footY, dancerH, rollZ, scaleY float64, alpha float32) (topX, topY float64) {
	ux, uy := math.Sin(rollZ), -math.Cos(rollZ)
	r0 := dancerH * 0.62 * scaleY
	r1 := dancerH * 1.14 * scaleY
	x0, y0 := float32(footX+ux*r0), float32(footY+uy*r0)
	x1, y1 := float32(footX+ux*r1), float32(footY+uy*r1)
	vector.StrokeLine(screen, x0, y0, x1, y1, 5.4, straightRGBA(44, 30, 18, uint8(230*alpha)), true)
	vector.StrokeLine(screen, x0, y0, x1, y1, 2.8, straightRGBA(186, 146, 94, uint8(245*alpha)), true)
	return float64(x1), float64(y1)
}

// drawHeldMiniSign renders a compact sign board anchored at its bottom center on
// top of a sticker's picket stick, keeping yaw damped so text stays legible.
func drawHeldMiniSign(screen, signImg *ebiten.Image, anchorX, anchorY, maxW, maxH, rollZ, yawY float64, alpha float32) {
	if signImg == nil {
		return
	}
	b := signImg.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	s := math.Min(maxW/w, maxH/h)
	hw := w * s * 0.5
	fullH := h * s
	dYaw := yawY * 0.30
	if dYaw > 0.45 {
		dYaw = 0.45
	} else if dYaw < -0.45 {
		dYaw = -0.45
	}
	sway := rollZ * 1.12
	ca, sa := math.Cos(dYaw), math.Sin(dYaw)
	cr, sr := math.Cos(sway), math.Sin(sway)
	corner := func(sideX, normY float64) (float64, float64) {
		z := sideX * sa * hw
		p := trophyPerspF / (trophyPerspF + z)
		lx := sideX * ca * hw * p
		ly := normY * fullH * p
		return anchorX + lx*cr - ly*sr, anchorY + lx*sr + ly*cr
	}
	lx0, ly0 := corner(-1, -1)
	rx0, ry0 := corner(1, -1)
	rx1, ry1 := corner(1, 0)
	lx1, ly1 := corner(-1, 0)
	mk := func(x, y float64, sx, sy float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: float32(x), DstY: float32(y), SrcX: sx, SrcY: sy, ColorR: alpha, ColorG: alpha, ColorB: alpha, ColorA: alpha}
	}
	x0, y0 := float32(b.Min.X), float32(b.Min.Y)
	x1, y1 := float32(b.Max.X), float32(b.Max.Y)
	vs := []ebiten.Vertex{mk(lx0, ly0, x0, y0), mk(rx0, ry0, x1, y0), mk(rx1, ry1, x1, y1), mk(lx1, ly1, x0, y1)}
	is := []uint16{0, 1, 2, 0, 2, 3}
	screen.DrawTriangles(vs, is, signImg, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
}

// drawWallMountedSigns mounts overflow signs neatly onto a back gallery wall
// panel behind the dancing trophy crowd.
func drawWallMountedSigns(screen *ebiten.Image, g *game, wallSigns []int, x0, y0, w, h float64, alpha float32) {
	if len(wallSigns) == 0 || w <= 0 || h <= 0 {
		return
	}
	wx, wy, ww, wh := float32(x0), float32(y0), float32(w), float32(h)
	// Subtle dark wood-paneled gallery wall + top picture rail & lower molding rail.
	vector.DrawFilledRect(screen, wx, wy, ww, wh, straightRGBA(24, 22, 26, uint8(198*alpha)), false)
	vector.DrawFilledRect(screen, wx, wy, ww, 5, straightRGBA(92, 72, 46, uint8(230*alpha)), false)
	vector.DrawFilledRect(screen, wx, wy+5, ww, 2, straightRGBA(186, 152, 92, uint8(180*alpha)), false)
	vector.DrawFilledRect(screen, wx, wy+wh-6, ww, 6, straightRGBA(66, 52, 34, uint8(230*alpha)), false)
	vector.DrawFilledRect(screen, wx, wy+wh-7, ww, 1.5, straightRGBA(158, 128, 76, uint8(170*alpha)), false)

	n := len(wallSigns)
	padX, padY := 18.0, 14.0
	innerW, innerH := w-padX*2, h-padY*2
	if innerW <= 0 || innerH <= 0 {
		return
	}
	// Choose row count that keeps wide sign boards readable across the wall.
	bestRows := 1
	bestArea := -1.0
	for rows := 1; rows <= n; rows++ {
		cols := (n + rows - 1) / rows
		cw := innerW / float64(cols)
		ch := innerH / float64(rows)
		scale := math.Min(cw*0.92/180.0, ch*0.88/72.0)
		if scale > bestArea {
			bestArea = scale
			bestRows = rows
		}
	}
	cols := (n + bestRows - 1) / bestRows
	cellW := innerW / float64(cols)
	cellH := innerH / float64(bestRows)
	for k, sIdx := range wallSigns {
		if sIdx < 0 || sIdx >= len(g.trophies) {
			continue
		}
		img := g.trophies[sIdx].draw(g)
		if img == nil {
			continue
		}
		b := img.Bounds()
		iw, ih := float64(b.Dx()), float64(b.Dy())
		if iw <= 0 || ih <= 0 {
			continue
		}
		r, c := k/cols, k%cols
		rowStart := r * cols
		rowCount := cols
		if rowStart+rowCount > n {
			rowCount = n - rowStart
		}
		rowOffsetX := (innerW - float64(rowCount)*cellW) * 0.5
		cx := x0 + padX + rowOffsetX + cellW*(float64(c)+0.5)
		cy := y0 + padY + cellH*(float64(r)+0.5)
		sc := math.Min((cellW*0.88)/iw, (cellH*0.80)/ih)
		tilt := math.Sin(float64(sIdx*17+k*31)) * 0.045
		// Drop shadow on the gallery wall behind the mounted sign.
		sw, sh := float32(iw*sc), float32(ih*sc)
		vector.DrawFilledRect(screen, float32(cx)-sw*0.5+3, float32(cy)-sh*0.5+4, sw, sh, straightRGBA(0, 0, 0, uint8(96*alpha)), false)
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-iw*0.5, -ih*0.5)
		op.GeoM.Scale(sc, sc)
		op.GeoM.Rotate(tilt)
		op.GeoM.Translate(cx, cy)
		op.ColorScale.ScaleAlpha(0.88 * alpha)
		screen.DrawImage(img, op)
		// Tiny antique brass nail/pin dot at top-center.
		nailY := float32(cy - ih*sc*0.44)
		vector.DrawFilledCircle(screen, float32(cx)+1, nailY+1, 2.2, straightRGBA(24, 18, 12, uint8(200*alpha)), true)
		vector.DrawFilledCircle(screen, float32(cx), nailY, 1.9, straightRGBA(232, 198, 112, uint8(235*alpha)), true)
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
		if g.level >= 8 || len(g.l8Composition.Events) > 0 {
			drawLevel8TrophyBackdrop(screen, g.assets, g.level, t, 0.85)
		}
		drawCenteredText(screen, titleFace, "TROPHY ROOM", worldW/2, 54, roosterYellow)
		n := len(g.trophies)
		if n == 0 {
			msg := "No trophies this time... the goats send their regards."
			if len(g.l8Composition.Events) > 0 {
				msg = "PLAYING YOUR COMPOSITION"
			}
			drawCenteredText(screen, subFace, msg, worldW/2, 340, creamColor)
		} else {
			order := g.paradeOrder()
			layout := buildTrophySignLayout(g.trophies, order)
			stageY0, stageH := 104.0, 480.0
			if len(layout.wallSigns) > 0 {
				if len(layout.dancers) == 0 {
					drawWallMountedSigns(screen, g, layout.wallSigns, 46, 104, 1188, 460, 1)
				} else {
					drawWallMountedSigns(screen, g, layout.wallSigns, 46, 92, 1188, 156, 1)
					stageY0, stageH = 258.0, 326.0
				}
			}
			if len(layout.dancers) > 0 {
				cols, _, cell := packGrid(len(layout.dancers), 1180, stageH)
				usedW := float64(cols) * cell
				for pos, idx := range layout.dancers {
					tr := g.trophies[idx]
					c, r := pos%cols, pos/cols
					cx := 50 + (1180-usedW)/2 + cell*(float64(c)+0.5)
					cellTop := stageY0 + cell*float64(r)
					pose := trophyDancePose(g.trophyBeatPos, (c+r)%2, g.trophyBassPos, g.trophyMelodyEnv, g.trophyChoirEnv)
					if signIdx, ok := layout.heldSign[idx]; ok {
						dancerH := cell * 0.56
						footX := cx + pose.stepX*0.32
						footY := cellTop + cell*0.92 - pose.liftY*0.36
						topX, topY := drawHeldSignPole(screen, footX, footY, dancerH, pose.rollZ*0.65, pose.scaleY, 1)
						drawImage3DDance(screen, tr.draw(g), footX, footY, dancerH, pose.yawY, pose.rollZ*0.65, pose.scaleX, pose.scaleY, 1, tr.gold)
						maxSignW := math.Min(132, cell*0.88)
						maxSignH := cell * 0.30
						sway := pose.rollZ*0.65 + 0.03*math.Sin(t*5.0+float64(pos)*1.4)
						drawHeldMiniSign(screen, g.trophies[signIdx].draw(g), topX, topY, maxSignW, maxSignH, sway, pose.yawY, 1)
					} else {
						footY := cellTop + cell*0.90 - pose.liftY*0.42
						drawImage3DDance(screen, tr.draw(g), cx+pose.stepX*0.35, footY, cell*0.78, pose.yawY, pose.rollZ*0.65, pose.scaleX, pose.scaleY, 1, tr.gold)
					}
				}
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

	// Levels 8-10 trophies use their matching Music Sheet World parallax; Levels 1-7 keep their B&W backdrop.
	if g.assets != nil && tr.level >= 8 {
		drawLevel8TrophyBackdrop(screen, g.assets, tr.level, t, alpha)
	} else if g.assets != nil && tr.level >= 1 {
		lvIdx := (tr.level - 1) % 7
		var bgImg *ebiten.Image
		if lvIdx < len(g.assets.themes) {
			if g.assets.themes[lvIdx].sky == nil {
				g.assets.themes[lvIdx].sky = loadEmbeddedPNG(levelThemePaths[lvIdx])
			}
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
	// Signs are carried aloft on picket sticks by dancing stickers instead of marching solo.
	if len(g.trophies) > 1 {
		danceT := vt
		order := g.paradeOrder()
		layout := buildTrophySignLayout(g.trophies, order)
		paradeList := layout.dancers
		paradeH := 92.0
		if len(paradeList) == 0 {
			paradeList = layout.wallSigns
			paradeH = 60.0
		}
		paradeFloorY := float64(floorY) - 8
		spanW := float64(len(paradeList))*165.0 + worldW
		for slot, idx := range paradeList {
			dt := g.trophies[idx]
			px := posMod(float64(slot)*165.0-danceT*58.0+g.trophyParadeOffset, spanW) - 120.0
			if px < -90 || px > worldW+90 {
				continue
			}
			pose := trophyDancePose(g.trophyBeatPos, slot, g.trophyBassPos, g.trophyMelodyEnv, g.trophyChoirEnv)
			shadowRX := float32(34.0 / (1.0 + pose.liftY*0.015))
			shadowA := uint8(float32(105.0/(1.0+pose.liftY*0.02)) * alpha)
			fillEllipse(screen, float32(px+pose.stepX), float32(paradeFloorY), shadowRX, 7, straightRGBA(0, 0, 0, shadowA))
			footX := px + pose.stepX
			footY := paradeFloorY - pose.liftY
			if signIdx, ok := layout.heldSign[idx]; ok {
				topX, topY := drawHeldSignPole(screen, footX, footY, paradeH, pose.rollZ, pose.scaleY, 0.68*alpha)
				drawImage3DDance(screen, dt.draw(g), footX, footY, paradeH, pose.yawY, pose.rollZ, pose.scaleX, pose.scaleY, 0.64*alpha, dt.gold)
				sway := pose.rollZ + 0.04*math.Sin(t*5.5+float64(slot)*1.7)
				drawHeldMiniSign(screen, g.trophies[signIdx].draw(g), topX, topY, 92, 42, sway, pose.yawY, 0.68*alpha)
			} else {
				drawImage3DDance(screen, dt.draw(g), footX, footY, paradeH, pose.yawY, pose.rollZ, pose.scaleX, pose.scaleY, 0.64*alpha, dt.gold)
			}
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
		msg = "SAVING .MP3 — PLEASE WAIT" + dots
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
	if g.hasExportableMusic() {
		expLbl := "EXPORT .MP3"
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

func (g *game) getSoundFont() (*meltysynth.SoundFont, error) {
	if g.cachedSF2 != nil {
		return g.cachedSF2, nil
	}
	if g.sound != nil && g.sound.quartet != nil && g.sound.quartet.sf != nil {
		g.cachedSF2 = g.sound.quartet.sf
		return g.cachedSF2, nil
	}
	raw := getQuartetSF2Bytes()
	if len(raw) == 0 {
		return nil, fmt.Errorf("soundfont not loaded yet")
	}
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	g.cachedSF2 = sf
	return sf, nil
}

func (g *game) levelCompEvents(idx int) []chamber.RecordedEvent {
	if idx < 0 || idx >= len(g.levelComps) {
		return nil
	}
	if len(g.levelComps[idx].Events) > 0 {
		return g.levelComps[idx].Events
	}
	// Legacy fallback: if all 4 per-level buffers are empty but l8Composition has events, expose under LV 10.
	if idx == 3 && len(g.l8Composition.Events) > 0 {
		anyPerLevel := false
		for i := 0; i < 4; i++ {
			if len(g.levelComps[i].Events) > 0 {
				anyPerLevel = true
				break
			}
		}
		if !anyPerLevel {
			return g.l8Composition.Events
		}
	}
	return nil
}

func (g *game) levelCompTotalTicks(idx int) int {
	if idx < 0 || idx >= len(g.levelComps) {
		return 0
	}
	if len(g.levelComps[idx].Events) > 0 {
		t := g.levelComps[idx].TotalTicks
		for _, ev := range g.levelComps[idx].Events {
			if ev.Tick+ev.DurTicks > t {
				t = ev.Tick + ev.DurTicks
			}
		}
		return t
	}
	if idx == 3 && len(g.l8Composition.Events) > 0 {
		anyPerLevel := false
		for i := 0; i < 4; i++ {
			if len(g.levelComps[i].Events) > 0 {
				anyPerLevel = true
				break
			}
		}
		if !anyPerLevel {
			return g.l8Composition.TotalTicks
		}
	}
	return 0
}

func (g *game) hasExportableMusic() bool {
	for i := 0; i < 4; i++ {
		if len(g.levelCompEvents(i)) > 0 {
			return true
		}
	}
	return false
}

func (g *game) openExportModal() {
	g.exportModalOpen = true
	g.exportStatus = ""
	g.exportProgress = 0
	for i := 0; i < 4; i++ {
		g.exportSel[i] = len(g.levelCompEvents(i)) > 0
	}
}

func (g *game) buildCombinedExportComp() chamber.Composition {
	var combined chamber.Composition
	var names []string
	cursor := 0
	levelLabels := [4]string{"LV7", "LV8", "LV9", "LV10"}
	for i := 0; i < 4; i++ {
		if !g.exportSel[i] {
			continue
		}
		evs := g.levelCompEvents(i)
		if len(evs) == 0 {
			continue
		}
		if len(names) > 0 {
			cursor += 60 // 1.0s breath gap between stitched levels
		}
		names = append(names, levelLabels[i])
		minTick := evs[0].Tick
		for _, ev := range evs[1:] {
			if ev.Tick < minTick {
				minTick = ev.Tick
			}
		}
		if minTick < 0 {
			minTick = 0
		}
		maxLocal := 0
		for _, ev := range evs {
			rel := ev.Tick - minTick
			if rel < 0 {
				rel = 0
			}
			combined.Events = append(combined.Events, chamber.RecordedEvent{
				Tick:     cursor + rel,
				Inst:     ev.Inst,
				Midi:     ev.Midi,
				Vel:      ev.Vel,
				DurTicks: ev.DurTicks,
				Slurred:  ev.Slurred,
			})
			if rel+ev.DurTicks > maxLocal {
				maxLocal = rel + ev.DurTicks
			}
		}
		if tt := g.levelCompTotalTicks(i) - minTick; tt > maxLocal {
			maxLocal = tt
		}
		cursor += maxLocal
	}
	combined.TotalTicks = cursor
	if len(names) == 0 {
		combined.Title = "Donkey Suite"
	} else {
		combined.Title = "Donkey Suite (" + strings.Join(names, "+") + ")"
	}
	return combined
}

func (g *game) startSelectedCompositionExport() {
	if g.exportBusy {
		return
	}
	comp := g.buildCombinedExportComp()
	if len(comp.Events) == 0 {
		g.exportStatus = "SELECT AT LEAST ONE RECORDED LEVEL"
		g.exportStatusTicks = 240
		return
	}
	// Check if any selected event requires SF2 (pure-Go DSP levels export without SF2!).
	needsSF2 := false
	for _, ev := range comp.Events {
		if int(ev.Inst) < int(chamber.InstIslandBass) {
			needsSF2 = true
			break
		}
	}
	if needsSF2 && len(getQuartetSF2Bytes()) == 0 {
		prioritizePack("sf2")
		g.exportStatus = "LOADING SOUNDFONT — TRY AGAIN IN A MOMENT"
		g.exportStatusTicks = 240
		return
	}
	g.exportComp = comp
	g.exportBusy = true
	g.exportPrepTicks = 2
	g.exportProgress = 0
	g.exportPhase = "PREPARING .MP3 EXPORT..."
	g.exportWorker = nil
	g.exportSpinnerTicks = 0
	g.exportSuccessTicks = 0
	g.exportStatus = "SAVING .MP3 — PLEASE WAIT..."
	g.exportStatusTicks = 600
	g.exportPausedAudio = false
	if g.l8Player != nil && g.l8Player.IsPlaying() {
		g.l8Player.Pause()
		g.exportPausedAudio = true
	}
}

func (g *game) updateExportModal() {
	if g.exportBusy {
		return
	}
	// Keyboard shortcuts: 7/8/9/0 toggle LV 7..10; Enter exports; Esc cancels with no save.
	keys := [4]ebiten.Key{ebiten.Key7, ebiten.Key8, ebiten.Key9, ebiten.Key0}
	for i, k := range keys {
		if inpututil.IsKeyJustPressed(k) && len(g.levelCompEvents(i)) > 0 {
			g.exportSel[i] = !g.exportSel[i]
			g.exportStatus = ""
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.exportModalOpen = false
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		g.startSelectedCompositionExport()
		return
	}
	const (
		bw = float32(640)
		bh = float32(436)
	)
	bx := float32(worldW/2) - bw/2
	by := float32(worldH/2) - bh/2
	check := func(x, y int) bool {
		fx, fy := float32(x), float32(y)
		// 4 level checkbox rows
		for i := 0; i < 4; i++ {
			ry := by + 84 + float32(i)*50
			if fx >= bx+36 && fx <= bx+bw-36 && fy >= ry && fy <= ry+42 {
				if len(g.levelCompEvents(i)) > 0 {
					g.exportSel[i] = !g.exportSel[i]
					g.exportStatus = ""
				}
				return true
			}
		}
		// Bottom buttons: EXPORT .MP3 (left) & CANCEL/CLOSE (right)
		btnY := by + bh - 68
		if fy >= btnY && fy <= btnY+46 {
			if fx >= bx+64 && fx <= bx+304 {
				g.startSelectedCompositionExport()
				return true
			}
			if fx >= bx+336 && fx <= bx+576 {
				g.exportModalOpen = false
				return true
			}
		}
		return false
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if check(ebiten.TouchPosition(id)) {
			return
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		check(ebiten.CursorPosition())
	}
}

func (g *game) triggerCompositionExport() {
	if g.exportBusy {
		return
	}
	if len(g.l8Composition.Events) == 0 || len(getQuartetSF2Bytes()) == 0 {
		g.exportStatus = "NO COMPOSITION TO EXPORT"
		g.exportStatusTicks = 240
		return
	}
	// Deep-copy composition events so incremental rendering never races live replay.
	eventsCopy := make([]chamber.RecordedEvent, len(g.l8Composition.Events))
	copy(eventsCopy, g.l8Composition.Events)
	g.exportComp = chamber.Composition{
		Title:      g.l8Composition.Title,
		TotalTicks: g.l8Composition.TotalTicks,
		Events:     eventsCopy,
	}
	g.exportBusy = true
	g.exportPrepTicks = 2 // let Ebiten paint the processing dialog before parsing SF2 or rendering
	g.exportProgress = 0
	g.exportPhase = "PREPARING .MP3 EXPORT..."
	g.exportWorker = nil
	g.exportSpinnerTicks = 0
	g.exportSuccessTicks = 0
	g.exportStatus = "SAVING .MP3 — PLEASE WAIT..."
	g.exportStatusTicks = 600
	g.exportPausedAudio = false
	if g.l8Player != nil && g.l8Player.IsPlaying() {
		g.l8Player.Pause()
		g.exportPausedAudio = true
	}
}

func (g *game) pollCompositionExport() {
	if g.exportSuccessTicks > 0 {
		g.exportSuccessTicks--
	}
	if !g.exportBusy {
		return
	}
	g.exportSpinnerTicks++
	if g.exportPrepTicks > 0 {
		g.exportPrepTicks--
		return
	}
	if g.exportWorker == nil {
		needsSF2 := false
		for _, ev := range g.exportComp.Events {
			if int(ev.Inst) < int(chamber.InstIslandBass) {
				needsSF2 = true
				break
			}
		}
		var sf *meltysynth.SoundFont
		if needsSF2 {
			var err error
			sf, err = g.getSoundFont()
			if err != nil {
				g.exportBusy = false
				if g.exportPausedAudio && g.l8Player != nil {
					g.l8Player.Play()
				}
				g.exportPausedAudio = false
				g.exportStatus = "SAVE FAILED: " + err.Error()
				g.exportStatusTicks = 360
				return
			}
		}
		g.exportWorker = chamber.NewMP3Exporter(sf, g.exportComp)
		g.exportPhase = "ENCODING STEREO .MP3..."
		return
	}
	done := g.exportWorker.Step(14 * time.Millisecond)
	g.exportProgress = g.exportWorker.Progress()
	g.exportStatus = fmt.Sprintf("SAVING .MP3 — %d%%", int(math.Round(g.exportProgress*100)))
	if !done {
		return
	}
	data := g.exportWorker.Bytes()
	g.exportBusy = false
	g.exportWorker = nil
	g.exportProgress = 1.0
	if g.exportPausedAudio && g.l8Player != nil {
		g.l8Player.Play()
	}
	g.exportPausedAudio = false
	msg, err := exportCompositionMP3(data)
	if err != nil {
		g.exportStatus = "SAVE FAILED: " + err.Error()
		g.exportStatusTicks = 360
		return
	}
	g.exportStatus = msg
	g.exportStatusTicks = 600
	g.exportSuccessTicks = 180
}

func (g *game) drawExportModal(screen *ebiten.Image) {
	if !g.exportModalOpen {
		g.drawExportProcessingModal(screen)
		return
	}
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(10, 14, 18, 192), false)
	const (
		bw = float32(640)
		bh = float32(436)
	)
	bx := float32(worldW/2) - bw/2
	by := float32(worldH/2) - bh/2
	vector.DrawFilledRect(screen, bx-4, by-4, bw+8, bh+8, straightRGBA(218, 182, 92, 245), false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, straightRGBA(34, 24, 18, 250), false)
	vector.StrokeRect(screen, bx+2, by+2, bw-4, bh-4, 1.5, straightRGBA(146, 112, 54, 215), false)

	var titleF, hudF *text.GoTextFace
	if g.fonts != nil {
		titleF = g.fonts.subtitle
		hudF = g.fonts.hudLabel
	}
	drawCenteredText(screen, titleF, "SAVE .MP3 — WHICH LEVEL?", worldW/2, float64(by)+40, roosterYellow)
	drawCenteredText(screen, hudF, "COMBINES CHECKED LEVELS INTO ONE STEREO .MP3", worldW/2, float64(by)+66, creamColor)

	labels := [4]string{
		"LV 7  ·  CLASSIC QUARTET",
		"LV 8  ·  SUNLIT TROPICAL",
		"LV 9  ·  COSMIC MOOG",
		"LV 10 ·  GRAND SYMPHONY",
	}
	anySel := false
	estTicks := 0
	for i := 0; i < 4; i++ {
		ry := by + 84 + float32(i)*50
		hasData := len(g.levelCompEvents(i)) > 0
		sel := g.exportSel[i] && hasData
		if sel {
			if anySel {
				estTicks += 60
			}
			anySel = true
			estTicks += g.levelCompTotalTicks(i)
		}
		rowBg := straightRGBA(26, 20, 16, 225)
		rowBd := straightRGBA(98, 82, 58, 180)
		fg := color.Color(straightRGBA(146, 136, 124, 200))
		if sel {
			rowBg = straightRGBA(36, 72, 62, 244)
			rowBd = straightRGBA(136, 236, 214, 240)
			fg = color.White
		} else if hasData {
			rowBg = straightRGBA(44, 34, 26, 238)
			rowBd = straightRGBA(198, 162, 86, 220)
			fg = creamColor
		}
		vector.DrawFilledRect(screen, bx+36, ry, bw-72, 42, rowBg, false)
		vector.StrokeRect(screen, bx+36, ry, bw-72, 42, 1.8, rowBd, false)
		mark := "[ ]"
		if sel {
			mark = "[X]"
		} else if !hasData {
			mark = "[-]"
		}
		drawCenteredText(screen, hudF, mark, float64(bx+68), float64(ry+21), fg)
		drawCenteredText(screen, hudF, labels[i], float64(bx+256), float64(ry+21), fg)
		durTxt := "NOT RECORDED"
		if hasData {
			sec := g.levelCompTotalTicks(i) / 60
			durTxt = fmt.Sprintf("%d:%02d", sec/60, sec%60)
		}
		drawCenteredText(screen, hudF, durTxt, float64(bx+bw-106), float64(ry+21), fg)
	}

	// Embedded progress / status band inside the dialog
	midY := by + 306
	if g.exportBusy {
		scx := bx + 112
		scy := midY + 4
		for i := 0; i < 8; i++ {
			ang := float64(g.exportSpinnerTicks)*0.16 + float64(i)*math.Pi/4.0
			a := uint8(60 + (i*190)/7)
			drawFillCircleFast(screen, scx+float32(math.Cos(ang))*10, scy+float32(math.Sin(ang))*10, 2.8, straightRGBA(255, 232, 138, a))
		}
		drawCenteredText(screen, hudF, g.exportPhase, worldW/2+12, float64(scy), color.White)
		prog := math.Max(0, math.Min(1, g.exportProgress))
		barW, barH := float32(480), float32(20)
		barX, barY := float32(worldW/2)-barW/2, midY+22
		vector.DrawFilledRect(screen, barX, barY, barW, barH, straightRGBA(18, 14, 12, 240), false)
		if fw := barW * float32(prog); fw > 1 {
			vector.DrawFilledRect(screen, barX+2, barY+2, float32(math.Max(0, float64(fw-4))), barH-4, straightRGBA(236, 192, 68, 250), false)
		}
		vector.StrokeRect(screen, barX, barY, barW, barH, 1.8, straightRGBA(222, 186, 102, 235), false)
		drawShadowedText(screen, hudF, fmt.Sprintf("%d%%", int(math.Round(prog*100))), worldW/2, float64(barY+barH/2-1), color.White)
	} else if g.exportStatus != "" {
		clr := color.Color(roosterYellow)
		if g.exportSuccessTicks > 0 {
			clr = color.RGBA{136, 246, 184, 255}
		}
		drawCenteredText(screen, hudF, g.exportStatus, worldW/2, float64(midY+16), clr)
	} else if anySel {
		sec := estTicks / 60
		drawCenteredText(screen, hudF, fmt.Sprintf("1 COMBINED .MP3  ·  TOTAL %d:%02d", sec/60, sec%60), worldW/2, float64(midY+16), roosterYellow)
	} else {
		drawCenteredText(screen, hudF, "CHECK AT LEAST ONE LEVEL TO EXPORT", worldW/2, float64(midY+16), straightRGBA(226, 152, 132, 240))
	}

	btnY := by + bh - 68
	expBg := color.RGBA{42, 126, 78, 240}
	if g.exportBusy || !anySel {
		expBg = color.RGBA{64, 68, 66, 210}
	}
	drawTrophyButton(screen, hudF, bx+64, btnY, 240, 46, "EXPORT .MP3", expBg)
	cancelLbl := "CANCEL"
	cancelBg := color.RGBA{138, 48, 52, 236}
	if g.exportSuccessTicks > 0 {
		cancelLbl = "CLOSE"
		cancelBg = color.RGBA{52, 74, 96, 238}
	}
	if g.exportBusy {
		cancelBg = color.RGBA{64, 60, 60, 190}
	}
	drawTrophyButton(screen, hudF, bx+336, btnY, 240, 46, cancelLbl, cancelBg)
}

func (g *game) drawExportProcessingModal(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(10, 14, 18, 185), false)
	const (
		bw = float32(580)
		bh = float32(224)
	)
	bx := float32(worldW/2) - bw/2
	by := float32(worldH/2) - bh/2
	vector.DrawFilledRect(screen, bx-4, by-4, bw+8, bh+8, straightRGBA(218, 182, 92, 245), false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, straightRGBA(34, 24, 18, 250), false)
	vector.StrokeRect(screen, bx+2, by+2, bw-4, bh-4, 1.5, straightRGBA(146, 112, 54, 215), false)

	var titleF, hudF *text.GoTextFace
	if g.fonts != nil {
		titleF = g.fonts.subtitle
		hudF = g.fonts.hudLabel
	}
	drawCenteredText(screen, titleF, "EXPORTING .MP3", worldW/2, float64(by)+42, roosterYellow)

	// 8-dot golden spinner ring beside phase text
	phase := g.exportPhase
	if phase == "" {
		phase = "ENCODING STEREO .MP3..."
	}
	scx := bx + 112
	scy := by + 92
	for i := 0; i < 8; i++ {
		ang := float64(g.exportSpinnerTicks)*0.16 + float64(i)*math.Pi/4.0
		a := uint8(60 + (i*190)/7)
		px := scx + float32(math.Cos(ang))*12
		py := scy + float32(math.Sin(ang))*12
		drawFillCircleFast(screen, px, py, 3.0, straightRGBA(255, 232, 138, a))
	}
	drawCenteredText(screen, hudF, phase, worldW/2+18, float64(scy), color.White)

	// Progress bar (0%..100%)
	prog := g.exportProgress
	if prog < 0 {
		prog = 0
	} else if prog > 1 {
		prog = 1
	}
	const (
		barW = float32(460)
		barH = float32(24)
	)
	barX := float32(worldW/2) - barW/2
	barY := by + 132
	vector.DrawFilledRect(screen, barX, barY, barW, barH, straightRGBA(18, 14, 12, 240), false)
	fillW := barW * float32(prog)
	if fillW > 1 {
		vector.DrawFilledRect(screen, barX+2, barY+2, float32(math.Max(0, float64(fillW-4))), barH-4, straightRGBA(236, 192, 68, 250), false)
	}
	vector.StrokeRect(screen, barX, barY, barW, barH, 2.0, straightRGBA(222, 186, 102, 235), false)
	pctTxt := fmt.Sprintf("%d%%", int(math.Round(prog*100)))
	drawShadowedText(screen, hudF, pctTxt, worldW/2, float64(barY+barH/2-1), color.White)

	drawCenteredText(screen, hudF, "PLEASE WAIT — BUILDING STEREO MP3", worldW/2, float64(by)+188, creamColor)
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
			if g.hasExportableMusic() && fx >= 752 && fx <= 986 {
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
