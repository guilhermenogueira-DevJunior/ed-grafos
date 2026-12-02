package algoritmos

import (
	"reflect"
	"testing"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

// caminhoValido confere se cada par consecutivo do caminho é uma aresta do grafo.
func caminhoValido(g *grafo.Grafo, caminho []string) bool {
	for i := 0; i+1 < len(caminho); i++ {
		u, _ := g.Indice(caminho[i])
		v, _ := g.Indice(caminho[i+1])
		achou := false
		for _, a := range g.Vizinhos(u) {
			if a.Destino == v {
				achou = true
				break
			}
		}
		if !achou {
			return false
		}
	}
	return true
}

func TestDFSEncontraCaminhoValido(t *testing.T) {
	g := carregarExemplo(t)
	res, err := DFS(g, "CampusCentral", "ServidorBorda")
	if err != nil {
		t.Fatal(err)
	}
	esperado := []string{"CampusCentral", "BlocoEngenharia", "LabIA", "DataCenter", "ServidorBorda"}
	if !res.Encontrado || !reflect.DeepEqual(res.Caminho, esperado) {
		t.Errorf("caminho: esperado %v, obtido %v", esperado, res.Caminho)
	}
	if !caminhoValido(g, res.Caminho) {
		t.Error("o caminho devolvido usa uma aresta que não existe")
	}
	if res.Custo != len(res.Caminho)-1 {
		t.Errorf("custo deveria ser o número de saltos, obtido %d", res.Custo)
	}
}

func TestDFSPodeSerMaisLongoQueBFS(t *testing.T) {
	g := carregarExemplo(t)
	bfs, _ := BFS(g, "CampusCentral", "ServidorBorda")
	dfs, _ := DFS(g, "CampusCentral", "ServidorBorda")
	if dfs.Custo < bfs.Custo {
		t.Errorf("DFS (%d saltos) não pode ser menor que o BFS (%d)", dfs.Custo, bfs.Custo)
	}
	if dfs.Custo == bfs.Custo {
		t.Log("neste grafo os dois empataram; normalmente o DFS é mais longo")
	}
}

func TestDFSOrigemIgualDestino(t *testing.T) {
	g := carregarExemplo(t)
	res, err := DFS(g, "LabIA", "LabIA")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Encontrado || res.Custo != 0 || !reflect.DeepEqual(res.Caminho, []string{"LabIA"}) {
		t.Errorf("resultado inesperado: %+v", res)
	}
}

func TestDFSSemCaminho(t *testing.T) {
	g := grafo.Novo(false)
	_ = g.AdicionarAresta("A", "B", 1)
	_ = g.AdicionarAresta("C", "D", 1)
	res, err := DFS(g, "A", "D")
	if err != nil {
		t.Fatal(err)
	}
	if res.Encontrado || len(res.Caminho) != 0 {
		t.Errorf("não deveria achar caminho: %+v", res)
	}
}

func TestDFSVerticeInexistente(t *testing.T) {
	g := carregarExemplo(t)
	if _, err := DFS(g, "NaoExiste", "LabIA"); err == nil {
		t.Error("esperava erro para origem inexistente")
	}
}
