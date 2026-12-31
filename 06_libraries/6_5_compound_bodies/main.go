// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.5 from "The Nature of Code" by Daniel Shiffman,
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
	wall.Restitution = 1
	wall.Friction = 0.5
	return wall
}

func newLollipop(x, y float32) *rigid.Body {
	stick := rigid.Box(24, 4)
	candy := rigid.Part{Offset: rigid.Vec{X: 12}, Radius: 8}
	lollipop := rigid.New(x, y, stick, candy)
	lollipop.Restitution = 1
	lollipop.Velocity.X = rand.Float32()*10 - 5
	lollipop.Spin = 0.1
	return lollipop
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
		g.bodies = append(g.bodies, newLollipop(screenWidth/2, 50))
	}
	g.bodies = slices.DeleteFunc(g.bodies, func(b *rigid.Body) bool { return b.Position.Y > screenHeight+8 })
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for i := len(g.bodies) - 1; i >= 0; i-- {
		b := g.bodies[i]
		for _, part := range b.Parts {
			center := b.WorldPoint(part.Offset)
			if part.Radius > 0 {
				util.Circle(screen, center.X, center.Y, part.Radius, color.Gray{200}, color.Black, 1)
			} else {
				weight := float32(1)
				if i < 2 {
					weight = 2
				}
				util.Polygon(screen, &center, b.Angle, color.Gray{127}, color.Black, weight, part.Vertices...)
			}
		}
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Multiple Shapes on One Body")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
