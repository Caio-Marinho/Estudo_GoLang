/*
Uma impressora de mapas tem 29 folhas e cada pacote comporta 6. Calcule pacotes completos com divisão inteira e sobras com %. Imprima se restou alguma folha usando != 0.
*/

package main

import "fmt"

func main() {
	const folhas int = 29
	const folhasPorPacote int = 6

	var pacotesCompletos int = folhas / folhasPorPacote // calcula pacotes completos com divisão inteira
	var sobras int = folhas % folhasPorPacote // calcula sobras com %

	var restouFolhas bool = sobras != 0 // compara se restou alguma folha

	fmt.Println("Pacotes completos:", pacotesCompletos) // Saida: 4
	fmt.Println("Sobras de folhas:", sobras) // saida: 5
	fmt.Println("Restou alguma folha?", restouFolhas) // saida: true
}