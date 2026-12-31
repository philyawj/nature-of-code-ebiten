// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.3 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type mover struct{ position, velocity, acceleration *p5math.Vector }

func (m *mover) update() {
	direction := p5math.SubVectors(util.Mouse(), m.position)
	direction.SetMag(0.5)
	m.acceleration = direction
	m.velocity.Add(m.acceleration)
	m.velocity.Limit(4)
	m.position.Add(m.velocity)
}

func (m *mover) checkEdges() {
	if m.position.X > screenWidth {
		m.position.X = 0
	} else if m.position.X < 0 {
		m.position.X = screenWidth
	}
	if m.position.Y > screenHeight {
		m.position.Y = 0
	} else if m.position.Y < 0 {
		m.position.Y = screenHeight
	}
}

type game struct{ mover *mover }

func newGame() *game {
	return &game{&mover{position: p5math.NewVector(screenWidth/2, screenHeight/2), velocity: p5math.NewVector(0, 0)}}
}

func (g *game) Update() error {
	g.mover.update()
	g.mover.checkEdges()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	angle := g.mover.velocity.Heading()
	corners := []p5math.Vector{{X: -15, Y: -5}, {X: 15, Y: -5}, {X: 15, Y: 5}, {X: -15, Y: 5}}
	util.Polygon(screen, g.mover.position, angle, color.Gray{127}, color.Black, 2, corners...)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Pointing in the Direction of Motion")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
