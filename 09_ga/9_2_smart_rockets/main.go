// Copyright 2026 Jordan Philyaw
//
// Port of Example 9.2 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
	"github.com/philyawj/nature-of-code-ebiten/util/label"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

// Inspired by Jer Thorp's Smart Rockets.
const lifeSpan = 250

type dna [lifeSpan]p5math.Vector

func randomForce() p5math.Vector {
	force := p5math.Random2D()
	force.Mult(rand.Float32() * 0.1)
	return *force
}

func newDNA() dna {
	var genes dna
	for i := range genes {
		genes[i] = randomForce()
	}
	return genes
}

func (genes *dna) crossover(partner *dna) dna {
	midpoint := rand.Intn(len(genes))
	var child dna
	copy(child[:midpoint], genes[:midpoint])
	copy(child[midpoint:], partner[midpoint:])
	return child
}

func (genes *dna) mutate(rate float64) {
	for i := range genes {
		if rand.Float64() < rate {
			genes[i] = randomForce()
		}
	}
}

type rocket struct {
	position, velocity, acceleration *p5math.Vector
	genes                            dna
	fitness                          float64
}

func newRocket(genes dna) *rocket {
	return &rocket{
		position:     p5math.NewVector(screenWidth/2, screenHeight+20),
		velocity:     p5math.NewVector(0, 0),
		acceleration: p5math.NewVector(0, 0),
		genes:        genes,
	}
}

func (r *rocket) move(cycle int) {
	r.acceleration.Add(&r.genes[cycle])
	r.velocity.Add(r.acceleration)
	r.position.Add(r.velocity)
	r.acceleration.Mult(0)
}

func (r *rocket) calculateFitness(target *p5math.Vector) {
	distance := max(0.001, float64(r.position.Dist(target)))
	r.fitness = 1 / (distance * distance)
}

func (r *rocket) show(screen *ebiten.Image) {
	angle := r.velocity.Heading() + math.Pi/2
	for _, x := range []float32{-2, 2} {
		engine := []p5math.Vector{{X: x - 1, Y: 6}, {X: x + 1, Y: 6}, {X: x + 1, Y: 10}, {X: x - 1, Y: 10}}
		util.Polygon(screen, r.position, angle, color.Black, color.Black, 1, engine...)
	}
	nose := []p5math.Vector{{Y: -8}, {X: -4, Y: 8}, {X: 4, Y: 8}}
	util.Polygon(screen, r.position, angle, color.Gray{200}, color.Black, 1, nose...)
}

type population struct {
	rockets    []*rocket
	generation int
}

func newPopulation(count int) *population {
	p := &population{}
	for range count {
		p.rockets = append(p.rockets, newRocket(newDNA()))
	}
	return p
}

func (p *population) weightedSelection() *dna {
	choice := rand.Float64()
	for _, r := range p.rockets {
		choice -= r.fitness
		if choice <= 0 {
			return &r.genes
		}
	}
	return &p.rockets[len(p.rockets)-1].genes
}

func (p *population) reproduce(target *p5math.Vector) {
	var total float64
	for _, r := range p.rockets {
		r.calculateFitness(target)
		total += r.fitness
	}
	for _, r := range p.rockets {
		r.fitness /= total
	}
	next := make([]*rocket, len(p.rockets))
	for i := range next {
		a, b := p.weightedSelection(), p.weightedSelection()
		child := a.crossover(b)
		child.mutate(0.01)
		next[i] = newRocket(child)
	}
	p.rockets = next
	p.generation++
}

type game struct {
	population *population
	target     *p5math.Vector
	cycle      int
}

func newGame() *game {
	return &game{population: newPopulation(50), target: p5math.NewVector(screenWidth/2, 24)}
}

func (g *game) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.target = util.Mouse()
	}
	if g.cycle < lifeSpan {
		for _, r := range g.population.rockets {
			r.move(g.cycle)
		}
		g.cycle++
	} else {
		g.population.reproduce(g.target)
		g.cycle = 0
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	util.Circle(screen, g.target.X, g.target.Y, 12, color.Gray{127}, color.Black, 2)
	for _, r := range g.population.rockets {
		r.show(screen)
	}
	label.Draw(screen, fmt.Sprintf("Generation #: %d", g.population.generation), 10, 20, 12, color.Black)
	label.Draw(screen, fmt.Sprintf("Cycles left: %d", lifeSpan-g.cycle), 10, 35, 12, color.Black)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Smart Rockets")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
