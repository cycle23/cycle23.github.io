package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *game) l8IntroSkipPressed() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		return true
	}
	finishX0, finishY1 := float64(worldW-168), 56.0
	isMob := g.controls().isMobile()
	if isMob {
		finishX0, finishY1 = float64(worldW-190), 72.0
	}
	inFinish := func(x, y int) bool {
		fx, fy := float64(x), float64(y)
		return fx >= finishX0 && fx <= worldW-20 && fy >= 12 && fy <= finishY1
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		tx, ty := ebiten.TouchPosition(id)
		if !isTopLeftChromeArea(tx, ty) && !inFinish(tx, ty) {
			return true
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		if !inFinish(mx, my) && !(isMob && isTopLeftChromeArea(mx, my)) {
			return true
		}
	}
	return false
}

func roosterInActionRange(s *level8State, rx float64) bool {
	if s == nil {
		return false
	}
	dx := s.donkeyX()
	if s.mobile {
		return rx >= dx-180 && rx <= dx+440
	}
	return rx >= dx-40 && rx <= dx+440
}

func (g *game) handleLevel8Input() bool {
	s := g.l8
	inIntro := s.preIntroTicks > 0 || s.introTicks > 0

	// Space / ArrowUp drives Donkey's full-sky soaring flight (disabled during intro).
	if inIntro {
		s.donkeyHolding = false
	} else {
		s.donkeyHolding = ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyArrowUp)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.finishLevel8()
		return true
	}
	if !inIntro && s.ending == l8EndNone && !g.controls().isMobile() {
		for k := ebiten.KeyA; k <= ebiten.KeyZ; k++ {
			if inpututil.IsKeyJustPressed(k) {
				ch := byte('A' + (k - ebiten.KeyA))
				if s.hasMovements() && g.tryTriggerL10RoosterKey(ch) {
					continue
				}
				g.tryCollectL8LetterSticker(ch)
			}
		}
	}

	mx, my := ebiten.CursorPosition()
	s.hoverX, s.hoverY = float64(mx), float64(my)
	s.hoverValid = false

	if s.ending == l8EndNone {
		for _, r := range s.roosters {
			ry := r.y + math.Sin(r.phase)*28
			if math.Hypot(s.hoverX-r.x, s.hoverY-ry) < 52 {
				s.hoverValid = true
				break
			}
		}
		if !s.hoverValid {
			for _, o := range s.orbs {
				if o.choiceID > 0 {
					continue
				}
				oy := o.y + math.Sin(o.phase)*22
				if math.Hypot(s.hoverX-o.x, s.hoverY-oy) < 46 {
					s.hoverValid = true
					break
				}
			}
		}
		if !s.hoverValid {
			for _, l := range s.lanterns {
				ly := l.y + math.Sin(l.phase)*20
				if math.Hypot(s.hoverX-l.x, s.hoverY-ly) < 44 {
					s.hoverValid = true
					break
				}
			}
		}
		if !s.hoverValid {
			for _, sg := range s.signs {
				if sg.choiceID > 0 {
					continue
				}
				sy := sg.y + math.Sin(sg.phase)*16
				if math.Hypot(s.hoverX-sg.x, s.hoverY-sy) < 58 {
					s.hoverValid = true
					break
				}
			}
		}
		if !s.hoverValid {
			for _, st := range s.letterStickers {
				if st.collected {
					continue
				}
				sy := st.y + math.Sin(st.phase)*10
				if math.Hypot(s.hoverX-st.x, s.hoverY-sy) < 48 {
					s.hoverValid = true
					break
				}
			}
		}
		if !s.hoverValid && s.usesQueuedInstrumentation() {
			xs, cy, r := s.medallionLayout()
			for _, mx := range xs {
				if math.Hypot(s.hoverX-mx, s.hoverY-cy) <= r+12 {
					s.hoverValid = true
					break
				}
			}
		}
	}

	pressed := false
	var px, py int
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		px, py = ebiten.TouchPosition(ids[0])
		pressed = true
	} else if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		px, py = mx, my
		pressed = true
	}

	if pressed {
		fx, fy := float64(px), float64(py)
		finishX0, finishY1 := float64(worldW-168), 56.0
		pad := 0.0
		if g.controls().isMobile() {
			finishX0, finishY1 = float64(worldW-190), 72.0
			pad = 18.0
		}
		if g.controls().isMobile() && isTopLeftChromeArea(px, py) {
			return false
		}
		if fy >= 12 && fy <= finishY1 && fx >= finishX0 && fx <= worldW-20 {
			if s.level == 8 || s.level == 9 {
				g.enterComposerLevel(s.level + 1)
			} else {
				g.finishLevel8()
			}
			return true
		}
		if inIntro {
			return false
		}
		if s.ending != l8EndNone {
			return false
		}
		if g.tryTapL8LetterSticker(fx, fy) {
			return false
		}
		if s.usesQueuedInstrumentation() {
			xs, cy, r := s.medallionLayout()
			for i, mx := range xs {
				if math.Hypot(fx-mx, fy-cy) <= r+16+pad {
					g.setLevel8Spotlight(l8VoiceSlot(i))
					return false
				}
			}
		}
		if s.hasMovements() {
			if g.controls().isMobile() {
				for i := range s.roosters {
					r := &s.roosters[i]
					ry := r.y + math.Sin(r.phase)*28
					if !r.caught && r.inRange && math.Hypot(fx-r.x, fy-ry) <= 96 {
						g.tryTapL10Rooster(r, ry)
						return false
					}
				}
			}
		} else {
			for i := range s.roosters {
				r := &s.roosters[i]
				ry := r.y + math.Sin(r.phase)*28
				if !r.caught && math.Hypot(fx-r.x, fy-ry) < 56+pad {
					r.caught = true
					g.advanceMovement(r.x, ry)
					return false
				}
			}
		}
		for i := range s.orbs {
			o := &s.orbs[i]
			if o.choiceID > 0 {
				continue
			}
			oy := o.y + math.Sin(o.phase)*22
			if !o.caught && math.Hypot(fx-o.x, fy-oy) < 50+pad {
				o.caught = true
				s.dismissChoiceSiblings(o.choiceID)
				g.activateMod(o.kind, o.x, oy, true)
				return false
			}
		}
		for i := range s.lanterns {
			l := &s.lanterns[i]
			ly := l.y + math.Sin(l.phase)*20
			if !l.caught && math.Hypot(fx-l.x, fy-ly) < 48+pad {
				g.catchLantern(l)
				return false
			}
		}
		for i := range s.signs {
			sg := &s.signs[i]
			if sg.choiceID > 0 {
				continue
			}
			sy := sg.y + math.Sin(sg.phase)*16
			if !sg.caught && math.Hypot(fx-sg.x, fy-sy) < 62+pad {
				g.catchMusicalSign(sg)
				return false
			}
		}
	}

	if inIntro {
		return false
	}

	if g.controls().isMobile() {
		inL10Medallion := func(tx, ty int) bool {
			if !s.usesQueuedInstrumentation() {
				return false
			}
			_, cy, r := s.medallionLayout()
			return float64(ty) >= cy-r-18
		}
		ids := ebiten.TouchIDs()
		chosen := false
		var chosenID ebiten.TouchID
		var chosenY int
		if s.hasTouchGuideID {
			for _, id := range ids {
				if id != s.touchGuideID {
					continue
				}
				tx, ty := ebiten.TouchPosition(id)
				if !isTopLeftChromeArea(tx, ty) && !(tx >= worldW-190 && ty <= 72) && !inL10Medallion(tx, ty) {
					chosen = true
					chosenID = id
					chosenY = ty
				}
				break
			}
		}
		if !chosen {
			for _, id := range ids {
				tx, ty := ebiten.TouchPosition(id)
				if isTopLeftChromeArea(tx, ty) || (tx >= worldW-190 && ty <= 72) || inL10Medallion(tx, ty) {
					continue
				}
				chosen = true
				chosenID = id
				chosenY = ty
				break
			}
		}
		if chosen {
			target := float64(chosenY) - l8DonkeyBaseY
			if target < l8DonkeyMinY {
				target = l8DonkeyMinY
			} else if target > 0 {
				target = 0
			}
			s.touchGuiding = true
			s.hasTouchGuideID = true
			s.touchGuideID = chosenID
			s.touchTargetY = target
		} else {
			s.touchGuiding = false
			s.hasTouchGuideID = false
		}
	}
	return false
}
