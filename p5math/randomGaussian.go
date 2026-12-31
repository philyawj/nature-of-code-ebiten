// Copyright 2025 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package p5math

import (
	"math"
	"math/rand"
)

// RandomGaussian is a simplified port of the p5.js `randomGaussian` function.
// It generates a random number from a Gaussian distribution with the specified mean and standard deviation
// using the Box-Muller transform.
func RandomGaussian(mean, stddev float64) float64 {
	u1 := 1 - rand.Float64() // Keep the argument of log in (0, 1].
	u2 := rand.Float64()
	z0 := math.Sqrt(-2.0*math.Log(u1)) * math.Cos(2*math.Pi*u2)
	return z0*stddev + mean
}
