package cmd

import (
	"fmt"
	"os"
	"time"

	"graph-cli/fileio"

	"github.com/spf13/cobra"
)

var (
	numNodes int
	numEdges int
)

var generateCmd = &cobra.Command{
	Use:   "generate [arquivo_saida]",
	Short: "Gera um arquivo de arestas aleatório com conexões garantidas",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fileName := args[0]

		fmt.Printf("Gerando %d arestas transversais conectando %d nós no arquivo '%s'...\n", numEdges, numNodes, fileName)
		start := time.Now()

		if err := fileio.GenerateEdgeList(numNodes, numEdges, fileName); err != nil {
			fmt.Printf("Erro fatal ao gerar as arestas: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[OK] Gerado com sucesso em %v!\n", time.Since(start))
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)

	generateCmd.Flags().IntVarP(&numNodes, "nodes", "n", 10000, "Número de vértices/nós a serem gerados")
	generateCmd.Flags().IntVarP(&numEdges, "edges", "e", 50000, "Número de arestas (conexões) entre os nós")
}
