/*
média de três notas 8, 7 e 9 usando float, imprima a média.
*/

package main

import "fmt"

func main() {
	// Guarda as três notas como valores decimais.
	var nota1 float64 = 8
	var nota2 float64 = 7
	var nota3 float64 = 9
	// Soma as notas e divide pela quantidade para obter a média.
	var media float64 = (nota1 + nota2 + nota3) / 3

	// Exibe a média calculada.
	fmt.Println("A média das notas é:", media)
}
