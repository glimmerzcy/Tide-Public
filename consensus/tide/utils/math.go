package utils

import (
	"fmt"
	"math"
	"math/rand"
)

func Factorial(x int) float64 {
	fact := 1.0
	for x > 0 {
		fact *= float64(x)
		x--
	}
	return fact
}

func Combination(n, k int) float64 {
	return Factorial(n) / (Factorial(k) * Factorial(n-k))
}

func Shuffle(array []int) {
	rand.Shuffle(len(array), func(i, j int) {
		tmp := array[i]
		array[i] = array[j]
		array[j] = tmp
	})
}

func findFrac() {
	x := 0.011684518013225897
	for i := 3; i <= 10000; i++ {

		if math.Abs(float64(i)*x-math.Round(float64(i)*x)) < 0.00001 {
			fmt.Println(i, float64(i)*x)
		}
	}
}
