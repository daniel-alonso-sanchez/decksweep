package ui

import (
	"math"
	"testing"
)

func TestStorageBarProportions(t *testing.T) {
	// Standard case: 500 total, 250 games (0.5), 50 shaders (0.1), 50 compat (0.1), 150 free (0.3)
	pGames, pShaders, pCompat, pFree := CalculateProportions(500, 250, 50, 50, 150)

	if math.Abs(float64(pGames-0.5)) > 0.001 {
		t.Errorf("expected pGames 0.5, got %f", pGames)
	}
	if math.Abs(float64(pShaders-0.1)) > 0.001 {
		t.Errorf("expected pShaders 0.1, got %f", pShaders)
	}
	if math.Abs(float64(pCompat-0.1)) > 0.001 {
		t.Errorf("expected pCompat 0.1, got %f", pCompat)
	}
	if math.Abs(float64(pFree-0.3)) > 0.001 {
		t.Errorf("expected pFree 0.3, got %f", pFree)
	}

	sum := pGames + pShaders + pCompat + pFree
	if math.Abs(float64(sum-1.0)) > 0.001 {
		t.Errorf("expected sum 1.0, got %f", sum)
	}

	// Edge case: total 0
	pG0, pS0, pC0, pF0 := CalculateProportions(0, 0, 0, 0, 0)
	if pG0 != 0 || pS0 != 0 || pC0 != 0 || pF0 != 0 {
		t.Errorf("expected all 0 on total 0, got %f, %f, %f, %f", pG0, pS0, pC0, pF0)
	}
}
