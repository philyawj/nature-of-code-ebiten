// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.8 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/philyawj/nature-of-code-ebiten/util/label"
)

const (
	screenWidth  = 640
	screenHeight = 160
)

func generate(current string) string {
	var next strings.Builder
	for _, symbol := range current {
		switch symbol {
		case 'A':
			next.WriteString("AB")
		case 'B':
			next.WriteString("A")
		}
	}
	return next.String()
}

type game struct{ sentences [9]string }

func newGame() *game {
	g := &game{}
	current := "A"
	for i := range g.sentences {
		g.sentences[i] = fmt.Sprintf("%d: %s", i, current)
		current = generate(current)
	}
	return g
}

func (g *game) Update() error {
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for i, line := range g.sentences {
		label.Mono(screen, line, 4, float64(20+i*16), 16)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Simple L-system Sentence Generation")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
