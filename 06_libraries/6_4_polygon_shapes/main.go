// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.4 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/rigid"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

func boundary(x, y, w, h float32) *rigid.Body {
	wall := rigid.New(x, y, rigid.Box(w, h))
	wall.Fix()
	return wall
}

func newShape(x, y float32) *rigid.Body {
	vertices := []rigid.Vec{
		{X: -10, Y: -10}, {X: 20, Y: -15}, {X: 15, Y: 0}, {X: 0, Y: 10}, {X: -20, Y: 15},
	}
	shape := rigid.New(x, y, rigid.Part{Vertices: vertices})
	shape.Position = rigid.Vec{X: x, Y: y}
	shape.Restitution = 0.2
	shape.Velocity.X = rand.Float32()*10 - 5
	shape.Spin = 0.1
	return shape
}

type game struct{ bodies []*rigid.Body }

func newGame() *game {
	left := boundary(screenWidth/4, screenHeight-5, screenWidth/2-50, 10)
	right := boundary(3*screenWidth/4, screenHeight-50, screenWidth/2-50, 10)
	return &game{bodies: []*rigid.Body{left, right}}
}

func (g *game) Update() error {
	rigid.Step(g.bodies, 0.278, nil)
	if rand.Float32() < 0.025 {
		g.bodies = append(g.bodies, newShape(screenWidth/2, 50))
	}
	g.bodies = slices.DeleteFunc(g.bodies, func(b *rigid.Body) bool { return b.Position.Y > screenHeight+100 })
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for i := len(g.bodies) - 1; i >= 0; i-- {
		b := g.bodies[i]
		for _, part := range b.Parts {
			center := b.WorldPoint(part.Offset)
			util.Polygon(screen, &center, b.Angle, color.Gray{127}, color.Black, 2, part.Vertices...)
		}
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Polygon Shapes")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
