package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"mandelbrot_go/internal/mandelbrot"
	"mandelbrot_go/internal/navigation"
)

// ControlsPanel provides UI controls for the Mandelbrot explorer
type ControlsPanel struct {
	container *fyne.Container
	state     *navigation.State
	onRefresh func()

	// UI elements
	statusLabel      *widget.Label
	iterationsSlider *widget.Slider
	colorSelect      *widget.Select
	parallelCheck    *widget.Check
}

// NewControlsPanel creates a new controls panel
func NewControlsPanel(state *navigation.State, onRefresh func()) *ControlsPanel {
	panel := &ControlsPanel{
		state:     state,
		onRefresh: onRefresh,
	}

	panel.createUI()

	// Initial status update after UI is created
	panel.UpdateStatus()

	return panel
}

// createUI creates the UI elements
func (p *ControlsPanel) createUI() {
	// Status label
	p.statusLabel = widget.NewLabel("Ready")

	// Zoom controls
	zoomInBtn := widget.NewButton("Zoom In (+)", func() {
		centerX := p.state.Viewport.Width / 2
		centerY := p.state.Viewport.Height / 2
		p.state.ZoomIn(centerX, centerY)
		p.onRefresh()
	})

	zoomOutBtn := widget.NewButton("Zoom Out (-)", func() {
		centerX := p.state.Viewport.Width / 2
		centerY := p.state.Viewport.Height / 2
		p.state.ZoomOut(centerX, centerY)
		p.onRefresh()
	})

	resetBtn := widget.NewButton("Reset (R)", func() {
		p.state.Reset()
		p.updateIterationsSlider()
		p.onRefresh()
	})

	zoomContainer := container.NewHBox(zoomInBtn, zoomOutBtn, resetBtn)

	// Iterations slider
	p.iterationsSlider = widget.NewSlider(50, 1000)
	p.iterationsSlider.SetValue(float64(p.state.MaxIterations))
	p.iterationsSlider.OnChanged = func(value float64) {
		p.state.MaxIterations = int(value)
		p.onRefresh()
	}

	iterationsLabel := widget.NewLabel("Iterations:")
	iterationsContainer := container.NewHBox(iterationsLabel, p.iterationsSlider)

	// Color scheme selector
	p.colorSelect = widget.NewSelect([]string{
		"Blue",
		"Fire",
		"Grayscale",
		"Rainbow",
	}, nil)
	p.colorSelect.SetSelected("Blue")

	// Set callback after initial selection to avoid triggering during init
	p.colorSelect.OnChanged = func(selected string) {
		var scheme mandelbrot.ColorScheme
		switch selected {
		case "Blue":
			scheme = mandelbrot.ColorSchemeBlue
		case "Fire":
			scheme = mandelbrot.ColorSchemeFire
		case "Grayscale":
			scheme = mandelbrot.ColorSchemeGrayscale
		case "Rainbow":
			scheme = mandelbrot.ColorSchemeRainbow
		default:
			scheme = mandelbrot.ColorSchemeBlue
		}
		p.state.SetColorScheme(scheme)
		p.onRefresh()
	}

	colorContainer := container.NewHBox(widget.NewLabel("Colors:"), p.colorSelect)

	// Parallel computation checkbox
	p.parallelCheck = widget.NewCheck("Parallel Computation", func(checked bool) {
		p.state.UseParallel = checked
		p.onRefresh()
	})
	p.parallelCheck.SetChecked(p.state.UseParallel)

	// Instructions
	instructions := widget.NewLabel("Mouse: Scroll to zoom, drag to pan\nKeyboard: +/- zoom, R reset")

	// Layout the controls
	p.container = container.NewVBox(
		widget.NewCard("", "Controls", container.NewVBox(
			zoomContainer,
			iterationsContainer,
			colorContainer,
			p.parallelCheck,
		)),
		widget.NewCard("", "Info", container.NewVBox(
			p.statusLabel,
		)),
		widget.NewCard("", "Instructions", instructions),
	)
}

// GetContainer returns the container for this panel
func (p *ControlsPanel) GetContainer() *fyne.Container {
	return p.container
}

// UpdateStatus updates the status label with current navigation info
func (p *ControlsPanel) UpdateStatus() {
	centerX, centerY, zoom, iterations, scheme := p.state.GetInfo()
	status := fmt.Sprintf("Center: (%.6f, %.6f)\nZoom: %.2fx\nIterations: %d\nScheme: %s", centerX, centerY, zoom, iterations, scheme)
	p.statusLabel.SetText(status)
}

// updateIterationsSlider updates the iterations slider value
func (p *ControlsPanel) updateIterationsSlider() {
	p.iterationsSlider.SetValue(float64(p.state.MaxIterations))
}
