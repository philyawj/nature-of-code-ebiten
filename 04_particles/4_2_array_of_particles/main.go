// Copyright 2026 Jordan Philyaw
//
// Port of Example 4.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type particle struct {
	position, velocity, acceleration *p5math.Vector
	lifespan                         int
}

func newParticle(x, y float32) *particle {
	return &particle{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(rand.Float32()*2-1, rand.Float32()-1),
		acceleration: p5math.NewVector(0, 0),
		lifespan:     255,
	}
}

func (p *particle) applyForce(force *p5math.Vector) { p.acceleration.Add(force) }

func (p *particle) update() {
	p.applyForce(p5math.NewVector(0, 0.05))
	p.velocity.Add(p.acceleration)
	p.position.Add(p.velocity)
	p.lifespan -= 2
	p.acceleration.Mult(0)
}

func (p *particle) isDead() bool { return p.lifespan < 0 }

func (p *particle) show(screen *ebiten.Image) {
	alpha := uint8(p.lifespan)
	util.Circle(screen, p.position.X, p.position.Y, 4, color.NRGBA{127, 127, 127, alpha}, color.NRGBA{0, 0, 0, alpha}, 2)
}

type game struct{ particles []*particle }

func newGame() *game { return &game{} }

func (g *game) Update() error {
	g.particles = append(g.particles, newParticle(screenWidth/2, 20))
	for i := len(g.particles) - 1; i >= 0; i-- {
		p := g.particles[i]
		p.update()
		if p.isDead() {
			g.particles = slices.Delete(g.particles, i, i+1)
		}
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for i := len(g.particles) - 1; i >= 0; i-- {
		g.particles[i].show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("An Array of Particles")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
