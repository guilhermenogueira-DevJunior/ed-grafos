package algoritmos

import "github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"

// DFSRecursivo busca um caminho entre origem e destino usando recursão, ou seja,
// a pilha de chamadas do próprio Go faz o papel da pilha do DFS.
// Visita os vizinhos na ordem da lista de adjacência e acha o mesmo caminho
// que o DFS iterativo. TamanhoMaxFronteira é a profundidade máxima da recursão.
func DFSRecursivo(g *grafo.Grafo, origem, destino string) (ResultadoCaminho, error) {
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
	res := ResultadoCaminho{}

	var visitar func(u, profundidade int) bool
	visitar = func(u, profundidade int) bool {
		visitado[u] = true
		res.NosVisitados++
		if profundidade > res.TamanhoMaxFronteira {
			res.TamanhoMaxFronteira = profundidade
		}
		if u == d {
			return true
		}
		for _, a := range g.Vizinhos(u) {
			if !visitado[a.Destino] {
				pai[a.Destino] = u
				if visitar(a.Destino, profundidade+1) {
					return true
				}
			}
		}
		return false
	}

	if visitar(o, 1) {
		res.Caminho = reconstruirCaminho(g, pai, d)
		res.Custo = len(res.Caminho) - 1 // saltos
		res.Encontrado = true
	}
	return res, nil
}
