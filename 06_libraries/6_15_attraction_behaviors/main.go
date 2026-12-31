// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.15 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/verlet"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

// The strength falls to zero at the edge of the behavior's radius.
func attract(p, source *verlet.Particle, radius, strength float32) {
	delta := p5math.SubVectors(&source.Position, &p.Position)
	distanceSquared := delta.Dot(delta)
	if distanceSquared < radius*radius {
		delta.SetMag(strength * (1 - distanceSquared/(radius*radius)))
		p.Force.Add(delta)
	}
}

type game struct {
	particles [50]*verlet.Particle
	attractor *verlet.Particle
}

func newGame() *game {
	g := &game{attractor: verlet.New(screenWidth/2, screenHeight/2)}
	for i := range g.particles {
		g.particles[i] = verlet.New(rand.Float32()*screenWidth, rand.Float32()*screenHeight)
	}
	return g
}

func (g *game) Update() error {
	for _, p := range g.particles {
		for _, other := range g.particles {
			if p != other {
				attract(p, other, 8, -2)
			}
		}
		attract(p, g.attractor, screenWidth, 0.1)
		attract(p, g.attractor, 20, -5)
		attract(g.attractor, p, 8, -2)
	}
	for _, p := range g.particles {
		p.Update(0.01)
		p.Constrain(screenWidth, screenHeight)
	}
	g.attractor.Locked = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if g.attractor.Locked {
		g.attractor.Move(util.Mouse())
	}
	g.attractor.Update(0.01)
	g.attractor.Constrain(screenWidth, screenHeight)
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	a := g.attractor.Position
	util.Circle(screen, a.X, a.Y, 16, color.Black, color.Black, 1)
	for _, p := range g.particles {
		util.Circle(screen, p.Position.X, p.Position.Y, 4, color.Gray{127}, color.Black, 1)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Attraction (and Repulsion) Behaviors")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
