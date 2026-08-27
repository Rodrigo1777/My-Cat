package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao ler da entrada padrão: %v\n", err)
		}
		return
	}

	arquivos := os.Args[1:]

	for _, nomeArquivo := range arquivos {

		arquivo, err := os.Open(nomeArquivo)
		if err != nil {

			fmt.Fprintf(os.Stderr, "meu_cat: %s: %v\n", nomeArquivo, err)
			continue
		}

		_, err = io.Copy(os.Stdout, arquivo)
		if err != nil {
			fmt.Fprintf(os.Stderr, "meu_cat: erro ao ler %s: %v\n", nomeArquivo, err)
		}

		arquivo.Close()
	}
}
