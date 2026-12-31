package main

import (
	"image/color"
	"math"
	"math/rand"
	"modern-donkey/chamber"
)

var l8FireworkPalette = []color.RGBA{
	{252, 224, 134, 255}, // warm gold
	{244, 152, 168, 255}, // rose-coral
	{146, 232, 238, 255}, // cyan-teal
	{208, 184, 250, 255}, // lavender-ivory
	{122, 236, 178, 255}, // emerald-mint
	{252, 178, 108, 255}, // electric apricot-gold
}

func (s *level8State) launchFireworks(count int) {
	for i := 0; i < count; i++ {
		clr := l8FireworkPalette[(len(s.fireworks)+i+rand.Intn(len(l8FireworkPalette)))%len(l8FireworkPalette)]
		x := 220.0 + rand.Float64()*920.0
		vy := -(350.0 + rand.Float64()*115.0 + float64(i%3)*22.0)
		apex := 92.0 + rand.Float64()*148.0
		s.fireworks = append(s.fireworks, l8Firework{
			x: x, y: 548.0 + float64(i*10), vx: (rand.Float64() - 0.5) * 60.0, vy: vy, apexY: apex, clr: clr,
		})
	}
}

var l8AuroraParticlePalette = []color.RGBA{
	{72, 224, 194, 255},  // luminous emerald
	{156, 128, 242, 255}, // silk violet
	{126, 226, 246, 255}, // aurora cyan
	{242, 204, 126, 255}, // warm gold
}

func (s *level8State) spawnAuroraFlowBurst(count int) {
	maxParts := 140
	if s.mobile {
		maxParts = 48
	}
	for i := 0; i < count; i++ {
		if len(s.skyParticles) >= maxParts {
			break
		}
		clr := l8AuroraParticlePalette[(i+rand.Intn(len(l8AuroraParticlePalette)))%len(l8AuroraParticlePalette)]
		life := 120 + rand.Intn(100)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x:        80.0 + rand.Float64()*(worldW-80.0),
			y:        66.0 + rand.Float64()*202.0,
			vx:       -(115.0 + rand.Float64()*110.0),
			vy:       (rand.Float64() - 0.5) * 16.0,
			waveAmp:  18.0 + rand.Float64()*18.0,
			waveFreq: 0.032 + rand.Float64()*0.025,
			phase:    rand.Float64() * 2 * math.Pi,
			life:     life, maxLife: life,
			size:    float32(2.0 + rand.Float64()*2.0),
			tailLen: float32(28.0 + rand.Float64()*28.0),
			kind:    l8SkyPartAuroraRibbon,
			clr:     clr,
		})
	}
}

var l8PlantPalette = []color.RGBA{
	{232, 134, 152, 255}, // rose-coral
	{246, 206, 118, 255}, // warm gold
	{122, 222, 206, 255}, // teal-ivory
	{198, 174, 244, 255}, // lavender-cream
}

func (s *level8State) spawnSkyLanterns(count int) {
	for i := 0; i < count; i++ {
		layer := i % 2 // split evenly between Far Cathedral (0) and Midground Hills (1)
		life := 420 + rand.Intn(180)
		x, y, sc := 180.0+rand.Float64()*1000.0, 475.0+rand.Float64()*85.0, 0.90+rand.Float64()*0.35
		if layer == 0 {
			y = 330.0 + rand.Float64()*120.0
			sc = 0.50 + rand.Float64()*0.28
		}
		s.skyLanterns = append(s.skyLanterns, l8SkyLantern{
			x: x, y: y, vy: -(22.0 + rand.Float64()*20.0),
			swayPhase: rand.Float64() * 2 * math.Pi, scale: sc, layer: layer,
			life: life, maxLife: life,
			clr: color.RGBA{252, uint8(192 + rand.Intn(40)), uint8(116 + rand.Intn(36)), 255},
		})
	}
}

func (s *level8State) spawnMidPlants(count int) {
	maxPlants := 12
	if s.mobile {
		maxPlants = 4
	}
	for i := 0; i < count; i++ {
		if len(s.midPlants) >= maxPlants {
			break
		}
		screenX := 220.0 + rand.Float64()*960.0
		life := 540 + rand.Intn(180)
		s.midPlants = append(s.midPlants, l8MidPlant{
			worldX:   s.scrollX*0.42 + screenX,
			baseY:    452.0 + rand.Float64()*94.0,
			maxH:     70.0 + rand.Float64()*66.0,
			curve:    (rand.Float64() - 0.5) * 52.0,
			growProg: 0,
			swayPh:   rand.Float64() * 2 * math.Pi,
			petalClr: l8PlantPalette[(len(s.midPlants)+i+rand.Intn(len(l8PlantPalette)))%len(l8PlantPalette)],
			life:     life,
			maxLife:  life,
		})
	}
}

