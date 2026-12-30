# Go - Seção 1: Fundamentos

## Tópico 6: Controle de Fluxo: Condicionais

Anotações em palavras próprias, organizadas pelo percurso completo do tópico no Coddy. Exemplos e exercícios complementares autorais.

O tópico apresenta decisões com `if`, `else` e `else if`, escopo e inicialização de variáveis, diferentes formas de `switch` e o uso explícito de `fallthrough`.

### PONTO 1 - A INSTRUÇÃO IF

if avalia uma condição bool e executa o bloco entre chaves somente quando ela é true. Em Go, as chaves são obrigatórias, mesmo quando o bloco tem uma única linha. A condição não precisa de parênteses.

**Exemplo:**

```go
luzReserva := 18
if luzReserva >= 15 {
	fmt.Println("Luz de reserva pronta")
}
fmt.Println("Verificação concluída")
```

#### FIXAÇÃO 1.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Uma estação só deve emitir “Leitura válida” quando a pressão medida for pelo menos 20. Declare uma pressão, use apenas if para decidir a mensagem e imprima “Fim da verificação” depois do bloco.

### PONTO 2 - A PALAVRA-CHAVE ELSE

else define o caminho alternativo quando a condição do if é false. O bloco else precisa vir imediatamente depois da chave de fechamento do if; em Go, colocar a chave em uma linha e else na próxima causa erro de sintaxe.

**Exemplo:**

```go
portaFechada := false
if portaFechada {
	fmt.Println("Área isolada")
} else {
	fmt.Println("Acesso liberado")
}
```

#### FIXAÇÃO 2.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Uma caixa de amostras tem lacre íntegro ou violado. Use uma variável bool e if/else para imprimir “Pode armazenar” quando estiver íntegro e “Separar para inspeção” caso contrário.

### PONTO 3 - A PALAVRA-CHAVE ELSE IF

else if encadeia alternativas quando há mais de dois resultados. Go verifica as condições de cima para baixo e executa só o primeiro bloco que encontrar verdadeiro. Organize limites para que cada faixa tenha um resultado claro e use else para cobrir o restante.

**Exemplo:**

```go
nivel := 72
if nivel >= 90 {
	fmt.Println("Faixa alta")
} else if nivel >= 60 {
	fmt.Println("Faixa média")
} else {
	fmt.Println("Faixa inicial")
}
```

#### FIXAÇÃO 3.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Classifique uma bateria por carga: 80 ou mais é “alta”, 35 ou mais é “média” e abaixo disso é “baixa”. Use if, else if e else com uma variável inteira.

### PONTO 4 - SOMBREAMENTO DE VARIÁVEIS NO IF

Uma variável declarada dentro de um bloco pode ter o mesmo nome de outra externa. A variável interna sombreia a externa apenas no seu escopo; não altera o valor externo. Uma variável criada na inicialização do if fica disponível nos blocos if e else, mas não depois da instrução.

**Exemplo:**

```go
estado := "em espera"
if estado := "pronto"; estado == "pronto" {
	fmt.Println("Dentro:", estado)
}
fmt.Println("Fora:", estado)
```

#### FIXAÇÃO 4.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Declare `mensagem := "aguardando"`. Em um if, crie outra variável chamada mensagem com valor “processada”, imprima a de dentro do bloco e depois imprima a variável externa para mostrar que ela continua “aguardando”.

### PONTO 5 - INICIALIZAÇÃO DE VARIÁVEIS

Uma variável pode ser criada já com valor usando var ou :=. Se uma decisão vai preencher a variável em caminhos diferentes, declare-a antes e atribua com = dentro dos blocos. Uma string declarada sem valor começa vazia; um bool começa false. Depois da decisão, imprima o valor final.

**Exemplo:**

```go
var resultado string
if temperatura := 24; temperatura >= 20 {
	resultado = "adequada"
} else {
	resultado = "baixa"
}
fmt.Println(resultado)
```

#### FIXAÇÃO 5.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Declare `var acao string`, avalie a quantidade de energia dentro de um if/else e atribua “seguir” quando for pelo menos 10 ou “recarregar” caso contrário. Imprima a ação depois dos blocos.

