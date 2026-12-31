// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.6 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"
	"math/rand"
	"slices"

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

type food struct {
	position *p5math.Vector
	radius   float32
}

func newFood() *food {
	position := p5math.NewVector(rand.Float32()*screenWidth, rand.Float32()*screenHeight)
	return &food{position: position, radius: 50}
}

type sensor struct {
	offset *p5math.Vector
	value  float64
}

func (s *sensor) sense(position *p5math.Vector, treats []*food) {
	tip := p5math.AddVectors(position, s.offset)
	s.value = 0
	for _, treat := range treats {
		if tip.Dist(treat.position) < treat.radius {
			s.value = 1
			break
		}
	}
}

const sensorCount = 15

const fullSize = 12

type creature struct {
	position, velocity, acceleration *p5math.Vector
	radius, health                   float32
	sensors                          [sensorCount]sensor
	brain                            *neural.Network
}

func newCreature(x, y float32, brain *neural.Network) *creature {
	c := &creature{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(0, 0),
		acceleration: p5math.NewVector(0, 0),
		radius:       fullSize,
		health:       100,
		brain:        brain,
	}
	for i := range c.sensors {
		angle := 2 * math.Pi * float64(i) / sensorCount
		offset := p5math.FromAngle(angle)
		offset.Mult(fullSize * 1.5)
		c.sensors[i] = sensor{offset: offset}
	}
	return c
}

func (c *creature) reproduce() *creature {
	brain := c.brain.Copy()
	brain.Mutate(0.1)
	return newCreature(c.position.X, c.position.Y, brain)
}

func (c *creature) think(treats []*food) {
	var inputs [sensorCount]float64
	for i := range c.sensors {
		c.sensors[i].sense(c.position, treats)
		inputs[i] = c.sensors[i].value
	}
	outputs := c.brain.Predict(inputs[:])
	force := p5math.FromAngle(outputs[0] * 2 * math.Pi)
	force.SetMag(float32(outputs[1]))
	c.acceleration.Add(force)
}

func (c *creature) eat(treats []*food) {
	for i, treat := range treats {
		if c.position.Dist(treat.position) < c.radius+treat.radius {
			c.health += 0.5
			treat.radius -= 0.05
			if treat.radius < 20 {
				treats[i] = newFood()
			}
		}
	}
}

func (c *creature) update() {
	c.velocity.Add(c.acceleration)
	c.velocity.Limit(2)
	c.position.Add(c.velocity)
	c.acceleration.Mult(0)
	c.health -= 0.25
}

func (c *creature) borders() {
	p, r := c.position, c.radius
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

func (c *creature) show(screen *ebiten.Image) {
	ink := color.NRGBA{0, 0, 0, uint8(min(255, c.health*2))}
	p := c.position
	for _, s := range c.sensors {
		tip := p5math.AddVectors(p, s.offset)
		vector.StrokeLine(screen, p.X, p.Y, tip.X, tip.Y, 1, ink, true)
		if s.value > 0 {
			util.Circle(screen, tip.X, tip.Y, 2, color.White, color.NRGBA{0, 0, 0, 100}, 1)
		}
	}
	vector.FillCircle(screen, p.X, p.Y, c.radius, ink, true)
}

type game struct {
	bloops []*creature
	food   []*food
	slider util.TimeSlider
}

func newGame() *game {
	g := &game{slider: util.TimeSlider{Steps: 1}}
	for range 20 {
		b := newCreature(rand.Float32()*screenWidth, rand.Float32()*screenHeight, neural.New(sensorCount, 2))
		g.bloops = append(g.bloops, b)
	}
	for range 8 {
		g.food = append(g.food, newFood())
	}
	return g
}

func (g *game) step() {
	for i := len(g.bloops) - 1; i >= 0; i-- {
		b := g.bloops[i]
		b.think(g.food)
		b.eat(g.food)
		b.update()
		b.borders()
		if b.health < 0 {
			g.bloops = slices.Delete(g.bloops, i, i+1)
		} else if rand.Float64() < 0.001 {
			g.bloops = append(g.bloops, b.reproduce())
		}
	}
}

func (g *game) Update() error {
	g.slider.Update()
	for range g.slider.Steps {
		g.step()
	}
	for _, b := range g.bloops {
		b.radius = max(2, min(fullSize, 2+(fullSize-2)*b.health/100))
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, treat := range g.food {
		p := treat.position
		vector.FillCircle(screen, p.X, p.Y, treat.radius, color.NRGBA{0, 0, 0, 100}, true)
	}
	for _, b := range g.bloops {
		b.show(screen)
	}
	g.slider.Show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("A Neuroevolutionary Ecosystem")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
