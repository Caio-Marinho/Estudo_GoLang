/*
No estúdio de gravação, o microfone fica em mudo quando a variável audioLiberado é falsa. Use ! para obter podeGravar, imprima os dois estados e explique com um comentário a relação entre eles.
*/

package main

import "fmt"

func main() {
	var audioLiberado bool = false // define se o áudio está liberado
	var podeGravar bool = !audioLiberado // inverte o estado de audioLiberado para determinar se pode gravar

	fmt.Println("Áudio liberado?", audioLiberado) // saida: false
	fmt.Println("Pode gravar?", podeGravar) // saida: true

	// Quando audioLiberado é falso, significa que o microfone está em mudo, portanto podeGravar é verdadeiro.
}