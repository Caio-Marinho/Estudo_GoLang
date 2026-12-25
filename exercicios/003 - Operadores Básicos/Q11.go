/*
Quantas caixas cheias de 6 cabem em 50 itens e quantos sobram? Use divisão e módulo e imprima os dois valores.
*/

package main

import "fmt"

func main() {
	// Guarda o total de itens e a capacidade de cada caixa.
	itensPorCaixa := 6
	totalItens := 50
	// Usa divisão para contar caixas cheias e módulo para contar a sobra.
	caixasCheias := totalItens / itensPorCaixa
	itensRestantes := totalItens % itensPorCaixa

	// Exibe a quantidade de caixas e itens restantes.
	fmt.Println("Caixas cheias:", caixasCheias)
	fmt.Println("Itens restantes:", itensRestantes)
}
