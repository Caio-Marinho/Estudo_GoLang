package main

import "fmt"

func main() {
	var equipe string
	var caixaA, caixaB int
	var alarmeAtivo bool
	fmt.Print("Equipe, duas caixas e alarme (true/false): ")
	fmt.Scanln(&equipe, &caixaA, &caixaB, &alarmeAtivo)

	// Soma os suprimentos e escolhe um status pela prioridade das condições.
	total := caixaA + caixaB
	status := ""
	if alarmeAtivo {
		status = "Alarme"
	} else if total >= 24 {
		status = "Partida liberada"
	} else {
		status = "Completar suprimentos"
	}
	fmt.Printf("Equipe %s; suprimentos %d (%T); alarme %t; status %s\n", equipe, total, total, alarmeAtivo, status)
	switch status {
	case "Alarme":
		fmt.Println("Suspender a partida")
	case "Partida liberada":
		fmt.Println("Rota autorizada")
	default:
		fmt.Println("Reabastecer antes de sair")
	}
}