func (s *level8State) spawnFarMotes(count int, clr color.RGBA) {
	for i := 0; i < count; i++ {
		screenX := 200.0 + rand.Float64()*960.0
		life := 360 + rand.Intn(180)
		s.farMotes = append(s.farMotes, l8FarMote{
			worldX:  s.scrollX*0.18 + screenX,
			y:       240.0 + rand.Float64()*180.0,
			vy:      -(14.0 + rand.Float64()*14.0),
			swayPh:  rand.Float64() * 2 * math.Pi,
			size:    float32(2.2 + rand.Float64()*2.0),
			clr:     clr,
			life:    life,
			maxLife: life,
		})
	}
}

func (s *level8State) updateSkySpectacles() (fwBursts int, spawnedMeteor bool) {
	// Fireworks rockets & weeping-willow bursts
	aliveFW := s.fireworks[:0]
	for i := range s.fireworks {
		fw := &s.fireworks[i]
		if fw.trailLen < len(fw.trailX) {
			fw.trailLen++
		}
		for k := fw.trailLen - 1; k > 0; k-- {
			fw.trailX[k] = fw.trailX[k-1]
			fw.trailY[k] = fw.trailY[k-1]
		}
		fw.trailX[0] = fw.x
		fw.trailY[0] = fw.y
		fw.x += fw.vx * stepSec
		fw.y += fw.vy * stepSec
		fw.vy += 40 * stepSec
		if fw.y <= fw.apexY || fw.vy >= -40 {
			fw.burst = true
			fwBursts++
			s.fwFlashes = append(s.fwFlashes, l8FWFlash{
				x: fw.x, y: fw.y, life: 22, maxLife: 22, maxR: 132, clr: fw.clr,
			})
			fwMaxSparks := 560
			coreCount, outerCount, accentCount := 12, 24, 12
			if s.mobile {
				fwMaxSparks = 160
				coreCount, outerCount, accentCount = 6, 12, 6
			}
			if len(s.fwSparks)+coreCount+outerCount+accentCount <= fwMaxSparks {
				compClr := l8FireworkPalette[(rand.Intn(len(l8FireworkPalette)-1)+1)%len(l8FireworkPalette)]
				if compClr == fw.clr {
					compClr = color.RGBA{255, 240, 176, 255}
				}
				// Ring 0: bright warm-ivory core sparks
				for j := 0; j < coreCount; j++ {
					ang := float64(j)*2*math.Pi/float64(coreCount) + (rand.Float64()-0.5)*0.18
					spd := 55.0 + rand.Float64()*57.0
					life := 36 + rand.Intn(17)
					s.fwSparks = append(s.fwSparks, l8FWSpark{
						x: fw.x, y: fw.y,
						vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 12.0,
						life: life, maxLife: life,
						size: float32(3.4 + rand.Float64()*1.2), clr: color.RGBA{255, 248, 224, 255},
						ring: 0, twinklePh: rand.Float64() * 2 * math.Pi,
					})
				}
				// Ring 1: grand outer chrysanthemum/willow sparks
				for j := 0; j < outerCount; j++ {
					ang := float64(j)*2*math.Pi/float64(outerCount) + (rand.Float64()-0.5)*0.14
					spd := 145.0 + rand.Float64()*110.0
					life := 72 + rand.Intn(37)
					s.fwSparks = append(s.fwSparks, l8FWSpark{
						x: fw.x, y: fw.y,
						vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 22.0,
						life: life, maxLife: life,
						size: float32(3.2 + rand.Float64()*1.6), clr: fw.clr,
						ring: 1, twinklePh: rand.Float64() * 2 * math.Pi,
					})
				}
				// Ring 2: complementary twinkling accent sparks (secondary crackle sub-bursts)
				for j := 0; j < accentCount; j++ {
					ang := float64(j)*2*math.Pi/float64(accentCount) + 0.26 + (rand.Float64()-0.5)*0.20
					spd := 95.0 + rand.Float64()*85.0
					life := 64 + rand.Intn(33)
					s.fwSparks = append(s.fwSparks, l8FWSpark{
						x: fw.x, y: fw.y,
						vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 16.0,
						life: life, maxLife: life,
						size: float32(2.6 + rand.Float64()*1.4), clr: compClr,
						ring: 2, subBurst: !s.mobile && j%3 == 0, twinklePh: rand.Float64() * 2 * math.Pi,
					})
				}
			}
			continue
		}
		aliveFW = append(aliveFW, *fw)
	}
	s.fireworks = aliveFW

	aliveFS := s.fwSparks[:0]
	var subSparks []l8FWSpark
	for i := range s.fwSparks {
		sp := &s.fwSparks[i]
		sp.x += sp.vx * stepSec
		sp.y += sp.vy * stepSec
		sp.vx *= 0.968
		grav := 125.0
		if sp.ring == 1 {
			grav = 148.0
		}
		sp.vy = sp.vy*0.976 + grav*stepSec
		sp.life--
		subLimit := 560
		if s.mobile {
			subLimit = 100
		}
		if sp.subBurst && sp.life == 24 && len(s.fwSparks)+len(subSparks) < subLimit {
			sp.subBurst = false
			s.fwFlashes = append(s.fwFlashes, l8FWFlash{
				x: sp.x, y: sp.y, life: 14, maxLife: 14, maxR: 48, clr: color.RGBA{255, 240, 186, 255},
			})
			for k := 0; k < 6; k++ {
				ang := float64(k)*2*math.Pi/6.0 + rand.Float64()*0.3
				spd := 48.0 + rand.Float64()*47.0
				life := 24 + rand.Intn(13)
				subSparks = append(subSparks, l8FWSpark{
					x: sp.x, y: sp.y,
					vx: math.Cos(ang) * spd, vy: math.Sin(ang) * spd,
					life: life, maxLife: life,
					size: float32(2.0 + rand.Float64()*1.0), clr: color.RGBA{255, 242, 186, 255},
					ring: 2, twinklePh: rand.Float64() * 2 * math.Pi,
				})
			}
		}
		if sp.life > 0 {
			aliveFS = append(aliveFS, *sp)
		}
	}
	s.fwSparks = append(aliveFS, subSparks...)

	aliveFl := s.fwFlashes[:0]
	for i := range s.fwFlashes {
		fl := &s.fwFlashes[i]
		fl.life--
		if fl.life > 0 {
			aliveFl = append(aliveFl, *fl)
		}
	}
	s.fwFlashes = aliveFl

	// Stream flowing sky particles driven by aurora, meteors, space-rock modifiers, and gentle baseline motes.
	skyPartMax := 140
	auroraCadence, starCadence := 2, 3
	if s.mobile {
		skyPartMax = 48
		auroraCadence, starCadence = 4, 6
	}
	auroraLive := s.auroraTicks > 0 || (s.modKind == l8ModTremolo && s.modTicks > 0)
	if auroraLive && s.ticks%auroraCadence == 0 && len(s.skyParticles) < skyPartMax {
		clr := l8AuroraParticlePalette[rand.Intn(len(l8AuroraParticlePalette))]
		life := 130 + rand.Intn(90)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x: worldW + 24, y: 66.0 + rand.Float64()*202.0,
			vx: -(115.0 + rand.Float64()*110.0), vy: (rand.Float64() - 0.5) * 14.0,
			waveAmp: 18.0 + rand.Float64()*18.0, waveFreq: 0.030 + rand.Float64()*0.025,
			phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
			size: float32(2.0 + rand.Float64()*2.0), tailLen: float32(28.0 + rand.Float64()*28.0),
			kind: l8SkyPartAuroraRibbon, clr: clr,
		})
	}
	starLive := s.meteorTicks > 0 || (s.modKind == l8ModShimmer && s.modTicks > 0)
	if starLive && s.ticks%starCadence == 0 && len(s.skyParticles) < skyPartMax {
		clr := color.RGBA{204, 238, 252, 255}
		if rand.Intn(3) == 0 {
			clr = color.RGBA{252, 236, 194, 255}
		}
		life := 95 + rand.Intn(65)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x: worldW + 24, y: 40.0 + rand.Float64()*280.0,
			vx: -(175.0 + rand.Float64()*120.0), vy: 16.0 + rand.Float64()*36.0,
			waveAmp: 6.0 + rand.Float64()*8.0, waveFreq: 0.04,
			phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
			size: float32(1.8 + rand.Float64()*1.6), tailLen: float32(22.0 + rand.Float64()*24.0),
			kind: l8SkyPartStarStream, clr: clr,
		})
	}
	if s.modTicks > 0 && s.ticks%4 == 0 && len(s.skyParticles) < skyPartMax {
		var clr color.RGBA
		kind := l8SkyPartPrismPetal
		switch s.modKind {
		case l8ModEcho:
			clr = color.RGBA{164, 196, 246, 255}
			kind = l8SkyPartAmbientMote
		case l8ModHorizon:
			clr = color.RGBA{244, 196, 148, 255}
		case l8ModKeyShift:
			clr = color.RGBA{226, 148, 196, 255}
		case l8ModHarpRiver:
			clr = color.RGBA{112, 224, 198, 255}
		default:
			kind = -1
		}
		if kind >= 0 {
			life := 140 + rand.Intn(80)
			s.skyParticles = append(s.skyParticles, l8SkyParticle{
				x: worldW + 20, y: 78.0 + rand.Float64()*310.0,
				vx: -(68.0 + rand.Float64()*62.0), vy: (rand.Float64() - 0.5) * 18.0,
				waveAmp: 12.0 + rand.Float64()*14.0, waveFreq: 0.028 + rand.Float64()*0.02,
				phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
				size: float32(2.2 + rand.Float64()*2.0), tailLen: 14,
				kind: kind, clr: clr,
			})
		}
	}
	if s.ticks%14 == 0 && len(s.skyParticles) < skyPartMax {
		life := 200 + rand.Intn(100)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x: worldW + 16, y: 70.0 + rand.Float64()*300.0,
			vx: -(48.0 + rand.Float64()*36.0), vy: (rand.Float64() - 0.5) * 10.0,
			waveAmp: 9.0 + rand.Float64()*9.0, waveFreq: 0.022 + rand.Float64()*0.015,
			phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
			size: float32(1.8 + rand.Float64()*1.4), tailLen: 10,
			kind: l8SkyPartAmbientMote, clr: color.RGBA{252, 236, 196, 255},
		})
	}
	aliveSP := s.skyParticles[:0]
	for i := range s.skyParticles {
		p := &s.skyParticles[i]
		p.phase += p.waveFreq
		p.x += p.vx * stepSec
		p.y += (p.vy + math.Cos(p.phase)*p.waveAmp) * stepSec
		p.life--
		if p.life > 0 && p.x > -90 {
			aliveSP = append(aliveSP, *p)
		}
	}
	s.skyParticles = aliveSP

	if s.auroraTicks > 0 {
		s.auroraTicks--
	}
	if s.sunbeamTicks > 0 {
		s.sunbeamTicks--
	}
	if s.lagoonTicks > 0 {
		s.lagoonTicks--
	}
	if s.pulsarTicks > 0 {
		s.pulsarTicks--
		if s.pulsarTicks%48 == 0 && len(s.pulsars) < 6 {
			clr := color.RGBA{112, 232, 238, 255}
			if len(s.pulsars)%2 == 1 {
				clr = color.RGBA{234, 118, 208, 255}
			}
			s.pulsars = append(s.pulsars, l8PulsarRing{
				x: worldW*0.35 + rand.Float64()*worldW*0.45,
				y: 165.0 + rand.Float64()*220.0,
				rad: 18, maxR: 220 + float32(rand.Intn(80)),
				clr: clr, life: 96, maxLife: 96,
			})
		}
	}
	alivePetals := s.petals[:0]
	for i := range s.petals {
		pt := &s.petals[i]
		pt.swayPh += 0.045
		pt.rot += pt.spin
		pt.x += (pt.vx + math.Sin(pt.swayPh)*22.0) * stepSec
		pt.y += (pt.vy + math.Cos(pt.swayPh*0.8)*10.0) * stepSec
		pt.life--
		if pt.life > 0 && pt.x > -40 && pt.y < worldH+40 {
			alivePetals = append(alivePetals, *pt)
		}
	}
	s.petals = alivePetals

	alivePul := s.pulsars[:0]
	for i := range s.pulsars {
		pr := &s.pulsars[i]
		pr.life--
		prog := 1.0 - float64(pr.life)/float64(pr.maxLife)
		pr.rad = 18 + pr.maxR*float32(prog)
		if pr.life > 0 {
			alivePul = append(alivePul, *pr)
		}
	}
	s.pulsars = alivePul

	if s.meteorTicks > 0 {
		s.meteorTicks--
		if s.meteorTicks%14 == 0 {
			spawnedMeteor = true
			life := 38 + rand.Intn(22)
			s.meteors = append(s.meteors, l8Meteor{
				x:      360.0 + rand.Float64()*940.0,
				y:      -20.0 + rand.Float64()*140.0,
				vx:     -(420.0 + rand.Float64()*180.0),
				vy:     185.0 + rand.Float64()*95.0,
				length: 68.0 + rand.Float64()*62.0,
				life:   life, maxLife: life,
				clr: color.RGBA{226, 246, 255, 255},
			})
		}
	}
	aliveM := s.meteors[:0]
	for i := range s.meteors {
		m := &s.meteors[i]
		m.x += m.vx * stepSec
		m.y += m.vy * stepSec
		m.life--
		if m.life > 0 && m.x > -140 && m.y < 520 {
			aliveM = append(aliveM, *m)
		}
	}
	s.meteors = aliveM

	aliveL := s.skyLanterns[:0]
	for i := range s.skyLanterns {
		l := &s.skyLanterns[i]
		l.swayPhase += 0.032
		drift := 0.06
		if l.layer == 1 {
			drift = 0.14
		}
		l.x += (math.Sin(l.swayPhase)*18.0 + s.scrollVX*drift) * stepSec
		l.y += l.vy * stepSec
		l.life--
		if l.life > 0 && l.y > -40 {
			aliveL = append(aliveL, *l)
		}
	}
	s.skyLanterns = aliveL

	alivePl := s.midPlants[:0]
	for i := range s.midPlants {
		p := &s.midPlants[i]
		if p.growProg < 1.0 {
			p.growProg = math.Min(1.0, p.growProg+0.016)
		}
		p.swayPh += 0.04
		p.life--
		sx := p.worldX - s.scrollX*0.42
		if p.life > 0 && sx > -120 {
			alivePl = append(alivePl, *p)
		}
	}
	s.midPlants = alivePl

	aliveFM := s.farMotes[:0]
	for i := range s.farMotes {
		fm := &s.farMotes[i]
		fm.y += fm.vy * stepSec
		fm.swayPh += 0.045
		fm.life--
		if fm.life > 0 && fm.y > -20 {
			aliveFM = append(aliveFM, *fm)
		}
	}
	s.farMotes = aliveFM
	return fwBursts, spawnedMeteor
}

