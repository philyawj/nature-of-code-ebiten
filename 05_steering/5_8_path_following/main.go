// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.8 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ steering behaviors (https://www.red3d.com/cwr/steer/PathFollow.html).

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

type path struct {
	points []*p5math.Vector
	radius float32
}

func (p *path) addPoint(x, y float32) { p.points = append(p.points, p5math.NewVector(x, y)) }

func newPath() *path {
	p := &path{radius: 20}
	p.addPoint(-20, screenHeight/2)
	p.addPoint(rand.Float32()*screenWidth/2, rand.Float32()*screenHeight)
	p.addPoint(screenWidth/2+rand.Float32()*screenWidth/2, rand.Float32()*screenHeight)
	p.addPoint(screenWidth+20, screenHeight/2)
	return p
}

func (p *path) show(screen *ebiten.Image) {
	for i := 1; i < len(p.points); i++ {
		a, b := p.points[i-1], p.points[i]
		vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, p.radius*2, color.Gray{200}, true)
		vector.FillCircle(screen, b.X, b.Y, p.radius, color.Gray{200}, true)
	}
	for i := 1; i < len(p.points); i++ {
		a, b := p.points[i-1], p.points[i]
		vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 1, color.Black, true)
	}
}

type vehicle struct {
	position, velocity, acceleration *p5math.Vector
	predictionStart, drawPosition    p5math.Vector
	future, normal, target           *p5math.Vector
	outside                          bool
	radius, maxSpeed, maxForce       float32
}

func newVehicle(x, y, speed, force float32) *vehicle {
	return &vehicle{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(2, 0),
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

func (v *vehicle) seek(target *p5math.Vector) {
	desired := p5math.SubVectors(target, v.position)
	if desired.Mag() == 0 {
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
	util.Polygon(screen, &v.drawPosition, angle, color.Gray{127}, color.Black, 2, triangle...)
}

// Project the future position onto the line through a and b.
func normalPoint(position, a, b *p5math.Vector) *p5math.Vector {
	ap := p5math.SubVectors(position, a)
	ab := p5math.SubVectors(b, a)
	ab.Normalize()
	ab.Mult(ap.Dot(ab))
	return p5math.AddVectors(a, ab)
}

func (v *vehicle) follow(p *path) {
	future := *v.velocity
	future.SetMag(50)
	future.Add(v.position)
	v.future = &future
	closest := float32(math.Inf(1))
	for i := 1; i < len(p.points); i++ {
		a, b := p.points[i-1], p.points[i]
		normal := normalPoint(&future, a, b)
		// The path runs left to right. Aim for the endpoint beyond a segment.
		if normal.X < a.X || normal.X > b.X {
			normal = b
		}
		distance := future.Dist(normal)
		if distance < closest {
			closest = distance
			v.normal = normal
			along := p5math.SubVectors(b, a)
			along.SetMag(10)
			v.target = p5math.AddVectors(normal, along)
		}
	}
	v.outside = closest > p.radius
	if v.outside {
		v.seek(v.target)
	}
}

func (v *vehicle) showPrediction(screen *ebiten.Image) {
	a, b := v.future, v.normal
	vector.StrokeLine(screen, v.predictionStart.X, v.predictionStart.Y, a.X, a.Y, 1, color.Black, true)
	vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 1, color.Black, true)
	util.Circle(screen, a.X, a.Y, 2, color.Gray{127}, color.Black, 1)
	util.Circle(screen, b.X, b.Y, 2, color.Gray{127}, color.Black, 1)
	var fill color.Color = color.Gray{127}
	if v.outside {
		fill = color.RGBA{255, 0, 0, 255}
	}
	vector.FillCircle(screen, v.target.X, v.target.Y, 4, fill, true)
}

type game struct {
	path     *path
	vehicles [2]*vehicle
	debug    bool
}

func newGame() *game {
	return &game{
		path:     newPath(),
		debug:    true,
		vehicles: [2]*vehicle{newVehicle(0, screenHeight/2, 2, 0.04), newVehicle(0, screenHeight/2, 3, 0.1)},
	}
}

func (g *game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.debug = !g.debug
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.path = newPath()
	}
	points := g.path.points
	start, end := points[0], points[len(points)-1]
	for _, v := range g.vehicles {
		// p5 draws the prediction before moving and the vehicle before wrapping.
		v.predictionStart = *v.position
		v.follow(g.path)
		v.update()
		v.drawPosition = *v.position
		if v.position.X > end.X+v.radius {
			v.position.X = start.X - v.radius
			v.position.Y += start.Y - end.Y
		}
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	g.path.show(screen)
	if g.debug {
		for _, v := range g.vehicles {
			v.showPrediction(screen)
		}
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
	ebiten.SetWindowTitle("Path Following")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
