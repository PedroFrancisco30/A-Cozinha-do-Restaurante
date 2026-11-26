# Trabalho Prático – A Cozinha do Restaurante

Disciplina: Linguagens de Programação  
Matrícula: `20253005543` (`d1 = 3`, `d2 = 4`)  
Parâmetros: `C = 3 + (4 mod 4) = 3` posições, `Ta = 100 + 20*3 = 160 ms`, `Tf = 100 ms`.

## Como compilar e executar

Feito em Go (versão 1.22, apenas biblioteca padrão). Os arquivos principais são `main.go`, `balcao.go` e `balcao_test.go`.

```bash
go build -o cozinha .
go vet ./...
go test -v -race ./...

# Execução (via flags ou argumentos posicionais)
./cozinha -matricula 20253005543 -fornos 1 -modo normal
./cozinha 20253005543 2 sem-mutex
```

## O balcão

O balcão foi implementado em `balcao.go` como uma fila circular manual usando `itens []int` (tamanho `C`), `inicio`, `fim`, `qtd` e `capacidade`. Os canais `espacosLivres` e `pedidosProntos` (`chan struct{}`) são usados apenas como semáforos contadores, e `mu` (`sync.Mutex`) protege o acesso à fila. O registro de pedidos prontos (`RegistroPreparados`) e o `Logger` usam mutexes próprios e independentes do balcão.

- **(a) Papel de cada primitiva e o que acontece se remover isoladamente:**
  - `espacosLivres`: controla quantas vagas existem no balcão (começa com `C`). Se remover, os garçons escrevem por cima de pedidos ainda não retirados e passam da capacidade `C`.
  - `pedidosProntos`: controla quantos pedidos estão no balcão (começa vazio). Se remover, os cozinheiros retiram de um balcão vazio lendo valores zerados (`0`) e deixando `qtd` negativo.
  - `mu`: garante exclusão mútua em `itens`, `inicio`, `fim` e `qtd`. Se remover, duas goroutines podem ler/escrever o mesmo índice ao mesmo tempo, perdendo ou duplicando pedidos.
- **(b) Com 1 garçom e 1 cozinheiro:** Os dois semáforos (`espacosLivres` e `pedidosProntos`) continuam necessários para bloquear quando o balcão encher ou esvaziar. O `mu` ainda é necessário porque `Colocar` e `Retirar` leem e alteram `b.qtd` ao mesmo tempo (só daria para tirar o mutex se removesse `qtd` e usasse um buffer circular de tamanho `C+1` apenas com `inicio` e `fim`).
- **(c) Encerramento dos cozinheiros:** No `main.go`, depois que `wgGarcons.Wait()` termina (os 30 pedidos já foram colocados), o código insere 2 sentinelas `idEncerramento` (`-1`) usando `balcao.Colocar(-1)`. Cada cozinheiro lê um `-1` em `Retirar()`, sai do loop e chama `wgCozinheiros.Done()`. Assim nenhum cozinheiro fica travado esperando no semáforo.
- **(d) Se fosse um monitor:** A exclusão mútua (`mu`) deixaria de ser controlada manualmente pelo programador, pois os métodos do monitor já seriam mutuamente exclusivos. Ainda precisaria programar a estrutura da fila circular, as variáveis de condição (`naoCheio` e `naoVazio` com `wait`/`signal`) e os testes de condição (`qtd == capacidade` e `qtd == 0`).

## Os fornos

### Previsão antes de medir

- **1 forno:** Os 3 garçons anotam 3 pedidos a cada 160 ms (~53,3 ms por pedido em média), enquanto 1 forno assa 1 pedido a cada 100 ms. O gargalo é o forno. Depois dos 160 ms iniciais para o primeiro pedido ficar pronto para ir ao balcão, os 30 pedidos passam em fila pelo único forno: `160 + 30 * 100 = 3160 ms`. O balcão (`C = 3`) deve encher.
- **2 fornos:** Com 2 cozinheiros e 2 fornos, saem 2 pedidos a cada 100 ms (50 ms/pedido), que é mais rápido que os garçons (~53,3 ms/pedido). O gargalo passa a ser os garçons: após `10 * 160 = 1600 ms`, chegam os últimos 3 pedidos, que levam mais 2 rodadas de forno (200 ms), dando cerca de `1800 ms`.
- **3 fornos:** Como só existem 2 cozinheiros, no máximo 2 fornos trabalham juntos. A previsão é igual à de 2 fornos (`~1800 ms`).

