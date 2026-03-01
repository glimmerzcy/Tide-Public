package graph

import "fmt"

type Node struct {
	ID    int
	IsByz bool
	Visit bool
	Prev  []*Node
	Next  []*Node
}

func ConnectNodes(node1, node2 *Node) {
	node1.Next = append(node1.Next, node2)
	node2.Prev = append(node2.Prev, node1)
}

func (node *Node) Print() {
	fmt.Println("node:", node, node.IsByz, node.Visit, node.Prev, node.Next)
}

func (node *Node) String() string {
	return fmt.Sprint(node.ID)
}

func (node *Node) VisitNext() {
	for _, n := range node.Next {
		n.Visit = true
	}
}

func (node *Node) GetOutDegree() int {
	return len(node.Next)
}

func (node *Node) GetInDegree() int {
	return len(node.Prev)
}
