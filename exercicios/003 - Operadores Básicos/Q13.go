/*
IMC com peso 80 e altura 1.73, fórmula peso / (altura * altura), imprima.
*/
package main

import "fmt"

func main() {
	var peso float32 = 80
	var altura float32 = 1.73
	imc := peso / (altura * altura)
	fmt.Println("O IMC é:", imc)
}
