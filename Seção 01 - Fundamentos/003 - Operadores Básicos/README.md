# Go - Seção 1: Fundamentos

## Tópico 3: Operadores Básicos

### PONTO 1 - OPERADORES ARITMÉTICOS

`+` soma, `-` subtrai e `*` multiplica números. O resultado pode ser guardado em variável e impresso com `fmt.Println`.

**Exemplo:**

```go
a := 10
b := 3
result := a + b
fmt.Println(result) // 13
```

#### FIXAÇÃO 1.1 - JÁ RESPONDIDA

**Instruções:** some 7 e 5, guarde em `result` e imprima.

**Resposta:**

```go
package main

import "fmt"

func main() {
    result := 7 + 5
    fmt.Println(result) // 12
}
```

#### FIXAÇÃO 1.2 - JÁ RESPONDIDA

**Instruções:** multiplique `price` 20 por `quantity` 3 e imprima o total.

**Resposta:**

```go
package main

import "fmt"

func main() {
    price := 20
    quantity := 3
    total := price * quantity
    fmt.Println(total) // 60
}
```

### PONTO 2 - OPERADOR DE DIVISÃO

`/` divide o valor da esquerda pelo da direita. Com inteiros, Go trunca a parte decimal: `10 / 3` vale 3. Com `float`, mantém as casas decimais: `10.0 / 3.0` vale aproximadamente 3.333.

**Exemplo:**

```go
result := 10 / 3
fmt.Println(result) // 3
```

#### FIXAÇÃO 2.1 - JÁ RESPONDIDA

**Instruções:** divida 20 por 4 com inteiros e imprima.

**Resposta:**

```go
package main

import "fmt"

func main() {
    result := 20 / 4
    fmt.Println(result) // 5
}
```

#### FIXAÇÃO 2.2 - JÁ RESPONDIDA

**Instruções:** divida 10.0 por 4.0 e imprima com decimal.

**Resposta:**

```go
package main

import "fmt"

func main() {
    result := 10.0 / 4.0
    fmt.Println(result) // 2.5
}
```

### PONTO 3 - O OPERADOR MÓDULO

`%` devolve o resto da divisão inteira. Serve, por exemplo, para saber se um número é par: `n % 2 == 0`.

**Exemplo:**

```go
result := 10 % 3
fmt.Println(result) // 1
```

#### FIXAÇÃO 3.1 - JÁ RESPONDIDA

**Instruções:** calcule o resto de 17 dividido por 5.

**Resposta:**

```go
package main

import "fmt"

func main() {
    result := 17 % 5
    fmt.Println(result) // 2
}
```

### PONTO 4 - OPERADOR DE ATRIBUIÇÃO

`:=` declara a variável e infere o tipo. Depois, `=` troca o valor de uma variável já declarada.

**Exemplo:**

```go
x := 10
x = 20
fmt.Println(x) // 20
```

#### FIXAÇÃO 4.1 - JÁ RESPONDIDA

**Instruções:** declare `score` com 50, troque para 80 e imprima.

**Resposta:**

```go
package main

import "fmt"

func main() {
    score := 50
    score = 80
    fmt.Println(score) // 80
}
```

### PONTO 5 - OPERADORES DE ATRIBUIÇÃO COMPOSTA

`+=`, `-=`, `*=`, `/=` e `%=` fazem a operação e guardam o resultado na própria variável. `x += 5` é o mesmo que `x = x + 5`.

**Exemplo:**

```go
x := 10
x += 5
fmt.Println(x) // 15
```

#### FIXAÇÃO 5.1 - JÁ RESPONDIDA

**Instruções:** comece com `balance` 100, some 50 com `+=`, tire 30 com `-=` e imprima.

**Resposta:**

```go
package main

import "fmt"

func main() {
    balance := 100
    balance += 50
    balance -= 30
    fmt.Println(balance) // 120
}
```

### PONTO 6 - INCREMENTO E DECREMENTO

`x++` soma 1 e `x--` tira 1. Em Go, são instruções e não podem ser usadas dentro de outra expressão ou atribuição.

**Exemplo:**

```go
x := 5
x++
fmt.Println(x) // 6
```

#### FIXAÇÃO 6.1 - JÁ RESPONDIDA

**Instruções:** `counter` começa em 0; incremente duas vezes, decremente uma vez e imprima.

**Resposta:**

```go
package main

import "fmt"

func main() {
    counter := 0
    counter++
    counter++
    counter--
    fmt.Println(counter) // 1
}
```

### PONTO 7 - RECAPITULAÇÃO - CÁLCULOS

Revisão dos operadores aritméticos, divisão, módulo, atribuição, atribuição composta, incremento e decremento, respeitando a ordem das operações e os parênteses.

**Exemplo:**

```go
result := (2 + 3) * 4
fmt.Println(result) // 20
```

#### DESAFIO ÚNICO DO TÓPICO

Sem exemplo montado, só as instruções. Monte tudo do zero, pensando na ordem e nos tipos.

1. Uma loja vende 3 itens a 25 cada e dá 10% de desconto no total. Calcule e imprima o valor final. Veja a solução em [Q1/main.go](Q1/main.go).
   **Saída esperada / observação:** O valor final é: 67.5.
