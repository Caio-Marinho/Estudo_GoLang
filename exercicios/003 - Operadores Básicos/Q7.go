/*
média de três notas 8, 7 e 9 usando float, imprima a média.
*/

package main

import "fmt"

func main() {
	var nota1 float64 = 8
	var nota2 float64 = 7
	var nota3 float64 = 9
	var media float64 = (nota1 + nota2 + nota3) / 3

	fmt.Println("A média das notas é:", media)
}