func (g *game) catchSkyTrigger(st *l8SkyTrigger) {
	s := g.l8
	if s == nil || st == nil || st.caught {
		return
	}
	st.caught = true
	sy := st.y + math.Sin(st.phase)*18
	chd := s.currentChord()
	sh := s.keyShift
	g.score += 25
	switch st.kind {
	case l8SkyFirework:
		s.launchFireworks(4)
		if g.sound != nil {
			g.sound.playEvents([]string{"l8_fw_launch"}, 8)
		}
		clr := color.RGBA{252, 214, 128, 255}
		s.emitImpact(st.x, sy, "SKY FIREWORKS!", clr, clr)
	case l8SkySunbeams:
		s.sunbeamTicks = 8 * 60
		s.spawnFarMotes(8, color.RGBA{252, 224, 148, 255})
		s.queueFlourish(0, chamber.InstSteelPan, pitchInRange(chd.Tones[2]+sh, 64, 81), 54, 42, false, l8SlotViolin)
		s.queueFlourish(12, chamber.InstUkulele, pitchInRange(chd.Tones[1]+sh, 58, 76), 50, 34, false, l8SlotCello)
		clr := color.RGBA{252, 214, 128, 255}
		s.emitImpact(st.x, sy, "SUNBEAMS!", clr, clr)
	case l8SkyPetals:
		palette := [3]color.RGBA{{246, 138, 152, 255}, {252, 186, 108, 255}, {252, 232, 198, 255}}
		cnt := 24
		if s.mobile {
			cnt = 10
		}
		for i := 0; i < cnt && len(s.petals) < 60; i++ {
			life := 240 + rand.Intn(140)
			s.petals = append(s.petals, l8Petal{
				x: worldW * (0.25 + rand.Float64()*0.85), y: -20 + rand.Float64()*140,
				vx: -(65 + rand.Float64()*55), vy: 32 + rand.Float64()*34,
				rot: rand.Float64() * math.Pi * 2, spin: (rand.Float64() - 0.5) * 0.08,
				swayPh: rand.Float64() * math.Pi * 2, size: float32(6 + rand.Float64()*5),
				clr: palette[i%len(palette)], life: life, maxLife: life,
			})
		}
		s.queueFlourish(0, chamber.InstMarimba, pitchInRange(chd.Tones[0]+sh, 55, 72), 52, 28, false, l8SlotPerc)
		s.queueFlourish(10, chamber.InstMarimba, pitchInRange(chd.Tones[2]+sh, 58, 74), 50, 28, false, l8SlotPerc)
		clr := color.RGBA{248, 158, 164, 255}
		s.emitImpact(st.x, sy, "HIBISCUS BREEZE!", clr, clr)
	case l8SkyLagoon:
		s.lagoonTicks = 8 * 60
		s.spawnFarMotes(8, color.RGBA{112, 232, 224, 255})
		s.queueFlourish(0, chamber.InstSteelPan, pitchInRange(chd.Tones[0]+sh, 64, 79), 52, 46, false, l8SlotViolin)
		s.queueFlourish(10, chamber.InstSteelPan, pitchInRange(chd.Tones[2]+sh, 67, 81), 48, 46, false, l8SlotViolin)
		clr := color.RGBA{96, 228, 224, 255}
		s.emitImpact(st.x, sy, "LAGOON SHIMMER!", clr, clr)
	case l8SkyPulsar:
		s.pulsarTicks = 8 * 60
		s.pulsars = append(s.pulsars, l8PulsarRing{
			x: st.x, y: sy, rad: 18, maxR: 260, clr: color.RGBA{116, 234, 242, 255}, life: 96, maxLife: 96,
		})
		s.queueFlourish(0, chamber.InstCosmicArp, pitchInRange(chd.Tones[2]+sh, 60, 79), 54, 30, false, l8SlotPerc)
		s.queueFlourish(10, chamber.InstSpacePad, pitchInRange(chd.Tones[0]+sh, 52, 69), 50, 62, true, l8SlotCello)
		clr := color.RGBA{234, 118, 208, 255}
		s.emitImpact(st.x, sy, "PULSAR WAVES!", clr, clr)
	case l8SkyAurora:
		s.auroraTicks = 9 * 60
		s.spawnFarMotes(12, color.RGBA{124, 232, 208, 255})
		s.spawnAuroraFlowBurst(22)
		s.queueFlourish(0, chamber.InstSpacePad, pitchInRange(chd.Tones[0]+sh, 52, 67), 50, 64, true, l8SlotCello)
		s.queueFlourish(14, chamber.InstMoogLead, pitchInRange(chd.Tones[2]+sh, 64, 79), 52, 58, true, l8SlotViolin)
		clr := color.RGBA{132, 238, 212, 255}
		s.emitImpact(st.x, sy, "AURORA BLOOM!", clr, clr)
	case l8SkyMeteor:
		s.meteorTicks = 8 * 60
		s.spawnFarMotes(10, color.RGBA{182, 228, 252, 255})
		s.queueFlourish(0, chamber.InstCosmicArp, pitchInRange(chd.Tones[2]+sh+12, 67, 84), 52, 28, false, l8SlotPerc)
		s.queueFlourish(8, chamber.InstCosmicArp, pitchInRange(chd.Tones[1]+sh+12, 64, 81), 48, 28, false, l8SlotPerc)
		clr := color.RGBA{186, 234, 252, 255}
		s.emitImpact(st.x, sy, "STARFALL!", clr, clr)
	case l8SkyLanterns:
		s.spawnSkyLanterns(14)
		s.spawnFarMotes(10, color.RGBA{250, 212, 138, 255})
		s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Bass+12+sh, 45, 62), 62, 62, true, l8SlotCello)
		s.queueFlourish(6, chamber.InstHarp, pitchInRange(chd.Tones[2]+sh, 62, 78), 62, 62, false, l8SlotPerc)
		clr := color.RGBA{252, 206, 138, 255}
		s.emitImpact(st.x, sy, "SKY LANTERNS!", clr, clr)
	case l8SkyBloom:
		s.spawnMidPlants(10)
		s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Tones[0]+sh, 48, 64), 64, 40, true, l8SlotCello)
		s.queueFlourish(8, chamber.InstPizzicato, pitchInRange(chd.Tones[1]+sh, 58, 74), 68, 30, false, l8SlotPerc)
		s.queueFlourish(16, chamber.InstPizzicato, pitchInRange(chd.Tones[2]+sh, 62, 78), 70, 34, false, l8SlotPerc)
		clr := color.RGBA{128, 226, 168, 255}
		s.emitImpact(st.x, sy, "WILD BLOOM!", clr, clr)
	}
	if s.celebrateTicks < 48 {
		s.celebrateTicks = 48
	}
}
