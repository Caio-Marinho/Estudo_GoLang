/*
Um produto custa 200 e tem 15% de desconto. Calcule o desconto e o preço final e imprima.
*/

package main

import "fmt"

func main() {
	// Guarda o preço original e a taxa de desconto.
	precoOriginal := 200.0
	taxaDesconto := 0.15
	// Calcula o desconto e subtrai do preço original.
	valorDesconto := precoOriginal * taxaDesconto
	precoFinal := precoOriginal - valorDesconto

	// Exibe o desconto e o preço com desconto.
	fmt.Println("Desconto:", valorDesconto)
	fmt.Println("Preço final:", precoFinal)
}
