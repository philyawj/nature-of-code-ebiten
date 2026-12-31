// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.3 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

func drawCircles(screen *ebiten.Image, x, y, radius float32) {
	vector.StrokeCircle(screen, x, y, radius, 1, color.Black, true)
	if radius > 16 {
		drawCircles(screen, x+radius/2, y, radius/2)
		drawCircles(screen, x-radius/2, y, radius/2)
		drawCircles(screen, x, y+radius/2, radius/2)
		drawCircles(screen, x, y-radius/2, radius/2)
	}
}

type game struct{ drawing *ebiten.Image }

func newGame() *game {
	drawing := ebiten.NewImage(screenWidth, screenHeight)
	drawing.Fill(color.White)
	drawCircles(drawing, screenWidth/2, screenHeight/2, screenWidth/2)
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
	ebiten.SetWindowTitle("Recursive Circles Four Times")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
