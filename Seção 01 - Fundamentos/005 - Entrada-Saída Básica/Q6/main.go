/*
Leia um identificador de sensor e uma temperatura decimal. Imprima o identificador, a temperatura com duas casas e se a temperatura está abaixo de 20.0; inclua um comentário explicando a comparação.
*/

package main

import "fmt"

func main() {
	var identificador string
	var temperatura float64

	fmt.Print("Digite o identificador do sensor: ")
	fmt.Scanln(&identificador)

	fmt.Print("Digite a temperatura: ")
	fmt.Scanln(&temperatura)

	// Comparando se a temperatura está abaixo de 20.0
	temperaturaAbaixoDe20 := temperatura < 20.0

	fmt.Printf("Identificador do sensor: %s\n", identificador)
	fmt.Printf("Temperatura: %.2f\n", temperatura)
	fmt.Printf("Temperatura abaixo de 20.0: %t\n", temperaturaAbaixoDe20)
}
