package graph

import "github.com/google/uuid"

// PathFinder é a interface que todos os algoritmos de busca (BFS, DFS, etc)
// devem implementar para serem utilizados de forma intercambiável.
type PathFinder interface {
	FindPath(g *Graph, startID uuid.UUID, targetID uuid.UUID) ([]uuid.UUID, bool)
}
