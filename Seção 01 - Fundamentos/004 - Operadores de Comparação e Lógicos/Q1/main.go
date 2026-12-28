/*
No observatório, registre em variáveis string os nomes de duas constelações observadas. Some as horas de observação de dois turnos e imprima se o total atingiu a meta de 5 horas; acrescente um comentário que identifique a meta.
*/

package main

import "fmt"

func main(){
	var constelacao1 string = "Orion"
	var constelacao2 string = "Cassiopeia"
	var turno1 int = 2
	var turno2 int = 3
	var atingiu5 bool = (turno1 + turno2) >= 5 // resolve-se primeiro a soma dos turnos e depois compara com 5

	fmt.Println("Constelações observadas:", constelacao1, "e", constelacao2)
	fmt.Println("Total de horas de observação:", turno1+turno2)
	fmt.Println("Atingiu a meta de 5 horas?", atingiu5)
}