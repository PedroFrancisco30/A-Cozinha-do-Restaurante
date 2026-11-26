package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	numGarcons       = 3
	numCozinheiros   = 2
	pedidosPorGarcom = 10
	totalPedidos     = numGarcons * pedidosPorGarcom
	tempoFornoMs     = 100
)

type Parametros struct {
	Matricula  string
	D1         int
	D2         int
	Capacidade int
	TempoAnot  time.Duration
	TempoForno time.Duration
}

func calcularParametros(matricula string) (Parametros, error) {
	if len(matricula) < 2 {
		return Parametros{}, fmt.Errorf("matrícula inválida (%q): informe pelo menos 2 dígitos", matricula)
	}
	d1, err1 := strconv.Atoi(string(matricula[len(matricula)-1]))
	d2, err2 := strconv.Atoi(string(matricula[len(matricula)-2]))
	if err1 != nil || err2 != nil {
		return Parametros{}, fmt.Errorf("matrícula inválida (%q): os dois últimos caracteres devem ser dígitos", matricula)
	}

	capacidade := 3 + (d2 % 4)
	tempoAnotMs := 100 + 20*d1

	return Parametros{
		Matricula:  matricula,
		D1:         d1,
		D2:         d2,
		Capacidade: capacidade,
		TempoAnot:  time.Duration(tempoAnotMs) * time.Millisecond,
		TempoForno: time.Duration(tempoFornoMs) * time.Millisecond,
	}, nil
}

func executarSimulacao(params Parametros, numFornos int, modo string, silencioso bool) (preparados, duplicados, perdidos int, tempoMs int64) {
	usarMutex := modo == "normal"

	balcao := NovoBalcao(params.Capacidade, usarMutex)
	registro := NovoRegistroPreparados()

	// Semáforo contador dos fornos
	fornos := make(chan struct{}, numFornos)
	for i := 0; i < numFornos; i++ {
		fornos <- struct{}{}
	}

	inicio := time.Now()
	logger := NovoLogger(inicio)

	var wgGarcons sync.WaitGroup
	var wgCozinheiros sync.WaitGroup

	wgCozinheiros.Add(numCozinheiros)
	for c := 1; c <= numCozinheiros; c++ {
		go func(idCozinheiro int) {
			defer wgCozinheiros.Done()
			for {
				pedidoID, ocupacao := balcao.Retirar()
				if pedidoID == idEncerramento {
					return
				}
				if !silencioso {
					logger.Log("Cozinheiro %d retirou pedido %d do balcão (%d/%d).", idCozinheiro, pedidoID, ocupacao, params.Capacidade)
				}

				<-fornos
				if !silencioso {
					logger.Log("Cozinheiro %d iniciou forno para pedido %d.", idCozinheiro, pedidoID)
				}
				time.Sleep(params.TempoForno)
				if !silencioso {
					logger.Log("Cozinheiro %d finalizou pedido %d.", idCozinheiro, pedidoID)
				}
				fornos <- struct{}{}

				registro.Registrar(pedidoID)
			}
		}(c)
	}

	wgGarcons.Add(numGarcons)
	for g := 1; g <= numGarcons; g++ {
		go func(idGarcom int) {
			defer wgGarcons.Done()
			primeiro := 10*(idGarcom-1) + 1
			ultimo := 10 * idGarcom
			for pedidoID := primeiro; pedidoID <= ultimo; pedidoID++ {
				time.Sleep(params.TempoAnot)
				ocupacao := balcao.Colocar(pedidoID)
				if !silencioso {
					logger.Log("Garçom %d colocou pedido %d no balcão (%d/%d).", idGarcom, pedidoID, ocupacao, params.Capacidade)
				}
			}
		}(g)
	}

	wgGarcons.Wait()

	// Depois que os garçons acabam, manda 1 sentinela para cada cozinheiro sair do loop
	for i := 0; i < numCozinheiros; i++ {
		balcao.Colocar(idEncerramento)
	}

	wgCozinheiros.Wait()

	tempoMs = time.Since(inicio).Milliseconds()
	preparados, duplicados, perdidos = registro.Resumo(totalPedidos)
	return preparados, duplicados, perdidos, tempoMs
}

func main() {
	matriculaFlag := flag.String("matricula", "", "Matrícula do aluno")
	fornosFlag := flag.Int("fornos", 0, "Quantidade de fornos (1, 2 ou 3)")
	modoFlag := flag.String("modo", "", "Modo de execução: normal ou sem-mutex")
	flag.Parse()

	// Aceita também por posição: <matricula> <fornos> <modo>
	args := flag.Args()
	matricula := *matriculaFlag
	numFornos := *fornosFlag
	modo := *modoFlag

	if matricula == "" && len(args) >= 1 {
		matricula = args[0]
	}
	if numFornos == 0 && len(args) >= 2 {
		if v, err := strconv.Atoi(args[1]); err == nil {
			numFornos = v
		}
	}
	if modo == "" && len(args) >= 3 {
		modo = args[2]
	}

	if matricula == "" || (numFornos < 1 || numFornos > 3) || (modo != "normal" && modo != "sem-mutex") {
		fmt.Fprintf(os.Stderr, "Uso: %s -matricula <matrícula> -fornos <1|2|3> -modo <normal|sem-mutex>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Ou:  %s <matrícula> <1|2|3> <normal|sem-mutex>\n", os.Args[0])
		os.Exit(1)
	}

	params, err := calcularParametros(matricula)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("Matrícula: %s | d1=%d | d2=%d | Capacidade C=%d | Ta=%d ms | Tf=%d ms | Fornos=%d | Modo=%s\n",
		params.Matricula, params.D1, params.D2, params.Capacidade,
		params.TempoAnot.Milliseconds(), params.TempoForno.Milliseconds(), numFornos, modo)

	preparados, duplicados, perdidos, tempoMs := executarSimulacao(params, numFornos, modo, false)

	fmt.Printf("Fornos: %d | Preparados: %d | Duplicados: %d | Perdidos: %d | Tempo: %d ms\n",
		numFornos, preparados, duplicados, perdidos, tempoMs)
}
