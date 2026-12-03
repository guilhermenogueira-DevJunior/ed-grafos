package algoritmos

import (
	"reflect"
	"testing"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

func TestDijkstraMenorCusto(t *testing.T) {
	g := carregarExemplo(t)
	res, err := Dijkstra(g, "CampusCentral", "HospitalEscola")
	if err != nil {
		t.Fatal(err)
	}
	esperado := []string{"CampusCentral", "DataCenter", "ServidorBorda", "HospitalEscola"}
	if !res.Encontrado || !reflect.DeepEqual(res.Caminho, esperado) {
		t.Errorf("caminho: esperado %v, obtido %v", esperado, res.Caminho)
	}
	if res.Custo != 14 { // 5 + 4 + 5
		t.Errorf("custo: esperado 14, obtido %d", res.Custo)
	}
	if res.NosVisitados == 0 || res.TamanhoMaxFronteira == 0 {
		t.Error("métricas de visitados e fronteira não foram preenchidas")
	}
}

func TestBFSeDijkstraDivergemComPesosVariados(t *testing.T) {
	g := carregarExemplo(t)
	bfs, _ := BFS(g, "CampusCentral", "HospitalEscola")
	dij, _ := Dijkstra(g, "CampusCentral", "HospitalEscola")

	saltosBFS := len(bfs.Caminho) - 1
	saltosDij := len(dij.Caminho) - 1
	if saltosBFS != 2 || saltosDij != 3 {
		t.Errorf("saltos: BFS esperado 2 (obtido %d), Dijkstra esperado 3 (obtido %d)", saltosBFS, saltosDij)
	}
	// O caminho do BFS passa por BlocoSaude e custa 12 + 7 = 19; o do Dijkstra custa 14.
	if dij.Custo >= 19 {
		t.Errorf("Dijkstra deveria custar menos que o caminho do BFS (19), obtido %d", dij.Custo)
	}
}

func TestDijkstraPesosUniformesEquivaleAoBFS(t *testing.T) {
	g := grafo.Novo(false)
	for _, par := range [][2]string{{"A", "B"}, {"B", "C"}, {"A", "D"}, {"D", "C"}, {"C", "E"}} {
		if err := g.AdicionarAresta(par[0], par[1], 1); err != nil {
			t.Fatal(err)
		}
	}
	bfs, _ := BFS(g, "A", "E")
	dij, _ := Dijkstra(g, "A", "E")
	if bfs.Custo != dij.Custo {
		t.Errorf("com w=1, BFS (%d saltos) e Dijkstra (custo %d) deveriam coincidir", bfs.Custo, dij.Custo)
	}
}

func TestDijkstraOrigemIgualDestino(t *testing.T) {
	g := carregarExemplo(t)
	res, err := Dijkstra(g, "LabIA", "LabIA")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Encontrado || res.Custo != 0 || !reflect.DeepEqual(res.Caminho, []string{"LabIA"}) {
		t.Errorf("resultado inesperado: %+v", res)
	}
}

func TestDijkstraSemCaminho(t *testing.T) {
	g := grafo.Novo(false)
	_ = g.AdicionarAresta("A", "B", 1)
	_ = g.AdicionarAresta("C", "D", 1)
	res, err := Dijkstra(g, "A", "D")
	if err != nil {
		t.Fatal(err)
	}
	if res.Encontrado || len(res.Caminho) != 0 {
		t.Errorf("não deveria achar caminho: %+v", res)
	}
}

func TestDijkstraVerticeInexistente(t *testing.T) {
	g := carregarExemplo(t)
	if _, err := Dijkstra(g, "NaoExiste", "LabIA"); err == nil {
		t.Error("esperava erro para origem inexistente")
	}
}
