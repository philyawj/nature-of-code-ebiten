// Copyright 2026 Jordan Philyaw
//
// Port of Example 7.3 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const (
	size    = 8
	columns = screenWidth / size
	rows    = screenHeight / size
)

type cell struct {
	state, previous int
	x, y            float32
}

func (c *cell) update(neighbors int) {
	if neighbors < 2 || neighbors > 3 {
		c.state = 0
	} else if neighbors == 3 {
		c.state = 1
	}
}

func (c *cell) show(screen *ebiten.Image) {
	var fill color.Color = color.Black
	switch {
	case c.previous == 0 && c.state == 1:
		fill = color.RGBA{0, 0, 255, 255} // born
	case c.previous == 1 && c.state == 0:
		fill = color.RGBA{255, 0, 0, 255} // died
	case c.state == 0:
		return
	}
	vector.FillRect(screen, c.x, c.y, size, size, fill, false)
}

type game struct{ board [columns][rows]cell }

func newGame() *game {
	g := &game{}
	for x := 1; x < columns-1; x++ {
		for y := 1; y < rows-1; y++ {
			g.board[x][y] = cell{state: rand.Intn(2), x: float32(x * size), y: float32(y * size)}
		}
	}
	return g
}

func (g *game) Update() error {
	// Remember every cell's state before changing any of them.
	for x := range g.board {
		for y := range g.board[x] {
			c := &g.board[x][y]
			c.previous = c.state
		}
	}
	for x := 1; x < columns-1; x++ {
		for y := 1; y < rows-1; y++ {
			neighbors := 0
			for i := -1; i <= 1; i++ {
				for j := -1; j <= 1; j++ {
					neighbors += g.board[x+i][y+j].previous
				}
			}
			c := &g.board[x][y]
			c.update(neighbors - c.previous)
		}
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for x := range g.board {
		for y := range g.board[x] {
			g.board[x][y].show(screen)
		}
	}
	// Draw shared edges once.
	for i := 0; i <= columns; i++ {
		x := float32(i * size)
		vector.StrokeLine(screen, x, 0, x, screenHeight, 1, color.Black, true)
	}
	for j := 0; j <= rows; j++ {
		y := float32(j * size)
		vector.StrokeLine(screen, 0, y, screenWidth, y, 1, color.Black, true)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Object-Oriented Game of Life")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
