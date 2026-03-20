package fileio

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"sync"
)

func GenerateEdgeList(numNodes int, numEdges int, fileName string) error {
	if numEdges < numNodes-1 {
		return fmt.Errorf("impossível criar um grafo conectado: %d nós exigem no mínimo %d conexões", numNodes, numNodes-1)
	}

	file, err := os.Create(fileName)
	if err != nil {
		return fmt.Errorf("erro criar arquivo: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriterSize(file, 4*1024*1024)
	writer.WriteString(strconv.Itoa(numNodes) + "\n")

	var buf bytes.Buffer
	buf.Grow(1024 * 1024)

	for i := 1; i < numNodes; i++ {
		currentNode := i
		targetNode := rand.IntN(i)

		buf.WriteString("Node_")
		buf.WriteString(strconv.Itoa(currentNode))
		buf.WriteString(",Node_")
		buf.WriteString(strconv.Itoa(targetNode))
		buf.WriteByte('\n')

		if buf.Len() >= 1000000 {
			writer.Write(buf.Bytes())
			buf.Reset()
		}
	}
	if buf.Len() > 0 {
		writer.Write(buf.Bytes())
	}

	edgesRemaining := numEdges - (numNodes - 1)

	if edgesRemaining <= 0 {
		return writer.Flush()
	}

	numWorkers := runtime.NumCPU()
	edgesPerWorker := edgesRemaining / numWorkers
	remainder := edgesRemaining % numWorkers

	chunksChan := make(chan []byte, numWorkers*2)
	var wg sync.WaitGroup

	errChan := make(chan error, 1)
	go func() {
		for chunk := range chunksChan {
			if _, err := writer.Write(chunk); err != nil {
				errChan <- err
				return
			}
		}
		errChan <- nil
	}()

	for w := range numWorkers {
		wg.Add(1)
		workload := edgesPerWorker
		if w == numWorkers-1 {
			workload += remainder
		}

		go func(tasks int) {
			defer wg.Done()
			var localBuf bytes.Buffer
			localBuf.Grow(1024 * 1024)

			for range tasks {
				nodeA := rand.IntN(numNodes)
				nodeB := rand.IntN(numNodes)

				for nodeA == nodeB {
					nodeB = rand.IntN(numNodes)
				}

				localBuf.WriteString("Node_")
				localBuf.WriteString(strconv.Itoa(nodeA))
				localBuf.WriteString(",Node_")
				localBuf.WriteString(strconv.Itoa(nodeB))
				localBuf.WriteByte('\n')

				if localBuf.Len() >= 1000000 {
					chunk := make([]byte, localBuf.Len())
					copy(chunk, localBuf.Bytes())
					chunksChan <- chunk
					localBuf.Reset()
				}
			}

			if localBuf.Len() > 0 {
				chunk := make([]byte, localBuf.Len())
				copy(chunk, localBuf.Bytes())
				chunksChan <- chunk
			}
		}(workload)
	}

	wg.Wait()
	close(chunksChan)

	if err := <-errChan; err != nil {
		return err
	}

	return writer.Flush()
}
