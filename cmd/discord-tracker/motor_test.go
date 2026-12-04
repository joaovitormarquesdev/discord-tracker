package main

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

func em(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }

func app(nome, det string) activity { return activity{Name: nome, Details: det} }

func TestPrimeiroAppApareceNaHora(t *testing.T) {
	var m motor
	if ac, a := m.decidir(em(0), app("OpenBot", "Usando OpenBot"), true); ac != enviar || a.Start != em(0).Unix() {
		t.Fatalf("devia enviar já: %v %+v", ac, a)
	}
}

func TestOlhadaRapidaNaoTrocaStatus(t *testing.T) {
	var m motor
	m.decidir(em(0), app("OpenBot", "x"), true)
	// 20 s depois olha o GitHub por 5 s e volta
	if ac, _ := m.decidir(em(20), app("GitHub", "No GitHub"), true); ac != nada {
		t.Fatal("trocou cedo demais")
	}
	if ac, _ := m.decidir(em(25), app("OpenBot", "x"), true); ac != nada {
		t.Fatal("voltou para o mesmo app: nada a enviar")
	}
	if m.candidato != "" {
		t.Error("candidato devia ter sido esquecido")
	}
}

func TestTrocaDepoisDeEsperar(t *testing.T) {
	var m motor
	m.decidir(em(0), app("OpenBot", "x"), true)
	m.decidir(em(20), app("GitHub", "No GitHub"), true) // começa a esperar
	if ac, _ := m.decidir(em(25), app("GitHub", "No GitHub"), true); ac != nada {
		t.Fatal("ainda faltam segundos")
	}
	if ac, a := m.decidir(em(30), app("GitHub", "No GitHub"), true); ac != enviar || a.Name != "GitHub" {
		t.Fatalf("devia trocar para o GitHub: %v %+v", ac, a)
	}
}

func TestLimiteDeAtualizacoes(t *testing.T) {
	var m motor
	m.decidir(em(0), app("VS Code", "Escrevendo Go"), true)
	if ac, _ := m.decidir(em(5), app("VS Code", "Escrevendo TypeScript"), true); ac != nada {
		t.Fatal("antes de 15 s não pode atualizar")
	}
	if ac, _ := m.decidir(em(15), app("VS Code", "Escrevendo TypeScript"), true); ac != enviar {
		t.Fatal("depois de 15 s atualiza")
	}
}

func TestApagaDepoisDeFicarForaDaLista(t *testing.T) {
	var m motor
	m.decidir(em(0), app("OpenBot", "x"), true)
	if ac, _ := m.decidir(em(10), activity{}, false); ac != nada {
		t.Fatal("começa a contar, não apaga")
	}
	if ac, _ := m.decidir(em(30), activity{}, false); ac != nada {
		t.Fatal("só 20 s fora")
	}
	if ac, _ := m.decidir(em(40), activity{}, false); ac != apagar_ {
		t.Fatal("30 s fora: apaga")
	}
	if m.enviado != "" || m.cron.atual != "" {
		t.Error("estado devia estar limpo")
	}
	// voltar ao app em seguida: continua de onde parou (10 s de uso até sair da lista)
	_, a := m.decidir(em(100), app("OpenBot", "x"), true)
	if got := em(100).Sub(time.Unix(a.Start, 0)); got != 10*time.Second {
		t.Errorf("tempo mostrado %v, esperado 10s", got)
	}
}

func TestVoltarNaListaCancelaApagar(t *testing.T) {
	var m motor
	m.decidir(em(0), app("OpenBot", "x"), true)
	m.decidir(em(10), activity{}, false)
	m.decidir(em(20), app("OpenBot", "x"), true) // voltou
	if ac, _ := m.decidir(em(45), activity{}, false); ac != nada {
		t.Fatal("a contagem de 30 s devia ter recomeçado")
	}
}

func TestReenviaParaSobreviverAoRestartDoDiscord(t *testing.T) {
	var m motor
	m.decidir(em(0), app("OpenBot", "x"), true)
	if ac, _ := m.decidir(em(60), app("OpenBot", "x"), true); ac != nada {
		t.Fatal("ainda cedo para reenviar")
	}
	ac, a := m.decidir(em(125), app("OpenBot", "x"), true)
	if ac != enviar {
		t.Fatal("depois de 2 min reenvia o mesmo status")
	}
	if a.Start != em(0).Unix() {
		t.Error("o contador não pode reiniciar no reenvio")
	}
}

func TestFalhaTentaDeNovo(t *testing.T) {
	var m motor
	m.decidir(em(0), app("OpenBot", "x"), true)
	m.falhou()
	if ac, _ := m.decidir(em(16), app("OpenBot", "x"), true); ac != enviar {
		t.Fatal("depois de falha deve reenviar")
	}
}

