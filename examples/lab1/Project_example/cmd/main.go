package main

import "example/pkg/mySort"
import util "example/internal/arrUtil"

func main() {
	ar := []int{44, 55, 12, 42, 94, 18, 6, 67}
	mySort.BubbleSort(ar)
	util.PrintArray(ar)

	ar = []int{5, 35, 12, 24, 21, 98, 6, 10}
	mySort.SelectSort(ar)
	util.PrintArray(ar)
}