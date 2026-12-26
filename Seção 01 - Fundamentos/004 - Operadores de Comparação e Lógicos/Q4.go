/*
Um aquário de pesquisa precisa de 24 litros. Calcule a água produzida por 3 bombas que fornecem 8 litros cada; imprima se o volume é igual à necessidade e se é maior que 20.
*/

package main

import "fmt"

func main() {
	var necessidade float64 = 24
	var bomba1 float64 = 8
	var bomba2 float64 = 8
	var bomba3 float64 = 8

	var volumeTotal float64 = bomba1 + bomba2 + bomba3 // calcula o volume total de água produzido pelas bombas
	var atingiuNecessidade bool = volumeTotal == necessidade // compara o volume total com a necessidade
	var maiorQue20 bool = volumeTotal > 20 // compara o volume total com 20

	fmt.Println("Volume total de água produzido:", volumeTotal) // Saida: 24
	fmt.Println("Atingiu a necessidade de 24 litros?", atingiuNecessidade) // saida: true
	fmt.Println("É maior que 20 litros?", maiorQue20) // saida: true
}