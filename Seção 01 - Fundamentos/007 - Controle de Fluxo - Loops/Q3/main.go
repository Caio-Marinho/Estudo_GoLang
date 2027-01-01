package main

/*
Uma reserva começa com 11 unidades. Use for somente com condição para imprimir o valor e retirar 4 unidades por iteração usando -= até a condição ficar falsa.
*/

import "fmt"

func main() {
	reserva := 11

	// A condição é testada antes de cada iteração.
	for reserva > 0 {
		fmt.Printf("Reserva: %d\n", reserva)
		reserva -= 4
	}

	fmt.Println("Reserva esgotada")
}
