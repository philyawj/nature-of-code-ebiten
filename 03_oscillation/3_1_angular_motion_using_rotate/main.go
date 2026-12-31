// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.1 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type game struct{ angle, angleVelocity float64 }

func newGame() *game { return &game{} }

func (g *game) Update() error {

	const angleAcceleration = 0.0001
	g.angleVelocity += angleAcceleration
	g.angle += g.angleVelocity
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	center := p5math.NewVector(screenWidth/2, screenHeight/2)
	arm := p5math.NewVector(60, 0)
	arm.Rotate(g.angle)
	a := p5math.SubVectors(center, arm)
	b := p5math.AddVectors(center, arm)
	vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 2, color.Black, true)
	util.Circle(screen, a.X, a.Y, 8, color.Gray{127}, color.Black, 2)
	util.Circle(screen, b.X, b.Y, 8, color.Gray{127}, color.Black, 2)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Angular Motion Using rotate()")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
