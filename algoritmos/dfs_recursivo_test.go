package algoritmos

import (
	"reflect"
	"testing"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/gerador"
	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

func TestDFSRecursivoMesmoCaminhoQueIterativoNoExemplo(t *testing.T) {
	g := carregarExemplo(t)
	rec, err := DFSRecursivo(g, "CampusCentral", "ServidorBorda")
	if err != nil {
		t.Fatal(err)
	}
	it, _ := DFS(g, "CampusCentral", "ServidorBorda")
	if !rec.Encontrado || !reflect.DeepEqual(rec.Caminho, it.Caminho) {
		t.Errorf("recursivo %v, iterativo %v", rec.Caminho, it.Caminho)
	}
}

func TestDFSRecursivoMesmoCaminhoQueIterativoEmGrafoAleatorio(t *testing.T) {
	g := gerador.Variado(1000, 42)
	origem, destino := gerador.NomeVertice(0), gerador.NomeVertice(999)
	rec, err := DFSRecursivo(g, origem, destino)
	if err != nil {
		t.Fatal(err)
	}
	it, _ := DFS(g, origem, destino)
	if !reflect.DeepEqual(rec.Caminho, it.Caminho) {
		t.Errorf("os caminhos deveriam ser iguais: recursivo %d saltos, iterativo %d saltos", rec.Custo, it.Custo)
	}
}

func TestDFSRecursivoOrigemIgualDestino(t *testing.T) {
	g := carregarExemplo(t)
	res, err := DFSRecursivo(g, "LabIA", "LabIA")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Encontrado || res.Custo != 0 || !reflect.DeepEqual(res.Caminho, []string{"LabIA"}) {
		t.Errorf("resultado inesperado: %+v", res)
	}
}

func TestDFSRecursivoSemCaminho(t *testing.T) {
	g := grafo.Novo(false)
	_ = g.AdicionarAresta("A", "B", 1)
	_ = g.AdicionarAresta("C", "D", 1)
	res, err := DFSRecursivo(g, "A", "D")
	if err != nil {
		t.Fatal(err)
	}
	if res.Encontrado || len(res.Caminho) != 0 {
		t.Errorf("não deveria achar caminho: %+v", res)
	}
}

func TestDFSRecursivoVerticeInexistente(t *testing.T) {
	g := carregarExemplo(t)
	if _, err := DFSRecursivo(g, "NaoExiste", "LabIA"); err == nil {
		t.Error("esperava erro para origem inexistente")
	}
}
