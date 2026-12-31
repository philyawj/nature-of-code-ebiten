// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package neural

import (
	"math"
	"math/rand"
	"slices"
)

// Network mirrors the two dense layers used by the book's ml5 sketches.
// A row holds the incoming weights for one neuron, followed by its bias.
type Network struct {
	hidden, output [][]float64
}

func New(inputs, outputs int) *Network {
	return NewSeeded(inputs, outputs, rand.Int63())
}

// NewSeeded gives a repeatable starting point for a learning experiment.
func NewSeeded(inputs, outputs int, seed int64) *Network {
	random := rand.New(rand.NewSource(seed))
	layer := func(in, out int) [][]float64 {
		weights := make([][]float64, out)
		limit := math.Sqrt(6 / float64(in+out))
		for i := range weights {
			weights[i] = make([]float64, in+1)
			for j := range in {
				weights[i][j] = (2*random.Float64() - 1) * limit
			}
		}
		return weights
	}
	return &Network{hidden: layer(inputs, 16), output: layer(16, outputs)}
}

func weightedSums(layer [][]float64, inputs []float64) []float64 {
	sums := make([]float64, len(layer))
	for i, weights := range layer {
		sum := weights[len(inputs)] // bias
		for j, x := range inputs {
			sum += weights[j] * x
		}
		sums[i] = sum
	}
	return sums
}

func (n *Network) forward(inputs []float64) (hidden, output []float64) {
	hidden = weightedSums(n.hidden, inputs)
	for i, value := range hidden {
		hidden[i] = max(0, value)
	} // ReLU
	return hidden, weightedSums(n.output, hidden)
}

// Predict uses a sigmoid to put each regression output between zero and one.
func (n *Network) Predict(inputs []float64) []float64 {
	_, outputs := n.forward(inputs)
	for i, value := range outputs {
		outputs[i] = 1 / (1 + math.Exp(-value))
	}
	return outputs
}

// Classify returns the index of the largest score. Softmax preserves this order.
func (n *Network) Classify(inputs []float64) int {
	_, scores := n.forward(inputs)
	best := 0
	for i, score := range scores {
		if score > scores[best] {
			best = i
		}
	}
	return best
}

// Train adjusts the weights for one labeled sample using backpropagation.
func (n *Network) Train(inputs []float64, label int, rate float64) {
	hidden, scores := n.forward(inputs)
	// Softmax converts scores to probabilities. Subtract the largest score
	// before exponentiating to keep the numbers small.
	largest := slices.Max(scores)
	total := 0.0
	for i, score := range scores {
		scores[i] = math.Exp(score - largest)
		total += scores[i]
	}

	// The output error for cross-entropy is probability minus the desired value.
	hiddenError := make([]float64, len(hidden))
	for i, score := range scores {
		delta := score / total
		if i == label {
			delta--
		}
		for j, value := range hidden {
			hiddenError[j] += delta * n.output[i][j]
			n.output[i][j] -= rate * delta * value
		}
		n.output[i][len(hidden)] -= rate * delta
	}
	for i, delta := range hiddenError {
		if hidden[i] == 0 {
			continue
		} // ReLU was inactive.
		for j, value := range inputs {
			n.hidden[i][j] -= rate * delta * value
		}
		n.hidden[i][len(inputs)] -= rate * delta
	}
}
