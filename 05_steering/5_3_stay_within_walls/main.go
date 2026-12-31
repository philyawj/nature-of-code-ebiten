// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.3 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ steering behaviors (https://www.red3d.com/cwr/steer/).

package main

import (
	"image/color"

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

type vehicle struct {
	position, velocity, acceleration *p5math.Vector
	radius, maxSpeed, maxForce       float32
}

func newVehicle(x, y, speed, force float32) *vehicle {
	return &vehicle{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(3, 4),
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

func (v *vehicle) boundaries(offset float32) {
	var desired *p5math.Vector
	if v.position.X < offset {
		desired = p5math.NewVector(v.maxSpeed, v.velocity.Y)
	} else if v.position.X > screenWidth-offset {
		desired = p5math.NewVector(-v.maxSpeed, v.velocity.Y)
	}
	if v.position.Y < offset {
		desired = p5math.NewVector(v.velocity.X, v.maxSpeed)
	} else if v.position.Y > screenHeight-offset {
		desired = p5math.NewVector(v.velocity.X, -v.maxSpeed)
	}
	if desired == nil {
		return
	}
	desired.SetMag(v.maxSpeed)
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

const offset = 25

type game struct {
	vehicle *vehicle
	debug   bool
}

func newGame() *game { return &game{newVehicle(screenWidth/2, screenHeight/2, 3, 0.15), true} }

func (g *game) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.debug = !g.debug
	}
	g.vehicle.boundaries(offset)
	g.vehicle.update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	if g.debug {
		vector.StrokeRect(screen, offset, offset, screenWidth-2*offset, screenHeight-2*offset, 1, color.Black, true)
	}
	g.vehicle.show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("“Stay Within Walls” Steering Behavior")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
