/*
troco de uma compra de 37 pago com 50, depois divida o troco igualmente entre 2 pessoas com float, imprima troco e parte de cada um.
*/

package main

import "fmt"

func main() {
	// Guarda o preço da compra e o valor pago.
	var valorCompra float64 = 37
	var valorPago float64 = 50
	// Calcula o troco e divide em partes iguais.
	var troco float64 = valorPago - valorCompra
	var parteCadaUm float64 = troco / 2
	// Exibe o troco e a parte de cada pessoa.
	fmt.Println("Troco:", troco)
	fmt.Println("Parte de cada um:", parteCadaUm)
}
