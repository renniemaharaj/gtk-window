# gtk-window

A minimal Go wrapper around [gotk3/gtk](https://github.com/gotk3/gotk3) that simplifies GTK window initialization and management.

## Features

- **Simplified Initialization**: `OpenWindow()` handles all GTK boilerplate setup
- **Automatic Connection**: Properly initializes GTK, creates windows, and manages the main event loop
- **Builder Pattern**: Define window contents through a clean callback function
- **Helper Functions**: Common GTK widgets (`Label`, `Button`, `Box`, `Entry`, `TextView`) with error handling pre-built

## Installation

```bash
go get github.com/renniemaharaj/gtk-window
```

## Usage

The `OpenWindow()` function is the main entry point. It:

1. Initializes GTK
2. Creates a new window with the specified title
3. Calls your body function to populate the window
4. Sets default window size (800x600)
5. Shows all widgets
6. Starts the GTK main event loop

```go
package main

import (
	"github.co/remnniemaharaj/gtk-window/pkg/window"
	"github.com/gotk3/gotk3/gtk"
)

func main() {
	window.OpenWindow("My App", func(win *gtk.Window) {
		box := window.Box(gtk.ORIENTATION_VERTICAL, 10)
		label := window.Label("Hello, World!")
		button := window.Button("Click Me")

		box.PackStart(label, true, true, 0)
		box.PackStart(button, true, true, 0)

		win.Add(box)
	})
}
```

## API

### OpenWindow(title string, body func(\*gtk.Window))

Creates and displays a GTK window with the given title. The `body` function receives the window and should configure its contents.

### Helper Widgets

- `Label(text string) *gtk.Label` - Create a text label
- `Button(label string) *gtk.Button` - Create a clickable button
- `Box(orientation gtk.Orientation, spacing int) *gtk.Box` - Create a container
- `Entry() *gtk.Entry` - Create a text input field
- `TextView() *gtk.TextView` - Create a multi-line text editor

### Advanced Customization

For custom initialization or finalization logic, use:

- `SetBeforeBodyBoilerplate(overrideFunc func())` - Customize GTK initialization
- `SetAfterBodyBoilerplate(win *gtk.Window, overrideFunc func(*gtk.Window))` - Customize window finalization
- Use gtk native api

## Requirements

- Go 1.25.3 or later
- GTK 3.0+
- gotk3 bindings
