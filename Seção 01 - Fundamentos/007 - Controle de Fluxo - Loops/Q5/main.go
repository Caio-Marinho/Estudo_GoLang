package main

/*
Registre os turnos de 1 a 8, mas pule os turnos 3 e 7 com continue. Imprima os números dos outros turnos.
*/

import "fmt"

func main() {
	for turno := 1; turno <= 8; turno++ {
		if turno == 3 || turno == 7 {
			// Continue pula o restante da iteração atual.
			continue
		}

		fmt.Printf("Turno: %d\n", turno)
	}
}
