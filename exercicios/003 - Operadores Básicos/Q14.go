/*
Juros simples de 1000 a 5% ao mês por 4 meses, usando capital * taxa * tempo. Imprima os juros e o total.
*/

package main

import "fmt"

func main() {
	capital := 1000.0
	taxaMensal := 0.05
	tempoMeses := 4.0
	juros := capital * taxaMensal * tempoMeses
	total := capital + juros

	fmt.Println("Juros:", juros)
	fmt.Println("Total:", total)
}
