package main

import "fmt"

func main() {
	var codigo string
	var amostras int
	fmt.Print("Código e amostras: ")
	fmt.Scanln(&codigo, &amostras)

	// A comparação decide qual confirmação será exibida.
	if amostras >= 5 {
		fmt.Printf("Estação %s: alerta confirmado\n", codigo)
	} else {
		fmt.Printf("Estação %s: aguardar amostras\n", codigo)
	}
}
