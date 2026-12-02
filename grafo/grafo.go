// Package grafo implementa um grafo ponderado com lista de adjacência.
package grafo

import "fmt"

// Aresta é uma conexão de saída para o vértice Destino com custo Peso.
type Aresta struct {
	Destino int
	Peso    int
}

// Grafo guarda os vértices (por índice inteiro) e suas arestas.
type Grafo struct {
	direcionado bool
	nomes       []string       // índice -> nome
	indices     map[string]int // nome -> índice
	adj         [][]Aresta     // adj[u] = arestas que saem de u
	numArestas  int
}

// Novo cria um grafo vazio. Use direcionado=false para grafos não direcionados.
func Novo(direcionado bool) *Grafo {
	return &Grafo{direcionado: direcionado, indices: make(map[string]int)}
}

// AdicionarVertice cria o vértice se não existir e devolve seu índice.
func (g *Grafo) AdicionarVertice(nome string) int {
	if i, ok := g.indices[nome]; ok {
		return i
	}
	i := len(g.nomes)
	g.nomes = append(g.nomes, nome)
	g.indices[nome] = i
	g.adj = append(g.adj, nil)
	return i
}

// AdicionarAresta liga origem a destino. Pesos devem ser positivos (w > 0).
// Em grafos não direcionados, a aresta também é criada no sentido inverso.
func (g *Grafo) AdicionarAresta(origem, destino string, peso int) error {
	if peso <= 0 {
		return fmt.Errorf("peso inválido %d na aresta %s -> %s: deve ser positivo", peso, origem, destino)
	}
	u := g.AdicionarVertice(origem)
	v := g.AdicionarVertice(destino)
	g.adj[u] = append(g.adj[u], Aresta{Destino: v, Peso: peso})
	if !g.direcionado {
		g.adj[v] = append(g.adj[v], Aresta{Destino: u, Peso: peso})
	}
	g.numArestas++
	return nil
}

func (g *Grafo) NumVertices() int        { return len(g.nomes) }
func (g *Grafo) NumArestas() int         { return g.numArestas }
func (g *Grafo) Direcionado() bool       { return g.direcionado }
func (g *Grafo) Nome(i int) string       { return g.nomes[i] }
func (g *Grafo) Vizinhos(i int) []Aresta { return g.adj[i] }

// Indice devolve o índice de um vértice pelo nome; ok=false se não existir.
func (g *Grafo) Indice(nome string) (int, bool) {
	i, ok := g.indices[nome]
	return i, ok
}
