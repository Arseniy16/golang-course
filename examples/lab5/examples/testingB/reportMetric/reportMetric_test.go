package reportMetric

import "testing"

func BenchmarkProcessData(b *testing.B) {
	var addOperations int
	for n := 0; n < b.N; n++ {
		a := 5
		c := 6
		d := a + c
		addOperations++
		e := d + a
		addOperations++
		_ = e
	}
	b.ReportMetric(float64(addOperations), "addOps")
}
