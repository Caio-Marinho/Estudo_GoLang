# Go - Seção 1: Fundamentos

## Tópico 7: Controle de Fluxo: Loops

Anotações em palavras próprias, organizadas pelo percurso completo do tópico no Coddy. Exemplos e exercícios complementares autorais.

O tópico trabalha repetição com for: loop básico, condição apenas, break, continue e loops aninhados. Os desafios retomam conteúdos dos tópicos 001–006 quando forem úteis, sem exigir todos em cada questão.

### PONTO 1 - O LOOP FOR

Um loop repete um bloco de instruções. Em Go, for é a estrutura de repetição usada neste tópico. Cada passagem pelo bloco é uma iteração. Uma condição precisa eventualmente ficar falsa ou o fluxo precisa sair do loop para a repetição terminar.

**Exemplo:**

```go
fmt.Println("Início")
for i := 1; i <= 3; i++ {
	fmt.Println("Etapa", i)
}
fmt.Println("Fim")
```

#### FIXAÇÃO 1.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Use um loop para imprimir “Checagem 1”, “Checagem 2” e “Checagem 3”, cada uma em sua linha. Depois do loop, imprima “Inspeção concluída”.

### PONTO 2 - FOR BÁSICO

A forma básica de for tem inicialização, condição e atualização, separadas por ponto e vírgula. A inicialização acontece uma vez; a condição é testada antes de cada iteração; a atualização ocorre depois do bloco. A variável criada na inicialização existe apenas dentro do loop.

**Exemplo:**

```go
for volta := 2; volta <= 8; volta += 2 {
	fmt.Println("Volta:", volta)
}
```

#### FIXAÇÃO 2.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Uma antena precisa completar as voltas pares de 2 até 10. Use a forma básica de for, avance de 2 em 2 e imprima o número da volta.

### PONTO 3 - FOR SOMENTE COM CONDIÇÃO

Go também permite escrever for seguido apenas por uma condição. O contador é declarado antes do loop e deve ser atualizado dentro do bloco para que a condição possa se tornar falsa. Sem uma atualização adequada, o loop pode não terminar. Uma variável bool também pode servir como condição.

**Exemplo:**

```go
restante := 9
for restante > 0 {
	fmt.Println("Unidades:", restante)
	restante -= 3
}
```

#### FIXAÇÃO 3.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Comece com 11 unidades de carga. Enquanto houver mais que zero, imprima o valor e retire 4 unidades usando -=. Declare e atualize a variável fora do cabeçalho de três partes.

### PONTO 4 - A PALAVRA-CHAVE BREAK

break encerra imediatamente o loop mais interno em execução. O programa continua na primeira instrução depois desse loop; a atualização do cabeçalho não acontece depois do break. Em loops aninhados, um break simples sai apenas do loop interno.

**Exemplo:**

```go
for canal := 1; canal <= 8; canal++ {
	if canal == 4 {
		fmt.Println("Canal encontrado:", canal)
		break
	}
	fmt.Println("Verificando canal:", canal)
}
fmt.Println("Busca encerrada")
```

#### FIXAÇÃO 4.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Uma turbina testa estágios de 1 a 8. Calcule a pressão como `10 + estágio*3`; quando alcançar 22, imprima o estágio e encerre a busca com break. Depois do loop, imprima “Teste encerrado”.

### PONTO 5 - A PALAVRA-CHAVE CONTINUE

continue encerra a iteração atual e passa para a próxima. No for de três partes, a atualização do cabeçalho ainda acontece antes da condição seguinte. Em um for somente com condição, cuide para atualizar o estado antes de continuar, para não repetir a mesma situação indefinidamente.

**Exemplo:**

```go
for minuto := 1; minuto <= 6; minuto++ {
	if minuto == 3 {
		continue
	}
	fmt.Println("Minuto registrado:", minuto)
}
```

#### FIXAÇÃO 5.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Registre os oito turnos de uma estação, mas pule os turnos 3 e 7 com continue. Imprima os demais números de turno.

### PONTO 6 - LOOPS ANINHADOS

Um loop aninhado fica dentro de outro. Para cada iteração do loop externo, o loop interno completa suas próprias iterações; depois, o externo avança. Use contadores diferentes para os níveis e coloque a saída de linha ou de grupo depois que o loop interno terminar.

