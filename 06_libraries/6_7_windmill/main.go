// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.7 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/rigid"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

func showParticle(screen *ebiten.Image, b *rigid.Body) {
	p, r := b.Position, b.Parts[0].Radius
	util.Circle(screen, p.X, p.Y, r, color.Gray{127}, color.Black, 2)
	tip := b.WorldPoint(rigid.Vec{X: r})
	vector.StrokeLine(screen, p.X, p.Y, tip.X, tip.Y, 2, color.Black, true)
}

type game struct{ bodies []*rigid.Body }

func newGame() *game {
	blade := rigid.New(screenWidth/2, screenHeight-50, rigid.Box(120, 10))
	blade.Pin() // Collisions can turn the blade around its fixed axle.
	return &game{[]*rigid.Body{blade}}
}

func (g *game) Update() error {
	if rand.Float32() < 0.05 {
		particle := rigid.New(screenWidth/2+rand.Float32()*120-60, 0, rigid.Part{Radius: 8})
		particle.Restitution = 0.6
		g.bodies = append(g.bodies, particle)
	}
	rigid.Step(g.bodies, 0.278, nil)
	g.bodies = slices.DeleteFunc(g.bodies, func(b *rigid.Body) bool { return b.Position.Y > screenHeight+8 })
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	blade := g.bodies[0]
	util.Polygon(screen, &blade.Position, blade.Angle, color.Gray{127}, color.Black, 2, blade.Parts[0].Vertices...)
	vector.StrokeLine(screen, blade.Position.X, blade.Position.Y, blade.Position.X, screenHeight, 2, color.Black, true)
	for i := len(g.bodies) - 1; i > 0; i-- {
		showParticle(screen, g.bodies[i])
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Spinning Windmill")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
