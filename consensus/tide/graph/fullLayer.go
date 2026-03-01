package graph

import (
	"fmt"
	"github.com/glimmerzcy/tide/consensus/tide/utils"
)

type FullLayer struct {
	layers     []*Layer
	n, r, k, d int
}

// NewFullLayer1 return a full layer, connecting layers use connectFunc
func NewFullLayer1(r, k, d int, connectFunc ConnectFunc) *FullLayer {
	fl := &FullLayer{
		layers: make([]*Layer, d),
		r:      r,
		k:      k,
		d:      d,
	}

	a := 1
	fl.n = 0

	fl.layers[0] = NewLayer(a, 0)
	fl.n += a
	a *= r * k

	fl.layers[1] = NewLayer(a, fl.n)
	fl.n += a

	ConnectLayers1(fl.layers[0], fl.layers[1], 1, r*k)

	//fl.layers[0].Print()

	for i := 2; i < d; i++ {
		a *= k
		fl.layers[i] = NewLayer(a, fl.n)
		fl.n += a
	}

	for i := 2; i < d; i++ {
		connectFunc(fl.layers[i-1], fl.layers[i], r, k)
	}

	return fl
}

// NewFullLayer2 return a full layer, connecting layers use connectFunc
// And put all node to last layer, connect to it again
func NewFullLayer2(r, k, d int, connectFunc ConnectFunc) *FullLayer {
	fl := &FullLayer{
		layers: make([]*Layer, d+1),
		r:      r,
		k:      k,
		d:      d + 1,
	}

	a := 1
	fl.n = 0

	fl.layers[0] = NewLayer(a, 0)
	fl.n += a
	a *= r * k

	fl.layers[1] = NewLayer(a, fl.n)
	fl.n += a

	ConnectLayers1(fl.layers[0], fl.layers[1], 1, r*k)

	for i := 2; i < d; i++ {
		a *= k
		fl.layers[i] = NewLayer(a, fl.n)
		fl.n += a
	}
	fl.layers[d] = NewLayer(fl.n, 0)

	for i := 2; i <= d; i++ {
		connectFunc(fl.layers[i-1], fl.layers[i], r, k)
	}

	return fl
}

// NewFullLayer3 return a full layer, connecting layers use connectFunc
// And put all node to last layer, connect to it again
// Then put all node to last rr layer, connect to them again and again
// Experiment prove this is worse then NewFullLayer2
func NewFullLayer3(r, k, d int, connectFunc ConnectFunc, rr int) *FullLayer {
	fl := &FullLayer{
		layers: make([]*Layer, d+2),
		r:      r,
		k:      k,
		d:      d + 2,
	}

	a := 1
	fl.n = 0

	fl.layers[0] = NewLayer(a, 0)
	fl.n += a
	a *= r * k

	fl.layers[1] = NewLayer(a, fl.n)
	fl.n += a

	ConnectLayers1(fl.layers[0], fl.layers[1], 1, r*k)

	//fl.layers[0].Print()

	for i := 2; i < d; i++ {
		a *= k
		fl.layers[i] = NewLayer(a, fl.n)
		fl.n += a
	}
	fl.layers[d] = NewLayer(fl.n, 0)
	fl.layers[d+1] = NewLayer(fl.n, 0)

	for i := 2; i <= d; i++ {
		connectFunc(fl.layers[i-1], fl.layers[i], r, k)
	}

	ConnectLayers6(fl.layers[d], fl.layers[d+1], rr, 1)

	return fl
}

func (fl *FullLayer) Print() {
	fmt.Println("FullLayer:", fl.n, fl.r, fl.k, fl.d)
	for _, l := range fl.layers {
		l.Print()
	}
}

func (fl *FullLayer) SetRandByz(f int) {
	byzConfig := utils.GetByzConfig(fl.n, f)
	for _, l := range fl.layers {
		for _, p := range l.Nodes {
			p.IsByz = byzConfig[p.ID]
		}
	}
	//for i := 0; i < fl.n; i++ {
	//	fl.nodes[i].IsByz = byzConfig[i]
	//}
}

func (fl *FullLayer) initVisit() {
	for i := 0; i < fl.d; i++ {
		fl.layers[i].initVisit()
	}
	fl.layers[0].VisitAll()
}

func (fl *FullLayer) Explore() {
	fl.initVisit()
	for i := 0; i < fl.d; i++ {
		fl.layers[i].VisitNext()
	}
}

func (fl *FullLayer) CountAvailable() int {
	flag := make([]bool, fl.n)
	for _, l := range fl.layers {
		for _, p := range l.Nodes {
			if !p.IsByz && p.Visit {
				flag[p.ID] = true
			}
		}
	}
	cnt := 0
	for i := 0; i < fl.n; i++ {
		if flag[i] {
			cnt++
		}
	}
	return cnt
}

func (fl *FullLayer) TryRandByz(f int) int {
	fl.SetRandByz(f)
	fl.Explore()
	return fl.CountAvailable()
}

func (fl *FullLayer) MultiTryRandByz(f, N int) []int {
	result := make([]int, 0, N)
	for i := 0; i < N; i++ {
		result = append(result, fl.TryRandByz(f))
	}
	return result
}
