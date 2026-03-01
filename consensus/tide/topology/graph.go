package topology

import (
	"fmt"
	"github.com/glimmerzcy/tide/consensus/tide/utils"
)

// Graph 表示图
type Graph struct {
	n, r, k, d int
	Layers     []*Layer
	Nodes      []*Node
}

// NewGraph 创建一个新的图
// n must be larger than r * k + 1
func NewGraph(n, r, k int, associatedCount int, connectLayersFunc ConnectFunc) *Graph {
	graph := &Graph{
		n:      n,
		r:      r,
		k:      k,
		d:      0,
		Layers: make([]*Layer, 0),
		Nodes:  make([]*Node, n),
	}
	vertices := make([]*Vertex, associatedCount*(n-1)+1)
	for i := range graph.Nodes {
		graph.Nodes[i] = NewNode(i, associatedCount)
		for j := 0; j < associatedCount; j++ {
			id := j*(n-1) + i
			if j > 0 {
				//id++
			}
			//fmt.Printf("%d ", id)
			vertices[id] = graph.Nodes[i].AssociatedVertices[j]
			if i == 0 {
				// 根节点只出现一次
				break
			}
		}
	}
	//fmt.Println()

	// first layer, only root
	graph.Layers = append(graph.Layers, NewLayer(vertices[0:1]))

	// second layer, root to r * k vertices
	graph.Layers = append(graph.Layers, NewLayer(vertices[1:1+r*k]))
	FullyConnectLayers(graph.Layers[0], graph.Layers[1], 1, r*k)

	total := associatedCount*(n-1) + 1
	a := r * k * k
	st := 1 + r*k
	graph.d = 2
	for st < total {
		en := st + a
		if en > total {
			en = total
		}

		graph.Layers = append(graph.Layers, NewLayer(vertices[st:en]))
		connectLayersFunc(graph.Layers[graph.d-1], graph.Layers[graph.d], r, k)

		graph.d++
		a = a * k
		st = en
	}

	return graph
}

func (graph *Graph) Print() {
	fmt.Println("graph:", graph.n, graph.r, graph.k, graph.d)
	for i, l := range graph.Layers {
		fmt.Println("layer", i, l.Len())
		l.Print()
		fmt.Println()
	}
}

func (graph *Graph) SetRandByz(f int) {
	byzConfig := utils.GetByzConfig(graph.n, f)
	for i, n := range graph.Nodes {
		n.SetIsByzantine(byzConfig[i])
	}
}

func (graph *Graph) InitIsVisited() {
	for _, n := range graph.Nodes {
		n.SetIsVisited(false)
	}
}

func (graph *Graph) Visit() {
	for _, n := range graph.Layers[0].Vertices {
		n.Visit()
	}
}

func (graph *Graph) CountAvailable() int {
	cnt := 0
	for _, n := range graph.Nodes {
		if n.GetIsVisited() && !n.IsByzantine {
			cnt++
		}
	}
	return cnt
}

func (graph *Graph) TryRandByz(f int) int {
	graph.SetRandByz(f)
	graph.InitIsVisited()
	graph.Visit()
	return graph.CountAvailable()
}

func (graph *Graph) MultiTryRandByz(f, th, N int) float64 {
	result := make([]int, 0, N)
	for i := 0; i < N; i++ {
		result = append(result, graph.TryRandByz(f))
	}
	return utils.CountThresholdRadio(result, th)
}

func (graph *Graph) MultiTryRandByzDistribution(f, N int) []float64 {
	cnt := make([]int, graph.n+1)
	for i := 0; i < N; i++ {
		num := graph.TryRandByz(f)
		cnt[num]++
	}
	distribution := make([]float64, graph.n+1)
	for i := 0; i <= graph.n; i++ {
		distribution[i] = float64(cnt[i]) / float64(N)
	}
	return distribution
}

func (graph *Graph) TestMultiStep(F, N, step int) []float64 {
	result := make([]float64, 0, step)
	th := graph.n - F
	for i := 0; i <= step; i++ {
		f := int(float64(F) / float64(step) * float64(i))
		result = append(result, graph.MultiTryRandByz(f, th, N))
	}
	return result
}
