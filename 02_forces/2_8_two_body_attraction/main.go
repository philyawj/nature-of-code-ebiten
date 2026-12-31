// Copyright 2026 Jordan Philyaw
//
// Port of Example 2.8 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const G = 1

type body struct {
	mass         float32
	radius       float32
	position     *p5math.Vector
	velocity     *p5math.Vector
	acceleration *p5math.Vector
}

func newBody(x, y, m float32) *body {
	return &body{
		mass:         m,
		radius:       4 * float32(math.Sqrt(float64(m))),
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(0, 0),
		acceleration: p5math.NewVector(0, 0),
	}
}

func (m *body) applyForce(force *p5math.Vector) {
	f := p5math.DivVectors(force, m.mass)
	m.acceleration.Add(f)
}

func (m *body) update() {
	m.velocity.Add(m.acceleration)
	m.position.Add(m.velocity)
	m.acceleration.Mult(0)
}

func (m *body) show(screen *ebiten.Image) {
	vector.FillCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, color.NRGBA{127, 127, 127, 100}, true)
	vector.StrokeCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, 2, color.Black, true)
}

func (b *body) attract(other *body) {
	force := p5math.SubVectors(b.position, other.position)
	distance := max(5, min(25, force.Mag()))
	force.SetMag(G * b.mass * other.mass / (distance * distance))
	other.applyForce(force)
}

type game struct{ bodyA, bodyB *body }

func newGame() *game {
	a := newBody(320, 40, 8)
	b := newBody(320, 200, 8)
	a.velocity.X = 1
	b.velocity.X = -1
	return &game{a, b}
}

func (g *game) Update() error {
	g.bodyA.attract(g.bodyB)
	g.bodyB.attract(g.bodyA)
	g.bodyA.update()
	g.bodyB.update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	g.bodyA.show(screen)
	g.bodyB.show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Two-Body Attraction")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
