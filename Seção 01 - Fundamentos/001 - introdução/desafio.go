/*Instruções: sem olhar os exemplos anteriores, monte o programa do zero que apresente você para a turma: comente no topo o que o programa faz, imprima uma saudação com seu nome, depois sua cidade e por fim uma frase dizendo o que você quer aprender em Go. Pense na ordem das linhas, no que é texto e no que precisa de aspas, e confira maiúsculas e minúsculas antes de rodar. Saída esperada em 3 linhas, uma informação por linha.*/

// criação do pacote principal
package main

// importação do pacote fmt para impressão na tela
import "fmt"

// função main, principal função do codigo
func main() {
	fmt.Println("Olá, meu nome é", "Caio") // imprime o nome
	fmt.Println("Eu moro em", "Recife")    // imprime a cidade
	fmt.Println("Quero aprender Go!")      // imprime o que quer aprender
}
