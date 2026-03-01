package topology

type Node struct {
	ID                 int
	IsVisited          bool
	IsByzantine        bool
	AssociatedVertices []*Vertex
}

func NewNode(ID, AssociatedCount int) *Node {
	vertices := make([]*Vertex, AssociatedCount)
	for i := range vertices {
		vertices[i] = NewVertex(ID, i)
	}
	return &Node{
		ID:                 ID,
		IsVisited:          false,
		IsByzantine:        false,
		AssociatedVertices: vertices,
	}
}

func (node *Node) SetIsByzantine(isByzantine bool) {
	node.IsByzantine = isByzantine
	for _, v := range node.AssociatedVertices {
		v.IsByzantine = isByzantine
	}
}

func (node *Node) SetIsVisited(isVisited bool) {
	node.IsVisited = isVisited
	for _, v := range node.AssociatedVertices {
		v.IsVisited = isVisited
	}
}

func (node *Node) GetIsVisited() bool {
	for _, v := range node.AssociatedVertices {
		node.IsVisited = node.IsVisited || v.IsVisited
	}
	return node.IsVisited
}

func (node *Node) SetID(ID int) {
	node.ID = ID
	for _, v := range node.AssociatedVertices {
		v.ID = ID
	}
}
