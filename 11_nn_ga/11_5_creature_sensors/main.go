// Copyright 2026 Jordan Philyaw
//
// Port of Example 11.5 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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

type sensor struct {
	offset *p5math.Vector
	value  float32
}

func (s *sensor) sense(position *p5math.Vector, treat food) {
	tip := p5math.AddVectors(position, s.offset)
	// A tip at the center reads 1. At the edge of the food it reads 0.
	distance := tip.Dist(treat.position)
	s.value = max(0, 1-distance/treat.radius)
}

type creature struct {
	position *p5math.Vector
	radius   float32
	sensors  [15]sensor
}

func newCreature() *creature {
	c := &creature{radius: 16}
	for i := range c.sensors {
		angle := 2 * math.Pi * float64(i) / float64(len(c.sensors))
		offset := p5math.FromAngle(angle)
		offset.Mult(c.radius * 2)
		c.sensors[i] = sensor{offset: offset}
	}
	return c
}

func (c *creature) show(screen *ebiten.Image) {
	p := c.position
	for _, s := range c.sensors {
		tip := p5math.AddVectors(p, s.offset)
		vector.StrokeLine(screen, p.X, p.Y, tip.X, tip.Y, 1, color.Black, true)
		if s.value > 0 {
			fill := color.NRGBA{255, 255, 255, uint8(s.value * 255)}
			util.Circle(screen, tip.X, tip.Y, 4, fill, color.NRGBA{0, 0, 0, 100}, 1)
		}
	}
	vector.FillCircle(screen, p.X, p.Y, c.radius, color.Black, true)
}

type game struct {
	creature *creature
	food     food
}

func newGame() *game {
	return &game{newCreature(), food{p5math.NewVector(screenWidth/2, screenHeight/2), 32}}
}

func (g *game) Update() error {
	c := g.creature
	c.position = util.Mouse()
	for i := range c.sensors {
		c.sensors[i].sense(c.position, g.food)
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	f := g.food
	vector.FillCircle(screen, f.position.X, f.position.Y, f.radius, color.NRGBA{0, 0, 0, 100}, true)
	g.creature.show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("A Bloop with Sensors")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
