package util

// Single interface
type saver interface {
	Save() error
}

// Embedded interface
type helper interface {
	saver
	Display()
}
