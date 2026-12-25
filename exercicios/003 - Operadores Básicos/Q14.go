/*
Juros simples de 1000 a 5% ao mês por 4 meses, usando capital * taxa * tempo. Imprima os juros e o total.
*/

package main

import "fmt"

func main() {
	// Guarda o capital inicial, a taxa mensal e o tempo.
	capital := 1000.0
	taxaMensal := 0.05
	tempoMeses := 4.0
	// Calcula os juros simples e soma ao capital para obter o total.
	juros := capital * taxaMensal * tempoMeses
	total := capital + juros

	// Exibe os juros e o total acumulado.
	fmt.Println("Juros:", juros)
	fmt.Println("Total:", total)
}
