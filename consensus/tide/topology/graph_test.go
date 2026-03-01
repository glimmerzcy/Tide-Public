package topology

import (
	"fmt"
	"testing"
)

func TestNewGraph(t *testing.T) {
	g1 := NewGraph(10, 2, 2, 2, RandomlyConnectLayers)
	g1.Print()
	g2 := NewGraph(20, 2, 2, 2, RandomlyConnectLayers)
	g2.Print()
	g3 := NewGraph(20, 2, 2, 1, RandomlyConnectLayers)
	g3.Print()

	g4 := NewGraph(20, 2, 2, 1, OptimallyConnectLayers)
	g4.Print()
	g5 := NewGraph(20, 2, 2, 2, OptimallyConnectLayers)
	g5.Print()
}

func TestGraph_TryRandByz(t *testing.T) {
	g1 := NewGraph(20, 2, 2, 2, RandomlyConnectLayers)
	//g1.Print()
	fmt.Println(g1.TryRandByz(15))

}

func TestMultiTryRandByz(t *testing.T) {
	n := 1000
	r := 2
	k := 2

	f := 320
	th := 667
	N := 10000

	g1 := NewGraph(n, r, k, 2, RandomlyConnectLayers)
	//g1.Print()
	//fmt.Println(g1.TryRandByz(15))
	fmt.Println(g1.MultiTryRandByz(f, th, N))

	g2 := NewGraph(n, r, k, 2, OptimallyConnectLayers)
	//g1.Print()
	//fmt.Println(g1.TryRandByz(15))
	fmt.Println(g2.MultiTryRandByz(f, th, N))
}

func TestTestMultiStep(t *testing.T) {
	n := 1000
	r := 2
	k := 2

	F := 333
	N := 10000
	step := 100

	g1 := NewGraph(n, r, k, 2, RandomlyConnectLayers)
	fmt.Println(g1.TestMultiStep(F, N, step))

	g2 := NewGraph(n, r, k, 2, OptimallyConnectLayers)
	fmt.Println(g2.TestMultiStep(F, N, step))
}

func Test1(t *testing.T) {
	n := 1000
	r := 2
	k := 2

	F := 333
	N := 10000
	step := 20

	fmt.Println(NewGraph(n, r, k, 1, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 1, OptimallyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, OptimallyConnectLayers).TestMultiStep(F, N, step))

	r = 4
	k = 2
	fmt.Println(NewGraph(n, r, k, 1, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 1, OptimallyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, OptimallyConnectLayers).TestMultiStep(F, N, step))

	/*

		[1 0.9811 0.9696 0.9517 0.9356 0.9142 0.895 0.8807 0.8639 0.8469 0.8317 0.8115 0.7971 0.7681 0.7049 0.4545 0.0825 0.0018 0 0 0]
		[1 0.9824 0.9681 0.9516 0.9337 0.9185 0.9032 0.8859 0.8627 0.8482 0.8332 0.8199 0.8018 0.7838 0.7658 0.745 0.7311 0.7012 0.5903 0.0682 0]
		[1 0.9863 0.9699 0.9518 0.9339 0.9137 0.8939 0.8863 0.8672 0.857 0.8372 0.8159 0.7968 0.7767 0.681 0.4702 0.1616 0.0159 0.0001 0 0]
		[1 0.984 0.9672 0.9502 0.9371 0.9172 0.9019 0.8837 0.8594 0.8499 0.8276 0.8077 0.7994 0.7788 0.7569 0.7428 0.7321 0.6981 0.5783 0.1654 0.0001]
		[1 0.9808 0.9678 0.9489 0.9367 0.92 0.9046 0.8794 0.8617 0.8545 0.8354 0.8189 0.8081 0.7825 0.77 0.7502 0.7442 0.7218 0.6991 0.6714 0.0001]
		[1 0.9857 0.9659 0.9543 0.93 0.918 0.9051 0.8831 0.8664 0.8475 0.8408 0.8151 0.799 0.7852 0.7676 0.7553 0.7285 0.7179 0.6957 0.686 0.5842]
		[1 0.9853 0.9654 0.9532 0.9332 0.919 0.9033 0.8838 0.862 0.8497 0.8374 0.8122 0.7975 0.7803 0.7643 0.7535 0.7414 0.7095 0.7017 0.6159 0.1332]
		[1 0.9838 0.9671 0.9477 0.9325 0.9156 0.9032 0.8861 0.8685 0.8485 0.8306 0.8094 0.7936 0.7843 0.7692 0.7535 0.7333 0.7169 0.6997 0.6956 0.6521]

	*/
}

