package main

import "fmt"

func main() {
	// Calcula a reserva com os valores e classifica o resultado.
	nivelPrioridade := 2
	estoque := 17
	recebidos := 6
	consumo := 4
	reserva := estoque + recebidos - consumo
	situacao := ""
	if reserva < 10 {
		situacao = "Crítica"
	} else if reserva < 20 {
		situacao = "Atenção"
	} else {
		situacao = "Normal"
	}
	fmt.Printf("Reserva: %d; Prioridade: %d; Situação: %s\n", reserva, nivelPrioridade, situacao)
	switch situacao {
	case "Crítica":
		fmt.Println("Interromper despacho")
	case "Atenção":
		fmt.Println("Repor em breve")
	default:
		fmt.Println("Estoque adequado")
	}
}
