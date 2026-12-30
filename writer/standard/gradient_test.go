package standard

import (
	"image/color"
	"testing"
)

func TestInterpolateColorAlpha(t *testing.T) {
	stops := []ColorStop{
		{T: 0, Color: color.RGBA{R: 255, A: 0}},
		{T: 1, Color: color.RGBA{B: 255, A: 255}},
	}
	got := interpolateColor(stops, 0.5)
	if got.A != 127 {
		t.Errorf("midpoint alpha = %d, want 127 (interpolated between 0 and 255)", got.A)
	}
	if got.R != 127 || got.B != 127 {
		t.Errorf("midpoint = %+v, want R and B interpolated to 127", got)
	}
}
