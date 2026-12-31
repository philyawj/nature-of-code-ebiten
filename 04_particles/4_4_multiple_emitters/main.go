// Copyright 2026 Jordan Philyaw
//
// Port of Example 4.4 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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

type emitter struct {
	origin    *p5math.Vector
	particles []*particle
}

func (e *emitter) addParticle() {
	e.particles = append(e.particles, newParticle(e.origin.X, e.origin.Y))
}

func (e *emitter) update() {
	// Walk backward so removing a dead particle doesn't skip its neighbor.
	for i := len(e.particles) - 1; i >= 0; i-- {
		p := e.particles[i]
		p.update()
		if p.isDead() {
			e.particles = slices.Delete(e.particles, i, i+1)
		}
	}
}

func (e *emitter) show(screen *ebiten.Image) {
	// A particle added after update hasn't taken its first step yet.
	lastUpdated := len(e.particles) - 2
	for i := lastUpdated; i >= 0; i-- {
		e.particles[i].show(screen)
	}
}

type game struct{ emitters []*emitter }

func newGame() *game { return &game{} }

func (g *game) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.emitters = append(g.emitters, &emitter{origin: util.Mouse()})
	}
	for _, e := range g.emitters {
		e.update()
		e.addParticle()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, e := range g.emitters {
		e.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("A System of Systems")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
