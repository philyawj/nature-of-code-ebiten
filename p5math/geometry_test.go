// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package p5math

import (
	"math"
	"testing"
)

func TestGeometry(t *testing.T) {
	zero := NewVector(0, 0)
	zero.SetMag(5)
	if *zero != (Vector{}) {
		t.Fatal("zero vector acquired a direction")
	}
	a, b := NewVector(3, 0), NewVector(0, 4)
	sum := AddVectors(a, b)
	if sum.Mag() != 5 || a.Dist(b) != 5 || a.Dot(b) != 0 || a.X != 3 || b.Y != 4 {
		t.Fatal("unexpected vector arithmetic")
	}
	a.Rotate(math.Pi / 2)
	if a.Dist(NewVector(0, 3)) > 1e-5 || math.Abs(a.Heading()-math.Pi/2) > 1e-5 {
		t.Fatal(a)
	}
}