2. Divida 100 reais igualmente entre 3 pessoas usando `float` e imprima quanto cada uma recebe como número inteiro; depois, calcule com módulo o resto inteiro de 100 por 3 e imprima. Veja a solução em [Q2/main.go](Q2/main.go).
   **Saída esperada / observação:** Cada pessoa recebe: 33; resto inteiro da divisão: 1. A parte por pessoa é truncada para inteiro na impressão.
3. Comece com `pontos` 10, some 5 com atribuição composta, multiplique por 2 com atribuição composta, tire 4 e imprima. Veja a solução em [Q3/main.go](Q3/main.go).
   **Saída esperada / observação:** Valor final de pontos: 26.
4. Comece com `vidas` 3, decremente uma vez, incremente duas vezes e imprima. Explique em um comentário por que o resultado é esse. Veja a solução em [Q4/main.go](Q4/main.go).
   **Saída esperada / observação:** Valor final de vidas: 4.
5. Calcule `(8 + 2) * 3 - 10 / 2` e imprima, pensando na ordem em que Go resolve as operações e em como os parênteses mudam o resultado. Veja a solução em [Q5/main.go](Q5/main.go).
   **Saída esperada / observação:** Resultado: 25.
6. Calcule a área de um retângulo com base 12 e altura 7, além do perímetro do mesmo retângulo, e imprima os dois. Veja a solução em [Q6/main.go](Q6/main.go).
   **Saída esperada / observação:** Área: 84; perímetro: 38.
7. Calcule a média das notas 8, 7 e 9 usando `float` e imprima a média. Veja a solução em [Q7/main.go](Q7/main.go).
   **Saída esperada / observação:** A média das notas é: 8.
8. Converta 100 graus Celsius para Fahrenheit com a fórmula `F = C * 9 / 5 + 32`, considerando os tipos numéricos, e imprima. Veja a solução em [Q8/main.go](Q8/main.go).
   **Saída esperada / observação:** Temperatura em Fahrenheit: 212.
9. Um produto custa 200 e tem 15% de desconto. Calcule o desconto e o preço final e imprima. Veja a solução em [Q9/main.go](Q9/main.go).
   **Saída esperada / observação:** Desconto: 30; preço final: 170.
10. Comece com salário de 3000, aplique aumento de 10% usando atribuição composta, depois tire 200 de imposto e imprima. Veja a solução em [Q10/main.go](Q10/main.go).
   **Saída esperada / observação:** Salário após aumento e imposto: 3100.
11. Calcule quantas caixas cheias de 6 cabem em 50 itens e quantos itens sobram, usando divisão e módulo, e imprima os dois valores. Veja a solução em [Q11/main.go](Q11/main.go).
   **Saída esperada / observação:** Caixas cheias: 8; itens restantes: 2.
12. Calcule a velocidade média de uma distância de 240 km percorrida em 3 horas usando `float` e imprima. Veja a solução em [Q12/main.go](Q12/main.go).
   **Saída esperada / observação:** A velocidade média é: 80 km/h.
13. Calcule o IMC com peso 80 e altura 1.73 usando a fórmula `peso / (altura * altura)` e imprima. Veja a solução em [Q13/main.go](Q13/main.go).
   **Saída esperada / observação:** O IMC é: 26.729927 (aproximadamente; o cálculo usa float32).
14. Calcule os juros simples de 1000 a 5% ao mês por 4 meses usando a fórmula `capital * taxa * tempo`; imprima os juros e o total. Veja a solução em [Q14/main.go](Q14/main.go).
   **Saída esperada / observação:** Juros: 200; total: 1200.
15. Calcule o troco de uma compra de 37 paga com 50. Depois, divida o troco igualmente entre 2 pessoas usando `float` e imprima o troco e a parte de cada pessoa. Veja a solução em [Q15/main.go](Q15/main.go).
   **Saída esperada / observação:** Troco: 13; parte de cada pessoa: 6.5.

## Observação sobre execução dos arquivos

Cada exercício é um programa independente, então execute um por vez. A partir da pasta do tópico, use `go run ./nome-da-questao/main.go`; também pode entrar na pasta da questão e executar `go run main.go`. Também é possível executar o arquivo pelo botão Run do editor.

## Referências

- [Arithmetic Operators — Coddy](https://coddy.tech/learn/go/fundamentals/arithmetic_operators)
- [Division Operator — Coddy](https://coddy.tech/learn/go/fundamentals/division_operator)
- [The Modulo Operator — Coddy](https://coddy.tech/learn/go/fundamentals/the_modulo_operator)
- [Assignment Operator — Coddy](https://coddy.tech/learn/go/fundamentals/assignment_operator)
- [Augmented Assignment Operators — Coddy](https://coddy.tech/learn/go/fundamentals/augmented_assignment_operators)
- [Increment and Decrement — Coddy](https://coddy.tech/learn/go/fundamentals/increment_and_decrement)
- [Recap - Calculations — Coddy](https://coddy.tech/learn/go/fundamentals/recap__calculations)
