package main

import "testing"

func newPlayingGame() *game {
	g := newGame()
	g.resetRound(true)
	return g
}

func TestJumpAndGroundClamp(t *testing.T) {
	g := newPlayingGame()
	g.updatePinkie(true)
	if g.pinkie.vy != jumpVY {
		t.Fatalf("expected jump vy %v, got %v", jumpVY, g.pinkie.vy)
	}

	g.pinkie.y = -20
	vyBefore := g.pinkie.vy
	g.updatePinkie(true)
	if g.pinkie.vy <= vyBefore {
		t.Fatalf("expected gravity to increase vy mid-air")
	}

	g.pinkie.y = 5
	g.pinkie.vy = 10
	g.updatePinkie(false)
	if g.pinkie.y != 0 || g.pinkie.vy != 0 {
		t.Fatalf("expected clamp to ground (0,0), got (%v,%v)", g.pinkie.y, g.pinkie.vy)
	}
}

func TestHaterFactorEscalatesOffScreen(t *testing.T) {
	g := newPlayingGame()
	g.hater.x = -301
	g.updateHater()
	if g.factor != 1 || g.hater.x != 1600 || g.hater.vx != -14 {
		t.Fatalf("unexpected hater reset: factor=%d x=%v vx=%v", g.factor, g.hater.x, g.hater.vx)
	}
}

func TestCoinHitMissAndRespawn(t *testing.T) {
	g := newPlayingGame()
	g.factor = 2
	g.coin.x = pinkieBaseX
	g.coin.y = pinkieBaseY
	g.coin.vx = 0
	g.updateCoin()
	if g.points != 3 || g.score != 3 || g.highScore != 3 || g.factor != 3 || g.coin.vy != -1 {
		t.Fatalf("unexpected coin hit state: points=%d score=%d high=%d factor=%d vy=%v",
			g.points, g.score, g.highScore, g.factor, g.coin.vy)
	}

	g.coin = newCoin(3)
	g.coin.y = -1001
	g.coin.vy = -10
	g.updateCoin()
	if g.points != 3 || g.coin.x != 1600 || g.coin.vx != -16 {
		t.Fatalf("unexpected top respawn: points=%d x=%v vx=%v", g.points, g.coin.x, g.coin.vx)
	}

	g.factor = 4
	g.coin.x = -301
	g.updateCoin()
	if g.points != 0 || g.factor != 0 || g.coin.x != 1600 {
		t.Fatalf("unexpected miss reset: points=%d factor=%d x=%v", g.points, g.factor, g.coin.x)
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
	if g.phase != phaseGameOver || g.highScore != 7 {
		t.Fatalf("expected phaseGameOver with highScore=7, got phase=%v high=%d", g.phase, g.highScore)
	}
}

func TestLevelClearAdvancesLevel(t *testing.T) {
	g := newPlayingGame()
	for i := 0; i < levelSeconds*30; i++ {
		g.frames++
		if g.advanceClock() {
			break
		}
	}
	if g.phase != phaseLevelClear {
		t.Fatalf("expected phaseLevelClear, got %v", g.phase)
	}
	for i := 0; i < transitionTick+5 && g.phase == phaseLevelClear; i++ {
		g.updateLevelClear()
	}
	if g.phase != phasePlaying || g.level != 2 {
		t.Fatalf("expected level 2 playing, got phase=%v level=%d", g.phase, g.level)
	}
}

func TestInterpolationIsMonotonic(t *testing.T) {
	g := newPlayingGame()
	var prevRendered float64
	for i := 0; i < 6; i++ {
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
		rendered := lerpSnap(g.prevHater.x, g.hater.x, g.interpAlpha)
		if i > 0 && rendered >= prevRendered {
			t.Fatalf("frame %d moved backward/stalled: prev=%v curr=%v (alpha=%v)", i, prevRendered, rendered, g.interpAlpha)
		}
		prevRendered = rendered
	}
}
