package main

import (
	"testing"
	"time"
)

func TestCronometro(t *testing.T) {
	var c cronometro
	t0 := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }
	mostrado := func(ini time.Time, m int) time.Duration { return at(m).Sub(ini) }

	ini := c.entrar("OpenBot", at(0))
	if mostrado(ini, 40) != 40*time.Minute {
		t.Fatal("OpenBot devia mostrar 40 min")
	}
	if c.entrar("OpenBot", at(10)) != ini { // mesmo app: início não muda
		t.Fatal("início mudou sem trocar de app")
	}
	c.entrar("GitHub", at(40))
	ini = c.entrar("OpenBot", at(41)) // volta depois de 1 min: continua de 40 min
	if got := mostrado(ini, 41); got != 40*time.Minute {
		t.Fatalf("ao voltar devia mostrar 40 min, mostra %v", got)
	}
	c.sair(at(50))                    // some o status
	ini = c.entrar("OpenBot", at(60)) // 10 min fora: ainda continua (40+9=49)
	if got := mostrado(ini, 60); got != 49*time.Minute {
		t.Fatalf("devia mostrar 49 min, mostra %v", got)
	}
	c.sair(at(61))
	ini = c.entrar("OpenBot", at(120)) // 59 min fora: zera
	if got := mostrado(ini, 120); got != 0 {
		t.Fatalf("depois de muito tempo fora devia zerar, mostra %v", got)
	}
}
