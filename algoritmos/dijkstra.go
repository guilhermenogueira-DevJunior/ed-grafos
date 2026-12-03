package algoritmos

import (
	"container/heap"
	"math"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

// itemHeap é uma entrada do heap: um vértice com a distância conhecida até ele.
type itemHeap struct {
	vertice int
	dist    int
}

// filaPrioridade é um heap de mínimo ordenado por dist.
// Implementa a interface heap.Interface do pacote container/heap.
type filaPrioridade []itemHeap

func (f filaPrioridade) Len() int           { return len(f) }
func (f filaPrioridade) Less(i, j int) bool { return f[i].dist < f[j].dist }
func (f filaPrioridade) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }

func (f *filaPrioridade) Push(x any) { *f = append(*f, x.(itemHeap)) }

func (f *filaPrioridade) Pop() any {
	antigo := *f
	n := len(antigo)
	item := antigo[n-1]
	*f = antigo[:n-1]
	return item
}

// Dijkstra busca o caminho de menor custo total (soma dos pesos) entre origem
// e destino, usando um heap de mínimo. Exige pesos positivos.
func Dijkstra(g *grafo.Grafo, origem, destino string) (ResultadoCaminho, error) {
	o, d, err := resolver(g, origem, destino)
	if err != nil {
		return ResultadoCaminho{}, err
	}

	n := g.NumVertices()
	dist := make([]int, n)
	pai := make([]int, n)
	finalizado := make([]bool, n)
	for i := range dist {
		dist[i] = math.MaxInt
		pai[i] = -1
	}
	dist[o] = 0

	pq := &filaPrioridade{{vertice: o, dist: 0}}
	res := ResultadoCaminho{TamanhoMaxFronteira: 1}

	for pq.Len() > 0 {
		atual := heap.Pop(pq).(itemHeap)
		u := atual.vertice
		if finalizado[u] { // entrada obsoleta: já achamos um caminho melhor
			continue
		}
		finalizado[u] = true
		res.NosVisitados++

		if u == d {
			res.Caminho = reconstruirCaminho(g, pai, d)
			res.Custo = dist[d] // soma dos pesos
			res.Encontrado = true
			return res, nil
		}

		for _, a := range g.Vizinhos(u) {
			nova := dist[u] + a.Peso
			if nova < dist[a.Destino] {
				dist[a.Destino] = nova
				pai[a.Destino] = u
				heap.Push(pq, itemHeap{vertice: a.Destino, dist: nova})
			}
		}
		if pq.Len() > res.TamanhoMaxFronteira {
			res.TamanhoMaxFronteira = pq.Len()
		}
	}
	return res, nil
}
