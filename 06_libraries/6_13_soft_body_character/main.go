// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.13 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// See also The Coding Train’s soft body at https://thecodingtrain.com/challenges/177-soft-body-character.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/verlet"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type game struct {
	particles []*verlet.Particle
	springs   []verlet.Spring
}

func (g *game) connect(i, j int) {
	a, b := g.particles[i], g.particles[j]
	length := a.Position.Dist(&b.Position)
	g.springs = append(g.springs, verlet.Spring{A: a, B: b, Length: length, Strength: 0.01})
}

func newGame() *game {
	g := &game{particles: []*verlet.Particle{
		verlet.New(200, 25), verlet.New(400, 25), verlet.New(350, 125),
		verlet.New(400, 225), verlet.New(200, 225), verlet.New(250, 125),
	}}
	for i := range g.particles {
		g.connect(i, (i+1)%len(g.particles))
	}
	// Brace the waist and both diagonals.
	g.connect(5, 2)
	g.connect(0, 3)
	g.connect(1, 4)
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
		g.particles[0].Move(util.Mouse())
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)

	var outline []p5math.Vector
	for _, p := range g.particles {
		outline = append(outline, p.Position)
	}
	util.Polygon(screen, p5math.NewVector(0, 0), 0, color.Gray{127}, color.Black, 2, outline...)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Soft-Body Character")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
