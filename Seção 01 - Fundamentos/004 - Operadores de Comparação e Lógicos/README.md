# Go - Seção 1: Fundamentos

## Tópico 4: Operadores de Comparação e Lógicos

### PONTO 1 - OPERADORES DE COMPARAÇÃO — PARTE 1

As comparações `==` e `!=` verificam, respectivamente, se dois valores são iguais ou diferentes. O resultado é um `bool`: `true` ou `false`.

**Exemplo:**

```go
codigoA := "LJ-204"
codigoB := "LJ-204"
codigoC := "LJ-205"

iguais := codigoA == codigoB
diferentes := codigoA != codigoC

fmt.Println(iguais)     // true
fmt.Println(diferentes) // true
```

#### FIXAÇÃO 1.1 - NÃO TEM NA PLATAFORMA

**Instruções:** uma equipe de arqueologia digital nomeia duas amostras com variáveis `string`. Compare os códigos com `==` e `!=` e imprima os dois resultados. Inclua um comentário explicando qual amostra deve ser catalogada como duplicada.

### PONTO 2 - OPERADORES DE COMPARAÇÃO — PARTE 2

Para comparar valores numéricos, Go oferece `<`, `>`, `<=` e `>=`. As formas com igual incluem o limite: `x >= limite` também é `true` quando `x` tem exatamente o valor do limite.

**Exemplo:**

```go
temperatura := 22
minima := 18
maxima := 26

acimaMinima := temperatura > minima
abaixoMaxima := temperatura < maxima
atingeMinima := temperatura >= minima
naoPassaMaxima := temperatura <= maxima

fmt.Println(acimaMinima, abaixoMaxima)        // true true
fmt.Println(atingeMinima, naoPassaMaxima) // true true
```

#### FIXAÇÃO 2.1 - NÃO TEM NA PLATAFORMA

**Instruções:** um balão meteorológico está a 840 metros; o limite seguro é 900. Guarde os valores em variáveis inteiras e imprima o resultado de `<`, `>`, `<=` e `>=` para a altitude em relação ao limite.

### PONTO 3 - OPERADOR LÓGICO AND

O operador `&&` combina condições e só resulta em `true` quando todas são verdadeiras. Ele pode combinar valores `bool` ou expressões de comparação.

**Exemplo:**

```go
temperatura := 22
ambienteSeguro := temperatura >= 18 && temperatura <= 26
fmt.Println(ambienteSeguro) // true
```

#### FIXAÇÃO 3.1 - NÃO TEM NA PLATAFORMA

**Instruções:** um rover só pode atravessar uma ponte se a massa total do rover mais a carga não ultrapassar o limite e a ponte estiver liberada. Calcule a massa com `+`, guarde as duas condições e combine-as com `&&`.

### PONTO 4 - OPERADOR LÓGICO OR

O operador `||` resulta em `true` quando pelo menos uma condição é verdadeira. Só resulta em `false` quando todas são falsas.

**Exemplo:**

```go
temCartao := false
pagaEmDinheiro := true
pagamentoAceito := temCartao || pagaEmDinheiro
fmt.Println(pagamentoAceito) // true
```

#### FIXAÇÃO 4.1 - NÃO TEM NA PLATAFORMA

**Instruções:** uma estação remota consegue enviar dados se o rádio principal ou a antena reserva estiver funcionando. Declare as duas condições booleanas, use `||` e imprima também uma frase curta com `fmt.Println`.

### PONTO 5 - OPERADOR LÓGICO NOT

O operador `!` inverte um `bool`: `true` vira `false` e `false` vira `true`. Ele calcula a condição oposta sem alterar a variável original.

**Exemplo:**

```go
modoSilencioso := true
somPermitido := !modoSilencioso
fmt.Println(somPermitido) // false
```

#### FIXAÇÃO 5.1 - NÃO TEM NA PLATAFORMA

**Instruções:** um laboratório marca uma amostra como fora da refrigeração quando a variável `dentroDaFaixa` é falsa. Use `!` para calcular esse estado e deixe um comentário sobre o papel da negação.

### PONTO 6 - FUNDAMENTOS DE PRECEDÊNCIA DE OPERADORES

Nas expressões estudadas, `*`, `/` e `%` são avaliados antes de `+` e `-`. Em seguida vêm as comparações; `&&` tem precedência sobre `||`. O operador `!` atua sobre um valor booleano antes das operações binárias. Operadores da mesma precedência são avaliados da esquerda para a direita. Use parênteses para deixar o agrupamento explícito ou mudar a ordem padrão.

**Exemplo:**

