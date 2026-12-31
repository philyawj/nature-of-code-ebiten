// Copyright 2026 Jordan Philyaw
//
// Port of Example 9.3 from "The Nature of Code" by Daniel Shiffman,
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
	"github.com/hajimehoshi/ebiten/v2/vector"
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

type obstacle struct {
	position      *p5math.Vector
	width, height float32
}

func (o obstacle) contains(p *p5math.Vector) bool {
	return p.X > o.position.X && p.X < o.position.X+o.width && p.Y > o.position.Y && p.Y < o.position.Y+o.height
}

func (o obstacle) show(screen *ebiten.Image) {
	vector.FillRect(screen, o.position.X, o.position.Y, o.width, o.height, color.Gray{175}, false)
	vector.StrokeRect(screen, o.position.X, o.position.Y, o.width, o.height, 2, color.Black, true)
}

type rocket struct {
	position, velocity, acceleration *p5math.Vector
	genes                            dna
	fitness, recordDistance          float64
	finishCounter, geneCounter       int
	hitTarget, hitObstacle           bool
}

func newRocket(genes dna) *rocket {
	return &rocket{
		position:       p5math.NewVector(screenWidth/2, screenHeight-20),
		velocity:       p5math.NewVector(0, 0),
		acceleration:   p5math.NewVector(0, 0),
		genes:          genes,
		recordDistance: math.Inf(1),
	}
}

func (r *rocket) move(cycle int) {
	r.acceleration.Add(&r.genes[cycle])
	r.velocity.Add(r.acceleration)
	r.position.Add(r.velocity)
	r.acceleration.Mult(0)
}

func (r *rocket) checkTarget(target obstacle) {
	distance := r.position.Dist(target.position)
	r.recordDistance = min(r.recordDistance, float64(distance))
	if target.contains(r.position) {
		r.hitTarget = true
	}
	if !r.hitTarget {
		r.finishCounter++
	}
}

func (r *rocket) run(walls []obstacle) {
	if r.hitTarget || r.hitObstacle {
		return
	}
	r.move(r.geneCounter)
	r.geneCounter = (r.geneCounter + 1) % lifeSpan
	for _, wall := range walls {
		if wall.contains(r.position) {
			r.hitObstacle = true
		}
	}
}

func (r *rocket) calculateFitness() {
	// An immediate hit or an exact match must still give finite fitness.
	cost := float64(max(1, r.finishCounter)) * max(0.001, r.recordDistance)
	r.fitness = math.Pow(1/cost, 4)
	if r.hitObstacle {
		r.fitness *= 0.1
	}
	if r.hitTarget {
		r.fitness *= 2
	}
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

func (p *population) reproduce() {
	var total float64
	for _, r := range p.rockets {
		r.calculateFitness()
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
	population        *population
	target            obstacle
	walls             []obstacle
	cycle, recordTime int
}

func newGame() *game {
	return &game{
		population: newPopulation(150),
		target:     obstacle{p5math.NewVector(screenWidth/2-12, 24), 24, 24},
		walls:      []obstacle{{p5math.NewVector(screenWidth/2-75, screenHeight/2), 150, 10}},
		recordTime: lifeSpan,
	}
}

func (g *game) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.target.position = util.Mouse()
		g.recordTime = lifeSpan
	}
	if g.cycle == lifeSpan {
		g.population.reproduce()
		g.cycle = 0
		return nil
	}
	reached := false
	for _, r := range g.population.rockets {
		r.checkTarget(g.target)
		r.run(g.walls)
		reached = reached || r.hitTarget
	}
	if reached && g.cycle < g.recordTime {
		g.recordTime = g.cycle
	} else {
		g.cycle++
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	g.target.show(screen)
	if g.cycle > 0 {
		for _, r := range g.population.rockets {
			r.show(screen)
		}
	}
	for _, wall := range g.walls {
		wall.show(screen)
	}
	label.Draw(screen, fmt.Sprintf("Generation #: %d", g.population.generation), 10, 18, 12, color.Black)
	label.Draw(screen, fmt.Sprintf("Cycles left: %d", lifeSpan-g.cycle), 10, 36, 12, color.Black)
	label.Draw(screen, fmt.Sprintf("Record cycles: %d", g.recordTime), 10, 54, 12, color.Black)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Smarter Rockets")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
