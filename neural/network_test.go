// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package neural

import (
	"reflect"
	"testing"
)

func TestIndependentOffspring(t *testing.T) {
	a, b := NewSeeded(4, 2, 1), NewSeeded(4, 2, 2)
	child := a.Crossover(b)
	for i, row := range child.hidden {
		for j, w := range row {
			if w != a.hidden[i][j] && w != b.hidden[i][j] {
				t.Fatal("weight did not come from a parent")
			}
		}
	}
	child.hidden[0][0] = 100
	child.output[0][0] = 100
	child.Mutate(1)
	clone := a.Copy()
	clone.hidden[1][0] = 99
	clone.output[1][0] = 99
	if !reflect.DeepEqual(a, NewSeeded(4, 2, 1)) || !reflect.DeepEqual(b, NewSeeded(4, 2, 2)) {
		t.Fatal("child shares weights with parent")
	}
}

func TestTrainingChangesClassification(t *testing.T) {
	model := NewSeeded(2, 2, 5)
	input := []float64{0.4, 0.6}
	target := 1 - model.Classify(input)
	for range 50 {
		model.Train(input, target, 0.1)
	}
	if model.Classify(input) != target {
		t.Fatal("did not learn the new label")
	}
}
