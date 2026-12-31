// Copyright 2026 Jordan Philyaw
//
// Port of Example 2.9 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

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
		radius:       m * 8,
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
	vector.FillCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, color.NRGBA{127, 127, 127, 127}, true)
	vector.StrokeCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, 2, color.Black, true)
}

func (b *body) attract(other *body) *p5math.Vector {
	force := p5math.SubVectors(b.position, other.position)
	distance := max(5, min(25, force.Mag()))
	force.SetMag(G * b.mass * other.mass / (distance * distance))
	return force
}

type game struct{ bodies [10]*body }

func newGame() *game {
	g := &game{}
	for i := range g.bodies {
		g.bodies[i] = newBody(rand.Float32()*screenWidth, rand.Float32()*screenHeight, 0.1+rand.Float32()*1.9)
	}
	return g
}

func (g *game) Update() error {
	for i, b := range g.bodies {
		for j, other := range g.bodies {
			if i != j {
				b.applyForce(other.attract(b))
			}
		}
		b.update()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, b := range g.bodies {
		b.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("n Bodies")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
