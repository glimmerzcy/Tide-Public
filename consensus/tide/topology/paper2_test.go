package topology

import (
	"fmt"
	"testing"
)

// 为论文新增生成模拟图

func TopologyOnce(n, k, r, a int, N int) float64 {
	graph := NewGraph(n, r, k, a, OptimallyConnectLayers)
	F := (n - 1) / 3
	th := n - F
	data := graph.MultiTryRandByz(F, th, N)
	return data
}

func Test11(t *testing.T) {
	for n := 81; n <= 1000000; n *= 9 {
		fmt.Println(n)
		for r := 1; r <= 10; r++ {
			data := TopologyOnce(n, 2, r, 1, 1000)
			fmt.Printf("%.3f ", data)
		}
		fmt.Println()
	}
}

func Test111(t *testing.T) {
	n := 9
	for r := 3; r <= 12; r++ {
		n *= 3
		data00 := TopologyOnce(n, 2, r-2, 1, 1000)
		data0 := TopologyOnce(n, 2, r-1, 1, 1000)
		data1 := TopologyOnce(n, 2, r, 1, 1000)
		data2 := TopologyOnce(n, 2, r+1, 1, 1000)
		fmt.Printf("%d %d: %.3f %.3f %.3f %.3f\n", r, n, data00, data0, data1, data2)
	}
}

func Test112(t *testing.T) {

	n := 1
	for i := 1; i <= 12; i++ {
		n *= 3
		if i <= 2 {
			continue
		}
		for r := 1; r <= 12; r++ {
			data := TopologyOnce(n, 2, r, 1, 10000)
			fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		}

	}
}

func Test113(t *testing.T) {
	n := 81
	for r := 1; r <= 20; r++ {
		data := TopologyOnce(n, 4, r, 1, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)
	}
}

func Test114(t *testing.T) {
	var r, k int
	var data float64
	for n := 81; n <= 6561; n *= 3 {
		fmt.Printf("%d: ", n)

		r = 1
		k = 24
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 2
		k = 12
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 3
		k = 8
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 4
		k = 6
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 5
		k = 5
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 6
		k = 4
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 8
		k = 3
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 12
		k = 2
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		fmt.Println()
	}
}

// Test115 result
// 81: 0.590,0.664,0.671,0.668,
// 243: 0.243,0.594,0.658,0.657,
// 729: 0.024,0.462,0.655,0.642,
// 2187: 0.000,0.191,0.594,0.590,
// 6561: 0.000,0.019,0.520,0.453,
// 19683: 0.000,0.000,0.276,0.211,
// 59049: 0.000,0.000,0.067,0.023,
func Test115(t *testing.T) {
	var r, k int
	var data float64
	for n := 81; n <= 59049; n *= 3 {
		fmt.Printf("%d: ", n)

		r = 1
		k = 8
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 2
		k = 4
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 4
		k = 2
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		r = 3
		k = 3
		data = TopologyOnce(n, k, r, k, 10000)
		//fmt.Printf("%d,,%d,,%.3f\n", r, n, data)
		fmt.Printf("%.3f,", data)

		fmt.Println()
	}
}

func Test12(t *testing.T) {
	for n := 1000000; n <= 1000000; n *= 10 {
		fmt.Println(n)
		//for r := 1; r <= 10; r++ {
		for r := 11; r <= 13; r++ {
			data := TopologyOnce(n, 2, r, 1, 1000)
			fmt.Printf("%.3f ", data)
		}
		fmt.Println()
	}
}

func Test13(t *testing.T) {
	n := 10000000
	fmt.Println(n)
	//for r := 1; r <= 10; r++ {
	for r := 7; r <= 15; r++ {
		data := TopologyOnce(n, 2, r, 1, 1000)
		fmt.Printf("%d:%.3f ", r, data)
	}
	fmt.Println()
}

func Test14(t *testing.T) {
	n := 1000
	r := 2
	k := 2
	a := 1

	N := 100000

	graph := NewGraph(n, r, k, a, OptimallyConnectLayers)
	F := (n - 1) / 3
	//th := n - F
	cal := make([]int, n+1)

	result := make([]int, 0, N)
	for i := 0; i < N; i++ {
		result = append(result, graph.TryRandByz(F))
		cal[result[i]]++
	}
	fmt.Println(cal)
	//fmt.Println(cal[667])
	//fmt.Println(result)

	for a, b := range cal {
		if b != 0 {
			fmt.Println(a, b)
		}
	}

}
