/*
Questão 1: uma loja vende 3 itens a 25 cada e dá 10% de desconto no total. Calcule e imprima o valor final.
*/

package main

import "fmt"

func main() {
	// Guarda a quantidade, o preço unitário e a taxa de desconto.
	var totalItens float64 = 3
	var valorItem float64 = 25
	var desconto float64 = 0.1
	// Calcula o total antes e depois do desconto.
	var totalPagoBruto float64 = totalItens * valorItem
	valorFinal := totalPagoBruto - (totalPagoBruto * desconto)

	// Mostra o valor final da compra.
	fmt.Println("O valor final é:", valorFinal)
}
