/*
troco de uma compra de 37 pago com 50, depois divida o troco igualmente entre 2 pessoas com float, imprima troco e parte de cada um.
*/

package main

import "fmt"

func main() {
	var valorCompra float64 = 37
	var valorPago float64 = 50
	var troco float64 = valorPago - valorCompra
	var parteCadaUm float64 = troco / 2
	fmt.Println("Troco:", troco)
	fmt.Println("Parte de cada um:", parteCadaUm)
}
