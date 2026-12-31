// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.11 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Pendulum model from http://www.myphysicslab.com/pendulum1.html.

package main

import (
	"image/color"
	"math"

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

type pendulum struct {
	pivot, bob                                      *p5math.Vector
	length, angle, angleVelocity, angleAcceleration float64
	dragging                                        bool
}

func (p *pendulum) update() {
	if !p.dragging {
		const gravity = 0.4
		p.angleAcceleration = -gravity / p.length * math.Sin(p.angle)
		p.angleVelocity += p.angleAcceleration
		p.angle += p.angleVelocity
		p.angleVelocity *= 0.995
	}
	// Measure the angle from the downward vertical.
	p.bob.X = p.pivot.X + float32(p.length*math.Sin(p.angle))
	p.bob.Y = p.pivot.Y + float32(p.length*math.Cos(p.angle))
}

type game struct{ pendulum *pendulum }

func newGame() *game {
	p := &pendulum{
		pivot:  p5math.NewVector(screenWidth/2, 0),
		bob:    p5math.NewVector(0, 0),
		length: 175,
		angle:  math.Pi / 4,
	}
	return &game{pendulum: p}
}

func (g *game) Update() error {
	p := g.pendulum
	mouse := util.Mouse()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && p.bob.Dist(mouse) < 24 {
		p.dragging = true
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		p.dragging = false
		p.angleVelocity = 0
	}
	p.update()
	if p.dragging {
		direction := p5math.SubVectors(mouse, p.pivot)
		p.angle = math.Atan2(float64(direction.X), float64(direction.Y))
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	p := g.pendulum
	vector.StrokeLine(screen, p.pivot.X, p.pivot.Y, p.bob.X, p.bob.Y, 2, color.Black, true)
	util.Circle(screen, p.bob.X, p.bob.Y, 24, color.Gray{127}, color.Black, 2)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Swinging Pendulum")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
