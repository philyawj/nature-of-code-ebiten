// Copyright 2026 Jordan Philyaw
//
// Port of Example 9.3 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"math"
	"testing"
)

func TestImmediateHit(t *testing.T) {
	r := newRocket(dna{})
	r.hitTarget = true
	r.recordDistance = 0
	r.calculateFitness()
	if math.IsInf(r.fitness, 0) || math.IsNaN(r.fitness) || r.fitness <= 0 {
		t.Fatal("invalid fitness", r.fitness)
	}
}

func TestChildGenesAreIndependent(t *testing.T) {
	var a, b dna
	child := a.crossover(&b)
	child[0].X = 5
	if a[0].X != 0 || b[0].X != 0 {
		t.Fatal("parent DNA changed")
	}
}
