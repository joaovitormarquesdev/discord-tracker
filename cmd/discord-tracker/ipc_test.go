package main

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// discordFalso é um Discord de mentira do outro lado de net.Pipe.
type discordFalso struct {
	conn    net.Conn
	pedidos chan map[string]any
}

func (d *discordFalso) ler(t *testing.T) (uint32, []byte) {
	h := make([]byte, 8)
	if _, err := io.ReadFull(d.conn, h); err != nil {
		t.Errorf("servidor leu: %v", err)
		return 0, nil
	}
	b := make([]byte, binary.LittleEndian.Uint32(h[4:]))
	io.ReadFull(d.conn, b)
	return binary.LittleEndian.Uint32(h), b
}

func (d *discordFalso) enviar(op uint32, corpo string) {
	h := make([]byte, 8)
	binary.LittleEndian.PutUint32(h, op)
	binary.LittleEndian.PutUint32(h[4:], uint32(len(corpo)))
	d.conn.Write(append(h, corpo...))
}

// novoPar devolve o cliente já conectado (handshake feito) e o servidor falso.
func novoPar(t *testing.T) (*ipc, *discordFalso) {
	cli, srv := net.Pipe()
	d := &discordFalso{conn: srv, pedidos: make(chan map[string]any, 8)}
	go func() {
		d.ler(t) // handshake
		d.enviar(1, `{"cmd":"DISPATCH","evt":"READY"}`)
	}()
	c, err := conectarEm(cli, "123")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.close(); srv.Close() })
	return c, d
}

func TestDefinirEnviaAtividade(t *testing.T) {
	c, d := novoPar(t)
	go func() {
		_, b := d.ler(t)
		var m map[string]any
		json.Unmarshal(b, &m)
		d.pedidos <- m
		d.enviar(1, `{"cmd":"SET_ACTIVITY","evt":null}`)
	}()
	a := &activity{Name: "GitHub", Details: "Revisando PR", State: "joao/faro", LargeImage: "https://x/y.png", LargeText: "GitHub",
		Botao: "Ver PR", Link: "https://github.com/joao/faro/pull/3", Start: 1780000000, Exibir: 2}
	if err := c.definir(a); err != nil {
		t.Fatal(err)
	}
	m := <-d.pedidos
	act := m["args"].(map[string]any)["activity"].(map[string]any)
	if m["cmd"] != "SET_ACTIVITY" || act["details"] != "Revisando PR" || act["status_display_type"] != float64(2) {
		t.Errorf("pedido inesperado: %v", m)
	}
	if btn := act["buttons"].([]any)[0].(map[string]any); btn["url"] != "https://github.com/joao/faro/pull/3" {
		t.Errorf("botão: %v", btn)
	}
}

func TestDefinirApagaSemAtividade(t *testing.T) {
	c, d := novoPar(t)
	go func() {
		_, b := d.ler(t)
		var m map[string]any
		json.Unmarshal(b, &m)
		d.pedidos <- m
		d.enviar(1, `{"cmd":"SET_ACTIVITY","evt":null}`)
	}()
	if err := c.definir(nil); err != nil {
		t.Fatal(err)
	}
	if _, tem := (<-d.pedidos)["args"].(map[string]any)["activity"]; tem {
		t.Error("apagar não deve levar atividade")
	}
}

func TestDefinirMostraErroDoDiscord(t *testing.T) {
	c, d := novoPar(t)
	go func() {
		d.ler(t)
		d.enviar(1, `{"cmd":"SET_ACTIVITY","evt":"ERROR","data":{"code":4000,"message":"texto curto"}}`)
	}()
	err := c.definir(&activity{Details: "ok"})
	if err == nil || !strings.Contains(err.Error(), "texto curto") {
		t.Errorf("erro esperado com a mensagem do Discord, veio %v", err)
	}
}

