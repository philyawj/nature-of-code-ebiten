// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.4 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"testing"

	"github.com/philyawj/nature-of-code-ebiten/neural"
)

func TestNoCreatureScored(t *testing.T) {
	g := &game{}
	for i := range 4 {
		g.creatures = append(g.creatures, newCreature(neural.NewSeeded(5, 2, int64(i))))
	}
	parents := g.creatures
	g.reproduce()
	for i, parent := range parents {
		if parent.fitness != 0.25 {
			t.Fatalf("parent %d has selection probability %g", i, parent.fitness)
		}
		if g.creatures[i].fitness != 0 {
			t.Fatal("score carried over")
		}
	}
}
