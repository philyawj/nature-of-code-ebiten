// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ steering behaviors (https://www.red3d.com/cwr/steer/).

package main

import (
	"image/color"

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
		velocity:     p5math.NewVector(0, -2),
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

func (v *vehicle) arrive(target *p5math.Vector) {
	desired := p5math.SubVectors(target, v.position)
	distance := desired.Mag()
	if distance < 100 {
		speed := p5math.MapRange(float64(distance), 0, 100, 0, float64(v.maxSpeed))
		desired.SetMag(float32(speed))
	} else {
		desired.SetMag(v.maxSpeed)
	}
	steer := p5math.SubVectors(desired, v.velocity)
	steer.Limit(v.maxForce)
	v.applyForce(steer)
}

func (v *vehicle) show(screen *ebiten.Image) {
	angle := v.velocity.Heading()
	r := v.radius
	triangle := []p5math.Vector{{X: r * 2}, {X: -r * 2, Y: -r}, {X: -r * 2, Y: r}}
	util.Polygon(screen, v.position, angle, color.Gray{127}, color.Black, 2, triangle...)
}

type game struct {
	vehicle *vehicle
	target  *p5math.Vector
}

func newGame() *game { return &game{vehicle: newVehicle(screenWidth/2, screenHeight/2, 4, 0.1)} }

func (g *game) Update() error {
	g.target = util.Mouse()
	g.vehicle.arrive(g.target)
	g.vehicle.update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	util.Circle(screen, g.target.X, g.target.Y, 24, color.Gray{127}, color.Black, 2)
	g.vehicle.show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Arriving at a Target")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
