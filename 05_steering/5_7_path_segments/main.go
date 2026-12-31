// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.7 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on Craig Reynolds’ steering behaviors (https://www.red3d.com/cwr/steer/PathFollow.html).

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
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
	p.addPoint(100, 50)
	p.addPoint(400, 200)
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

type game struct{ path *path }

func newGame() *game { return &game{newPath()} }

func (g *game) Update() error {
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	g.path.show(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Path Made of Multiple Line Segments")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
