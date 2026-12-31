// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package neural

import (
	"math/rand"
	"slices"
)

// Copy gives an offspring its own weights, including the biases.
func (n *Network) Copy() *Network {
	cloneLayer := func(layer [][]float64) [][]float64 {
		clone := make([][]float64, len(layer))
		for i, row := range layer {
			clone[i] = slices.Clone(row)
		}
		return clone
	}
	return &Network{hidden: cloneLayer(n.hidden), output: cloneLayer(n.output)}
}

// Crossover inherits each weight from either parent with equal probability.
func (n *Network) Crossover(partner *Network) *Network {
	child := n.Copy()
	mix := func(layer, other [][]float64) {
		for i, row := range layer {
			for j := range row {
				if rand.Float64() < 0.5 {
					row[j] = other[i][j]
				}
			}
		}
	}
	mix(child.hidden, partner.hidden)
	mix(child.output, partner.output)
	return child
}

// Mutate adds Gaussian noise to selected weights and limits them to [-1,1].
func (n *Network) Mutate(rate float64) {
	for _, layer := range [][][]float64{n.hidden, n.output} {
		for _, row := range layer {
			for i, weight := range row {
				if rand.Float64() < rate {
					row[i] = max(-1, min(1, weight+rand.NormFloat64()))
				}
			}
		}
	}
}
