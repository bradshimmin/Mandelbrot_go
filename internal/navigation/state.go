package navigation

import (
	"mandelbrot_go/internal/mandelbrot"
)

// State manages the navigation state of the Mandelbrot explorer
type State struct {
	Viewport      *mandelbrot.Viewport
	MaxIterations int
	ColorScheme   mandelbrot.ColorScheme

	// Mouse tracking
	LastMouseX int
	LastMouseY int
	IsDragging bool

	// Performance settings
	UseParallel bool
}

// NewState creates a new navigation state
func NewState(width, height int) *State {
	return &State{
		Viewport:      mandelbrot.NewViewport(width, height),
		MaxIterations: 100,
		ColorScheme:   mandelbrot.ColorSchemeBlue,
		LastMouseX:    -1,
		LastMouseY:    -1,
		IsDragging:    false,
		UseParallel:   true,
	}
}

// SetSize updates the viewport size
func (s *State) SetSize(width, height int) {
	s.Viewport.Width = width
	s.Viewport.Height = height
}

// ZoomIn zooms in at the specified coordinates
func (s *State) ZoomIn(x, y int) {
	s.Viewport.ZoomAt(x, y, 1.5)
}

// ZoomOut zooms out at the specified coordinates
func (s *State) ZoomOut(x, y int) {
	s.Viewport.ZoomAt(x, y, 1.0/1.5)
}

// StartDrag begins a drag operation
func (s *State) StartDrag(x, y int) {
	s.LastMouseX = x
	s.LastMouseY = y
	s.IsDragging = true
}

// Drag continues a drag operation
func (s *State) Drag(x, y int) {
	if s.IsDragging {
		dx := x - s.LastMouseX
		dy := y - s.LastMouseY
		s.Viewport.Pan(dx, dy)
		s.LastMouseX = x
		s.LastMouseY = y
	}
}

// EndDrag ends a drag operation
func (s *State) EndDrag() {
	s.IsDragging = false
}

// Reset resets the view to default
func (s *State) Reset() {
	s.Viewport.Reset()
	s.MaxIterations = 100
}

// IncreaseIterations increases the maximum iteration count
func (s *State) IncreaseIterations() {
	s.MaxIterations = min(s.MaxIterations+50, 1000)
}

// DecreaseIterations decreases the maximum iteration count
func (s *State) DecreaseIterations() {
	s.MaxIterations = max(s.MaxIterations-50, 50)
}

// SetColorScheme changes the color scheme
func (s *State) SetColorScheme(scheme mandelbrot.ColorScheme) {
	s.ColorScheme = scheme
}

// GetInfo returns current navigation information
func (s *State) GetInfo() (centerX, centerY, zoom float64, iterations int, scheme string) {
	centerX = s.Viewport.Center.X
	centerY = s.Viewport.Center.Y
	zoom = s.Viewport.Zoom
	iterations = s.MaxIterations

	switch s.ColorScheme {
	case mandelbrot.ColorSchemeBlue:
		scheme = "Blue"
	case mandelbrot.ColorSchemeFire:
		scheme = "Fire"
	case mandelbrot.ColorSchemeGrayscale:
		scheme = "Grayscale"
	case mandelbrot.ColorSchemeRainbow:
		scheme = "Rainbow"
	default:
		scheme = "Unknown"
	}

	return
}

// Helper functions
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
