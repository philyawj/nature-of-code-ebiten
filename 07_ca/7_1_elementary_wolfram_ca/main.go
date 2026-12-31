// Copyright 2026 Jordan Philyaw
//
// Port of Example 7.1 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const size = 10

type row [screenWidth / size]int

func rules(left, center, right int) int {
	ruleset := [8]int{0, 1, 0, 1, 1, 0, 1, 0}
	index := 4*left + 2*center + right
	return ruleset[7-index]
}

type game struct {
	cells      row
	generation int
	history    *ebiten.Image
}

func newGame() *game {
	g := &game{history: ebiten.NewImage(screenWidth, screenHeight)}
	g.history.Fill(color.White)
	g.cells[len(g.cells)/2] = 1
	return g
}

func (g *game) Update() error {
	if g.generation*size >= screenHeight {
		return nil
	}
	next := g.cells
	for i := 1; i < len(g.cells)-1; i++ {
		if g.cells[i] == 1 {
			x, y := float32(i*size), float32(g.generation*size)
			vector.FillRect(g.history, x, y, size, size, color.Black, false)
			vector.StrokeRect(g.history, x, y, size, size, 1, color.Black, true)
		}
		next[i] = rules(g.cells[i-1], g.cells[i], g.cells[i+1])
	}
	g.cells = next
	g.generation++
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { screen.DrawImage(g.history, nil) }

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Wolfram Elementary Cellular Automata")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
