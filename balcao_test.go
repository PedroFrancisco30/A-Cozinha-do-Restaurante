package main

import "testing"

func TestCalculoParametros(t *testing.T) {
	params, err := calcularParametros("20253005543")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if params.D1 != 3 || params.D2 != 4 {
		t.Fatalf("esperado d1=3, d2=4; obtido d1=%d, d2=%d", params.D1, params.D2)
	}
	if params.Capacidade != 3 {
		t.Fatalf("esperado C=3; obtido C=%d", params.Capacidade)
	}
	if params.TempoAnot.Milliseconds() != 160 {
		t.Fatalf("esperado Ta=160 ms; obtido %d ms", params.TempoAnot.Milliseconds())
	}
	if params.TempoForno.Milliseconds() != 100 {
		t.Fatalf("esperado Tf=100 ms; obtido %d ms", params.TempoForno.Milliseconds())
	}
}

func TestBalcaoFIFOSequencial(t *testing.T) {
	balcao := NovoBalcao(3, true)

	if oc := balcao.Colocar(10); oc != 1 {
		t.Fatalf("esperado ocupação 1, obtido %d", oc)
	}
	if oc := balcao.Colocar(20); oc != 2 {
		t.Fatalf("esperado ocupação 2, obtido %d", oc)
	}
	if oc := balcao.Colocar(30); oc != 3 {
		t.Fatalf("esperado ocupação 3, obtido %d", oc)
	}

	id1, oc1 := balcao.Retirar()
	id2, oc2 := balcao.Retirar()
	id3, oc3 := balcao.Retirar()

	if id1 != 10 || oc1 != 2 || id2 != 20 || oc2 != 1 || id3 != 30 || oc3 != 0 {
		t.Fatalf("ordem FIFO ou ocupação incorreta: (%d,%d), (%d,%d), (%d,%d)", id1, oc1, id2, oc2, id3, oc3)
	}
}

func TestSimulacaoNormalCompleta(t *testing.T) {
	params, err := calcularParametros("20253005543")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	for fornos := 1; fornos <= 3; fornos++ {
		prep, dup, perd, _ := executarSimulacao(params, fornos, "normal", true)
		if prep != 30 || dup != 0 || perd != 0 {
			t.Fatalf("fornos=%d: esperado 30/0/0, obtido %d/%d/%d", fornos, prep, dup, perd)
		}
	}
}
