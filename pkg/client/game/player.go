package game

import "erosioncascade/pkg/shared/types"

// Player represents the player character
type Player struct {
	x, y     float64
	vx, vy   float64
	width    float64
	height   float64
	onGround bool
}

// NewPlayer creates a new player at the specified position
func NewPlayer(x, y float64) *Player {
	return &Player{
		x:      x,
		y:      y,
		width:  40,
		height: 60,
	}
}

// Update updates the player's physics and position
func (p *Player) Update(input InputState, checkCollision func(x, y float64) bool) {
	// Handle horizontal movement
	p.vx = 0
	if input.Left {
		p.vx = -MoveSpeed
	}
	if input.Right {
		p.vx = MoveSpeed
	}

	// Handle rocket thrust
	if input.Thrust {
		p.vy += RocketThrust
		if p.vy < MaxRiseSpeed {
			p.vy = MaxRiseSpeed
		}
	} else {
		// Apply gravity when not thrusting
		p.vy += Gravity
		if p.vy > MaxFallSpeed {
			p.vy = MaxFallSpeed
		}
	}

	// Move horizontally and check collisions
	p.x += p.vx
	// Check multiple points on the player's bounding box
	collided := checkCollision(p.x, p.y) ||
		checkCollision(p.x+p.width, p.y) ||
		checkCollision(p.x, p.y+p.height) ||
		checkCollision(p.x+p.width, p.y+p.height)
	if collided {
		p.x -= p.vx
	}

	// Move vertically and check collisions
	p.y += p.vy
	// Check bottom of player for ground collision
	groundCollision := checkCollision(p.x, p.y+p.height) ||
		checkCollision(p.x+p.width, p.y+p.height) ||
		checkCollision(p.x+p.width/2, p.y+p.height)
	// Check top of player for ceiling collision
	ceilingCollision := checkCollision(p.x, p.y) ||
		checkCollision(p.x+p.width, p.y) ||
		checkCollision(p.x+p.width/2, p.y)

	if groundCollision && p.vy > 0 {
		// Landing on ground
		p.y -= p.vy
		p.vy = 0
		p.onGround = true
	} else if ceilingCollision && p.vy < 0 {
		// Hit ceiling
		p.y -= p.vy
		p.vy = 0
	} else {
		p.onGround = false
	}
}

// GetPosition returns the player's center position
func (p *Player) GetPosition() (x, y float64) {
	return p.x + p.width/2, p.y + p.height/2
}

// GetBounds returns the player's bounding box
func (p *Player) GetBounds() (x, y, width, height float64) {
	return p.x, p.y, p.width, p.height
}

// ToState converts the player to a PlayerState for networking
func (p *Player) ToState(id uint32) types.PlayerState {
	return types.PlayerState{
		ID: id,
		Position: types.Vec2{
			X: p.x,
			Y: p.y,
		},
		Velocity: types.Vec2{
			X: p.vx,
			Y: p.vy,
		},
		OnGround: p.onGround,
		Width:    p.width,
		Height:   p.height,
	}
}

// FromState updates the player from a PlayerState (from network)
func (p *Player) FromState(state types.PlayerState) {
	p.x = state.Position.X
	p.y = state.Position.Y
	p.vx = state.Velocity.X
	p.vy = state.Velocity.Y
	p.onGround = state.OnGround
	p.width = state.Width
	p.height = state.Height
}

// SetPosition sets the player's position
func (p *Player) SetPosition(x, y float64) {
	p.x = x
	p.y = y
}

// SetVelocity sets the player's velocity
func (p *Player) SetVelocity(vx, vy float64) {
	p.vx = vx
	p.vy = vy
}

// UpdateFromInput updates player based on input (client-side prediction)
func (p *Player) UpdateFromInput(input InputState) {
	// Simple movement without collision (server will correct)
	p.vx = 0
	if input.Left {
		p.vx = -MoveSpeed
	}
	if input.Right {
		p.vx = MoveSpeed
	}

	// Apply movement
	p.x += p.vx
	p.y += p.vy
}
