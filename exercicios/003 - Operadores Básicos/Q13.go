/*
IMC com peso 80 e altura 1.73, fórmula peso / (altura * altura), imprima.
*/
package main

import "fmt"

func main() {
	// float32 ocupa 4 bytes, metade de float64, e é suficiente para este cálculo.
	var peso float32 = 80
	var altura float32 = 1.73
	// Calcula o IMC dividindo o peso pelo quadrado da altura.
	imc := peso / (altura * altura)
	// Exibe o resultado.
	fmt.Println("O IMC é:", imc)
}
