// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package p5math

import (
	"math"
	"testing"
)

func TestNoise(t *testing.T) {
	original := defaultNoise
	t.Cleanup(func() { defaultNoise = original })
	defaultNoise = &NoiseField{0: 0.25, 1: 0.75, 2: 0.5, 4: 0.25, 8: 0.5}

	// At x = 1 the four octaves sample entries 1, 2, 4 and 8.
	// Integer inputs should follow the lattice instead of always giving 0.5.
	for _, sample := range []struct{ x, want float64 }{
		{0, 0.234375},
		{1, 0.5625},
		{0.25, 0.375 + (1-math.Cos(math.Pi/4))/8},
		{0.5, 0.515625},
		{-0.5, 0.515625},
		{4097, 0.5625},
	} {
		if got := Noise(sample.x); math.IsNaN(got) || math.Abs(got-sample.want) > 1e-12 {
			t.Errorf("Noise(%g) = %g, want %g", sample.x, got, sample.want)
		}
	}
}

func TestNoiseField(t *testing.T) {
	field := NoiseField{0: 0.25, 16: 0.75}
	// Halfway between rows 0 and 1, the first octave averages both rows.
	if got := field.Sample(0, -0.5); math.IsNaN(got) || math.Abs(got-0.4375) > 1e-12 {
		t.Errorf("Sample(0, -0.5) = %g, want 0.4375", got)
	}
}