**Exemplo:**

```go
for setor := 1; setor <= 2; setor++ {
	for canal := 1; canal <= 3; canal++ {
		fmt.Printf("S%d-C%d ", setor, canal)
	}
	fmt.Println()
}
```

#### FIXAÇÃO 6.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Uma estação tem 2 setores e 4 canais por setor. Use dois loops aninhados para imprimir identificadores no formato “Setor 1, canal 1”, agrupando os canais de cada setor na mesma linha.

### PONTO 7 - RECAPITULAÇÃO — REPETINDO AÇÕES

A forma básica de for reúne início, condição e atualização; a forma com somente condição deixa o controle da atualização no bloco. break encerra o loop e continue pula uma iteração. Loops aninhados repetem um conjunto interno de ações para cada passo externo. Combine essas ferramentas com variáveis, operadores, condições, entrada e saída quando isso ajudar a tarefa.

**Exemplo:**

```go
total := 0
for item := 1; item <= 5; item++ {
	total += item
}
fmt.Println("Total:", total)
```

#### FIXAÇÃO 7.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Leia quantos registros serão processados. Em um loop, leia cada quantidade, ignore valores zero com continue, acumule os demais e encerre com break quando a soma atingir pelo menos 30. Imprima a soma final e uma mensagem de situação.

### DESAFIO ÚNICO DO TÓPICO

Os enunciados abaixo são autorais e diferentes dos exercícios da plataforma. Eles retomam impressão, comentários, variáveis, tipos, operadores, comparações, condicionais e entrada/saída dos tópicos anteriores quando isso se encaixa no problema. Resolva cada questão na pasta correspondente, completando o `main.go`.

1. Uma boia faz três checagens. Use um loop para imprimir “Checagem 1”, “Checagem 2” e “Checagem 3” em linhas separadas; depois imprima “Boia pronta”. Veja o arquivo de início em [Q1/main.go](Q1/main.go).
   **Saída esperada / observação:** Checagem 1; Checagem 2; Checagem 3; Boia pronta.

2. Um elevador de carga registra somente as paradas pares entre 2 e 10. Use um for básico com incremento de 2 e imprima cada parada. Veja o arquivo de início em [Q2/main.go](Q2/main.go).
   **Saída esperada / observação:** Parada 2; Parada 4; Parada 6; Parada 8; Parada 10.

3. Uma reserva começa com 11 unidades. Use for somente com condição para imprimir o valor e retirar 4 unidades por iteração usando -= até a condição ficar falsa. Veja o arquivo de início em [Q3/main.go](Q3/main.go).
   **Saída esperada / observação:** Reserva 11; Reserva 7; Reserva 3; Reserva esgotada.

4. Uma turbina testa estágios de 1 a 8. Calcule a pressão como `10 + estágio*3`; ao atingir 22, imprima o estágio e encerre com break. Depois do loop, imprima “Teste encerrado”. Veja o arquivo de início em [Q4/main.go](Q4/main.go).
   **Saída esperada / observação:** Estágio: 4; Teste encerrado.

5. Registre os turnos de 1 a 8, mas pule os turnos 3 e 7 com continue. Imprima os números dos outros turnos. Veja o arquivo de início em [Q5/main.go](Q5/main.go).
   **Saída esperada / observação:** Turno 1, Turno 2, Turno 4, Turno 5, Turno 6 e Turno 8.

6. Uma estação possui 2 setores e 4 canais em cada setor. Use loops aninhados para imprimir “Setor X, canal Y”, deixando os canais de cada setor na mesma linha. Veja o arquivo de início em [Q6/main.go](Q6/main.go).
   **Saída esperada / observação:** Cada setor ocupa uma linha, com canais 1 a 4 separados por tabulação.

7. Leia quatro quantidades de pacotes. Use um loop para somar os valores com += e, ao final, imprima o total usando fmt.Printf. Veja o arquivo de início em [Q7/main.go](Q7/main.go).
   **Saída esperada / observação:** Entrada de exemplo: 5, 3, 8, 4; saída: Total de pacotes: 20.

