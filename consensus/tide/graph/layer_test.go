package graph

import (
	"fmt"
	"github.com/glimmerzcy/tide/consensus/tide/utils"
	"math/rand"
	"testing"
	"time"
)

func Test1(t *testing.T) {
	layer1 := NewLayer(8, 0)
	layer2 := NewLayer(16, 0)
	ConnectLayers1(layer1, layer2, 2, 2)
	layer1.Print()
}

func Test2(t *testing.T) {
	layer1 := NewLayer(8, 0)
	layer2 := NewLayer(16, 0)
	byzConfig := make([]bool, 8)
	byzConfig[0] = true
	byzConfig[1] = true
	byzConfig[2] = true
	fmt.Println(byzConfig)
	layer1.setByz(byzConfig)
	ConnectLayers1(layer1, layer2, 2, 2)
	//layer1.Print()
	layer2.Print()
	fmt.Println(TestAffectedLayer(layer1, layer2))
}

func Test3(t *testing.T) {
	tl := NewTwoLayer(8, 2, 2, ConnectLayers1)
	//tl.layer1.Print()
	//fmt.Println(tl.TryByzNo(0))
	//fmt.Println(tl.TryByzNo(1))
	fmt.Println(tl.TryByzNo(2))
	fmt.Println(tl.TryByzNo(3))

	fmt.Println(tl.TryByzNo(4))
	fmt.Println(tl.TryByzNo(5))
	//fmt.Println(tl.TryByzNo(4))
}

func Test4(t *testing.T) {
	tl := NewTwoLayer(8, 2, 2, ConnectLayers2)
	//tl.layer1.Print()
	//fmt.Println(tl.TryByzNo(0))
	//fmt.Println(tl.TryByzNo(1))
	fmt.Println(tl.TryByzNo(2))
	fmt.Println(tl.TryByzNo(3))
	fmt.Println(tl.TryByzNo(4))
	fmt.Println(tl.TryByzNo(5))
	//fmt.Println(tl.TryByzNo(4))
}

func Test5(t *testing.T) {
	tl := NewTwoLayer(8, 2, 2, ConnectLayers3)
	tl.layer1.Print()
	tl.layer2.Print()
	//fmt.Println(tl.TryByzNo(0))
	//fmt.Println(tl.TryByzNo(1))
	fmt.Println(tl.TryByzNo(2))
	fmt.Println(tl.TryByzNo(3))
	fmt.Println(tl.TryByzNo(4))
	fmt.Println(tl.TryByzNo(5))
	//fmt.Println(tl.TryByzNo(4))
}

func Test6(t *testing.T) {
	rand.Seed(time.Now().UnixMilli())
	tl := NewTwoLayer(32, 3, 2, ConnectLayers4)
	//tl.layer1.Print()
	//tl.layer2.Print()
	//fmt.Println(tl.TryByzNo(0))
	//fmt.Println(tl.TryByzNo(1))
	fmt.Println(tl.TryByzNo(2))
	fmt.Println(tl.TryByzNo(3))
	fmt.Println(tl.TryByzNo(4))
	fmt.Println(tl.TryByzNo(5))
	fmt.Println(tl.TryByzNo(10))
	fmt.Println(tl.TryByzNo(20))
	//fmt.Println(tl.TryByzNo(4))
}

func getX(tl *TwoLayer, byzNo int) float64 {
	return (float64(tl.a*tl.k) - tl.TryByzNo(byzNo)) * float64(tl.a-1) / utils.Combination(byzNo, tl.r)
}

func theoretical(a, r, k, n int) float64 {
	//return utils.Factorial(r) * float64(k) * utils.Factorial(n) / utils.Factorial(a-1) / utils.Factorial(n-r)
	return utils.Factorial(a-r) * float64(k) * utils.Factorial(n) / utils.Factorial(a-1) / utils.Factorial(n-r)
}

func Test7(t *testing.T) {
	rand.Seed(time.Now().UnixMilli())
	a := 25
	r := 4
	k := 5
	tl := NewTwoLayer(a, r, k, ConnectLayers4)
	for i := r; i < 8 && i < a; i++ {
		//fmt.Println(i, getX(tl, i))
		fmt.Println(i, float64(tl.a*tl.k)-tl.TryByzNo(i), theoretical(a, r, k, i))
		//fmt.Println(theoretical(a, r, k, i))
	}
	//fmt.Println(tl.TryByzNo(4))
}

func Test8(t *testing.T) {
	a := 25
	r := 4
	k := 5
	d := 2
	ml := NewMultiLayer(a, r, k, d, ConnectLayers4)
	for i := r; i < 8 && i < a; i++ {
		//fmt.Println(i, getX(tl, i))
		fmt.Println(i, float64(ml.a*ml.k)-ml.TryByzNo(i), theoretical(a, r, k, i), float64(ml.a*ml.k)-ml.RandTryByzNo(i))
		//fmt.Println(theoretical(a, r, k, i))
	}
	//fmt.Println(tl.TryByzNo(4))
}

