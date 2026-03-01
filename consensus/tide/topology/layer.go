package topology

import (
	"github.com/glimmerzcy/tide/consensus/tide/utils"
)

// Layer 表示图中的一层
type Layer struct {
	Vertices []*Vertex
}

type ConnectFunc = func(layer1, layer2 *Layer, r, k int)

// NewLayer 创建一个新的图层
func NewLayer(vertices []*Vertex) *Layer {
	return &Layer{
		Vertices: vertices,
	}
}

func (layer *Layer) Len() int {
	return len(layer.Vertices)
}

func (layer *Layer) Print() {
	for _, v := range layer.Vertices {
		v.Print()
	}
}

func FullyConnectLayers(layer1, layer2 *Layer, r, k int) {
	a := layer1.Len()
	ak := layer2.Len()
	// layer1 r nodes
	// layer2 rk nodes
	// full connection
	for i := 0; i < a; i += 1 {
		group := i / r
		for j := group * r * k; j < (group+1)*r*k && j < ak; j++ {
			ConnectVertices(layer1.Vertices[i], layer2.Vertices[j])
		}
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

func RandomlyConnectLayers(layer1, layer2 *Layer, r, k int) {
	a := layer1.Len()
	ak := layer2.Len()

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
			ConnectVertices(layer1.Vertices[predecessor[l][j]], layer2.Vertices[j])
		}
	}
}

func OptimallyConnectLayers(layer1, layer2 *Layer, r, k int) {
	a := layer1.Len()
	ak := layer2.Len()

	groupSize := a / r

	for i := 0; i < r; i++ {
		for j := 0; j < ak; j++ {
			fa := j/(r*k) + i*groupSize
			if layer1.Vertices[fa].ID == layer2.Vertices[j].ID {
				// set fa as last node in this group
				// it's impossible that one group has two equal nodeID
				fa = i*groupSize + groupSize - 1
			}
			ConnectVertices(layer1.Vertices[fa], layer2.Vertices[j])
		}
	}
}
