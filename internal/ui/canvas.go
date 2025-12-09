package ui

import (
	"image"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"mandelbrot_go/internal/mandelbrot"
	"mandelbrot_go/internal/navigation"
)

// MandelbrotCanvas is a custom widget for rendering the Mandelbrot set
type MandelbrotCanvas struct {
	widget.BaseWidget
	renderer *MandelbrotRenderer

	// Navigation state
	state *navigation.State

	// Rendering
	image     *canvas.Raster
	imageData *image.RGBA
	mutex     sync.RWMutex

	// Mouse interaction
	lastMousePos fyne.Position
	isDragging   bool

	// Callbacks
	onRenderComplete func()
}

// NewMandelbrotCanvas creates a new Mandelbrot canvas
func NewMandelbrotCanvas(state *navigation.State) *MandelbrotCanvas {
	width, height := state.Viewport.Width, state.Viewport.Height
	mandelbrotCanvas := &MandelbrotCanvas{
		state:     state,
		imageData: image.NewRGBA(image.Rect(0, 0, width, height)),
	}

	mandelbrotCanvas.image = canvas.NewRaster(mandelbrotCanvas.render)
	mandelbrotCanvas.ExtendBaseWidget(mandelbrotCanvas)

	return mandelbrotCanvas
}

// CreateRenderer creates the renderer for this widget
func (c *MandelbrotCanvas) CreateRenderer() fyne.WidgetRenderer {
	if c.renderer == nil {
		c.renderer = &MandelbrotRenderer{
			canvas: c,
			objects: []fyne.CanvasObject{
				c.image,
			},
		}
	}
	return c.renderer
}

// Refresh triggers a re-render of the Mandelbrot set
func (c *MandelbrotCanvas) Refresh() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Update image data size if needed
	bounds := c.imageData.Bounds()
	if bounds.Dx() != c.state.Viewport.Width || bounds.Dy() != c.state.Viewport.Height {
		c.imageData = image.NewRGBA(image.Rect(0, 0, c.state.Viewport.Width, c.state.Viewport.Height))
	}

	// Trigger re-render
	c.image.Refresh()

	if c.onRenderComplete != nil {
		c.onRenderComplete()
	}
}

// SetRenderCompleteCallback sets a callback to be called when rendering completes
func (c *MandelbrotCanvas) SetRenderCompleteCallback(callback func()) {
	c.onRenderComplete = callback
}

// render is called by the canvas.Raster to generate the image
func (c *MandelbrotCanvas) render(w, h int) image.Image {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Ensure image data is the correct size
	if c.imageData.Bounds().Dx() != w || c.imageData.Bounds().Dy() != h {
		c.state.SetSize(w, h)
		c.imageData = image.NewRGBA(image.Rect(0, 0, w, h))
	}

	// Create color mapper
	colorMapper := mandelbrot.NewColorMapper(c.state.ColorScheme, c.state.MaxIterations)

	// Compute Mandelbrot set
	var iterations [][]int
	if c.state.UseParallel {
		iterations = mandelbrot.ComputeParallel(c.state.Viewport, c.state.MaxIterations)
	} else {
		iterations = c.computeSequential()
	}

	// Convert iterations to colors
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if y < len(iterations) && x < len(iterations[y]) {
				iter := iterations[y][x]
				color := colorMapper.Map(iter)
				c.imageData.Set(x, y, color)
			}
		}
	}

	return c.imageData
}

// computeSequential computes the Mandelbrot set sequentially (for comparison)
func (c *MandelbrotCanvas) computeSequential() [][]int {
	w, h := c.state.Viewport.Width, c.state.Viewport.Height
	result := make([][]int, h)

	for y := range result {
		result[y] = make([]int, w)
		for x := 0; x < w; x++ {
			complexPoint := c.state.Viewport.ScreenToComplex(x, y)
			result[y][x] = mandelbrot.Compute(complexPoint, c.state.MaxIterations)
		}
	}

	return result
}

// MandelbrotRenderer handles the rendering of the MandelbrotCanvas
type MandelbrotRenderer struct {
	canvas  *MandelbrotCanvas
	objects []fyne.CanvasObject
}

// Layout lays out the renderer's objects
func (r *MandelbrotRenderer) Layout(size fyne.Size) {
	r.canvas.image.Resize(size)
	// Trigger a refresh when layout changes
	r.canvas.image.Refresh()
}

// MinSize returns the minimum size
func (r *MandelbrotRenderer) MinSize() fyne.Size {
	return fyne.NewSize(800, 600)
}

// Refresh refreshes the renderer
func (r *MandelbrotRenderer) Refresh() {
	r.canvas.image.Refresh()
	canvas.Refresh(r.canvas)
}

// Objects returns the objects to render
func (r *MandelbrotRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

// Destroy cleans up the renderer
func (r *MandelbrotRenderer) Destroy() {
	// Nothing to clean up
}

// MouseIn is called when the mouse enters the widget
func (c *MandelbrotCanvas) MouseIn(*desktop.MouseEvent) {}

// MouseOut is called when the mouse leaves the widget
func (c *MandelbrotCanvas) MouseOut() {}

// MouseDown is called when a mouse button is pressed
func (c *MandelbrotCanvas) MouseDown(event *desktop.MouseEvent) {
	if event.Button == desktop.MouseButtonPrimary {
		c.isDragging = true
		c.lastMousePos = event.Position
		c.state.StartDrag(int(event.Position.X), int(event.Position.Y))
	}
}

// MouseUp is called when a mouse button is released
func (c *MandelbrotCanvas) MouseUp(*desktop.MouseEvent) {
	c.isDragging = false
	c.state.EndDrag()
}

// MouseMoved is called when the mouse is moved
func (c *MandelbrotCanvas) MouseMoved(event *desktop.MouseEvent) {
	if c.isDragging {
		c.state.Drag(int(event.Position.X), int(event.Position.Y))
		c.Refresh()
		c.lastMousePos = event.Position
	}
}

// Scrolled is called when the mouse wheel is scrolled
func (c *MandelbrotCanvas) Scrolled(event *fyne.ScrollEvent) {
	if event.Scrolled.DY > 0 {
		c.state.ZoomIn(int(event.Position.X), int(event.Position.Y))
	} else {
		c.state.ZoomOut(int(event.Position.X), int(event.Position.Y))
	}
	c.Refresh()
}

// Tapped is called when the widget is tapped
func (c *MandelbrotCanvas) Tapped(*fyne.PointEvent) {
	// Handle tap if needed
}

// TappedSecondary is called when the widget is right-clicked
func (c *MandelbrotCanvas) TappedSecondary(*fyne.PointEvent) {
	// Handle right-click if needed
}
