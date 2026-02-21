package main

import (
	"log"

	"github.co/remnniemaharaj/gtk-window/pkg/window"
	"github.com/gotk3/gotk3/gtk"
)

func main() {
	// Open a new GTK window with the title "GTK Playground".
	// The body of the window is defined by the provided function.
	window.OpenWindow("GTK Playground", func(win *gtk.Window) {
		box := window.Box(gtk.ORIENTATION_VERTICAL, 10)
		label := window.Label("Hello, GTK!")
		button := window.Button("Click Me")

		box.PackStart(label, true, true, 0)
		box.PackStart(button, true, true, 0)

		win.Add(box)
	})
	log.Fatal("Unexpectedly returned from OpenWindow")
}
