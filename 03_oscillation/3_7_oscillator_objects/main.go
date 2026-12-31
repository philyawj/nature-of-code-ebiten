// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.7 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type oscillator struct{ angle, angleVelocity, amplitude *p5math.Vector }

func newOscillator() *oscillator {
	return &oscillator{
		angle:         p5math.NewVector(0, 0),
		angleVelocity: p5math.NewVector(rand.Float32()*0.1-0.05, rand.Float32()*0.1-0.05),
		amplitude:     p5math.NewVector(20+rand.Float32()*(screenWidth/2-20), 20+rand.Float32()*(screenHeight/2-20)),
	}
}

func (o *oscillator) update() { o.angle.Add(o.angleVelocity) }

func (o *oscillator) show(screen *ebiten.Image) {
	x := screenWidth/2 + o.amplitude.X*float32(math.Sin(float64(o.angle.X)))
	y := screenHeight/2 + o.amplitude.Y*float32(math.Sin(float64(o.angle.Y)))
	vector.StrokeLine(screen, screenWidth/2, screenHeight/2, x, y, 2, color.Black, true)
	util.Circle(screen, x, y, 16, color.Gray{127}, color.Black, 2)
}

type game struct{ oscillators [10]*oscillator }

func newGame() *game {
	g := &game{}
	for i := range g.oscillators {
		g.oscillators[i] = newOscillator()
	}
	return g
}

func (g *game) Update() error {
	for _, o := range g.oscillators {
		o.update()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, o := range g.oscillators {
		o.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Oscillator Objects")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
