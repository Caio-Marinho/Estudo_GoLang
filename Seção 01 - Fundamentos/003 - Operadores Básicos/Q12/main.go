/*
distância de 240 km em 3 horas, velocidade média com float, imprima.
*/

package main

import "fmt"

func main() {
	// Guarda a distância percorrida e o tempo gasto.
	var distancia float64 = 240
	var tempo float64 = 3.0
	// Calcula a velocidade média dividindo distância pelo tempo.
	var velocidade float64 = distancia / tempo
	// Exibe o resultado com a unidade.
	fmt.Println("A velocidade média é:", velocidade, "km/h")
}
