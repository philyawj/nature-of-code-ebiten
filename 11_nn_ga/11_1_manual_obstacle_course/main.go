// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.1 from "The Nature of Code" by Daniel Shiffman,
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
	"github.com/philyawj/nature-of-code-ebiten/util"
	"github.com/philyawj/nature-of-code-ebiten/util/label"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const (
	gateWidth = 20
	gap       = 100
)

type gate struct{ x, top float32 }

func newGate() gate { return gate{x: screenWidth, top: rand.Float32() * (screenHeight - gap)} }

func (g gate) collides(x, y float32) bool {
	outsideOpening := y < g.top || y > g.top+gap
	betweenEdges := x > g.x && x < g.x+gateWidth
	return outsideOpening && betweenEdges
}

func (g gate) show(screen *ebiten.Image) {
	// A pair of striped barriers marks the opening.
	bottom := g.top + gap
	vector.FillRect(screen, g.x, 0, gateWidth, g.top, color.Gray{36}, true)
	vector.FillRect(screen, g.x, bottom, gateWidth, screenHeight-bottom, color.Gray{36}, true)
	vector.FillRect(screen, g.x, g.top-6, gateWidth, 2, color.White, true)
	vector.FillRect(screen, g.x, bottom+4, gateWidth, 2, color.White, true)
}

type glider struct {
	x, y, velocity float32
}

func (p *glider) lift() { p.velocity -= 10 }

func (p *glider) update() {
	p.velocity += 0.5
	p.y += p.velocity
	p.velocity *= 0.95
	if p.y > screenHeight {
		p.y = screenHeight
		p.velocity = 0
	}
}

func (p *glider) show(screen *ebiten.Image) {
	kite := []p5math.Vector{{X: -9}, {Y: -8}, {X: 10}, {Y: 8}}
	util.Polygon(screen, p5math.NewVector(p.x, p.y), 0, color.Gray{127}, color.Black, 2, kite...)
}

type game struct {
	pilot     glider
	gates     []gate
	frame     int
	collision *gate
}

func newGame() *game { return &game{pilot: glider{x: 50, y: 120}, gates: []gate{newGate()}} }

func (g *game) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.pilot.lift()
	}
	g.collision = nil
	for i := range g.gates {
		obstacle := &g.gates[i]
		obstacle.x -= 2
		if obstacle.collides(g.pilot.x, g.pilot.y) {
			g.collision = obstacle
		}
	}
	if g.gates[0].x < -gateWidth {
		g.gates = g.gates[1:]
	}
	g.pilot.update()
	g.frame++
	if g.frame%100 == 0 {
		g.gates = append(g.gates, newGate())
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, obstacle := range g.gates {
		obstacle.show(screen)
	}
	if g.collision != nil {
		label.Draw(screen, "OOPS!", float64(g.collision.x), float64(g.collision.top)+20, 12, color.Black)
	}
	g.pilot.show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Manual Obstacle Course")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
