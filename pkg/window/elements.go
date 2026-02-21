package window

import (
	"log"

	"github.com/gotk3/gotk3/gtk"
)

func Label(text string) *gtk.Label {
	l, err := gtk.LabelNew(text)
	if err != nil {
		log.Fatal("Unable to create label:", err)
	}
	return l
}

func Button(label string) *gtk.Button {
	btn, err := gtk.ButtonNewWithLabel(label)
	if err != nil {
		log.Fatal("Unable to create button:", err)
	}
	return btn
}

func Box(orientation gtk.Orientation, spacing int) *gtk.Box {
	box, err := gtk.BoxNew(orientation, spacing)
	if err != nil {
		log.Fatal("Unable to create box:", err)
	}
	return box
}

func Entry() *gtk.Entry {
	entry, err := gtk.EntryNew()
	if err != nil {
		log.Fatal("Unable to create entry:", err)
	}
	return entry
}

func TextView() *gtk.TextView {
	textView, err := gtk.TextViewNew()
	if err != nil {
		log.Fatal("Unable to create text view:", err)
	}
	return textView
}
