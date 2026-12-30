package main

import "fmt"

func main() {
	// A diferença existe apenas durante o switch.
	switch diferenca := 14 - 10; {
	case diferenca < 0:
		fmt.Println("Faltam", -diferenca)
	case diferenca == 0:
		fmt.Println("Pedido completo")
	default:
		fmt.Println("Sobram", diferenca)
	}
}
