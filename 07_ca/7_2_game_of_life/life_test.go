// Copyright 2026 Jordan Philyaw
//
// Port of Example 7.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import "testing"

func TestBlinker(t *testing.T) {
	var horizontal, vertical board
	for i := 9; i <= 11; i++ {
		horizontal[i][10] = 1
		vertical[10][i] = 1
	}
	if nextGeneration(horizontal) != vertical || nextGeneration(vertical) != horizontal {
		t.Fatal("blinker should alternate each generation")
	}
}
