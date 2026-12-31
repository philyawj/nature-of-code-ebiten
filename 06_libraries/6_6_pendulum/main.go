// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.6 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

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

type pendulum struct {
	anchor, bob *rigid.Body
	length      float32
}

func newPendulum(x, y, length float32) *pendulum {
	anchor := rigid.New(x, y, rigid.Part{Radius: 12})
	anchor.Fix()
	bob := rigid.New(x+length, y-length, rigid.Part{Radius: 12})
	bob.Restitution = 0.6
	return &pendulum{anchor, bob, length}
}

func (p *pendulum) constrain() {
	// Restore the arm length and remove velocity along the arm.
	arm := p5math.SubVectors(&p.bob.Position, &p.anchor.Position)
	arm.SetMag(p.length)
	p.bob.Position = *p5math.AddVectors(&p.anchor.Position, arm)
	arm.Normalize()
	radial := p5math.MultVectors(arm, p.bob.Velocity.Dot(arm))
	p.bob.Velocity.Sub(radial)
}

type game struct{ pendulum *pendulum }

func newGame() *game { return &game{newPendulum(screenWidth/2, 10, 100)} }

func (g *game) Update() error {
	p := g.pendulum
	rigid.Step([]*rigid.Body{p.anchor, p.bob}, 0.278, nil)
	p.constrain()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	p := g.pendulum
	a, b := p.anchor.Position, p.bob.Position
	vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 2, color.Black, true)
	showParticle(screen, p.anchor)
	showParticle(screen, p.bob)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Matter.js Pendulum")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
