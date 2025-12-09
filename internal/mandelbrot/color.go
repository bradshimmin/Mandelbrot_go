package mandelbrot

import (
	"image/color"
)

// ColorScheme defines how to map iteration counts to colors
type ColorScheme int

const (
	// ColorSchemeBlue uses blue gradient
	ColorSchemeBlue ColorScheme = iota
	// ColorSchemeFire uses fire colors (red, orange, yellow)
	ColorSchemeFire
	// ColorSchemeGrayscale uses grayscale
	ColorSchemeGrayscale
	// ColorSchemeRainbow uses rainbow colors
	ColorSchemeRainbow
)

// ColorMapper maps iteration counts to colors
type ColorMapper struct {
	Scheme        ColorScheme
	MaxIterations int
}

// NewColorMapper creates a new color mapper
func NewColorMapper(scheme ColorScheme, maxIterations int) *ColorMapper {
	return &ColorMapper{
		Scheme:        scheme,
		MaxIterations: maxIterations,
	}
}

// Map maps an iteration count to a color
func (cm *ColorMapper) Map(iterations int) color.Color {
	if iterations == cm.MaxIterations {
		return color.Black
	}

	switch cm.Scheme {
	case ColorSchemeBlue:
		return cm.mapBlue(iterations)
	case ColorSchemeFire:
		return cm.mapFire(iterations)
	case ColorSchemeGrayscale:
		return cm.mapGrayscale(iterations)
	case ColorSchemeRainbow:
		return cm.mapRainbow(iterations)
	default:
		return cm.mapBlue(iterations)
	}
}

// mapBlue creates a blue gradient
func (cm *ColorMapper) mapBlue(iterations int) color.Color {
	ratio := float64(iterations) / float64(cm.MaxIterations)

	r := uint8(ratio * 100)
	g := uint8(ratio * 150)
	b := uint8(200 + ratio*55)

	return color.RGBA{R: r, G: g, B: b, A: 255}
}

// mapFire creates fire colors
func (cm *ColorMapper) mapFire(iterations int) color.Color {
	ratio := float64(iterations) / float64(cm.MaxIterations)

	var r, g, b uint8

	if ratio < 0.25 {
		// Black to red
		r = uint8(ratio * 4 * 255)
		g = 0
		b = 0
	} else if ratio < 0.5 {
		// Red to orange
		r = 255
		g = uint8((ratio - 0.25) * 4 * 165)
		b = 0
	} else if ratio < 0.75 {
		// Orange to yellow
		r = 255
		g = uint8(165 + (ratio-0.5)*4*90)
		b = 0
	} else {
		// Yellow to white
		r = 255
		g = 255
		b = uint8((ratio - 0.75) * 4 * 255)
	}

	return color.RGBA{R: r, G: g, B: b, A: 255}
}

// mapGrayscale creates grayscale colors
func (cm *ColorMapper) mapGrayscale(iterations int) color.Color {
	ratio := float64(iterations) / float64(cm.MaxIterations)
	value := uint8(ratio * 255)

	return color.RGBA{R: value, G: value, B: value, A: 255}
}

// mapRainbow creates rainbow colors
func (cm *ColorMapper) mapRainbow(iterations int) color.Color {
	ratio := float64(iterations) / float64(cm.MaxIterations)

	// HSV to RGB conversion for rainbow effect
	h := ratio * 360.0
	s := 1.0
	v := 1.0

	c := v * s
	x := c * (1.0 - absFloat64(modFloat64(h/60.0, 2.0)-1.0))
	m := v - c

	var r, g, b float64

	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	return color.RGBA{
		R: uint8((r + m) * 255),
		G: uint8((g + m) * 255),
		B: uint8((b + m) * 255),
		A: 255,
	}
}

// Helper functions for rainbow color mapping
func absFloat64(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func modFloat64(a, b float64) float64 {
	return a - b*float64(int(a/b))
}
