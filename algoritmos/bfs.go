package algoritmos

import "github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"

// BFS busca o caminho com menor número de saltos entre origem e destino,
// usando uma fila comum (FIFO). Ignora os pesos das arestas.
func BFS(g *grafo.Grafo, origem, destino string) (ResultadoCaminho, error) {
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

	fila := []int{o}
	inicio := 0 // posição do próximo a sair; evita refatiar a fila a cada remoção
	visitado[o] = true
	res := ResultadoCaminho{TamanhoMaxFronteira: 1}

	for inicio < len(fila) {
		u := fila[inicio]
		inicio++
		res.NosVisitados++

		if u == d {
			res.Caminho = reconstruirCaminho(g, pai, d)
			res.Custo = len(res.Caminho) - 1 // saltos
			res.Encontrado = true
			return res, nil
		}

		for _, a := range g.Vizinhos(u) {
			if !visitado[a.Destino] {
				visitado[a.Destino] = true
				pai[a.Destino] = u
				fila = append(fila, a.Destino)
			}
		}
		if tam := len(fila) - inicio; tam > res.TamanhoMaxFronteira {
			res.TamanhoMaxFronteira = tam
		}
	}
	return res, nil // fila esvaziou sem achar o destino
}
