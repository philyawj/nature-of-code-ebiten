// Copyright 2026 Jordan Philyaw
//
// Port of Example 9.4 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// Interactive selection follows Karl Sims’ work (http://www.genarts.com/karl/papers/siggraph91.html).

package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
	"github.com/philyawj/nature-of-code-ebiten/util/label"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type dna [14]float32

func (genes dna) crossover(partner dna) dna {
	midpoint := rand.Intn(len(genes))
	var child dna
	copy(child[:midpoint], genes[:midpoint])
	copy(child[midpoint:], partner[midpoint:])
	return child
}

func (genes *dna) mutate(rate float32) {
	for i := range genes {
		if rand.Float32() < rate {
			genes[i] = rand.Float32()
		}
	}
}

type flower struct {
	genes       dna
	x           float32
	fitness     float64
	highlighted bool
}

func newFlower(index int, genes dna) flower {
	return flower{genes: genes, x: 40 + float32(index)*80, fitness: 1}
}

func (f *flower) rollover(mouse *p5math.Vector) {
	f.highlighted = mouse.X > f.x-35 && mouse.X < f.x+35 && mouse.Y > 50 && mouse.Y < 190
	if f.highlighted {
		f.fitness += 0.25
	}
}

func (f flower) show(screen *ebiten.Image) {
	// Each group of genes controls one visible trait.
	genes := f.genes
	petalColor := color.NRGBA{uint8(255 * genes[0]), uint8(255 * genes[1]), uint8(255 * genes[2]), uint8(255 * genes[3])}
	size := 4 + 20*genes[4]
	count := int(2 + 14*genes[5])
	centerColor := color.RGBA{uint8(255 * genes[6]), uint8(255 * genes[7]), uint8(255 * genes[8]), 255}
	centerSize := 24 + 24*genes[9]
	stemColor := color.RGBA{uint8(255 * genes[10]), uint8(255 * genes[11]), uint8(255 * genes[12]), 255}
	stemLength := 50 + 50*genes[13]

	ink := color.Gray{64}
	if f.highlighted {
		vector.FillRect(screen, f.x-35, 50, 70, 140, color.NRGBA{0, 0, 0, 64}, false)
		ink = color.Gray{0}
	}
	vector.StrokeRect(screen, f.x-35, 50, 70, 140, 0.5, color.Black, true)
	centerY := 190 - stemLength
	vector.StrokeLine(screen, f.x, centerY, f.x, 190, 4, stemColor, true)
	for i := range count {
		angle := 2 * math.Pi * float64(i) / float64(count)
		x := f.x + size*float32(math.Cos(angle))
		y := centerY + size*float32(math.Sin(angle))
		vector.FillCircle(screen, x, y, size/2, petalColor, true)
	}
	vector.FillCircle(screen, f.x, centerY, centerSize/2, centerColor, true)
	label.Center(screen, strconv.Itoa(int(f.fitness)), float64(f.x), 206, 12, ink)
}

type game struct {
	flowers    [8]flower
	generation int
}

func newGame() *game {
	g := &game{}
	for i := range g.flowers {
		var genes dna
		for j := range genes {
			genes[j] = rand.Float32()
		}
		g.flowers[i] = newFlower(i, genes)
	}
	return g
}

func (g *game) weightedSelection(total float64) dna {
	choice := rand.Float64() * total
	for _, f := range g.flowers {
		choice -= f.fitness
		if choice <= 0 {
			return f.genes
		}
	}
	return g.flowers[len(g.flowers)-1].genes
}

func (g *game) nextGeneration() {
	total := 0.0
	for _, f := range g.flowers {
		total += f.fitness
	}
	var next [8]flower
	for i := range next {
		a, b := g.weightedSelection(total), g.weightedSelection(total)
		child := a.crossover(b)
		child.mutate(0.05)
		next[i] = newFlower(i, child)
	}
	g.flowers = next
	g.generation++
}

func (g *game) Update() error {
	mouse := util.Mouse()
	for i := range g.flowers {
		g.flowers[i].rollover(mouse)
	}
	overButton := mouse.X >= 10 && mouse.X <= 160 && mouse.Y >= 10 && mouse.Y <= 32
	if overButton && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.nextGeneration()
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	vector.FillRect(screen, 10, 10, 150, 22, color.Gray{240}, false)
	vector.StrokeRect(screen, 10, 10, 150, 22, 1, color.Gray{100}, true)
	label.Draw(screen, "evolve new generation", 17, 26, 13, color.Black)
	for _, f := range g.flowers {
		f.show(screen)
	}
	label.Draw(screen, fmt.Sprintf("Generation %d", g.generation), 12, 230, 12, color.Black)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Interactive Selection")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
