// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/neural"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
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
	brain          *neural.Network
	alive          bool
	fitness        float64
}

func (p *glider) lift() { p.velocity -= 10 }

func (p *glider) update() {
	p.velocity += 0.5
	p.y += p.velocity
	p.velocity *= 0.95
	if p.y > screenHeight || p.y < 0 {
		p.alive = false
	}
	p.fitness++
}

func (p *glider) show(screen *ebiten.Image) {
	kite := []p5math.Vector{{X: -9}, {Y: -8}, {X: 10}, {Y: 8}}
	util.Polygon(screen, p5math.NewVector(p.x, p.y), 0, color.NRGBA{127, 127, 127, 200}, color.Black, 2, kite...)
}

func newGlider(brain *neural.Network) *glider {
	return &glider{x: 50, y: 120, alive: true, brain: brain}
}

func (p *glider) think(gates []gate) {
	for _, gate := range gates {
		if gate.x+gateWidth <= p.x {
			continue
		}
		inputs := []float64{
			float64(p.y) / screenHeight, float64(p.velocity) / screenHeight,
			float64(gate.top) / screenHeight, float64(gate.x-p.x) / screenWidth,
		}
		// Class zero means lift, class one means coast.
		if p.brain.Classify(inputs) == 0 {
			p.lift()
		}
		break
	}
}

type game struct {
	gliders           []*glider
	gates             []gate
	frame, generation int
}

func newGame() *game {
	g := &game{gates: []gate{newGate()}}
	for range 200 {
		g.gliders = append(g.gliders, newGlider(neural.New(4, 2)))
	}
	return g
}

func (g *game) weightedSelection() *neural.Network {
	choice := rand.Float64()
	for _, p := range g.gliders {
		choice -= p.fitness
		if choice <= 0 {
			return p.brain
		}
	}
	return g.gliders[len(g.gliders)-1].brain
}

func (g *game) reproduce() {
	total := 0.0
	for _, p := range g.gliders {
		total += p.fitness
	}
	for _, p := range g.gliders {
		if total == 0 {
			// No one scored. Give every parent the same chance.
			p.fitness = 1 / float64(len(g.gliders))
		} else {
			p.fitness /= total
		}
	}
	next := make([]*glider, len(g.gliders))
	for i := range next {
		a, b := g.weightedSelection(), g.weightedSelection()
		child := a.Crossover(b)
		child.Mutate(0.01)
		next[i] = newGlider(child)
	}
	g.gliders = next
	g.generation++
}

func (g *game) Update() error {
	for i := range g.gates {
		g.gates[i].x -= 2
	}
	if g.gates[0].x < -gateWidth {
		g.gates = g.gates[1:]
	}
	survivors := 0
	for _, p := range g.gliders {
		if !p.alive {
			continue
		}
		for _, obstacle := range g.gates {
			if obstacle.collides(p.x, p.y) {
				p.alive = false
			}
		}
		p.think(g.gates)
		p.update()
		if p.alive {
			survivors++
		}
	}
	g.frame++
	if g.frame%100 == 0 {
		g.gates = append(g.gates, newGate())
	}
	if survivors == 0 {
		g.reproduce()
		// Keep only the newest gate for the next generation.
		g.gates = g.gates[len(g.gates)-1:]
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, obstacle := range g.gates {
		obstacle.show(screen)
	}
	for _, p := range g.gliders {
		if p.alive {
			p.show(screen)
		}
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Evolving an Obstacle Course Controller")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
