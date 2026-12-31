// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package rigid

import "math"

// A shape is one part transformed into world coordinates for collision detection.
type shape struct {
	center   Vec
	radius   float32
	vertices []Vec
}

func (b *Body) shape(p Part) shape {
	s := shape{center: b.WorldPoint(p.Offset), radius: p.Radius}
	for _, vertex := range p.Vertices {
		vertex.Add(&p.Offset)
		s.vertices = append(s.vertices, b.WorldPoint(vertex))
	}
	return s
}

func (s shape) project(axis Vec) (float32, float32) {
	if s.radius > 0 {
		center := axis.Dot(&s.center)
		return center - s.radius, center + s.radius
	}
	low, high := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for _, v := range s.vertices {
		d := axis.Dot(&v)
		low, high = min(low, d), max(high, d)
	}
	return low, high
}

type contact struct {
	normal, point Vec
	depth         float32
}

// Convex shapes overlap only if their projections overlap on every separating
// axis. Keep the axis that needs the least movement to separate the pair.
func (c *contact) testAxis(a, b shape, axis Vec) bool {
	if axis.Mag() == 0 {
		return true
	}
	axis.Normalize()
	aMin, aMax := a.project(axis)
	bMin, bMax := b.project(axis)
	if aMax <= bMin || bMax <= aMin {
		return false
	}
	depth := aMax - bMin
	if bMax-aMin < depth {
		axis.Mult(-1)
		depth = bMax - aMin
	}
	if depth < c.depth {
		c.depth = depth
		c.normal = axis
	}
	return true
}

func collide(a, b shape) (contact, bool) {
	c := contact{depth: math.MaxFloat32}
	if a.radius > 0 && b.radius > 0 {
		c.normal = difference(b.center, a.center)
		distance := c.normal.Mag()
		c.depth = a.radius + b.radius - distance
		if c.depth <= 0 {
			return c, false
		}
		if distance == 0 {
			c.normal.X = 1
		}
		c.normal.Normalize()
	} else {
		for _, polygon := range []shape{a, b} {
			for i, v := range polygon.vertices {
				next := polygon.vertices[(i+1)%len(polygon.vertices)]
				edge := difference(next, v)
				if !c.testAxis(a, b, Vec{X: -edge.Y, Y: edge.X}) {
					return c, false
				}
			}
		}
		// A circle can also miss a polygon just beyond a corner.
		if a.radius > 0 || b.radius > 0 {
			circle, polygon := a, b
			if b.radius > 0 {
				circle, polygon = b, a
			}
			closest := polygon.vertices[0]
			for _, v := range polygon.vertices {
				if circle.center.Dist(&v) < circle.center.Dist(&closest) {
					closest = v
				}
			}
			if !c.testAxis(a, b, difference(closest, circle.center)) {
				return c, false
			}
		}
	}
	if a.radius > 0 {
		c.point = scaled(c.normal, a.radius)
		c.point.Add(&a.center)
	} else if b.radius > 0 {
		c.point = scaled(c.normal, -b.radius)
		c.point.Add(&b.center)
	} else {
		// Use the midpoint of the overlap of the two supporting faces.
		tangent := Vec{X: -c.normal.Y, Y: c.normal.X}
		_, edgeA := a.project(c.normal)
		edgeB, _ := b.project(c.normal)
		loA, hiA := a.face(c.normal, tangent, edgeA)
		loB, hiB := b.face(c.normal, tangent, edgeB)
		c.point = scaled(c.normal, (edgeA+edgeB)/2)
		along := scaled(tangent, (max(loA, loB)+min(hiA, hiB))/2)
		c.point.Add(&along)
	}
	return c, true
}

func (s shape) face(normal, tangent Vec, edge float32) (float32, float32) {
	low, high := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for _, v := range s.vertices {
		if math.Abs(float64(normal.Dot(&v)-edge)) < 0.1 {
			t := tangent.Dot(&v)
			low, high = min(low, t), max(high, t)
		}
	}
	return low, high
}

func (c contact) resolve(a, b *Body) {
	total := a.inverseMass + b.inverseMass
	moveA := scaled(c.normal, -c.depth*a.inverseMass/total)
	moveB := scaled(c.normal, c.depth*b.inverseMass/total)
	a.Position.Add(&moveA)
	b.Position.Add(&moveB)
	ra, rb := difference(c.point, a.Position), difference(c.point, b.Position)

	// An off-center impact puts some of the impulse into spin.
	impulseAlong := func(axis Vec) float32 {
		relative := difference(b.velocityAt(rb), a.velocityAt(ra))
		leverA, leverB := cross(ra, axis), cross(rb, axis)
		return -relative.Dot(&axis) / (total + leverA*leverA*a.inverseInertia + leverB*leverB*b.inverseInertia)
	}
	apply := func(axis Vec, magnitude float32) {
		a.Impulse(ra, scaled(axis, -magnitude))
		b.Impulse(rb, scaled(axis, magnitude))
	}
	normalImpulse := impulseAlong(c.normal)
	if normalImpulse <= 0 {
		return
	}
	speed := difference(b.velocityAt(rb), a.velocityAt(ra))
	if speed.Dot(&c.normal) < -0.5 {
		normalImpulse *= 1 + max(a.Restitution, b.Restitution)
	}
	apply(c.normal, normalImpulse)

	tangent := Vec{X: -c.normal.Y, Y: c.normal.X}
	frictionLimit := normalImpulse * min(a.Friction, b.Friction)
	apply(tangent, max(-frictionLimit, min(frictionLimit, impulseAlong(tangent))))
}