func TestPausaApagaNaHora(t *testing.T) {
	var m motor
	m.decidir(em(0), app("OpenBot", "x"), true)
	if !m.parar(em(10)) {
		t.Fatal("havia status para apagar")
	}
	if m.parar(em(11)) {
		t.Fatal("já estava apagado")
	}
}

func TestContadorDeHoje(t *testing.T) {
	var m motor
	m.contar(em(0))
	m.decidir(em(0), app("OpenBot", "x"), true)
	m.contar(em(5))
	m.contar(em(10))
	if m.hoje["OpenBot"] != 10*time.Second {
		t.Errorf("hoje = %v", m.hoje["OpenBot"])
	}
	m.contar(em(24 * 3600)) // dia seguinte
	if len(m.hoje) != 0 {
		t.Error("contador devia zerar no dia seguinte")
	}
}

func TestSuspensaoNaoInflaOContador(t *testing.T) {
	var m motor
	m.contar(em(0))
	m.decidir(em(0), app("OpenBot", "x"), true)
	m.contar(em(5))
	m.contar(em(3 * 3600)) // PC ficou suspenso por 3 h
	if m.hoje["OpenBot"] != 5*time.Second {
		t.Errorf("hoje = %v, esperado 5s", m.hoje["OpenBot"])
	}
}

func TestPedidoDoMenuVaiSemEsperar(t *testing.T) {
	var m motor
	m.decidir(em(0), app("VS Code", "Escrevendo Go"), true)
	// sem pedido, a troca espera: 3 s depois do envio ainda não vai
	if ac, _ := m.decidir(em(3), app("Discord Tracker", "Em reunião"), true); ac != nada {
		t.Fatal("sem pedido, a troca de app tem que esperar")
	}
	m.forcar() // o usuário escolheu o status manual no menu
	if ac, a := m.decidir(em(4), app("Discord Tracker", "Em reunião"), true); ac != enviar || a.Details != "Em reunião" {
		t.Fatalf("com pedido do menu devia enviar já: %v %+v", ac, a)
	}
	// o pedido vale uma vez só
	if ac, _ := m.decidir(em(5), app("Discord Tracker", "Em reunião"), true); ac != nada {
		t.Error("não devia reenviar o mesmo status")
	}
	if ac, _ := m.decidir(em(6), app("VS Code", "Escrevendo Go"), true); ac != nada {
		t.Error("a troca automática seguinte volta a esperar")
	}
}

func TestPedidoDoMenuRespeitaPisoDe2s(t *testing.T) {
	var m motor
	m.decidir(em(0), app("Discord Tracker", "Estudando"), true)
	m.forcar()
	if ac, _ := m.decidir(em(1), app("Discord Tracker", "Focado"), true); ac != nada {
		t.Fatal("menos de 2 s depois do último envio: espera")
	}
	if ac, a := m.decidir(em(2), app("Discord Tracker", "Focado"), true); ac != enviar || a.Details != "Focado" {
		t.Fatalf("o pedido continua valendo e vai aos 2 s: %v %+v", ac, a)
	}
	// vários cliques seguidos nunca passam de 1 envio a cada 2 s
	var envios int
	m.forcar()
	for s := 3; s < 23; s++ {
		m.forcar()
		if ac, _ := m.decidir(em(s), app("Discord Tracker", "Texto "+string(rune('A'+s))), true); ac == enviar {
			envios++
		}
	}
	if envios > 10 {
		t.Errorf("%d envios em 20 s", envios)
	}
}

func TestMudarSoOTipoOuIconeReenvia(t *testing.T) {
	var m motor
	a := activity{Name: "Discord Tracker", Details: "Estudando", Tipo: 3}
	m.decidir(em(0), a, true)
	a.Tipo = 2
	m.forcar()
	if ac, _ := m.decidir(em(5), a, true); ac != enviar {
		t.Error("mudou o tipo do cartão: precisa reenviar")
	}
}

func TestUrgenteSemNadoApagaNaHora(t *testing.T) {
	var m motor
	t0 := time.Now()
	a := activity{Name: "X", Details: "aa"}
	if ac, _ := m.decidir(t0, a, true); ac != enviar {
		t.Fatal("deveria enviar")
	}
	m.forcar()
	if ac, _ := m.decidir(t0.Add(3*time.Second), activity{}, false); ac != apagar_ {
		t.Fatalf("pedido do menu sem nada para mostrar deveria apagar na hora, deu %v", ac)
	}
}

func TestPararLimpaPedidoDoMenu(t *testing.T) {
	var m motor
	m.forcar()
	m.parar(time.Now())
	if m.urgente {
		t.Error("depois de parar, o pedido do menu não deve ficar pendente (acordaria a cada 2 s)")
	}
}
