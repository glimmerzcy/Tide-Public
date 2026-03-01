package tide

import (
	"math/rand"

	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/consensus/tide/topology"
	"github.com/glimmerzcy/tide/tools/identity"
)

func (c *Core) getGraphNode(view types.View) *GraphNode {
	treeNode, ok := c.bufferedGraphNode[view]
	if !ok {
		treeNode = c.randGraphNode(view)
		c.bufferedGraphNode[view] = treeNode
	}
	return treeNode
}

func (c *Core) randGraphNode(view types.View) *GraphNode {
	root := c.elec.FindLeaderFor(view).Node()
	ids := make([]int, 0, c.n)
	ids = append(ids, root)
	for i := 1; i <= c.n; i++ {
		if i == root {
			continue
		}
		ids = append(ids, i)
	}
	shuffleIDs := ids[1:]
	rand.Seed(int64(view))
	rand.Shuffle(c.n-1, func(i, j int) {
		shuffleIDs[i], shuffleIDs[j] = shuffleIDs[j], shuffleIDs[i]
	})

	var res *topology.Node
	for i, id := range ids {
		c.graph.Nodes[i].SetID(id)
		if id == c.id {
			res = c.graph.Nodes[i]
		}
	}

	return NewGraphNode(res, c.a)
}

func NewGraphNode(node *topology.Node, a int) *GraphNode {
	gn := &GraphNode{
		id:       node.ID,
		vertices: make([]*GraphVertex, 0, a),
	}

	for i, v := range node.AssociatedVertices {
		gn.vertices = append(gn.vertices, NewGraphVertex(v))
		gn.vertices[i].Predecessors = NewGraphVertices(v.Predecessors)
		gn.vertices[i].Successors = NewGraphVertices(v.Successors)
	}
	return gn
}

func NewGraphVertex(vertex *topology.Vertex) *GraphVertex {
	return &GraphVertex{
		id:           identity.NewNodeID(vertex.ID),
		vertexID:     vertex.VertexID,
		Predecessors: make([]*GraphVertex, 0),
		Successors:   make([]*GraphVertex, 0),
	}
}

func NewGraphVertices(vertices []*topology.Vertex) []*GraphVertex {
	gv := make([]*GraphVertex, 0, len(vertices))
	for _, v := range vertices {
		gv = append(gv, NewGraphVertex(v))
	}
	return gv
}
