package mandelbrot

import (
	"math/cmplx"
	"sync"
)

// Compute calculates the Mandelbrot iteration count for a complex number
func Compute(c complex128, maxIterations int) int {
	var z complex128

	for n := 0; n < maxIterations; n++ {
		if cmplx.Abs(z) > 2 {
			return n
		}
		z = z*z + c
	}

	return maxIterations
}

// ComputeParallel computes the Mandelbrot set for all pixels in parallel
func ComputeParallel(viewport *Viewport, maxIterations int) [][]int {
	result := make([][]int, viewport.Height)
	for y := range result {
		result[y] = make([]int, viewport.Width)
	}

	var wg sync.WaitGroup

	// Compute each row in parallel
	for y := range viewport.Height {
		wg.Add(1)
		go func(row int) {
			defer wg.Done()
			for x := range viewport.Width {
				c := viewport.ScreenToComplex(x, row)
				result[row][x] = Compute(c, maxIterations)
			}
		}(y)
	}

	wg.Wait()
	return result
}
