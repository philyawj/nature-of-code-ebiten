// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package p5math

import "math"

// AddVectors is p5.Vector.add(). It leaves both inputs unchanged.
func AddVectors(a, b *Vector) *Vector { return NewVector(a.X+b.X, a.Y+b.Y) }

// Heading is vector.heading(), in radians clockwise from the positive x-axis on screen.
func (v *Vector) Heading() float64 { return math.Atan2(float64(v.Y), float64(v.X)) }

// FromAngle is p5.Vector.fromAngle(). It returns a unit vector for an angle in radians.
func FromAngle(angle float64) *Vector {
	return NewVector(float32(math.Cos(angle)), float32(math.Sin(angle)))
}

// Rotate is vector.rotate(). It turns the vector in place by angle radians.
func (v *Vector) Rotate(angle float64) {
	sin, cos := math.Sincos(angle)
	s, c := float32(sin), float32(cos)
	v.X, v.Y = c*v.X-s*v.Y, s*v.X+c*v.Y
}

// Dot is the two-dimensional vector.dot() scalar product.
func (v *Vector) Dot(other *Vector) float32 { return v.X*other.X + v.Y*other.Y }

// Dist is vector.dist(), the straight-line distance in the vectors' units.
func (v *Vector) Dist(other *Vector) float32 { return SubVectors(v, other).Mag() }
