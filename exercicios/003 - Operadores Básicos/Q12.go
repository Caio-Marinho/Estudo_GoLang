/*
distância de 240 km em 3 horas, velocidade média com float, imprima.
*/

package main

import "fmt"

func main() {
	var distancia float64 = 240
	var tempo float64 = 3.0
	var velocidade float64 = distancia / tempo
	fmt.Println("A velocidade média é:", velocidade, "km/h")
}
