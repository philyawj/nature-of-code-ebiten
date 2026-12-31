// Copyright 2026 Jordan Philyaw
//
// Port of Example 6.8 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/philyawj/nature-of-code-ebiten/06_libraries/rigid"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"github.com/philyawj/nature-of-code-ebiten/util"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

func boundary(x, y, w, h float32) *rigid.Body {
	wall := rigid.New(x, y, rigid.Box(w, h))
	wall.Fix()
	return wall
}

type mouseConstraint struct {
	body       *rigid.Body
	localPoint rigid.Vec
}

func (c *mouseConstraint) grab(boxes []*rigid.Body, mouse *rigid.Vec) {
	for _, box := range boxes {
		offset := p5math.SubVectors(mouse, &box.Position)
		offset.Rotate(-box.Angle)
		if offset.X >= -24 && offset.X <= 24 && offset.Y >= -24 && offset.Y <= 24 {
			c.body = box
			c.localPoint = *offset
			return
		}
	}
}

func (c *mouseConstraint) pull(mouse *rigid.Vec) {
	// A damped spring pulls on the original grab point, so the box can turn.
	b := c.body
	arm := c.localPoint
	arm.Rotate(b.Angle)
	point := p5math.AddVectors(&b.Position, &arm)
	pull := p5math.SubVectors(mouse, point)
	pull.Mult(0.7)
	velocity := rigid.Vec{X: b.Velocity.X - arm.Y*float32(b.Spin), Y: b.Velocity.Y + arm.X*float32(b.Spin)}
	pull.Sub(&velocity)
	pull.Limit(12)
	pull.Mult(b.Mass)
	b.Impulse(arm, *pull)
}

type game struct {
	bodies []*rigid.Body
	mouse  mouseConstraint
}

func newGame() *game {
	g := &game{bodies: []*rigid.Body{
		boundary(screenWidth/2, screenHeight-5, screenWidth, 10),
		boundary(screenWidth/2, 5, screenWidth, 10),
		boundary(5, screenHeight/2, 10, screenHeight),
		boundary(screenWidth-5, screenHeight/2, 10, screenHeight),
	}}
	for _, x := range []float32{300, 400} {
		box := rigid.New(x, screenHeight/2, rigid.Box(48, 48))
		box.Restitution = 0.6
		g.bodies = append(g.bodies, box)
	}
	return g
}

func (g *game) Update() error {
	mouse := util.Mouse()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.mouse.grab(g.bodies[4:], mouse)
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.mouse.body = nil
	}
	if g.mouse.body != nil {
		g.mouse.pull(mouse)
	}
	rigid.Step(g.bodies, 0.278, nil)
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for i, b := range g.bodies {
		var outline color.Color
		if i >= 4 {
			outline = color.Black
		}
		util.Polygon(screen, &b.Position, b.Angle, color.Gray{127}, outline, 2, b.Parts[0].Vertices...)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("MouseConstraint Demonstration")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
