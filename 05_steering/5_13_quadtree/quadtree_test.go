// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.13 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import "testing"

func TestQueryAgainstAllPoints(t *testing.T) {
	tree := &quadTree{boundary: rectangle{0, 0, 10, 10}, capacity: 2}
	var points []point
	for x := -10; x < 10; x++ {
		for y := -10; y < 10; y++ {
			p := point{float32(x), float32(y)}
			if !tree.insert(p) {
				t.Fatal("failed insertion", p)
			}
			points = append(points, p)
		}
	}
	for _, area := range []rectangle{{0, 0, 4, 2}, {9, -9, 4, 6}, {20, 20, 1, 1}, {0, 0, 10, 10}} {
		want := make(map[point]bool)
		for _, p := range points {
			if area.contains(p) {
				want[p] = true
			}
		}
		for _, p := range tree.query(area, nil) {
			if !want[p] {
				t.Fatal("unexpected or duplicate point", p)
			}
			delete(want, p)
		}
		if len(want) != 0 {
			t.Error("missed points", want)
		}
	}
}
