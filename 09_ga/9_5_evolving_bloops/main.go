// Copyright 2026 Jordan Philyaw
//
// Port of Example 9.5 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type bloop struct {
	position                       *p5math.Vector
	gene, health, radius, maxSpeed float32
	xoff, yoff                     float64
}

func newBloop(position *p5math.Vector, gene float32) *bloop {
	// One gene creates a trade-off between size and speed.
	return &bloop{
		position: position,
		gene:     gene,
		health:   200,
		radius:   25 * gene,
		maxSpeed: 15 * (1 - gene),
		xoff:     rand.Float64() * 1000,
		yoff:     rand.Float64() * 1000,
	}
}

func (b *bloop) update() {
	vx := (2*float32(p5math.Noise(b.xoff)) - 1) * b.maxSpeed
	vy := (2*float32(p5math.Noise(b.yoff)) - 1) * b.maxSpeed
	b.xoff += 0.01
	b.yoff += 0.01
	b.position.Add(p5math.NewVector(vx, vy))
	b.health -= 0.2
}

func (b *bloop) borders() {
	p, r := b.position, b.radius
	if p.X < -r {
		p.X = screenWidth + r
	}
	// The original uses the positive radius for the top edge.
	if p.Y < r {
		p.Y = screenHeight + r
	}
	if p.X > screenWidth+r {
		p.X = -r
	}
	if p.Y > screenHeight+r {
		p.Y = -r
	}
}

func (b *bloop) eat(food []*p5math.Vector) []*p5math.Vector {
	for i := len(food) - 1; i >= 0; i-- {
		if b.position.Dist(food[i]) < b.radius*2 {
			b.health += 100
			food = slices.Delete(food, i, i+1)
		}
	}
	return food
}

func (b *bloop) reproduce() *bloop {
	childGene := b.gene
	if rand.Float32() < 0.01 {
		childGene = rand.Float32()
	}
	position := *b.position
	return newBloop(&position, childGene)
}

type game struct {
	bloops        []*bloop
	food          []*p5math.Vector
	previousMouse *p5math.Vector
}

func randomPosition() *p5math.Vector {
	return p5math.NewVector(rand.Float32()*screenWidth, rand.Float32()*screenHeight)
}

func newGame() *game {
	g := &game{}
	for range 20 {
		g.bloops = append(g.bloops, newBloop(randomPosition(), rand.Float32()))
		g.food = append(g.food, randomPosition())
	}
	return g
}

func (g *game) Update() error {
	mouse := util.Mouse()
	pressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	moved := g.previousMouse != nil && *mouse != *g.previousMouse
	if pressed || (moved && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)) {
		position := *mouse
		g.bloops = append(g.bloops, newBloop(&position, rand.Float32()))
	}
	g.previousMouse = mouse
	if rand.Float32() < 0.001 {
		g.food = append(g.food, randomPosition())
	}
	for i := len(g.bloops) - 1; i >= 0; i-- {
		b := g.bloops[i]
		b.update()
		b.borders()
		g.food = b.eat(g.food)
		if b.health < 0 {
			g.food = append(g.food, b.position)
			g.bloops = slices.Delete(g.bloops, i, i+1)
		} else if rand.Float32() < 0.0005 {
			g.bloops = append(g.bloops, b.reproduce())
		}
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, p := range g.food {
		vector.FillRect(screen, p.X-4, p.Y-4, 8, 8, color.Gray{200}, true)
		vector.StrokeRect(screen, p.X-4, p.Y-4, 8, 8, 1, color.Black, true)
	}
	for i := len(g.bloops) - 1; i >= 0; i-- {
		b := g.bloops[i]
		ink := color.NRGBA{0, 0, 0, uint8(min(255, b.health))}
		util.Circle(screen, b.position.X, b.position.Y, b.radius, ink, ink, 1)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("An Evolving Ecosystem")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
