// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package verlet

import "github.com/philyawj/nature-of-code-ebiten/p5math"

// Particle keeps two positions instead of storing velocity explicitly.
type Particle struct {
	Position, Previous, Force p5math.Vector
	Locked                    bool
}

func New(x, y float32) *Particle {
	p := p5math.Vector{X: x, Y: y}
	return &Particle{Position: p, Previous: p}
}

// Move also clears the implied velocity when dragging a particle.
func (p *Particle) Move(to *p5math.Vector) { p.Position, p.Previous = *to, *to }

func (p *Particle) Update(drag float32) {
	if !p.Locked {
		velocity := p5math.SubVectors(&p.Position, &p.Previous)
		velocity.Mult(1 - drag)
		p.Previous = p.Position
		p.Position.Add(velocity)
		p.Position.Add(&p.Force)
	}
	p.Force = p5math.Vector{}
}

func (p *Particle) Constrain(width, height float32) {
	p.Position.X = max(0, min(width, p.Position.X))
	p.Position.Y = max(0, min(height, p.Position.Y))
}

type Spring struct {
	A, B             *Particle
	Length, Strength float32
}

// Relax nudges equal-mass endpoints toward the rest length. Repeating
// this small correction lets movement propagate through connected springs.
func (s Spring) Relax() {
	delta := p5math.SubVectors(&s.B.Position, &s.A.Position)
	stretch := delta.Mag() - s.Length
	delta.SetMag(stretch * s.Strength / 2)
	if !s.A.Locked {
		s.A.Position.Add(delta)
	}
	if !s.B.Locked {
		s.B.Position.Sub(delta)
	}
}
