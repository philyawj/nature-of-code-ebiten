// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"testing"

	"github.com/philyawj/nature-of-code-ebiten/neural"
)

func TestNextGenerationFlies(t *testing.T) {
	// Start with two controllers about to leave the course.
	g := &game{gates: []gate{{x: 420}, {x: 620}}}
	for i := range 2 {
		p := newGlider(neural.NewSeeded(4, 2, int64(i)))
		p.y = -100
		g.gliders = append(g.gliders, p)
	}
	g.Update()
	if g.generation != 1 || len(g.gliders) != 2 || len(g.gates) != 1 || g.gates[0].x != 618 {
		t.Fatal("generation did not reset")
	}
	g.Update()
	for _, p := range g.gliders {
		if !p.alive || p.fitness != 1 || p.y == 120 {
			t.Fatal("offspring did not fly")
		}
	}
}
