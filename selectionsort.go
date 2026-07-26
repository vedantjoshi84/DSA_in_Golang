package main

import "fmt"

func main() {
	arr := []int{64, 34, 25, 12, 22, 11, 90}
	selectionsort(arr)
	fmt.Println(arr)
}

func selectionsort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		swapped := false
		minIndex := i
		for j := i+1; j < n; j++ {
			if arr[j] < arr[minIndex] {
				minIndex = j
				swapped = true
			}
		}
		if !swapped {
			break
		}
		arr[i], arr[minIndex] = arr[minIndex], arr[i]
	}
}