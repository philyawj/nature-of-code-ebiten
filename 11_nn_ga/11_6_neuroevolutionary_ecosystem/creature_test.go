// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.6 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"testing"

	"github.com/philyawj/nature-of-code-ebiten/neural"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

func TestSenseEatAndReproduce(t *testing.T) {
	parent := newCreature(100, 100, neural.NewSeeded(sensorCount, 2, 1))
	treats := []*food{{position: p5math.NewVector(118, 100), radius: 25}}
	parent.think(treats)
	if parent.sensors[0].value != 1 || parent.sensors[7].value != 0 {
		t.Fatal("sensor tips should differ")
	}
	parent.eat(treats)
	if parent.health != 100.5 || treats[0].radius >= 25 {
		t.Fatal("food did not transfer energy")
	}
	parent.think(nil)
	if parent.sensors[0].value != 0 {
		t.Fatal("stale food signal")
	}
	child := parent.reproduce()
	if child.brain == parent.brain || child.position == parent.position || *child.position != *parent.position {
		t.Fatal("child should start independently at the parent's position")
	}
}
