package main

/*
Uma boia faz três checagens. Use um loop para imprimir “Checagem 1”, “Checagem 2” e “Checagem 3” em linhas separadas; depois imprima “Boia pronta”.
*/

import "fmt"

func main() {
	// O contador varia de 1 a 3, incluindo o último valor.
	for i := 1; i <= 3; i++ {
		fmt.Printf("Checagem %d\n", i)
	}

	// Esta mensagem aparece depois que todas as checagens terminam.
	fmt.Println("Boia pronta")
}
