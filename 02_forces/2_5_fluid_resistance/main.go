// Copyright 2026 Jordan Philyaw
//
// Port of Example 2.5 from "The Nature of Code" by Daniel Shiffman,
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
		velocity:     p5math.NewVector(0, 0),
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

func (m *mover) checkEdges() {
	if m.position.Y > screenHeight-m.radius {
		m.velocity.Y *= -0.9
		m.position.Y = screenHeight - m.radius
	}
}

type liquid struct{ x, y, width, height, coefficient float32 }

func (l *liquid) contains(m *mover) bool {
	p := m.position
	return p.X > l.x && p.X < l.x+l.width && p.Y > l.y && p.Y < l.y+l.height
}

func (l *liquid) calculateDrag(m *mover) *p5math.Vector {
	speed := m.velocity.Mag()
	dragMagnitude := l.coefficient * speed * speed
	drag := p5math.MultVectors(m.velocity, -1)
	drag.SetMag(dragMagnitude)
	return drag
}

type game struct {
	movers [9]*mover
	water  liquid
}

func newGame() *game {
	g := &game{water: liquid{0, screenHeight / 2, screenWidth, screenHeight / 2, 0.1}}
	g.reset()
	return g
}

func (g *game) reset() {
	for i := range g.movers {
		g.movers[i] = newMover(float32(40+i*70), 0, 0.5+rand.Float32()*2.5)
	}
}

func (g *game) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.reset()
	}
	for _, m := range g.movers {
		if g.water.contains(m) {
			m.applyForce(g.water.calculateDrag(m))
		}
		gravity := p5math.NewVector(0, 0.1*m.mass)
		m.applyForce(gravity)
		m.update()
		m.checkEdges()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	l := g.water
	vector.FillRect(screen, l.x, l.y, l.width, l.height, color.Gray{220}, false)
	for _, m := range g.movers {
		m.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Fluid Resistance")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
