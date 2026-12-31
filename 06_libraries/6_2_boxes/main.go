// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.2 from "The Nature of Code" by Daniel Shiffman,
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

// Start with boxes that have no physics yet.
type box struct{ x, y, width float32 }

func (b box) show(screen *ebiten.Image) {
	x, y := b.x-b.width/2, b.y-b.width/2
	vector.FillRect(screen, x, y, b.width, b.width, color.Gray{127}, true)
	vector.StrokeRect(screen, x, y, b.width, b.width, 2, color.Black, true)
}

type game struct{ boxes []box }

func newGame() *game { return &game{} }

func (g *game) Update() error {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		g.boxes = append(g.boxes, box{float32(x), float32(y), 16})
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, b := range g.boxes {
		b.show(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("A Comfortable and Cozy p5.js Sketch That Needs a Little Matter.js")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
