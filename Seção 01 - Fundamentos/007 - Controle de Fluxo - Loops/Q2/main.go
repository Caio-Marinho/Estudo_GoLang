package main

/*
Um elevador de carga registra somente as paradas pares entre 2 e 10. Use um for básico com incremento de 2 e imprima cada parada.
*/

import "fmt"

func main() {
	// A atualização de dois em dois percorre somente as paradas pares.
	for i := 2; i <= 10; i += 2 {
		fmt.Printf("Parada %d\n", i)
	}
}