```go
pontos := 2 + 3*4
metaAtingida := pontos > 14
corredorLivre := false
autorizacao := true

segueSemAgrupar := metaAtingida && corredorLivre || autorizacao
segueComAgrupamento := metaAtingida && (corredorLivre || autorizacao)

fmt.Println(pontos, metaAtingida)                  // 14 false
fmt.Println(segueSemAgrupar, segueComAgrupamento) // true false
```

#### FIXAÇÃO 6.1 - NÃO TEM NA PLATAFORMA

**Instruções:** um drone entrega uma caixa quando a bateria está acima do mínimo e (o corredor está livre ou existe autorização). Faça os cálculos e compare os resultados da expressão com e sem parênteses usando valores que produzam resultados diferentes.

### PONTO 7 - RECAPITULAÇÃO — FAZENDO COMPARAÇÕES

`==` e `!=` verificam igualdade e diferença; `<`, `>`, `<=` e `>=` comparam valores. `&&` exige que as duas condições sejam verdadeiras; `||` aceita que pelo menos uma seja verdadeira; `!` inverte um `bool`. Em expressões combinadas, `*`, `/` e `%` precedem `+` e `-`, comparações vêm depois, `&&` é avaliado antes de `||`, e parênteses explicitam o agrupamento.

**Exemplo:**

```go
energia := 18 + 7 - 5
reservaOk := energia >= 20
rotaLivre := false
permissaoEspecial := true
alarmeAtivo := false

podePartir := reservaOk && (rotaLivre || permissaoEspecial) && !alarmeAtivo
fmt.Println(energia, reservaOk) // 20 true
fmt.Println(podePartir)        // true
```

#### FIXAÇÃO 7.1 - NÃO TEM NA PLATAFORMA

**Instruções:** um contador de tentativas começa em 2. Incremente-o uma vez, compare com o limite 3 e imprima o contador e a condição; depois decremente e mostre o novo valor.

### DESAFIO ÚNICO DO TÓPICO

Os exercícios abaixo são autorais e diferentes dos enunciados da plataforma. A sequência retoma conteúdos dos tópicos 001–003 — impressão, comentários, variáveis, tipos, constantes e contas — junto com comparações e operadores lógicos. Resolva cada um em um arquivo Go separado e imprima os resultados pedidos.

1. No observatório, registre em variáveis `string` os nomes de duas constelações observadas. Some as horas de observação de dois turnos e imprima se o total atingiu a meta de 5 horas; acrescente um comentário que identifique a meta. Veja a solução em [Q1/main.go](Q1/main.go).
   **Saída esperada / observação:** Constelações: Orion e Cassiopeia; total: 5 horas; atingiu a meta: true.
2. Uma sonda começa com carga inicial zero. Some 18 unidades captadas e subtraia 5 usadas no aquecimento. Imprima a carga final e se ela é maior ou igual à reserva de 12 unidades. Veja a solução em [Q2/main.go](Q2/main.go).
   **Saída esperada / observação:** Carga final: 13; atingiu a reserva de 12 unidades: true.
3. Um depósito lunar tem limite constante de 40 kg. Calcule com `+` o peso de três caixas (12, 15 e 9 kg) e imprima se o carregamento ficou abaixo do limite e se alcançou exatamente 36 kg. Veja a solução em [Q3/main.go](Q3/main.go).
   **Saída esperada / observação:** Peso final: 36 kg; atingiu o limite de 40 kg: false; atingiu 36 kg: true.
4. Um aquário de pesquisa precisa de 24 litros. Calcule a água produzida por 3 bombas que fornecem 8 litros cada; imprima se o volume é igual à necessidade e se é maior que 20. Veja a solução em [Q4/main.go](Q4/main.go).
   **Saída esperada / observação:** Volume total: 24 litros; atingiu a necessidade: true; é maior que 20 litros: true.
5. Uma bateria solar recebe 15 pontos por painel e alimenta um farol que consome 11. Use `+=` e `-=` em uma variável de energia para dois ciclos. Imprima a energia restante e se ela ainda é maior que 10. Veja a solução em [Q5/main.go](Q5/main.go).
   **Saída esperada / observação:** Energia restante: 8; é maior que 10: false.
6. Uma impressora de mapas tem 29 folhas e cada pacote comporta 6. Calcule pacotes completos com divisão inteira e sobras com `%`. Imprima se restou alguma folha usando `!= 0`. Veja a solução em [Q6/main.go](Q6/main.go).
   **Saída esperada / observação:** Pacotes completos: 4; sobras: 5; restou alguma folha: true.
7. Um elevador de carga pode partir somente quando a massa calculada (7 + 8 + 9 kg) não passa de 25 kg e a trava de segurança está confirmada. Guarde as comparações em `bool` e combine com `&&`. Veja a solução em [Q7/main.go](Q7/main.go).
   **Saída esperada / observação:** Massa calculada: 24 kg; pode partir: true.
