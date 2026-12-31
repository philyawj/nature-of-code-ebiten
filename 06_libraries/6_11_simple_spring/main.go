// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.11 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/verlet"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type game struct {
	anchor, bob *verlet.Particle
	spring      verlet.Spring
}

func newGame() *game {
	anchor := verlet.New(screenWidth/2, 0)
	bob := verlet.New(screenWidth/2+120, 0)
	anchor.Locked = true
	spring := verlet.Spring{A: anchor, B: bob, Length: 120, Strength: 0.01}
	return &game{anchor, bob, spring}
}

func (g *game) Update() error {
	g.bob.Force.Y = 0.5
	g.bob.Update(0)
	for range 50 {
		g.spring.Relax()
	}
	g.bob.Constrain(screenWidth, screenHeight)
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.bob.Move(util.Mouse())
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	a, b := g.anchor.Position, g.bob.Position
	vector.StrokeLine(screen, a.X, a.Y, b.X, b.Y, 1, color.Black, true)
	util.Circle(screen, a.X, a.Y, 8, color.Gray{127}, color.Black, 1)
	util.Circle(screen, b.X, b.Y, 8, color.Gray{127}, color.Black, 1)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Simple Spring with Toxiclibs.js")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
