// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.6 from "The Nature of Code" by Daniel Shiffman,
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

// Passing position and heading by value restores the parent branch on return.
func branch(screen *ebiten.Image, x, y, length, heading, angle float64) {
	endX := x + length*math.Sin(heading)
	endY := y - length*math.Cos(heading)
	vector.StrokeLine(screen, float32(x), float32(y), float32(endX), float32(endY), 2, color.Black, true)
	length *= 0.67
	if length > 2 {
		branch(screen, endX, endY, length, heading+angle, angle)
		branch(screen, endX, endY, length, heading-angle, angle)
	}
}

type game struct{ angle float64 }

func newGame() *game { return &game{} }

func (g *game) Update() error {
	x, _ := ebiten.CursorPosition()
	g.angle = p5math.MapRange(float64(x), 0, screenWidth, 0, math.Pi/2)
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	branch(screen, screenWidth/2, screenHeight, 80, 0, g.angle)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("A Recursive Tree")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
