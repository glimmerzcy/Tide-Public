package topology

import (
	"fmt"
	"os"
	"testing"
)

// 2024.8.3 为Database 生成格式化的数据

// 实验次数
const N = 10000

func GetSimValue(n, f, q, k, r, a int) {
	file, _ := os.OpenFile("../sim/data2.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	stdout := os.Stdout
	os.Stdout = file

	graph := NewGraph(n, r, k, a, OptimallyConnectLayers)
	data := graph.MultiTryRandByz(f, q, N)
	fmt.Printf("%d,%d,%d,%d,%d,%d,%f\n", n, f, q, k, r, a, data)

	os.Stdout = stdout
}

func TestFunc(t *testing.T) {
	GetSimValue(1000, 333, 667, 2, 2, 1)
	GetSimValue(1000, 333, 667, 2, 2, 1)
	GetSimValue(1000, 333, 667, 2, 2, 1)
	GetSimValue(1000, 333, 667, 2, 2, 1)
	GetSimValue(1000, 333, 667, 2, 2, 1)
}

// 固定其他参数，默认的极限情况。r 从1变化到20
func TestR(t *testing.T) {
	n := 1000
	f := (n - 1) / 3
	q := n - f
	k := 4 // 1 2

	a := 4 // 1 2 3 4

	for r := 1; r <= 20; r++ {
		GetSimValue(n, f, q, k, r, a)
	}
}

func TestK(t *testing.T) {
	n := 1000
	f := (n - 1) / 3
	q := n - f
	//k := 2
	r := 4
	a := 1

	for k := 2; k <= 20; k++ {
		GetSimValue(n, f, q, k, r, a)
	}
}

func TestF(t *testing.T) {
	n := 1000
	fMax := (n - 1) / 3
	q := n - fMax
	k := 2
	r := 3 // r = 4/2已测试
	a := 1

	for i := 0; i <= 20; i++ {
		f := int(float64(i*fMax) / 10.0)
		GetSimValue(n, f, q, k, r, a)
	}
}

func TestQ(t *testing.T) {
	n := 1000
	f := (n - 1) / 3
	qMax := n - f
	k := 2
	r := 3
	a := 1

	for i := 1; i <= 20; i++ {
		q := int(float64(i*qMax) / 20.0)
		GetSimValue(n, f, q, k, r, a)
	}
}

func TestN(t *testing.T) {
	//n := 1000
	nMax := 1000
	//f := (n - 1) / 3
	//qMax := n - f
	k := 2
	r := 4
	a := 1

	for i := 1; i <= 20; i++ {
		n := int(float64(i*nMax) / 20.0)
		f := (n - 1) / 3
		q := n - f
		GetSimValue(n, f, q, k, r, a)
	}
}

func TestA(t *testing.T) {
	n := 1000
	f := (n - 1) / 3
	q := n - f
	k := 8 // 4 8
	r := 2
	//a := 4 // 1 2 3 4

	for a := 1; a <= k; a++ {
		GetSimValue(n, f, q, k, r, a)
	}
}
