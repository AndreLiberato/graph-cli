package graph

import (
	"github.com/google/uuid"
)

type BFSState struct {
	Visited bool
	Parent  uuid.UUID
}

type BFS struct{}

func (b *BFS) FindPath(g *Graph, startID uuid.UUID, targetID uuid.UUID) ([]uuid.UUID, bool) {
	if _, exists := g.Nodes[startID]; !exists {
		return nil, false
	}

	searchState := make(map[uuid.UUID]BFSState)
	queue := make([]uuid.UUID, 0)

	searchState[startID] = BFSState{Visited: true, Parent: uuid.Nil}
	queue = append(queue, startID)

	for len(queue) > 0 {
		currentID := queue[0]
		queue = queue[1:]

		if currentID == targetID {
			return b.reconstructPath(searchState, targetID), true
		}

		for _, neighborID := range g.Edges[currentID] {
			state, alreadyVisited := searchState[neighborID]
			if !alreadyVisited || !state.Visited {
				searchState[neighborID] = BFSState{Visited: true, Parent: currentID}
				queue = append(queue, neighborID)
			}
		}
	}
	return nil, false
}

func (b *BFS) reconstructPath(state map[uuid.UUID]BFSState, targetID uuid.UUID) []uuid.UUID {
	var path []uuid.UUID
	currentID := targetID
	for currentID != uuid.Nil {
		path = append(path, currentID)
		currentID = state[currentID].Parent
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}
