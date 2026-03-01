package topology

import "fmt"

type Vertex struct {
	ID           int
	VertexID     int
	IsVisited    bool
	IsByzantine  bool
	Predecessors []*Vertex
	Successors   []*Vertex
}

func NewVertex(ID, VertexID int) *Vertex {
	return &Vertex{
		ID:           ID,
		VertexID:     VertexID,
		IsVisited:    false,
		IsByzantine:  false,
		Predecessors: make([]*Vertex, 0),
		Successors:   make([]*Vertex, 0),
	}
}

func ConnectVertices(vertex1, vertex2 *Vertex) {
	vertex1.Successors = append(vertex1.Successors, vertex2)
	vertex2.Predecessors = append(vertex2.Predecessors, vertex1)
}

func (vertex *Vertex) Visit() {
	if vertex.IsByzantine || vertex.IsVisited {
		return
	}
	vertex.IsVisited = true
	for _, successor := range vertex.Successors {
		successor.Visit()
	}
}

func (vertex *Vertex) Print() {
	fmt.Println(vertex.ID, vertex.Predecessors, vertex.Successors)
}

func (vertex *Vertex) String() string {
	return fmt.Sprint(vertex.ID)
}
