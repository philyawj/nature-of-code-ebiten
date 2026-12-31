// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.14 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Based on the Processing sine/cosine lookup table at http://wiki.processing.org/index.php/Sin/Cos_look-up_table
// Archived at http://web.archive.org/web/20130510100827/http://wiki.processing.org/w/Sin/Cos_look-up_table
// Ported to p5.js by Miká Kruschel (https://editor.p5js.org/mikakruschel/sketches/Ag6QMqDE).

package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

const (
	precision = 0.5 // degrees per entry
	period    = 360 / precision
)

type game struct {
	sinLUT, cosLUT [period]float32
	frameCount     int
	radius         float32
}

func newGame() *game {
	g := &game{}
	for i := range g.sinLUT {
		radians := float64(i) * precision * math.Pi / 180
		g.sinLUT[i] = float32(math.Sin(radians))
		g.cosLUT[i] = float32(math.Cos(radians))
	}
	return g
}

func (g *game) Update() error {
	g.frameCount++
	g.radius = 50 + 50*g.sinLUT[g.frameCount%period]
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for degrees := 0; degrees < 360; degrees += 5 {
		index := int(float64(degrees) / precision)
		x := screenWidth/2 + g.radius*g.cosLUT[index]
		y := screenHeight/2 + g.radius*g.sinLUT[index]
		vector.FillCircle(screen, x, y, 2, color.Black, true)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Sin/Cos Lookup Table")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
