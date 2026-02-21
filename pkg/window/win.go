package window

import (
	"log"

	"github.com/gotk3/gotk3/gtk"
)

func OpenWindow(title string, body func(*gtk.Window)) {
	// Initialize GTK without parsing any command line arguments.
	SetBeforeBodyBoilerplate(nil)

	// Create a new top level window, set its title, and connect it to the
	win := NewWindowConnectedWithTitle(title)

	// Call the provided body function to set up the window's contents.
	body(win)

	// Finish setting up the window and start the GTK main loop.
	SetAfterBodyBoilerplate(win, nil)
}

// SetAfterBodyBoilerplate performs the necessary steps to finalize the window setup and start the GTK main loop.
// It sets the default window size, shows all widgets contained in the window, and begins executing the GTK main loop.
func SetAfterBodyBoilerplate(win *gtk.Window, overrideFunc func(*gtk.Window)) {
	// If an override function is provided, call it with the window as an argument.
	if overrideFunc != nil {
		overrideFunc(win)
	}

	// Set the default window size.
	win.SetDefaultSize(800, 600)

	// Recursively show all widgets contained in this window.
	ShowWindow(win)

	// Begin executing the GTK main loop.  This blocks until
	// gtk.MainQuit() is run.
	gtk.Main()
}

// Use this function to set prerequisites for window creation, such as initializing GTK.
// If overrideFunc is provided, it will be called instead of the default GTK initialization.
func SetBeforeBodyBoilerplate(overrideFunc func()) {
	// Initialize GTK without parsing any command line arguments.
	if overrideFunc != nil {
		overrideFunc()
		return
	}

	gtk.Init(nil)
}

// NewWindowConnectedWithTitle creates a new top-level window, sets its title, and connects it to the main window signals.
func NewWindowConnectedWithTitle(title string) *gtk.Window {
	win := CreateMainWindow()
	win.SetTitle(title)
	ConnectToMainWindow(win)
	return win
}

// CreateMainWindow creates a new top-level GTK window and returns it.
// If there is an error during window creation, it logs the error and terminates the program.
func CreateMainWindow() *gtk.Window {
	win, err := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	if err != nil {
		log.Fatal("Unable to create window:", err)
	}
	return win

}

// ConnectToMainWindow connects the "destroy" signal of the window to the gtk.MainQuit function, ensuring that the application will exit when the window is closed.
func ConnectToMainWindow(win *gtk.Window) {
	win.Connect("destroy", func() {
		gtk.MainQuit()
	})
}

// ShowWindow recursively shows all widgets contained in the given window.
func ShowWindow(win *gtk.Window) {
	win.ShowAll()
}
