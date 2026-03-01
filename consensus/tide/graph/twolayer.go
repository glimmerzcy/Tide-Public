package graph

import (
	"fmt"
	"github.com/glimmerzcy/tide/consensus/tide/utils"
	"os"
)

type ConnectFunc = func(layer1, layer2 *Layer, r, k int)

type TwoLayer struct {
	layer1, layer2 *Layer
	a, r, k        int
	byzConfig      []bool
	total          int
}

func NewTwoLayer(a, r, k int, connectFunc ConnectFunc) *TwoLayer {
	tl := &TwoLayer{
		layer1: NewLayer(a, 0),
		layer2: NewLayer(a*k, 0),
		a:      a,
		r:      r,
		k:      k,
	}
	connectFunc(tl.layer1, tl.layer2, r, k)
	return tl
}

func TestAffectedLayer(layer1, layer2 *Layer) int {
	layer2.initVisit()
	for _, fa := range layer1.Nodes {
		if fa.IsByz {
			continue
		}
		fa.VisitNext()
	}
	return layer2.countVisit()
}

func (tl *TwoLayer) TryByzNo(byzNo int) float64 {
	tl.byzConfig = make([]bool, tl.a)
	tl.total = 0
	tl.dfsByz(0, byzNo)
	return float64(tl.total) / utils.Combination(tl.a, byzNo)
}

func (tl *TwoLayer) dfsByz(deep, byz int) {
	if deep == tl.a {
		// assert for debug
		if byz != 0 {
			fmt.Println("byz != 0 !!!")
			os.Exit(-1)
		}

		tl.layer1.setByz(tl.byzConfig)
		tl.total += TestAffectedLayer(tl.layer1, tl.layer2)
		//fmt.Println(tl.total, " ")
		//fmt.Println(tl.byzConfig, " ")
		//os.Exit(0)
	}
	if byz > 0 {
		tl.byzConfig[deep] = true
		tl.dfsByz(deep+1, byz-1)
		tl.byzConfig[deep] = false
	}
	if byz <= tl.a-(deep+1) {
		tl.dfsByz(deep+1, byz)
	}
}

func ConnectLayers1(layer1, layer2 *Layer, r, k int) {
	a := layer1.len()
	ak := layer2.len()
	// layer1 r nodes
	// layer2 rk nodes
	// full connection
	for i := 0; i < a; i += 1 {
		group := i / r
		for j := group * r * k; j < (group+1)*r*k && j < ak; j++ {
			ConnectNodes(layer1.Nodes[i], layer2.Nodes[j])
		}
	}
}

func ConnectLayers2(layer1, layer2 *Layer, r, k int) {
	a := layer1.len()
	ak := layer2.len()

	for j := 0; j < ak; j++ {
		ConnectNodes(layer1.Nodes[j%a], layer2.Nodes[j])
		ConnectNodes(layer1.Nodes[(j+4)%a], layer2.Nodes[j])
	}
}

func ConnectLayers3(layer1, layer2 *Layer, r, k int) {
	a := layer1.len()
	ak := layer2.len()

	for j := 0; j < ak; j++ {
		ConnectNodes(layer1.Nodes[j%a], layer2.Nodes[j])
		ConnectNodes(layer1.Nodes[(j+1+2*(j/a))%a], layer2.Nodes[j])
	}
}

func checkCoincideArray(array1, array2 []int) bool {
	l := len(array2)
	for i := 0; i < l; i++ {
		if array1[i] == array2[i] {
			return true
		}
	}
	return false
}

func checkCoincideArrays(arrays [][]int, index int) bool {
	for i := 0; i < index; i++ {
		if checkCoincideArray(arrays[i], arrays[index]) {
			return true
		}
	}
	return false
}

// rand connect
func ConnectLayers4(layer1, layer2 *Layer, r, k int) {
	a := layer1.len()
	ak := layer2.len()

	predecessor := make([][]int, r)
	for l := 0; l < r; l++ {
		predecessor[l] = make([]int, 0, ak)
		for i := 0; i < a; i++ {
			for j := 0; j < k; j++ {
				predecessor[l] = append(predecessor[l], i)
			}
		}
		for checkCoincideArrays(predecessor, l) {
			utils.Shuffle(predecessor[l])
		}
		//fmt.Println(predecessor[l])
	}

	for l := 0; l < r; l++ {
		for j := 0; j < ak; j++ {
			ConnectNodes(layer1.Nodes[predecessor[l][j]], layer2.Nodes[j])
		}
	}
}

// best connect
func ConnectLayers5(layer1, layer2 *Layer, r, k int) {
	a := layer1.len()
	ak := layer2.len()

	groupSize := a / r

	for i := 0; i < r; i++ {
		for j := 0; j < ak; j++ {
			fa := j/(r*k) + i*groupSize
			if layer1.Nodes[fa].ID == layer2.Nodes[j].ID {
				fa = i*groupSize + groupSize - 1
			}
			ConnectNodes(layer1.Nodes[fa], layer2.Nodes[j])
		}
	}
}

// append connect, not better than connect5
func ConnectLayers6(layer1, layer2 *Layer, r, k int) {
	// k == 1

	a := layer1.len()
	son := make([]int, 0, a*r)
	used := make([]bool, a*r)
	first := 0
	for i := 0; i < r; i++ {
		for j := a - 1; j >= 0; j-- {
			son = append(son, j)
		}
	}
	//fmt.Println(son)
	//fmt.Println(used)
	//fmt.Println(a, r)
	for i := 0; i < a; i++ {
		for j := 0; j < r; j++ {
			for used[first] {
				first++
			}
			dest := first
			//fmt.Println(i, j, first, son[dest])
			for son[dest] == i || used[dest] {
				dest++
			}
			ConnectNodes(layer1.Nodes[i], layer2.Nodes[son[dest]])
			used[dest] = true

		}
	}
}
