package graph

import (
	"fmt"
)

type Layer struct {
	Nodes []*Node
}

// NewLayer 'a' is num of layer
func NewLayer(a int, first int) *Layer {
	layer := &Layer{Nodes: make([]*Node, 0, a)}
	for i := first; i < first+a; i++ {
		layer.Nodes = append(layer.Nodes, &Node{ID: i})
	}
	return layer
}

func (layer *Layer) len() int {
	return len(layer.Nodes)
}

func (layer *Layer) Print() {
	fmt.Println("Layer:")
	for _, n := range layer.Nodes {
		n.Print()
	}
}

func (layer *Layer) initVisit() {
	for _, n := range layer.Nodes {
		n.Visit = false
	}
}

func (layer *Layer) setByz(byzConfig []bool) {
	for i, n := range layer.Nodes {
		n.IsByz = byzConfig[i]
	}
}

func (layer *Layer) countVisit() int {
	cnt := 0
	for _, n := range layer.Nodes {
		if n.Visit {
			cnt++
		}
		//fmt.Print(n.Visit, " ")
	}
	return cnt
}

func (layer *Layer) countAvailable() int {
	cnt := 0
	for _, n := range layer.Nodes {
		if n.Visit && !n.IsByz {
			cnt++
		}
		//fmt.Print(n.Visit, " ")
	}
	return cnt
}

func (layer *Layer) VisitNext() {
	for _, fa := range layer.Nodes {
		if fa.IsByz || !fa.Visit {
			continue
		}
		fa.VisitNext()
	}
}

func (layer *Layer) VisitAll() {
	for _, n := range layer.Nodes {
		n.Visit = true
	}
}
