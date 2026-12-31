// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.5 from "The Nature of Code" by Daniel Shiffman,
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

type game struct{ frameCount int }

func newGame() *game { return &game{} }

func (g *game) Update() error {
	g.frameCount++
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)

	const period = 120
	const amplitude = 200
	x := screenWidth/2 + float32(amplitude*math.Sin(2*math.Pi*float64(g.frameCount)/period))
	y := float32(screenHeight / 2)
	vector.StrokeLine(screen, screenWidth/2, screenHeight/2, x, y, 2, color.Black, true)
	util.Circle(screen, x, y, 24, color.Gray{127}, color.Black, 2)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Simple Harmonic Motion I")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
