// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package rigid

import (
	"math"

	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

// Vec is the same two-dimensional vector used in earlier chapters.
type Vec = p5math.Vector

// A part is a circle or a convex polygon, in body-local coordinates.
type Part struct {
	Offset   Vec
	Radius   float32
	Vertices []Vec
}

func Box(width, height float32) Part {
	w, h := width/2, height/2
	return Part{Vertices: []Vec{{X: -w, Y: -h}, {X: w, Y: -h}, {X: w, Y: h}, {X: -w, Y: h}}}
}

type Body struct {
	Position, Velocity                  Vec
	Angle, Spin                         float64
	Parts                               []Part
	Mass, Restitution, Friction, Air    float32
	inverseMass, inverseInertia, extent float32
}

func cross(a, b Vec) float32      { return a.X*b.Y - a.Y*b.X }
func difference(a, b Vec) Vec     { return *p5math.SubVectors(&a, &b) }
func scaled(a Vec, n float32) Vec { return *p5math.MultVectors(&a, n) }

// Compute the area and centroid by splitting a polygon into signed triangles.
func (p Part) massCenter() (float32, Vec) {
	if p.Radius > 0 {
		return math.Pi * p.Radius * p.Radius * 0.001, p.Offset
	}
	var twiceArea float32
	var center Vec
	for i, a := range p.Vertices {
		b := p.Vertices[(i+1)%len(p.Vertices)]
		area := cross(a, b)
		triangle := scaled(*p5math.AddVectors(&a, &b), area)
		center.Add(&triangle)
		twiceArea += area
	}
	center.Div(3 * twiceArea)
	center.Add(&p.Offset)
	return float32(math.Abs(float64(twiceArea))) * 0.0005, center
}

// New places the parts relative to (x,y), then sets the origin at their center of mass.
func New(x, y float32, parts ...Part) *Body {
	b := &Body{Parts: parts, Air: 0.01, Friction: 0.1}
	var center Vec
	for _, part := range parts {
		mass, c := part.massCenter()
		c.Mult(mass)
		center.Add(&c)
		b.Mass += mass
	}
	center.Div(b.Mass)
	b.Position = Vec{X: x + center.X, Y: y + center.Y}
	var inertia float32
	for i := range parts {
		p := &parts[i]
		p.Offset.Sub(&center)
		mass, _ := p.massCenter()
		if p.Radius > 0 {
			inertia += mass * (p.Radius*p.Radius/2 + p.Offset.Dot(&p.Offset))
			b.extent = max(b.extent, p.Offset.Mag()+p.Radius)
			continue
		}
		// Integrate squared distance from the origin over the polygon.
		var weighted, area float32
		for j, a := range p.Vertices {
			c := p.Vertices[(j+1)%len(p.Vertices)]
			a.Add(&p.Offset)
			c.Add(&p.Offset)
			b.extent = max(b.extent, a.Mag())
			weight := cross(a, c)
			weighted += weight * (a.Dot(&a) + a.Dot(&c) + c.Dot(&c))
			area += weight
		}
		inertia += mass * weighted / (6 * area)
	}
	b.inverseMass = 1 / b.Mass
	// Match Matter's increased rotational inertia for polygons.
	b.inverseInertia = 1 / (4 * inertia)
	return b
}

// Pin fixes translation but still allows rotation about the center.
func (b *Body) Pin() {
	b.inverseMass = 0
	b.Velocity = Vec{}
}

func (b *Body) Fix() {
	b.Pin()
	b.inverseInertia = 0
	b.Spin = 0
}

// WorldPoint rotates a local point into the sketch's coordinate system.
func (b *Body) WorldPoint(local Vec) Vec {
	local.Rotate(b.Angle)
	local.Add(&b.Position)
	return local
}

func (b *Body) velocityAt(arm Vec) Vec {
	return Vec{X: b.Velocity.X - float32(b.Spin)*arm.Y, Y: b.Velocity.Y + float32(b.Spin)*arm.X}
}

// Impulse changes both linear momentum and angular momentum at a contact.
func (b *Body) Impulse(arm, impulse Vec) {
	change := scaled(impulse, b.inverseMass)
	b.Velocity.Add(&change)
	b.Spin += float64(cross(arm, impulse) * b.inverseInertia)
}

// Step uses pixels and 60 Hz ticks. Short substeps keep the small moving
// shapes from skipping over each other and the thin boundaries.
func Step(bodies []*Body, gravity float32, onContact func(a, b *Body)) {
	const steps = 4
	for range steps {
		for _, b := range bodies {
			if b.inverseMass > 0 {
				b.Velocity.Mult(1 - b.Air/steps)
				b.Velocity.Y += gravity / steps
				delta := scaled(b.Velocity, 1.0/steps)
				b.Position.Add(&delta)
			}
			b.Spin *= 1 - float64(b.Air)/steps
			b.Angle += b.Spin / steps
		}
		for i, a := range bodies {
			for _, b := range bodies[i+1:] {
				if a.inverseMass+b.inverseMass == 0 || a.Position.Dist(&b.Position) > a.extent+b.extent {
					continue
				}
				for _, pa := range a.Parts {
					for _, pb := range b.Parts {
						contact, hit := collide(a.shape(pa), b.shape(pb))
						if !hit {
							continue
						}
						contact.resolve(a, b)
						if onContact != nil {
							onContact(a, b)
						}
					}
				}
			}
		}
	}
}