func TestDefinirIgnoraQuadroAvulso(t *testing.T) {
	c, d := novoPar(t)
	go func() {
		_, b := d.ler(t)
		var m map[string]any
		json.Unmarshal(b, &m)
		d.enviar(1, `{"cmd":"DISPATCH","evt":"ACTIVITY_JOIN","data":{}}`)                      // evento que ninguém pediu
		d.enviar(1, `{"cmd":"SET_ACTIVITY","evt":"ERROR","nonce":"velho","data":{"message":"x"}}`) // resposta de outro pedido
		d.enviar(1, `{"cmd":"SET_ACTIVITY","evt":null,"nonce":"`+m["nonce"].(string)+`"}`)
	}()
	if err := c.definir(&activity{Details: "ok"}); err != nil {
		t.Fatalf("devia esperar a resposta com o nonce certo, veio %v", err)
	}
}

func TestDefinirFechamentoNaoEhSucesso(t *testing.T) {
	c, d := novoPar(t)
	go func() {
		d.ler(t)
		d.enviar(2, `{"code":1000,"message":"fechando"}`)
	}()
	if err := c.definir(&activity{Details: "ok"}); err == nil {
		t.Error("op 2 (fechar) devia virar erro")
	}
}

func TestDefinirResponderPing(t *testing.T) {
	c, d := novoPar(t)
	pong := make(chan string, 1)
	go func() {
		d.ler(t)
		d.enviar(3, strings.Repeat("x", 400)) // ping com corpo grande (> 255 bytes)
		op, b := d.ler(t)
		if op == 4 {
			pong <- string(b)
		}
		d.enviar(1, `{"cmd":"SET_ACTIVITY","evt":null}`)
	}()
	if err := c.definir(&activity{Details: "ok"}); err != nil {
		t.Fatal(err)
	}
	if p := <-pong; len(p) != 400 {
		t.Errorf("pong com %d bytes, esperado 400", len(p))
	}
}

func TestDefinirTempoEsgotado(t *testing.T) {
	antes := prazoDiscord
	prazoDiscord = 200 * time.Millisecond
	t.Cleanup(func() { prazoDiscord = antes })
	c, d := novoPar(t)
	go d.ler(t) // lê o pedido e nunca responde
	ini := time.Now()
	done := make(chan error, 1)
	go func() { done <- c.definir(&activity{Details: "ok"}) }()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "não respondeu") {
			t.Errorf("esperava erro de prazo, veio %v (%v)", err, time.Since(ini))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("definir ficou preso")
	}
}

func TestLerRecusaQuadroGigante(t *testing.T) {
	cli, srv := net.Pipe()
	defer cli.Close()
	go func() {
		h := make([]byte, 8)
		binary.LittleEndian.PutUint32(h[4:], 0xFFFFFFFF)
		srv.Write(h)
	}()
	if _, _, err := (&ipc{rw: cli}).ler(); err == nil {
		t.Error("devia recusar quadro gigante")
	}
}

func TestTextoDoDiscord(t *testing.T) {
	if texto("a") != "" || texto("é") != "" || texto("  ") != "" {
		t.Error("menos de 2 caracteres deve virar vazio")
	}
	if texto("ok") != "ok" {
		t.Error("2 caracteres vale")
	}
	longo := strings.Repeat("ã", 200)
	if got := []rune(texto(longo)); len(got) != maxTexto {
		t.Errorf("devia cortar em %d caracteres, ficou %d", maxTexto, len(got))
	}
	act := montarAtividade(&activity{Details: "Escrevendo Go", State: "x", Botao: "Ver", Link: "http://inseguro"})
	if _, tem := act["state"]; tem {
		t.Error("state de 1 caractere não deve ir")
	}
	if _, tem := act["buttons"]; tem {
		t.Error("link sem https não deve virar botão")
	}
}

func TestHandshakeComIDInvalido(t *testing.T) {
	cli, srv := net.Pipe()
	d := &discordFalso{conn: srv}
	go func() {
		d.ler(t)
		d.enviar(2, `{"code":4000,"message":"Invalid Client ID"}`) // CLOSE
	}()
	c, err := conectarEm(cli, "123")
	if err == nil || !strings.Contains(err.Error(), "Invalid Client ID") {
		t.Errorf("devia recusar o ID com a mensagem do Discord, veio %v", err)
	}
	if c != nil {
		t.Error("não devia devolver conexão")
	}
}
