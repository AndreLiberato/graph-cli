package fileio

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"graph-cli/graph"
)

func LoadGraphFromEdgeList(filePath string) (*graph.Graph, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo: %w", err)
	}

	text := string(content)

	firstNewline := strings.IndexByte(text, '\n')
	if firstNewline == -1 {
		return nil, fmt.Errorf("arquivo em formato inválido")
	}

	totalNodesStr := text[:firstNewline]
	totalNodes, err := strconv.Atoi(strings.TrimSpace(totalNodesStr))
	if err != nil {
		return nil, fmt.Errorf("a primeira linha não contém um número válido de nós: %w", err)
	}

	g := &graph.Graph{
		Edges:     make(map[graph.UUID][]graph.UUID, totalNodes),
		Nodes:     make(map[graph.UUID]*graph.Node, totalNodes),
		NodeIndex: make(map[string]graph.UUID, totalNodes),
	}

	var commaIdx int
	start := firstNewline + 1

	for i := start; i < len(text); i++ {
		if text[i] == '\n' {
			if start == i {
				start = i + 1
				continue
			}

			line := text[start:i]
			commaIdx = strings.IndexByte(line, ',')
			if commaIdx != -1 {
				nomeA := line[:commaIdx]
				nomeB := line[commaIdx+1:]

				idA, existsA := g.NodeIndex[nomeA]
				if !existsA {
					nodeA := graph.NewNode(nomeA)
					g.Nodes[nodeA.ID] = nodeA
					g.NodeIndex[nomeA] = nodeA.ID
					idA = nodeA.ID
				}

				idB, existsB := g.NodeIndex[nomeB]
				if !existsB {
					nodeB := graph.NewNode(nomeB)
					g.Nodes[nodeB.ID] = nodeB
					g.NodeIndex[nomeB] = nodeB.ID
					idB = nodeB.ID
				}

				g.Edges[idA] = append(g.Edges[idA], idB)
				g.Edges[idB] = append(g.Edges[idB], idA)
			}

			start = i + 1
		}
	}

	return g, nil
}
