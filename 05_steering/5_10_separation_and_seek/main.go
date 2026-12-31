// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.10 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ steering behaviors (https://www.red3d.com/cwr/steer/).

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

type vehicle struct {
	position, velocity, acceleration *p5math.Vector
	radius, maxSpeed, maxForce       float32
}

func newVehicle(x, y, speed, force float32) *vehicle {
	return &vehicle{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(0, 0),
		acceleration: p5math.NewVector(0, 0),
		radius:       6,
		maxSpeed:     speed,
		maxForce:     force,
	}
}

func (v *vehicle) update() {
	v.velocity.Add(v.acceleration)
	v.velocity.Limit(v.maxSpeed)
	v.position.Add(v.velocity)
	v.acceleration.Mult(0)
}

func (v *vehicle) applyForce(force *p5math.Vector) { v.acceleration.Add(force) }

func (v *vehicle) borders() {
	p, r := v.position, v.radius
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

func (v *vehicle) separate(vehicles []*vehicle) *p5math.Vector {
	desiredSeparation := v.radius * 2
	sum := p5math.NewVector(0, 0)
	count := 0
	for _, other := range vehicles {
		distance := v.position.Dist(other.position)
		if distance > 0 && distance < desiredSeparation {
			difference := p5math.SubVectors(v.position, other.position)
			difference.SetMag(1 / distance)
			sum.Add(difference)
			count++
		}
	}
	if count > 0 {
		sum.Div(float32(count))
		sum.SetMag(v.maxSpeed)
		sum.Sub(v.velocity)
		sum.Limit(v.maxForce)
	}
	return sum
}

func (v *vehicle) seek(target *p5math.Vector) *p5math.Vector {
	desired := p5math.SubVectors(target, v.position)
	desired.SetMag(v.maxSpeed)
	steer := p5math.SubVectors(desired, v.velocity)
	steer.Limit(v.maxForce)
	return steer
}

func (v *vehicle) applyBehaviors(vehicles []*vehicle, mouse *p5math.Vector) {
	separation := v.separate(vehicles)
	seek := v.seek(mouse)
	separation.Mult(1.5)
	seek.Mult(0.5)
	v.applyForce(separation)
	v.applyForce(seek)
}

type game struct {
	vehicles []*vehicle
}

func newGame() *game {
	g := &game{}
	for range 50 {
		g.vehicles = append(g.vehicles, newVehicle(rand.Float32()*screenWidth, rand.Float32()*screenHeight, 3, 0.2))
	}
	return g
}

func (g *game) Update() error {
	mouse := util.Mouse()

	for _, v := range g.vehicles {
		v.applyBehaviors(g.vehicles, mouse)
		v.update()
		v.borders()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, v := range g.vehicles {
		util.Circle(screen, v.position.X, v.position.Y, 6, color.Gray{127}, color.Black, 2)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Combining Steering Behaviors (Seek and Separate)")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
