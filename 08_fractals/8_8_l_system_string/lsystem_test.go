// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.8 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import "testing"

func TestGenerations(t *testing.T) {
	sentence := "A"
	for _, want := range []string{"AB", "ABA", "ABAAB", "ABAABABA"} {
		sentence = generate(sentence)
		if sentence != want {
			t.Fatalf("got %q, want %q", sentence, want)
		}
	}
}
