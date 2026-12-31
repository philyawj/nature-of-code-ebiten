// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.11 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ flocking behaviors (https://www.red3d.com/cwr/boids/).

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type boid struct {
	position, velocity, acceleration *p5math.Vector
	radius, maxSpeed, maxForce       float32
}

func newBoid(x, y float32) *boid {
	return &boid{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(rand.Float32()*2-1, rand.Float32()*2-1),
		acceleration: p5math.NewVector(0, 0),
		radius:       3,
		maxSpeed:     3,
		maxForce:     0.05,
	}
}

func (b *boid) steer(desired *p5math.Vector) *p5math.Vector {
	desired.SetMag(b.maxSpeed)
	desired.Sub(b.velocity)
	desired.Limit(b.maxForce)
	return desired
}

func (b *boid) separate(neighbors []*boid) *p5math.Vector {
	sum := p5math.NewVector(0, 0)
	for _, other := range neighbors {
		d := b.position.Dist(other.position)
		if d > 0 && d < 25 {
			away := p5math.SubVectors(b.position, other.position)
			away.SetMag(1 / d)
			sum.Add(away)
		}
	}
	if sum.Mag() > 0 {
		return b.steer(sum)
	}
	return sum
}

func (b *boid) align(neighbors []*boid) *p5math.Vector {
	average := p5math.NewVector(0, 0)
	count := 0
	for _, other := range neighbors {
		d := b.position.Dist(other.position)
		if d > 0 && d < 50 {
			average.Add(other.velocity)
			count++
		}
	}
	if count == 0 {
		return average
	}
	average.Div(float32(count))
	return b.steer(average)
}

func (b *boid) cohere(neighbors []*boid) *p5math.Vector {
	center := p5math.NewVector(0, 0)
	count := 0
	for _, other := range neighbors {
		d := b.position.Dist(other.position)
		if d > 0 && d < 50 {
			center.Add(other.position)
			count++
		}
	}
	if count == 0 {
		return center
	}
	center.Div(float32(count))
	return b.steer(p5math.SubVectors(center, b.position))
}

func (b *boid) flock(neighbors []*boid) {
	separation := b.separate(neighbors)
	alignment := b.align(neighbors)
	cohesion := b.cohere(neighbors)
	separation.Mult(1.5)
	b.acceleration.Add(separation)
	b.acceleration.Add(alignment)
	b.acceleration.Add(cohesion)
}

func (b *boid) update() {
	b.velocity.Add(b.acceleration)
	b.velocity.Limit(b.maxSpeed)
	b.position.Add(b.velocity)
	b.acceleration.Mult(0)
}

func (b *boid) borders() {
	p, r := b.position, b.radius
	if p.X < -r {
		p.X = screenWidth + r
	}
	if p.Y < -r {
		p.Y = screenHeight + r
	}
	if p.X > screenWidth+r {
		p.X = -r
	}
	if p.Y > screenHeight+r {
		p.Y = -r
	}
}

func (b *boid) show(screen *ebiten.Image) {
	angle := b.velocity.Heading()
	r := b.radius
	triangle := []p5math.Vector{{X: r * 2}, {X: -r * 2, Y: -r}, {X: -r * 2, Y: r}}
	util.Polygon(screen, b.position, angle, color.Gray{127}, color.Black, 1, triangle...)
}

type game struct {
	boids         []*boid
	previousMouse *p5math.Vector
}

func newGame() *game {
	g := &game{}
	for range 120 {
		g.boids = append(g.boids, newBoid(screenWidth/2, screenHeight/2))
	}
	return g
}

func (g *game) Update() error {
	mouse := util.Mouse()
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && g.previousMouse != nil && *mouse != *g.previousMouse {
		g.boids = append(g.boids, newBoid(mouse.X, mouse.Y))
	}
	g.previousMouse = mouse
	for _, b := range g.boids {
		b.flock(g.boids)
		b.update()
		b.borders()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, b := range g.boids {
		b.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Flocking")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
