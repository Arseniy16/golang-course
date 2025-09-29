package mySort

import (
	"testing"
)

func BenchmarkBubbleSort(b *testing.B) {
	for n := 0; n < b.N; n++ {
		BubbleSort([]int{9, 8, 7, 6, 5, 4, 3, 2, 1})
	}
}

func BenchmarkSelectSort(b *testing.B) {
	for n := 0; n < b.N; n++ {
		SelectSort([]int{9, 8, 7, 6, 5, 4, 3, 2, 1})
	}
}
