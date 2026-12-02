package grafo

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LerArquivo carrega um grafo de um arquivo no formato "origem destino peso".
// A primeira linha que não for comentário deve ser "V E TIPO" (ND ou D).
func LerArquivo(caminho string) (*Grafo, error) {
	arq, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer arq.Close() // fecha o arquivo quando a função terminar

	var g *Grafo
	arestasEsperadas := 0
	numLinha := 0
	scanner := bufio.NewScanner(arq)

	for scanner.Scan() {
		numLinha++
		linha := strings.TrimSpace(scanner.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		campos := strings.Fields(linha)
		if len(campos) != 3 {
			return nil, fmt.Errorf("linha %d: esperava 3 campos, encontrei %d", numLinha, len(campos))
		}

		if g == nil { // primeira linha útil = metadados
			e, err := strconv.Atoi(campos[1])
			if err != nil {
				return nil, fmt.Errorf("linha %d: valor de E inválido: %w", numLinha, err)
			}
			switch campos[2] {
			case "ND":
				g = Novo(false)
			case "D":
				g = Novo(true)
			default:
				return nil, fmt.Errorf("linha %d: tipo %q inválido (use ND ou D)", numLinha, campos[2])
			}
			arestasEsperadas = e
			continue
		}

		peso, err := strconv.Atoi(campos[2])
		if err != nil {
			return nil, fmt.Errorf("linha %d: peso inválido: %w", numLinha, err)
		}
		if err := g.AdicionarAresta(campos[0], campos[1], peso); err != nil {
			return nil, fmt.Errorf("linha %d: %w", numLinha, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if g == nil {
		return nil, fmt.Errorf("arquivo sem linha de metadados")
	}
	if g.NumArestas() != arestasEsperadas {
		return nil, fmt.Errorf("metadados dizem %d arestas, arquivo tem %d", arestasEsperadas, g.NumArestas())
	}
	return g, nil
}
