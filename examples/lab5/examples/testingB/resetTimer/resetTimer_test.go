package resetTimer

import "testing"

func sum(data []int) int {
	var sum int
	for _, val := range data {
		sum += val
	}
	return sum
}

func BenchmarkSum(b *testing.B) {
	var data []int
	for i := 0; i < 100000000; i++ {
		data = append(data, i)
	}
	//b.ResetTimer()
	for n := 0; n < b.N; n++ {
		sum(data) // Обработка данных
	}
}
