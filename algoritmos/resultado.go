// Package algoritmos implementa BFS, DFS e Dijkstra sobre grafos do pacote grafo.
package algoritmos

import (
	"fmt"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

// ResultadoCaminho reúne tudo que os três algoritmos devolvem.
type ResultadoCaminho struct {
	Caminho             []string // vértices da origem ao destino (vazio se não achou)
	Custo               int      // BFS/DFS: número de saltos; Dijkstra: soma dos pesos
	Encontrado          bool     // false se não existe caminho
	NosVisitados        int      // quantos vértices foram retirados da fronteira
	TamanhoMaxFronteira int      // maior tamanho da fila, pilha ou heap
}

// resolver converte os nomes de origem e destino em índices do grafo.
func resolver(g *grafo.Grafo, origem, destino string) (int, int, error) {
	o, ok := g.Indice(origem)
	if !ok {
		return 0, 0, fmt.Errorf("vértice de origem %q não existe", origem)
	}
	d, ok := g.Indice(destino)
	if !ok {
		return 0, 0, fmt.Errorf("vértice de destino %q não existe", destino)
	}
	return o, d, nil
}

// reconstruirCaminho segue os pais do destino até a origem (pai = -1)
// e devolve os nomes na ordem origem -> destino.
func reconstruirCaminho(g *grafo.Grafo, pai []int, destino int) []string {
	var caminho []string
	for v := destino; v != -1; v = pai[v] {
		caminho = append(caminho, g.Nome(v))
	}
	for i, j := 0, len(caminho)-1; i < j; i, j = i+1, j-1 {
		caminho[i], caminho[j] = caminho[j], caminho[i]
	}
	return caminho
}
