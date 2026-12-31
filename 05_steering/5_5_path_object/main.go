// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.5 from "The Nature of Code" by Daniel Shiffman,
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
	start, end *p5math.Vector
	radius     float32
}

func newPath() *path {
	return &path{p5math.NewVector(0, screenHeight/3), p5math.NewVector(screenWidth, 2*screenHeight/3), 20}
}

func (p *path) show(screen *ebiten.Image) {
	a, b := p.start, p.end
	vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, p.radius*2, color.NRGBA{0, 0, 0, 100}, true)
	vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 1, color.Black, true)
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
	ebiten.SetWindowTitle("Creating a Path Object")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
