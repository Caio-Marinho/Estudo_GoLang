/*
Uma bateria solar recebe 15 pontos por painel e alimenta um farol que consome 11. Use += e -= em uma variável de energia para dois ciclos. Imprima a energia restante e se ela ainda é maior que 10.
*/

package main

import "fmt"

func main() {
	var energia float64 // energia inicial é 0 portanto não precisa ser inicializada explicitamente
	const pontosPorPainel float64 = 15 // define a quantidade de energia fornecida por cada painel solar
	const consumoFarol float64 = 11 // define a quantidade de energia consumida pelo farol

	energia += pontosPorPainel // adiciona 15 à energia
	energia -= consumoFarol // subtrai 11 da energia
	energia += pontosPorPainel // adiciona mais 15 à energia
	energia -= consumoFarol // subtrai mais 11 da energia

	var maiorQue10 bool = energia > 10 // compara a energia restante com 10

	fmt.Println("Energia restante:", energia) // Saida: 8
	fmt.Println("É maior que 10?", maiorQue10) // saida: false
}