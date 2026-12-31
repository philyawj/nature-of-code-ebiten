// Copyright 2025 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package p5math

// A sketch keeps the same random values as it moves through noise space.
var defaultNoise = NewNoiseField()

// Noise samples the field at (x, 0), just like p5.js noise(x).
func Noise(x float64) float64 {
	return defaultNoise.Sample(x, 0)
}

func linearInterpolate(a, b, t float64) float64 {
	return a + t*(b-a)
}
