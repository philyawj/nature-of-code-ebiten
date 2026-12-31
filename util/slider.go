// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package util

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TimeSlider is the 1–20 steps per tick control from chapter 11.
type TimeSlider struct {
	Steps    int
	dragging bool
}

func (s *TimeSlider) Update() {
	x, y := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && x >= 10 && x <= 140 && y >= 220 && y < 240 {
		s.dragging = true
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		s.dragging = false
	}
	if s.dragging {
		s.Steps = 1 + (max(0, min(114, x-18))+3)/6
	}
}

func (s *TimeSlider) Show(screen *ebiten.Image) {
	vector.FillRect(screen, 12, 227, 126, 6, color.Gray{235}, true)
	vector.StrokeRect(screen, 12, 227, 126, 6, 1, color.Gray{160}, true)
	x := float32(18 + (s.Steps-1)*6)
	blue := color.RGBA{0, 122, 255, 255}
	vector.FillRect(screen, 12, 227, x-12, 6, blue, true)
	vector.FillCircle(screen, x, 230, 7, blue, true)
}
