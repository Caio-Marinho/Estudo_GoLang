/*
Converta 100 graus Celsius para Fahrenheit com a fórmula F = C * 9 / 5 + 32, considerando os tipos numéricos.
*/

package main

import "fmt"

func main() {
	celsius := 100.0
	fahrenheit := celsius*9/5 + 32
	fmt.Println("Temperatura em Fahrenheit:", fahrenheit)
}