### Resultados das execuções (`normal`)

| Fornos | Exec 1 | Exec 2 | Exec 3 | Média | Previsão | Resultado |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| 1 | 3182 ms | 3180 ms | 3180 ms | 3180,7 ms | 3160 ms | 30 prep / 0 dup / 0 perd |
| 2 | 1808 ms | 1808 ms | 1807 ms | 1807,7 ms | ~1800 ms | 30 prep / 0 dup / 0 perd |
| 3 | 1806 ms | 1807 ms | 1807 ms | 1806,7 ms | ~1800 ms | 30 prep / 0 dup / 0 perd |

- **(a) A previsão se confirmou?** Sim. Deu uma diferença pequena (~20 ms com 1 forno e ~7 ms com 2 e 3 fornos) por conta do tempo de escalonamento das goroutines e dos prints.
- **(b) O que limita o tempo total:** Com 1 forno, o **forno**. Com 2 e 3 fornos, os **garçons** (tempo `Ta = 160 ms`).
- **(c) O balcão chegou a ficar cheio?** Sim. Com 1 forno encheu várias vezes logo no começo, e com 2 e 3 fornos também bateu `3/3` em momentos que os 3 garçons terminaram de anotar juntos. Trecho da execução 1 com 1 forno:
  ```text
  [161 ms] Garçom 1 colocou pedido 1 no balcão (3/3).
  [321 ms] Garçom 2 colocou pedido 12 no balcão (3/3).
  [481 ms] Garçom 2 colocou pedido 13 no balcão (3/3).
  ```

## Experimento sem mutex

No modo `sem-mutex`, apenas `b.mu` é desativado e foi colocada uma pausa de `2 ms` em `Colocar` (logo após escrever em `b.itens[pos]`, antes de atualizar `b.fim` e `b.qtd`) e em `Retirar` (logo após ler `b.itens[pos]`, antes de atualizar `b.inicio` e `b.qtd`), justamente para abrir a janela de corrida entre goroutines que acessam a fila ao mesmo tempo.

Em 5 execuções com 2 fornos, todas falharam (por exemplo: `Preparados: 29 | Duplicados: 6 | Perdidos: 7` e `Preparados: 27 | Duplicados: 11 | Perdidos: 14`), e `go run -race` acusou vários `WARNING: DATA RACE`.

Trecho real da execução 1 (`sem-mutex`):
```text
[168 ms] Cozinheiro 2 retirou pedido 1 do balcão (2/3).
[169 ms] Cozinheiro 2 iniciou forno para pedido 1.
[171 ms] Cozinheiro 1 retirou pedido 1 do balcão (1/3).
[172 ms] Cozinheiro 1 iniciou forno para pedido 1.
...
[276 ms] Cozinheiro 2 retirou pedido 0 do balcão (0/3).
```

**Sequência do erro:**
1. `b.inicio` está em `0` e `b.itens[0]` guarda o pedido `1`.
2. `Cozinheiro 2` faz `pos := b.inicio` (`0`) e lê `id := b.itens[0]` (`1`), mas pausa antes de atualizar `b.inicio`.
3. Sem mutex, `Cozinheiro 1` entra em `Retirar()`, lê o mesmo `b.inicio` (`0`) e o mesmo `b.itens[0]` (`1`), duplicando o pedido `1`.
4. Depois os dois fazem `b.inicio = (pos + 1) % b.capacidade` e `b.qtd--`, desregulando o índice `b.inicio` e fazendo uma retirada seguinte ler uma posição ainda zerada (`pedido 0`), enquanto pedidos colocados no mesmo `b.fim` são sobrescritos (pedidos perdidos).
