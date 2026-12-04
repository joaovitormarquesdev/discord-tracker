package main

import "time"

// esquecerApp: depois de tanto tempo fora de um app, o tempo dele recomeça do zero.
const esquecerApp = 30 * time.Minute

type tempoApp struct {
	acum         time.Duration // tempo já mostrado antes
	entrou, saiu time.Time
}

// cronometro guarda o tempo de cada app: ao voltar para um app, o contador continua de onde parou.
type cronometro struct {
	apps  map[string]*tempoApp
	atual string
}

// entrar passa a contar o app e devolve o "início" a enviar ao Discord (ele mostra agora - início).
func (c *cronometro) entrar(nome string, agora time.Time) time.Time {
	if c.apps == nil {
		c.apps = map[string]*tempoApp{}
	}
	t := c.apps[nome]
	if t == nil {
		t = &tempoApp{}
		c.apps[nome] = t
	}
	if c.atual == nome {
		return t.entrou.Add(-t.acum)
	}
	c.sair(agora)
	if !t.saiu.IsZero() && agora.Sub(t.saiu) > esquecerApp {
		t.acum = 0
	}
	t.entrou, c.atual = agora, nome
	return agora.Add(-t.acum)
}

// sair para de contar o app atual, no instante fim.
func (c *cronometro) sair(fim time.Time) {
	if t := c.apps[c.atual]; t != nil && !t.entrou.IsZero() {
		t.acum += fim.Sub(t.entrou)
		t.saiu, t.entrou = fim, time.Time{}
	}
	c.atual = ""
}