8. Uma calibração começa em 5 e aumenta 3 pontos por rodada. Use for somente com condição para imprimir os valores enquanto forem menores que 15; atualize o contador dentro do bloco. Veja o arquivo de início em [Q8/main.go](Q8/main.go).
   **Saída esperada / observação:** Calibração: 5; Calibração: 8; Calibração: 11; Calibração: 14.

9. Um scanner verifica compartimentos de 1 a 12. Use continue para ignorar os compartimentos múltiplos de 4; para os outros, imprima “Verificando compartimento X”. Veja o arquivo de início em [Q9/main.go](Q9/main.go).
   **Saída esperada / observação:** Mostra os compartimentos 1, 2, 3, 5, 6, 7, 9, 10 e 11.

10. Uma grade de inspeção tem 3 fileiras e 2 posições em cada uma. Use dois loops aninhados para imprimir identificadores no formato “F1-P1”, deixando cada fileira em sua própria linha. Veja o arquivo de início em [Q10/main.go](Q10/main.go).
   **Saída esperada / observação:** Cada linha contém F<fileira>-P1 e F<fileira>-P2, para fileiras 1 a 3.

11. Percorra os valores de 1 a 10. Com if/else, conte quantos são pares e quantos são ímpares usando o resto da divisão por 2. Imprima as duas contagens depois do loop. Veja o arquivo de início em [Q11/main.go](Q11/main.go).
   **Saída esperada / observação:** Pares: 5; Ímpares: 5.

12. A bateria começa com 4 unidades e recebe 3 por ciclo. Use um loop com condição para atualizar a carga; quando chegar a pelo menos 13, imprima a carga e use break. Imprima “Carga suficiente” depois do loop. Veja o arquivo de início em [Q12/main.go](Q12/main.go).
   **Saída esperada / observação:** 13; Carga suficiente.

13. Uma torre mede dois níveis, cada um com três sensores. Use loops aninhados e fmt.Printf para imprimir o nível, o sensor e o valor calculado `nível + sensor`. Veja o arquivo de início em [Q13/main.go](Q13/main.go).
   **Saída esperada / observação:** Para os níveis 1 e 2, percorre os sensores 1, 2 e 3 e imprime o valor correspondente.

14. Leia três leituras inteiras de um sensor usando um loop. Conte quantas são maiores ou iguais a 20 e imprima essa contagem depois da última leitura. Veja o arquivo de início em [Q14/main.go](Q14/main.go).
   **Saída esperada / observação:** Entrada de exemplo: 20, 19, 25; saída: Número de leituras maiores ou iguais a 20: 2.

15. Leia um número inteiro que informa quantos registros serão processados. Depois, leia cada valor inteiro dentro de um loop. Ignore valores zero com continue, some os demais e use break assim que a soma alcançar pelo menos 30. No fim, imprima a soma e indique com if/else se a meta foi atingida. Não use outro tipo de loop. Veja o arquivo de início em [Q15/main.go](Q15/main.go).
   **Saída esperada / observação:** Entrada de exemplo: quantidade 4 e valores 0, 15, 15, 1; saída: Soma final: 30; Meta atingida!

## Observação sobre execução dos arquivos

Cada questão é um programa independente. Execute uma por vez: a partir da pasta do tópico, use `go run ./Q1/main.go`; também pode entrar na pasta `Q1` e usar `go run main.go`, ou executar `main.go` pelo botão Run do editor. Troque `Q1` pela pasta da questão escolhida.

## Referências

- [What The `for` Loop Explained — Coddy](https://coddy.tech/learn/go/fundamentals/what_the_for_loop_explained)
- [For Loop - Basic — Coddy](https://coddy.tech/learn/go/fundamentals/for_loop__basic)
- [For Loop - Condition Only — Coddy](https://coddy.tech/learn/go/fundamentals/for_loop__condition_only)
- [The `break` Keyword — Coddy](https://coddy.tech/learn/go/fundamentals/the_break_keyword)
- [The `continue` Keyword — Coddy](https://coddy.tech/learn/go/fundamentals/the_continue_keyword)
- [Nested Loops — Coddy](https://coddy.tech/learn/go/fundamentals/nested_loops)
- [Recap - Repeating Actions — Coddy](https://coddy.tech/learn/go/fundamentals/recap__repeating_actions)
