// Package gerador cria grafos sintéticos para os benchmarks.
package gerador

import (
	"math/rand"
	"strconv"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

// NomeVertice devolve o nome do i-ésimo vértice: "v0", "v1", ...
func NomeVertice(i int) string { return "v" + strconv.Itoa(i) }

// Uniforme cria um grafo conexo aleatório não direcionado com todos os pesos = 1.
func Uniforme(v int, semente int64) *grafo.Grafo { return aleatorio(v, semente, 1, 1) }

// Variado cria um grafo conexo aleatório não direcionado com pesos de 1 a 100.
func Variado(v int, semente int64) *grafo.Grafo { return aleatorio(v, semente, 1, 100) }

// Cadeia cria um grafo esparso em linha: v0 - v1 - v2 - ... - v(V-1), pesos = 1.
// É o cenário de estresse: o único caminho entre as pontas passa por todos os vértices.
func Cadeia(v int) *grafo.Grafo {
	g := grafo.Novo(false)
	for i := 0; i < v; i++ {
		g.AdicionarVertice(NomeVertice(i))
	}
	for i := 0; i+1 < v; i++ {
		_ = g.AdicionarAresta(NomeVertice(i), NomeVertice(i+1), 1)
	}
	return g
}

// aleatorio monta primeiro uma árvore (garante que o grafo é conexo) e depois
// adiciona cerca de 2*V arestas extras. A semente fixa torna o grafo reproduzível.
func aleatorio(v int, semente int64, wMin, wMax int) *grafo.Grafo {
	r := rand.New(rand.NewSource(semente))
	g := grafo.Novo(false)
	for i := 0; i < v; i++ {
		g.AdicionarVertice(NomeVertice(i)) // o vértice i recebe o índice i
	}

	existe := make(map[[2]int]bool) // evita arestas paralelas
	adicionar := func(a, b int) {
		if a == b {
			return
		}
		if a > b {
			a, b = b, a
		}
		if existe[[2]int{a, b}] {
			return
		}
		existe[[2]int{a, b}] = true
		peso := wMin + r.Intn(wMax-wMin+1)
		_ = g.AdicionarAresta(NomeVertice(a), NomeVertice(b), peso)
	}

	for i := 1; i < v; i++ {
		adicionar(r.Intn(i), i)
	}
	for k := 0; k < 2*v; k++ {
		adicionar(r.Intn(v), r.Intn(v))
	}
	return g
}
