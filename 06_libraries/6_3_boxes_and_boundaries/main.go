// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.3 from "The Nature of Code" by Daniel Shiffman,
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

func newBox(x, y float32) *rigid.Body {
	width, height := 8+rand.Float32()*8, 8+rand.Float32()*8
	box := rigid.New(x, y, rigid.Box(width, height))
	box.Restitution = 0.6
	box.Velocity.X = rand.Float32()*10 - 5
	box.Spin = 0.1
	return box
}

type game struct{ bodies []*rigid.Body }

func newGame() *game {
	left := boundary(screenWidth/4, screenHeight-5, screenWidth/2-50, 10)
	right := boundary(3*screenWidth/4, screenHeight-50, screenWidth/2-50, 10)
	return &game{bodies: []*rigid.Body{left, right}}
}

func (g *game) Update() error {
	rigid.Step(g.bodies, 0.278, nil)
	if rand.Float32() < 0.1 {
		g.bodies = append(g.bodies, newBox(screenWidth/2, 50))
	}
	g.bodies = slices.DeleteFunc(g.bodies, func(b *rigid.Body) bool {
		// The first two corners span the width of the unrotated box.
		corners := b.Parts[0].Vertices
		width := corners[1].X - corners[0].X
		return b.Position.Y > screenHeight+width
	})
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
	ebiten.SetWindowTitle("Falling Boxes Hitting Boundaries")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
