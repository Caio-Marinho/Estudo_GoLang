/*
Quantas caixas cheias de 6 cabem em 50 itens e quantos sobram? Use divisão e módulo e imprima os dois valores.
*/

package main

import "fmt"

func main() {
	itensPorCaixa := 6
	totalItens := 50
	caixasCheias := totalItens / itensPorCaixa
	itensRestantes := totalItens % itensPorCaixa

	fmt.Println("Caixas cheias:", caixasCheias)
	fmt.Println("Itens restantes:", itensRestantes)
}
