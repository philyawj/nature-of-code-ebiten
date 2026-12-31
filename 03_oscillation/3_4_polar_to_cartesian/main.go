// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.4 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type game struct {
	theta float64
	x, y  float32
}

func newGame() *game { return &game{} }

func (g *game) Update() error {

	const radius = screenHeight * 0.45
	g.x = float32(radius * math.Cos(g.theta))
	g.y = float32(radius * math.Sin(g.theta))
	g.theta += 0.02
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	x, y := screenWidth/2+g.x, screenHeight/2+g.y
	vector.StrokeLine(screen, screenWidth/2, screenHeight/2, x, y, 2, color.Black, true)
	util.Circle(screen, x, y, 24, color.Gray{127}, color.Black, 2)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Polar to Cartesian")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
