// Copyright 2026 Jordan Philyaw
//
// Port of Example 3.10 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Shiffman credits the spring model at http://www.myphysicslab.com/spring2d.html.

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

type bob struct {
	position, velocity, acceleration *p5math.Vector
	mass, damping                    float32
	dragOffset                       *p5math.Vector
}

func (b *bob) applyForce(force *p5math.Vector) {
	b.acceleration.Add(p5math.DivVectors(force, b.mass))
}

func (b *bob) update() {
	b.velocity.Add(b.acceleration)
	b.velocity.Mult(b.damping)
	b.position.Add(b.velocity)
	b.acceleration.Mult(0)
}

type spring struct {
	anchor        *p5math.Vector
	restLength, k float32
}

func (s *spring) connect(b *bob) {
	force := p5math.SubVectors(b.position, s.anchor)
	stretch := force.Mag() - s.restLength
	// Hooke's law pulls a stretched spring back toward its rest length.
	force.SetMag(-s.k * stretch)
	b.applyForce(force)
}

func (s *spring) constrainLength(b *bob, minLength, maxLength float32) {
	direction := p5math.SubVectors(b.position, s.anchor)
	length := direction.Mag()
	if length < minLength || length > maxLength {
		if length == 0 {
			direction.Y = 1
		}
		direction.SetMag(max(minLength, min(maxLength, length)))
		b.position = p5math.AddVectors(s.anchor, direction)
		b.velocity.Mult(0)
	}
}

type game struct {
	bob    *bob
	spring *spring
}

func newGame() *game {
	return &game{
		bob: &bob{
			position:     p5math.NewVector(screenWidth/2, 100),
			velocity:     p5math.NewVector(0, 0),
			acceleration: p5math.NewVector(0, 0),
			mass:         24,
			damping:      0.98,
		},
		spring: &spring{anchor: p5math.NewVector(screenWidth/2, 10), restLength: 100, k: 0.2},
	}
}

func (g *game) Update() error {
	b := g.bob
	mouse := util.Mouse()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && b.position.Dist(mouse) < b.mass {
		b.dragOffset = p5math.SubVectors(b.position, mouse)
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		b.dragOffset = nil
	}
	b.applyForce(p5math.NewVector(0, 2))
	b.update()
	if b.dragOffset != nil {
		b.position = p5math.AddVectors(mouse, b.dragOffset)
	}
	// The spring force contributes to the next update.
	g.spring.connect(b)
	g.spring.constrainLength(b, 30, 200)
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	a, b := g.spring.anchor, g.bob
	vector.StrokeLine(screen, a.X, a.Y, b.position.X, b.position.Y, 2, color.Black, true)
	fill := color.Gray{127}
	if b.dragOffset != nil {
		fill = color.Gray{200}
	}
	util.Circle(screen, b.position.X, b.position.Y, b.mass, fill, color.Black, 2)
	util.Circle(screen, a.X, a.Y, 5, color.Gray{127}, color.Black, 2)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("A Spring Connection")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
