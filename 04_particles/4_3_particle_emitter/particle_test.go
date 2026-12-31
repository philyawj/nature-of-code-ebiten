// Copyright 2026 Jordan Philyaw
//
// Port of Example 4.3 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"testing"

	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

func TestEmitterLifetime(t *testing.T) {
	e := emitter{origin: p5math.NewVector(320, 50)}
	e.addParticle()
	e.addParticle()
	for range 127 {
		e.update()
	}
	if len(e.particles) != 2 || e.particles[0].lifespan != 1 {
		t.Fatal("particles should still be visible")
	}
	e.addParticle()
	e.update()
	if len(e.particles) != 1 || e.particles[0].lifespan != 253 {
		t.Fatal("only the new particle should remain")
	}
}
