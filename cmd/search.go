package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"graph-cli/fileio"
	"graph-cli/graph"

	"github.com/spf13/cobra"
)

var algoFlag string

var searchCmd = &cobra.Command{
	Use:   "search [arquivo.txt] [origem] [destino]",
	Short: "Busca o caminho entre dois nós",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		fileName := args[0]
		origemStr := args[1]
		destinoStr := args[2]

		fmt.Println("=== Carregando Grafo... ===")
		startLoad := time.Now()

		g, err := fileio.LoadGraphFromEdgeList(fileName)
		if err != nil {
			fmt.Printf("Falha ao carregar grafo: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[OK] Grafo carregado em %v (Total: %d nós)\n", time.Since(startLoad), len(g.Nodes))

		origemID, origemExiste := g.NodeIndex[origemStr]
		destinoID, destinoExiste := g.NodeIndex[destinoStr]

		if !origemExiste {
			fmt.Printf("Erro: O nó de origem '%s' não existe no grafo.\n", origemStr)
			os.Exit(1)
		}
		if !destinoExiste {
			fmt.Printf("Erro: O nó de destino '%s' não existe no grafo.\n", destinoStr)
			os.Exit(1)
		}

		var finder graph.PathFinder
		switch strings.ToLower(algoFlag) {
		case "bfs":
			finder = &graph.BFS{}
		default:
			fmt.Printf("Erro: Algoritmo '%s' desconhecido. Suportados: bfs\n", algoFlag)
			os.Exit(1)
		}

		fmt.Printf("\nBuscando caminho de '%s' para '%s' usando algoritmo %s...\n", origemStr, destinoStr, strings.ToUpper(algoFlag))
		startSearch := time.Now()
		caminhoIDs, encontrou := finder.FindPath(g, origemID, destinoID)
		tempoBusca := time.Since(startSearch)

		if encontrou {
			var nodeNames []string
			for _, id := range caminhoIDs {
				nodeNames = append(nodeNames, g.Nodes[id].Data)
			}

			rotaFinal := strings.Join(nodeNames, " -> ")
			if len(caminhoIDs) > 20 {
				rotaFinal = fmt.Sprintf("Caminho longo encontrado (%d nós). Do inicio até o fim...", len(caminhoIDs))
			}

			fmt.Println("--------------------------------------------------")
			fmt.Println("CAMINHO ENCONTRADO:", rotaFinal)
			fmt.Printf("DISTÂNCIA: %d nós visitados\n", len(caminhoIDs))
			fmt.Printf("TEMPO DE BUSCA: %v\n", tempoBusca)
			fmt.Println("--------------------------------------------------")
		} else {
			fmt.Println("Não foi possível encontrar um caminho conectando esses nós.")
		}
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().StringVarP(&algoFlag, "algo", "a", "bfs", "Algoritmo de busca a ser utilizado (ex: bfs)")
}
