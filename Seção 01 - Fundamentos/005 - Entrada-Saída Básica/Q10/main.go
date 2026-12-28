/*
Leia um valor inicial de energia e um valor captado. Atualize a energia com +=, depois subtraia 3 unidades com -=. Imprima a energia final e se ela alcança a reserva 10.
*/

package main

import "fmt"

func main() {
	var energiaInicial int
	var energiaCaptada int

	fmt.Print("Digite o valor inicial de energia: ")
	fmt.Scanln(&energiaInicial)

	fmt.Print("Digite o valor captado de energia: ")
	fmt.Scanln(&energiaCaptada)

	// Atualizando a energia com +=
	energiaInicial += energiaCaptada

	// Subtraindo 3 unidades com -=
	energiaInicial -= 3

	// Verificando se a energia final alcança a reserva 10
	alcançaReserva := energiaInicial >= 10

	fmt.Printf("Energia final: %d\n", energiaInicial)
	fmt.Printf("Alcança a reserva 10: %t\n", alcançaReserva)
}
