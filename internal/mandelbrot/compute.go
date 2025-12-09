package mandelbrot

// Point represents a point in the complex plane
type Point struct {
	X, Y float64
}

// Viewport defines the visible area of the complex plane
type Viewport struct {
	Center Point
	Zoom   float64
	Width  int
	Height int
}

// NewViewport creates a new viewport with default values
func NewViewport(width, height int) *Viewport {
	return &Viewport{
		Center: Point{X: -0.5, Y: 0}, // Center of Mandelbrot set
		Zoom:   1,                    // Initial zoom level
		Width:  width,
		Height: height,
	}
}

// GetBounds returns the complex plane bounds of the viewport
func (v *Viewport) GetBounds() (xmin, xmax, ymin, ymax float64) {
	aspect := float64(v.Width) / float64(v.Height)
	halfHeight := 1.0 / v.Zoom
	halfWidth := halfHeight * aspect

	xmin = v.Center.X - halfWidth
	xmax = v.Center.X + halfWidth
	ymin = v.Center.Y - halfHeight
	ymax = v.Center.Y + halfHeight
	return
}

// ScreenToComplex converts screen coordinates to complex plane coordinates
func (v *Viewport) ScreenToComplex(sx, sy int) complex128 {
	xmin, xmax, ymin, ymax := v.GetBounds()

	x := float64(sx)/float64(v.Width)*(xmax-xmin) + xmin
	y := float64(sy)/float64(v.Height)*(ymax-ymin) + ymin

	return complex(x, y)
}

// ComplexToScreen converts complex plane coordinates to screen coordinates
func (v *Viewport) ComplexToScreen(c complex128) (sx, sy int) {
	xmin, xmax, ymin, ymax := v.GetBounds()

	sx = int((real(c) - xmin) / (xmax - xmin) * float64(v.Width))
	sy = int((imag(c) - ymin) / (ymax - ymin) * float64(v.Height))
	return
}

// ZoomAt zooms the viewport at the given screen coordinates
func (v *Viewport) ZoomAt(sx, sy int, factor float64) {
	centerComplex := v.ScreenToComplex(sx, sy)

	v.Zoom *= factor

	// Adjust center to keep the zoom point fixed
	newCenterComplex := v.ScreenToComplex(sx, sy)
	v.Center.X += real(centerComplex) - real(newCenterComplex)
	v.Center.Y += imag(centerComplex) - imag(newCenterComplex)
}

// Pan moves the viewport by the given screen offset
func (v *Viewport) Pan(dx, dy int) {
	xmin, xmax, ymin, ymax := v.GetBounds()

	// Convert screen movement to complex plane movement
	complexDx := float64(dx) / float64(v.Width) * (xmax - xmin)
	complexDy := float64(dy) / float64(v.Height) * (ymax - ymin)

	v.Center.X -= complexDx
	v.Center.Y -= complexDy
}

// Reset resets the viewport to default values
func (v *Viewport) Reset() {
	v.Center = Point{X: -0.5, Y: 0}
	v.Zoom = 1
}
