package main

import "fmt"

func main() {
	// Combina a comparação e o estado da comporta.
	sirene := 32
	comportaAberta := true
	precisaEvacuar := sirene >= 30 && comportaAberta
	fmt.Printf("Condição: %t\n", precisaEvacuar)
	if precisaEvacuar {
		fmt.Println("Evacuar")
	} else {
		fmt.Println("Manter observação")
	}
}
