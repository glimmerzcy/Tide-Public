package graph

import (
	"fmt"
	"github.com/glimmerzcy/tide/consensus/tide/utils"
	"math/rand"
	"os"
)

type MultiLayer struct {
	layers     []*Layer
	a, r, k, d int

	byzConfig []bool
	total     int
}

func NewMultiLayer(a, r, k, d int, connectFunc ConnectFunc) *MultiLayer {
	ml := &MultiLayer{
		layers: make([]*Layer, d),
		a:      a,
		r:      r,
		k:      k,
		d:      d,
	}
	ml.layers[0] = NewLayer(a, 0)
	for i := 0; i < d; i++ {
		ml.layers[i] = NewLayer(a, 0)
		a = a * k
		if i > 0 {
			connectFunc(ml.layers[i-1], ml.layers[i], r, k)
		}
	}
	return ml
}

func (ml *MultiLayer) TryByzNo(byzNo int) float64 {
	ml.byzConfig = make([]bool, ml.a)
	ml.total = 0
	ml.dfsByz(0, byzNo)
	return float64(ml.layers[ml.d-1].len()) - float64(ml.total)/utils.Combination(ml.a, byzNo)
}

func (ml *MultiLayer) RandTryByzNo(byzNo int) float64 {
	N := 1000000
	ml.total = 0
	for i := 0; i < N; i++ {
		ml.byzConfig = make([]bool, ml.a)
		for j := 0; j < byzNo; j++ {
			ml.byzConfig[j] = true
		}
		rand.Shuffle(ml.a, func(i, j int) {
			tmp := ml.byzConfig[i]
			ml.byzConfig[i] = ml.byzConfig[j]
			ml.byzConfig[j] = tmp
		})

		ml.layers[0].setByz(ml.byzConfig)
		ml.Explore()
		ml.total += ml.layers[ml.d-1].countAvailable()
	}
	return float64(ml.layers[ml.d-1].len()) - float64(ml.total)/float64(N)
}

func (ml *MultiLayer) dfsByz(deep, byz int) {
	if deep == ml.a {
		// assert for debug
		if byz != 0 {
			fmt.Println("byz != 0 !!!")
			os.Exit(-1)
		}

		ml.layers[0].setByz(ml.byzConfig)
		ml.Explore()
		ml.total += ml.layers[ml.d-1].countAvailable()
		//fmt.Println(ml.total, " ")
		//fmt.Println(ml.byzConfig, " ")
		//os.Exit(0)
	}
	if byz > 0 {
		ml.byzConfig[deep] = true
		ml.dfsByz(deep+1, byz-1)
		ml.byzConfig[deep] = false
	}
	if byz <= ml.a-(deep+1) {
		ml.dfsByz(deep+1, byz)
	}
}

func (ml *MultiLayer) initVisit() {
	for i := 0; i < ml.d; i++ {
		ml.layers[i].initVisit()
	}
	ml.layers[0].VisitAll()
}

func (ml *MultiLayer) Explore() {
	ml.initVisit()
	for i := 0; i < ml.d; i++ {
		ml.layers[i].VisitNext()
	}
}
