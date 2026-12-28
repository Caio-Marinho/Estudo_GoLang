/*
Um contador de amostras começa em 6. Use -- uma vez para representar uma amostra descartada, some 2 novas amostras com += e imprima se o total supera a meta de 7.
*/

package main

import "fmt"

func main() {
	var amostras int = 6 // define o número inicial de amostras
	amostras-- // descarta uma amostra
	amostras += 2 // adiciona duas novas amostras

	var atingiuMeta bool = amostras > 7 // verifica se o total de amostras supera a meta de 7

	fmt.Println("Total de amostras:", amostras) // Saida: 7
	fmt.Println("Atingiu a meta de 7?", atingiuMeta) // saida: false
}