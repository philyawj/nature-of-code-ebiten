// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.12 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ flocking behaviors (https://www.red3d.com/cwr/boids/).

package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type boid struct {
	position, velocity, acceleration *p5math.Vector
	radius, maxSpeed, maxForce       float32
}

func newBoid(x, y float32) *boid {
	return &boid{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(rand.Float32()*2-1, rand.Float32()*2-1),
		acceleration: p5math.NewVector(0, 0),
		radius:       3,
		maxSpeed:     3,
		maxForce:     0.05,
	}
}

func (b *boid) steer(desired *p5math.Vector) *p5math.Vector {
	desired.SetMag(b.maxSpeed)
	desired.Sub(b.velocity)
	desired.Limit(b.maxForce)
	return desired
}

func (b *boid) separate(neighbors []*boid) *p5math.Vector {
	sum := p5math.NewVector(0, 0)
	for _, other := range neighbors {
		d := b.position.Dist(other.position)
		if d > 0 && d < 25 {
			away := p5math.SubVectors(b.position, other.position)
			away.SetMag(1 / d)
			sum.Add(away)
		}
	}
	if sum.Mag() > 0 {
		return b.steer(sum)
	}
	return sum
}

func (b *boid) align(neighbors []*boid) *p5math.Vector {
	average := p5math.NewVector(0, 0)
	count := 0
	for _, other := range neighbors {
		d := b.position.Dist(other.position)
		if d > 0 && d < 50 {
			average.Add(other.velocity)
			count++
		}
	}
	if count == 0 {
		return average
	}
	average.Div(float32(count))
	return b.steer(average)
}

func (b *boid) cohere(neighbors []*boid) *p5math.Vector {
	center := p5math.NewVector(0, 0)
	count := 0
	for _, other := range neighbors {
		d := b.position.Dist(other.position)
		if d > 0 && d < 50 {
			center.Add(other.position)
			count++
		}
	}
	if count == 0 {
		return center
	}
	center.Div(float32(count))
	return b.steer(p5math.SubVectors(center, b.position))
}

func (b *boid) flock(neighbors []*boid) {
	separation := b.separate(neighbors)
	alignment := b.align(neighbors)
	cohesion := b.cohere(neighbors)
	separation.Mult(1.5)
	b.acceleration.Add(separation)
	b.acceleration.Add(alignment)
	b.acceleration.Add(cohesion)
}

func (b *boid) update() {
	b.velocity.Add(b.acceleration)
	b.velocity.Limit(b.maxSpeed)
	b.position.Add(b.velocity)
	b.acceleration.Mult(0)
}

func (b *boid) borders() {
	p, r := b.position, b.radius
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

func (b *boid) show(screen *ebiten.Image) {
	angle := b.velocity.Heading()
	r := b.radius
	triangle := []p5math.Vector{{X: r * 2}, {X: -r * 2, Y: -r}, {X: -r * 2, Y: r}}
	util.Polygon(screen, b.position, angle, color.Gray{127}, color.Black, 1, triangle...)
}

const (
	resolution = 40
	cols       = screenWidth / resolution
	rows       = screenHeight / resolution
)

type grid [cols][rows][]*boid

func (cells *grid) populate(boids []*boid) {
	for col := range cells {
		for row := range cells[col] {
			cells[col][row] = cells[col][row][:0]
		}
	}
	for _, b := range boids {
		col := util.ConstrainToScreen(int(b.position.X/resolution), cols)
		row := util.ConstrainToScreen(int(b.position.Y/resolution), rows)
		cells[col][row] = append(cells[col][row], b)
	}
}

// Like the book, search just the current bin and the eight surrounding bins.
// This can omit distant neighbors near the edge of the 50-pixel alignment radius.
func (cells *grid) neighbors(position *p5math.Vector, nearby []*boid) []*boid {
	col := int(math.Floor(float64(position.X) / resolution))
	row := int(math.Floor(float64(position.Y) / resolution))
	nearby = nearby[:0]
	for i := max(0, col-1); i <= min(cols-1, col+1); i++ {
		for j := max(0, row-1); j <= min(rows-1, row+1); j++ {
			nearby = append(nearby, cells[i][j]...)
		}
	}
	return nearby
}

func (cells *grid) show(screen *ebiten.Image, mouse *p5math.Vector) {
	for i := 0; i <= cols; i++ {
		x := float32(i * resolution)
		vector.StrokeLine(screen, x, 0, x, screenHeight, 1, color.Gray{200}, true)
	}
	for j := 0; j <= rows; j++ {
		y := float32(j * resolution)
		vector.StrokeLine(screen, 0, y, screenWidth, y, 1, color.Gray{200}, true)
	}
	col := int(math.Floor(float64(mouse.X) / resolution))
	row := int(math.Floor(float64(mouse.Y) / resolution))
	for i := max(0, col-1); i <= min(cols-1, col+1); i++ {
		for j := max(0, row-1); j <= min(rows-1, row+1); j++ {
			vector.FillRect(screen, float32(i*resolution), float32(j*resolution), resolution, resolution, color.NRGBA{255, 50, 50, 100}, false)
		}
	}
}

type game struct {
	boids         []*boid
	cells         grid
	previousMouse *p5math.Vector
}

func newGame() *game {
	g := &game{}
	for range 800 {
		g.boids = append(g.boids, newBoid(rand.Float32()*screenWidth, rand.Float32()*screenHeight))
	}
	return g
}

func (g *game) Update() error {
	mouse := util.Mouse()
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && g.previousMouse != nil && *mouse != *g.previousMouse {
		g.boids = append(g.boids, newBoid(mouse.X, mouse.Y))
	}
	g.previousMouse = mouse
	g.cells.populate(g.boids)
	var neighbors []*boid
	for _, b := range g.boids {
		neighbors = g.cells.neighbors(b.position, neighbors)
		b.flock(neighbors)
		b.update()
		b.borders()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	g.cells.show(screen, g.previousMouse)
	for _, b := range g.boids {
		b.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Bin-Lattice Spatial Subdivision")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
