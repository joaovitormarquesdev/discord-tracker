package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// estadoSalvo guarda as escolhas feitas no menu da bandeja (arquivo separado, para não mexer na sua config).
type estadoSalvo struct {
	Bloqueados []string `json:"bloqueados"` // apps escondidos
	Fixo       string   `json:"fixo"`       // app fixado em "Mostrar" ("" = automático)
	Perfil     string   `json:"perfil"`     // perfil ativo ("" = todos os apps)
	Manual     string   `json:"manual"`     // texto do status manual ("" = automático, pelo app em foco)
	Visto      bool     `json:"visto"`      // "Mostrar o que estou vendo": streamer, série (desligado por padrão)
}

func caminhoEstado() string { return filepath.Join(filepath.Dir(caminhoConfig()), "estado.json") }

func carregarEstado() (e estadoSalvo) {
	if b, err := os.ReadFile(caminhoEstado()); err == nil {
		json.Unmarshal(b, &e)
	}
	return
}

func (e estadoSalvo) salvar() {
	sort.Strings(e.Bloqueados)
	if b, err := json.MarshalIndent(e, "", "  "); err == nil {
		gravarAtomico(caminhoEstado(), b)
	}
}

// dentroDaPausa diz se agora está entre das e ate ("15:04"); aceita janela que vira a meia-noite (23:00 a 07:00).
func dentroDaPausa(agora time.Time, das, ate string) bool {
	d, e1 := time.Parse("15:04", das)
	a, e2 := time.Parse("15:04", ate)
	if e1 != nil || e2 != nil {
		return false
	}
	min := func(t time.Time) int { return t.Hour()*60 + t.Minute() }
	m, ini, fim := min(agora), min(d), min(a)
	if ini == fim {
		return false
	}
	if ini < fim {
		return m >= ini && m < fim
	}
	return m >= ini || m < fim
}

// formatarTempo: "2h10", "45 min" ou "menos de 1 min".
func formatarTempo(d time.Duration) string {
	m := int(d.Minutes())
	switch {
	case m >= 60:
		return fmt.Sprintf("%dh%02d", m/60, m%60)
	case m >= 1:
		return fmt.Sprintf("%d min", m)
	}
	return "menos de 1 min"
}
