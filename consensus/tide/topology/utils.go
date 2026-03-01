package topology

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixMilli())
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

func CountThreshold(data []int, th int) int {
	cnt := 0
	for _, d := range data {
		if d >= th {
			cnt++
		}
	}
	return cnt
}

func CountThresholdRadio(data []int, th int) float64 {
	return float64(CountThreshold(data, th)) / float64(len(data))
}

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
