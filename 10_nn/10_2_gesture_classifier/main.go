// Copyright 2026 Jordan Philyaw
//
// Port of Example 10.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/neural"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
	"github.com/philyawj/nature-of-code-ebiten/util/label"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type sample struct {
	x, y  float64
	label string
}

var samples = []sample{
	{0.99, 0.02, "right"}, {0.76, -0.1, "right"},
	{-1, 0.12, "left"}, {-0.9, -0.1, "left"},
	{0.02, 0.98, "down"}, {-0.2, 0.75, "down"},
	{0.01, -0.9, "up"}, {-0.1, -0.8, "up"},
}

var labels = []string{"right", "left", "down", "up"}

type classifier struct {
	network                *neural.Network
	minX, maxX, minY, maxY float64
}

func newClassifier() *classifier {
	c := &classifier{network: neural.NewSeeded(2, len(labels), 42)}
	c.minX, c.maxX = samples[0].x, samples[0].x
	c.minY, c.maxY = samples[0].y, samples[0].y
	for _, s := range samples {
		c.minX, c.maxX = min(c.minX, s.x), max(c.maxX, s.x)
		c.minY, c.maxY = min(c.minY, s.y), max(c.maxY, s.y)
	}
	return c
}

// Use the same input ranges during training and prediction.
func (c *classifier) normalize(x, y float64) []float64 {
	return []float64{p5math.MapRange(x, c.minX, c.maxX, 0, 1), p5math.MapRange(y, c.minY, c.maxY, 0, 1)}
}

func (c *classifier) trainEpoch() {
	for _, s := range samples {
		inputs := c.normalize(s.x, s.y)
		c.network.Train(inputs, slices.Index(labels, s.label), 0.2)
	}
}

func (c *classifier) classify(start, end *p5math.Vector) string {
	direction := p5math.SubVectors(end, start)
	if direction.Mag() == 0 {
		return "ready"
	}
	direction.Normalize()
	inputs := c.normalize(float64(direction.X), float64(direction.Y))
	return labels[c.network.Classify(inputs)]
}

type game struct {
	classifier *classifier
	epoch      int
	status     string
	start, end *p5math.Vector
}

func newGame() *game { return &game{classifier: newClassifier(), status: "training"} }

func (g *game) Update() error {
	// Spread training over several frames so the status is visible.
	if g.epoch < 200 {
		for range 5 {
			g.classifier.trainEpoch()
			g.epoch++
		}
		if g.epoch == 200 {
			g.status = "ready"
		}
		return nil
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.start = util.Mouse()
		g.end = nil
	}
	if g.start != nil && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.end = util.Mouse()
	}
	if g.start != nil && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		g.end = util.Mouse()
		g.status = g.classifier.classify(g.start, g.end)
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	label.Center(screen, g.status, screenWidth/2, screenHeight/2, 64, color.Black)
	if g.end != nil {
		vector.StrokeLine(screen, g.start.X, g.start.Y, g.end.X, g.end.Y, 8, color.Black, true)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Gesture Classifier")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