### PONTO 6 - A INSTRUÇÃO SWITCH

switch compara um valor com os valores listados em case e executa o primeiro caso correspondente. Um case pode listar mais de um valor separados por vírgula. default cobre os valores sem caso correspondente. Em Go, o switch encerra após o caso escolhido, sem continuar automaticamente para o próximo.

**Exemplo:**

```go
canal := 3
switch canal {
case 1, 2:
	fmt.Println("Canal de manutenção")
case 3:
	fmt.Println("Canal de pesquisa")
default:
	fmt.Println("Canal desconhecido")
}
```

#### FIXAÇÃO 6.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Uma estação recebe o código “N”, “S” ou outro. Use switch para imprimir “Norte”, “Sul” ou “Código desconhecido”; inclua um caso default.

### PONTO 7 - SWITCH COM EXPRESSÕES DE CONDIÇÃO

Um switch sem valor após a palavra switch permite escrever condições bool nos cases. Go testa os cases em ordem e executa o primeiro verdadeiro. Também é possível inicializar uma variável na linha do switch, separando a inicialização e o bloco de condições com ponto e vírgula; essa variável só existe dentro do switch.

**Exemplo:**

```go
switch diferenca := entregues - solicitados; {
case diferenca < 0:
	fmt.Println("Faltam", -diferenca)
case diferenca == 0:
	fmt.Println("Pedido completo")
default:
	fmt.Println("Sobram", diferenca)
}
```

#### FIXAÇÃO 7.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Calcule `saldo := recebido - previsto` na inicialização de um switch. Use condições nos cases para distinguir falta, igualdade e sobra.

### PONTO 8 - SWITCH SEM EXPRESSÃO

Em `switch { ... }`, cada case precisa resultar em bool. É uma forma de agrupar uma sequência de faixas ou condições alternativas sem repetir uma cadeia longa de else if. O primeiro case verdadeiro ganha; default é usado se nenhum dos cases anteriores for verdadeiro.

**Exemplo:**

```go
hora := 22
switch {
case hora >= 5 && hora < 12:
	fmt.Println("Manhã")
case hora >= 12 && hora < 18:
	fmt.Println("Tarde")
default:
	fmt.Println("Noite")
}
```

#### FIXAÇÃO 8.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Classifique a intensidade do vento em km/h usando `switch {}`: abaixo de 10, “fraco”; de 10 a menos de 30, “moderado”; 30 ou mais, “forte”.

### PONTO 9 - A PALAVRA-CHAVE FALLTHROUGH

fallthrough, quando colocado no final de um case, manda a execução para o próximo case sem testar a condição dele. Isso é diferente do comportamento normal do switch. Use-o só quando a continuação for intencional e comente o motivo; ele só pode aparecer como última instrução de um case não final.

**Exemplo:**

```go
categoria := "urgente"
switch categoria {
case "urgente":
	fmt.Println("Fila prioritária")
	fallthrough
case "atendimento":
	fmt.Println("Encaminhar à equipe")
default:
	fmt.Println("Fila comum")
}
```

#### FIXAÇÃO 9.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Crie um switch por categoria de pacote. No caso “frágil”, imprima “Manuseio cuidadoso” e use fallthrough para também imprimir “Registrar no sistema” no caso seguinte. Acrescente comentário explicando por que o segundo bloco roda.

### PONTO 10 - RECAPITULAÇÃO — TOMANDO DECISÕES

As decisões combinam valores e comparações já estudados com if, else if, else e switch. if atende uma condição ou alternativas; switch organiza casos por valor ou condições. Escolha a estrutura mais legível, inicialize as variáveis antes de atribuí-las em ramos e lembre que fallthrough altera o fluxo normal do switch.

**Exemplo:**

```go
tentativas := 3
liberado := tentativas >= 3
mensagem := "revisar cadastro"
if liberado {
	mensagem = "cadastro liberado"
}
switch mensagem {
case "cadastro liberado":
	fmt.Println("Pode continuar")
default:
	fmt.Println("Aguarde a revisão")
}
```

