package reportAllocs

import (
	"fmt"
	"testing"
)

func BenchmarkSample(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := fmt.Sprintf("%d", 42)
		b := fmt.Sprintf("%d", 42)
		_ = x
		_ = b
	}
}
