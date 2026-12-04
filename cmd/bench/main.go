// Comando bench executa BFS, DFS e Dijkstra nos três cenários do trabalho
// (pesos uniformes, pesos variados e cadeia longa) com V = 1.000, 10.000 e
// 50.000, e grava as métricas em resultados/benchmark.csv.
package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"time"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/algoritmos"
	"github.com/guilhermenogueira-devjunior/ed2-grafos/gerador"
	"github.com/guilhermenogueira-devjunior/ed2-grafos/grafo"
)

// repeticoes é quantos lotes de execuções são medidos para o tempo (usa a mediana).
const repeticoes = 5

type algoritmo struct {
	nome string
	exec func(g *grafo.Grafo, origem, destino string) (algoritmos.ResultadoCaminho, error)
}

type cenario struct {
	nome  string
	criar func(v int) *grafo.Grafo
}

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar() error {
	tamanhos := []int{1000, 10000, 50000}
	cenarios := []cenario{
		{"uniforme", func(v int) *grafo.Grafo { return gerador.Uniforme(v, 42) }},
		{"variado", func(v int) *grafo.Grafo { return gerador.Variado(v, 42) }},
		{"cadeia", func(v int) *grafo.Grafo { return gerador.Cadeia(v) }},
	}
	algs := []algoritmo{
		{"BFS", algoritmos.BFS},
		{"DFS", algoritmos.DFS},
		{"DFS-rec", algoritmos.DFSRecursivo},
		{"Dijkstra", algoritmos.Dijkstra},
	}

	if err := os.MkdirAll("resultados", 0o755); err != nil {
		return err
	}
	arq, err := os.Create("resultados/benchmark.csv")
	if err != nil {
		return err
	}
	defer arq.Close()

	w := csv.NewWriter(arq)
	defer w.Flush()
	cabecalho := []string{"cenario", "vertices", "algoritmo", "tempo_ms", "memoria_bytes",
		"nos_visitados", "fronteira_max", "saltos", "custo_total", "encontrado"}
	if err := w.Write(cabecalho); err != nil {
		return err
	}

	for _, c := range cenarios {
		for _, v := range tamanhos {
			g := c.criar(v)
			origem, destino := gerador.NomeVertice(0), gerador.NomeVertice(v-1)

			for _, a := range algs {
				res, tempoMs, mem, err := medir(a, g, origem, destino)
				if err != nil {
					return fmt.Errorf("%s/%d/%s: %w", c.nome, v, a.nome, err)
				}

				saltos := -1
				custoTotal := -1
				if res.Encontrado {
					saltos = len(res.Caminho) - 1
					if a.nome == "Dijkstra" {
						custoTotal = res.Custo // soma dos pesos
					} else {
						custoTotal = algoritmos.CustoPonderado(g, res.Caminho)
					}
				}

				linha := []string{
					c.nome,
					strconv.Itoa(v),
					a.nome,
					strconv.FormatFloat(tempoMs, 'f', 4, 64),
					strconv.FormatUint(mem, 10),
					strconv.Itoa(res.NosVisitados),
					strconv.Itoa(res.TamanhoMaxFronteira),
					strconv.Itoa(saltos),
					strconv.Itoa(custoTotal),
					strconv.FormatBool(res.Encontrado),
				}
				if err := w.Write(linha); err != nil {
					return err
				}
				fmt.Printf("%-9s V=%-6d %-9s %10.4f ms  %11d bytes  visitados=%-6d fronteira=%-6d saltos=%-6d custo=%d\n",
					c.nome, v, a.nome, tempoMs, mem, res.NosVisitados, res.TamanhoMaxFronteira, saltos, custoTotal)
			}
		}
	}
	fmt.Println("\nResultados gravados em resultados/benchmark.csv")
	return nil
}

// medir roda o algoritmo uma vez para medir a memória alocada e depois
// repeticoes lotes para medir o tempo médio por execução (mediana dos lotes).
func medir(a algoritmo, g *grafo.Grafo, origem, destino string) (algoritmos.ResultadoCaminho, float64, uint64, error) {
	var antes, depois runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&antes)
	res, err := a.exec(g, origem, destino)
	runtime.ReadMemStats(&depois)
	if err != nil {
		return res, 0, 0, err
	}
	mem := depois.TotalAlloc - antes.TotalAlloc // bytes alocados durante a execução

	// O relógio do Windows tem resolução grosseira. Por isso cada medição roda
	// um lote de execuções seguidas e divide o tempo total pelo tamanho do lote.
	lote := 200000 / g.NumVertices()
	if lote < 1 {
		lote = 1
	}
	tempos := make([]float64, repeticoes)
	for i := range tempos {
		inicio := time.Now()
		for k := 0; k < lote; k++ {
			_, _ = a.exec(g, origem, destino)
		}
		tempos[i] = float64(time.Since(inicio).Nanoseconds()) / 1e6 / float64(lote)
	}
	sort.Float64s(tempos)
	return res, tempos[repeticoes/2], mem, nil
}
