package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

const idEncerramento = -1

type Logger struct {
	inicio time.Time
	mu     sync.Mutex
}

func NovoLogger(inicio time.Time) *Logger {
	return &Logger{inicio: inicio}
}

func (l *Logger) Log(formato string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	decorridoMs := time.Since(l.inicio).Milliseconds()
	fmt.Printf("[%d ms] %s\n", decorridoMs, fmt.Sprintf(formato, args...))
	// garante que a linha apareça na hora caso o programa trave no modo sem-mutex
	_ = os.Stdout.Sync()
}

// Registro separado do balcão para conferir os 30 pedidos no final.
type RegistroPreparados struct {
	mu       sync.Mutex
	contagem map[int]int
}

func NovoRegistroPreparados() *RegistroPreparados {
	return &RegistroPreparados{
		contagem: make(map[int]int, 30),
	}
}

func (r *RegistroPreparados) Registrar(id int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.contagem[id]++
}

func (r *RegistroPreparados) Resumo(totalEsperado int) (preparados, duplicados, perdidos int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id := 1; id <= totalEsperado; id++ {
		qtd := r.contagem[id]
		preparados += qtd
		if qtd == 0 {
			perdidos++
		} else if qtd > 1 {
			duplicados += qtd - 1
		}
	}
	return preparados, duplicados, perdidos
}

// Fila FIFO circular manual com capacidade C.
// Os canais espacosLivres e pedidosProntos funcionam só como semáforos.
type Balcao struct {
	itens          []int
	inicio         int
	fim            int
	qtd            int
	capacidade     int
	espacosLivres  chan struct{}
	pedidosProntos chan struct{}
	mu             sync.Mutex
	usarMutex      bool
}

func NovoBalcao(capacidade int, usarMutex bool) *Balcao {
	espacos := make(chan struct{}, capacidade)
	for i := 0; i < capacidade; i++ {
		espacos <- struct{}{}
	}

	return &Balcao{
		itens:          make([]int, capacidade),
		capacidade:     capacidade,
		espacosLivres:  espacos,
		pedidosProntos: make(chan struct{}, capacidade),
		usarMutex:      usarMutex,
	}
}

func (b *Balcao) Colocar(id int) int {
	<-b.espacosLivres

	if b.usarMutex {
		b.mu.Lock()
	}

	pos := b.fim
	b.itens[pos] = id

	// Pausa só no modo sem-mutex para aumentar a chance de condição de corrida em b.fim e b.qtd
	if !b.usarMutex {
		time.Sleep(2 * time.Millisecond)
	}

	b.fim = (pos + 1) % b.capacidade
	b.qtd++
	ocupacao := b.qtd

	if b.usarMutex {
		b.mu.Unlock()
	}

	b.pedidosProntos <- struct{}{}
	return ocupacao
}

func (b *Balcao) Retirar() (int, int) {
	<-b.pedidosProntos

	if b.usarMutex {
		b.mu.Lock()
	}

	pos := b.inicio
	id := b.itens[pos]

	// Pausa só no modo sem-mutex para expor a corrida entre os cozinheiros
	if !b.usarMutex {
		time.Sleep(2 * time.Millisecond)
	}

	b.inicio = (pos + 1) % b.capacidade
	b.qtd--
	ocupacao := b.qtd

	if b.usarMutex {
		b.mu.Unlock()
	}

	b.espacosLivres <- struct{}{}
	return id, ocupacao
}
