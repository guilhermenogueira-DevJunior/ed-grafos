package grafo

import "testing"

func TestLerArquivoExemplo(t *testing.T) {
	g, err := LerArquivo("../testdata/exemplo.txt")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if g.NumVertices() != 8 {
		t.Errorf("vértices: esperado 8, obtido %d", g.NumVertices())
	}
	if g.NumArestas() != 11 {
		t.Errorf("arestas: esperado 11, obtido %d", g.NumArestas())
	}
}

func TestPesoNaoPositivoEhRejeitado(t *testing.T) {
	g := Novo(false)
	if err := g.AdicionarAresta("A", "B", 0); err == nil {
		t.Error("esperava erro para peso 0")
	}
	if err := g.AdicionarAresta("A", "B", -3); err == nil {
		t.Error("esperava erro para peso negativo")
	}
}

func TestNaoDirecionadoCriaDuasDirecoes(t *testing.T) {
	g := Novo(false)
	if err := g.AdicionarAresta("A", "B", 3); err != nil {
		t.Fatal(err)
	}
	a, _ := g.Indice("A")
	b, _ := g.Indice("B")
	if len(g.Vizinhos(a)) != 1 || len(g.Vizinhos(b)) != 1 {
		t.Error("aresta não direcionada deveria aparecer nos dois vértices")
	}
}

func TestDirecionadoCriaUmaDirecao(t *testing.T) {
	g := Novo(true)
	_ = g.AdicionarAresta("A", "B", 3)
	a, _ := g.Indice("A")
	b, _ := g.Indice("B")
	if len(g.Vizinhos(a)) != 1 || len(g.Vizinhos(b)) != 0 {
		t.Error("aresta direcionada deveria sair só de A")
	}
}
