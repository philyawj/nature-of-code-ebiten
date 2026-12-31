// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.4 from "The Nature of Code" by Daniel Shiffman,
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
	screenHeight = 120
)

func cantor(screen *ebiten.Image, x, y, length float32) {
	if length > 1 {
		vector.StrokeLine(screen, x, y, x+length, y, 2, color.Black, true)
		cantor(screen, x, y+20, length/3)
		cantor(screen, x+2*length/3, y+20, length/3)
	}
}

type game struct{ drawing *ebiten.Image }

func newGame() *game {
	drawing := ebiten.NewImage(screenWidth, screenHeight)
	drawing.Fill(color.White)
	cantor(drawing, 10, 10, 620)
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
	ebiten.SetWindowTitle("The Cantor Set")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
