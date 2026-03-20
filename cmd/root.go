package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "graph-cli",
	Short: "Ferramenta de alta performance para rotas em grafos",
	Long:  `Uma CLI escrita em Go para gerar grafos gigantes e encontrar caminhos utilizando diferentes algoritmos de busca (como BFS).`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
