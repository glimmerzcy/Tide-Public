package utils

import "math/rand"

func GetByzArray(n, f int) []bool {
	//f := (n - 1) / 3
	arr := make([]bool, n)
	for i := 0; i < f; i++ {
		arr[i] = false
	}
	for i := f; i < n; i++ {
		arr[i] = true
	}
	rand.Shuffle(n, func(i, j int) {
		temp := arr[i]
		arr[i] = arr[j]
		arr[j] = temp
	})
	return arr
}

func GetByzConfig(n, f int) []bool {
	arr := make([]bool, n)
	for i := 0; i < f; i++ {
		arr[i] = true
	}
	rand.Shuffle(n, func(i, j int) {
		temp := arr[i]
		arr[i] = arr[j]
		arr[j] = temp
	})
	return arr
}
