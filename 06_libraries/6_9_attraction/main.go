// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.9 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/rigid"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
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

type game struct {
	bodies    []*rigid.Body
	attractor *rigid.Body
}

func newGame() *game {
	g := &game{}
	for range 100 {
		mover := rigid.New(rand.Float32()*screenWidth, rand.Float32()*screenHeight, rigid.Part{Radius: 4 + rand.Float32()*4})
		mover.Restitution = 1
		mover.Air = 0
		mover.Velocity = *p5math.Random2D()
		mover.Velocity.Mult(2)
		g.bodies = append(g.bodies, mover)
	}
	g.attractor = rigid.New(screenWidth/2, screenHeight/2, rigid.Part{Radius: 32})
	g.attractor.Fix()
	g.bodies = append(g.bodies, g.attractor)
	return g
}

func attract(attractor, mover *rigid.Body) {
	force := p5math.SubVectors(&attractor.Position, &mover.Position)
	distance := max(5, min(25, force.Mag()))
	force.SetMag(0.02 * mover.Mass / (distance * distance))
	// Convert Matter's acceleration in pixels/ms² to a velocity change per tick.
	const tick = 1000.0 / 60
	force.Mult(tick * tick / mover.Mass)
	mover.Velocity.Add(force)
}

func (g *game) Update() error {
	rigid.Step(g.bodies, 0, nil)
	for _, mover := range g.bodies {
		if mover != g.attractor {
			attract(g.attractor, mover)
		}
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, mover := range g.bodies {
		if mover != g.attractor {
			showParticle(screen, mover)
		}
	}
	util.Circle(screen, g.attractor.Position.X, g.attractor.Position.Y, 32, color.Black, color.Black, 2)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Attraction with Matter.js")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