#### FIXAÇÃO 10.1 - NÃO TEM NA PLATAFORMA

**Instruções:** Monte uma decisão para uma expedição: calcule a carga total, use if/else if para registrar se está abaixo, no limite ou acima da capacidade e use switch para traduzir o status em uma mensagem final. Imprima as contas e o resultado.

### DESAFIO ÚNICO DO TÓPICO

Os desafios abaixo são autorais e diferentes dos enunciados da plataforma. Eles retomam impressão, comentários, tipos, variáveis, contas, comparações, lógica e entrada/saída dos tópicos 001–005. Cada questão fica em sua própria pasta com `main.go`; execute uma por vez.

1. Uma estufa automatizada mede 18 unidades de umidade. Guarde a leitura em uma variável e use if para imprimir “Umidade suficiente” quando ela for pelo menos 15. Imprima “Fim da leitura” fora do bloco. Veja a solução em [Q1/main.go](Q1/main.go).
   **Saída esperada / observação:** Umidade suficiente; Fim da leitura.

2. Uma câmara está com a porta fechada. Guarde esse estado em bool e use if/else para imprimir “Ciclo protegido” se estiver fechada e “Fechar a porta” caso contrário. Veja a solução em [Q2/main.go](Q2/main.go).
   **Saída esperada / observação:** Ciclo protegido.

3. Uma missão tem 74 pontos. Classifique: 90 ou mais “ouro”, 70 ou mais “prata”, 40 ou mais “bronze” e abaixo de 40 “revisar”. Use uma cadeia if/else if/else e imprima uma linha com a faixa. Veja a solução em [Q3/main.go](Q3/main.go).
   **Saída esperada / observação:** Faixa: prata.

4. Uma solicitação tem estado externo “aguardando”. Dentro de um if cuja inicialização cria outra variável `estado` com valor “aprovado”, imprima o estado interno; depois do if, imprima o estado externo. A condição deve ser verdadeira. Veja a solução em [Q4/main.go](Q4/main.go).
   **Saída esperada / observação:** Dentro: aprovado; Fora: aguardando.

5. Declare `var acao string`. Com a energia 12, atribua “seguir” se ela alcançar 10 ou “recarregar” caso contrário. Imprima a variável depois da decisão. Veja a solução em [Q5/main.go](Q5/main.go).
   **Saída esperada / observação:** seguir.

6. Uma central identifica o canal 3. Use switch com casos para os canais 1 e 2 (“Manutenção”), 3 (“Pesquisa”) e default (“Desconhecido”). Imprima o nome selecionado. Veja a solução em [Q6/main.go](Q6/main.go).
   **Saída esperada / observação:** Pesquisa.

7. Uma entrega previa 10 caixas e recebeu 14. Inicialize a diferença na linha de `switch`; use cases com condições para imprimir falta, pedido completo ou sobra. Veja a solução em [Q7/main.go](Q7/main.go).
   **Saída esperada / observação:** Sobram 4.

8. Uma ronda acontece às 22 horas. Use `switch {}` com condições para imprimir “Manhã” das 5 às 11, “Tarde” das 12 às 17 e “Noite” nos demais horários. Veja a solução em [Q8/main.go](Q8/main.go).
   **Saída esperada / observação:** Noite.

9. Um pacote marcado “urgente” deve entrar na fila prioritária e também ser encaminhado à equipe. Use switch e fallthrough para imprimir as duas mensagens. Comente que a condição do próximo case não é testada. Veja a solução em [Q9/main.go](Q9/main.go).
   **Saída esperada / observação:** Fila prioritária; Encaminhar à equipe.

10. Uma leitura de carga foi 27 kg. Use if/else if para escolher “abaixo do limite” (menos de 25), “no limite” (igual a 25) ou “acima do limite”. Guarde a mensagem em uma string e use switch para imprimir “Carga aceita” quando estiver abaixo ou no limite; para o outro caso, imprima “Reduzir carga”. Veja a solução em [Q10/main.go](Q10/main.go).
   **Saída esperada / observação:** Carga: 27 kg; Status: acima do limite; Reduzir carga.

