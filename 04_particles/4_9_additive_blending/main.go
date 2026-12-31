// Copyright 2026 Jordan Philyaw
//
// Port of Example 4.9 from "The Nature of Code" by Daniel Shiffman,
// published by No Starch Press® Inc., licensed under CC BY-NC-SA 4.0.
// Rewritten in Go using the Ebitengine game engine.

package main

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
)

const (
	screenWidth  = 640
	screenHeight = 240
)

// A soft 32-pixel spot like the book's texture.png.
func smokeTexture() *ebiten.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			dx, dy := float64(x)-15.5, float64(y)-15.5
			alpha := uint8(255 * math.Exp(-(dx*dx+dy*dy)/100))
			img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, alpha})
		}
	}
	return ebiten.NewImageFromImage(img)
}

type particle struct {
	position, velocity, acceleration *p5math.Vector
	lifespan                         float32
}

func newParticle(x, y float32) *particle {
	vx := float32(p5math.RandomGaussian(0, 0.3))
	vy := float32(p5math.RandomGaussian(-1, 0.3))
	return &particle{
		position:     p5math.NewVector(x, y),
		velocity:     p5math.NewVector(vx, vy),
		acceleration: p5math.NewVector(0, 0),
		lifespan:     100,
	}
}

func (p *particle) update() {
	p.velocity.Add(p.acceleration)
	p.position.Add(p.velocity)
	p.acceleration.Mult(0)
	p.lifespan -= 2.5
}

func (p *particle) show(screen, texture *ebiten.Image) {
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Translate(float64(p.position.X)-16, float64(p.position.Y)-16)
	options.Blend = ebiten.BlendLighter
	options.ColorScale.Scale(1, 100.0/255, 1, 1)
	options.ColorScale.ScaleAlpha(p.lifespan / 255)
	screen.DrawImage(texture, options)
}

type emitter struct {
	origin    *p5math.Vector
	particles []*particle
	texture   *ebiten.Image
}

func (e *emitter) applyForce(wind *p5math.Vector) {
	for _, p := range e.particles {
		p.acceleration.Add(wind)
	}
}

func (e *emitter) update() {
	for _, p := range e.particles {
		p.update()
	}
	e.particles = slices.DeleteFunc(e.particles, func(p *particle) bool { return p.lifespan <= 0 })
}

type game struct {
	emitter *emitter
	wind    *p5math.Vector
}

func newGame() *game {
	return &game{emitter: &emitter{origin: p5math.NewVector(screenWidth/2, screenHeight/2+75), texture: smokeTexture()}}
}

func (g *game) Update() error {
	x, _ := ebiten.CursorPosition()
	dx := p5math.MapRange(float64(x), 0, screenWidth, -0.2, 0.2)
	g.wind = p5math.NewVector(float32(dx), 0)
	e := g.emitter
	e.applyForce(g.wind)
	e.update()
	for range 3 {
		e.particles = append(e.particles, newParticle(e.origin.X, e.origin.Y))
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	for _, p := range g.emitter.particles {
		if p.lifespan < 100 {
			p.show(screen, g.emitter.texture)
		}
	}
	// Draw the horizontal wind vector at 500 times its magnitude.
	x, y := float32(screenWidth/2), float32(screenHeight/2-50)
	tip := x + 500*g.wind.X
	back := tip - 4
	if tip < x {
		back = tip + 4
	}
	vector.StrokeLine(screen, x, y, tip, y, 1, color.White, true)
	vector.StrokeLine(screen, tip, y, back, y-2, 1, color.White, true)
	vector.StrokeLine(screen, tip, y, back, y+2, 1, color.White, true)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Additive Blending")
	if err := ebiten.RunGame(newGame()); err != nil {
		panic(err)
	}
}
