// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package util

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/philyawj/nature-of-code-ebiten/p5math"
	"image/color"
)

// Circle draws a filled circle with an optional outline. Sizes are in pixels.
func Circle(screen *ebiten.Image, x, y, r float32, fill, stroke color.Color, weight float32) {
	if fill != nil {
		vector.FillCircle(screen, x, y, r, fill, true)
	}
	if stroke != nil {
		vector.StrokeCircle(screen, x, y, r, weight, stroke, true)
	}
}

// Polygon draws local vertices after rotating by angle radians and translating to center.
// Each call has its own transform, like p5's push and pop.
func Polygon(screen *ebiten.Image, center *p5math.Vector, angle float64, fill, stroke color.Color, weight float32, vertices ...p5math.Vector) {
	var path vector.Path
	for i, v := range vertices {
		v.Rotate(angle)
		v.Add(center)
		if i == 0 {
			path.MoveTo(v.X, v.Y)
		} else {
			path.LineTo(v.X, v.Y)
		}
	}
	path.Close()
	options := &vector.DrawPathOptions{AntiAlias: true}
	if fill != nil {
		options.ColorScale.SetWithColor(fill)
		vector.FillPath(screen, &path, nil, options)
	}
	if stroke != nil {
		options.ColorScale.SetWithColor(stroke)
		vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: weight}, options)
	}
}

// Mouse returns the cursor in sketch coordinates, including positions outside a dragged window.
func Mouse() *p5math.Vector {
	x, y := ebiten.CursorPosition()
	return p5math.NewVector(float32(x), float32(y))
}
