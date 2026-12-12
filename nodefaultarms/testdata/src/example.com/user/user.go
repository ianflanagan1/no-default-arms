// Package user switches on families that other packages declare.
package user

import (
	"example.com/families"
	"other.org/thirdparty"
)

func OwnModulesEnum(c families.Colour) string {
	switch c {
	case families.Red:
		return "red"
	default: // want `the switch on Colour has a default arm`
		return "other"
	}
}

func AnotherModulesEnum(l thirdparty.Level) string {
	switch l {
	case thirdparty.Low:
		return "low"
	default:
		return "other"
	}
}

func AnotherModulesSealedInterface(e thirdparty.Event) string {
	switch e.(type) {
	case thirdparty.Started:
		return "started"
	default:
		return "other"
	}
}
