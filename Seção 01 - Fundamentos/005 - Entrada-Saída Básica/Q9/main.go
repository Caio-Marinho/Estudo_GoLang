/*
Crie variáveis para o nome de uma rota, o número de paradas e o estado de autorização. Imprima os valores com %v e seus tipos com %T, em linhas separadas.
*/

package main

import "fmt"

func main() {
	var nomeRota string = "Rota 66"
	var numeroParadas int = 5
	var autorizado bool = true

	// Mostrando os valores e os tipos das variáveis.

	fmt.Printf("Valor de nomeRota: %v\n", nomeRota)
	fmt.Printf("Tipo de nomeRota: %T\n", nomeRota)

	fmt.Printf("Valor de numeroParadas: %v\n", numeroParadas)
	fmt.Printf("Tipo de numeroParadas: %T\n", numeroParadas)

	fmt.Printf("Valor de autorizado: %v\n", autorizado)
	fmt.Printf("Tipo de autorizado: %T\n", autorizado)
}
