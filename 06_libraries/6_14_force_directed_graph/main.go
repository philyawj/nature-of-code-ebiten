// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.14 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/verlet"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

// Shiffman's force-directed graph was based on the fidgen project
// (http://code.google.com/p/fidgen/).
type cluster struct {
	particles []*verlet.Particle
	springs   []verlet.Spring
}

func newCluster() *cluster {
	c := &cluster{}
	count := 2 + rand.Intn(18)
	length := 10 + rand.Float32()*(screenHeight/2-10)
	for range count {
		x := screenWidth/2 + rand.Float32()*2 - 1
		y := screenHeight/2 + rand.Float32()*2 - 1
		c.particles = append(c.particles, verlet.New(x, y))
	}
	// Connect every pair once.
	for i, a := range c.particles {
		for _, b := range c.particles[i+1:] {
			c.springs = append(c.springs, verlet.Spring{A: a, B: b, Length: length, Strength: 0.01})
		}
	}
	return c
}

type game struct {
	cluster                        *cluster
	frame                          int
	showParticles, showConnections bool
}

func newGame() *game { return &game{cluster: newCluster(), showParticles: true, showConnections: true} }

func (g *game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		g.showConnections = !g.showConnections
		if !g.showConnections {
			g.showParticles = true
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		g.showParticles = !g.showParticles
		if !g.showParticles {
			g.showConnections = true
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyN) {
		g.cluster = newCluster()
	}
	for _, p := range g.cluster.particles {
		p.Update(0)
	}
	for range 50 {
		for _, s := range g.cluster.springs {
			s.Relax()
		}
	}
	g.frame++
	if g.frame%120 == 0 {
		g.cluster = newCluster()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	if g.showParticles {
		for _, p := range g.cluster.particles {
			util.Circle(screen, p.Position.X, p.Position.Y, 4, color.Gray{127}, color.Black, 1)
		}
	}
	if g.showConnections {
		for _, s := range g.cluster.springs {
			a, b := s.A.Position, s.B.Position
			vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 2, color.NRGBA{0, 0, 0, 150}, true)
		}
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Cluster")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
