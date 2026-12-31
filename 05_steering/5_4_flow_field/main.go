// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.4 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ steering behaviors (https://www.red3d.com/cwr/steer/FlowFollow.html).

package main

import (
	"image/color"
	"math"
	"math/rand"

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

const resolution = 20

type flowField [screenWidth / resolution][screenHeight / resolution]*p5math.Vector

func (f *flowField) reset() {
	noise := p5math.NewNoiseField()
	for col := range f {
		for row := range f[col] {
			angle := noise.Sample(float64(col)*0.1, float64(row)*0.1) * 2 * math.Pi
			f[col][row] = p5math.FromAngle(angle)
		}
	}
}

func (f *flowField) lookup(position *p5math.Vector) *p5math.Vector {
	col := util.ConstrainToScreen(int(position.X/resolution), len(f))
	row := util.ConstrainToScreen(int(position.Y/resolution), len(f[col]))
	direction := *f[col][row]
	return &direction
}

func (f *flowField) show(screen *ebiten.Image) {
	for col, column := range f {
		for row, direction := range column {
			x := float32(col*resolution + resolution/2)
			y := float32(row*resolution + resolution/2)
			tip := p5math.MultVectors(direction, resolution/2)
			vector.StrokeLine(screen, x, y, x+tip.X, y+tip.Y, 1, color.Black, true)
		}
	}
}

type vehicle struct {
	position, velocity, acceleration *p5math.Vector
	radius, maxSpeed, maxForce       float32
}

func newVehicle(x, y, speed, force float32) *vehicle {
	return &vehicle{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(0, 0),
		acceleration: p5math.NewVector(0, 0),
		radius:       4,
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

func (v *vehicle) show(screen *ebiten.Image) {
	angle := v.velocity.Heading()
	r := v.radius
	triangle := []p5math.Vector{{X: r * 2}, {X: -r * 2, Y: -r}, {X: -r * 2, Y: r}}
	util.Polygon(screen, v.position, angle, color.Gray{127}, color.Black, 2, triangle...)
}

func (v *vehicle) follow(flow *flowField) {
	desired := flow.lookup(v.position)
	desired.Mult(v.maxSpeed)
	steer := p5math.SubVectors(desired, v.velocity)
	steer.Limit(v.maxForce)
	v.applyForce(steer)
}

type game struct {
	flow     flowField
	vehicles [120]*vehicle
	debug    bool
}

func newGame() *game {
	g := &game{debug: true}
	g.flow.reset()
	for i := range g.vehicles {
		x, y := rand.Float32()*screenWidth, rand.Float32()*screenHeight
		speed := 2 + rand.Float32()*3
		force := 0.1 + rand.Float32()*0.4
		g.vehicles[i] = newVehicle(x, y, speed, force)
	}
	return g
}

func (g *game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.debug = !g.debug
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.flow.reset()
	}
	for _, v := range g.vehicles {
		v.follow(&g.flow)
		v.update()
		v.borders()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	if g.debug {
		g.flow.show(screen)
	}
	for _, v := range g.vehicles {
		v.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Flow-Field Following")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
