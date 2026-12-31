// Copyright 2026 Jordan Philyaw
//
// Port of Example 5.13 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

// See also The Coding Train’s quadtree at https://github.com/CodingTrain/QuadTree.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

type point struct{ x, y float32 }

// Width and height here are distances from the center to each edge.
type rectangle struct{ x, y, halfWidth, halfHeight float32 }

func (r rectangle) contains(p point) bool {
	return p.x >= r.x-r.halfWidth && p.x < r.x+r.halfWidth && p.y >= r.y-r.halfHeight && p.y < r.y+r.halfHeight
}

func (r rectangle) intersects(other rectangle) bool {
	return r.x-r.halfWidth <= other.x+other.halfWidth && r.x+r.halfWidth >= other.x-other.halfWidth &&
		r.y-r.halfHeight <= other.y+other.halfHeight && r.y+r.halfHeight >= other.y-other.halfHeight
}

type quadTree struct {
	boundary rectangle
	capacity int
	points   []point
	children []*quadTree
}

func (q *quadTree) subdivide() {
	r := q.boundary
	w, h := r.halfWidth/2, r.halfHeight/2
	for _, x := range []float32{r.x - w, r.x + w} {
		for _, y := range []float32{r.y - h, r.y + h} {
			child := &quadTree{boundary: rectangle{x, y, w, h}, capacity: q.capacity}
			q.children = append(q.children, child)
		}
	}
}

func (q *quadTree) insert(p point) bool {
	if !q.boundary.contains(p) {
		return false
	}
	if len(q.points) < q.capacity || q.boundary.halfWidth < 0.01 {
		q.points = append(q.points, p)
		return true
	}
	if q.children == nil {
		q.subdivide()
	}
	for _, child := range q.children {
		if child.insert(p) {
			return true
		}
	}
	return false
}

func (q *quadTree) query(area rectangle, found []point) []point {
	if !q.boundary.intersects(area) {
		return found
	}
	for _, p := range q.points {
		if area.contains(p) {
			found = append(found, p)
		}
	}
	for _, child := range q.children {
		found = child.query(area, found)
	}
	return found
}

func (q *quadTree) show(screen *ebiten.Image) {
	r := q.boundary
	vector.StrokeRect(screen, r.x-r.halfWidth, r.y-r.halfHeight, 2*r.halfWidth, 2*r.halfHeight, 1, color.Black, true)
	for _, p := range q.points {
		screen.Set(int(p.x), int(p.y), color.Black)
	}
	for _, child := range q.children {
		child.show(screen)
	}
}

type game struct {
	tree  *quadTree
	area  rectangle
	found []point
}

func newGame() *game {
	boundary := rectangle{screenWidth / 2, screenHeight / 2, screenWidth, screenHeight}
	tree := &quadTree{boundary: boundary, capacity: 8}
	for range 2000 {
		x := p5math.RandomGaussian(screenWidth/2, screenWidth/8)
		y := p5math.RandomGaussian(screenHeight/2, screenHeight/8)
		tree.insert(point{float32(x), float32(y)})
	}
	return &game{tree: tree}
}

func (g *game) Update() error {
	x, y := ebiten.CursorPosition()
	g.area = rectangle{float32(x), float32(y), 50, 50}
	g.found = g.tree.query(g.area, g.found[:0])
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	g.tree.show(screen)
	a := g.area
	if a.x < screenWidth && a.y < screenHeight {
		vector.FillRect(screen, a.x-50, a.y-50, 100, 100, color.NRGBA{255, 50, 50, 50}, false)
		vector.StrokeRect(screen, a.x-50, a.y-50, 100, 100, 2, color.RGBA{255, 50, 50, 255}, true)
		for _, p := range g.found {
			vector.FillCircle(screen, p.x, p.y, 1.5, color.Gray{50}, true)
		}
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Quadtree")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
