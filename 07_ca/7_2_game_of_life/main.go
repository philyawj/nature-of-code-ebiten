// Copyright 2026 Jordan Philyaw
//
// Port of Example 7.2 from "The Nature of Code" by Daniel Shiffman,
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

type board [columns][rows]int

type game struct {
	board      board
	generation int
}

func newGame() *game {
	g := &game{}
	for x := 1; x < columns-1; x++ {
		for y := 1; y < rows-1; y++ {
			g.board[x][y] = rand.Intn(2)
		}
	}
	return g
}

func nextGeneration(current board) board {
	var next board
	for x := 1; x < columns-1; x++ {
		for y := 1; y < rows-1; y++ {
			neighbors := 0
			for i := -1; i <= 1; i++ {
				for j := -1; j <= 1; j++ {
					neighbors += current[x+i][y+j]
				}
			}
			neighbors -= current[x][y]
			if neighbors == 3 {
				next[x][y] = 1
			} else if neighbors == 2 {
				next[x][y] = current[x][y]
			}
		}
	}
	return next
}

func (g *game) Update() error {
	// Display the initial board before the first generation changes.
	if g.generation > 0 {
		g.board = nextGeneration(g.board)
	}
	g.generation++
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for x, col := range g.board {
		for y, state := range col {
			if state == 1 {
				vector.FillRect(screen, float32(x*size), float32(y*size), size, size, color.Black, false)
			}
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
	ebiten.SetWindowTitle("Game of Life")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
