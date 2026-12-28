# Go - Seção 1: Fundamentos

## Tópico 2: Variáveis e Tipos de Dados Básicos

### PONTO 1 - VARIÁVEL

Variável guarda valor com nome. Declare com var nome tipo = valor.

```go
package main

import "fmt"

func main() {
    var name string = ""
    var age int = 0
    fmt.Println(name)
    fmt.Println(age)
}
```

#### DESAFIO

**Instruções:** name valendo "Gopher" e age valendo 5.

**Dica:** troque os valores depois do =.

#### FIXAÇÃO 1.1

**Instruções:** name valendo "Caio" e age valendo 26.

**Dica:** string entre aspas, int sem aspas.

```go
package main

import "fmt"

func main() {
    var name string = ""
    var age int = 0
    fmt.Println(name)
    fmt.Println(age)
}
```

### PONTO 2 - INFERÊNCIA COM :=

Com := o Go descobre o tipo pelo valor.

```go
package main

import "fmt"

func main() {
    var language string = ""
    var version float64 = 0
    fmt.Println(language)
    fmt.Println(version)
}
```

#### DESAFIO

**Instruções:** troque var por :=, language "Go" e version 1.18.

**Dica:** nome := valor, sem escrever o tipo.

#### FIXAÇÃO 2.1

**Instruções:** declare city com := valendo "Recife" e imprima.

**Dica:** city := "Recife"

```go
package main

import "fmt"

func main() {
    // TODO: declare city com :=
    fmt.Println(city)
}
```

### PONTO 3 - INTEIROS (INT)

int guarda números inteiros.

```go
package main

import "fmt"

func main() {
    age := 0
    year := 0
    temperature := 0
    fmt.Println(age)
    fmt.Println(year)
    fmt.Println(temperature)
}
```

#### DESAFIO

**Instruções:** age 25, year 2023, temperature -5.

**Dica:** troque os zeros pelos valores pedidos.

#### FIXAÇÃO 3.1

**Instruções:** age 26, year 2026, temperature 30.

**Dica:** mesmo modelo, só os valores mudam.

```go
package main

import "fmt"

func main() {
    age := 0
    year := 0
    temperature := 0
    fmt.Println(age)
    fmt.Println(year)
    fmt.Println(temperature)
}
```

### PONTO 4 - PONTO FLUTUANTE

float64 guarda números com decimais.

```go
package main

import "fmt"

func main() {
    pi := 3.14159
    temperature := 72.5
    height := ?
    fmt.Println(pi)
    fmt.Println(temperature)
    fmt.Println(?)
}
```

#### DESAFIO

**Instruções:** height valendo 5.9 e complete a impressão dela.

**Dica:** troque os ? por 5.9 e height.

#### FIXAÇÃO 4.1

**Instruções:** weight valendo 70.5 e imprima weight.

**Dica:** decimal usa ponto, não vírgula.

```go
package main

import "fmt"

func main() {
    weight := ?
    fmt.Println(?)
}
```

### PONTO 5 - BOOLEANOS

bool guarda true ou false.

```go
package main

import "fmt"

func main() {
    likesGo := true
    firstProgram := false
    // TODO: isLearning e isExpert
    fmt.Println(likesGo)
    fmt.Println(firstProgram)
}
```

#### DESAFIO

**Instruções:** crie isLearning true e isExpert false e imprima.

**Dica:** declare com := e imprima com Println.

#### FIXAÇÃO 5.1

**Instruções:** crie isStudent true e hasJob false e imprima.

**Dica:** true e false sem aspas.

```go
package main

import "fmt"

func main() {
    // TODO: declare e imprima
}
```

### PONTO 6 - STRINGS

String é texto entre aspas duplas, guardado em variável e impresso com Println.

```go
package main

import "fmt"

func main() {
    firstName := ""
    lastName := ""
    greeting := ""
    fmt.Println(firstName)
    fmt.Println(lastName)
    fmt.Println(greeting)
}
```

#### DESAFIO

**Instruções:** firstName "Alex", lastName "Smith", greeting "Hello, my name is", cada um em sua linha.

**Dica:** preencha as três strings vazias.

#### FIXAÇÃO 6.1

**Instruções:** firstName "Caio", lastName "Marinho", greeting "Hello, my name is".

**Dica:** mesmo modelo, só os textos mudam.

```go
package main

import "fmt"

func main() {
    firstName := ""
    lastName := ""
    greeting := ""
    fmt.Println(firstName)
    fmt.Println(lastName)
    fmt.Println(greeting)
}
```

#### FIXAÇÃO 6.2

**Instruções:** troque greeting de "Hello" para "Hello, Go!" e imprima.

**Dica:** atribua o novo valor antes do Println.

```go
package main

import "fmt"

func main() {
    greeting := "Hello"
    // TODO: troque o valor
    fmt.Println(greeting)
}
```

### FIXAÇÃO EXTRA - NÃO TEM NA PLATAFORMA

#### FIXAÇÃO 1.2

