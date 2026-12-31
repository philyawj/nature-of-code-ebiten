// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type mover struct {
	angle                            float64
	angleVelocity, angleAcceleration float32
	mass                             float32
	radius                           float32
	position                         *p5math.Vector
	velocity                         *p5math.Vector
	acceleration                     *p5math.Vector
}

func newMover(x, y, m float32) *mover {
	return &mover{
		mass:         m,
		radius:       m * 8,
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(rand.Float32()*2-1, rand.Float32()*2-1),
		acceleration: p5math.NewVector(0, 0),
	}
}

func (m *mover) applyForce(force *p5math.Vector) {
	f := p5math.DivVectors(force, m.mass)
	m.acceleration.Add(f)
}

func (m *mover) update() {
	m.velocity.Add(m.acceleration)
	m.position.Add(m.velocity)
	m.angleAcceleration = m.acceleration.X / 10
	m.angleVelocity += m.angleAcceleration
	m.angleVelocity = max(-0.1, min(0.1, m.angleVelocity))
	m.angle += float64(m.angleVelocity)
	m.acceleration.Mult(0)
}

func (m *mover) show(screen *ebiten.Image) {
	vector.FillCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, color.NRGBA{127, 127, 127, 127}, true)
	vector.StrokeCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, 2, color.Black, true)
	radius := p5math.FromAngle(m.angle)
	radius.Mult(m.radius)
	radius.Add(m.position)
	vector.StrokeLine(screen, m.position.X, m.position.Y, radius.X, radius.Y, 2, color.Black, true)
}

type attractor struct {
	position *p5math.Vector
	mass     float32
}

func (a *attractor) attract(m *mover) *p5math.Vector {
	force := p5math.SubVectors(a.position, m.position)
	distance := max(5, min(25, force.Mag()))
	force.SetMag(a.mass * m.mass / (distance * distance))
	return force
}

type game struct {
	movers    [20]*mover
	attractor attractor
}

func newGame() *game {
	g := &game{attractor: attractor{p5math.NewVector(screenWidth/2, screenHeight/2), 20}}
	for i := range g.movers {
		g.movers[i] = newMover(rand.Float32()*screenWidth, rand.Float32()*screenHeight, 0.1+rand.Float32()*1.9)
	}
	return g
}

func (g *game) Update() error {
	for _, m := range g.movers {
		m.applyForce(g.attractor.attract(m))
		m.update()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	a := g.attractor
	util.Circle(screen, a.position.X, a.position.Y, a.mass, color.NRGBA{175, 175, 175, 200}, color.Black, 1)
	for _, m := range g.movers {
		m.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Forces with (Arbitrary) Angular Motion")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
