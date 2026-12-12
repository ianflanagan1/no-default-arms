// Package thirdparty stands for another module's families.
package thirdparty

// Level is another module's enum.
type Level int

// The levels.
const (
	Low Level = iota
	High
)

// Event is another module's sealed interface.
type Event interface{ isEvent() }

// Started is an Event.
type Started struct{}

func (Started) isEvent() {}
