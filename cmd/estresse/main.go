// Comando estresse mostra o estouro de pilha do DFS recursivo na cadeia longa.
// Cada teste roda em um processo filho com limite de pilha reduzido, porque
// o estouro de pilha em Go derruba o processo e não pode ser capturado.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/guilhermenogueira-devjunior/ed2-grafos/algoritmos"
	"github.com/guilhermenogueira-devjunior/ed2-grafos/gerador"
)

// limitePilha simula o limite de pilha de outras plataformas. O padrão do Go é 1 GB.
const limitePilha = 512 * 1024

func main() {
	if len(os.Args) == 3 && os.Args[1] == "filho" {
		filho(os.Args[2])
		return
	}
	pai()
}

// filho roda o DFS recursivo na cadeia com o limite de pilha reduzido.
func filho(arg string) {
	v, err := strconv.Atoi(arg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	debug.SetMaxStack(limitePilha)
	g := gerador.Cadeia(v)
	res, err := algoritmos.DFSRecursivo(g, gerador.NomeVertice(0), gerador.NomeVertice(v-1))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("profundidade máxima da recursão = %d", res.TamanhoMaxFronteira)
}

// pai executa os testes e imprime a comparação com o DFS iterativo.
func pai() {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	fmt.Printf("Cadeia longa, pilha limitada a %d KB\n\n", limitePilha/1024)

	for _, v := range []int{1000, 10000, 50000} {
		saida, err := exec.Command(exe, "filho", strconv.Itoa(v)).CombinedOutput()
		recursivo := "OK, " + strings.TrimSpace(string(saida))
		if err != nil {
			recursivo = "ESTOUROU A PILHA (" + err.Error() + ")"
		}

		g := gerador.Cadeia(v)
		it, _ := algoritmos.DFS(g, gerador.NomeVertice(0), gerador.NomeVertice(v-1))

		fmt.Printf("V=%-6d DFS recursivo: %s\n", v, recursivo)
		fmt.Printf("         DFS iterativo: OK, %d saltos, pilha máxima = %d\n\n", it.Custo, it.TamanhoMaxFronteira)
	}
}
