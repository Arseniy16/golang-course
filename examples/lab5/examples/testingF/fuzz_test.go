package testingF

import (
	"testing"
)

func RoundLength(str string) int {
	length := len(str)
	roundedLength := length + (length % 2)
	return roundedLength
}

func FuzzMyFunction(f *testing.F) {
	f.Add("string for seed corpus")
	f.Fuzz(func(t *testing.T, str string) {
		RoundLength(str)
	})
}
