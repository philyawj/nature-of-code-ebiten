// Copyright 2026 Jordan Philyaw
//
// Port of Example 2.7 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const G = 1

type mover struct {
	mass         float32
	radius       float32
	position     *p5math.Vector
	velocity     *p5math.Vector
	acceleration *p5math.Vector
}

func newMover(x, y, m float32) *mover {
	return &mover{
		mass:         m,
		radius:       m * 8,
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(1, 0),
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
	m.acceleration.Mult(0)
}

func (m *mover) show(screen *ebiten.Image) {
	vector.FillCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, color.NRGBA{127, 127, 127, 127}, true)
	vector.StrokeCircle(screen, float32(m.position.X), float32(m.position.Y), m.radius, 2, color.Black, true)
}

type attractor struct {
	position, dragOffset *p5math.Vector
	mass                 float32
	dragging, rollover   bool
}

func (a *attractor) attract(m *mover) *p5math.Vector {
	force := p5math.SubVectors(a.position, m.position)
	// Bound the distance so the attraction never becomes too strong or too weak.
	distance := max(5, min(25, force.Mag()))
	strength := G * a.mass * m.mass / (distance * distance)
	force.SetMag(strength)
	return force
}

func (a *attractor) handleMouse() {
	x, y := ebiten.CursorPosition()
	mouse := p5math.NewVector(float32(x), float32(y))
	offset := p5math.SubVectors(a.position, mouse)
	a.rollover = offset.Mag() < a.mass
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && a.rollover {
		a.dragging = true
		a.dragOffset = offset
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		a.dragging = false
	}
	if a.dragging {
		a.position = mouse
		a.position.Add(a.dragOffset)
	}
}

func (a *attractor) show(screen *ebiten.Image) {
	fill := color.NRGBA{175, 175, 175, 200}
	if a.dragging {
		fill = color.NRGBA{50, 50, 50, 255}
	} else if a.rollover {
		fill = color.NRGBA{100, 100, 100, 255}
	}
	vector.FillCircle(screen, a.position.X, a.position.Y, a.mass, fill, true)
	vector.StrokeCircle(screen, a.position.X, a.position.Y, a.mass, 4, color.Black, true)
}

type game struct {
	movers    [10]*mover
	attractor *attractor
}

func newGame() *game {
	g := &game{attractor: &attractor{position: p5math.NewVector(screenWidth/2, screenHeight/2), mass: 20}}
	for i := range g.movers {
		g.movers[i] = newMover(rand.Float32()*screenWidth, rand.Float32()*screenHeight, 0.5+rand.Float32()*2.5)
	}
	return g
}

func (g *game) Update() error {
	g.attractor.handleMouse()
	for _, m := range g.movers {
		force := g.attractor.attract(m)
		m.applyForce(force)
		m.update()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	g.attractor.show(screen)
	for _, m := range g.movers {
		m.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Attraction with Many Movers")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