func Test2(t *testing.T) {
	n := 400
	r := 2
	k := 2

	F := 133
	N := 10000
	step := 20

	fmt.Println(NewGraph(n, r, k, 1, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 1, OptimallyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, OptimallyConnectLayers).TestMultiStep(F, N, step))

	r = 4
	k = 2
	fmt.Println(NewGraph(n, r, k, 1, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, RandomlyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 1, OptimallyConnectLayers).TestMultiStep(F, N, step))
	fmt.Println(NewGraph(n, r, k, 2, OptimallyConnectLayers).TestMultiStep(F, N, step))

	/*
		[1 0.9847 0.9652 0.954 0.9387 0.9154 0.9013 0.8856 0.8665 0.8548 0.8332 0.8165 0.7876 0.7545 0.6636 0.482 0.2068 0.0298 0.0008 0 0]
		[1 0.9839 0.9667 0.9516 0.9414 0.9173 0.9021 0.8835 0.8624 0.8544 0.8372 0.8117 0.808 0.7824 0.7575 0.7489 0.7259 0.6889 0.5906 0.1988 0.0002]
		[1 0.9853 0.9649 0.9525 0.938 0.917 0.9001 0.8828 0.8715 0.8587 0.8334 0.811 0.7873 0.7443 0.6495 0.5147 0.2773 0.0907 0.0191 0.0002 0]
		[1 0.9833 0.9671 0.9516 0.9353 0.9167 0.9036 0.8862 0.8622 0.8588 0.8338 0.8148 0.8031 0.7885 0.7645 0.7525 0.7254 0.6741 0.5715 0.289 0.0229]
		[1 0.9869 0.9665 0.9525 0.9387 0.9188 0.9043 0.8884 0.8674 0.8592 0.8372 0.8147 0.8022 0.7828 0.7733 0.7487 0.7309 0.7122 0.7038 0.6739 0.0369]
		[1 0.9871 0.9654 0.9547 0.9346 0.9134 0.9051 0.8844 0.8711 0.85 0.8309 0.8143 0.8029 0.7939 0.7666 0.753 0.7332 0.7256 0.7066 0.69 0.6402]
		[1 0.9849 0.9672 0.9513 0.9326 0.9193 0.9059 0.8844 0.8713 0.8491 0.8411 0.822 0.7951 0.7822 0.764 0.7383 0.7401 0.707 0.693 0.6079 0.364]
		[1 0.9827 0.9677 0.9542 0.9324 0.9152 0.8997 0.8851 0.871 0.8482 0.8347 0.8205 0.8071 0.7847 0.7647 0.7558 0.7365 0.7159 0.7101 0.6859 0.6618]

	*/

}

func GraphMultiStep(series string, n, r, k int, associatedCount int, connectLayersFunc ConnectFunc, F, N, step int) {
	graph := NewGraph(n, r, k, associatedCount, connectLayersFunc)
	data := graph.TestMultiStep(F, N, step)

	for i, d := range data {
		f := int(float64(F) / float64(step) * float64(i))
		fmt.Printf("%d,,%s%d-%d-%d,,%.2f\n",
			f,
			series, associatedCount, r, k,
			d)
	}

}

func Test3(t *testing.T) {
	n := 400
	r := 2
	k := 2

	F := (n - 1) / 3
	N := 10000
	step := 20

	GraphMultiStep("R", n, r, k, 1, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("R", n, r, k, 2, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 1, OptimallyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 2, OptimallyConnectLayers, F, N, step)

	r = 4
	k = 2
	GraphMultiStep("R", n, r, k, 1, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("R", n, r, k, 2, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 1, OptimallyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 2, OptimallyConnectLayers, F, N, step)
}

func Test4(t *testing.T) {
	n := 121
	r := 2
	k := 2

	F := (n - 1) / 3
	N := 10000
	step := 20

	GraphMultiStep("R", n, r, k, 1, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("R", n, r, k, 2, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 1, OptimallyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 2, OptimallyConnectLayers, F, N, step)

	r = 4
	k = 2
	GraphMultiStep("R", n, r, k, 1, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("R", n, r, k, 2, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 1, OptimallyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 2, OptimallyConnectLayers, F, N, step)
}

func TestDistribution(t *testing.T) {
	n := 121
	r := 2
	k := 2

	//F := (n - 1) / 3
	N := 1000000
	//step := 20

	associatedCount := 1

	f := 20

	graph := NewGraph(n, r, k, associatedCount, OptimallyConnectLayers)
	graph2 := NewGraph(n, r, k, associatedCount, RandomlyConnectLayers)
	dist := graph.MultiTryRandByzDistribution(f, N)
	dist2 := graph2.MultiTryRandByzDistribution(f, N)

	for i := n - 1; i >= 0; i-- {
		dist[i] += dist[i+1]
		dist2[i] += dist2[i+1]
	}

	for i := 0; i <= n; i++ {
		fmt.Println(i, dist[i], dist2[i])
	}
	//fmt.Println(dist)
}

func TestRandomGraph(t *testing.T) {
	n := 121
	r := 2
	k := 2

	F := (n - 1) / 3
	N := 10000
	step := 10

	GraphMultiStep("R", n, r, k, 1, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("R", n, r, k, 2, RandomlyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 1, OptimallyConnectLayers, F, N, step)
	GraphMultiStep("O", n, r, k, 2, OptimallyConnectLayers, F, N, step)
}
