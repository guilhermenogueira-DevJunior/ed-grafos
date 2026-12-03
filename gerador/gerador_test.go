package gerador

import (
	"testing"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/algoritmos"
)

func TestCadeia(t *testing.T) {
	g := Cadeia(1000)
	if g.NumVertices() != 1000 || g.NumArestas() != 999 {
		t.Fatalf("esperava 1000 vértices e 999 arestas, obtido %d e %d", g.NumVertices(), g.NumArestas())
	}
	res, err := algoritmos.BFS(g, NomeVertice(0), NomeVertice(999))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Encontrado || res.Custo != 999 {
		t.Errorf("a cadeia deveria ter 999 saltos, obtido %+v", res)
	}
}

func TestVariadoEhConexoDeterministicoEComPesosValidos(t *testing.T) {
	g1 := Variado(1000, 42)
	g2 := Variado(1000, 42)
	if g1.NumArestas() != g2.NumArestas() {
		t.Error("a mesma semente deveria gerar o mesmo grafo")
	}
	res, err := algoritmos.BFS(g1, NomeVertice(0), NomeVertice(999))
	if err != nil || !res.Encontrado {
		t.Fatalf("o grafo deveria ser conexo: %v %+v", err, res)
	}
	for u := 0; u < g1.NumVertices(); u++ {
		for _, a := range g1.Vizinhos(u) {
			if a.Peso < 1 || a.Peso > 100 {
				t.Fatalf("peso fora de 1..100: %d", a.Peso)
			}
		}
	}
}

func TestUniformeTemSoPesoUm(t *testing.T) {
	g := Uniforme(1000, 7)
	for u := 0; u < g.NumVertices(); u++ {
		for _, a := range g.Vizinhos(u) {
			if a.Peso != 1 {
				t.Fatalf("esperava peso 1, obtido %d", a.Peso)
			}
		}
	}
}
