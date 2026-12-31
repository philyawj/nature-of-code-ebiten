// Copyright 2026 Jordan Philyaw
//
// Port of Example 9.1 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/util/label"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const (
	target         = "to be or not to be"
	populationSize = 150
	mutationRate   = 0.01
)

type dna [len(target)]byte

func randomCharacter() byte { return byte(32 + rand.Intn(95)) }

func (genes dna) fitness() float64 {
	score := 0
	for i, c := range genes {
		if c == target[i] {
			score++
		}
	}
	return float64(score) / float64(len(target))
}

func (genes dna) crossover(partner dna) dna {
	midpoint := rand.Intn(len(genes))
	var child dna
	for i := range child {
		if i < midpoint {
			child[i] = genes[i]
		} else {
			child[i] = partner[i]
		}
	}
	return child
}

func (genes *dna) mutate() {
	for i := range genes {
		if rand.Float64() < mutationRate {
			genes[i] = randomCharacter()
		}
	}
}

type game struct{ population [populationSize]dna }

func newGame() *game {
	g := &game{}
	for i := range g.population {
		for j := range g.population[i] {
			g.population[i][j] = randomCharacter()
		}
	}
	return g
}

func (g *game) Update() error {
	// Give a fitter phrase more entries in the mating pool.
	var matingPool []dna
	for _, phrase := range g.population {
		copies := int(phrase.fitness() * 100)
		for range copies {
			matingPool = append(matingPool, phrase)
		}
	}
	if len(matingPool) == 0 {
		matingPool = append(matingPool, g.population[:]...)
	}
	for i := range g.population {
		a := matingPool[rand.Intn(len(matingPool))]
		b := matingPool[rand.Intn(len(matingPool))]
		child := a.crossover(b)
		child.mutate()
		g.population[i] = child
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	// Four phrases per row fit in the book's text area.
	for i, phrase := range g.population {
		x, y := 12+(i%4)*158, 10+(i/4)*15
		if y > screenHeight {
			break
		}
		label.Mono(screen, string(phrase[:]), float64(x), float64(y), 12)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Genetic Algorithm for Evolving Shakespeare")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
