# Busca em Grafo (graph-cli) de Alta Performance em Go

Este projeto é uma ferramenta de linha de comando (CLI) desenvolvida em **Go** focada em operações computacionais com grafos. Ela permite gerar rapidamente redes enormes formatadas em listas de arestas garantindo que todos os nós permaneçam conectados, e também permite descobrir caminhos utilizando diferentes padrões de busca (atualmente suportando a **Busca em Largura - BFS**).

## 🗂 Estrutura e Módulos do Projeto

O código está organizado da seguinte forma:

### 1. `cmd/` (Interface de Linha de Comando)
Responsável por captar os argumentos utilizando [Cobra](https://github.com/spf13/cobra).
* **`root.go`**: Define a âncora `graph-cli`.
* **`generate.go`**: Expõe o gerador de malhas, configurando flags personalizáveis (como `-n` para os nós e `-e` para arestas geradas).
* **`search.go`**: Contém o validador de inputs e orquestrador que carrega o grafo e permite a escolha de percursos pela flag `--algo`.

### 2. `fileio/` (Entrada e Saída de Arquivos)
Lida com leitura e geração.
* **`generator.go`**: Cria nós de `Node_0` até `Node_N`. Utiliza um algoritmo que inicia gerando uma árvore (garantindo que não haverão nós ilhados) e então lança as conexões restantes aleatoriamente por concorrência de CPU (goroutines/workers).
* **`reader.go`**: Faz parse hiper eficiente das arestas utilizando um scanner linear em blocos, carregando as arestas na memória.

### 3. `graph/` (Lógica e Algoritmo de Grafo)
Núcleo da aplicação baseada no padrão de projeto orientativo **Strategy**.
* **`graph.go`**: Elementares `Node` e `Graph`. Manipula os arrays e IDs.
* **`algorithm.go`**: Interface `PathFinder` que possibilita criar livremente novas estratégias de busca que cumprem o contrato `FindPath`.
* **`bfs.go`**: Classe BFS isolada que implementa a travessia de vizinhos do ponto de partida simulando uma "onda" ou fila (Breadth-First Search).

---

## 🛠️ Como Construir e Executar o Projeto

1. **Compilar (Build)**:
   Gere o executável na raiz do repositório contendo todas dependências mapeadas em seu sistema Go 1.25+:
   ```bash
   go build -o graph-cli main.go
   ```

2. **Para Gerar um Grafo Conectado**:
   ```bash
   ./graph-cli generate edges.list -n 5000 -e 20000
   ```
   > `-n` ou `--nodes`: Quantidade de Nós (Vértices) da malha. Padrão: 10.000.
   > `-e` ou `--edges`: Arestas formadoras de intersecção. Padrão: 50.000.

3. **Para Buscar um Caminho (Search)**:
   ```bash
   ./graph-cli search edges.list Node_350 Node_1900 --algo bfs
   ```
