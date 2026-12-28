# Go - Seção 1: Fundamentos

## Tópico 5: Entrada/Saída Básica

### PONTO 1 - SAÍDA FORMATADA

`fmt.Printf` monta a saída usando uma string de formato e valores passados na mesma ordem dos marcadores. Use `\n` dentro da string para terminar uma linha. Alguns marcadores comuns são `%s` para texto, `%d` para inteiro, `%f` para decimal e `%t` para booleano.

**Exemplo:**

```go
estacao := "Aurora-3"
leituras := 8
temperatura := 18.5
ativa := true

fmt.Printf("Estação %s: %d leituras, %.1f °C, ativa=%t\n", estacao, leituras, temperatura, ativa)
```

#### FIXAÇÃO 1.1 - NÃO TEM NA PLATAFORMA

**Instruções:** registre o nome de uma estação, a quantidade de pacotes recebidos, a voltagem e se o rádio está ligado. Use `fmt.Printf` com os marcadores adequados e termine cada linha com `\n`.

### PONTO 2 - VERBOS DE FORMATO

`%v` mostra um valor no formato padrão do tipo. Verbos específicos deixam a saída previsível: `%d` para inteiro, `%f` para decimal, `%s` para string e `%t` para bool. `%.2f` limita a duas casas decimais; `%f` usa seis casas por padrão. Escreva `%%` para imprimir um sinal de porcentagem literal.

**Exemplo:**

```go
carga := 0.756
fmt.Printf("Valor padrão: %v\n", carga)
fmt.Printf("Duas casas: %.2f%%\n", carga*100)
```

#### FIXAÇÃO 2.1 - NÃO TEM NA PLATAFORMA

**Instruções:** mostre a taxa de integridade de um satélite como valor padrão e depois como percentual com uma casa decimal. Imprima o símbolo `%` usando `%%` e inclua uma linha em branco ao final.

### PONTO 3 - IMPRESSÃO DE TIPOS

O verbo `%T` mostra o tipo inferido de uma variável, em vez do valor guardado nela. Ele ajuda a conferir se um dado está como `string`, `int`, `float64` ou `bool`.

**Exemplo:**

```go
codigo := "RX-42"
canal := 7
frequencia := 145.8
conectado := true

fmt.Printf("codigo: %T\n", codigo)
fmt.Printf("canal: %T\n", canal)
fmt.Printf("frequencia: %T\n", frequencia)
fmt.Printf("conectado: %T\n", conectado)
```

#### FIXAÇÃO 3.1 - NÃO TEM NA PLATAFORMA

**Instruções:** declare valores para identificação de uma cápsula, número de tripulantes, temperatura e estado do sinal. Imprima cada valor e seu tipo com `fmt.Printf` e `%T`.

### PONTO 4 - ENTRADA BÁSICA DO USUÁRIO

`fmt.Print` pode exibir uma pergunta sem pular para outra linha. `fmt.Scan` e `fmt.Scanln` leem valores digitados e os guardam nas variáveis indicadas. O operador `&` passa o endereço da variável para a função de leitura, que precisa saber onde colocar o dado. Para a entrada básica estudada, use palavras sem espaços e valores separados por espaço ou linha.

**Exemplo:**

```go
var codigo string
var pacotes int

fmt.Print("Informe o código e a quantidade: ")
fmt.Scanln(&codigo, &pacotes)
fmt.Printf("Recebido: %s — %d pacotes\n", codigo, pacotes)
```

#### FIXAÇÃO 4.1 - NÃO TEM NA PLATAFORMA

**Instruções:** peça ao usuário um indicativo de rádio (uma palavra) e a quantidade de tentativas. Leia os dois valores com `fmt.Scanln` e imprima uma confirmação formatada usando `%s` e `%d`.

### PONTO 5 - RECAPITULAÇÃO — ENTRADA E SAÍDA

Um programa básico pode pedir dados com `fmt.Print`, lê-los com `fmt.Scanln` e apresentar resultado com `fmt.Printf`. A string de formato deve combinar com os tipos e a ordem dos argumentos; `%T` informa um tipo, enquanto `\n` encerra a linha. Isso pode ser combinado com variáveis, cálculos e comparações dos tópicos anteriores.

**Exemplo:**

```go
var codigo string
var pontos int
fmt.Print("Código e pontos: ")
fmt.Scanln(&codigo, &pontos)
metaAtingida := pontos >= 10
fmt.Printf("Registro %s: %d pontos; meta atingida=%t; tipo=%T\n", codigo, pontos, metaAtingida, pontos)
```

#### FIXAÇÃO 5.1 - NÃO TEM NA PLATAFORMA

**Instruções:** leia um código de equipe e dois valores inteiros. Some os valores, compare o total com a meta 20 e imprima o código, a soma, o resultado `bool` e o tipo da soma.

### DESAFIO ÚNICO DO TÓPICO

Os desafios abaixo são autorais e diferentes dos enunciados da plataforma. Eles combinam entrada e saída formatada com conteúdos dos tópicos 001–004: impressão, comentários, tipos, contas, comparações e lógica. Resolva cada item em um arquivo Go separado. Quando um exercício pede entrada, digite os valores na ordem indicada.

