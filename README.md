# Mandelbrot Set Explorer

A beautiful, interactive Mandelbrot set explorer written in Go using the Fyne GUI framework.

## Features

- **Interactive Navigation**: Zoom and pan through the infinite complexity of the Mandelbrot set
- **Multiple Color Schemes**: Choose from Blue, Fire, Grayscale, and Rainbow color palettes
- **Performance Options**: Toggle between parallel and sequential computation
- **Adjustable Quality**: Control iteration count for detail vs performance
- **Keyboard Shortcuts**: Quick navigation with keyboard controls

## Controls

### Mouse
- **Scroll Wheel**: Zoom in/out at cursor position
- **Click and Drag**: Pan around the fractal

### Keyboard
- **+ / =**: Zoom in at center
- **-**: Zoom out from center  
- **R**: Reset view to default

### UI Controls
- **Zoom In/Out buttons**: Zoom at center point
- **Reset button**: Return to initial view
- **Iterations slider**: Adjust rendering quality (50-1000)
- **Color scheme selector**: Choose visualization colors
- **Parallel computation**: Toggle performance mode

## Installation

### Prerequisites
- Go 1.19 or later
- For GUI support on macOS: Xcode Command Line Tools
- For GUI support on Linux: OpenGL development libraries

### Build from Source
```bash
git clone <repository-url>
cd mandelbrot_go
go mod tidy
go build -o mandelbrot_explorer .
./mandelbrot_explorer
```

### Quick Start
```bash
# Build and run
go build -o mandelbrot_explorer . && ./mandelbrot_explorer
```

## Status

✅ **Working Application**: The Mandelbrot Set Explorer is fully functional with:
- Interactive zoom and pan navigation
- Multiple color schemes (Blue, Fire, Grayscale, Rainbow)
- Parallel computation for performance
- Real-time status display
- Keyboard shortcuts (+/- zoom, R reset)
- Adjustable quality settings

### Known Issues
- Initial render may require manual refresh via controls
- Canvas size adjusts automatically to window size

## Project Structure

```
mandelbrot_go/
├── main.go                    # Application entry point
├── internal/
│   ├── mandelbrot/
│   │   ├── compute.go         # Viewport and coordinate management
│   │   ├── algorithm.go       # Core Mandelbrot computation
│   │   └── color.go          # Color mapping functions
│   ├── navigation/
│   │   └── state.go          # Navigation state management
│   └── ui/
│       ├── app.go            # Main application setup
│       ├── canvas.go         # Custom rendering widget
│       └── controls.go       # UI controls panel
└── README.md
```

## Technical Details

### Mandelbrot Algorithm
The application uses the classic escape time algorithm:
- For each pixel, map screen coordinates to complex plane
- Iterate `z = z² + c` until |z| > 2 or max iterations reached
- Color based on iteration count

### Performance Features
- **Parallel Computation**: Uses goroutines to compute rows concurrently
- **Adaptive Rendering**: Adjustable iteration count based on zoom level
- **Efficient Color Mapping**: Optimized color palette generation

### GUI Framework
Built with [Fyne](https://fyne.io/), a cross-platform GUI toolkit for Go that provides:
- Native look and feel on each platform
- Hardware-accelerated rendering
- Responsive layout system

## License

This project is open source. See LICENSE file for details.

## Contributing

Contributions are welcome! Please feel free to submit pull requests or open issues for bugs and feature requests.

### Development Setup
```bash
# Install development dependencies
go get fyne.io/fyne/v2/cmd/fyne

# Run in development mode
go run .
```

### Building for Distribution
```bash
# Build for current platform
go build -o mandelbrot_explorer .

# Build for multiple platforms (requires Fyne CLI)
fyne package -os darwin -arch amd64
fyne package -os windows -arch amd64  
fyne package -os linux -arch amd64
```