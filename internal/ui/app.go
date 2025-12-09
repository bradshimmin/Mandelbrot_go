package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"mandelbrot_go/internal/navigation"
)

// App represents the Mandelbrot explorer application
type App struct {
	fyneApp  fyne.App
	window   fyne.Window
	state    *navigation.State
	canvas   *MandelbrotCanvas
	controls *ControlsPanel
}

// NewApp creates a new Mandelbrot explorer application
func NewApp() *App {
	fyneApp := app.New()
	fyneApp.Settings().SetTheme(&MandelbrotTheme{})

	window := fyneApp.NewWindow("Mandelbrot Set Explorer")
	window.Resize(fyne.NewSize(1200, 800))
	window.CenterOnScreen()

	// Initialize navigation state
	state := navigation.NewState(800, 600)

	// Create UI components
	canvas := NewMandelbrotCanvas(state)

	app := &App{
		fyneApp: fyneApp,
		window:  window,
		state:   state,
		canvas:  canvas,
	}

	// Create controls
	controls := NewControlsPanel(state, func() {
		canvas.Refresh()
	})
	app.controls = controls

	// Set canvas callback to update status after render
	canvas.SetRenderCompleteCallback(func() {
		controls.UpdateStatus()
	})

	// Layout the UI
	app.setupLayout()

	return app
}

// setupLayout sets up the main application layout
func (a *App) setupLayout() {
	// Main content area with canvas and controls
	content := container.NewHSplit(
		a.canvas,
		a.controls.GetContainer(),
	)
	content.Resize(fyne.NewSize(1200, 800))
	content.SetOffset(0.7) // Give more space to the canvas

	a.window.SetContent(content)
}

// Run starts the application
func (a *App) Run() {
	// Show window first
	a.window.Show()

	// Initial render
	a.canvas.Refresh()
	a.controls.UpdateStatus()

	a.window.ShowAndRun()
}

// MandelbrotTheme is a custom theme for the application
type MandelbrotTheme struct{}

func (t *MandelbrotTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{R: 30, G: 30, B: 30, A: 255}
	case theme.ColorNameForeground:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameButton:
		return color.RGBA{R: 60, G: 60, B: 60, A: 255}
	case theme.ColorNameDisabled:
		return color.RGBA{R: 100, G: 100, B: 100, A: 255}
	default:
		return color.RGBA{R: 128, G: 128, B: 128, A: 255}
	}
}

func (t *MandelbrotTheme) Font(style fyne.TextStyle) fyne.Resource {
	// Use default theme font
	return theme.DefaultTheme().Font(style)
}

func (t *MandelbrotTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	// Use default theme icons
	return theme.DefaultTheme().Icon(name)
}

func (t *MandelbrotTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 14
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInlineIcon:
		return 20
	case theme.SizeNameSeparatorThickness:
		return 2
	default:
		return 12 // Default fallback size
	}
}
