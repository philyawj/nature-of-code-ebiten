// Copyright 2026 Jordan Philyaw
//
// Port of Example 8.9 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type lSystem struct {
	sentence string
	rules    map[rune]string
}

func (l *lSystem) generate() {
	var next strings.Builder
	for _, symbol := range l.sentence {
		if replacement, ok := l.rules[symbol]; ok {
			next.WriteString(replacement)
		} else {
			next.WriteRune(symbol)
		}
	}
	l.sentence = next.String()
}

type turtle struct{ length, angle float64 }

type state struct{ x, y, heading float64 }

func (t turtle) render(screen *ebiten.Image, sentence string) {
	current := state{x: screenWidth / 2, y: screenHeight}
	// Each opening bracket saves both the position and direction.
	var stack []state
	for _, symbol := range sentence {
		switch symbol {
		case 'F', 'G':
			x, y := current.x, current.y
			current.x += t.length * math.Sin(current.heading)
			current.y -= t.length * math.Cos(current.heading)
			if symbol == 'F' {
				vector.StrokeLine(screen, float32(x), float32(y), float32(current.x), float32(current.y), 1, color.Black, true)
			}
		case '+':
			current.heading += t.angle
		case '-':
			current.heading -= t.angle
		case '[':
			stack = append(stack, current)
		case ']':
			current = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		}
	}
}

type game struct{ drawing *ebiten.Image }

func newGame() *game {
	drawing := ebiten.NewImage(screenWidth, screenHeight)
	drawing.Fill(color.White)
	plant := lSystem{sentence: "F", rules: map[rune]string{'F': "FF+[+F-F-F]-[-F+F+F]"}}
	for range 4 {
		plant.generate()
	}
	pen := turtle{length: 4, angle: 25 * math.Pi / 180}
	pen.render(drawing, plant.sentence)
	return &game{drawing}
}

func (g *game) Update() error {
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { screen.DrawImage(g.drawing, nil) }

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("An L-system")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