func Test9(t *testing.T) {
	a := 8
	r := 2
	k := 2
	d := 3
	ml := NewMultiLayer(a, r, k, d, ConnectLayers5)
	for i := r; i < 8 && i < a; i++ {
		//fmt.Println(i, getX(tl, i))
		fmt.Println(i, ml.TryByzNo(i), ml.RandTryByzNo(i))
		//fmt.Println(theoretical(a, r, k, i))
	}
	//fmt.Println(tl.TryByzNo(4))
}

func tt(r, k, d, f, N int) {
	fmt.Println(f, N)
	fls := []*FullLayer{
		NewFullLayer1(r, k, d, ConnectLayers5),
		NewFullLayer2(r, k, d, ConnectLayers5),
		NewFullLayer3(r, k, d, ConnectLayers5, 1),
	}

	for _, fl := range fls {
		cnt := 0
		th := fl.n - fl.n/3
		for i := 0; i < N; i++ {
			fmt.Print(fl.TryRandByz(f), " ")
			if fl.TryRandByz(f) >= th {
				cnt++
			}
		}
		fmt.Println()
		fmt.Println(float64(cnt) / float64(N))
	}
}

func Test10(t *testing.T) {
	r := 3
	k := 2
	d := 9
	fl := NewFullLayer2(r, k, d, ConnectLayers5)
	//fl.Print()
	f := fl.n / 3
	th := fl.n - f
	fmt.Println(fl.n, f, th)

	//f = f / 10 * 9

	//tt(f/100*99, 1000)
	//tt(f-6, 1000)
	tt(r, k, d, int(float64(f)*0.99), 1000)
	tt(r, k, d, int(float64(f)*1), 1000)

	//cnt := 0
	//N := 1000
	//for i := 0; i < N; i++ {
	//	//fmt.Print(fl.TryRandByz(20), " ")
	//	fmt.Print(fl.TryRandByz(f), " ")
	//	if fl.TryRandByz(f) >= th {
	//		cnt++
	//	}
	//
	//}
	//fmt.Println()
	//fmt.Println(float64(cnt) / float64(N))
	//fmt.Println(fl.TryRandByz(20))
	//fl.Print()

}

func Test11(t *testing.T) {
	r := 2
	k := 2
	d := 5
	fl := NewFullLayer2(r, k, d, ConnectLayers5)
	fl.Print()
	for i := 0; i < 100; i++ {
		fmt.Print(fl.TryRandByz(20), " ")

	}

	fmt.Println(fl.TryRandByz(20))
	//fl.Print()

}

func Test12(t *testing.T) {
	r := 2
	k := 2
	d := 4
	fl := NewFullLayer3(r, k, d, ConnectLayers5, 1)
	fl.Print()

}

func test10f(fl *FullLayer) {
	f := fl.n / 3
	th := fl.n - f
	N := 1000
	for i := 1; i <= 10; i++ {
		ff := int(float64(f) * 0.1 * float64(i))
		fmt.Print(utils.CountThresholdRadio(fl.MultiTryRandByz(ff, N), th), " ")
	}
	fmt.Println()
}

func Test13(t *testing.T) {
	//fl1 := NewFullLayer1(2, 2, 10, ConnectLayers5)
	//fmt.Println(fl1.n)
	//test10f(fl1)

	for d := 2; d <= 10; d++ {
		fl := NewFullLayer1(2, 2, d, ConnectLayers5)
		fmt.Println(d, fl.n)
		test10f(fl)
	}

}

func Test14(t *testing.T) {
	//fl1 := NewFullLayer1(2, 2, 10, ConnectLayers5)
	//fmt.Println(fl1.n)
	//test10f(fl1)
	r := 2
	k := 2
	d := 13

	fls := []*FullLayer{
		NewFullLayer1(r, k, d, ConnectLayers5),
		NewFullLayer2(r, k, d, ConnectLayers5),
		NewFullLayer2(r+1, k, d, ConnectLayers5),
		NewFullLayer2(r+2, k, d, ConnectLayers5),
		NewFullLayer3(r, k, d, ConnectLayers5, 1),
		NewFullLayer3(r, k, d, ConnectLayers5, 2),
		NewFullLayer3(r, k, d, ConnectLayers5, 3),
		NewFullLayer3(r, k, d, ConnectLayers5, 4),
	}
	fmt.Println(r, k, d, fls[0].n)

	for _, fl := range fls {
		test10f(fl)
	}
}

func Test15(t *testing.T) {
	r := 3
	k := 2
	for d := 2; d <= 15; d++ {
		fl := NewFullLayer1(r, k, d, ConnectLayers5)
		fmt.Println(r, k, d, fl.n)
		test10f(fl)
	}
}
