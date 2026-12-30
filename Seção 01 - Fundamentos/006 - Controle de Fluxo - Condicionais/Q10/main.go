package main

import "fmt"

func main() {
	// Classifica a carga e depois traduz o status com switch.
	carga := 27
	status := ""
	if carga < 25 {
		status = "abaixo do limite"
	} else if carga == 25 {
		status = "no limite"
	} else {
		status = "acima do limite"
	}
	fmt.Printf("Carga: %d kg; Status: %s\n", carga, status)
	switch status {
	case "abaixo do limite", "no limite":
		fmt.Println("Carga aceita")
	default:
		fmt.Println("Reduzir carga")
	}
}