8. Uma bóia de emergência transmite se o sinal do satélite ou o rádio costeiro está disponível. Defina um deles como indisponível e o outro disponível, combine com `||` e imprima uma mensagem de estado. Veja a solução em [Q8/main.go](Q8/main.go).
   **Saída esperada / observação:** Transmissão disponível: true.
9. No estúdio de gravação, o microfone fica em mudo quando a variável `audioLiberado` é falsa. Use `!` para obter `podeGravar`, imprima os dois estados e explique com um comentário a relação entre eles. Veja a solução em [Q9/main.go](Q9/main.go).
   **Saída esperada / observação:** Áudio liberado: false; pode gravar: true.
10. Um robô de estufa só rega quando o tanque tem mais de 20 ml e (o solo está seco ou o modo de teste está ativo). Use variáveis, comparações e `&&`/`||`, então imprima o resultado para 25 ml, solo úmido e teste ativo. Veja a solução em [Q10/main.go](Q10/main.go).
   **Saída esperada / observação:** Tanque: 25 ml; solo seco: false; modo de teste: true; pode regar: true.
11. Um carrinho autônomo pode avançar se o sensor frontal não detecta obstáculo ou se o operador ativou o controle manual, mas a carga precisa ser de pelo menos 30%. Calcule e imprima o resultado com parênteses explícitos. Veja a solução em [Q11/main.go](Q11/main.go).
   **Saída esperada / observação:** Sensor frontal: false; controle manual: true; carga: 35%; pode avançar: true.
12. Uma central calcula a prioridade como `2 + 3 * 4`. Imprima a expressão e compare com 20; depois use parênteses em `(2 + 3) * 4` e compare novamente. Registre em comentário por que os resultados mudam. Veja a solução em [Q12/main.go](Q12/main.go).
   **Saída esperada / observação:** Prioridade sem parênteses: 14; comparação com 20: false; com parênteses: 20; comparação com 20: true.
13. Um contador de amostras começa em 6. Use `--` uma vez para representar uma amostra descartada, some 2 novas amostras com `+=` e imprima se o total supera a meta de 7. Veja a solução em [Q13/main.go](Q13/main.go).
   **Saída esperada / observação:** Total de amostras: 7; supera a meta de 7: false.
14. Um sensor registra 18.5 °C em uma variável `float32`, conforme o tipo estudado. Compare a leitura com o limite 20.0 e combine com a condição de ventilação ligada usando `&&`; imprima o estado calculado. Veja a solução em [Q14/main.go](Q14/main.go).
   **Saída esperada / observação:** Temperatura: 18.5 °C; estado calculado: true.
15. Na missão final, uma cápsula tem 23 kits para organizar em caixas de 5. Use uma constante para a capacidade, calcule caixas completas e sobras com `/` e `%`, atualize com `+=` a quantidade de kits extras recebidos (2), e avalie se há sobra e se o estoque final é suficiente para uma equipe de 24 pessoas. Combine a disponibilidade com `(antenaPrincipal || antenaReserva)` e `!alarmeAtivo`; imprima todas as contas e condições com `fmt.Println` e explique as variáveis com comentários. Não use `if` nem laços. Veja a solução em [Q15/main.go](Q15/main.go).
   **Saída esperada / observação:** Capacidade: 5; kits iniciais: 23; caixas iniciais: 4; sobra inicial: 3; kits após extras: 25; caixas finais: 5; sobra final: 0; estoque suficiente: true; disponibilidade: true.

## Observação sobre execução dos arquivos

Cada exercício é um programa independente, então execute um por vez. A partir da pasta do tópico, use `go run ./nome-da-questao/main.go`; também pode entrar na pasta da questão e executar `go run main.go`. Também é possível executar o arquivo pelo botão Run do editor.

## Referências

- [Comparison Operators - Part 1 — Coddy](https://coddy.tech/learn/go/fundamentals/comparison_operators__part_1)
- [Comparison Operators - Part 2 — Coddy](https://coddy.tech/learn/go/fundamentals/comparison_operators__part_2)
- [Logical AND Operator — Coddy](https://coddy.tech/learn/go/fundamentals/logical_and_operator)
- [Logical OR Operator — Coddy](https://coddy.tech/learn/go/fundamentals/logical_or_operator)
- [Logical NOT Operator — Coddy](https://coddy.tech/learn/go/fundamentals/logical_not_operator)
- [Operator Precedence Basics — Coddy](https://coddy.tech/learn/go/fundamentals/operator_precedence_basics)
- [Recap - Making Comparisons — Coddy](https://coddy.tech/learn/go/fundamentals/recap__making_comparisons)