**Instruções:** var city string valendo "Recife" e var year int valendo 2026, imprima os dois.

**Dica:** mesmo modelo do ponto 1, só mudam nome e valor.

```go
package main

import "fmt"

func main() {
    var city string = ""
    var year int = 0
    fmt.Println(city)
    fmt.Println(year)
}
```

#### FIXAÇÃO 2.2

**Instruções:** declare course com := valendo "Go" e level com := valendo 1, imprima os dois.

**Dica:** := descobre string e int pelo valor.

```go
package main

import "fmt"

func main() {
    // TODO: declare course e level com :=
    fmt.Println(course)
    fmt.Println(level)
}
```

#### FIXAÇÃO 3.2

**Instruções:** points 100, lives 3, temperature -2, imprima os três.

**Dica:** troque os zeros.

```go
package main

import "fmt"

func main() {
    points := 0
    lives := 0
    temperature := 0
    fmt.Println(points)
    fmt.Println(lives)
    fmt.Println(temperature)
}
```

#### FIXAÇÃO 4.2

**Instruções:** price valendo 19.99 e imprima price.

**Dica:** decimal com ponto.

```go
package main

import "fmt"

func main() {
    price := ?
    fmt.Println(?)
}
```

#### FIXAÇÃO 5.2

**Instruções:** isOnline true e isAdmin false, imprima os dois.

**Dica:** bool sem aspas.

```go
package main

import "fmt"

func main() {
    // TODO: declare e imprima
}
```

#### FIXAÇÃO 6.3

**Instruções:** city "Recife", state "PE", country "Brasil", imprima cada um em sua linha.

**Dica:** preencha as três strings vazias.

```go
package main

import "fmt"

func main() {
    city := ""
    state := ""
    country := ""
    fmt.Println(city)
    fmt.Println(state)
    fmt.Println(country)
}
```

### QUESTÃO DESAFIO DO TÓPICO ATÉ AQUI

**Instruções:** sem olhar os exemplos acima, monte o programa do zero que cadastre uma pessoa e mostre a ficha dela: saudação, nome, sobrenome, idade, altura e se ela está aprendendo Go. No meio do código, troque o nome por outro e só depois imprima tudo, cada informação em sua linha. Pense em quais variáveis são string, int, float e bool, quais declarar com var e quais com :=, e o que acontece se imprimir antes da troca. Saída esperada em 6 linhas, na ordem da ficha.

### PONTO 7 - VALORES ZERO

Variável declarada sem valor inicial não fica indefinida: ela recebe o valor zero do tipo. int vale 0, float64 vale 0, bool vale false e string vale "" vazia. Declare com var nome tipo, sem o =, e imprima para conferir.

```go
package main

import "fmt"

func main() {
    var count int
    var price float64
    var isActive bool
    var message string
    fmt.Println(count)
    fmt.Println(price)
    fmt.Println(isActive)
    fmt.Println(message)
}
```

#### DESAFIO

**Instruções:** declare as quatro variáveis sem inicializar e imprima cada uma.

**Dica:** var nome tipo, sem valor depois.

#### FIXAÇÃO 7.1 - NÃO TEM NA PLATAFORMA

**Instruções:** declare age int, height float64, isStudent bool e city string, todos sem inicializar, e imprima os quatro.

**Dica:** mesmo modelo, só mudam os nomes. Saída esperada: 0, 0, false e linha vazia.

```go
package main

import "fmt"

func main() {
    // TODO: declare as quatro sem inicializar
    fmt.Println(age)
    fmt.Println(height)
    fmt.Println(isStudent)
    fmt.Println(city)
}
```

#### FIXAÇÃO 7.2 - NÃO TEM NA PLATAFORMA

**Instruções:** declare score int sem inicializar, imprima, depois atribua 100 e imprima de novo.

**Dica:** primeiro Println mostra o valor zero, depois score = 100.

```go
package main

import "fmt"

func main() {
    var score int
    fmt.Println(score)
    // TODO: atribua 100 e imprima de novo
}
```

### PONTO 8 - CONSTANTES

Constante guarda valor que não muda durante a execução. Declare com const nome = valor, podendo escrever o tipo: const AppName string = "MyApp". Tentar trocar o valor depois gera erro de compilação. Serve para valores fixos, como pi, configurações e limites.

```go
package main

import "fmt"

func main() {
    const Pi = 3.14159
    const AppName string = "MyApp"
    fmt.Println(Pi)
    fmt.Println(AppName)
}
```

#### DESAFIO

**Instruções:** declare as constantes pedidas com os valores dados e imprima.

**Dica:** const no lugar de var, valor já na declaração.

#### FIXAÇÃO 8.1 - NÃO TEM NA PLATAFORMA

**Instruções:** declare const Course = "Go" e const MaxStudents = 30 e imprima os dois.

**Dica:** string entre aspas, número sem aspas. Saída esperada: Go e 30, cada um em sua linha.

```go
package main

import "fmt"

func main() {
    // TODO: declare as duas constantes
    fmt.Println(Course)
    fmt.Println(MaxStudents)
}
```

