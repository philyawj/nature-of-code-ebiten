// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.10 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/rigid"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

func boundary(x, y, w, h float32) *rigid.Body {
	wall := rigid.New(x, y, rigid.Box(w, h))
	wall.Fix()
	return wall
}

func showParticle(screen *ebiten.Image, b *rigid.Body, fill color.Color) {
	p, r := b.Position, b.Parts[0].Radius
	util.Circle(screen, p.X, p.Y, r, fill, color.Black, 2)
	tip := b.WorldPoint(rigid.Vec{X: r})
	vector.StrokeLine(screen, p.X, p.Y, tip.X, tip.Y, 2, color.Black, true)
}

type pair struct{ a, b *rigid.Body }

type game struct {
	wall     *rigid.Body
	bodies   []*rigid.Body
	colors   map[*rigid.Body]color.Color
	touching map[pair]bool
}

func newGame() *game {
	wall := boundary(screenWidth/2, screenHeight-5, screenWidth, 10)
	return &game{wall: wall, bodies: []*rigid.Body{wall}, colors: make(map[*rigid.Body]color.Color)}
}

func (g *game) collisionStart(a, b *rigid.Body) {
	if a == g.wall || b == g.wall {
		return
	}
	for _, particle := range []*rigid.Body{a, b} {
		g.colors[particle] = color.RGBA{uint8(100 + rand.Intn(155)), 0, uint8(100 + rand.Intn(155)), 255}
	}
}

func (g *game) Update() error {
	if rand.Float32() < 0.05 {
		p := rigid.New(rand.Float32()*screenWidth, 0, rigid.Part{Radius: 4 + rand.Float32()*4})
		p.Restitution = 0.6
		g.bodies = append(g.bodies, p)
		g.colors[p] = color.Gray{127}
	}
	// A persistent contact should fire just one collisionStart event.
	current := make(map[pair]bool)
	rigid.Step(g.bodies, 0.278, func(a, b *rigid.Body) {
		contact := pair{a, b}
		if !current[contact] && !g.touching[contact] {
			g.collisionStart(a, b)
		}
		current[contact] = true
	})
	g.touching = current
	g.bodies = slices.DeleteFunc(g.bodies, func(b *rigid.Body) bool {
		if b != g.wall && b.Position.Y > screenHeight+b.Parts[0].Radius {
			delete(g.colors, b)
			return true
		}
		return false
	})
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for i := len(g.bodies) - 1; i > 0; i-- {
		b := g.bodies[i]
		showParticle(screen, b, g.colors[b])
	}
	util.Polygon(screen, &g.wall.Position, 0, color.Gray{127}, nil, 0, g.wall.Parts[0].Vertices...)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Collision Events")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
