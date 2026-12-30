package main

import "fmt"

func main() {
	var sigla string
	var cargaA, cargaB int
	fmt.Print("Nave e duas cargas: ")
	fmt.Scanln(&sigla, &cargaA, &cargaB)

	// Soma a carga na inicialização e reutiliza o resultado no bloco.
	if total := cargaA + cargaB; total >= 20 {
		fmt.Printf("Carga %s: %d (%T); Despacho liberado\n", sigla, total, total)
	} else {
		fmt.Printf("Carga %s: %d (%T); Completar carga\n", sigla, total, total)
	}
}
