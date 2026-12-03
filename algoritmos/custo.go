package algoritmos

import (
	"math"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

// CustoPonderado soma os pesos das arestas ao longo de um caminho.
// Serve para medir quanto custa, em pesos, a rota encontrada pelo BFS ou DFS.
func CustoPonderado(g *grafo.Grafo, caminho []string) int {
	total := 0
	for i := 0; i+1 < len(caminho); i++ {
		u, _ := g.Indice(caminho[i])
		v, _ := g.Indice(caminho[i+1])
		menor := math.MaxInt
		for _, a := range g.Vizinhos(u) {
			if a.Destino == v && a.Peso < menor {
				menor = a.Peso
			}
		}
		total += menor
	}
	return total
}
