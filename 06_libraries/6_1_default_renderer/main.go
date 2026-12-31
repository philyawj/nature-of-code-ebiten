// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.1 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/rigid"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type game struct{ bodies []*rigid.Body }

func newGame() *game {
	box := rigid.New(100, 100, rigid.Box(50, 50))
	box.Friction = 0.01
	box.Restitution = 0.75
	box.Velocity.X = 5
	box.Spin = 0.1
	ground := rigid.New(screenWidth/2, screenHeight-5, rigid.Box(screenWidth, 10))
	ground.Fix()
	return &game{[]*rigid.Body{box, ground}}
}

func (g *game) Update() error {
	// Matter's default gravity is 0.001 pixels per millisecond squared.
	const tick = 1000.0 / 60
	rigid.Step(g.bodies, 0.001*tick*tick, nil)
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	// Reproduce the default Matter.js wireframe view.
	screen.Fill(color.RGBA{20, 21, 31, 255})
	for _, b := range g.bodies {
		util.Polygon(screen, &b.Position, b.Angle, nil, color.Gray{187}, 1, b.Parts[0].Vertices...)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Matter.js Default Render and Runner")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
