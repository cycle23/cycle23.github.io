package main

import "testing"

func newPlayingGame() *game {
	g := newGame()
	g.resetRound(true)
	return g
}

func TestJumpBufferFiresOnLanding(t *testing.T) {
	g := newPlayingGame()
	g.jumpHeld = true
	g.pinkie.y = -2
	g.pinkie.vy = 200
	g.jumpBuffer = jumpBufferSec
	g.updatePinkie()
	if g.pinkie.y != 0 || g.pinkie.vy != jumpVY || g.jumpBuffer != 0 {
		t.Fatalf("expected buffered jump on landing, got y=%v vy=%v buf=%v", g.pinkie.y, g.pinkie.vy, g.jumpBuffer)
	}
}

func TestHaterFactorEscalatesOffScreen(t *testing.T) {
	g := newPlayingGame()
	g.hater.x = -301
	g.updateHater()
	wantVX := haterBaseVX + haterFactorVX
	if g.factor != 1 || g.hater.x != 1600 || g.hater.vx != wantVX {
		t.Fatalf("unexpected hater reset: factor=%d x=%v vx=%v (want %v)", g.factor, g.hater.x, g.hater.vx, wantVX)
	}
}

func TestCoinHitMissAndRespawn(t *testing.T) {
	g := newPlayingGame()
	g.factor = 2
	g.coin.x = pinkieBaseX
	g.coin.y = pinkieBaseY
	g.coin.vx = 0
	g.updateCoin()
	if g.points != 3 || g.score != 3 || g.highScore != 3 || g.factor != 3 || g.coin.vy != roosterRiseVY {
		t.Fatalf("unexpected coin hit state: points=%d score=%d high=%d factor=%d vy=%v",
			g.points, g.score, g.highScore, g.factor, g.coin.vy)
	}

	g.coin = newCoin(3)
	g.coin.y = -1001
	g.coin.vy = -60
	g.updateCoin()
	if g.points != 3 || g.coin.x != 1600 || g.coin.vx != roosterBaseVX*2 {
		t.Fatalf("unexpected top respawn: points=%d x=%v vx=%v", g.points, g.coin.x, g.coin.vx)
	}

	g.factor = 4
	g.coin.x = -301
	g.updateCoin()
	if g.points != 0 || g.factor != 0 || g.score != 3 || g.coin.x != 1600 {
		t.Fatalf("unexpected miss reset: points=%d factor=%d score=%d x=%v", g.points, g.factor, g.score, g.coin.x)
	}

	// Score must accumulate monotonically after a miss instead of dropping back to 1.
	g.coin.x = pinkieBaseX
	g.coin.y = pinkieBaseY
	g.coin.vx = 0
	g.updateCoin()
	if g.score != 4 || g.points != 1 {
		t.Fatalf("expected monotonic score=4 with streak points=1, got score=%d points=%d", g.score, g.points)
	}
}

func TestAABBRespectsSilhouette(t *testing.T) {
	if !intersectsAABB(100, 100, donkeyBox, 150, 100, goatBox) {
		t.Fatalf("expected overlapping AABBs to intersect")
	}
	if intersectsAABB(100, 100, donkeyBox, 180, 100, goatBox) {
		t.Fatalf("expected separated AABBs not to intersect")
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
	for i := 0; i < levelSeconds*60; i++ {
		g.frames++
		if g.advanceClock() {
			break
		}
	}
	if g.phase != phaseLevelClear {
		t.Fatalf("expected phaseLevelClear, got %v", g.phase)
	}
	for i := 0; i < levelClearTicks+5 && g.phase == phaseLevelClear; i++ {
		g.updateLevelClear()
	}
	if g.phase != phasePlaying || g.level != 2 {
		t.Fatalf("expected level 2 playing, got phase=%v level=%d", g.phase, g.level)
	}
}

func TestMotionIsMonotonicAt60Hz(t *testing.T) {
	g := newPlayingGame()
	prevX := g.hater.x
	for i := 0; i < 6; i++ {
		g.updateHater()
		if g.hater.x >= prevX {
			t.Fatalf("frame %d moved backward/stalled: prev=%v curr=%v", i, prevX, g.hater.x)
		}
		prevX = g.hater.x
	}
}
