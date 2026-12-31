// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package rigid

import (
	"math"
	"testing"
)

func TestImpulseAndSpin(t *testing.T) {
	blade := New(0, 0, Box(120, 10))
	blade.Pin()
	ball := New(35, -14, Part{Radius: 8})
	ball.Velocity.Y = 4
	ball.Restitution = 0.6
	Step([]*Body{blade, ball}, 0, nil)
	if blade.Position != (Vec{}) || blade.Spin <= 0 || ball.Velocity.Y >= 4 {
		t.Fatal("missing off-center impulse", blade, ball)
	}
}

func TestCircleAndPolygonCorner(t *testing.T) {
	box := New(0, 0, Box(20, 20))
	ball := New(13, 14, Part{Radius: 4})
	if _, hit := collide(box.shape(box.Parts[0]), ball.shape(ball.Parts[0])); hit {
		t.Fatal("false corner contact")
	}
	ball.Position.X = 11
	ball.Position.Y = 11
	if _, hit := collide(box.shape(box.Parts[0]), ball.shape(ball.Parts[0])); !hit {
		t.Fatal("missed corner contact")
	}
}

func TestRestingContact(t *testing.T) {
	ground := New(0, 100, Box(600, 10))
	ground.Fix()
	box := New(0, 0, Box(16, 16))
	box.Restitution = 0.6
	for range 1800 {
		Step([]*Body{ground, box}, 0.278, nil)
	}
	if math.Abs(float64(box.Position.Y)-87) > 0.1 || math.IsNaN(box.Angle) || box.Velocity.Mag() > 0.2 {
		t.Fatal("unstable box", box)
	}
}

func TestEqualMassCollision(t *testing.T) {
	a, b := New(-4, 0, Part{Radius: 4}), New(4, 0, Part{Radius: 4})
	a.Velocity.X = 2
	a.Air, b.Air = 0, 0
	a.Restitution = 1
	Step([]*Body{a, b}, 0, nil)
	if a.Velocity.Mag() > 1e-5 || math.Abs(float64(b.Velocity.X)-2) > 1e-5 {
		t.Fatal("elastic collision", a.Velocity, b.Velocity)
	}
}
