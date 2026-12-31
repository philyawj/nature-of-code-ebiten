// Copyright 2026 Jordan Philyaw
//
// Port of Example 10.1 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type perceptron struct {
	weights      [3]float64
	learningRate float64
}

func newPerceptron() *perceptron {
	p := &perceptron{learningRate: 0.0001}
	for i := range p.weights {
		p.weights[i] = rand.Float64()*2 - 1
	}
	return p
}

func (p *perceptron) feedforward(inputs [3]float64) float64 {
	sum := 0.0
	for i, weight := range p.weights {
		sum += inputs[i] * weight
	}
	if sum > 0 {
		return 1
	}
	return -1
}

func (p *perceptron) train(inputs [3]float64, desired float64) {
	guess := p.feedforward(inputs)
	difference := desired - guess
	for i := range p.weights {
		p.weights[i] += difference * inputs[i] * p.learningRate
	}
}

func f(x float64) float64 { return 0.5*x + 1 }

type game struct {
	perceptron   *perceptron
	training     [2000][3]float64
	count        int
	above, below *ebiten.Image
}

// All 2,000 points use one of two symbols. Draw each symbol just once.
func pointImage(fill color.Color) *ebiten.Image {
	point := ebiten.NewImage(12, 12)
	util.Circle(point, 6, 6, 4, fill, color.Black, 1)
	return point
}

func newGame() *game {
	g := &game{perceptron: newPerceptron()}
	g.above = pointImage(color.Gray{127})
	g.below = pointImage(color.White)
	for i := range g.training {
		x := rand.Float64()*screenWidth - screenWidth/2
		y := rand.Float64()*screenHeight - screenHeight/2
		g.training[i] = [3]float64{x, y, 1} // The last input is for the bias.
	}
	return g
}

func (g *game) Update() error {
	point := g.training[g.count]
	desired := -1.0
	if point[1] > f(point[0]) {
		desired = 1
	}
	g.perceptron.train(point, desired)
	g.count = (g.count + 1) % len(g.training)
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	// Translate the origin to the center and flip the y-axis.
	left := screenHeight/2 - f(-screenWidth/2)
	right := screenHeight/2 - f(screenWidth/2)
	vector.StrokeLine(screen, 0, float32(left), screenWidth, float32(right), 2, color.Black, true)
	for _, point := range g.training {
		symbol := g.below
		if g.perceptron.feedforward(point) > 0 {
			symbol = g.above
		}
		x, y := screenWidth/2+point[0], screenHeight/2-point[1]
		options := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		options.GeoM.Translate(x-6, y-6)
		screen.DrawImage(symbol, options)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("The Perceptron")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
