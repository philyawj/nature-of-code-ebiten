// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.4 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/neural"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
	"github.com/philyawj/nature-of-code-ebiten/util/label"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const lifeSpan = 250

type glow struct {
	position   *p5math.Vector
	xoff, yoff float64
}

func (g *glow) update() {
	g.position.X = float32(p5math.Noise(g.xoff)) * screenWidth
	g.position.Y = float32(p5math.Noise(g.yoff)) * screenHeight
	g.xoff += 0.01
	g.yoff += 0.01
}

type creature struct {
	position, velocity, acceleration *p5math.Vector
	brain                            *neural.Network
	maxSpeed                         float32
	fitness                          float64
}

func newCreature(brain *neural.Network) *creature {
	return &creature{
		position:     p5math.NewVector(rand.Float32()*screenWidth, rand.Float32()*screenHeight),
		velocity:     p5math.NewVector(0, 0),
		acceleration: p5math.NewVector(0, 0),
		brain:        brain,
		maxSpeed:     4,
	}
}

func (c *creature) seek(target *glow) {
	direction := p5math.SubVectors(target.position, c.position)
	distance := direction.Mag() / screenWidth
	direction.Normalize()
	inputs := []float64{
		float64(direction.X), float64(direction.Y), float64(distance),
		float64(c.velocity.X / c.maxSpeed), float64(c.velocity.Y / c.maxSpeed),
	}
	outputs := c.brain.Predict(inputs)
	force := p5math.FromAngle(outputs[0] * 2 * math.Pi)
	force.SetMag(float32(outputs[1]))
	c.acceleration.Add(force)
}

func (c *creature) update(target *glow) {
	c.velocity.Add(c.acceleration)
	c.velocity.Limit(c.maxSpeed)
	c.position.Add(c.velocity)
	c.acceleration.Mult(0)
	// Each cycle touching the glow earns a point.
	if c.position.Dist(target.position) < 4+24 {
		c.fitness++
	}
}

func (c *creature) show(screen *ebiten.Image) {
	triangle := []p5math.Vector{{X: 8}, {X: -8, Y: -4}, {X: -8, Y: 4}}
	util.Polygon(screen, c.position, c.velocity.Heading(), color.Gray{127}, color.Black, 1, triangle...)
}

type game struct {
	creatures         []*creature
	glow              *glow
	slider            util.TimeSlider
	cycle, generation int
}

func newGame() *game {
	g := &game{glow: &glow{position: p5math.NewVector(0, 0), yoff: 1000}, slider: util.TimeSlider{Steps: 1}}
	for range 50 {
		g.creatures = append(g.creatures, newCreature(neural.New(5, 2)))
	}
	return g
}

func (g *game) weightedSelection() *neural.Network {
	choice := rand.Float64()
	for _, p := range g.creatures {
		choice -= p.fitness
		if choice <= 0 {
			return p.brain
		}
	}
	return g.creatures[len(g.creatures)-1].brain
}

func (g *game) reproduce() {
	total := 0.0
	for _, p := range g.creatures {
		total += p.fitness
	}
	for _, p := range g.creatures {
		if total == 0 {
			// No one scored. Give every parent the same chance.
			p.fitness = 1 / float64(len(g.creatures))
		} else {
			p.fitness /= total
		}
	}
	next := make([]*creature, len(g.creatures))
	for i := range next {
		a, b := g.weightedSelection(), g.weightedSelection()
		child := a.Crossover(b)
		child.Mutate(0.1)
		next[i] = newCreature(child)
	}
	g.creatures = next
	g.generation++
}

func (g *game) Update() error {
	g.slider.Update()
	for range g.slider.Steps {
		for _, c := range g.creatures {
			c.seek(g.glow)
			c.update(g.glow)
		}
		g.glow.update()
		g.cycle++
	}
	if g.cycle > lifeSpan {
		g.reproduce()
		g.cycle = 0
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	p := g.glow.position
	util.Circle(screen, p.X, p.Y, 24, color.Gray{200}, color.Black, 2)
	for _, c := range g.creatures {
		c.show(screen)
	}
	label.Draw(screen, fmt.Sprintf("Generation #: %d", g.generation), 10, 18, 12, color.Black)
	label.Draw(screen, fmt.Sprintf("Cycles left: %d", lifeSpan-g.cycle), 10, 36, 12, color.Black)
	g.slider.Show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Dynamic Neuroevolutionary Steering")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
