package main

// Player represents the player character
type Player struct {
	x, y       float64
	vx, vy     float64
	width      float64
	height     float64
	onGround   bool
}

// NewPlayer creates a new player at the specified position
func NewPlayer(x, y float64) *Player {
	return &Player{
		x:      x,
		y:      y,
		width:  20,
		height: 30,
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
	if checkCollision(p.x, p.y) {
		p.x -= p.vx
	}

	// Move vertically and check collisions
	p.y += p.vy
	if checkCollision(p.x, p.y) {
		if p.vy > 0 {
			// Landing on ground
			p.onGround = true
		}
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

// IsOnGround returns whether the player is on the ground
func (p *Player) IsOnGround() bool {
	return p.onGround
}
