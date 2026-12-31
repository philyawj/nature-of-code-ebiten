// Copyright 2026 Jordan Philyaw
//
// Port of Example 10.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"testing"
)

func TestLearnedGestures(t *testing.T) {
	c := newClassifier()
	for range 200 {
		c.trainEpoch()
	}
	for _, s := range samples {
		got := labels[c.network.Classify(c.normalize(s.x, s.y))]
		if got != s.label {
			t.Errorf("sample %v classified as %s", s, got)
		}
	}
	start := p5math.NewVector(200, 100)
	for _, drag := range []sample{{0, 0, "ready"}, {100, 1, "right"}, {-3, 0, "left"}, {1, 40, "down"}, {0, -90, "up"}} {
		end := p5math.NewVector(start.X+float32(drag.x), start.Y+float32(drag.y))
		if got := c.classify(start, end); got != drag.label {
			t.Errorf("%v classified as %s", drag, got)
		}
	}
}
