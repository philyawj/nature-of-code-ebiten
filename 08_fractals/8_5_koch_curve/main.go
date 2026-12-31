// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.5 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type kochLine struct{ start, end *p5math.Vector }

func (line kochLine) kochPoints() [5]*p5math.Vector {
	a, e := line.start, line.end
	third := p5math.SubVectors(e, a)
	third.Div(3)
	b := p5math.AddVectors(a, third)
	d := p5math.AddVectors(b, third)
	third.Rotate(-math.Pi / 3)
	c := p5math.AddVectors(b, third)
	return [5]*p5math.Vector{a, b, c, d, e}
}

func generate(segments []kochLine) []kochLine {
	var next []kochLine
	for _, segment := range segments {
		points := segment.kochPoints()
		for i := 0; i < 4; i++ {
			next = append(next, kochLine{points[i], points[i+1]})
		}
	}
	return next
}

type game struct{ drawing *ebiten.Image }

func newGame() *game {
	drawing := ebiten.NewImage(screenWidth, screenHeight)
	drawing.Fill(color.White)
	segments := []kochLine{{p5math.NewVector(0, 200), p5math.NewVector(screenWidth, 200)}}
	for range 5 {
		segments = generate(segments)
	}
	for _, segment := range segments {
		a, b := segment.start, segment.end
		vector.StrokeLine(drawing, a.X, a.Y, b.X, b.Y, 2, color.Black, true)
	}
	return &game{drawing}
}

func (g *game) Update() error {
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { screen.DrawImage(g.drawing, nil) }

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("The Koch Curve")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
