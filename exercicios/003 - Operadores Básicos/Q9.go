/*
Um produto custa 200 e tem 15% de desconto. Calcule o desconto e o preço final e imprima.
*/

package main

import "fmt"

func main() {
	precoOriginal := 200.0
	taxaDesconto := 0.15
	valorDesconto := precoOriginal * taxaDesconto
	precoFinal := precoOriginal - valorDesconto

	fmt.Println("Desconto:", valorDesconto)
	fmt.Println("Preço final:", precoFinal)
}
