package render

import (
	"math"
	"testing"
)

func TestRoundedCurveCoverageAccuracy(t *testing.T) {
	for _, point := range []struct{ x, y, radius int }{{2, 2, 9}, {3, 3, 12}, {5, 4, 16}} {
		got := float64(roundedCornerCoverage(point.x, point.y, point.radius)) / roundedCoverageFull
		want := referenceRoundedCoverage(point.x, point.y, point.radius)
		if math.Abs(got-want) > 1.0/255 {
			t.Errorf("curve at (%d,%d), radius %d: coverage %.6f, want %.6f within one alpha level", point.x, point.y, point.radius, got, want)
		}
	}
}

// Independent dense sampling checks the production scanline calculation.
func referenceRoundedCoverage(x, y, radius int) float64 {
	const samples = 256
	inside := 0
	for sy := 0; sy < samples; sy++ {
		for sx := 0; sx < samples; sx++ {
			dx := float64(radius-x) - (float64(sx)+0.5)/samples
			dy := float64(radius-y) - (float64(sy)+0.5)/samples
			if dx*dx+dy*dy <= float64(radius*radius) {
				inside++
			}
		}
	}
	return float64(inside) / (samples * samples)
}

func TestRoundedCurveCoverageSymmetry(t *testing.T) {
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if roundedCornerCoverage(x, y, 16) != roundedCornerCoverage(y, x, 16) {
				t.Fatalf("curve coverage is asymmetric at %d,%d", x, y)
			}
		}
	}
}
