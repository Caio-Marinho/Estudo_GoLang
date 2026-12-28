/*
Leia um valor inteiro de segundos. Calcule minutos completos e segundos restantes usando / e %, verifique com == se o resto é zero e imprima os três resultados formatados.
*/

package main

import "fmt"

func main() {
	var segundos int

	fmt.Print("Digite o valor em segundos: ")
	fmt.Scanln(&segundos)

	// Calculando minutos completos e segundos restantes
	minutos := segundos / 60
	segundosRestantes := segundos % 60

	// Verificando se o resto é zero
	restoZero := segundosRestantes == 0

	fmt.Printf("Minutos completos: %d\n", minutos)
	fmt.Printf("Segundos restantes: %d\n", segundosRestantes)
	fmt.Printf("Resto é zero: %t\n", restoZero)
}