11. Leia um código curto e a quantidade de amostras em uma linha. Se houver pelo menos 5, imprima “Estação <código>: alerta confirmado”; caso contrário, imprima “Estação <código>: aguardar amostras”. Veja a solução em [Q11/main.go](Q11/main.go).
   **Saída esperada / observação:** Entrada de exemplo: OBS7 5; saída: Estação OBS7: alerta confirmado.

12. Leia a sigla de uma nave e dois valores inteiros de carga. Some os valores e, na inicialização de um if, verifique se o total é pelo menos 20. Imprima o total, seu tipo e a decisão “Despacho liberado” ou “Completar carga”. Veja a solução em [Q12/main.go](Q12/main.go).
   **Saída esperada / observação:** Entrada de exemplo: NX 12 9; saída: Carga NX: 21 (int); Despacho liberado.

13. Uma sirene mede 32 unidades e a comporta está aberta. Calcule primeiro `sirene >= 30 && comportaAberta`; use if/else para imprimir “Evacuar” quando verdadeiro ou “Manter observação” quando falso. Imprima também o valor bool da condição. Veja a solução em [Q13/main.go](Q13/main.go).
   **Saída esperada / observação:** Condição: true; Evacuar.

14. Uma central recebe um nível de prioridade e calcula a reserva como `estoque + recebidos - consumo`. Com nível 2, estoque 17, recebidos 6 e consumo 4, use if/else if/else para decidir “Crítica” (reserva abaixo de 10), “Atenção” (de 10 a 19) ou “Normal” (20 ou mais). Use switch para imprimir uma instrução correspondente e não use laços. Veja a solução em [Q14/main.go](Q14/main.go).
   **Saída esperada / observação:** Reserva: 19; Prioridade: 2; Situação: Atenção; Repor em breve.

15. Na missão final, leia o código da equipe, dois inteiros de suprimentos e um bool indicando alarme ativo. Some os suprimentos. Use if/else if/else para definir o status: “Alarme” se o alarme estiver ativo, “Partida liberada” se o total for pelo menos 24, ou “Completar suprimentos” nos demais casos. Depois use switch para imprimir uma orientação para cada status e default. Imprima os dados com fmt.Printf e não use laços. Veja a solução em [Q15/main.go](Q15/main.go).
   **Saída esperada / observação:** Entrada de exemplo: E7 13 12 false; saída: Equipe E7; suprimentos 25 (int); alarme false; status Partida liberada; orientação Rota autorizada.

## Observação sobre execução dos arquivos

Cada questão é um programa independente. Execute uma por vez: a partir da pasta do tópico, use `go run ./Q1/main.go`; também pode entrar na pasta `Q1` e usar `go run main.go`, ou executar `main.go` pelo botão Run do editor. Troque `Q1` pela pasta da questão escolhida.

## Referências

- [The `if` Statement — Coddy](https://coddy.tech/learn/go/fundamentals/the_if_statement)
- [The `else` Keyword — Coddy](https://coddy.tech/learn/go/fundamentals/the_else_keyword)
- [The `else if` Keyword — Coddy](https://coddy.tech/learn/go/fundamentals/the_else_if_keyword)
- [Variable Shadowing in `if` — Coddy](https://coddy.tech/learn/go/fundamentals/variable_shadowing_in_if)
- [Initializing Variables — Coddy](https://coddy.tech/learn/go/fundamentals/initializing_variables)
- [The `switch` Statement — Coddy](https://coddy.tech/learn/go/fundamentals/the_switch_statement)
- [Switch with Expressions — Coddy](https://coddy.tech/learn/go/fundamentals/switch_with_expressions)
- [Switch without Expression — Coddy](https://coddy.tech/learn/go/fundamentals/switch_without_expression)
- [The `fallthrough` Keyword — Coddy](https://coddy.tech/learn/go/fundamentals/the_fallthrough_keyword)
- [Recap - Making Decisions — Coddy](https://coddy.tech/learn/go/fundamentals/recap__making_decisions)
