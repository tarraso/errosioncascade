package main

import "github.com/hajimehoshi/ebiten/v2"

// InputState represents the current input state
type InputState struct {
	Left   bool
	Right  bool
	Thrust bool
}

// ReadInput reads the current input state from keyboard
func ReadInput() InputState {
	return InputState{
		Left:   ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA),
		Right:  ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD),
		Thrust: ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyW),
	}
}