#### FIXAÇÃO 8.2 - NÃO TEM NA PLATAFORMA

**Instruções:** declare const City string = "Recife", com tipo explícito, e imprima.

**Dica:** const nome tipo = valor.

```go
package main

import "fmt"

func main() {
    // TODO: constante com tipo explícito
    fmt.Println(City)
}
```

### PONTO 9 - CONVENÇÕES DE NOMENCLATURA

Variável usa camelCase: userName, totalPrice, isLoggedIn. Em escopo pequeno, nome curto como i ou n; em escopo maior, nome descritivo. PascalCase, com inicial maiúscula, é nome exportado, visível fora do pacote; inicial minúscula é privada ao pacote. Evite snake_case e nome vago como data, temp ou value1.

```go
package main

import "fmt"

func main() {
    userName := "Alex"
    totalPrice := 99.9
    isLoggedIn := true
    fmt.Println(userName)
    fmt.Println(totalPrice)
    fmt.Println(isLoggedIn)
}
```

#### DESAFIO

**Instruções:** declare as variáveis já nomeadas em camelCase com os valores dados e imprima.

**Dica:** primeira palavra minúscula, seguintes com maiúscula, sem underline.

#### FIXAÇÃO 9.1 - NÃO TEM NA PLATAFORMA

**Instruções:** declare firstName "Caio", homeCity "Recife" e isLearningGo true, em camelCase, e imprima os três.

**Dica:** nada de first_name nem FirstName para variável comum.

```go
package main

import "fmt"

func main() {
    // TODO: declare em camelCase
    fmt.Println(firstName)
    fmt.Println(homeCity)
    fmt.Println(isLearningGo)
}
```

#### FIXAÇÃO 9.2 - NÃO TEM NA PLATAFORMA

**Instruções:** corrija os nomes para camelCase mantendo os valores e imprima.

**Dica:** user_name vira userName, total_price vira totalPrice.

```go
package main

import "fmt"

func main() {
    user_name := "Alex"
    total_price := 49.9
    fmt.Println(user_name)
    fmt.Println(total_price)
}
```

### PONTO 10 - RECAPITULAÇÃO - VARIÁVEIS E TIPOS

Fechamento do tópico: variável com var e com :=, tipos int, float64, bool e string, valores zero, constantes e nomenclatura em camelCase. É revisão de tudo que foi visto nos pontos 1 a 9, sem conceito novo.

#### FIXAÇÃO 10.1 - NÃO TEM NA PLATAFORMA

**Instruções:** declare name com var, age com :=, isLearning bool sem inicializar e const Course = "Go", e imprima os quatro.

**Dica:** misture var, :=, valor zero e constante no mesmo programa.

```go
package main

import "fmt"

func main() {
    var name string = "Caio"
    // TODO: age, isLearning e Course
    fmt.Println(name)
    fmt.Println(age)
    fmt.Println(isLearning)
    fmt.Println(Course)
}
```

### QUESTÃO DESAFIO DO TÓPICO

**Instruções:** sem olhar os exemplos acima, monte o programa do zero que cadastre um aluno de um curso e mostre a ficha: nome do curso como constante, nome do aluno, idade, altura, se está aprendendo e uma observação que começa vazia e depois ganha texto. Declare uma variável sem inicializar para mostrar o valor zero antes de preencher, use camelCase em tudo e imprima cada informação em sua linha, na ordem da ficha. Pense no que é constante e no que muda, no que declarar com var e com :=, e em que momento imprimir o valor zero para ele aparecer. Saída esperada em 7 linhas, contando a linha do valor zero.

## Observação sobre execução dos arquivos

Cada exercício é um programa independente, então execute um por vez. A partir da pasta do tópico, use `go run ./nome-da-questao/main.go`; também pode entrar na pasta da questão e executar `go run main.go`. Também é possível executar o arquivo pelo botão Run do editor.

## Referências

- [What is a variable — Coddy](https://coddy.tech/learn/go/fundamentals/what_is_a_variable)
- [Type Inference with `:=` — Coddy](https://coddy.tech/learn/go/fundamentals/type_inference_with_)
- [Integers (int) — Coddy](https://coddy.tech/learn/go/fundamentals/integers_int)
- [Floating-Point Numbers — Coddy](https://coddy.tech/learn/go/fundamentals/floatingpoint_numbers)
- [Booleans — Coddy](https://coddy.tech/learn/go/fundamentals/booleans)
- [Strings — Coddy](https://coddy.tech/learn/go/fundamentals/strings)
- [Zero Values — Coddy](https://coddy.tech/learn/go/fundamentals/zero_values)
- [Constants — Coddy](https://coddy.tech/learn/go/fundamentals/constants)
- [Naming Conventions — Coddy](https://coddy.tech/learn/go/fundamentals/naming_conventions)
- [Recap - Variables and Types — Coddy](https://coddy.tech/learn/go/fundamentals/recap__variables_and_types)