1. Uma boia oceânica tem código "Maré-8", registrou 6 medições, temperatura 21.7 e está ativa. Guarde os dados em variáveis e imprima duas linhas formatadas com `%s`, `%d`, `%.1f` e `%t`, cada uma terminando em `\n`.
   **Saída esperada / observação:** [Preencher ao resolver]
2. Uma bateria tem fração de carga 0.836. Imprima o valor com `%v`, depois a carga como percentual com uma casa decimal e `%%` e, por fim, com duas casas decimais sem convertê-la em percentual.
   **Saída esperada / observação:** [Preencher ao resolver]
3. Declare o nome de um rover, sua distância 1250, uma velocidade 4.25 e a condição de conexão `true`. Imprima o tipo de cada variável usando `%T`.
   **Saída esperada / observação:** [Preencher ao resolver]
4. Peça ao usuário um código curto de estação e a quantidade de sinais captados. Leia os dois valores com `fmt.Scanln` e imprima uma linha no formato "Estação <código> captou <quantidade> sinais.".
   **Saída esperada / observação:** [Preencher ao resolver]
5. Leia dois números inteiros representando pacotes previstos e recebidos. Calcule recebidos menos previstos, compare se o total recebido é pelo menos 12 e imprima os dois inteiros e o resultado `bool`.
   **Saída esperada / observação:** [Preencher ao resolver]
6. Leia um identificador de sensor e uma temperatura decimal. Imprima o identificador, a temperatura com duas casas e se a temperatura está abaixo de 20.0; inclua um comentário explicando a comparação.
   **Saída esperada / observação:** [Preencher ao resolver]
7. Leia a quantidade de sensores ativos e a capacidade total da estação (maior que zero). Calcule o percentual de ocupação usando float64, imprima com uma casa decimal e `%%`, e mostre se os sensores ativos não ultrapassam a capacidade.
   **Saída esperada / observação:** [Preencher ao resolver]
8. Leia a quantidade de cartões e a capacidade por pacote. Calcule pacotes completos com divisão inteira e sobras com módulo; imprima também se sobrou algum cartão usando `!= 0`.
   **Saída esperada / observação:** [Preencher ao resolver]
9. Crie variáveis para o nome de uma rota, o número de paradas e o estado de autorização. Imprima os valores com `%v` e seus tipos com `%T`, em linhas separadas.
   **Saída esperada / observação:** [Preencher ao resolver]
10. Leia um valor inicial de energia e um valor captado. Atualize a energia com `+=`, depois subtraia 3 unidades com `-=`. Imprima a energia final e se ela alcança a reserva 10.
   **Saída esperada / observação:** [Preencher ao resolver]
11. Leia duas condições `bool`: `sensorLivre` e `autorizacaoManual`. Calcule `sensorLivre || autorizacaoManual` e também `!sensorLivre`. Imprima os estados com `%t` e uma frase curta com `fmt.Println`.
   **Saída esperada / observação:** [Preencher ao resolver]
12. Leia um código e uma contagem de mensagens. Aumente a contagem em 2 com `+=`, depois imprima o código, a contagem e se ela excede 10. Mostre também o tipo da contagem.
   **Saída esperada / observação:** [Preencher ao resolver]
13. Leia um valor inteiro de segundos. Calcule minutos completos e segundos restantes usando `/` e `%`, verifique com `==` se o resto é zero e imprima os três resultados formatados.
   **Saída esperada / observação:** [Preencher ao resolver]
14. Leia o nível de oxigênio como `float64` e um `bool` indicando se a válvula está aberta. Calcule se o nível é maior ou igual a 18 e combine isso com a válvula usando `&&`; imprima a leitura com uma casa decimal e a decisão bool.
   **Saída esperada / observação:** [Preencher ao resolver]
15. Na central de missão, leia o código da nave, dois inteiros de suprimentos, uma leitura decimal de energia, dois `bool` para a disponibilidade da antena principal e da antena reserva, e um `bool` para o alarme. Some os suprimentos, calcule a sobra em grupos de 5 com `%`, compare se há pelo menos 20 unidades e se a energia é maior ou igual a 15. Combine essas condições com `(antenaPrincipal || antenaReserva)` e `!alarmeAtivo`. Imprima valores, tipos e resultados com `fmt.Printf` e `fmt.Println`; inclua comentários nas etapas. Não use `if` nem laços.
   **Saída esperada / observação:** [Preencher ao resolver]

## Referências

- [Formatted Output — Coddy](https://coddy.tech/learn/go/fundamentals/formatted_output)
- [Format Verbs — Coddy](https://coddy.tech/learn/go/fundamentals/format_verbs)
- [Printing Types — Coddy](https://coddy.tech/learn/go/fundamentals/printing_types)
- [Getting Basic User Input — Coddy](https://coddy.tech/learn/go/fundamentals/getting_basic_user_input)
- [Recap - Input and Output — Coddy](https://coddy.tech/learn/go/fundamentals/recap__input_and_output)
