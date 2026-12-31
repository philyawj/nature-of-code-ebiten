// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package p5math

import (
	"math"
	"math/rand"
)

// NoiseField supplies a fresh random lattice for each noiseSeed() in the flow field.
type NoiseField [4096]float64

func NewNoiseField() *NoiseField {
	field := &NoiseField{}
	for i := range field {
		field[i] = rand.Float64()
	}
	return field
}

// Sample approximates p5's noise(x, y) for nonnegative coordinates.
// Blend neighboring values with cosine interpolation over four octaves.
func (f *NoiseField) Sample(x, y float64) float64 {
	sum, amplitude := 0.0, 0.5
	for range 4 {
		i := int(x) + 16*int(y)
		u := (1 - math.Cos((x-math.Floor(x))*math.Pi)) / 2
		v := (1 - math.Cos((y-math.Floor(y))*math.Pi)) / 2
		top := linearInterpolate(f[i%len(f)], f[(i+1)%len(f)], u)
		bottom := linearInterpolate(f[(i+16)%len(f)], f[(i+17)%len(f)], u)
		sum += amplitude * linearInterpolate(top, bottom, v)
		amplitude *= 0.5
		x *= 2
		y *= 2
	}
	return sum
}
