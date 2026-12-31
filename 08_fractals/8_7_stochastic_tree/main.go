// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.7 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

// Passing position and heading by value restores the parent branch on return.
func branch(screen *ebiten.Image, x, y, length, heading float64) {
	endX := x + length*math.Sin(heading)
	endY := y - length*math.Cos(heading)
	vector.StrokeLine(screen, float32(x), float32(y), float32(endX), float32(endY), 2, color.Black, true)
	length *= 0.67
	if length > 2 {
		count := 1 + rand.Intn(3)
		for range count {
			angle := rand.Float64()*math.Pi - math.Pi/2
			branch(screen, endX, endY, length, heading+angle)
		}
	}
}

type game struct {
	tree  *ebiten.Image
	frame int
}

func newGame() *game { return &game{tree: ebiten.NewImage(screenWidth, screenHeight)} }

func (g *game) Update() error {
	// Pick a new tree once per second, independently of screen refreshes.
	if g.frame%60 == 0 {
		g.tree.Fill(color.White)
		branch(g.tree, screenWidth/2, screenHeight, 80, 0)
	}
	g.frame++
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { screen.DrawImage(g.tree, nil) }

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("A Stochastic Tree")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
