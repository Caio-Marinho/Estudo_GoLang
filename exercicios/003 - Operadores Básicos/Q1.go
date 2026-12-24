/*
Questão 1: uma loja vende 3 itens a 25 cada e dá 10% de desconto no total. Calcule e imprima o valor final.
*/

package main

import "fmt"

func main() {
	var totalItens float64 = 3
	var valorItem float64 = 25
	var desconto float64 = 0.1
	var totalPagoBruto float64 = totalItens * valorItem
	valorFinal := totalPagoBruto - (totalPagoBruto * desconto)

	fmt.Println("O valor final é:", valorFinal)
}
