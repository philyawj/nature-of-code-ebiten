// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.8 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type game struct{}

func newGame() *game { return &game{} }

func (g *game) Update() error {
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	angle := 0.0
	const amplitude = 100
	const angleVelocity = 0.2
	for x := float32(0); x <= screenWidth; x += 24 {
		y := screenHeight/2 + float32(amplitude*math.Sin(angle))
		util.Circle(screen, x, y, 24, color.NRGBA{127, 127, 127, 127}, color.Black, 2)
		angle += angleVelocity
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Static Wave")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
