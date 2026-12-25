/*
Instruções: sem olhar os exemplos acima, monte o programa do zero que cadastre um aluno de um curso e mostre a ficha: nome do curso como constante, nome do aluno, idade, altura, se está aprendendo e uma observação que começa vazia e depois ganha texto. Declare uma variável sem inicializar para mostrar o valor zero antes de preencher, use camelCase em tudo e imprima cada informação em sua linha, na ordem da ficha. Pense no que é constante e no que muda, no que declarar com var e com :=, e em que momento imprimir o valor zero para ele aparecer. Saída esperada em 7 linhas, contando a linha do valor zero.
*/

package main

import "fmt"

func main() {
	// Guarda os dados do aluno e deixa a observação começar vazia.
	const nomeCurso string = "Go"
	nomeAluno := "João"
	idade := 25
	altura := 1.75
	aprendendo := true
	var observacao string

	// Mostra os dados e o valor zero da observação.
	fmt.Println(nomeCurso)
	fmt.Println(nomeAluno)
	fmt.Println(idade)
	fmt.Println(altura)
	fmt.Println(aprendendo)
	fmt.Println(observacao)

	// Preenche a observação e mostra o novo valor.
	observacao = "Aluno dedicado e interessado."

	fmt.Println(observacao)
}
