package algoritmos

import (
	"reflect"
	"testing"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

func carregarExemplo(t *testing.T) *grafo.Grafo {
	t.Helper()
	g, err := grafo.LerArquivo("../testdata/exemplo.txt")
	if err != nil {
		t.Fatalf("erro ao ler grafo de exemplo: %v", err)
	}
	return g
}

func TestBFSMenorNumeroDeSaltos(t *testing.T) {
	g := carregarExemplo(t)
	res, err := BFS(g, "CampusCentral", "ServidorBorda")
	if err != nil {
		t.Fatal(err)
	}
	esperado := []string{"CampusCentral", "DataCenter", "ServidorBorda"}
	if !res.Encontrado || !reflect.DeepEqual(res.Caminho, esperado) {
		t.Errorf("caminho: esperado %v, obtido %v", esperado, res.Caminho)
	}
	if res.Custo != 2 {
		t.Errorf("custo: esperado 2 saltos, obtido %d", res.Custo)
	}
	if res.NosVisitados == 0 || res.TamanhoMaxFronteira == 0 {
		t.Error("métricas de visitados e fronteira não foram preenchidas")
	}
}

func TestBFSOrigemIgualDestino(t *testing.T) {
	g := carregarExemplo(t)
	res, err := BFS(g, "LabIA", "LabIA")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Encontrado || res.Custo != 0 || !reflect.DeepEqual(res.Caminho, []string{"LabIA"}) {
		t.Errorf("resultado inesperado: %+v", res)
	}
}

func TestBFSSemCaminho(t *testing.T) {
	g := grafo.Novo(false)
	_ = g.AdicionarAresta("A", "B", 1)
	_ = g.AdicionarAresta("C", "D", 1)
	res, err := BFS(g, "A", "D")
	if err != nil {
		t.Fatal(err)
	}
	if res.Encontrado || len(res.Caminho) != 0 {
		t.Errorf("não deveria achar caminho: %+v", res)
	}
}

func TestBFSVerticeInexistente(t *testing.T) {
	g := carregarExemplo(t)
	if _, err := BFS(g, "NaoExiste", "LabIA"); err == nil {
		t.Error("esperava erro para origem inexistente")
	}
	if _, err := BFS(g, "LabIA", "NaoExiste"); err == nil {
		t.Error("esperava erro para destino inexistente")
	}
}
