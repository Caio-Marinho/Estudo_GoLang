package main

/*
Uma torre mede dois níveis, cada um com três sensores. Use loops aninhados e fmt.Printf para imprimir o nível, o sensor e o valor calculado `nível + sensor`.
*/

import "fmt"

func main() {
	for nivel := 1; nivel <= 2; nivel++ {
		for sensor := 1; sensor <= 3; sensor++ {
			valor := nivel + sensor
			fmt.Printf("Nível: %d, Sensor: %d, Valor: %d\n", nivel, sensor, valor)
		}
	}
}
