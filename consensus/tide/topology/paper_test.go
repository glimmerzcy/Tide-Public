package topology

import (
	"fmt"
	"math"
	"testing"
)

// 为论文生成模拟图

func TopologyMultiStep(series string, n, k, r, a int, F, N, step int) {
	graph := NewGraph(n, r, k, a, OptimallyConnectLayers)
	data := graph.TestMultiStep(F, N, step)

	for i, d := range data {
		f := int(float64(F) / float64(step) * float64(i))
		fmt.Printf("%d,,%s-%d-%d-%d,,%.2f\n",
			f,
			series, k, r, a,
			d)
	}
}

func Test100Byz(t *testing.T) {
	n := 100
	F := (n - 1) / 3
	N := 10000
	step := 20

	TopologyMultiStep("HotStuff", n, n-1, 1, 1, F, N, step)
	TopologyMultiStep("Kauri", n, 10, 1, 1, F, N, step)
	TopologyMultiStep("Tide", n, 2, 1, 1, F, N, step)
	TopologyMultiStep("Tide", n, 2, 1, 2, F, N, step)
	TopologyMultiStep("Tide", n, 2, 2, 1, F, N, step)
	TopologyMultiStep("Tide", n, 2, 2, 2, F, N, step)
	TopologyMultiStep("Tide", n, 2, 3, 1, F, N, step)
	TopologyMultiStep("Tide", n, 2, 3, 2, F, N, step)

}

func Test500Byz(t *testing.T) {
	n := 500
	F := (n - 1) / 3
	N := 10000
	step := 20

	sn := int(math.Sqrt(float64(n)))

	//TopologyMultiStep("HotStuff", n, n-1, 1, 1, F, N, step)
	TopologyMultiStep("Kauri", n, sn, 1, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 1, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 1, 2, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 2, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 2, 2, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 3, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 3, 2, F, N, step)

}

func Test1000Byz(t *testing.T) {
	n := 1000
	F := (n - 1) / 3
	N := 10000
	step := 20

	sn := int(math.Sqrt(float64(n)))

	//TopologyMultiStep("HotStuff", n, n-1, 1, 1, F, N, step)
	TopologyMultiStep("Kauri", n, sn, 1, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 1, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 1, 2, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 2, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 2, 2, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 3, 1, F, N, step)
	//TopologyMultiStep("Tide", n, 2, 3, 2, F, N, step)
	TopologyMultiStep("Tide", n, 2, 4, 1, F, N, step)
	TopologyMultiStep("Tide", n, 2, 4, 2, F, N, step)

}

func TestN29(t *testing.T) {
	n := 43
	F := (n - 1) / 3
	N := 10000
	step := 20

	TopologyMultiStep("Tide", n, 2, 3, 1, F, N, step)

}
