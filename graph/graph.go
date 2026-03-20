package graph

import (
	"github.com/google/uuid"
)

type UUID = uuid.UUID

type Node struct {
	ID   UUID
	Data string
}

type Graph struct {
	Edges     map[UUID][]UUID
	Nodes     map[UUID]*Node
	NodeIndex map[string]UUID
}

func NewNode(data string) *Node {
	return &Node{
		ID:   uuid.New(),
		Data: data,
	}
}

func NewGraph() *Graph {
	return &Graph{
		Edges:     make(map[UUID][]UUID),
		Nodes:     make(map[UUID]*Node),
		NodeIndex: make(map[string]UUID),
	}
}

func (g *Graph) AddNode(n *Node) {
	g.Nodes[n.ID] = n
	g.NodeIndex[n.Data] = n.ID
}

func (g *Graph) AddUndirectedEdge(idA, idB UUID) {
	g.Edges[idA] = append(g.Edges[idA], idB)
	g.Edges[idB] = append(g.Edges[idB], idA)
}
