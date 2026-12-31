// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.12 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import "testing"

func TestNeighborBins(t *testing.T) {
	var cells grid
	a, b, c := newBoid(-1, 1), newBoid(41, 41), newBoid(81, 41)
	cells.populate([]*boid{a, b, c})
	got := cells.neighbors(a.position, nil)
	if len(got) != 1 || got[0] != a {
		t.Fatal("wrong clipped neighborhood")
	}
	got = cells.neighbors(b.position, got)
	if len(got) != 3 {
		t.Fatal("missing neighbors")
	}
	cells.populate([]*boid{a})
	if len(cells.neighbors(b.position, got)) != 1 {
		t.Fatal("old bin contents survived")
	}
}
