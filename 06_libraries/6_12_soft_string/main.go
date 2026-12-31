// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.12 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/verlet"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type game struct {
	particles [20]*verlet.Particle
	springs   []verlet.Spring
}

func newGame() *game {
	const spacing = 10
	g := &game{}
	for i := range g.particles {
		g.particles[i] = verlet.New(screenWidth/2+float32(i)*spacing, 0)
		if i > 0 {
			spring := verlet.Spring{A: g.particles[i-1], B: g.particles[i], Length: spacing, Strength: 0.2}
			g.springs = append(g.springs, spring)
		}
	}
	g.particles[0].Locked = true
	return g
}

func (g *game) Update() error {
	for _, p := range g.particles {
		p.Force.Y = 0.5
		p.Update(0)
	}
	for range 50 {
		for _, spring := range g.springs {
			spring.Relax()
		}
	}
	for _, p := range g.particles {
		p.Constrain(screenWidth, screenHeight)
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.particles[len(g.particles)-1].Move(util.Mouse())
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, spring := range g.springs {
		a, b := spring.A.Position, spring.B.Position
		vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 1, color.Black, true)
	}
	bob := g.particles[len(g.particles)-1].Position
	util.Circle(screen, bob.X, bob.Y, 16, color.Gray{127}, color.Black, 1)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Soft Swinging Pendulum")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
