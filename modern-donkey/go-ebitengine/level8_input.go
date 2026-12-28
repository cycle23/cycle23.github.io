package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *game) handleLevel8Input() bool {
	s := g.l8

	// Space / ArrowUp drives Donkey's full-sky soaring flight.
	s.donkeyHolding = ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyArrowUp)

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.finishLevel8()
		return true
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
		if fy >= 12 && fy <= 56 && fx >= worldW-168 && fx <= worldW-20 {
			g.finishLevel8()
			return true
		}
		if s.ending != l8EndNone {
			return false
		}
		for i := range s.roosters {
			r := &s.roosters[i]
			ry := r.y + math.Sin(r.phase)*28
			if !r.caught && math.Hypot(fx-r.x, fy-ry) < 56 {
				r.caught = true
				g.advanceMovement(r.x, ry)
				return false
			}
		}
		for i := range s.orbs {
			o := &s.orbs[i]
			if o.choiceID > 0 {
				continue
			}
			oy := o.y + math.Sin(o.phase)*22
			if !o.caught && math.Hypot(fx-o.x, fy-oy) < 50 {
				o.caught = true
				s.dismissChoiceSiblings(o.choiceID)
				g.activateMod(o.kind, o.x, oy, true)
				return false
			}
		}
		for i := range s.lanterns {
			l := &s.lanterns[i]
			ly := l.y + math.Sin(l.phase)*20
			if !l.caught && math.Hypot(fx-l.x, fy-ly) < 48 {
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
			if !sg.caught && math.Hypot(fx-sg.x, fy-sy) < 62 {
				g.catchMusicalSign(sg)
				return false
			}
		}
	}

	if !s.donkeyHolding {
		if ids := ebiten.TouchIDs(); len(ids) > 0 {
			tx, ty := ebiten.TouchPosition(ids[0])
			if tx < 360 && ty > 120 && ty < 600 {
				s.donkeyHolding = true
			}
		}
	}
	return false
}
