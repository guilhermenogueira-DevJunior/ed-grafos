package algoritmos

import "github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"

// itemPilha guarda um vértice e quem o descobriu (seu "pai" na busca).
type itemPilha struct {
	vertice int
	pai     int
}

// DFS busca um caminho entre origem e destino com uma pilha explícita (LIFO).
// O caminho encontrado NÃO é necessariamente o menor: o DFS aprofunda por um
// ramo até esgotá-lo antes de tentar os outros.
func DFS(g *grafo.Grafo, origem, destino string) (ResultadoCaminho, error) {
	o, d, err := resolver(g, origem, destino)
	if err != nil {
		return ResultadoCaminho{}, err
	}

	n := g.NumVertices()
	pai := make([]int, n)
	visitado := make([]bool, n)
	for i := range pai {
		pai[i] = -1
	}

	pilha := []itemPilha{{vertice: o, pai: -1}}
	res := ResultadoCaminho{TamanhoMaxFronteira: 1}

	for len(pilha) > 0 {
		topo := pilha[len(pilha)-1]
		pilha = pilha[:len(pilha)-1]

		u := topo.vertice
		if visitado[u] { // já foi alcançado por outro ramo; descarta
			continue
		}
		visitado[u] = true
		pai[u] = topo.pai
		res.NosVisitados++

		if u == d {
			res.Caminho = reconstruirCaminho(g, pai, d)
			res.Custo = len(res.Caminho) - 1 // saltos
			res.Encontrado = true
			return res, nil
		}

		// Empilha os vizinhos de trás para frente, para que o primeiro
		// vizinho da lista seja o primeiro a ser explorado.
		vizinhos := g.Vizinhos(u)
		for i := len(vizinhos) - 1; i >= 0; i-- {
			v := vizinhos[i].Destino
			if !visitado[v] {
				pilha = append(pilha, itemPilha{vertice: v, pai: u})
			}
		}
		if len(pilha) > res.TamanhoMaxFronteira {
			res.TamanhoMaxFronteira = len(pilha)
		}
	}
	return res, nil
}
