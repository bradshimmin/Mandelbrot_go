package main

import (
	"log"

	"mandelbrot_go/internal/ui"
)

func main() {
	app := ui.NewApp()
	if app == nil {
		log.Fatal("Failed to create application")
	}

	app.Run()
}
